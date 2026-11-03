# Phonetic known-word matching

Plan row (runs/20261102-dictation-wer, 12.3): "Phonetic matching over custom words
(CMUdict, G2P at save time) plus common-word deny-list". Evaluation asked for:
fixed against introduced per threshold, a vocabulary built independently of the
references, and a no-vocabulary control.

## What ships

`internal/phonetic` corrects transcript words that sound like a word the user told
dictatr about, after custom words and before filler removal (`text.Cleanup`, wired in
`refine()`; on when `polish.phonetic` is true, the default).

- **Known words** are the keys of `words.json` (`{"Written form": "sounds like"}`,
  Settings → Words) plus every spelling `vocabulary.json` produces; its misheard keys
  become sounds-like hints. A hint is plain words (`"or thank"`) or ARPAbet in
  brackets (`"[AO1 R TH AE2 NG K]"`, as in a TTS pronunciation dictionary); several
  are separated by `;`, `|` or `,`.
- **Pronunciations** come from CMUdict (embedded, 135,166 lines, stress removed), then
  British spellings and regular `-s/-es/-ed/-ing` forms of CMUdict words, then letter
  names for short all-capital words, then a graphone G2P model trained on CMUdict.
  Known words outside CMUdict get the G2P model's two best pronunciations (within
  2 nats of each other).
- **Matching**: spans of one to three transcript words, never across punctuation other
  than a hyphen, are compared with each known pronunciation by a weighted phone edit
  distance (vowel for vowel 0.5 or 0.3 for reduced/diphthong pairs; voicing pairs,
  nasals 0.4; L/R, S/SH 0.5; reduced vowels and /h/ come and go for 0.4–0.5; other
  edits 1), divided by the longer pronunciation's length. A span is replaced when
  - it holds a word CMUdict lacks and the distance is at most **0.10** (`Threshold`),
    or it is made of dictionary words only and matches a user hint within 0.10
    (`HintThreshold`); dictionary words are never replaced by sound alone
    (`DictThreshold` 0);
  - first phones are compatible, lengths are within 0.75×, the span has at least
    4 phones and so does the known word;
  - it is not a known word already (any case), not an inflection of the known word
    ("chakras" for "chakra"), not only function words, and starts and ends with a
    content word unless a hint matched.
  Overlapping candidates are resolved greedily, best distance first; the replacement
  keeps surrounding punctuation, a possessive `'s`, and capitalizes a lower-case known
  word at a sentence start. Each fix is logged as `phonetic: "Shingen" -> "Schengen"
  (distance 0.05)`.
- **Caching**: `text.KnownCache` re-reads `words.json`/`vocabulary.json` only when
  their size or modification time changes, and the matcher is built once per change
  (warmed at dictation start). Without known words nothing is loaded and text is
  unchanged.

## G2P model

`experiments/phonetic/train_g2p.py` aligns CMUdict spellings to pronunciations with EM
over graphones (one or two letters to zero to two phones, no two-to-two chunks), trains
an interpolated Kneser-Ney n-gram over graphone sequences, prunes n-grams of order ≥ 3
seen once, and stores it in backoff form; `internal/phonetic/g2p.go` decodes with a
beam of 8 over letters. Held-out words are 10% of CMUdict chosen by hash (12,730 words);
names are the 923 held-out words that `/usr/share/dict/words` (Debian `wamerican`
2020.12.07, sha256 `9e66281f7e51445e…`) has only capitalized. Word accuracy counts a
prediction equal to any reference pronunciation; phone error rate is against the
closest one (`g2p.txt`):

| Order | Min count | EM iterations | Model (gzip) | Words: accuracy | PER | Names: accuracy | PER |
| --- | --- | --- | --- | --- | --- | --- | --- |
| **5** | **2** | **8** | 1.32 MB | **69.72%** | **7.47%** | **63.60%** | **9.84%** |
| 6 | 2 | 6 | 1.71 MB | 69.59% | 7.50% | 62.73% | 10.13% |
| 6 | 3 | 8 | 0.95 MB | 68.44% | 7.82% | 61.54% | 10.34% |
| 7 | 2 | 8 | 1.96 MB | 69.89% | 7.46% | 63.49% | 10.01% |

Beam 4 / 8 / 16 on the order-6 model: 66.79% / 69.59% / 69.87% word accuracy. The
shipped model is order 5, min count 2, 8 iterations, trained on all of CMUdict
(133,620 pronunciations, 47 not alignable, 1,163 graphones, 1.44 MB gzipped,
sha256 `2948918d…293ba57b`). Training it twice gave identical model bytes; the gzip
header carries no name or time, so the file matches as long as Python's zlib
compresses the same way. For reference, Sequitur's published CMUdict figures are
6.12% PER and 25.71% word error on a different split (secondary source, not
comparable one to one). The split models above were trained before the E-step
partition was fixed at six chunks, so a rerun may differ in the last digit.

## Experiments

All text-level: archived hypotheses, no decoding. Sets:

- **dict**: the 24 read dictations through the production stream with level
  normalization (`results/gpu/stream0-dict-sherpa-unified-norm`, 2,152 words).
- **fleurs**: the 647 FLEURS utterances, one decode each (`results/gpu/oracle-fleurs-sherpa-unified-norm`, 14,557 words).
- **ami**: 12,643 AMI headset utterances (`results/models/ami-ihm-unified`).
- **giga**: the 1,500-utterance GigaSpeech sample (`results/models/gigaspeech-unified`, references from the local export).

**Oracle vocabulary** (`vocab-oracle-*.json`): every reference word of four or more
letters rarer than Zipf 3.0 in `wordfreq` 3.1.1 (74 words for dict, 212 for fleurs),
applied to all items of its set. This is the setting the research warned flatters
recall (vocabulary taken from the references); it measures what the matcher can fix,
not what a user's list will.

**Control vocabulary** (`experiments/phonetic/control-words.json`): 303 realistic terms a
developer might list (tools, languages, cloud and AI products, non-English personal
names, fantasy places, yoga terms, drugs). Seven terms that occur in a control set's
references (Alpine, Electron, React, kundalini, Schengen, Flutter, Bjarne) were removed
(`eval.py occurs`), so every change on the control sets is a false fire. It is applied
to all four sets: 14,814 items.

### Threshold sweep (`sweep.txt`)

Reference words fixed and broken use Whisper normalization and a per-item word
alignment (`eval.py score`). Control columns count every change.

| Threshold | dict fixed / broken | fleurs fixed / broken | Control changes dict / fleurs / ami / giga |
| --- | --- | --- | --- |
| 0.08 | 4 / 0 | 8 / 0 | 0 / 0 / 0 / 0 |
| **0.10** | **5 / 0** | **12 / 0** | **0 / 0 / 0 / 0** |
| 0.11 | 5 / 0 | 12 / 0 | 0 / 0 / 0 / 0 |
| 0.125 | 6 / 0 | 16 / 0 | 0 / 0 / 1 / 0 |
| 0.15 | 6 / 0 | 26 / 0 | 0 / 3 / 1 / 1 |
| 0.175 | 6 / 0 | 27 / 0 | 0 / 3 / 1 / 1 |
| 0.20 | 8 / 0 | 34 / 0 | 0 / 4 / 3 / 8 |
| 0.25 | 9 / 0 | 43 / 0 | 1 / 10 / 9 / 11 |
| 0.30 | 11 / 0 | 49 / 0 | 3 / 23 / 22 / 15 |

Letting dictionary-word spans match by sound (threshold 0.10 plus `DictThreshold`):

| DictThreshold | dict fixed / broken | fleurs fixed / broken | Control changes dict / fleurs / ami / giga |
| --- | --- | --- | --- |
| 0 (shipped) | 5 / 0 | 12 / 0 | 0 / 0 / 0 / 0 |
| 0.05 | 8 / 0 | 28 / 0 | 3 / 12 / 5 / 4 |
| 0.10 | 9 / 1 | 33 / 18 | 3 / 23 / 72 / 30 |
| 0.15 | 9 / 1 | 38 / 34 | 4 / 55 / 228 / 105 |

One G2P pronunciation per known word instead of two gives 5 + 10 fixes at 0.10, also
with no control changes.

The first false fires are the ones a phonetic matcher cannot tell from a fix: real
words or names CMUdict lacks that sound like a listed term — AMI's fragment
"customis" → Kustomize (0.112), "Sintra" → Sentry (0.133), "Spelunky" → Splunk
(0.150), "Messi" → Mesa (0.200). The sweep's per-setting lists show all of them.
Guards added because of earlier rounds of this control: British spellings
("customisable", "analyse") and regular inflections ("remotes", 20 changes to Remix at
0.20 before) count as dictionary words; spans need four phones (AMI fragments "spe",
"cont"); all-capital words are pronounced as letters ("TMZ" no longer becomes tmux);
glued fragments with an apostrophe ("um'cause") are not pronounced; the inflection
guard ("chakras").

### WER with paired bootstrap intervals (`wer.txt`, `eval/wer_normalized.py`)

Production hypotheses (A) against the matcher's output with the oracle vocabulary (B);
a positive difference favours the matcher.

| Threshold | dict, whisper | fleurs, whisper |
| --- | --- | --- |
| **0.10** | 4.37% → 4.14%, +0.23 [95% +0.05, +0.43]; 5 items better, 0 worse | 3.53% → 3.45%, +0.08 [+0.03, +0.15]; 10 better, 0 worse |
| 0.125 | 4.37% → 4.09%, +0.28 [+0.09, +0.48] | 3.53% → 3.42%, +0.11 [+0.05, +0.18] |
| 0.15 | 4.37% → 4.09%, +0.28 [+0.09, +0.48] | 3.53% → 3.35%, +0.18 [+0.10, +0.27] |
| 0.20 | 4.37% → 4.00%, +0.37 [+0.18, +0.58] | 3.53% → 3.29%, +0.23 [+0.15, +0.33] |
| 0.25 | 4.37% → 3.95%, +0.42 [+0.19, +0.68] | 3.53% → 3.23%, +0.30 [+0.20, +0.40] |

