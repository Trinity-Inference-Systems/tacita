# Entailment batch tiebreak-r2-000: sentences mode, rubric v4
This view has 365 lines and 11 items. The file reader shows at most 300 lines per call: read every line, paging with ranges such as `:301-600`, before writing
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
Write one JSON row per item to verdicts/<JUDGE>/tiebreak-r2-000.jsonl, with the label under the key "verdict": {"id": "<item id>", "verdict": "<label>",
"reason": "<one sentence>"} plus any fields the rubric adds.

## Items

### id: db6140b2b37d#c84588cf59

- **section:** 1.1 The answer
- **sentence:** No technique in this report has a measured WER reduction on Parakeet Unified within dictatr's pipeline, apart from window level normalization,
  which dictatr already ships (+3.55 points plain WER, 95% interval +1.14 to +6.88) (inferred) [L1-C09]. dictatr's only benchmark dictations are read FLEURS
  sentences [L1-C44], so they do not reflect the user's own vocabulary.
- **cited:**
  - cid: L1-C09
    claim: In dictatr's experiments, normalization moved the 24-dictation production stream from 9.21% before to 5.65% after, a +3.55-point plain-WER difference
      (95% interval +1.14 to +6.88) favouring normalization.
    quote: Before and after, scored with `eval/wer_normalized.py` (`scores.txt`; a positive difference favours normalization):
    
    | Speech | Set | Before | After | Difference, plain (95% interval) |
    | --- | --- | --- | --- | --- |
    | Dictation, production stream | 24 dictations | 9.21% | 5.65% | +3.55 (+1.14, +6.88) |
    tier: PRIMARY
    contested: False
    source: dictatr experiments/README.md at f813a3c
  - cid: L1-C44
    claim: dictatr's benchmark dictations are made of read FLEURS sentences.
    quote: These dictations are read FLEURS sentences, where v2 is stronger; see the recognizer comparison below.
    tier: PRIMARY
    contested: False
    source: dictatr experiments/README.md at f813a3c
- **_rubric_version:** 4

### id: e8c5236e47b5#1cc0d6bf67

- **section:** 1.2 Key findings
- **sentence:** The Vulkan path for the same Unified weights is measured on this 8845H/780M: release-to-text p90 0.51→0.20 s [L1-C36], 0.51→0.09 CPU-s per
  audio-s [L1-C37], 1.3–1.6 vs 1.8–2.7 GB [L1-C38], WER tied on levelled input [L1-C39].
- **cited:**
  - cid: L1-C36
    claim: In dictatr's GPU benchmark on the Ryzen 7 8845H, transcribe.cpp on Vulkan cut production-stream release-to-text from p50 0.33 s and p90 0.51 s to
      0.15 s and 0.20 s.
    quote: In the production stream, release-to-text drops from p50 0.33 s and p90 0.51 s to 0.15 s and 0.20 s.
    tier: PRIMARY
    contested: False
    source: dictatr experiments/README.md at f813a3c
  - cid: L1-C37
    claim: In dictatr's GPU benchmark, transcribe.cpp on Vulkan needed 0.09 CPU-seconds per audio-second in the real-time stream against 0.51 for sherpa-onnx.
    quote: - **CPU use:** Vulkan needs 0.012–0.015 CPU seconds per second of audio for whole clips, against 0.18 for sherpa-onnx. In the real-time stream it
      needs 0.09 against 0.51.
    tier: PRIMARY
    contested: False
    source: dictatr experiments/README.md at f813a3c
  - cid: L1-C38
    claim: In dictatr's GPU benchmark, total memory for Parakeet Unified on transcribe.cpp Vulkan was 1.3–1.6 GB against 1.8–2.7 GB for the sherpa-onnx int8
      process.
    quote: - **sherpa-onnx:** a process with only the int8 recognizer peaks at 1.8 GB RSS in the stream and 2.7 GB for whole 68 s recordings, all of it
      anonymous memory.
      - **transcribe.cpp on Vulkan:** process RSS of 0.3–0.8 GB, plus 0.7–1.2 GB of GTT and at most 0.16 GB of VRAM. The 697 MiB of weights live in GTT, outside
      the RSS. On this integrated GPU both GTT and the carve-out are system memory. For Unified the total is 1.3–1.6 GB against 1.8–2.7 GB, 0.3–1.25 GB less.
    tier: PRIMARY
    contested: False
    source: dictatr experiments/README.md at f813a3c
  - cid: L1-C39
    claim: In dictatr's GPU benchmark with level normalization, the 24 dictations through transcript.Stream scored 4.37% with sherpa-onnx int8 and 4.18% with
      transcribe.cpp Q8_0 on Vulkan, a difference of −0.19 points (95% interval −0.54 to +0.19).
    quote: | Set | sherpa-onnx int8 | transcribe.cpp Q8_0 (Vulkan) | transcribe.cpp − sherpa-onnx (95% interval) | Without normalization, sherpa-onnx /
      transcribe.cpp |
    | --- | --- | --- | --- | --- |
    | 24 dictations, `transcript.Stream` | 4.37% | 4.18% | −0.19 (−0.54, +0.19) | 8.09% / 4.18% |
    tier: PRIMARY
    contested: False
    source: dictatr experiments/README.md at f813a3c
