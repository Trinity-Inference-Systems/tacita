# Entailment batch batch-001: sentences mode, rubric v4
This view has 871 lines and 50 items. The file reader shows at most 300 lines per call: read every line, paging with ranges such as `:301-600`, before writing
verdicts.


## Rubric

SENTENCE MODE. For each item, decide whether the CITED claims, each with its quote where one exists, jointly support the report SENTENCE as worded.
- supported: every assertion in the sentence is backed by at least one cited claim. Paraphrase is fine. A recommendation or inference is supported if it is
worded as one (e.g. "(our recommendation)", "(inferred)", "should", a harness-implications bullet) and the cited evidence motivates it.
- overstated: the direction is backed, but the sentence is stronger than its evidence. It drops a hedge, widens scope, adds a number or causal link, or states a
contested, secondary or hearsay claim as settled fact without a marker such as "(contested)" or "(secondary)".
- not_supported: at least one assertion has no backing in any cited claim, or a source is said to recommend something it does not.
- contradicted: a cited claim says the opposite.
Markers: each contested, secondary or hearsay clause needs its own inline marker; a section heading never counts as one.
Author positions: text labeled "(our design choice)", "(our recommendation)" or "(inferred)" is the authors' own position. Judge only whether its cited parts
are supported and whether the label is present.
Gaps: "[NFD]" declares that the evidence pack has no finding; never penalize the gap statement itself, judge the rest of the sentence.
Tables: a table item is the header row, a newline, then one data row; judge the cells against the header. Cited ids may appear bare in a ledger column.
Judge only from the cited claims and quotes. If unsure between two labels, choose the stricter one (later in the list).
reason: one sentence naming the unsupported or overstated part. It is required for every label except supported.
Source attribution: the sentence may name the source a cited claim comes from; the ledger records sources separately. A cited claim without a quote (SECONDARY
or HEARSAY tier) is judged on its claim text alone, and the sentence must mark it "(secondary)" or "(hearsay)".

Labels, least to most severe: supported, overstated, not_supported, contradicted
Write one JSON row per item to verdicts/<JUDGE>/batch-001.jsonl, with the label under the key "verdict": {"id": "<item id>", "verdict": "<label>", "reason":
"<one sentence>"} plus any fields the rubric adds.

## Items

### id: e2577b07776c#e700790f49

- **section:** 2.4 What the current pipeline uses, and what it leaves on the table
- **sentence:** | Component | Today | Claims |
- | Model files | decoder, encoder, joiner (int8 ONNX) and tokens.txt only | L1-C18 |
- **cited:**
  - cid: L1-C18
    claim: The installed Parakeet Unified model directory contains exactly decoder.int8.onnx, encoder.int8.onnx, joiner.int8.onnx and tokens.txt.
    quote: The installed Parakeet Unified model directory contains exactly these files: decoder.int8.onnx encoder.int8.onnx joiner.int8.onnx tokens.txt
    tier: PRIMARY
    contested: False
    source: L1 local probes: installed model files and shipped sherpa-onnx decoder classes (_local/probes.md)

### id: 96cd48c698be#a16eeb783c

- **section:** 2.4 What the current pipeline uses, and what it leaves on the table
- **sentence:** | Component | Today | Claims |
- | Custom words | Whole-word, case-insensitive replacement of listed mishearings | L1-C12 |
- **cited:**
  - cid: L1-C12
    claim: dictatr's ApplyCustomWords replaces whole-word, case-insensitive mishearings.
    quote: ApplyCustomWords replaces whole-word, case-insensitive mishearings.
    tier: PRIMARY
    contested: False
    source: dictatr internal/text/cleanup.go at f813a3c

### id: 8e310667a242#905836b21a

- **section:** 2.4 What the current pipeline uses, and what it leaves on the table
- **sentence:** | Component | Today | Claims |
- | LLM polish | Shipped only if a guard judges it a plausible copy-edit | L1-C13 |
- **cited:**
  - cid: L1-C13
    claim: dictatr's optional LLM polish output is shipped only when a guard judges it a plausible copy-edit.
    quote: PolishGuard ships polished only when it is a plausible copy-edit of
    tier: PRIMARY
    contested: False
    source: dictatr internal/text/polish.go at f813a3c

### id: 6286724b5859#10e615d7f3

- **section:** 2.4 What the current pipeline uses, and what it leaves on the table
- **sentence:** | Component | Today | Claims |
- | Polish prompt | Primary transcript, optional independent ASR hypothesis, user's preferred spellings | L1-C14 |
- **cited:**
  - cid: L1-C14
    claim: dictatr's polish prompt contains the primary transcript, an optional independent ASR hypothesis and the user's preferred spellings.
    quote: polishprompt returns messages containing the primary transcript, an optional // independent asr hypothesis and the user's preferred spellings.
    tier: PRIMARY
    contested: False
    source: dictatr internal/text/polish.go at f813a3c

### id: a671e0bfc911#f1d4e7d251

- **section:** 2.4 What the current pipeline uses, and what it leaves on the table
- **sentence:** sherpa-onnx 1.13.8's Go offline config offers greedy_search or modified_beam_search, a hotwords file and score, blank penalty, rule FSTs/FARs
  and a homophone replacer [L1-C15].
- **cited:**
  - cid: L1-C15
    claim: sherpa-onnx 1.13.8's Go offline recognizer config offers greedy_search or modified_beam_search decoding plus hotwords file and score, blank penalty,
      rule FSTs/FARs and a homophone replacer.
    quote: // Valid decoding method: greedy_search, modified_beam_search DecodingMethod string // Used only when DecodingMethod is modified_beam_search.
      MaxActivePaths int HotwordsFile string HotwordsScore float32 BlankPenalty float32 RuleFsts string RuleFars string Hr HomophoneReplacerConfig
    tier: PRIMARY
    contested: False
    source: sherpa-onnx Go bindings v1.13.8 (sherpa_onnx.go, Linux module)

### id: d6a0c8f92280#ac3e79c82e

- **section:** 2.4 What the current pipeline uses, and what it leaves on the table
- **sentence:** Its LM config takes a model path and a score scale [L1-C16].
- **cited:**
  - cid: L1-C16
    claim: sherpa-onnx 1.13.8's Go offline LM config takes a model path and an LM score scale.
    quote: Model string // Path to the model Scale float32 // scale for LM score
    tier: PRIMARY
    contested: False
    source: sherpa-onnx Go bindings v1.13.8 (sherpa_onnx.go, Linux module)

