# Number formatting (ITN) and homophone rules

Two rows of the research plan (`runs/20261102-dictation-wer/sections/12-plan.md`, "Measure next"):

- **Formatting:** sherpa-onnx `rule_fsts` ITN (WeTextProcessing English) or rule-based formatting on normalized tokens.
- **Built-in homophone replacer with ≤ 10 English rules.**

Questions: (1) How often does Parakeet Unified leave a number as words where the reference has digits? (2) Does an English ITN FST that sherpa-onnx can load fix this? If not, do a few hand rules, and what do they break? (3) Which homophone substitutions does the recognizer actually make? Would ≤ 10 context rules fix any of them without breaking correct text?

## Data and method

All scoring is offline on committed hypotheses. Nothing here re-decodes, except the one sherpa-onnx `rule_fsts` check. `experiments/formatting/sets.py` loads three sets. Each has a cased, punctuated reference, so PC-WER is meaningful:

| set | hypotheses | reference |
|---|---|---|
| fleurs (647 utts) | `gpu/oracle-fleurs-sherpa-unified.jsonl.gz` (one pass, Parakeet Unified int8, sherpa-onnx) | `raw` field of `data/dictation-bench/utt/manifest.json` |
| dict (24 dictations) | `gpu/stream0-dict-sherpa-unified-norm.jsonl.gz` (production `transcript.Stream`) | raw FLEURS text of each dictation's `sources`, joined (checked: their `norm` texts joined equal the committed reference) |
| ami (12,643 clips) | `models/ami-ihm-unified.jsonl.gz` | the cased AMI reference |

**Number slice:** the 122 FLEURS utterances whose raw reference contains a digit. They hold 184 digit numbers.

Metrics:

- **PC-WER:** case- and punctuation-sensitive, the same as `experiments/eval/metrics.py`.
- **plain:** lowercase, punctuation dropped.
- **whisper:** Whisper English normalizer.

The Whisper normalizer turns number words into digits on both sides, so pure number formatting cannot change whisper WER. Only PC-WER and plain WER can show it. The gate is `experiments/eval/wer_normalized.py --gate 0,0` (paired bootstrap; `--norm whisper` and `--norm plain`).

The numbers below are from runs made after the 22:03 machine freeze. All earlier outputs were discarded.

## 1. Numbers on the FLEURS slice

Parakeet Unified already writes most numbers as digits. A reference digit number is counted as **digits** when the hypothesis has the same digits, **words** when the hypothesis says the same value in words, and **other** when it is misheard or written in another form (e.g. "20s" vs "twenties", "70km/h" vs "70 kilometers per hour").

| variant | digits | words | other | utts with a number in words |
|---|---|---|---|---|
| base (recognizer) | 140 | 27 | 17 | 21 / 122 |
| wetext ITN | 161 | 3 | 20 | 3 |
| r1: years after in/since/by/of, "N thousand" | 145 | 22 | 17 | 18 |
| **r2: r1 + multi-word cardinals and their range partners** | **157** | **10** | **17** | **10** |
| r3: r2 + single words ≥ ten | 162 | 5 | 17 | 5 |

The residue in words is the kind the plan expected: "ten thousand", "eighteen eighty nine", "fifty three", "one hundred and twenty", "twenty five to thirty", "six inches", "ten agents", "sixty years".

## 2. ITN FST for sherpa-onnx `rule_fsts`

**Availability:**

- WeTextProcessing 1.2.0 (PyPI) ships Chinese ITN FSTs only (`itn/zh_itn_tagger.fst`, `zh_itn_verbalizer.fst`).
- sherpa-onnx's ITN examples use `itn_zh_number.fst`.
- The English ITN FSTs come from **wetext 0.2.1** (PyPI, Apache-2.0, the pynini-free WeTextProcessing runtime). Its wheel ships `wetext/fsts/en/itn/{tagger,verbalizer}.fst`.

**Run it inside sherpa-onnx:** `experiments/formatting/sherpa_rule_fsts.py` uses sherpa-onnx 1.13.8 Python, the installed Parakeet Unified int8, greedy decoding and `rule_fsts="tagger.fst,verbalizer.fst"`. It decodes the 122 slice utterances. Results are in `sherpa-rule-fsts.txt` and `sherpa-rule-fsts-fleurs-slice.jsonl.gz`.

