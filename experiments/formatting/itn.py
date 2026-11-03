# /// script
# requires-python = ">=3.11"
# dependencies = ["whisper-normalizer==0.1.12", "kaldialign==0.12.0", "wetext==0.2.1"]
# ///
"""Number formatting on Parakeet Unified output: how often numbers come out as words, and
whether inverse text normalization (wetext's English ITN FSTs, the ones sherpa-onnx would load
as rule_fsts) or a few hand rules turn them into the digits the reference has, and at what cost.

Variants applied to the committed hypotheses (see sets.py):
  base        recognizer output unchanged
  wetext      wetext 0.2.1 Normalizer(lang="en", operator="itn"): tagger.fst, token reorder,
              verbalizer.fst; it leaves a space before punctuation it touched
  wetext-fix  wetext, then that space removed and numbers of 5+ digits grouped with commas
  r1          years spoken as pairs ("eighteen eighty nine") after in/since/by/of, and
              "<1-999> thousand [<1-999>]" -> digits (1889, 10,000)
  r2          r1 + every lowercase multi-word cardinal ("fifty three", "one hundred and twenty"),
              with a single number word joined to it by to/and/or ("sixteen to forty five");
              this is what internal/text.FormatNumbers implements (numfmt/ checks they agree)
  r3          r2 + lowercase single-word numbers from ten up ("ten", "sixty")
All rule variants skip capitalised number words and spans another number word touches (see
rules()).

Prints, per set: WER (pc, plain, whisper) per variant, utterances improved/worsened (pc),
rewrites fired; on the number slice (FLEURS utterances whose raw reference has a digit), each
reference number classified in the hypothesis as digits / words / other; and, everywhere,
reference number words (e.g. "seven ships") that the hypothesis had right and a variant broke.
With --write DIR, writes DIR/<set>-<variant>.jsonl.gz (ref = cased reference) for
wer_normalized.py and metrics.py.

usage (repository root): uv run --script experiments/formatting/itn.py [--write DIR] [--sets fleurs,dict,ami]
"""
import re
import sys
from string import ascii_letters

import sets

UNITS = {w: i for i, w in enumerate("zero one two three four five six seven eight nine".split())}
TEENS = {w: i + 10 for i, w in enumerate(
    "ten eleven twelve thirteen fourteen fifteen sixteen seventeen eighteen nineteen".split())}
TENS = {w: (i + 2) * 10 for i, w in enumerate("twenty thirty forty fifty sixty seventy eighty ninety".split())}
YEAR_PREP = {"in", "since", "by", "of"}
TOKEN = re.compile(r"[A-Za-z]+|[^A-Za-z]+")


def lt100(w, i):
    """(value, next index) for a cardinal below 100 starting at word i, else None."""
    if i >= len(w):
        return None
    if w[i] in TENS:
        if i + 1 < len(w) and w[i + 1] in UNITS and w[i + 1] != "zero":
            return TENS[w[i]] + UNITS[w[i + 1]], i + 2
        return TENS[w[i]], i + 1
    if w[i] in TEENS:
        return TEENS[w[i]], i + 1
    if w[i] in UNITS:
        return UNITS[w[i]], i + 1
    return None


def lt1000(w, i):
    p = lt100(w, i)
    if p and 0 < p[0] < 10 and p[1] < len(w) and w[p[1]] == "hundred":
        v, j = p[0] * 100, p[1] + 1
        k = j + 1 if j < len(w) and w[j] == "and" else j
        q = lt100(w, k)
        if q and q[0] > 0:
            return v + q[0], q[1]
        return v, j
    return p


def cardinal(w, i):
    """(value, next index, used 'thousand') for a cardinal below a million at word i."""
    p = lt1000(w, i)
    if not p:
        return None
    if p[0] > 0 and p[1] < len(w) and w[p[1]] == "thousand":
        v, j = p[0] * 1000, p[1] + 1
        k = j + 1 if j < len(w) and w[j] == "and" else j
        q = lt1000(w, k)
        if q and q[0] > 0:
            return v + q[0], q[1], True
        return v, j, True
    return p[0], p[1], False


def year(w, i):
    """(value, next index) for a year said as two pairs: eighteen eighty nine, nineteen oh five,
    twenty twenty, thirteen hundred."""
    if i + 1 >= len(w):
        return None
    hi = TEENS.get(w[i]) if w[i] in TEENS and w[i] != "ten" else (20 if w[i] == "twenty" else None)
    if hi is None:
        return None
    if w[i + 1] == "hundred":
        return hi * 100, i + 2
    if w[i + 1] == "oh" and i + 2 < len(w) and w[i + 2] in UNITS and w[i + 2] != "zero":
        return hi * 100 + UNITS[w[i + 2]], i + 3
    p = lt100(w, i + 1)
    if p and p[0] >= 10:
        return hi * 100 + p[0], p[1]
    return None