### id: fe46c44a9fef#2ee07d844e

- **section:** 2.4 What the current pipeline uses, and what it leaves on the table
- **sentence:** The homophone replacer takes a lexicon and rule FSTs; its dictionary-directory field is unused [L1-C17].
- **cited:**
  - cid: L1-C17
    claim: sherpa-onnx 1.13.8's Go homophone replacer config takes a lexicon and rule FSTs, and its dictionary-directory field is unused.
    quote: DictDir string // unused Lexicon string RuleFsts string
    tier: PRIMARY
    contested: False
    source: sherpa-onnx Go bindings v1.13.8 (sherpa_onnx.go, Linux module)

### id: 77f0902d0f14#8cd76ab404

- **section:** 2.4 What the current pipeline uses, and what it leaves on the table
- **sentence:** The shipped library contains a modified-beam-search decoder for NeMo transducers [L1-C19]. dictatr uses none of these options today beyond
  greedy decoding (inferred) [L1-C11, L1-C15].
- **cited:**
  - cid: L1-C19
    claim: The sherpa-onnx 1.13.8 library that dictatr ships contains a modified-beam-search decoder for NeMo transducers.
    quote: The shipped sherpa-onnx 1.13.8 C API library contains the class OfflineTransducerModifiedBeamSearchNeMoDecoder.
    tier: PRIMARY
    contested: False
    source: L1 local probes: installed model files and shipped sherpa-onnx decoder classes (_local/probes.md)
  - cid: L1-C11
    claim: dictatr's offline English Parakeet transducer recognizer decodes greedily.
    quote: offline is the english parakeet transducer recognizer. it is safe for // concurrent use; decodes are serialized. // // it decodes greedily.
    tier: PRIMARY
    contested: False
    source: dictatr internal/speech/engines.go at f813a3c
  - cid: L1-C15
    claim: sherpa-onnx 1.13.8's Go offline recognizer config offers greedy_search or modified_beam_search decoding plus hotwords file and score, blank penalty,
      rule FSTs/FARs and a homophone replacer.
    quote: // Valid decoding method: greedy_search, modified_beam_search DecodingMethod string // Used only when DecodingMethod is modified_beam_search.
      MaxActivePaths int HotwordsFile string HotwordsScore float32 BlankPenalty float32 RuleFsts string RuleFars string Hr HomophoneReplacerConfig
    tier: PRIMARY
    contested: False
    source: sherpa-onnx Go bindings v1.13.8 (sherpa_onnx.go, Linux module)

### id: cf27e8d288d3#be7e59cc18

- **section:** 2.4 What the current pipeline uses, and what it leaves on the table
- **sentence:** In dictatr's experiments, modified beam search on decode windows scored 12.06% WER against 10.28% for greedy with the same window options
  [L1-C07].
- **cited:**
  - cid: L1-C07
    claim: In dictatr's experiments, modified beam search on decode windows scored 12.06% WER against 10.28% for greedy decoding with the same window options.
    quote: `pv-beam`: modified beam search on windows, 12.06% against 10.28% greedy in `pc-3,20,0.6,1.0`.
    tier: PRIMARY
    contested: False
    source: dictatr experiments/README.md at f813a3c

### id: 2a9055279209#f1d4e7d251

- **section:** 2.4 What the current pipeline uses, and what it leaves on the table
- **sentence:** Hotwords ride on that decoder [L1-C15].
- **cited:**
  - cid: L1-C15
    claim: sherpa-onnx 1.13.8's Go offline recognizer config offers greedy_search or modified_beam_search decoding plus hotwords file and score, blank penalty,
      rule FSTs/FARs and a homophone replacer.
    quote: // Valid decoding method: greedy_search, modified_beam_search DecodingMethod string // Used only when DecodingMethod is modified_beam_search.
      MaxActivePaths int HotwordsFile string HotwordsScore float32 BlankPenalty float32 RuleFsts string RuleFars string Hr HomophoneReplacerConfig
    tier: PRIMARY
    contested: False
    source: sherpa-onnx Go bindings v1.13.8 (sherpa_onnx.go, Linux module)

### id: 2e9dc5f24d55#e700790f49

- **section:** 2.4 What the current pipeline uses, and what it leaves on the table
- **sentence:** There is no CTC head in the installed export, so CTC-based word spotting cannot run on it (inferred) [L1-C18].
- **cited:**
  - cid: L1-C18
    claim: The installed Parakeet Unified model directory contains exactly decoder.int8.onnx, encoder.int8.onnx, joiner.int8.onnx and tokens.txt.
    quote: The installed Parakeet Unified model directory contains exactly these files: decoder.int8.onnx encoder.int8.onnx joiner.int8.onnx tokens.txt
    tier: PRIMARY
    contested: False
    source: L1 local probes: installed model files and shipped sherpa-onnx decoder classes (_local/probes.md)

### id: e20e5ee39999#5541558c99

- **section:** 2.4 What the current pipeline uses, and what it leaves on the table
- **sentence:** Qwen3-ASR through sherpa-onnx returns no token times, which the incremental transcript and speaker labels need [L1-C10].
- **cited:**
  - cid: L1-C10
    claim: Qwen3-ASR through sherpa-onnx returns no token times, which dictatr's incremental transcript and speaker labels need.
    quote: through sherpa-onnx it decodes 0.43-0.87 s per second of audio, against 0.06-0.08 for either parakeet, and returns no token times, which the
      incremental transcript and speaker labels need.
    tier: PRIMARY
    contested: False
    source: dictatr experiments/README.md at f813a3c

### id: 3df88d03fd0c#f1cf317e3c

- **section:** 2.5 Local probes
- **sentence:** - **Confidence is free.** The Go result carries per-token log-probabilities next to tokens, timestamps and durations [L1-C20].
- **cited:**
  - cid: L1-C20
    claim: sherpa-onnx 1.13.8's Go offline result carries per-token log-probabilities alongside tokens, timestamps and durations.
    quote: Text string Tokens []string Timestamps []float32 Durations []float32 YsLogProbs []float32
    tier: PRIMARY
    contested: False
    source: sherpa-onnx Go bindings v1.13.8 (sherpa_onnx.go, Linux module)

### id: b80fa36da1f2#723aade9c6