- The FSTs load without error (both recognizers load in 5.0 s).
- **All 122 outputs are empty strings.** With this chain, dictation would type nothing.
- The cause, shown at text level with kaldifst in the same script: the tagger emits `word { value: "roughly" }  cardinal { integer: "ten thousand" } …` with doubled spaces. The verbalizer returns `''` for that string. wetext runs `TokenParser.reorder` between the two FSTs, and after that the verbalizer gives `roughly 10000 years ago.`. sherpa-onnx's `rule_fsts` only chains FSTs. It has no such step.
- The FSTs are therefore **not usable as sherpa-onnx `rule_fsts`** as shipped. Using them would mean composing a reorder-free single FST with pynini (not attempted), or running wetext outside the recognizer.

**Run it as a post-processor:** to measure its effect anyway, `experiments/formatting/itn.py` applies wetext's full Python pipeline to the committed text. That is tagger, reorder, then verbalizer, which is what a fixed `rule_fsts` would do at best. Full table: `itn.txt`.

| set | variant | PC-WER | plain WER | whisper WER | utts better / worse (PC) | ref number words broken |
|---|---|---|---|---|---|---|
| FLEURS 647 | base | 12.86% | 6.12% | 6.86% | | |
| | wetext | 12.73% | 5.95% | 6.91% | 15 / 12 | 5 |
| | wetext-fix | 12.68% | 5.95% | 6.91% | 17 / 10 | 5 |
| | r1 | 12.77% | 6.04% | 6.86% | 4 / 0 | 0 |
| | **r2** | **12.61%** | **5.86%** | **6.86%** | **13 / 0** | **0** |
| | r3 | 12.61% | 5.86% | 6.86% | 18 / 5 | 5 |
| FLEURS slice 122 | base | 16.46% | 8.89% | 8.50% | | |
| | wetext-fix | 15.23% | 7.63% | 8.74% | 17 / 1 | 0 |
| | **r2** | **15.28%** | **7.63%** | **8.50%** | **13 / 0** | **0** |
| | r3 | 15.14% | 7.47% | 8.50% | 18 / 0 | 0 |
| dictation 24 | base | 14.00% | 6.02% | 6.14% | | |
| | wetext-fix | 13.71% | 5.55% | 6.19% | 3 / 0 | 0 |
| | **r2** | **13.75%** | **5.55%** | **6.14%** | **2 / 0** | **0** |
| AMI 12,643 | base | 20.11% | 10.91% | 9.62% | | |
| | wetext-fix | 20.75% | 11.61% | 9.80% | 0 / 334 | 286 |
| | r1 | 20.11% | 10.91% | 9.62% | 0 / 0 (never fired) | 0 |
| | **r2** | **20.19%** | **11.01%** | **9.62%** | **0 / 40** | 49 |
| | r3 | 20.33% | 11.18% | 9.67% | 0 / 162 | 201 |

wetext-fix removes the space wetext leaves before punctuation and groups 5+ digit numbers with commas.

**"Ref number words broken"** counts number words in the reference that the hypothesis had right and the variant turned into digits. Examples: "seven ships", "nineteen of the injured", "thirteen states".

**What wetext damages:** "first" → "1st", "second" → "2nd", "six inches" → `6 "`, "doctor" → "dr.", "one hundred and fifty and two hundred" → "152 hundred…", "twenty nine three fourth" → "2093 4th", "nineteen of the injured" → "19".

- It is the only variant that raises whisper WER: FLEURS 6.86 → 6.91, paired difference −0.05 [95% −0.11, −0.01], so **gate FAIL**.
- On AMI it rewrites 405 utterances and makes 334 worse, with none better.

**Paired bootstrap for r2** (`wer_normalized.py`; A = base, B = r2; positive = B better):