def fmt(v, grouped):
    return f"{v:,}" if grouped or v >= 10000 else str(v)


NUMBER_WORDS = set(UNITS) | set(TEENS) | set(TENS) | {"hundred", "thousand"}


RANGE = {"to", "and", "or"}


def rules(text, level):
    """Rewrite spoken numbers in text as digits; level 1, 2 or 3 as in the module docstring.
    Returns (text, rewrites). Only lowercase number words joined by one space or hyphen count,
    and a span is left alone when a number word touches it (a year said without a preposition,
    "nineteen eighty four", is not read as nineteen + 84; "One hundred and sixty eight" is not
    read as One hundred and 68). "<in|since|by> two thousand [and] N" is a year (2005, not
    2,005), and so is a year joined by to/or/and to one ("in 1990 to 2000"). From level 2, a
    single number word joined to a rewritten one by to/and/or is rewritten too, so a range
    keeps one style ("sixteen to forty five" -> 16 to 45)."""
    toks = TOKEN.findall(text)
    # words[k] = (token index, lowercase word or None when the word is capitalised)
    words = [(t, toks[t] if toks[t].islower() else None) for t in range(len(toks)) if toks[t][0] in ascii_letters]
    out, fired, k = list(toks), 0, 0

    def sep(x):  # separator after word x, joining it to word x+1
        return toks[words[x][0] + 1]

    def lower(x):
        return toks[words[x][0]].lower()

    def joined(a, b):  # words a..b-1 separated only by " " or "-"
        return all(sep(x) in (" ", "-") for x in range(a, b - 1))

    def number_touches(a, b):  # a number word (or "hundred and") right before word a, or one right after word b-1
        before = a > 0 and sep(a - 1) in (" ", "-") and (
            lower(a - 1) in NUMBER_WORDS
            or lower(a - 1) == "and" and a > 1 and sep(a - 2) == " " and lower(a - 2) in ("hundred", "thousand"))
        after = b < len(words) and sep(b - 1) in (" ", "-") and lower(b) in NUMBER_WORDS
        return before or after

    def lone(x):  # value of a lowercase single number word at x that no other number word touches
        c = cardinal(w, x)
        if c and c[1] == x + 1 and not number_touches(x, x + 1):
            return c[0]
        return None

    w = [x[1] for x in words]
    year_end = -1  # word index just past the last year rewritten
    while k < len(words):
        hit, year_hit = None, False
        prev = toks[words[k - 1][0]].lower() if k > 0 and sep(k - 1) == " " else None
        year_range = prev in RANGE and year_end == k - 1  # "in 1990 to <year>"
        y = year(w, k) if prev in YEAR_PREP or year_range else None
        if y and joined(k, y[1]) and not number_touches(k, y[1]):
            hit, year_hit = (str(y[0]), y[1]), True
        else:
            c = cardinal(w, k)
            if c and joined(k, c[1]) and not number_touches(k, c[1]):
                n = c[1] - k
                if c[2]:
                    year_hit = (prev in ("in", "since", "by") or year_range) and 1900 <= c[0] <= 2099
                    hit = (str(c[0]) if year_hit else fmt(c[0], True), c[1])
                elif level >= 2 and n >= 2:
                    hit = (fmt(c[0], False), c[1])
                elif level >= 3 and n == 1 and c[0] >= 10:
                    hit = (fmt(c[0], False), c[1])
        if not hit:
            k += 1
            continue
        e = hit[1]
        a, b = words[k][0], words[e - 1][0]
        out[a:b + 1] = [hit[0]] + [""] * (b - a)
        fired += 1
        if level >= 2 and not year_hit:
            x = k - 2  # "sixteen to" before the span
            if x >= 0 and lower(k - 1) in RANGE and sep(x) == " " and sep(k - 1) == " " \
                    and out[words[x][0]] == toks[words[x][0]] and (v := lone(x)) is not None:
                out[words[x][0]] = str(v)
            x = e + 1  # "to thirty" after the span
            if x < len(words) and lower(e) in RANGE and sep(e - 1) == " " and sep(e) == " " \
                    and (v := lone(x)) is not None:
                out[words[x][0]] = str(v)
                e = x + 1
        if year_hit:
            year_end = e
        k = e
    return "".join(out), fired


_wetext = None