- **section:** 2.5 Local probes
- **sentence:** Greedy decoding with the installed model returned one log-probability per token on every probed file (63/66/40 tokens) [L1-C21].
- **cited:**
  - cid: L1-C21
    claim: With the installed Parakeet model, sherpa-onnx 1.13.8 greedy decoding returned one log-probability per token on every probed file.
    quote: Greedy decoding returned one log-probability per token for every file (tokens=63/66/40, ys_log_probs=63/66/40).
    tier: PRIMARY
    contested: False
    source: L1 local probes: installed model files and shipped sherpa-onnx decoder classes (_local/probes.md)

### id: 51ce79750a58#083733bf2f

- **section:** 2.5 Local probes
- **sentence:** - **One rare word, several wrong forms.** Greedy decoding wrote Schengen as Shigen and Schingen in one FLEURS recording and as Shenzhen twice in
  another [L1-C23].
- **cited:**
  - cid: L1-C23
    claim: Greedy Parakeet decoding wrote Schengen as Shigen and Schingen in one FLEURS recording and as Shenzhen twice in another.
    quote: Greedy decoding wrote Schengen as Shigen and Schingen in fleurs-0073.wav and as Shenzhen twice in fleurs-0104.wav.
    tier: PRIMARY
    contested: False
    source: L1 local probes: installed model files and shipped sherpa-onnx decoder classes (_local/probes.md)

### id: 8c54440011c3#adb5ceba4e

- **section:** 2.5 Local probes
- **sentence:** An exact misheard→correct map would need every variant (inferred) [L1-C12, L1-C23].
- **cited:**
  - cid: L1-C12
    claim: dictatr's ApplyCustomWords replaces whole-word, case-insensitive mishearings.
    quote: ApplyCustomWords replaces whole-word, case-insensitive mishearings.
    tier: PRIMARY
    contested: False
    source: dictatr internal/text/cleanup.go at f813a3c
  - cid: L1-C23
    claim: Greedy Parakeet decoding wrote Schengen as Shigen and Schingen in one FLEURS recording and as Shenzhen twice in another.
    quote: Greedy decoding wrote Schengen as Shigen and Schingen in fleurs-0073.wav and as Shenzhen twice in fleurs-0104.wav.
    tier: PRIMARY
    contested: False
    source: L1 local probes: installed model files and shipped sherpa-onnx decoder classes (_local/probes.md)

### id: 51e7d108f714#44f6bd00bb

- **section:** 2.5 Local probes
- **sentence:** - **Hotwords need BPE input.** Hotwords written as plain words failed to encode and were skipped; the same word as BPE pieces encoded without
  error [L1-C22].
- **cited:**
  - cid: L1-C22
    claim: For the installed Parakeet model, hotwords written as plain words failed to encode and were skipped, while the same word written as BPE pieces
      encoded without error.
    quote: Hotwords written as plain words (Schengen, Shenzhen) failed to encode for the installed model and were skipped; the same word written as BPE pieces
      encoded without error.
    tier: PRIMARY
    contested: False
    source: L1 local probes: installed model files and shipped sherpa-onnx decoder classes (_local/probes.md)

### id: 0c98ff6fb855#8370cc74e0

- **section:** 2.5 Local probes
- **sentence:** - **Hotwords help little and break easily.** At score 3, modified beam search fixed one of two Schengen errors in one recording and none of the
  Shenzhen errors in the other [L1-C24].
- **cited:**
  - cid: L1-C24
    claim: At hotword score 3, sherpa-onnx modified beam search corrected one of two Schengen errors in one recording and none of the Shenzhen errors in the
      other.
    quote: At hotword score 3, modified beam search corrected the second Schengen in fleurs-0073.wav but not the first, and left both Shenzhen errors in
      fleurs-0104.wav.
    tier: PRIMARY
    contested: False
    source: L1 local probes: installed model files and shipped sherpa-onnx decoder classes (_local/probes.md)

### id: 8eb363b2bc67#8bd4047a7d

- **section:** 2.5 Local probes
- **sentence:** At scores 5 and 8 it emitted hundreds of repeated hotword tokens on all probed files, including one whose reference lacks the word (511 and
  1,197 tokens against 41) [L1-C25].
- **cited:**
  - cid: L1-C25
    claim: At hotword scores 5 and 8, sherpa-onnx modified beam search emitted hundreds of repeated hotword tokens on all probed files, including one whose
      reference lacks the word.
    quote: At hotword score 5 and 8, modified beam search emitted hundreds of repeated Schengen tokens on all three files, including fleurs-0000.wav, whose
      reference does not contain Schengen (511 and 1197 tokens against 41).
    tier: PRIMARY
    contested: False
    source: L1 local probes: installed model files and shipped sherpa-onnx decoder classes (_local/probes.md)

### id: a7f6032eb935#55a51f0dda

- **section:** 2.6 What this means for dictatr
- **sentence:** Cost: a small scoring change; risk: hiding real errors, so print both scores (our recommendation) [L1-C04, L1-C06, L1-C08].
- **cited:**
  - cid: L1-C04
    claim: On AMI headset meeting clips, function words and fillers cause 51.5% of errors, while rare words cause 5.1% and exact homophones 0.5%.
    quote: On AMI headset, of 9570 errors: function/filler 4925 (51.5%), other deletion 1870 (19.5%), other substitution 1079 (11.3%), near-homophone 657
      (6.9%), other insertion 505 (5.3%), rare/OOV 486 (5.1%), homophone 48 (0.5%).
    tier: PRIMARY
    contested: False
    source: L1 error census of the shipped recognizer (_local/census.md, generated by _local/census.py)
  - cid: L1-C06
    claim: On AMI headset clips, the top substitutions include t → tv (84), l → lcd (39), a → the (31) and x → xml (21).
    quote: Top substitutions on AMI headset (reference → hypothesis): t → tv (84); l → lcd (39); a → the (31); yep → yeah (30); that → it (29); yeah → no (25);
      kay → okay (25); yeah → yep (21); x → xml (21);
    tier: PRIMARY
    contested: False
    source: L1 error census of the shipped recognizer (_local/census.md, generated by _local/census.py)
  - cid: L1-C08
    claim: dictatr's experiments found that AMI writes acronyms as spelled letters while Parakeet Unified writes them as words, which counts as errors.
    quote: **Scoring conventions:** AMI spells acronyms as letters ("T. V.", "L. C. D."). Unified writes "TV" and "LCD", which counts as errors
    tier: PRIMARY
    contested: False
    source: dictatr experiments/README.md at f813a3c

### id: 7e9e05a787d2#1c790ee7d8