| set | plain A−B [95% CI] | whisper A−B | gate whisper | gate plain |
|---|---|---|---|---|
| FLEURS | +0.26 [+0.12, +0.44]; 13 utts better, 0 worse | +0.00 [+0.00, +0.00] | PASS | PASS |
| dictation | +0.47 [+0.00, +1.04]; 3 better, 0 worse | +0.00 [+0.00, +0.00] | PASS | PASS |
| AMI | −0.10 [−0.13, −0.07]; 0 better, 40 worse | +0.00 [+0.00, +0.00] | PASS | FAIL |

**Why r2 loses on AMI:** AMI's transcription convention writes every number in words ("twenty five Euros", "seventy five percent", "thirty four percent", "page eighty eight", "sixteen to forty five"). I read all 41 utterances r2 rewrites: each holds a real spoken number. Written text conventionally uses digits for these. So the AMI loss measures the reference convention, not misrecognitions. On meeting-style verbatim transcripts, though, r2 is a style change the user may not want. One cosmetic leftover: a capitalised sentence-initial number stays in words, as in "Sixteen to 45 age category".

**Rule details** (`rules()` in `itn.py`):

- Only lowercase number words count, joined by a single space or hyphen. "Three Kingdoms" and sentence-initial "Twenty Five Dunlap…" stay as they are.
- A span is left alone when another number word touches it. So "nineteen eighty four" without a preposition stays, and "One hundred and sixty eight" is not turned into "One hundred and 68".
- "in/since/by two thousand and five" becomes 2005, not 2,005. A year joined by to/or/and to another year is a year too ("in 1990 to 2000").
- A lone number word joined by to/and/or to a rewritten number follows it ("sixteen to forty five" → "16 to 45"), so a range does not mix styles.

### Go implementation

`internal/text/format.go` adds **`text.FormatNumbers(s string) string`**. It is a pure function implementing r2, tested in `format_test.go`. It is **not wired** into Cleanup or the config.

- **Parity with the measured rules:** `go run ./experiments/formatting/numfmt BASE R2` applies it to every base hypothesis and compares the result with the Python r2 output. 0 differences on FLEURS (13 rewritten), the dictations (3) and AMI (41).
- **Cost:** `BenchmarkFormatNumbers` (a ~100-word dictation with two numbers) gives 13.7 µs/op, 18 KB, 37 allocs on the 8845H. It ran through `data/bench-run` in a shared slot, so treat it as approximate.

## 3. Homophones

`homophones.py --mine` aligns each set after plain normalization and classes every substitution whose two words share a CMUdict pronunciation (homophone) or differ by one phoneme (near). Fillers and spelling variants are split out first. Full lists: `homophones-mined.txt`, which is the output of `--mine 40` followed by the homophone rows of `--mine 100000`.

| set | filler | spelling (Whisper equates: travellers/travelers, programme/program, centre/center) | homophone | near |
|---|---|---|---|---|
| FLEURS | 0 | 26 | 31 | 145 |
| dictation | 0 | 8 | 2 | 22 |
| AMI | 429 | 26 | 67 | 862 |

What the exact homophones are (`--show` prints contexts):

- **dictation (2):** both are names (erik/eric, mau/mao).
- **FLEURS (31):**
  - Mostly names: bennet/bennett, sachs, davey/davie, glen/glenn, wales/whales, savanna/savannah, gourley, layton.
  - Spelling: ok/okay, mosquitos.
  - 3 are **reference typos where the hypothesis is right**: "may have been *to* challenging" (×2, hypothesis "too") and "you always *here* the sound" (hypothesis "hear").
  - 2 are "one to three related adult males" heard as "one, two, three". Nothing in the text separates that from counting, which AMI does three times ("one two three four").
- **AMI (67):** single cases in fragments such as know/no, four/for, we're/were, they're/there, its/it's and pane/pain. Most are not decidable from the words around them. Some are reference spellings ("nite", "'til").

**Ten context rules:** one targets the only observed context-fixable pattern ("N two M" → "N to M"). Nine are the textbook confusions:

- to → too before an adjective
- comparative + then → than
- its → it's before a/not/been…
- it's own → its own
- could/should of → have
- your → you're before welcome/right…
- their/they're is → there is
- there own → their own
- I/you no that → know

They were measured alone and together on all three sets (`homophones.txt`):

