# /// script
# requires-python = ">=3.11"
# dependencies = ["whisper-normalizer==0.1.12", "kaldialign==0.12.0", "cmudict==1.0.32"]
# ///
"""Homophone substitutions in Parakeet Unified output, and a few context rules to fix them.

--mine: align each committed hypothesis set (sets.py: fleurs, dict, ami) with its reference
after plain normalization (lowercase, punctuation dropped, apostrophes kept) and list the
substitutions whose two words share a CMUdict pronunciation (homophone) or differ by one
phoneme (near), most frequent first, with counts per set.

default: apply each rule in RULES alone, then all together, to every set's hypotheses and
count, per utterance, whether plain errors went down (fixed) or up (broken).

usage (repository root): uv run --script experiments/formatting/homophones.py [--mine N]
"""
import collections
import re
import sys

import cmudict
from kaldialign import align

import sets

EPS = "\0"
pron = cmudict.dict()


def phones(w):
    return {tuple(p.rstrip("012") for p in seq) for seq in pron.get(w, [])}


def edit1(a, b):
    if abs(len(a) - len(b)) > 1:
        return False
    if len(a) == len(b):
        return sum(x != y for x, y in zip(a, b)) == 1
    s, t = (a, b) if len(a) < len(b) else (b, a)
    return any(t[:i] + t[i + 1:] == s for i in range(len(t)))


def kind(r, h):
    pr, ph = phones(r), phones(h)
    if pr & ph:
        return "homophone"
    if any(edit1(a, b) for a in pr for b in ph):
        return "near"
    return None


FILLERS = {"uh", "um", "mm", "hmm", "mhm", "ah", "oh", "m", "er", "erm", "huh"}


def mine(limit):
    """Substitutions are classed, first match wins: filler (either word is a filler), spelling
    (the Whisper normalizer maps both words to the same text: travellers/travelers, ok/okay),
    homophone, near."""
    counts = {}
    for name in sets.FILES:
        c = collections.Counter()
        for row in sets.load(name):
            for r, h in align(sets.plain(row["ref"]).split(), sets.plain(row["hyp"]).split(), EPS):
                if r != EPS and h != EPS and r != h:
                    k = kind(r, h)
                    if k and (r in FILLERS or h in FILLERS):
                        k = "filler"
                    elif k and sets.whisper(r) == sets.whisper(h):
                        k = "spelling"
                    if k:
                        c[(k, r, h)] += 1
        counts[name] = c
    total = collections.Counter()
    for c in counts.values():
        total.update(c)
    print("| class | reference | hypothesis | " + " | ".join(sets.FILES) + " |")
    print("|---|---|---|" + "---|" * len(sets.FILES))
    for (k, r, h), _ in total.most_common(limit):
        print(f"| {k} | {r} | {h} | " + " | ".join(str(counts[n][(k, r, h)]) for n in sets.FILES) + " |")
    print()
    print("| set | " + " | ".join(("filler", "spelling", "homophone", "near")) + " |")
    print("|---|---|---|---|---|")
    for n, c in counts.items():
        print(f"| {n} | " + " | ".join(str(sum(v for (k, _, _), v in c.items() if k == cls))
                                       for cls in ("filler", "spelling", "homophone", "near")) + " |")


def show(pairs):
    """Print each listed substitution (ref>hyp) with three words of hypothesis context."""
    want = {tuple(p.split(">")) for p in pairs}
    for name in sets.FILES:
        for row in sets.load(name):
            al = align(sets.plain(row["ref"]).split(), sets.plain(row["hyp"]).split(), EPS)
            for i, (r, h) in enumerate(al):
                if (r, h) in want:
                    ctx = " ".join(x[1] for x in al[max(0, i - 3):i + 4] if x[1] != EPS)
                    print(f"{name}: {r}>{h}: ...{ctx}...")


def keep_case(old, new):
    return new[:1].upper() + new[1:] if old[:1].isupper() else new


def rule(name, pattern, replacement):
    """replacement: string template or function of the match; the case of the first letter is kept."""
    rx = re.compile(pattern, re.IGNORECASE)

    def rep(m):
        new = replacement(m) if callable(replacement) else m.expand(replacement)
        return keep_case(m.group(0), new)
    return name, rx, rep


NUM = {w: i for i, w in enumerate("zero one two three four five six seven eight nine ten".split())}


def range_to(m):
    a, b = NUM[m.group(1).lower()], NUM[m.group(2).lower()]
    return f"{m.group(1)} to {m.group(2)}" if a < b and b > 2 else m.group(0)


NUMS = "|".join(NUM)
# (name, pattern, replacement); patterns see the recognizer's cased, punctuated text. The first
# fixes the one context-fixable homophone error observed (FLEURS "one two three related adult
# males", reference "one to three"); the rest are the textbook English confusions, as a test of
# what a fixed rule list does on this recognizer's output.
RULES = [
    rule("N two M -> N to M", rf"\b({NUMS}) two ({NUMS})\b", range_to),
    rule("to ADJ -> too ADJ", r"\bto (much|late|early|big|small|expensive|difficult|challenging|hard|bad)\b",
         r"too \1"),
    rule("COMPARATIVE then -> than",
         r"\b(more|less|better|worse|rather|fewer|greater|larger|smaller|bigger|higher|lower|faster|slower"
         r"|longer|shorter|older|younger|easier|harder) then\b", r"\1 than"),
    rule("its a/not/been -> it's", r"\bits (a|an|not|been|going|just|really|very|so|also|time)\b", r"it's \1"),
    rule("it's own -> its own", r"\bit's own\b", "its own"),
    rule("MODAL of -> have", r"\b(could|would|should|must|might) of\b", r"\1 have"),
    rule("your welcome/right -> you're", r"\byour (welcome|right|going|not|gonna)\b", r"you're \1"),
    rule("their/they're is -> there is", r"\b(their|they're) (is|was)\b", r"there \2"),
    rule("there/they're own -> their own", r"\b(there|they're) own\b", "their own"),
    rule("PRONOUN no that/what -> know", r"\b(i|you|we|they) no (that|what|how|why|where|if|about)\b",
         r"\1 know \2"),
]


def apply(text, rules):
    for _, pat, rep in rules:
        text = pat.sub(rep, text)
    return text


def evaluate():
    data = {name: sets.load(name) for name in sets.FILES}
    examples = []
    print("| rule | set | fired (utts) | fixed | broken | plain errors before → after |")
    print("|---|---|---|---|---|---|")
    for label, rules in [(r[0], [r]) for r in RULES] + [("all", RULES)]:
        for name, rows in data.items():
            fired = fixed = broken = before = after = 0
            for row in rows:
                new = apply(row["hyp"], rules)
                if new == row["hyp"]:
                    continue
                fired += 1
                a = sets.errors(row["ref"], row["hyp"], "plain")[0]
                b = sets.errors(row["ref"], new, "plain")[0]
                fixed, broken, before, after = fixed + (b < a), broken + (b > a), before + a, after + b
                if label != "all":
                    verdict = "fixed" if b < a else "broken" if b > a else "neutral"
                    examples.append(f"- {label} [{name}, {verdict}]: hyp “{row['hyp']}” → “{new}”; ref “{row['ref']}”")
            print(f"| {label} | {name} | {fired} | {fixed} | {broken} | {before} → {after} |")
    print("\nEvery firing:")
    print("\n".join(examples))


if __name__ == "__main__":
    if sys.argv[1:2] == ["--mine"]:
        mine(int(sys.argv[2]))
    elif sys.argv[1:2] == ["--show"]:
        show(sys.argv[2:])
    else:
        evaluate()