def wetext(text, fix):
    global _wetext
    if _wetext is None:
        from wetext import Normalizer
        _wetext = Normalizer(lang="en", operator="itn")
    out = _wetext.normalize(text) if text.strip() else text
    if fix:
        out = re.sub(r" ([.,;:!?])", r"\1", out)
        out = re.sub(r"\b\d{5,}\b", lambda m: f"{int(m.group()):,}", out)
    return out, int(out != text)


VARIANTS = {
    "wetext": lambda s: wetext(s, False),
    "wetext-fix": lambda s: wetext(s, True),
    "r1": lambda s: rules(s, 1),
    "r2": lambda s: rules(s, 2),
    "r3": lambda s: rules(s, 3),
}
DIGITS = re.compile(r"\d[\d,]*(?:\.\d+)?")


def spoken_numbers(text):
    """Values of the number-word spans in text (any case), as (value, words)."""
    words = [t.lower() for t in TOKEN.findall(text) if t[0] in ascii_letters]
    found, k = [], 0
    while k < len(words):
        c = year(words, k) or cardinal(words, k)
        if c:
            found.append((c[0], " ".join(words[k:c[1]])))
            k = c[1]
        else:
            k += 1
    return found


def classify(ref, hyp):
    """For each digit number in the reference: 'digits' when the hypothesis has it in digits,
    'words' when it has it spoken, else 'other' (misheard or differently formed)."""
    hyp_digits = {d.replace(",", "") for d in DIGITS.findall(hyp)}
    hyp_words = {v for v, _ in spoken_numbers(hyp)}
    res = []
    for d in DIGITS.findall(ref):
        d = d.rstrip(",").replace(",", "")
        if d in hyp_digits:
            res.append("digits")
        elif "." not in d and int(d) in hyp_words:
            res.append("words")
        else:
            res.append("other")
    return res


def word_spans(text):
    return [s for _, s in spoken_numbers(text)]


def broken_words(ref, base, new):
    """Reference number words ('seven ships') the base hypothesis had and the variant lost."""
    b, n = " " + sets.plain(base) + " ", " " + sets.plain(new) + " "
    return [s for s in word_spans(ref) if f" {s} " in b and f" {s} " not in n]


def main():
    args = sys.argv[1:]
    out_dir, names = None, ["fleurs", "dict", "ami"]
    while args:
        if args[0] == "--write":
            out_dir, args = args[1], args[2:]
        elif args[0] == "--sets":
            names, args = args[1].split(","), args[2:]
        else:
            sys.exit(__doc__)
    for name in names:
        rows = sets.load(name)
        fired = {}
        for v, f in VARIANTS.items():
            fired[v] = 0
            for r in rows:
                r[v], n = f(r["hyp"])
                fired[v] += n
        groups = [(name, rows)]
        if name == "fleurs":
            groups.append(("fleurs-slice", [r for r in rows if DIGITS.search(r["ref"])]))
        for gname, g in groups:
            print(f"\n## {gname} ({len(g)} items)")
            print("| variant | PC-WER | plain WER | whisper WER | pc better / worse utts | rewrites | ref number words broken |")
            print("|---|---|---|---|---|---|---|")
            for v in ["hyp"] + list(VARIANTS):
                cells = [f"{sets.wer(g, n, v)[0]:.2f}%" for n in ("pc", "plain", "whisper")]
                better = worse = fires = 0
                broken = []
                if v != "hyp":
                    for r in g:
                        a, b = sets.errors(r["ref"], r["hyp"], "pc")[0], sets.errors(r["ref"], r[v], "pc")[0]
                        better, worse = better + (b < a), worse + (b > a)
                        fires += r[v] != r["hyp"]
                        broken += broken_words(r["ref"], r["hyp"], r[v])
                print(f"| {'base' if v == 'hyp' else v} | " + " | ".join(cells)
                      + (f" | {better} / {worse} | {fires} utts | {len(broken)} {sorted(set(broken))[:8]} |" if v != "hyp" else " | | | |"))
            if gname == "fleurs-slice":
                print("\nreference digit numbers, as written in the hypothesis:")
                print("| variant | digits | words | other | utts with any number in words |")
                print("|---|---|---|---|---|")
                for v in ["hyp"] + list(VARIANTS):
                    c = {"digits": 0, "words": 0, "other": 0}
                    anyw = 0
                    for r in g:
                        cl = classify(r["ref"], r[v])
                        for x in cl:
                            c[x] += 1
                        anyw += "words" in cl
                    print(f"| {'base' if v == 'hyp' else v} | {c['digits']} | {c['words']} | {c['other']} | {anyw} |")
        if out_dir:
            for v in ["hyp"] + list(VARIANTS):
                sets.write(f"{out_dir}/{name}-{'base' if v == 'hyp' else v}.jsonl.gz", rows, v)


if __name__ == "__main__":
    main()
