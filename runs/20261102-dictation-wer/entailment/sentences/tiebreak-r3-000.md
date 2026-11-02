# Entailment batch tiebreak-r3-000: sentences mode, rubric v4
This view has 327 lines and 9 items. The file reader shows at most 300 lines per call: read every line, paging with ranges such as `:301-600`, before writing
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
Write one JSON row per item to verdicts/<JUDGE>/tiebreak-r3-000.jsonl, with the label under the key "verdict": {"id": "<item id>", "verdict": "<label>",
"reason": "<one sentence>"} plus any fields the rubric adds.

## Items

### id: 643cf48750db#56a57fd42c

- **section:** 1.2 Key findings
- **sentence:** A GGUF Q8_0 export of Parakeet Unified run by transcribe.cpp on Vulkan is measured on this Ryzen 7 8845H / Radeon 780M (Mesa RADV) [L1-C39,
  L1-C52]: release-to-text p90 0.51→0.20 s [L1-C36], 0.51→0.09 CPU-s per audio-s [L1-C37], 1.3–1.6 vs 1.8–2.7 GB total memory [L1-C38], WER tied on levelled
  input [L1-C39].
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
  - cid: L1-C52
    claim: dictatr's GPU benchmark ran on a Ryzen 7 8845H with a Radeon 780M integrated GPU using Mesa RADV Vulkan.
    quote: - **Machine:** Ryzen 7 8845H (8 cores), Radeon 780M integrated GPU (2 GB carve-out, Mesa 26.0.8 RADV, Vulkan 1.4), 28 GB RAM
    tier: PRIMARY
    contested: False
    source: dictatr experiments/README.md at f813a3c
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
- **_rubric_version:** 4

### id: 72c3c28e35ac#d381166f44

- **section:** 3.1 Why vocabulary matters for dictatr
- **sentence:** A user lexicon can reach at most about a third of these errors; the real share is likely lower, since some of the class may be compound or
  number-format scoring artefacts and a lexicon only fixes words the user lists (inferred) [L1-C02, L1-C47].
- **cited:**
  - cid: L1-C02
    claim: On the dictation set, rare/OOV reference words cause 34.9% of errors, near-homophone substitutions 17.0%, and homophones 1.9%.
    quote: On the dictation set, of 106 errors: rare/OOV 37 (34.9%), function/filler 19 (17.9%), near-homophone 18 (17.0%), other substitution 14 (13.2%), other
      insertion 10 (9.4%), other deletion 6 (5.7%), homophone 2 (1.9%).
    tier: PRIMARY
    contested: False
    source: L1 error census of the shipped recognizer (_local/census.md, generated by _local/census.py)
  - cid: L1-C47
    claim: The L1 error census scores with Whisper's English normalizer and does not merge compounds, so its WERs run slightly above wer_normalized.py's
      (dictation 4.37%, AMI 9.53% on 12,542 shared clips).
    quote: Whisper English normalization, kaldialign alignment, CMUdict pronunciations (stress ignored), wordfreq Zipf < 3 or not in CMUdict counts as rare/OOV.
      Compounds are not merged, so WERs run slightly above experiments/eval/wer_normalized.py (dictation 4.37%, AMI 9.53% on its 12,542 shared clips).
    tier: PRIMARY
    contested: False
    source: L1 error census of the shipped recognizer (_local/census.md, generated by _local/census.py)
- **_rubric_version:** 4

### id: c3b33cbacf18#d0b364ac7e

- **section:** 4.7 What this means for dictatr
- **sentence:** (d) Replace only when the score ratio clears a threshold, and sweep it: in the masked-LM study a value of 100 almost eliminated false alarms at
  about 8% missed errors, while the chosen 10 balanced the two [W4-C30].