| set | utterances changed | fixed | broken |
|---|---|---|---|
| FLEURS | 2 | 0 | 2 ("of its time" → "of it's time") |
| dictation | 0 | 0 | 0 |
| AMI | 4 | 0 | 4 ("one two three four" counting → "one to three four" ×3, "even more then" → "than") |

The FLEURS "one two three" case does not fire, because the recognizer punctuates it "one, two, three". Seven of the ten rules never fire at all. Parakeet Unified does not make these errors on this data.

## Decisions

1. **wetext English ITN, through sherpa-onnx `rule_fsts`: don't ship.** As shipped the FSTs produce empty text inside sherpa-onnx (122/122). Applied correctly in Python, it turns 21 of the slice's 27 word-numbers into the reference digits, and 3 into wrong ones ("152 hundred", "2093 4th"). It also breaks ordinals, "inches", "doctor" and ranges, makes 10 FLEURS utterances worse, fails the whisper gate on FLEURS (−0.05 [−0.11, −0.01]) and makes 334 AMI clips worse.
2. **r1 (years + thousands only): superseded by r2.** It is safe (0 breaks; it never fires on AMI) but fixes only 5 of 27.
3. **r2: passes; implemented as `text.FormatNumbers`, not wired.**
   - Zero breaks and a positive net on the relevant sets: 17 of the slice's 27 word-numbers fixed; FLEURS plain +0.26 [+0.12, +0.44], 13 better / 0 worse; dictation plain +0.47 [+0.00, +1.04], 3 / 0; PC-WER 12.86 → 12.61 and 14.00 → 13.75.
   - Whisper WER is unchanged everywhere (gate PASS on all three sets).
   - Its only cost is AMI-style verbatim references that spell numbers out: plain −0.10 [−0.13, −0.07], 40 clips.
   - **Recommendation:** wire it into Cleanup behind a config switch (on for dictation), after custom words and filler removal and before spoken commands. A custom word like "twenty one pilots" then wins before numbers are formatted.
4. **r3 (single words ≥ ten): don't ship.** The reference itself is inconsistent ("ten agents" → "10 agents", but "nineteen of the injured" stays in words). r3 breaks 5 correct FLEURS number words and makes 162 AMI clips worse, for 5 more slice fixes than r2.
5. **Homophone replacer (≤ 10 rules): don't build.**
   - Observed true homophone errors are almost absent: 2 on the dictations, both names; on FLEURS, 3 of 31 are reference typos where the hypothesis is right.
   - The 10 rules made 6 changes over 13,314 utterances: 0 fixed, 6 broken.
   - The sherpa-onnx homophone replacer was not tried, since there are no rules worth giving it.

## Reproduce

From the repository root. Decoding goes through the machine's queue, `data/bench-run`.

```sh
uv run --script experiments/formatting/itn.py --write data/formatting/out > experiments/results/formatting/itn.txt
data/bench-run uv run --script experiments/formatting/sherpa_rule_fsts.py data/formatting/sherpa-itn.jsonl
for s in fleurs dict ami; do go run ./experiments/formatting/numfmt data/formatting/out/$s-base.jsonl.gz data/formatting/out/$s-r2.jsonl.gz; done
cd data/formatting/out && for n in whisper plain; do for s in fleurs dict ami; do
  uv run --script ../../../experiments/eval/wer_normalized.py --norm $n --gate 0,0 $s-base.jsonl.gz $s-r2.jsonl.gz; done; done
uv run --script ../../../experiments/eval/wer_normalized.py --gate 0,0 fleurs-base.jsonl.gz fleurs-wetext-fix.jsonl.gz; cd -
uv run --script experiments/formatting/homophones.py --mine 40
uv run --script experiments/formatting/homophones.py --show "to>too" "here>hear" "to>two"
uv run --script experiments/formatting/homophones.py > experiments/results/formatting/homophones.txt
go test -run TestFormatNumbers -bench FormatNumbers -benchmem ./internal/text/
```

The `*-base`, `*-r2` and `*-wetext-fix` `.jsonl.gz` files here are the FLEURS and dictation outputs of `itn.py --write`, with ref = the cased reference. The AMI variants are regenerated by the same command. `itn.py --write` uses gzip mtime 0, so reruns are byte-identical.
