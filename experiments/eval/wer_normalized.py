# /// script
# requires-python = ">=3.11"
# dependencies = ["whisper-normalizer==0.1.12", "kaldialign==0.12.0", "numpy"]
# ///
"""Compare two systems' hypotheses (asrlab -hyp JSON lines) on the same items.

"whisper" scores the way NVIDIA's model cards and the Open ASR Leaderboard
do: both texts go through Whisper's English normalizer (spelling variants,
numbers, fillers, punctuation), split compounds ("white paper" against
"whitepaper") are not errors, and errors are summed over all items, so
words inserted where the reference is empty count too. "plain" only
lowercases and drops punctuation, as asrlab's own WER does. The confidence
interval of the difference comes from a paired bootstrap over items.

usage: uv run --script experiments/eval/wer_normalized.py [options] A.jsonl B.jsonl [A2.jsonl B2.jsonl ...]

options:
  --refs MANIFEST.json  references for items without a "ref" field (repeatable)
  --block REGEX         cluster bootstrap: resample groups of items keyed by the
                        first capture group of REGEX on the wav path (items that
                        do not match form their own group)
  --list-degraded N     print up to N items where B is worse than A (whisper
                        normalization unless --norm), worst first
  --norm plain|whisper  normalization for --list-degraded and --gate (default whisper)
  --gate ABS,REL        exit 1 if B's WER exceeds A's by more than ABS points
                        AND more than REL relative (0.05 = 5%) on any pair

Files may be gzipped, as in experiments/results/models. Items without a
"ref" field (the archived GigaSpeech runs, whose terms do not allow
republishing its transcripts) take their reference from a --refs
manifest, such as the local GigaSpeech export's manifest.json.
"""
import gzip
import json
import re
import sys

import numpy as np
from kaldialign import edit_distance
from whisper_normalizer.english import EnglishTextNormalizer

whisper = EnglishTextNormalizer()


def plain(s):
    return " ".join(re.sub(r"[^\w' ]+", " ", s.lower().replace("-", " ")).split())


NORMS = {"plain": plain, "whisper": whisper}


def counts(refs, hyps):
    """Per-item errors and reference lengths, plus sub/del/ins totals."""
    errs, words, ops = [], [], np.zeros(3, dtype=int)
    for r, h in zip(refs, hyps):
        d = edit_distance(tuple(r.split()), tuple(h.split()), merge_compounds=True)
        errs.append(d["total"])
        words.append(d["ref_len"])
        ops += (d["sub"], d["del"], d["ins"])
    return np.array(errs), np.array(words), ops


def load(path, refs):
    with (gzip.open if path.endswith(".gz") else open)(path, "rt") as f:
        items = {x["wav"]: x for x in map(json.loads, f)}
    for wav, x in items.items():
        if "ref" not in x:
            if wav not in refs:
                sys.exit(f"{path}: no reference for {wav}; pass the set's manifest with --refs")
            x["ref"] = refs[wav]
    return items


def groups(keys, block):
    """Item indices per bootstrap unit: one per item, or one per regex group."""
    if block is None:
        return [np.array([i]) for i in range(len(keys))]
    rx, by = re.compile(block), {}
    for i, k in enumerate(keys):
        m = rx.search(k)
        by.setdefault(m.group(1) if m else k, []).append(i)
    return [np.array(v) for v in by.values()]


def bootstrap(ea, eb, words, units):
    """95% interval of (A-B)/words, resampling units with replacement."""
    ua = np.array([ea[u].sum() for u in units])
    ub = np.array([eb[u].sum() for u in units])
    uw = np.array([words[u].sum() for u in units])
    idx = np.random.default_rng(0).integers(0, len(units), size=(10000, len(units)))
    diff = (ua[idx].sum(1) - ub[idx].sum(1)) / np.maximum(uw[idx].sum(1), 1)
    return np.percentile(diff, [2.5, 97.5]) * 100


def compare(path_a, path_b, refs, opt):
    a, b = load(path_a, refs), load(path_b, refs)
    keys = [k for k in a if k in b]  # a subset run is scored on its own items only
    assert all(a[k]["ref"] == b[k]["ref"] for k in keys), "references differ"
    a, b = [a[k] for k in keys], [b[k] for k in keys]
    units = groups(keys, opt["block"])
    print(f"{path_a}  vs  {path_b}  ({len(keys)} shared items)")
    if opt["block"]:
        print(f"  block bootstrap over {len(units)} groups of /{opt['block']}/")
    gate_fail = False
    for label, norm in NORMS.items():
        refs_n = [norm(x["ref"]) for x in a]
        ha, hb = [norm(x["hyp"]) for x in a], [norm(x["hyp"]) for x in b]
        ea, words, oa = counts(refs_n, ha)
        eb, _, ob = counts(refs_n, hb)
        n = words.sum()
        lo, hi = bootstrap(ea, eb, words, units)
        print(f"  {label:8s} A {100 * ea.sum() / n:6.2f}%  B {100 * eb.sum() / n:6.2f}%  "
              f"A-B {100 * (ea.sum() - eb.sum()) / n:+.2f} [95% {lo:+.2f}, {hi:+.2f}]  words {n}  "
              f"items A better {int((ea < eb).sum())}, B better {int((eb < ea).sum())}  "
              f"sub/del/ins A {'/'.join(map(str, oa))} B {'/'.join(map(str, ob))}")
        if label != opt["norm"]:
            continue
        if opt["degraded"]:
            worse = sorted((i for i in range(len(keys)) if eb[i] > ea[i]), key=lambda i: ea[i] - eb[i])
            print(f"  degraded items ({label}): {len(worse)}, showing {min(len(worse), opt['degraded'])}")
            for i in worse[:opt["degraded"]]:
                print(f"    {keys[i]}  errors A {ea[i]} B {eb[i]}\n      ref: {refs_n[i]}\n      A:   {ha[i]}\n      B:   {hb[i]}")
        if opt["gate"]:
            wa, wb = 100 * ea.sum() / n, 100 * eb.sum() / n
            d = wb - wa
            rel = d / wa if wa else (float("inf") if d > 0 else 0.0)
            fail = d > opt["gate"][0] and rel > opt["gate"][1]
            gate_fail |= fail
            print(f"  gate ({label}): B-A {d:+.2f} points, {100 * rel:+.1f}% relative; "
                  f"limit {opt['gate'][0]} points and {100 * opt['gate'][1]:.1f}% -> {'FAIL' if fail else 'PASS'}")
    return gate_fail


args = sys.argv[1:]
refs = {}
opt = {"block": None, "degraded": 0, "norm": "whisper", "gate": None}
while args and args[0].startswith("--") and len(args) > 1:
    flag, val, args = args[0], args[1], args[2:]
    if flag == "--refs":
        refs.update((m["wav"], m["reference"]) for m in json.load(open(val)))
    elif flag == "--block":
        opt["block"] = val
    elif flag == "--list-degraded":
        opt["degraded"] = int(val)
    elif flag == "--norm" and val in NORMS:
        opt["norm"] = val
    elif flag == "--gate":
        opt["gate"] = tuple(map(float, val.split(",")))
    else:
        sys.exit(__doc__)
if len(args) < 2 or len(args) % 2:
    sys.exit(__doc__)
failed = [compare(args[i], args[i + 1], refs, opt) for i in range(0, len(args), 2)]
sys.exit(1 if any(failed) else 0)