- **_rubric_version:** 4

### id: fb82e6ebcd22#36d4a7b338

- **section:** 1.3 Top actions
- **sentence:** Offer the measured Vulkan decoder as an opt-in on the 780M; it lowers latency and memory, not WER (our recommendation) [L1-C36, L1-C38, L1-C39].
- **cited:**
  - cid: L1-C36
    claim: In dictatr's GPU benchmark on the Ryzen 7 8845H, transcribe.cpp on Vulkan cut production-stream release-to-text from p50 0.33 s and p90 0.51 s to
      0.15 s and 0.20 s.
    quote: In the production stream, release-to-text drops from p50 0.33 s and p90 0.51 s to 0.15 s and 0.20 s.
    tier: PRIMARY
    contested: False
    source: dictatr experiments/README.md at f813a3c
  - cid: L1-C38
    claim: In dictatr's GPU benchmark, total memory for Parakeet Unified on transcribe.cpp Vulkan was 1.3–1.6 GB against 1.8–2.7 GB for the sherpa-onnx int8
      process.
    quote: - **sherpa-onnx:** a process with only the int8 recognizer peaks at 1.8 GB RSS in the stream and 2.7 GB for whole 68 s recordings, all of it
      anonymous memory.
      - **transcribe.cpp on Vulkan:** process RSS of 0.3–0.8 GB, plus 0.7–1.2 GB of GTT and at most 0.16 GB of VRAM. The 697 MiB of weights live in GTT, outside
      the RSS. On this integrated GPU both GTT and the carve-out are system memory. For Unified the total is 1.3–1.6 GB against 1.8–2.7 GB, 0.3–1.25 GB less.
    tier: PRIMARY
    contested: False
    source: dictatr experiments/README.md at f813a3c
  - cid: L1-C39
    claim: In dictatr's GPU benchmark with level normalization, the 24 dictations through transcript.Stream scored 4.37% with sherpa-onnx int8 and 4.18% with
      transcribe.cpp Q8_0 on Vulkan, a difference of −0.19 points (95% interval −0.54 to +0.19).
    quote: | Set | sherpa-onnx int8 | transcribe.cpp Q8_0 (Vulkan) | transcribe.cpp − sherpa-onnx (95% interval) | Without normalization, sherpa-onnx /
      transcribe.cpp |
    | --- | --- | --- | --- | --- |
    | 24 dictations, `transcript.Stream` | 4.37% | 4.18% | −0.19 (−0.54, +0.19) | 8.09% / 4.18% |
    tier: PRIMARY
    contested: False
    source: dictatr experiments/README.md at f813a3c
- **_rubric_version:** 4

### id: 6238d0f419f3#1cc3ee1dcb

- **section:** 5.7 What this means for dictatr
- **sentence:** Accept only with ≤ 100 ms added p90 and ≤ ~300 MB, scored on rare/OOV errors [L1-C02] on the 24 dictations and on a held-out personal set, since
  the 24 are read FLEURS sentences [L1-C44] (our recommendation).