- **cited:**
  - cid: W4-C30
    claim: On the threshold trade-off chart (Figure 3), a value of 100 could almost entirely eliminate false alarms while missing only about 8% of RWSEs,
      whereas the chosen value of 10 balances the two.
    quote: figure 3 shows the resulting trade-off. interestingly, our intuitive choice of 10 is already a sensible one striking a good balance between missing
      out on detection and producing too many false alarms. the chart also shows that e.g. with a value of 100, we could almost entirely eliminate false alarms
      and only miss about 8% of rwses.
    tier: PRIMARY
    contested: False
    source: Transformer-Based Real-Word Spelling Error Feedback with Configurable Confusion Sets
- **_rubric_version:** 4

### id: b1957eb924cb#d3c9876d87

- **section:** 5.7 What this means for dictatr
- **sentence:** If deletions dominate, sweep blank penalty [L1-C15]; in NGPU-LM's tests, blank dominance raised deletions when LM scores were added [W2-C04],
  and whether it also drives dictatr's LM-free beam regression is untested [NFD].
- **cited:**
  - cid: L1-C15
    claim: sherpa-onnx 1.13.8's Go offline recognizer config offers greedy_search or modified_beam_search decoding plus hotwords file and score, blank penalty,
      rule FSTs/FARs and a homophone replacer.
    quote: // Valid decoding method: greedy_search, modified_beam_search DecodingMethod string // Used only when DecodingMethod is modified_beam_search.
      MaxActivePaths int HotwordsFile string HotwordsScore float32 BlankPenalty float32 RuleFsts string RuleFars string Hr HomophoneReplacerConfig
    tier: PRIMARY
    contested: False
    source: sherpa-onnx Go bindings v1.13.8 (sherpa_onnx.go, Linux module)
  - cid: W2-C04
    claim: Directly adding LM scores to transducer scores increased the deletion rate because the blank symbol, which the LM does not score, dominates.
    quote: In initial experiments, we found that directly combining transducer and language model scores led to an increased deletion rate. This issue arises
      due to the dominance of the blank symbol (which is not scored by LM), negatively impacting performance.
    tier: PRIMARY
    contested: False
    source: NGPU-LM: GPU-Accelerated N-Gram Language Model for Context-Biasing in Greedy ASR Decoding
- **_rubric_version:** 4

### id: 52eb855a8f43#16e1e7a4be

- **section:** 8.5 What this means for dictatr
- **sentence:** | Action | Cost / risk | Evaluation | Claims |
- | Do not add a neural denoiser; if one is tried, mix back raw signal (our recommendation) | Adds CPU and memory; artifact risk. The ~20% gain is on CHiME-3
  real recordings; for Whisper only weak correction helped (contested) | Sweep the mix ratio in asrlab on noisy clips | W8-C02, W8-C04, W8-C14 (contested),
  W8-C12 |
- **cited:**
  - cid: W8-C02
    claim: Iwamoto et al. experimentally identify the artifact component of speech-enhancement error as the main cause of ASR performance degradation, and find
      that mitigating the artifact can greatly improve ASR performance.
    quote: we experimentally identify the artifact component as the main cause of performance degradation, and we find that mitigating the artifact can greatly
      improve asr performance.
    tier: PRIMARY
    contested: False
    source: How bad are artifacts?: Analyzing the impact of speech enhancement errors on ASR
  - cid: W8-C04
    claim: The OA method gave about 20% relative WER improvement on the CHiME-3 real-recording test set for scaling ω_obs in the range [0.3, 0.8].
    quote: the oa method was not overly sensitive to the value of ωobsomega{text{obs}}, since it could provide about 20 % relative wer improvement for scaling
      ωobsomega{text{obs}} in the range of [0.3, 0.8] on the popular chime-3 real-recording test set.
    tier: PRIMARY
    contested: False
    source: How bad are artifacts?: Analyzing the impact of speech enhancement errors on ASR
  - cid: W8-C14
    claim: With FRCRN on VoiceBank+DEMAND, Whisper's WER was best under weak mask-magnitude correction (6.44 to 5.57 at alpha .25) and returned to 6.46 at full
      correction, while wav2vec2 improved from 17.13 to 10.20 near full correction.
    quote: On VoiceBank+DEMAND with FRCRN, wav2vec2.0 improves from 17.13 to 10.20 WER near full magnitude correction ($\alpha=.85$), while Whisper reaches its
      best WER under much weaker correction, improving from 6.44 to 5.57 at $\alpha=.25$ and returning to 6.46 at full magnitude.
    tier: PRIMARY
    contested: True
    source: Where Speech Enhancement Hurts Recognition: An Inference Time Polar Projection Diagnosis
  - cid: W8-C12
    claim: Sapeha et al. conclude that for faster-whisper DeepFilterNet and VAD do not yield consistent WER gains and may increase runtime, so unnecessary
      preprocessing should be avoided.
    quote: As a practical guideline, the best accuracy-first configuration is obtained by selecting faster-whisper and avoiding unnecessary preprocessing
      stages: DeepFilterNet and VAD do not yield consistent WER gains for faster-whisper and may increase runtime.
    tier: PRIMARY
    contested: False
    source: A Comparative Study of Noise Effects, VAD, and ASR Methods in Speech Recognition
