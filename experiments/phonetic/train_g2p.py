# /// script
# requires-python = ">=3.11"
# dependencies = ["cmudict==1.0.32"]
# ///
"""Train the joint-sequence (graphone) G2P model that internal/phonetic embeds.

A graphone pairs one or two letters with zero to two phones ("ph" -> F,
"x" -> K S, a silent "e" -> nothing). Each CMUdict word is aligned into
graphones by EM over all segmentations, and an n-gram model with
interpolated Kneser-Ney estimates, pruned by count and stored in backoff
form, scores graphone sequences. Go decodes a new word with a beam search
over its letters (internal/phonetic/g2p.go).

usage:
  uv run --script experiments/phonetic/train_g2p.py split OUTDIR [--order N] [--min-count K] [--iters I]
      train on 90% of CMUdict words and write OUTDIR/g2p.bin.gz plus the held-out
      words (OUTDIR/test.tsv) and the names among them (OUTDIR/names.tsv)
  uv run --script experiments/phonetic/train_g2p.py full OUT.bin.gz [--order N] [--min-count K] [--iters I]
      train on every word: with the defaults (order 5, min count 2, 8 EM
      iterations) this writes the model internal/phonetic embeds
      (internal/phonetic/data/g2p.bin.gz), byte for byte

Held-out words are chosen by a hash of the word, so every run picks the same
ones. Names are held-out words that the system word list
(/usr/share/dict/words) has only capitalized.
"""
import argparse
import gzip
import hashlib
import importlib.resources
import math
import os
import struct
import sys
from collections import defaultdict
from multiprocessing import Pool

PHONES = ("AA AE AH AO AW AY B CH D DH EH ER EY F G HH IH IY JH K L M N NG "
          "OW OY P R S SH T TH UH UW V W Y Z ZH").split()
CODE = {p: i + 1 for i, p in enumerate(PHONES)}
# (letters, phones) chunk shapes. Many-to-many chunks (2 letters to 2 phones)
# are left out: they let EM memorize whole syllables instead of letter rules.
SHAPES = ((1, 0), (1, 1), (1, 2), (2, 1))
LETTERS = set("abcdefghijklmnopqrstuvwxyz'")
BOS, EOS = 0, 1
CHUNKS = 6  # E-step partition; the embedded model was trained with it


def load_cmudict():
    path = importlib.resources.files("cmudict") / "data" / "cmudict.dict"
    prons = defaultdict(list)
    with open(path, encoding="utf-8") as f:
        for line in f:
            line = line.split("#")[0].strip()
            if not line:
                continue
            word, *phones = line.split()
            word = word.split("(")[0].lower()
            if not set(word) <= LETTERS or not word.strip("'"):
                continue
            pron = tuple("".join(c for c in p if not c.isdigit()) for p in phones)
            if pron not in prons[word]:
                prons[word].append(pron)
    return prons


def held_out(word):
    return hashlib.sha1(word.encode()).digest()[0] % 10 == 0


# --- alignment -------------------------------------------------------------

def edges(word, pron):
    L, P = len(word), len(pron)
    for i in range(L):
        for j in range(P + 1):
            for dx, dy in SHAPES:
                if i + dx <= L and j + dy <= P:
                    yield i, j, i + dx, j + dy, (word[i:i + dx], pron[j:j + dy])


def lattice(word, pron):
    return [e for e in edges(word, pron)]


def estep(args):
    pairs, prob = args
    counts = defaultdict(float)
    loglik = 0.0
    for word, pron in pairs:
        L, P = len(word), len(pron)
        es = lattice(word, pron)
        fwd = defaultdict(float)
        fwd[0, 0] = 1.0
        for i, j, i2, j2, g in es:  # ordered by i, then j: sources are final
            a = fwd.get((i, j))
            if a:
                fwd[i2, j2] += a * prob[g]
        total = fwd.get((L, P), 0.0)
        if total <= 0:
            continue
        loglik += math.log(total)
        bwd = defaultdict(float)
        bwd[L, P] = 1.0
        for i, j, i2, j2, g in reversed(es):
            b = bwd.get((i2, j2))
            if b:
                bwd[i, j] += b * prob[g]
        for i, j, i2, j2, g in es:
            a, b = fwd.get((i, j)), bwd.get((i2, j2))
            if a and b:
                counts[g] += a * prob[g] * b / total
    return counts, loglik