- **cited:**
  - cid: L1-C02
    claim: On the dictation set, rare/OOV reference words cause 34.9% of errors, near-homophone substitutions 17.0%, and homophones 1.9%.
    quote: On the dictation set, of 106 errors: rare/OOV 37 (34.9%), function/filler 19 (17.9%), near-homophone 18 (17.0%), other substitution 14 (13.2%), other
      insertion 10 (9.4%), other deletion 6 (5.7%), homophone 2 (1.9%).
    tier: PRIMARY
    contested: False
    source: L1 error census of the shipped recognizer (_local/census.md, generated by _local/census.py)
  - cid: L1-C44
    claim: dictatr's benchmark dictations are made of read FLEURS sentences.
    quote: These dictations are read FLEURS sentences, where v2 is stronger; see the recognizer comparison below.
    tier: PRIMARY
    contested: False
    source: dictatr experiments/README.md at f813a3c
- **_rubric_version:** 4

### id: e44f19db205a#d8e4c1b355

- **section:** 7.6 What this means for dictatr
- **sentence:** The formatted set must be new: the 24 read FLEURS dictations have little to format [L1-C44].
- **cited:**
  - cid: L1-C44
    claim: dictatr's benchmark dictations are made of read FLEURS sentences.
    quote: These dictations are read FLEURS sentences, where v2 is stronger; see the recognizer comparison below.
    tier: PRIMARY
    contested: False
    source: dictatr experiments/README.md at f813a3c
- **_rubric_version:** 4

### id: e6a8bf925097#c84588cf59