At the default every change is a substitution fixed; no item got worse. The fixes at
0.10 (`oracle-*-default-changes.tsv`): Shingen → Schengen, Leolofi → Lealofi,
Ficht → Fichte, Bajan → Bhajan, Carpanado → Carpanedo, Cintra → Sintra,
Niragongo → Nyiragongo (2), Shikar → Shekhar, Sepulvida → Sepulveda,
Naviz → Navies, Lakha → Lakkha, Kandilwal → Khandelwal, Tayyib → Tayyip,
Gizza → Giza.

### Probe: Schengen (`probe.txt`)

With `{"Schengen": ""}` at the default threshold, the stream's "Shingen" is fixed
(0.050). "Shigen", "Schingen" and "Schigen" are 0.217 away (the G2P model hears
Schengen as SH EH NG G AH N and Schingen as SH IH NG AH N), so they change only at a
threshold of 0.25, which the control rules out; "Shenzhen" is a CMUdict word and is
never replaced by sound alone. With the hints `"Shigen; Schingen; Schigen; Shenzhen"`
every form in the probe is fixed — the TTS-dictionary workflow: after seeing a
mishearing once, add it as a sounds-like. A hint is matched near-exactly, so a hint
that is a real word (Shenzhen) replaces that word everywhere.

## Speed, memory, size

Run with the machine reserved (`data/bench-run -x`; 1-minute load 8.9 at the start,
6.4 at the end, from jobs outside the queue), `go test -bench . -cpu 1`, three runs
each (`bench.txt`):

| What | Time | Note |
| --- | --- | --- |
| `Apply`, 300-word text, 500 known words | 0.156–0.158 ms | G2P results for the text's unknown words cached, as on every dictation after their first |
| `Apply`, same text plus five more names, G2P cache emptied each call | 2.37–2.47 ms | worst case: every unknown word predicted afresh |
| G2P, one word | 0.28–0.29 ms | |
| `New`, 500 known words (most outside CMUdict) | 172–175 ms | once per change of the word files, at dictation start; 104 MB of short-lived allocations |
| First use of CMUdict / G2P model | 84 ms / 22 ms | heap +7.8 MB / +5.8 MB, kept while known words exist |

Binary: `cmd/dictatr` grows by about 2.3 MiB (`go tool nm -size`: 2.29 MiB of
`internal/phonetic` symbols; the two embedded files are 0.91 MB and 1.44 MB).

## Reproduce

```
uv run --script experiments/phonetic/train_g2p.py split data/phonetic/split-o5-m2   # held-out model
go run ./experiments/phonetic/g2peval -model data/phonetic/split-o5-m2/g2p.bin.gz \
    data/phonetic/split-o5-m2/test.tsv data/phonetic/split-o5-m2/names.tsv
uv run --script experiments/phonetic/train_g2p.py full internal/phonetic/data/g2p.bin.gz   # the shipped model
experiments/phonetic/sweep.sh 0.08,0.10,0.11,0.125,0.15,0.175,0.20,0.25,0.30 0.05,0.10,0.15 0.10
VARIANTS=1 experiments/phonetic/sweep.sh 0.10,0.125,0.15,0.20,0.25 -
uv run --script experiments/eval/wer_normalized.py \
    experiments/results/gpu/stream0-dict-sherpa-unified-norm.jsonl.gz data/phonetic/sweep/oracle-dict-t0.10-d0-v2.jsonl \
    experiments/results/gpu/oracle-fleurs-sherpa-unified-norm.jsonl.gz data/phonetic/sweep/oracle-fleurs-t0.10-d0-v2.jsonl
go run ./experiments/phonetic/phoneval -words experiments/phonetic/schengen-words.json \
    -changes /dev/stdout experiments/phonetic/probe.ndjson
cd internal/phonetic && go test -run XXX -bench . -benchmem -cpu 1
```

`sweep.sh` builds the oracle vocabularies with `eval.py vocab` when
`data/phonetic/oracle-*.json` is missing (the committed `vocab-oracle-*.json` are
those files) and needs the GigaSpeech export for its references.

## Conclusion and recommendation

- Ship on by default at threshold 0.10, dictionary-word spans off, hints at 0.10: no
  false fire on 14,814 control items with 303 listed terms, no reference word broken
  in either oracle set, and a WER gain whose 95% interval excludes zero on both. Users
  without known words see no change and pay nothing.
- Recall by sound alone is modest (5 words fixed on the 24 dictations and 12 on
  FLEURS, with a vocabulary of every rare reference word); the threshold could rise
  to 0.15 for about twice the fixes at about one false fire per 3,000 utterances with
  300 terms. Hints are the dependable path for a word the recognizer keeps
  mishearing.
- Not tried: frequency information for words outside CMUdict (the real names behind
  every false fire), and confusions learned from aligned recognizer errors.