def viterbi(word, pron, prob):
    L, P = len(word), len(pron)
    best = {(0, 0): (0.0, None, None)}
    for i, j, i2, j2, g in lattice(word, pron):
        src = best.get((i, j))
        if src is None:
            continue
        s = src[0] + math.log(prob[g])
        cur = best.get((i2, j2))
        if cur is None or s > cur[0]:
            best[i2, j2] = (s, (i, j), g)
    if (L, P) not in best:
        return None
    out, node = [], (L, P)
    while node != (0, 0):
        _, prev, g = best[node]
        out.append(g)
        node = prev
    return out[::-1]


def align(pairs, iters, workers):
    possible = set()
    for word, pron in pairs:
        for *_, g in edges(word, pron):
            possible.add(g)
    prob = {g: 1.0 / len(possible) for g in possible}
    # A fixed partition keeps the floating-point sums, and so the model,
    # identical for any number of workers.
    chunks = [pairs[k::CHUNKS] for k in range(CHUNKS)]
    with Pool(workers) as pool:
        for it in range(iters):
            counts, loglik = defaultdict(float), 0.0
            for c, ll in pool.map(estep, [(ch, prob) for ch in chunks]):
                loglik += ll
                for g, v in c.items():
                    counts[g] += v
            total = sum(counts.values())
            prob = {g: max(counts.get(g, 0.0), 1e-3) / total for g in possible}
            print(f"  EM {it + 1}: log-likelihood {loglik:.0f}", file=sys.stderr)
    seqs, dropped = [], 0
    for word, pron in pairs:
        a = viterbi(word, pron, prob)
        if a is None:
            dropped += 1
        else:
            seqs.append(a)
    print(f"  aligned {len(seqs)} pronunciations, {dropped} not alignable", file=sys.stderr)
    return seqs


# --- n-gram model ----------------------------------------------------------

def train_lm(seqs, order, min_count):
    """Interpolated Kneser-Ney, then n-grams of order >= 3 seen fewer than
    min_count times are dropped and backoff weights renormalized over what is
    kept."""
    graphones = sorted({g for s in seqs for g in s})
    gid = {g: i + 2 for i, g in enumerate(graphones)}
    sents = [[BOS] + [gid[g] for g in s] + [EOS] for s in seqs]

    raw = [defaultdict(int) for _ in range(order + 1)]
    for s in sents:
        for k in range(1, len(s)):
            for n in range(1, min(order, k + 1) + 1):
                raw[n][tuple(s[k - n + 1:k + 1])] += 1
    # Kneser-Ney counts: the highest order and n-grams starting at <s> keep
    # raw counts; lower orders count distinct left extensions.
    kn = [defaultdict(int) for _ in range(order + 1)]
    kn[order] = raw[order]
    for n in range(order, 1, -1):
        for ng in raw[n]:
            kn[n - 1][ng[1:]] += 1
    for n in range(1, order):
        for ng, c in raw[n].items():
            if ng[0] == BOS:
                kn[n][ng] = c

    disc = [0.0] * (order + 1)
    for n in range(1, order + 1):
        n1 = sum(1 for c in kn[n].values() if c == 1)
        n2 = sum(1 for c in kn[n].values() if c == 2)
        disc[n] = n1 / (n1 + 2 * n2) if n1 + 2 * n2 else 0.5
    ctx_total = [defaultdict(int) for _ in range(order + 1)]
    ctx_types = [defaultdict(int) for _ in range(order + 1)]
    for n in range(2, order + 1):
        for ng, c in kn[n].items():
            ctx_total[n][ng[:-1]] += c
            ctx_types[n][ng[:-1]] += 1

    uni_total = sum(c for ng, c in kn[1].items() if ng[0] != BOS)
    vocab = len(graphones) + 1  # graphones and </s>

    def interp(ng):
        n = len(ng)
        if n == 1:
            if ng[0] == BOS:
                return 0.0
            return 0.95 * kn[1].get(ng, 0) / uni_total + 0.05 / vocab
        h = ng[:-1]
        tot = ctx_total[n].get(h, 0)
        lower = interp(ng[1:])
        if tot == 0:
            return lower
        c = kn[n].get(ng, 0)
        return max(c - disc[n], 0) / tot + disc[n] * ctx_types[n][h] / tot * lower

    keep = [set() for _ in range(order + 1)]
    keep[1] = set(raw[1]) | {(BOS,)}
    for n in range(2, order + 1):
        for ng, c in raw[n].items():
            if n <= 2 or c >= min_count:
                keep[n].add(ng)
    for n in range(order, 2, -1):  # every kept history must exist to hold its weight
        for ng in keep[n]:
            keep[n - 1].add(ng[:-1])

    logp = [dict() for _ in range(order + 1)]
    bow = [dict() for _ in range(order + 1)]
    for n in range(1, order + 1):
        for ng in keep[n]:
            logp[n][ng] = -99.0 if ng == (BOS,) else math.log(interp(ng))

    def backed_off(ng):
        n = len(ng)
        if ng in logp[n]:
            return logp[n][ng]
        return bow[n - 1].get(ng[:-1], 0.0) + backed_off(ng[1:])

    for n in range(1, order):
        children = defaultdict(list)
        for ng in keep[n + 1]:
            children[ng[:-1]].append(ng)
        for h, kids in children.items():
            num = 1.0 - sum(math.exp(logp[n + 1][k]) for k in kids)
            den = 1.0 - sum(math.exp(backed_off(k[1:])) for k in kids)
            bow[n][h] = math.log(max(num, 1e-9) / max(den, 1e-9))
    sizes = [len(logp[n]) for n in range(1, order + 1)]
    print(f"  graphones {len(graphones)}, n-grams per order {sizes}", file=sys.stderr)
    return graphones, logp, bow