- **section:** 8.2 Level, AGC, clipping, device and codec
- **sentence:** On the 24 dictations (read FLEURS sentences, not the user's own vocabulary [L1-C44]), this cut plain WER (wer_normalized.py) from 9.21% to
  5.65%, a +3.55-point difference with a 95% interval of +1.14 to +6.88 [L1-C09].
- **cited:**
  - cid: L1-C44
    claim: dictatr's benchmark dictations are made of read FLEURS sentences.
    quote: These dictations are read FLEURS sentences, where v2 is stronger; see the recognizer comparison below.
    tier: PRIMARY
    contested: False
    source: dictatr experiments/README.md at f813a3c
  - cid: L1-C09
    claim: In dictatr's experiments, normalization moved the 24-dictation production stream from 9.21% before to 5.65% after, a +3.55-point plain-WER difference
      (95% interval +1.14 to +6.88) favouring normalization.
    quote: Before and after, scored with `eval/wer_normalized.py` (`scores.txt`; a positive difference favours normalization):
    
    | Speech | Set | Before | After | Difference, plain (95% interval) |
    | --- | --- | --- | --- | --- |
    | Dictation, production stream | 24 dictations | 9.21% | 5.65% | +3.55 (+1.14, +6.88) |
    tier: PRIMARY
    contested: False
    source: dictatr experiments/README.md at f813a3c
- **_rubric_version:** 4

### id: 0c56a2938959#c32e72c2c2

- **section:** 9.1 What dictatr runs today
- **sentence:** With levelled input, WER tied: 4.37% on sherpa-onnx against 4.18% on transcribe.cpp (wer_normalized.py scoring) [L1-C39].
- **cited:**
  - cid: L1-C39
    claim: In dictatr's GPU benchmark with level normalization, the 24 dictations through transcript.Stream scored 4.37% with sherpa-onnx int8 and 4.18% with
      transcribe.cpp Q8_0 on Vulkan, a difference of −0.19 points (95% interval −0.54 to +0.19).
    quote: | Set | sherpa-onnx int8 | transcribe.cpp Q8_0 (Vulkan) | transcribe.cpp − sherpa-onnx (95% interval) | Without normalization, sherpa-onnx /
      transcribe.cpp |
    | --- | --- | --- | --- | --- |
    | 24 dictations, `transcript.Stream` | 4.37% | 4.18% | −0.19 (−0.54, +0.19) | 8.09% / 4.18% |
    tier: PRIMARY
    contested: False
    source: dictatr experiments/README.md at f813a3c
- **_rubric_version:** 4

### id: 5618a7e235a4#d8e4c1b355

- **section:** 12.1 Basis for the ranking
- **sentence:** The 24 benchmark dictations are made of read FLEURS sentences [L1-C44].
- **cited:**
  - cid: L1-C44
    claim: dictatr's benchmark dictations are made of read FLEURS sentences.
    quote: These dictations are read FLEURS sentences, where v2 is stronger; see the recognizer comparison below.
    tier: PRIMARY
    contested: False
    source: dictatr experiments/README.md at f813a3c
- **_rubric_version:** 4

### id: e4b3d2171e45#9737fc481f

- **section:** 12.1 Basis for the ranking
- **sentence:** The same levelled stream scores 4.37% with wer_normalized.py [L1-C39] and 5.65% plain [L1-C09].
- **cited:**
  - cid: L1-C39
    claim: In dictatr's GPU benchmark with level normalization, the 24 dictations through transcript.Stream scored 4.37% with sherpa-onnx int8 and 4.18% with
      transcribe.cpp Q8_0 on Vulkan, a difference of −0.19 points (95% interval −0.54 to +0.19).
    quote: | Set | sherpa-onnx int8 | transcribe.cpp Q8_0 (Vulkan) | transcribe.cpp − sherpa-onnx (95% interval) | Without normalization, sherpa-onnx /
      transcribe.cpp |
    | --- | --- | --- | --- | --- |
    | 24 dictations, `transcript.Stream` | 4.37% | 4.18% | −0.19 (−0.54, +0.19) | 8.09% / 4.18% |
    tier: PRIMARY
    contested: False
    source: dictatr experiments/README.md at f813a3c
  - cid: L1-C09
    claim: In dictatr's experiments, normalization moved the 24-dictation production stream from 9.21% before to 5.65% after, a +3.55-point plain-WER difference
      (95% interval +1.14 to +6.88) favouring normalization.
    quote: Before and after, scored with `eval/wer_normalized.py` (`scores.txt`; a positive difference favours normalization):
    
    | Speech | Set | Before | After | Difference, plain (95% interval) |
    | --- | --- | --- | --- | --- |
    | Dictation, production stream | 24 dictations | 9.21% | 5.65% | +3.55 (+1.14, +6.88) |
    tier: PRIMARY
    contested: False
    source: dictatr experiments/README.md at f813a3c
- **_rubric_version:** 4

### id: 13588f9e2ccf#1cc0d6bf67

- **section:** 12.2 Do first
- **sentence:** | Change | Targets | Evidence | Expected effect | Cost/risk | Evaluate |
- | Optional Vulkan decoder (transcribe.cpp) on the 780M, same Unified weights | Latency, CPU, memory | L1-C36, L1-C37, L1-C38, L1-C39 | Measured on this
  8845H/780M: release-to-text p90 0.51→0.20 s [L1-C36], 0.51→0.09 CPU-s per audio-s [L1-C37], 1.3–1.6 vs 1.8–2.7 GB total [L1-C38]; WER tied on levelled input
  [L1-C39] | Lowers latency and memory, not WER; long-run memory and other OSes [NFD] | evaldaemon p90, RSS, WER per release |
- **cited:**
  - cid: L1-C36
    claim: In dictatr's GPU benchmark on the Ryzen 7 8845H, transcribe.cpp on Vulkan cut production-stream release-to-text from p50 0.33 s and p90 0.51 s to
      0.15 s and 0.20 s.
    quote: In the production stream, release-to-text drops from p50 0.33 s and p90 0.51 s to 0.15 s and 0.20 s.
    tier: PRIMARY
    contested: False
    source: dictatr experiments/README.md at f813a3c
  - cid: L1-C37
    claim: In dictatr's GPU benchmark, transcribe.cpp on Vulkan needed 0.09 CPU-seconds per audio-second in the real-time stream against 0.51 for sherpa-onnx.
    quote: - **CPU use:** Vulkan needs 0.012–0.015 CPU seconds per second of audio for whole clips, against 0.18 for sherpa-onnx. In the real-time stream it
      needs 0.09 against 0.51.
    tier: PRIMARY
    contested: False
    source: dictatr experiments/README.md at f813a3c
  - cid: L1-C38
    claim: In dictatr's GPU benchmark, total memory for Parakeet Unified on transcribe.cpp Vulkan was 1.3–1.6 GB against 1.8–2.7 GB for the sherpa-onnx int8
      process.
    quote: - **sherpa-onnx:** a process with only the int8 recognizer peaks at 1.8 GB RSS in the stream and 2.7 GB for whole 68 s recordings, all of it
      anonymous memory.
      - **transcribe.cpp on Vulkan:** process RSS of 0.3–0.8 GB, plus 0.7–1.2 GB of GTT and at most 0.16 GB of VRAM. The 697 MiB of weights live in GTT, outside
      the RSS. On this integrated GPU both GTT and the carve-out are system memory. For Unified the total is 1.3–1.6 GB against 1.8–2.7 GB, 0.3–1.25 GB less.
    tier: PRIMARY
    contested: False
    source: dictatr experiments/README.md at f813a3c
  - cid: L1-C39
    claim: In dictatr's GPU benchmark with level normalization, the 24 dictations through transcript.Stream scored 4.37% with sherpa-onnx int8 and 4.18% with
      transcribe.cpp Q8_0 on Vulkan, a difference of −0.19 points (95% interval −0.54 to +0.19).
    quote: | Set | sherpa-onnx int8 | transcribe.cpp Q8_0 (Vulkan) | transcribe.cpp − sherpa-onnx (95% interval) | Without normalization, sherpa-onnx /
      transcribe.cpp |
    | --- | --- | --- | --- | --- |
    | 24 dictations, `transcript.Stream` | 4.37% | 4.18% | −0.19 (−0.54, +0.19) | 8.09% / 4.18% |
    tier: PRIMARY
    contested: False
    source: dictatr experiments/README.md at f813a3c
- **_rubric_version:** 4

### id: eb462e5622d9#1a7c12165f

- **section:** 12.3 Measure next
- **sentence:** | Change | Targets | Evidence | Expected effect | Cost/risk | Evaluate |
- | fp32 vs int8 encoder A/B as a diagnostic only; if int8 loses, per-channel MatMul-only int8 | Residual int8 loss after levelling | W11-C01, W11-C05, W11-C06,
  W11-C14, W11-C18, L1-C39, L1-C42 | TDT v3 only: Vesper int8 18.26% vs fp32 8.28% (one app's issue) [W11-C01]; WordFlow int8 19.3% vs fp32 10.3% [W11-C18] vs
  per-channel re-quant 11.1% [W11-C06]; v2 int8 scored 11.0% in the same comparison [W11-C05]. Unified int8 already ties transcribe.cpp's export on levelled
  input [L1-C39]; Unified 4-bit 5.75% vs int8 5.45%, within noise [W11-C14] | fp32 added 1.32 GB RSS on the v2 control [L1-C42]: never shippable. Re-quant was
  881 MB / 1.45 GB on v3 [W11-C06]; check against the 300 MB bar | All sets; empty outputs |
- **cited:**
  - cid: W11-C01
    claim: Vesper reports that sherpa-onnx's dynamic INT8 Parakeet TDT v3 artifacts (QUInt8 encoder, dynamic activation quantization) scored 18.26% WER versus
      8.28% for the same model in FP32 on 72 public FLEURS en-US clips.
    quote: The shipped Parakeet CPU artifacts use sherpa-onnx's dynamic INT8 quantization (QUInt8 encoder, dynamic activation quantization). On 72 public FLEURS
      en-US clips through the Vesper engine ([#233](https://github.com/rahulsharmavishwakarma/vesper/issues/233) comment, 21 Oct 2026), Parakeet TDT v3 INT8
      scored **18.26% WER** against **8.28%** for the same model in FP32.
    tier: PRIMARY
    contested: False
    source: Replace dynamic INT8 Parakeet CPU artifacts with 4-bit weight-only quantization (Vesper issue #251)
  - cid: W11-C05
    claim: WordFlow found the Parakeet v3 int8 accuracy loss comes from the int8 encoder: an fp32 encoder with the int8 decoder is fine, while an int8 encoder
      with the fp32 decoder is not.
    quote: v3 int8 (before) 19.3% 5 v3 fp32 (this pr) 10.3% 0 v3 fp16 10.3% 0 (but 3x slower on cpu) v2 int8 11.0% 0 - the cause is the int8 encoder. an fp32
      encoder with the int8 decoder is fine; an int8 encoder with the fp32 decoder is not.
    tier: PRIMARY
    contested: False
    source: Run Parakeet v3 in full precision: its int8 encoder drops sentences (WordFlow PR #88)
  - cid: W11-C06
    claim: WordFlow's own per-channel dynamic int8 re-quantization of the fp32 encoder, MatMuls only, gave 11.1% WER with no truncations at 881 MB and 1.45 GB
      of memory, and ran faster than the existing int8.
    quote: Re-quantizing the fp32 encoder ourselves (per-channel dynamic int8 on MatMuls only) gave **11.1% WER with no truncations, at 881 MB and 1.45 GB of
      memory**. It also ran faster than the current int8.
    tier: PRIMARY
    contested: False
    source: Run Parakeet v3 in full precision: its int8 encoder drops sentences (WordFlow PR #88)
  - cid: W11-C14
    claim: For Parakeet v2 and Parakeet Unified, 4-bit weight-only showed no gain on 94 held-out clips (v2 4.95% to 5.05%, Unified 5.45% to 5.75%), both within
      noise and slower.
    quote: Parakeet v2 and Unified: 4-bit weight-only showed no gain on 94 held-out clips (v2 4.95% → 5.05%, Unified 5.45% → 5.75%; both within noise and
      slower).
    tier: PRIMARY
    contested: False
    source: Replace dynamic INT8 Parakeet CPU artifacts with 4-bit weight-only quantization (Vesper issue #251)
  - cid: W11-C18
    claim: In WordFlow's Parakeet v3 comparison, fp16 matched fp32 at 10.3% WER with no cut-short outputs but was 3x slower on CPU, while the int8 export had
      19.3% WER and 5 cut-short or empty outputs.
    quote: | model                 | word error rate | cut short / empty        | | --------------------- | --------------- | ------------------------ | | v3
      int8 (before)      | 19.3%           | 5                        | | **v3 fp32 (this PR)** | **10.3%**       | **0**                    | | v3 fp16
      | 10.3%           | 0 (but 3x slower on CPU) |
    tier: PRIMARY
    contested: False
    source: Run Parakeet v3 in full precision: its int8 encoder drops sentences (WordFlow PR #88)
  - cid: L1-C39
    claim: In dictatr's GPU benchmark with level normalization, the 24 dictations through transcript.Stream scored 4.37% with sherpa-onnx int8 and 4.18% with
      transcribe.cpp Q8_0 on Vulkan, a difference of −0.19 points (95% interval −0.54 to +0.19).
    quote: | Set | sherpa-onnx int8 | transcribe.cpp Q8_0 (Vulkan) | transcribe.cpp − sherpa-onnx (95% interval) | Without normalization, sherpa-onnx /
      transcribe.cpp |
    | --- | --- | --- | --- | --- |
    | 24 dictations, `transcript.Stream` | 4.37% | 4.18% | −0.19 (−0.54, +0.19) | 8.09% / 4.18% |
    tier: PRIMARY
    contested: False
    source: dictatr experiments/README.md at f813a3c
  - cid: L1-C42
    claim: In dictatr's whole-clip benchmark, the Parakeet TDT v2 fp32 sherpa-onnx control peaked at 3.39 GB RSS against 2.07 GB for v2 int8.
    quote: | Engine | Model | Path | WER | Latency p50 / p90 / max | CPU-s per audio-s | Peak memory | | --- | --- | --- | --- | --- | --- | --- | | sherpa-onnx
      CPU | Unified int8 | whole clip | 15.61% | 1.96 / 3.12 / 3.36 s | 0.185 | RSS 2.73 GB | | sherpa-onnx CPU | v2 int8 | whole clip | 10.36% | 1.87 / 3.01 /
      3.28 s | 0.178 | RSS 2.07 GB | | sherpa-onnx CPU | v2 fp32 | whole clip | 10.13% | 2.29 / 3.64 / 3.91 s | 0.219 | RSS 3.39 GB |
    tier: PRIMARY
    contested: False
    source: dictatr experiments/README.md at f813a3c
- **_rubric_version:** 4

