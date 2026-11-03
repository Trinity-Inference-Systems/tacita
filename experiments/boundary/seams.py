#!/usr/bin/env -S uv run --script
# /// script
# requires-python = ">=3.10"
# ///
"""Boundary census for asrlab stream hypotheses (experiments/results/boundary).

Each line needs "words" ([text, start s] per hypothesis word) and "cuts"
([time s, kind] per finalizing cut), as the boundary asrlab writes them.
Words are normalized like asrlab's plain WER (lower case, hyphens split,
punctuation dropped) and aligned to the reference by edit distance. An
error is placed at its hypothesis word's start (a deletion at the nearest
aligned hypothesis word before it, else after it) and counted as "at a
seam" when within --window seconds of a pause/forced/finish cut, or of a
long-pause cut, separately.

  uv run --script experiments/boundary/seams.py [--window 1] HYP.jsonl.gz ...
"""

import argparse
import gzip
import json
import re

PUNCT = re.compile(r"[^\w' ]+")


def norm(s):
    s = PUNCT.sub(" ", s.lower().replace("-", " ").replace("_", " "))
    return [w.strip("'") for w in s.split() if w.strip("'")]


def align(ref, hyp):
    """Edit-distance alignment: list of (op, ref_index, hyp_index)."""
    n, m = len(ref), len(hyp)
    d = [[0] * (m + 1) for _ in range(n + 1)]
    for i in range(n + 1):
        d[i][0] = i
    for j in range(m + 1):
        d[0][j] = j
    for i in range(1, n + 1):
        for j in range(1, m + 1):
            c = 0 if ref[i - 1] == hyp[j - 1] else 1
            d[i][j] = min(d[i - 1][j] + 1, d[i][j - 1] + 1, d[i - 1][j - 1] + c)
    ops, i, j = [], n, m
    while i or j:
        if i and j and d[i][j] == d[i - 1][j - 1] + (ref[i - 1] != hyp[j - 1]):
            ops.append(("C" if ref[i - 1] == hyp[j - 1] else "S", i - 1, j - 1))
            i, j = i - 1, j - 1
        elif i and d[i][j] == d[i - 1][j] + 1:
            ops.append(("D", i - 1, None))
            i -= 1
        else:
            ops.append(("I", None, j - 1))
            j -= 1
    return ops[::-1]


def census(path, window):
    opener = gzip.open if path.endswith(".gz") else open
    tot = {k: {"words": 0, "S": 0, "D": 0, "I": 0} for k in ("seam", "long", "rest")}
    cuts_by_kind = {}
    items = 0
    with opener(path, "rt") as f:
        for line in f:
            r = json.loads(line)
            items += 1
            hyp, times = [], []
            for text, at in r.get("words") or []:
                for w in norm(text):
                    hyp.append(w)
                    times.append(at)
            if not r.get("hyp"):
                hyp, times = [], []  # gated: the daemon would paste nothing
            cuts = r.get("cuts") or []
            for _, kind in cuts:
                cuts_by_kind[kind] = cuts_by_kind.get(kind, 0) + 1
            seam = [t for t, k in cuts if k != "long"]
            long = [t for t, k in cuts if k == "long"]

            def zone(t):
                if t is not None and any(abs(t - c) <= window for c in seam):
                    return "seam"
                if t is not None and any(abs(t - c) <= window for c in long):
                    return "long"
                return "rest"

            ops = align(norm(r["ref"]), hyp)
            last = None
            pending = []  # deletions before the first aligned hypothesis word
            for op, i, j in ops:
                t = times[j] if j is not None else last
                if j is not None:
                    last = times[j]
                    for p in pending:
                        tot[zone(last)]["D"] += 1
                        tot[zone(last)]["words"] += 1
                    pending = []
                if op == "D" and t is None:
                    pending.append(op)
                    continue
                z = zone(t)
                if op != "I":
                    tot[z]["words"] += 1
                if op != "C":
                    tot[z][op] += 1
            for p in pending:
                tot["rest"]["D"] += 1
                tot["rest"]["words"] += 1
    return items, cuts_by_kind, tot


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--window", type=float, default=1.0)
    ap.add_argument("files", nargs="+")
    a = ap.parse_args()
    for path in a.files:
        items, kinds, tot = census(path, a.window)
        cuts = " ".join(f"{k}={v}" for k, v in sorted(kinds.items()))
        print(f"{path}  items {items}  cuts {cuts or 'none'}  (±{a.window:g} s)")
        for z in ("seam", "long", "rest"):
            t = tot[z]
            e = t["S"] + t["D"] + t["I"]
            rate = 100 * e / t["words"] if t["words"] else 0.0
            print(f"  {z:5} ref words {t['words']:6}  errors {e:5}  ({rate:5.2f}%)  S/D/I {t['S']}/{t['D']}/{t['I']}")


if __name__ == "__main__":
    main()