- **section:** 2.6 What this means for dictatr
- **sentence:** Evaluate on a FLEURS/dictation subset rich in rare words (Schengen, kundalini) with asrlab, and watch false replacements on the full dictation
  set (our recommendation) [L1-C02, L1-C03, L1-C05, L1-C12, L1-C23].
- **cited:**
  - cid: L1-C02
    claim: On the dictation set, rare/OOV reference words cause 34.9% of errors, near-homophone substitutions 17.0%, and homophones 1.9%.
    quote: On the dictation set, of 106 errors: rare/OOV 37 (34.9%), function/filler 19 (17.9%), near-homophone 18 (17.0%), other substitution 14 (13.2%), other
      insertion 10 (9.4%), other deletion 6 (5.7%), homophone 2 (1.9%).
    tier: PRIMARY
    contested: False
    source: L1 error census of the shipped recognizer (_local/census.md, generated by _local/census.py)
  - cid: L1-C03
    claim: On FLEURS read sentences, rare or out-of-CMUdict words cause 31.5% of errors, near-homophones 16.2% and exact homophones 4.4%.
    quote: On FLEURS, of 591 errors: rare/OOV 186 (31.5%), function/filler 120 (20.3%), near-homophone 96 (16.2%), other substitution 81 (13.7%), other deletion
      44 (7.4%), other insertion 38 (6.4%), homophone 26 (4.4%).
    tier: PRIMARY
    contested: False
    source: L1 error census of the shipped recognizer (_local/census.md, generated by _local/census.py)
  - cid: L1-C05
    claim: The dictation-set top substitutions include the → a (2), kundalini → kadali (2), schengen → shenzhen (1) and asus → asis (1).
    quote: Top substitutions on the dictation set (reference → hypothesis): the → a (2); kundalini → kadali (2); schengen → shenzhen (1); purposefully →
      purposely (1); rip → rib (1); pa → pay (1); amb → am (1); tunafish → tuna (1); etc → fish (1); year → years (1); asus → asis (1); eee → epc (1).
    tier: PRIMARY
    contested: False
    source: L1 error census of the shipped recognizer (_local/census.md, generated by _local/census.py)
  - cid: L1-C12
    claim: dictatr's ApplyCustomWords replaces whole-word, case-insensitive mishearings.
    quote: ApplyCustomWords replaces whole-word, case-insensitive mishearings.
    tier: PRIMARY
    contested: False
    source: dictatr internal/text/cleanup.go at f813a3c
  - cid: L1-C23
    claim: Greedy Parakeet decoding wrote Schengen as Shigen and Schingen in one FLEURS recording and as Shenzhen twice in another.
    quote: Greedy decoding wrote Schengen as Shigen and Schingen in fleurs-0073.wav and as Shenzhen twice in fleurs-0104.wav.
    tier: PRIMARY
    contested: False
    source: L1 local probes: installed model files and shipped sherpa-onnx decoder classes (_local/probes.md)

### id: 0164350d5b9d#33d3b865fd

- **section:** 2.6 What this means for dictatr
- **sentence:** Check in evaldaemon whether low log-prob tokens line up with census errors (our recommendation) [L1-C20, L1-C21].
- **cited:**
  - cid: L1-C20
    claim: sherpa-onnx 1.13.8's Go offline result carries per-token log-probabilities alongside tokens, timestamps and durations.
    quote: Text string Tokens []string Timestamps []float32 Durations []float32 YsLogProbs []float32
    tier: PRIMARY
    contested: False
    source: sherpa-onnx Go bindings v1.13.8 (sherpa_onnx.go, Linux module)
  - cid: L1-C21
    claim: With the installed Parakeet model, sherpa-onnx 1.13.8 greedy decoding returned one log-probability per token on every probed file.
    quote: Greedy decoding returned one log-probability per token for every file (tokens=63/66/40, ys_log_probs=63/66/40).
    tier: PRIMARY
    contested: False
    source: L1 local probes: installed model files and shipped sherpa-onnx decoder classes (_local/probes.md)

### id: 1515bc860893#905836b21a

- **section:** 2.6 What this means for dictatr
- **sentence:** 4. **Reuse the polish guard for any local corrector.** It already rejects outputs that are not plausible copy-edits (our recommendation)
  [L1-C13].
- **cited:**
  - cid: L1-C13
    claim: dictatr's optional LLM polish output is shipped only when a guard judges it a plausible copy-edit.
    quote: PolishGuard ships polished only when it is a plausible copy-edit of
    tier: PRIMARY
    contested: False
    source: dictatr internal/text/polish.go at f813a3c

### id: ecbcd30aead4#559aa9b05b

- **section:** 2.6 What this means for dictatr
- **sentence:** If tested: cap score at ≤ 3, guard output length, and compare against greedy plus phonetic matching on the same set (our recommendation)
  [L1-C07, L1-C22, L1-C24, L1-C25].
- **cited:**
  - cid: L1-C07
    claim: In dictatr's experiments, modified beam search on decode windows scored 12.06% WER against 10.28% for greedy decoding with the same window options.
    quote: `pv-beam`: modified beam search on windows, 12.06% against 10.28% greedy in `pc-3,20,0.6,1.0`.
    tier: PRIMARY
    contested: False
    source: dictatr experiments/README.md at f813a3c
  - cid: L1-C22
    claim: For the installed Parakeet model, hotwords written as plain words failed to encode and were skipped, while the same word written as BPE pieces
      encoded without error.
    quote: Hotwords written as plain words (Schengen, Shenzhen) failed to encode for the installed model and were skipped; the same word written as BPE pieces
      encoded without error.
    tier: PRIMARY
    contested: False
    source: L1 local probes: installed model files and shipped sherpa-onnx decoder classes (_local/probes.md)
  - cid: L1-C24
    claim: At hotword score 3, sherpa-onnx modified beam search corrected one of two Schengen errors in one recording and none of the Shenzhen errors in the
      other.
    quote: At hotword score 3, modified beam search corrected the second Schengen in fleurs-0073.wav but not the first, and left both Shenzhen errors in
      fleurs-0104.wav.
    tier: PRIMARY
    contested: False
    source: L1 local probes: installed model files and shipped sherpa-onnx decoder classes (_local/probes.md)
  - cid: L1-C25
    claim: At hotword scores 5 and 8, sherpa-onnx modified beam search emitted hundreds of repeated hotword tokens on all probed files, including one whose
      reference lacks the word.
    quote: At hotword score 5 and 8, modified beam search emitted hundreds of repeated Schengen tokens on all three files, including fleurs-0000.wav, whose
      reference does not contain Schengen (511 and 1197 tokens against 41).
    tier: PRIMARY
    contested: False
    source: L1 local probes: installed model files and shipped sherpa-onnx decoder classes (_local/probes.md)

