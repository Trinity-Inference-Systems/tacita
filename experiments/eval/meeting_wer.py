"""Speaker-agnostic WER of meeting hypotheses against AMI segment references.

Both sides are joined in time order, so overlapped speech costs both
systems alike; use it to compare pipelines, not as an absolute score.

usage: python3 meeting_wer.py ref.json hyp.txt [hyp.txt ...]
"""
import json
import re
import sys


def norm(s):
    s = s.upper().replace("-", " ")
    s = re.sub(r"[^A-Z0-9' ]+", " ", s)
    return [w.strip("'") for w in s.split() if w.strip("'")]


def edits(ref, hyp):
    prev = list(range(len(hyp) + 1))
    for i in range(1, len(ref) + 1):
        cur = [i] + [0] * len(hyp)
        for j in range(1, len(hyp) + 1):
            cur[j] = min(prev[j] + 1, cur[j - 1] + 1, prev[j - 1] + (ref[i - 1] != hyp[j - 1]))
        prev = cur
    return prev[-1]


ref = []
for r in json.load(open(sys.argv[1])):
    ref += norm(r["text"])
for path in sys.argv[2:]:
    hyp = norm(open(path).read())
    e = edits(ref, hyp)
    print(f"{path}: WER {100 * e / len(ref):.1f}% ({e}/{len(ref)}), hyp words {len(hyp)}")