- **_rubric_version:** 4

### id: cdc4091022af#0ee71f4f9a

- **section:** 9.2 ONNX Runtime threads, spinning and memory
- **sentence:** That project later picked official sherpa-onnx 1.13.8 with seven threads and spinning off, on an Intel i9-13900KF host [W9-C28]; whether that is
  the same host as the 662→107 ms test is not stated [NFD].
- **cited:**
  - cid: W9-C28
    claim: The repo's 2026-09-18 comparison chose official sherpa-onnx 1.13.8 with seven threads and spinning disabled, which outperformed its earlier custom
      wheel on an Intel i9-13900KF host.
    quote: The 2026-09-18 comparison selected **official sherpa-ONNX 1.13.8 with seven threads and spinning disabled**. It outperformed our earlier custom wheel
      on the tested Ubuntu 24.04 x86-64 / CPython 3.12 / Intel i9-13900KF host.
    tier: PRIMARY
    contested: False
    source: KoljaB/sherpa-onnx-cpu-tuning: Experimental sherpa-ONNX CPU session tuning
- **_rubric_version:** 4

### id: bb43b93e52ff#c86d028545

- **section:** 9.4 Overlapping windows: the re-decode cost
- **sentence:** For the cache-aware model, offline and streaming accuracy match because training and evaluation use the same limited contexts [W9-C19]. dictatr
  does not run NeMo's pipeline: its offline recognizer re-decodes the unfinished part with a few seconds of what came before at each pause, and logs 2.89 s
  decoded per audio second [L1-C11, L1-C51, L1-C35].
- **cited:**
  - cid: W9-C19
    claim: For the cache-aware chunk-aware model, accuracy is identical in offline and streaming evaluation because training and evaluation use the same limited
      contexts.
    quote: The accuracy of our streaming model is exactly the same when evaluated in offline and streaming modes as training and evaluation have the same
      limited contexts.
    tier: PRIMARY
    contested: False
    source: Stateful Conformer with Cache-based Inference for Streaming Automatic Speech Recognition
  - cid: L1-C11
    claim: dictatr's offline English Parakeet transducer recognizer decodes greedily.
    quote: offline is the english parakeet transducer recognizer. it is safe for // concurrent use; decodes are serialized. // // it decodes greedily.
    tier: PRIMARY
    contested: False
    source: dictatr internal/speech/engines.go at f813a3c
  - cid: L1-C51
    claim: dictatr's README says that while the user speaks, each pause re-decodes the unfinished part of the transcript together with a few seconds of what
      came before.
    quote: While you speak, each pause re-decodes the unfinished part together with a few seconds of what came before.
    tier: PRIMARY
    contested: False
    source: dictatr README.md at f813a3c
  - cid: L1-C35
    claim: In dictatr's stream-mode benchmark over 24 dictations, decoding used 0.519 CPU-seconds per audio-second and the run logged decoded/audio=2.89.
    quote: stream n=24 plainWER=6.12% (131/2140) audio=1124.0s first=0.204s latency p50=0.238s p90=0.433s max=0.721s rtf=0.1126
    cpu: 586.8s total, 0.519 CPU-s per audio-s while decoding; rss peak 1762MB now 1762MB (anon 1739MB, file 22MB); gpu peak vram 0MB gtt 0MB
    decoded/audio=2.89
    tier: PRIMARY
    contested: False
    source: dictatr experiments/results/gpu/stream0-dict-sherpa-unified-norm.txt (production-stream benchmark log)