### id: ace040b830c8#4bad72dde1

- **section:** 2.6 What this means for dictatr
- **sentence:** 6. **Do not spend first on exact-homophone disambiguation.** Its ceiling is 1.9–4.4% of read-speech errors (our recommendation) [L1-C02,
  L1-C03].
- **cited:**
  - cid: L1-C02
    claim: On the dictation set, rare/OOV reference words cause 34.9% of errors, near-homophone substitutions 17.0%, and homophones 1.9%.
    quote: On the dictation set, of 106 errors: rare/OOV 37 (34.9%), function/filler 19 (17.9%), near-homophone 18 (17.0%), other substitution 14 (13.2%), other
      insertion 10 (9.4%), other deletion 6 (5.7%), homophone 2 (1.9%).
    tier: PRIMARY
    contested: False
    source: L1 error census of the shipped recognizer (_local/census.md, generated by _local/census.py)
  - cid: L1-C03
    claim: On FLEURS read sentences, rare or out-of-CMUdict words cause 31.5% of errors, near-homophones 16.2% and exact homophones 4.4%.
    quote: On FLEURS, of 591 errors: rare/OOV 186 (31.5%), function/filler 120 (20.3%), near-homophone 96 (16.2%), other substitution 81 (13.7%), other deletion
      44 (7.4%), other insertion 38 (6.4%), homophone 26 (4.4%).
    tier: PRIMARY
    contested: False
    source: L1 error census of the shipped recognizer (_local/census.md, generated by _local/census.py)

### id: 1f61e04395f6#1889ad2666

- **section:** 2.6 What this means for dictatr
- **sentence:** 7. **Keep Parakeet's token times in any combination step**, and treat TDT-specific methods as not directly applicable to this RNN-T export (our
  recommendation) [L1-C10, L1-C26].
- **cited:**
  - cid: L1-C10
    claim: Qwen3-ASR through sherpa-onnx returns no token times, which dictatr's incremental transcript and speaker labels need.
    quote: through sherpa-onnx it decodes 0.43-0.87 s per second of audio, against 0.06-0.08 for either parakeet, and returns no token times, which the
      incremental transcript and speaker labels need.
    tier: PRIMARY
    contested: False
    source: dictatr experiments/README.md at f813a3c
  - cid: L1-C26
    claim: The installed Parakeet Unified export is an RNN-T model (EncDecRNNTBPEModel) whose joiner outputs 1025 classes (1024 tokens plus blank) with no
      duration outputs, so it is not a TDT model.
    quote: The installed Parakeet Unified export is an RNN-T model (encoder metadata model_type EncDecRNNTBPEModel) whose joiner outputs 1025 classes, the
      1024-token vocabulary plus blank, with no duration outputs, so it is not a TDT model.
    tier: PRIMARY
    contested: False
    source: L1 local probes: installed model files and shipped sherpa-onnx decoder classes (_local/probes.md)

### id: 03e42c5c5bf6#2ee07d844e

- **section:** 2.7 Open questions / [NFD]
- **sentence:** - Whether the built-in homophone replacer works for English at all [NFD] [L1-C17].
- **cited:**
  - cid: L1-C17
    claim: sherpa-onnx 1.13.8's Go homophone replacer config takes a lexicon and rule FSTs, and its dictionary-directory field is unused.
    quote: DictDir string // unused Lexicon string RuleFsts string
    tier: PRIMARY
    contested: False
    source: sherpa-onnx Go bindings v1.13.8 (sherpa_onnx.go, Linux module)

### id: ea5525de1d6c#ac3e79c82e

- **section:** 2.7 Open questions / [NFD]
- **sentence:** - Which LM formats and decoding methods the LM config accepts with this model [NFD] [L1-C16].
- **cited:**
  - cid: L1-C16
    claim: sherpa-onnx 1.13.8's Go offline LM config takes a model path and an LM score scale.
    quote: Model string // Path to the model Scale float32 // scale for LM score
    tier: PRIMARY
    contested: False
    source: sherpa-onnx Go bindings v1.13.8 (sherpa_onnx.go, Linux module)

### id: f060dc98974f#96469ba537

- **section:** 3.1 Why vocabulary matters for dictatr
- **sentence:** On 24 read dictations the shipped stream makes 106 errors over 2,152 words (4.93% WER) [L1-C01].
- **cited:**
  - cid: L1-C01
    claim: On the 24 read dictations, the production stream makes 106 errors over 2,152 reference words (4.93% WER): 76 substitutions, 17 deletions and 13
      insertions.
    quote: dictation, production stream (24 read dictations, levelled) source: experiments/results/gpu/stream0-dict-sherpa-unified-norm.jsonl.gz. 24 items, 2152
      reference words, 106 errors, wer 4.93% (substitutions 76, deletions 17, insertions 13).
    tier: PRIMARY
    contested: False
    source: L1 error census of the shipped recognizer (_local/census.md, generated by _local/census.py)

### id: 3d1885bd1479#678c559722

- **section:** 3.1 Why vocabulary matters for dictatr
- **sentence:** Rare or out-of-vocabulary words cause 34.9% of those errors, near-homophones 17.0% and exact homophones 1.9% [L1-C02].
- **cited:**
  - cid: L1-C02
    claim: On the dictation set, rare/OOV reference words cause 34.9% of errors, near-homophone substitutions 17.0%, and homophones 1.9%.
    quote: On the dictation set, of 106 errors: rare/OOV 37 (34.9%), function/filler 19 (17.9%), near-homophone 18 (17.0%), other substitution 14 (13.2%), other
      insertion 10 (9.4%), other deletion 6 (5.7%), homophone 2 (1.9%).
    tier: PRIMARY
    contested: False
    source: L1 error census of the shipped recognizer (_local/census.md, generated by _local/census.py)

### id: f1c9f76e8737#7c06488239

