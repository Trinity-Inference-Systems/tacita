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

usage: uv run --script experiments/eval/wer_normalized.py [--refs MANIFEST.json ...] A.jsonl B.jsonl [A2.jsonl B2.jsonl ...]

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


def compare(path_a, path_b, refs):
    a, b = load(path_a, refs), load(path_b, refs)
    keys = [k for k in a if k in b]  # a subset run is scored on its own items only
    assert all(a[k]["ref"] == b[k]["ref"] for k in keys), "references differ"
    a, b = [a[k] for k in keys], [b[k] for k in keys]
    print(f"{path_a}  vs  {path_b}  ({len(keys)} shared items)")
    for label, norm in (("plain", plain), ("whisper", whisper)):
        refs = [norm(x["ref"]) for x in a]
        ea, words, oa = counts(refs, [norm(x["hyp"]) for x in a])
        eb, _, ob = counts(refs, [norm(x["hyp"]) for x in b])
        n = words.sum()
        idx = np.random.default_rng(0).integers(0, len(words), size=(10000, len(words)))
        diff = (ea[idx].sum(1) - eb[idx].sum(1)) / words[idx].sum(1)
        lo, hi = np.percentile(diff, [2.5, 97.5]) * 100
        print(f"  {label:8s} A {100 * ea.sum() / n:6.2f}%  B {100 * eb.sum() / n:6.2f}%  "
              f"A-B {100 * (ea.sum() - eb.sum()) / n:+.2f} [95% {lo:+.2f}, {hi:+.2f}]  words {n}  "
              f"items A better {int((ea < eb).sum())}, B better {int((eb < ea).sum())}  "
              f"sub/del/ins A {'/'.join(map(str, oa))} B {'/'.join(map(str, ob))}")


args = sys.argv[1:]
refs = {}
while args[:1] == ["--refs"] and len(args) > 1:
    refs.update((m["wav"], m["reference"]) for m in json.load(open(args[1])))
    args = args[2:]
if len(args) < 2 or len(args) % 2:
    sys.exit(__doc__)
for i in range(0, len(args), 2):
    compare(args[i], args[i + 1], refs)