- **_rubric_version:** 4

### id: 258ec12f1ee9#de1a63fd2e

- **section:** 11.2 Context, warm-up, pre-roll and finalize latency
- **sentence:** In dictatr's GPU benchmark on a Ryzen 7 8845H with a Radeon 780M (Mesa RADV Vulkan) [L1-C52], Hex's buffered stream scored 7.16% WER against
  4.18% for dictatr's levelled windowing (transcribe.cpp running a GGUF Q8_0 export of Parakeet Unified on Vulkan [L1-C39]), with 73 deletions against 14
  [L1-C40], and held 1.4 cores for the whole dictation [L1-C41].
- **cited:**
  - cid: L1-C52
    claim: dictatr's GPU benchmark ran on a Ryzen 7 8845H with a Radeon 780M integrated GPU using Mesa RADV Vulkan.
    quote: - **Machine:** Ryzen 7 8845H (8 cores), Radeon 780M integrated GPU (2 GB carve-out, Mesa 26.0.8 RADV, Vulkan 1.4), 28 GB RAM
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
  - cid: L1-C40
    claim: In dictatr's GPU benchmark, Hex's buffered stream scored 7.16% against 4.18% for dictatr's levelled transcript.Stream on the same file, with 73
      deletions against 14.
    quote: **Hex's buffered stream is less accurate than dictatr's windowing:** 7.16% against 4.18% for the levelled `transcript.Stream` on the same file
      (interval +1.08, +5.41), with 73 deletions against 14.
    tier: PRIMARY
    contested: False
    source: dictatr experiments/README.md at f813a3c
  - cid: L1-C41
    claim: In dictatr's GPU benchmark, Hex's buffered stream kept up on the CPU but occupied 1.4 cores for the whole dictation.
    quote: On the CPU it keeps up (blocks at most 0.30 s late), but it occupies 1.4 cores for as long as the dictation lasts.
    tier: PRIMARY
    contested: False
    source: dictatr experiments/README.md at f813a3c
- **_rubric_version:** 4

### id: 8417de356090#56a57fd42c

- **section:** 12.2 Do first
- **sentence:** | Change | Targets | Evidence | Expected effect | Cost/risk | Evaluate |
- | Optional Vulkan decoder: a GGUF Q8_0 export of Parakeet Unified run by transcribe.cpp on the 780M | Latency, CPU, memory | L1-C36, L1-C37, L1-C38, L1-C39,
  L1-C52 | Measured on this Ryzen 7 8845H / Radeon 780M with Mesa RADV Vulkan [L1-C52]: release-to-text p90 0.51→0.20 s [L1-C36], 0.51→0.09 CPU-s per audio-s
  [L1-C37], 1.3–1.6 vs 1.8–2.7 GB total [L1-C38]; WER tied on levelled input [L1-C39] | Replaces the CPU engine and lowered total memory, so it adds none
  (inferred) [L1-C38]; not a WER change [L1-C39]; long-run memory and other OSes [NFD] | evaldaemon p90, RSS, WER per release |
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
  - cid: L1-C52
    claim: dictatr's GPU benchmark ran on a Ryzen 7 8845H with a Radeon 780M integrated GPU using Mesa RADV Vulkan.
    quote: - **Machine:** Ryzen 7 8845H (8 cores), Radeon 780M integrated GPU (2 GB carve-out, Mesa 26.0.8 RADV, Vulkan 1.4), 28 GB RAM
    tier: PRIMARY
    contested: False
    source: dictatr experiments/README.md at f813a3c
- **_rubric_version:** 4

