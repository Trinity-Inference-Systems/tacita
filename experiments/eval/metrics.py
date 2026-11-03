# /// script
# requires-python = ">=3.11"
# dependencies = ["whisper-normalizer==0.1.12", "kaldialign==0.12.0"]
# ///
"""Error breakdown for one system's hypotheses (asrlab -hyp JSON lines).

Reports, with errors summed over all items:
  plain    lowercase, punctuation dropped (asrlab's WER), split compounds not errors
  whisper  Whisper English normalizer, split compounds not errors (model cards)
  pc       case- and punctuation-sensitive: words keep their case and each
           punctuation mark is its own token, so a missing comma or a wrong
           capital is an error
with substitutions/deletions/insertions for each, plus two hallucination
proxies on plain text: words inserted where the reference is empty, and
runs of 3 or more consecutive inserted words.

With --terms FILE (one term per line, e.g. names or jargon), on plain text:
  term recall     term occurrences in the reference that the hypothesis has
  term precision  term occurrences in the hypothesis that the reference has
  B-WER / U-WER   errors on words belonging to a term vs on all other words
                  (Le et al. 2021): substitutions and deletions count against
                  the reference word, insertions against the inserted word.

usage: uv run --script experiments/eval/metrics.py [--refs MANIFEST.json ...] [--terms FILE] HYP.jsonl[.gz] ...
"""
import gzip
import json
import re
import sys

from kaldialign import align, edit_distance
from whisper_normalizer.english import EnglishTextNormalizer

whisper = EnglishTextNormalizer()
EPS = "\0"


def plain(s):
    return " ".join(re.sub(r"[^\w' ]+", " ", s.lower().replace("-", " ")).split())


def pc(s):
    return " ".join(re.findall(r"[\w']+|[^\w\s]", s))


def load(path, refs):
    with (gzip.open if path.endswith(".gz") else open)(path, "rt") as f:
        items = list(map(json.loads, f))
    for x in items:
        if "ref" not in x:
            if x["wav"] not in refs:
                sys.exit(f"{path}: no reference for {x['wav']}; pass the set's manifest with --refs")
            x["ref"] = refs[x["wav"]]
    return items


def wer(items, norm, merge):
    tot = {"sub": 0, "del": 0, "ins": 0, "ref_len": 0}
    for x in items:
        d = edit_distance(tuple(norm(x["ref"]).split()), tuple(norm(x["hyp"]).split()), merge_compounds=merge)
        for k in tot:
            tot[k] += d[k]
    e = tot["sub"] + tot["del"] + tot["ins"]
    return f"{100 * e / max(tot['ref_len'], 1):6.2f}%  words {tot['ref_len']}  sub/del/ins {tot['sub']}/{tot['del']}/{tot['ins']}"


def count_phrase(words, phrase):
    n = len(phrase)
    return sum(words[i:i + n] == phrase for i in range(len(words) - n + 1))


def report(path, refs, terms):
    items = load(path, refs)
    print(f"{path}  ({len(items)} items)")
    print(f"  plain    {wer(items, plain, True)}")
    print(f"  whisper  {wer(items, whisper, True)}")
    print(f"  pc       {wer(items, pc, False)}")
    empty_ins = runs = run_words = 0
    term_words = {w for t in terms for w in t}
    b = {"err": 0, "n": 0}
    u = {"err": 0, "n": 0}
    found = in_ref = in_hyp = 0
    for x in items:
        r, h = plain(x["ref"]).split(), plain(x["hyp"]).split()
        if not r:
            empty_ins += len(h)
        run = 0
        for rw, hw in align(r, h, EPS) + [("", "")]:
            if rw == EPS:
                run += 1
            else:
                if run >= 3:
                    runs += 1
                    run_words += run
                run = 0
            if rw == "" and hw == "":
                break
            if terms:
                word = hw if rw == EPS else rw
                side = b if word in term_words else u
                side["n"] += rw != EPS
                side["err"] += rw != hw
        for t in terms:
            cr, ch = count_phrase(r, t), count_phrase(h, t)
            found += min(cr, ch)
            in_ref += cr
            in_hyp += ch
    print(f"  hallucination: {empty_ins} words on empty references, {runs} runs of >=3 inserted words ({run_words} words)")
    if terms:
        print(f"  terms: recall {found}/{in_ref} = {100 * found / max(in_ref, 1):.1f}%  "
              f"precision {found}/{in_hyp} = {100 * found / max(in_hyp, 1):.1f}%")
        print(f"  B-WER {100 * b['err'] / max(b['n'], 1):6.2f}% ({b['err']}/{b['n']})  "
              f"U-WER {100 * u['err'] / max(u['n'], 1):6.2f}% ({u['err']}/{u['n']})")


args = sys.argv[1:]
refs, terms = {}, []
while args and args[0] in ("--refs", "--terms") and len(args) > 1:
    if args[0] == "--refs":
        refs.update((m["wav"], m["reference"]) for m in json.load(open(args[1])))
    else:
        terms = [t for t in (plain(line).split() for line in open(args[1])) if t]
    args = args[2:]
if not args:
    sys.exit(__doc__)
for p in args:
    report(p, refs, terms)
