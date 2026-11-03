# /// script
# requires-python = ">=3.11"
# dependencies = ["wordfreq==3.1.1", "whisper-normalizer==0.1.12", "kaldialign==0.12.0"]
# ///
"""Helpers for the phonetic known-word experiments (experiments/results/phonetic).

  uv run --script experiments/phonetic/eval.py vocab [--zipf Z] [--refs MANIFEST] OUT.json HYP.jsonl.gz...
      the oracle vocabulary: every reference word of four or more letters
      rarer than Z on wordfreq's Zipf scale (3.0 = once per million words),
      as a words.json object with empty sounds-like values
  uv run --script experiments/phonetic/eval.py score [--refs MANIFEST] [--vocab VOCAB.json] BEFORE AFTER
      reference words the change fixed and broke (Whisper normalization,
      word-level alignment per item), overall and for vocabulary words
  uv run --script experiments/phonetic/eval.py occurs [--refs MANIFEST] VOCAB.json HYP.jsonl.gz...
      vocabulary entries that occur in the references (a control vocabulary
      must have none)
"""
import argparse
import gzip
import json
import re
import sys

from kaldialign import align
from whisper_normalizer.english import EnglishTextNormalizer
from wordfreq import zipf_frequency

whisper = EnglishTextNormalizer()
EPS = "*"


def load(path, refs):
    opener = gzip.open if path.endswith(".gz") else open
    out = []
    with opener(path, "rt", encoding="utf-8") as f:
        for line in f:
            line = line.strip()
            if not line or line.startswith("#"):
                continue
            rec = json.loads(line)
            ref = rec.get("ref", refs.get(rec["wav"]))
            if ref is None:
                sys.exit(f"{path}: no reference for {rec['wav']}")
            out.append((rec["wav"], ref, rec.get("hyp", "")))
    return out


def manifest_refs(paths):
    refs = {}
    for p in paths or []:
        with open(p, encoding="utf-8") as f:
            for item in json.load(f):
                refs[item["wav"]] = item.get("reference", item.get("text", ""))
    return refs


def words(text):
    return re.findall(r"[^\W\d_]+(?:'[^\W\d_]+)*", text.lower())


def cmd_vocab(opt):
    refs = manifest_refs(opt.refs)
    vocab = set()
    for path in opt.hyps:
        for _, ref, _ in load(path, refs):
            for w in words(ref):
                if len(w) >= 4 and "'" not in w and zipf_frequency(w, "en") < opt.zipf:
                    vocab.add(w)
    with open(opt.out, "w", encoding="utf-8") as f:
        json.dump({w: "" for w in sorted(vocab)}, f, indent=0, sort_keys=True)
        f.write("\n")
    print(f"{len(vocab)} words rarer than Zipf {opt.zipf} -> {opt.out}")


def status(ref, hyp):
    """Per reference word: True when aligned to an identical hypothesis word."""
    r, h = ref.split(), hyp.split()
    out = []
    for a, b in align(r, h, EPS):
        if a != EPS:
            out.append(a == b)
    return r, out


def cmd_score(opt):
    refs = manifest_refs(opt.refs)
    vocab = set()
    if opt.vocab:
        with open(opt.vocab, encoding="utf-8") as f:
            vocab = {w.lower() for w in json.load(f)}
    before = load(opt.before, refs)
    after = {wav: hyp for wav, _, hyp in load(opt.after, refs)}
    tot = {"all": [0, 0, 0], "vocab": [0, 0, 0]}  # words, fixed, broken
    errs_before = errs_after = 0
    changed_items = better = worse = 0
    examples = []
    for wav, ref, hyp_a in before:
        hyp_b = after[wav]
        nref = whisper(ref)
        ra, sa = status(nref, whisper(hyp_a))
        _, sb = status(nref, whisper(hyp_b))
        fixed = [w for w, a, b in zip(ra, sa, sb) if not a and b]
        broken = [w for w, a, b in zip(ra, sa, sb) if a and not b]
        for key, sel in (("all", lambda w: True), ("vocab", lambda w: w in vocab)):
            tot[key][0] += sum(1 for w in ra if sel(w))
            tot[key][1] += sum(1 for w in fixed if sel(w))
            tot[key][2] += sum(1 for w in broken if sel(w))
        errs_before += sa.count(False)
        errs_after += sb.count(False)
        if hyp_a != hyp_b:
            changed_items += 1
            if len(fixed) > len(broken):
                better += 1
            elif len(broken) > len(fixed):
                worse += 1
            examples.append((wav, fixed, broken))
    print(f"items {len(before)}, changed {changed_items}: better {better}, worse {worse}, "
          f"neither {changed_items - better - worse}")
    for key in ("all", "vocab"):
        n, f, b = tot[key]
        if n:
            print(f"  {key:5s} reference words {n}: fixed {f}, broken {b}")
    print(f"  reference words not matched exactly: {errs_before} -> {errs_after}")
    if opt.examples:
        for wav, fixed, broken in examples:
            print(f"    {wav.rsplit('/', 1)[-1]}: fixed {fixed} broken {broken}")


def cmd_occurs(opt):
    refs = manifest_refs(opt.refs)
    with open(opt.vocab, encoding="utf-8") as f:
        terms = list(json.load(f))
    texts = [" " + " ".join(words(ref)) + " " for path in opt.hyps for _, ref, _ in load(path, refs)]
    hits = {}
    for t in terms:
        norm = " " + " ".join(words(t)) + " "
        if norm.strip():
            n = sum(1 for x in texts if norm in x)
            if n:
                hits[t] = n
    print(f"{len(terms)} terms, {len(hits)} occur in {len(texts)} references: {hits}")


def main():
    ap = argparse.ArgumentParser()
    sub = ap.add_subparsers(dest="cmd", required=True)
    v = sub.add_parser("vocab")
    v.add_argument("--zipf", type=float, default=3.0)
    v.add_argument("--refs", action="append")
    v.add_argument("out")
    v.add_argument("hyps", nargs="+")
    s = sub.add_parser("score")
    s.add_argument("--refs", action="append")
    s.add_argument("--vocab")
    s.add_argument("--examples", action="store_true")
    s.add_argument("before")
    s.add_argument("after")
    o = sub.add_parser("occurs")
    o.add_argument("--refs", action="append")
    o.add_argument("vocab")
    o.add_argument("hyps", nargs="+")
    opt = ap.parse_args()
    {"vocab": cmd_vocab, "score": cmd_score, "occurs": cmd_occurs}[opt.cmd](opt)


if __name__ == "__main__":
    main()