def q(x):
    return max(-32767, min(32767, round(x * 1000)))


def export(path, order, graphones, logp, bow):
    out = bytearray(b"DG2P")
    out += struct.pack("<BBH", 1, order, len(graphones))
    for letters, pron in graphones:
        out += struct.pack("<B", len(letters)) + letters.encode()
        out += struct.pack("<B", len(pron)) + bytes(CODE[p] for p in pron)
    for n in range(1, order + 1):
        items = sorted(logp[n])
        out += struct.pack("<I", len(items))
        for ng in items:
            out += struct.pack(f"<{n}H", *ng)
            out += struct.pack("<hh", q(logp[n][ng]), q(bow[n].get(ng, 0.0)))
    # No file name or time in the gzip header, so the output depends only on the model.
    with open(path, "wb") as raw, gzip.GzipFile(filename="", fileobj=raw, mode="wb", compresslevel=9, mtime=0) as f:
        f.write(bytes(out))
    print(f"  wrote {path}: {len(out)} bytes, {os.path.getsize(path)} gzipped", file=sys.stderr)


def system_names():
    try:
        with open("/usr/share/dict/words", encoding="utf-8") as f:
            words = [w.strip() for w in f]
    except OSError:
        return set()
    lower = {w for w in words if w[:1].islower()}
    return {w.lower() for w in words if w[:1].isupper() and w.lower() not in lower}


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("mode", choices=["split", "full"])
    ap.add_argument("out")
    ap.add_argument("--order", type=int, default=5)
    ap.add_argument("--min-count", type=int, default=2)
    ap.add_argument("--iters", type=int, default=8)
    ap.add_argument("--workers", type=int, default=6)
    opt = ap.parse_args()

    prons = load_cmudict()
    words = sorted(prons)
    if opt.mode == "split":
        train = [w for w in words if not held_out(w)]
        test = [w for w in words if held_out(w)]
        os.makedirs(opt.out, exist_ok=True)
        model = os.path.join(opt.out, "g2p.bin.gz")
        names = system_names()
        for name, sel in (("test.tsv", test), ("names.tsv", [w for w in test if w in names])):
            with open(os.path.join(opt.out, name), "w", encoding="utf-8") as f:
                for w in sel:
                    f.write(w + "\t" + "|".join(" ".join(p) for p in prons[w]) + "\n")
        print(f"held out {len(test)} of {len(words)} words", file=sys.stderr)
    else:
        train, model = words, opt.out
    pairs = [(w, p) for w in train for p in prons[w]]
    print(f"aligning {len(pairs)} pronunciations of {len(train)} words", file=sys.stderr)
    seqs = align(pairs, opt.iters, opt.workers)
    graphones, logp, bow = train_lm(seqs, opt.order, opt.min_count)
    export(model, opt.order, graphones, logp, bow)


if __name__ == "__main__":
    main()