- **section:** 3.1 Why vocabulary matters for dictatr
- **sentence:** FLEURS shows the same shape: 31.5% rare or out-of-CMUdict words, 16.2% near-homophones [L1-C03].
- **cited:**
  - cid: L1-C03
    claim: On FLEURS read sentences, rare or out-of-CMUdict words cause 31.5% of errors, near-homophones 16.2% and exact homophones 4.4%.
    quote: On FLEURS, of 591 errors: rare/OOV 186 (31.5%), function/filler 120 (20.3%), near-homophone 96 (16.2%), other substitution 81 (13.7%), other deletion
      44 (7.4%), other insertion 38 (6.4%), homophone 26 (4.4%).
    tier: PRIMARY
    contested: False
    source: L1 error census of the shipped recognizer (_local/census.md, generated by _local/census.py)

### id: 2bf080abd359#3f7463fb2c

- **section:** 3.1 Why vocabulary matters for dictatr
- **sentence:** Meetings differ: on AMI, function words and fillers cause 51.5% of errors and rare words only 5.1% [L1-C04].
- **cited:**
  - cid: L1-C04
    claim: On AMI headset meeting clips, function words and fillers cause 51.5% of errors, while rare words cause 5.1% and exact homophones 0.5%.
    quote: On AMI headset, of 9570 errors: function/filler 4925 (51.5%), other deletion 1870 (19.5%), other substitution 1079 (11.3%), near-homophone 657
      (6.9%), other insertion 505 (5.3%), rare/OOV 486 (5.1%), homophone 48 (0.5%).
    tier: PRIMARY
    contested: False
    source: L1 error census of the shipped recognizer (_local/census.md, generated by _local/census.py)

### id: 77e4a128662f#f63ada6066

- **section:** 3.1 Why vocabulary matters for dictatr
- **sentence:** Typical dictation misses are kundalini → kadali, schengen → shenzhen and asus → asis [L1-C05].
- **cited:**
  - cid: L1-C05
    claim: The dictation-set top substitutions include the → a (2), kundalini → kadali (2), schengen → shenzhen (1) and asus → asis (1).
    quote: Top substitutions on the dictation set (reference → hypothesis): the → a (2); kundalini → kadali (2); schengen → shenzhen (1); purposefully →
      purposely (1); rip → rib (1); pa → pay (1); amb → am (1); tunafish → tuna (1); etc → fish (1); year → years (1); asus → asis (1); eee → epc (1).
    tier: PRIMARY
    contested: False
    source: L1 error census of the shipped recognizer (_local/census.md, generated by _local/census.py)

### id: e6c60f8ff954#4bad72dde1

- **section:** 3.1 Why vocabulary matters for dictatr
- **sentence:** A user lexicon therefore targets about a third of dictation errors (inferred) [L1-C02, L1-C03].
- **cited:**
  - cid: L1-C02
    claim: On the dictation set, rare/OOV reference words cause 34.9% of errors, near-homophone substitutions 17.0%, and homophones 1.9%.
    quote: On the dictation set, of 106 errors: rare/OOV 37 (34.9%), function/filler 19 (17.9%), near-homophone 18 (17.0%), other substitution 14 (13.2%), other
      insertion 10 (9.4%), other deletion 6 (5.7%), homophone 2 (1.9%).
    tier: PRIMARY
    contested: False
    source: L1 error census of the shipped recognizer (_local/census.md, generated by _local/census.py)
  - cid: L1-C03
    claim: On FLEURS read sentences, rare or out-of-CMUdict words cause 31.5% of errors, near-homophones 16.2% and exact homophones 4.4%.
    quote: On FLEURS, of 591 errors: rare/OOV 186 (31.5%), function/filler 120 (20.3%), near-homophone 96 (16.2%), other substitution 81 (13.7%), other deletion
      44 (7.4%), other insertion 38 (6.4%), homophone 26 (4.4%).
    tier: PRIMARY
    contested: False
    source: L1 error census of the shipped recognizer (_local/census.md, generated by _local/census.py)

### id: cb867687a5b6#ad17e13b0f

- **section:** 3.2 How vendors structure a user lexicon
- **sentence:** | Vendor | Fields / mechanism | Where it acts | cids |
- | Amazon Transcribe | Phrase, SoundsLike, IPA, DisplayAs; SoundsLike and IPA now ignored; 50 Kb file cap | Recognition + display | W14-C01, W14-C02, W14-C05 |
- **cited:**
  - cid: W14-C01
    claim: Amazon Transcribe custom vocabulary tables have four columns: Phrase, SoundsLike, IPA and DisplayAs.
    quote: Vocabulary tables must consist of four columns (Phrase, SoundsLike, IPA, and DisplayAs), which can be included in any order:
    tier: PRIMARY
    contested: False
    source: Creating a custom vocabulary using a table - Amazon Transcribe
  - cid: W14-C02
    claim: Amazon Transcribe has dropped support for its IPA and SoundsLike pronunciation columns; values in them are ignored.
    quote: `IPA` and `SoundsLike` are no longer supported for Custom Vocabulary. Please leave the column empty. Any values in these column will be ignored.
    tier: PRIMARY
    contested: False
    source: Creating a custom vocabulary using a table - Amazon Transcribe
  - cid: W14-C05
    claim: Amazon Transcribe limits each custom vocabulary file to 50 Kb.
    quote: The size limit for each custom vocabulary file is 50 Kb
    tier: PRIMARY
    contested: False
    source: Custom vocabularies - Amazon Transcribe

### id: 7b815e1d2655#d75871868d

- **section:** 3.2 How vendors structure a user lexicon
- **sentence:** | Vendor | Fields / mechanism | Where it acts | cids |
- | Azure | Phrase list with one weight for the whole list; ≤ 2,000 phrases | Recognition | W14-C06, W14-C07 |
- **cited:**
  - cid: W14-C06
    claim: Azure's phrase-list weight raises the likelihood that listed phrases are recognized over the default dictionary, and the setting applies to the
      complete list.
    quote: A higher weight increases the likelihood that phrases from your list are recognized over alternatives in the default dictionary. This setting applies
      to the complete list.
    tier: PRIMARY
    contested: False
    source: Improve recognition accuracy with phrase list
  - cid: W14-C07
    claim: Microsoft says a phrase list should not exceed 2,000 phrases and that a longer phrase list impacts quality and latency.
    quote: If you need to use a large list of phrases, a phrase list shouldn't have more than 2,000 phrases. Note that a longer phrase list will impact quality
      and latency.
    tier: PRIMARY
    contested: False
    source: Improve recognition accuracy with phrase list

### id: 5c80d5801912#7e64007b12

