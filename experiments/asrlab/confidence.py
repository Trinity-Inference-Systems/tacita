# /// script
# requires-python = ">=3.11"
# dependencies = ["numpy"]
# ///
"""Can the recognizer's own token probabilities flag its word errors?

Reads asrlab oracle hypotheses (-hyp lines with "tokens" and "logprobs"),
groups tokens into words (a token starting with a space starts a word;
punctuation-only tokens are skipped), scores each word by its minimum and
mean token probability, aligns the hypothesis words to the reference
(plain normalization: lowercase, no punctuation, hyphens split) and labels
each hypothesis word correct or wrong (substituted or inserted). Deleted
reference words have no hypothesis word, so no score can flag them; their
share is reported.

Prints, per file and score: ROC AUC for "low score = error", and precision
and recall of flagging words below a few probability thresholds.

usage: uv run --script experiments/asrlab/confidence.py HYP.jsonl[.gz] ...
"""
import gzip
import json
import math
import re
import sys

import numpy as np


def plain(s):
    return re.sub(r"[^\w' ]+", " ", s.lower().replace("-", " ")).split()


def words(tokens, logprobs):
    """(normalized word, min prob, mean prob) per hypothesis word."""
    out, cur, lps = [], "", []

    def flush():
        if lps:
            p = [math.exp(x) for x in lps]
            for w in plain(cur):
                out.append((w.strip("'"), min(p), sum(p) / len(p)))

    for t, lp in zip(tokens, logprobs):
        if t.startswith(" "):
            flush()
            cur, lps = t, []
        elif not re.search(r"\w", t):
            continue  # punctuation: not part of any word's score
        else:
            cur += t
        lps.append(lp)
    flush()
    return [w for w in out if w[0]]


def align(ref, hyp):
    """Per hypothesis word, True when it matches its aligned reference word;
    and the number of deleted reference words."""
    n, m = len(ref), len(hyp)
    d = np.zeros((n + 1, m + 1), dtype=int)
    d[:, 0] = range(n + 1)
    d[0, :] = range(m + 1)
    for i in range(1, n + 1):
        for j in range(1, m + 1):
            d[i, j] = min(d[i - 1, j] + 1, d[i, j - 1] + 1, d[i - 1, j - 1] + (ref[i - 1] != hyp[j - 1]))
    ok, dels, i, j = [False] * m, 0, n, m
    while i > 0 or j > 0:
        if i > 0 and j > 0 and d[i, j] == d[i - 1, j - 1] + (ref[i - 1] != hyp[j - 1]):
            ok[j - 1] = ref[i - 1] == hyp[j - 1]
            i, j = i - 1, j - 1
        elif j > 0 and d[i, j] == d[i, j - 1] + 1:
            j -= 1  # insertion: stays False
        else:
            dels += 1
            i -= 1
    return ok, dels


def auc(score, err):
    """P(score of a wrong word < score of a correct word), ties half."""
    s_err, s_ok = score[err], np.sort(score[~err])
    if not len(s_err) or not len(s_ok):
        return float("nan")
    left = np.searchsorted(s_ok, s_err, side="left")
    right = np.searchsorted(s_ok, s_err, side="right")
    above = len(s_ok) - right
    return (above + 0.5 * (right - left)).sum() / (len(s_ok) * len(s_err))


def report(path):
    with (gzip.open if path.endswith(".gz") else open)(path, "rt") as f:
        items = [json.loads(x) for x in f]
    mins, means, errs, dels, refw = [], [], [], 0, 0
    for it in items:
        if "logprobs" not in it:
            sys.exit(f"{path}: no token log-probabilities (asrlab oracle -hyp)")
        ws = words(it["tokens"], it["logprobs"])
        ref = [w.strip("'") for w in plain(it["ref"])]
        ok, d = align(ref, [w[0] for w in ws])
        dels += d
        refw += len(ref)
        for (w, mn, me), good in zip(ws, ok):
            mins.append(mn)
            means.append(me)
            errs.append(not good)
    mins, means, errs = np.array(mins), np.array(means), np.array(errs)
    print(f"{path}: {len(items)} items, {len(errs)} hypothesis words, {errs.sum()} wrong "
          f"({100 * errs.mean():.2f}%), {dels} deleted reference words of {refw} "
          f"({100 * dels / refw:.2f}%; no word score can flag them)")
    for name, s in (("min", mins), ("mean", means)):
        print(f"  {name} token probability: AUC {auc(s, errs):.3f}")
        for th in (0.5, 0.7, 0.8, 0.9, 0.95):
            flag = s < th
            tp = (flag & errs).sum()
            prec = tp / flag.sum() if flag.sum() else float("nan")
            print(f"    flag < {th:.2f}: {flag.sum():5d} words flagged ({100 * flag.mean():5.2f}%), "
                  f"precision {100 * prec:5.1f}%, recall {100 * tp / max(errs.sum(), 1):5.1f}% of wrong words")


for p in sys.argv[1:] or sys.exit(__doc__):
    report(p)