- **section:** 3.2 How vendors structure a user lexicon
- **sentence:** | Vendor | Fields / mechanism | Where it acts | cids |
- | Azure | Lexical text → display text; rewrite rules match case-insensitively, output case-sensitively | Post-recognition | W14-C08, W14-C09 |
- **cited:**
  - cid: W14-C08
    claim: Azure Speech first transcribes audio to lexical text and then transforms the lexical text into display text in a separate stage.
    quote: Speech recognition transcribes audio to lexical text, and then the lexical text is transformed to display text.
    tier: PRIMARY
    contested: False
    source: Display text format training data - Speech service
  - cid: W14-C09
    claim: Azure custom rewrite rules match the original phrase case-insensitively, output the new phrase case-sensitively, and ignore grammar punctuation in
      the original phrase during matching.
    quote: The original phrase is matched (case-insensitive) and replaced with the new phrase (case-sensitive). Grammar punctuation characters in the original
      phrase are ignored during match.
    tier: PRIMARY
    contested: False
    source: Display text format training data - Speech service

### id: cd7ea2db8cfb#7d69094c3a

- **section:** 3.2 How vendors structure a user lexicon
- **sentence:** | Vendor | Fields / mechanism | Where it acts | cids |
- | Google | CustomClass; boost > 0, practical max 20; phrase boost applies only to the whole phrase | Recognition | W14-C18, W14-C19, W14-C21 |
- **cited:**
  - cid: W14-C18
    claim: Google Cloud Speech-to-Text lets users create a CustomClass, a class made of their own list of related items or values.
    quote: You can also create your own `CustomClass`, a class composed of your own custom list of related items or values.
    tier: PRIMARY
    contested: False
    source: Model adaptation - Cloud Speech-to-Text
  - cid: W14-C19
    claim: Google Speech-to-Text boost values must be floats greater than 0, with a practical maximum of 20.
    quote: Boost values must be a float value greater than 0. The practical maximum limit for boost values is 20.
    tier: PRIMARY
    contested: False
    source: Model adaptation - Cloud Speech-to-Text
  - cid: W14-C21
    claim: In Google Speech-to-Text, a boost on a multi-word phrase applies to the entire phrase and only the entire phrase.
    quote: If you assign a boost value to a multi-word phrase, boost is applied to the entire phrase and only the entire phrase.
    tier: PRIMARY
    contested: False
    source: Model adaptation - Cloud Speech-to-Text

### id: 16e15c3ec225#db92d2b8c6

- **section:** 3.2 How vendors structure a user lexicon
- **sentence:** | Vendor | Fields / mechanism | Where it acts | cids |
- | Deepgram | Keyterms: plain terms, no weights; find-and-replace splits timing across output words | Recognition; post | W14-C12, W14-C16 |
- **cited:**
  - cid: W14-C12
    claim: Deepgram's keyterm parameter accepts plain terms only and supports no weights or intensifiers.
    quote: `keyterm` accepts plain terms only—it does not support weights or intensifiers.
    tier: PRIMARY
    contested: False
    source: Keyterm Prompting - Deepgram Docs
  - cid: W14-C16
    claim: In Deepgram's find-and-replace example, the first replacement word kept the original word's start value, and because one word (kpis) was replaced
      with three, the total time was divided roughly evenly between them.
    quote: the replacement word key retains the same start value as the original word kpis. the replacement words have different end values than the original
      word kpis. this is because we replaced one word with three words, so the total time was divided roughly evenly between the words.
    tier: PRIMARY
    contested: False
    source: Find and Replace - Deepgram Docs

### id: 12acbed71ec5#6f7289118f

- **section:** 3.2 How vendors structure a user lexicon
- **sentence:** | Vendor | Fields / mechanism | Where it acts | cids |
- | AssemblyAI | Custom Spelling (from → one-word to); keyterms ≤ 1,000 phrases of ≤ 6 words | Post; recognition | W14-C22, W14-C23 |
- **cited:**
  - cid: W14-C22
    claim: AssemblyAI Custom Spelling matches its from value case-insensitively and outputs its to value case-sensitively; to must be one word while from may
      contain multiple words.
    quote: The value in the `to` key is case-sensitive, but the value in the `from` key isn't. Additionally, the `to` key must only contain one word, while the
      `from` key can contain multiple words.
    tier: PRIMARY
    contested: False
    source: Custom Spelling - AssemblyAI Docs
  - cid: W14-C23
    claim: AssemblyAI keyterms prompting accepts up to 1,000 words or phrases with at most 6 words per phrase, aimed at those terms and related variations or
      contextually similar phrases.
    quote: Keyterms prompting allows you to provide up to 1,000 words or phrases (maximum 6 words per phrase) using the `keyterms_prompt` parameter to improve
      transcription accuracy for those terms and related variations or contextually similar phrases.
    tier: PRIMARY
    contested: False
    source: Prompting and Keyterms - AssemblyAI Docs

### id: 4fdef3dee555#af1b14fa76

- **section:** 3.2 How vendors structure a user lexicon
- **sentence:** | Vendor | Fields / mechanism | Where it acts | cids |
- | Dragon | Spoken form, e.g. "shoo tsee" for Hsueh-tze | Recognition | W14-C24 |
- **cited:**
  - cid: W14-C24
    claim: Dragon's spoken form is the pronunciation it uses to recognize a word, phrase or command, and users set it for words Dragon might not understand
      easily, e.g. spoken form "shoo tsee" for the name Hsueh-tze.
    quote: Pronunciation of the word, phrase, or command. Dragon uses this to recognize your spoken words and phrases. You specify the spoken form to: Provide
      pronunciations for words that Dragon might not understand easily. For example, for the name Hsueh-tze, you could specify spoken form "shoo tsee".
    tier: PRIMARY
    contested: False
    source: Vocabulary Editor dialog box - Dragon Professional Group help

### id: 6a3262b492b2#578985d037

- **section:** 3.2 How vendors structure a user lexicon
- **sentence:** Azure pronunciation files map display form to a spoken form such as "IEEE" → "i triple e", but need a custom-trained model (secondary)
  [W14-C28].
- **cited:**
  - cid: W14-C28
    claim: Azure Custom Speech pronunciation files list, per row, the recognized (display) form, a tab, and a space-delimited spoken form such as "IEEE" -> "i
      triple e"; they require training a custom model.
    quote:
    tier: SECONDARY
    contested: False
    source: Training and testing datasets - Speech service

### id: f94f49fa68ff#e68fcc8fa3

- **section:** 3.2 How vendors structure a user lexicon
- **sentence:** Amazon wants spoken-letter acronyms written A.B.C. and numbers spelled out in Phrase, with digits only in DisplayAs [W14-C03, W14-C04].
- **cited:**
  - cid: W14-C03
    claim: Amazon Transcribe requires acronyms whose letters are spoken individually to be entered as period-separated single letters, and the plural of an
      acronym to be entered with the 's' split off by a hyphen (A.B.C.-s).
    quote: Enter acronyms, or other words whose letters should be pronounced individually, as single letters separated by periods (**A.B.C.**). To enter the
      plural form of an acronym, such as 'ABCs', separate the 's' from the acronym with a hyphen (**A.B.C.-s**).
    tier: PRIMARY
    contested: False
    source: Creating a custom vocabulary using a table - Amazon Transcribe
  - cid: W14-C04
    claim: In Amazon Transcribe custom vocabularies, numbers in the Phrase column must be spelled out and digits are only allowed in DisplayAs.
    quote: If you want to include numbers in the `Phrase` column, you must spell them out. Digits (`0-9`) are only supported in the `DisplayAs` column.
    tier: PRIMARY
    contested: False
    source: Creating a custom vocabulary using a table - Amazon Transcribe

### id: 6b0efb4fa04d#04dac2e61c

- **section:** 3.2 How vendors structure a user lexicon
- **sentence:** Azure's written-form patterns fail when users say an acronym colloquially, e.g. "zippy twenty two" [W14-C11].
- **cited:**
  - cid: W14-C11
    claim: Microsoft's docs state that a written-form pattern such as ZPI-\d\d is unlikely to work when users pronounce the acronym colloquially, e.g. saying
      "zippy twenty two".
    quote: For example, there can be colloquial pronunciations for initials and acronyms - `ZPI` might be spoken as `zippy`. In this case, a pattern like
      `ZPI-\d\d` is unlikely to work if a user says `zippy twenty two`.
    tier: PRIMARY
    contested: False
    source: Display text format training data - Speech service

### id: d5c31841edfc#3b1fda7394

- **section:** 3.2 How vendors structure a user lexicon
- **sentence:** Deepgram's malformed keyterms return no error and boost nothing [W14-C13].
- **cited:**
  - cid: W14-C13
    claim: Deepgram's malformed keyterm forms return no error; the API treats each as a single literal keyterm and silently boosts nothing.
    quote: None of the **Don't** forms return an error—the API accepts the value and treats it as a single literal keyterm, so it silently boosts nothing
      instead of failing.
    tier: PRIMARY
    contested: False
    source: Keyterm Prompting - Deepgram Docs

### id: 825f5010e11c#4253cc10fb

- **section:** 3.2 How vendors structure a user lexicon
- **sentence:** Its output may not match the keyterm's formatting [W14-C15]. dictatr already has the post-recognition layer: ApplyCustomWords replaces
  whole-word, case-insensitive mishearings [L1-C12].
- **cited:**
  - cid: W14-C15
    claim: Deepgram says the final transcript may not exactly match a keyterm's formatting even though the model was trained with formatted keyterms.
    quote: Note that while the model was trained with formatted keyterms, the final transcription may not always exactly match the keyterm's formatting.
    tier: PRIMARY
    contested: False
    source: Keyterm Prompting - Deepgram Docs
  - cid: L1-C12
    claim: dictatr's ApplyCustomWords replaces whole-word, case-insensitive mishearings.
    quote: ApplyCustomWords replaces whole-word, case-insensitive mishearings.
    tier: PRIMARY
    contested: False
    source: dictatr internal/text/cleanup.go at f813a3c

### id: 117b9d58ac0f#10e615d7f3

- **section:** 3.2 How vendors structure a user lexicon
- **sentence:** Its LLM polish prompt also carries the user's preferred spellings [L1-C14].
- **cited:**
  - cid: L1-C14
    claim: dictatr's polish prompt contains the primary transcript, an optional independent ASR hypothesis and the user's preferred spellings.
    quote: polishprompt returns messages containing the primary transcript, an optional // independent asr hypothesis and the user's preferred spellings.
    tier: PRIMARY
    contested: False
    source: dictatr internal/text/polish.go at f813a3c

### id: f6296b877e4d#2dd8bf3f27

- **section:** 3.3 Phonetic-similarity correction and its precision limit
- **sentence:** SpellMapper retrieves candidates from misspelled n-gram mappings, with up to 90% recall in the top 10 on Spoken Wikipedia [W3-C01].
- **cited:**
  - cid: W3-C01
    claim: SpellMapper's candidate retrieval based on misspelled n-gram mappings reaches up to 90% recall with only the top 10 candidates on Spoken Wikipedia.
    quote: a novel algorithm for candidate retrieval, based on misspelled n-gram mappings, which gives up to 90% recall with just the top 10 candidates on
      Spoken Wikipedia
    tier: PRIMARY
    contested: False
    source: SpellMapper: A non-autoregressive neural spellchecker for ASR customization with candidate retrieval based on n-gram mappings

### id: 63ff58f8f515#f4e452a5cd

- **section:** 3.3 Phonetic-similarity correction and its precision limit
- **sentence:** It cuts WER by 6.4–21.4% relative on three public datasets (contested) [W3-C02].
- **cited:**
  - cid: W3-C02
    claim: SpellMapper post-correction gives a 6.4–21.4% relative WER decrease on three public datasets from different domains.
    quote: The proposed spellchecking approach demonstrates sustainable improvement (6.4-21.4% relative WER decrease) on three public datasets from different
      domains
    tier: PRIMARY
    contested: True
    source: SpellMapper (full text, HTML v1)

### id: 5b924d0e89a4#95c69f292c

- **section:** 3.3 Phonetic-similarity correction and its precision limit
- **sentence:** On a transducer not used in its data preparation, the gain is similar, with recall 1.8–7.2% lower and precision 0.2–4.7% lower [W3-C03].
- **cited:**
  - cid: W3-C03
    claim: Applied to a transducer ASR model that was not used in its data preparation, SpellMapper gives a WER improvement similar to that on the CTC model,
      with recall lower by 1.8–7.2% and precision lower by 0.2–4.7%.
    quote: Note that transducer ASR model was not used in any stage of data preparation for the spellchecking model. Still, the post-correction gives a similar
      WER improvement, though recall and precision are slightly decreased (recall by 1.8-7.2%, precision by 0.2-4.7%), compared to the CTC model.
    tier: PRIMARY
    contested: False
    source: SpellMapper (full text, HTML v1)

