# Entailment batch batch-014: sentences mode, rubric v4
This view has 527 lines and 23 items. The file reader shows at most 300 lines per call: read every line, paging with ranges such as `:301-600`, before writing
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
Write one JSON row per item to verdicts/<JUDGE>/batch-014.jsonl, with the label under the key "verdict": {"id": "<item id>", "verdict": "<label>", "reason":
"<one sentence>"} plus any fields the rubric adds.

## Items

### id: 1047a0523ab1#486a164b23

- **section:** 12.4 Later or only if
- **sentence:** | Change | Targets | Evidence | Expected effect | Cost/risk | Only if |
- | Vulkan engine on the 780M | Latency, RSS | W10-C02, W10-C03, W10-C28 | NVIDIA only: ~200 MB vs 1.2–1.6 GB on CPU | ggml on CPU 12 s vs 1.7 s | AMD numbers
  exist |
- **cited:**
  - cid: W10-C02
    claim: In the sayso dictation app's measurements, the Vulkan path held about 200 MB of RAM against about 875 MB for onnxruntime CUDA and 1.2-1.6 GB on the
      CPU, and took 392 ms for a 58 s dictation, slower than both CUDA paths (219-249 ms) but still 3-4 times faster than today's CPU default.
    quote: vulkan holds the least ram by far: about 200 mb, against about 875 mb for onnxruntime cuda and 1.2-1.6 gb on the cpu. it is slower than both cuda
      paths, at 392 ms against 219-249 ms for a 58 s dictation. that is still 3-4 times faster than today's cpu default.
    tier: PRIMARY
    contested: False
    source: Linux: run Parakeet on the GPU through parakeet.cpp and Vulkan
  - cid: W10-C03
    claim: The sayso parakeet.cpp Vulkan benchmark was measured only on NVIDIA; the maintainer asked for it to be run on one AMD (RADV) or Intel (ANV) GPU, if
      available, before offering it in onboarding.
    quote: You measured only on NVIDIA. Before we offer it in onboarding, please run your benchmark on one AMD (RADV) or Intel (ANV) GPU, if you or someone you
      know has one.
    tier: PRIMARY
    contested: False
    source: Linux: run Parakeet on the GPU through parakeet.cpp and Vulkan
  - cid: W10-C28
    claim: Without a GPU, parakeet.cpp on the CPU took 12 s for 58 s of speech with Parakeet TDT v2 (19 s with the distilled model), while the sherpa-onnx
      engine took 1.7 s.
    quote: where they differed, parakeet tdt v3 (the model it was distilled from) agreed with each about equally often. where it is weak - without a gpu it is
      no use. on the cpu, parakeet.cpp took 19 s for 58 s of speech with this model (12 s with parakeet tdt v2). today's sherpa-onnx engine takes 1.7 s.
    tier: PRIMARY
    contested: False
    source: Linux: run Parakeet on the GPU through parakeet.cpp and Vulkan

### id: 7dc6621ff7b5#bdff86f4af

- **section:** 12.5 Don't
- **sentence:** | Change | Evidence | Why not |
- | Stock beam-search hotwords | L1-C07, L1-C24, L1-C25, W1-C16 | Beam 12.06% vs greedy 10.28%; score 3 fixed 1 of 4 probed errors; scores 5 and 8 looped
  insertions; tuning failed (contested) |
- **cited:**
  - cid: L1-C07
    claim: In dictatr's experiments, modified beam search on decode windows scored 12.06% WER against 10.28% for greedy decoding with the same window options.
    quote: `pv-beam`: modified beam search on windows, 12.06% against 10.28% greedy in `pc-3,20,0.6,1.0`.
    tier: PRIMARY
    contested: False
    source: dictatr experiments/README.md at f813a3c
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
  - cid: W1-C16
    claim: The author of sherpa-onnx PR #3077 reported that tuning hotwords either raised hallucination and WER too much or made the hotwords rarely take
      effect.
    quote: Whenever I get it to actually utilize the hotwords to a level that would make them useful, it increases hallucination and WER too much. On the flip
      side, whenever I tune it to be more stable, the hotwords very rarely take hold, making hotwords as a feature fairly useless to begin with.
    tier: PRIMARY
    contested: True
    source: Why parakeet (transducer model) can't support hotwords? (#2541)

### id: 1bdee331b4ea#a360cdc9ac

- **section:** 12.5 Don't
- **sentence:** | Change | Evidence | Why not |
- | Neural denoiser | W8-C05, W8-C06 | Raw beat enhanced audio in 40/40 configurations (contested) |
- **cited:**
  - cid: W8-C05
    claim: Chondhekar et al. found unenhanced noisy audio had lower semWER than enhanced audio in all 40 tested model-by-condition configurations, with absolute
      semWER increases from 1.1% to 46.6%.
    quote: original noisy audio achieves lower semwer than enhanced audio in all 40 tested configurations (4 models ×times 10 conditions), with degradations
      ranging from 1.1% to 46.6% absolute semwer increase.
    tier: PRIMARY
    contested: True
    source: When De-noising Hurts: A Systematic Study of Speech Enhancement Effects on Modern Medical ASR Systems
  - cid: W8-C06
    claim: In 'When De-noising Hurts', Gaussian noise at amplitude 0.017 produced the most dramatic degradation: Parakeet's semWER rose from 15.58% to 27.48%
      and Whisper's from 16.19% to 51.11%.
    quote: Gaussian Noise: This condition produces the most dramatic degradation. At amplitude 0.017, Whisper’s semWER increases from 16.19% to 51.11%, while
      Gemini shows an even more severe degradation from 11.2% to 57.77%. Parakeet also experiences a significant rise from 15.58% to 27.48%.
    tier: PRIMARY
    contested: False
    source: When De-noising Hurts: A Systematic Study of Speech Enhancement Effects on Modern Medical ASR Systems

### id: efe6b8f7c0ec#8ad7ea67f6

- **section:** 12.5 Don't
- **sentence:** | Change | Evidence | Why not |
- | Unweighted zipformer vote | W6-C27, W6-C28 | Ensemble worse than best single system (18.1 vs 16.4) |
- **cited:**
  - cid: W6-C27
    claim: In Doutre et al.'s Spanish results, the teacher ensemble had a teacher WER of 18.1, worse than the 16.4 of the single MD-RNNT teacher.
    quote: table 3: wers of a streaming conformer student model trained on yt-segments, distilled from non-streaming teacher models. teacher model teacher wer
      on yt-long student wer on yt-long ---------- ---------------- ---------------------- ---------------------- spanish md-rnnt 16.4 33.4 yt-rnnt 18.6 23.4
      yt-ctc 20.2 16.9 teacher ensemble 18.1 16.4
    tier: PRIMARY
    contested: False
    source: Bridging the gap between streaming and non-streaming ASR systems by distilling ensembles of CTC and RNN-T models
  - cid: W6-C28
    claim: In Doutre et al.'s French results, the teacher ensemble's WER of 20.2 was worse than the 18.8 of the single YT-RNNT teacher.
    quote: teacher model teacher wer on yt-long student wer on yt-long ---------- ---------------- ---------------------- ---------------------- spanish md-rnnt
      16.4 33.4 yt-rnnt 18.6 23.4 yt-ctc 20.2 16.9 teacher ensemble 18.1 16.4 portuguese md-rnnt 29.1 31.9 yt-rnnt 22.8 26.7 yt-ctc 24.8 23.0 teacher ensemble
      21.9 20.5 french md-rnnt 31.9 42.8 yt-rnnt 18.8 23.6 yt-ctc 21.0 16.6 teacher ensemble 20.2 16.7
    tier: PRIMARY
    contested: False
    source: Bridging the gap between streaming and non-streaming ASR systems by distilling ensembles of CTC and RNN-T models

### id: a6ffac5751a9#7bb576eba6

- **section:** 12.5 Don't
- **sentence:** | Change | Evidence | Why not |
- | Local prompted LLM on 1-best | W5-C12, W5-C13, W5-C23 | Raised WER (contested); 3–12% hallucinated words; 1B corrector needs 3.8 GB |
- **cited:**
  - cid: W5-C12
    claim: In Gu et al.'s LibriSpeech comparison, every prompted generic LLM made the baseline ASR worse; the best, Llama-70B zero-shot, reached 8.8%/13.0% WER.
    quote: All LLMs degrade the baseline ASR, even the best result—Llama-70B zero-shot (8.8%/13.0%)
    tier: PRIMARY
    contested: True
    source: Revisiting ASR Error Correction with Specialized Models (Gu et al., Apple)
  - cid: W5-C13
    claim: Prompted LLM correctors had 3-12% hallucinated words, whereas the specialized ECLM had none.
    quote: More critically, all LLMs exhibit high hallucination rates (3–12%), whereas our ECLM produces zero hallucinations.
    tier: PRIMARY
    contested: False
    source: Revisiting ASR Error Correction with Specialized Models (Gu et al., Apple)
  - cid: W5-C23
    claim: The Ultravox-1B corrector has 1.92B parameters and needs about 3.8 GB.
    quote: the Ultravox-1B SpeechLM corrector (1.92B parameters) requires approximately 3.8 GB.
    tier: PRIMARY
    contested: False
    source: StreamCorrect: Self-Supervised Error Correction for Real-Time ASR with Offline Recognizers

### id: 9e4f129fd0cd#68e64f4ab8

- **section:** 12.5 Don't
- **sentence:** | Change | Evidence | Why not |
- | CoreML, DirectML, ROCm | W10-C19, W10-C26, W10-C27 | Slower than CPU in reports; 780M ROCm workaround hangs systems |
- **cited:**
  - cid: W10-C19
    claim: In a MIOpen issue about gfx1103 (Radeon 780M/760M) support, HSA_OVERRIDE_GFX_VERSION=11.0.0 causes GPU page faults and hard hangs and 11.0.2 causes
      full system hard locks, so the override is not a viable workaround.
    quote: why hsaoverridegfxversion doesn't work hsaoverridegfxversion=11.0.0 causes gpu page faults and hard hangs. hsaoverridegfxversion=11.0.2 causes full
      system hard locks. the isa differences are significant enough that override is not a viable workaround.
    tier: PRIMARY
    contested: False
    source: [Feature]: Add gfx1103 (Phoenix/HawkPoint APU) support
  - cid: W10-C26
    claim: In a sherpa-onnx issue, after raising num-threads from 2 to 10, the CoreML provider gave RTF 0.457 and the CPU provider RTF 0.372.
    quote: after setting from --num-threads=2 to --num-threads=10, the results as follows: **coreml** * RTF = 0.457 **cpu** * RTF = 0.372
    tier: PRIMARY
    contested: False
    source: Is this expected that CoreML is slower than CPU by using FireRedASR in MacOS 26.0.1 (m2) ?
  - cid: W10-C27
    claim: On an Intel i7-1165G7 with Iris Xe graphics, a sherpa-onnx speaker-diarization pipeline ran at RTF 0.2 on the CPU EP but 10+ on the DirectML EP.
    quote: Hi, I built sherpa-onnx with directml on a Thinkpad X1 Carbon(Intel 11th-Gen Core  i7-1165G7 CPU and Intel Iris Xe Graphics). When testing speaker
      diarization, the RTF for CPU EP is 0.2, and 10+ for directml EP, which was unexpected.
    tier: PRIMARY
    contested: False
    source: inference is low with directml

### id: ae4c263a8b59#9377fea749

- **section:** 12.5 Don't
- **sentence:** | Change | Evidence | Why not |
- | fp16, int4, static QDQ on CPU | W11-C10, W11-C13, W11-C18 | 1.6–3× slower, or less accurate |
- **cited:**
  - cid: W11-C10
    claim: On Whisper-small, static quantization was both slower and less accurate than dynamic quantization, contrary to the authors' expectation.
    quote: 7.2. dynamic vs. static quantization in theory, static quantization should reduce runtime overhead by fixing scales in advance, trading a small loss
      in accuracy for faster inference. surprisingly, in whisper-small we observed the opposite: static quantization was both slower and less accurate.
    tier: PRIMARY
    contested: False
    source: Quantizing Whisper: How Design Choices Affect ASR Performance
  - cid: W11-C13
    claim: In Vesper's test, 4-bit weight-only quantization (ONNX Runtime MatMulNBits, block 32, symmetric, FP32 activations) scored 8.72% WER with a 680 MB
      encoder versus 652 MB for the shipped INT8, at about 1.6x the median decode time (421 vs 261 ms per clip).
    quote: **4-bit weight-only quantization** (ONNX Runtime `MatMulNBits`, block 32, symmetric; activations stay FP32) scored **8.72%**. Its encoder is 680 MB,
      against 652 MB for the shipped INT8, and median decode time is about 1.6× (421 vs 261 ms per clip).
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

### id: 208a639b93ba#e700790f49

- **section:** 12.5 Don't
- **sentence:** | Change | Evidence | Why not |
- | CTC word spotting | L1-C18 | No CTC head in the installed model |
- **cited:**
  - cid: L1-C18
    claim: The installed Parakeet Unified model directory contains exactly decoder.int8.onnx, encoder.int8.onnx, joiner.int8.onnx and tokens.txt.
    quote: The installed Parakeet Unified model directory contains exactly these files: decoder.int8.onnx encoder.int8.onnx joiner.int8.onnx tokens.txt
    tier: PRIMARY
    contested: False
    source: L1 local probes: installed model files and shipped sherpa-onnx decoder classes (_local/probes.md)

### id: 8c7cf091650e#737afc9586

- **section:** 12.6 What this means for dictatr: sequencing
- **sentence:** Build the personal test set first (our recommendation) [W16-C17, W16-C21].
- **cited:**
  - cid: W16-C17
    claim: Bisani and Ney estimate that comparing two systems on independent test sets would need about a four times larger WER difference to reach similar
      significance as the paired comparison on the same test set.
    quote: we see that a four times higher difference in word error rate would be necessary to achieve a similar level of significance, if the tests were done
      on independent test sets.
    tier: PRIMARY
    contested: False
    source: Bootstrap Estimates for Confidence Intervals in ASR Performance Evaluation
  - cid: W16-C21
    claim: AssemblyAI recommends a golden set of 100-300 representative files per audio slice, each with a corrected reference transcript, kept in version
      control or object storage.
    quote: Keep 100–300 representative files per audio slice (for example: phone calls, meetings, accented speech), each with a corrected reference transcript,
      in version control or object storage.
    tier: PRIMARY
    contested: False
    source: How to measure transcription accuracy and evaluate speech recognition models

### id: 6631abe1a786#740230a1bf

- **section:** 12.6 What this means for dictatr: sequencing
- **sentence:** With consent, archive audio, live text, final text and corrected text, locally only [W16-C07, W16-C13].
- **cited:**
  - cid: W16-C07
    claim: Dragon's accuracy tuning refines the user profile by analyzing audio and text data that Dragon archives from the user's dictation.
    quote: This process refines your user profile by analyzing audio and text data that Dragon archives from your dictation.
    tier: PRIMARY
    contested: False
    source: About improving accuracy (Dragon Professional Group help)
  - cid: W16-C13
    claim: To avoid uploading user data and storing personalized models on a server, Sim et al. ran the entire personalization workflow on the mobile device.
    quote: To eliminate the need to upload user data and store personalized models on a server, we focus on performing the entire personalization workflow on a
      mobile device.
    tier: PRIMARY
    contested: False
    source: Personalization of End-to-end Speech Recognition On Mobile Devices For Named Entities

### id: 100bb4994522#4252a5d319

- **section:** 12.6 What this means for dictatr: sequencing
- **sentence:** Aim for 100–300 dictations per slice: short commands, prose, jargon, noisy [W16-C21].
- **cited:**
  - cid: W16-C21
    claim: AssemblyAI recommends a golden set of 100-300 representative files per audio slice, each with a corrected reference transcript, kept in version
      control or object storage.
    quote: Keep 100–300 representative files per audio slice (for example: phone calls, meetings, accented speech), each with a corrected reference transcript,
      in version control or object storage.
    tier: PRIMARY
    contested: False
    source: How to measure transcription accuracy and evaluate speech recognition models

### id: 2cd59e26c11b#2934cc4f0d

- **section:** 12.6 What this means for dictatr: sequencing
- **sentence:** Bootstrap by session, because one speaker's utterances are correlated [W16-C19].
- **cited:**
  - cid: W16-C19
    claim: Liu and Peng show that plain bootstrap significance analysis fails with dependent data such as correlated utterances from the same speaker, and
      propose blockwise bootstrap that resamples nonoverlapping blocks of utterances.
    quote: However, this method fails in dealing with dependent data, which is prevalent in speech world - for example, ASR performance on utterances from the
      same speaker could be correlated. In this paper we present blockwise bootstrap approach - by dividing evaluation utterances into nonoverlapping blocks,
      this method resamples these blocks instead of original data.
    tier: PRIMARY
    contested: False
    source: Statistical Testing on ASR Performance via Blockwise Bootstrap

### id: c3b4568b9e92#eabf994767

- **section:** 12.6 What this means for dictatr: sequencing
- **sentence:** Filter edited text before using it as reference; references can be wrong [W16-C24].
- **cited:**
  - cid: W16-C24
    claim: AssemblyAI found that customer benchmarks showing its newer model as worse were driven by systematic errors in the human reference transcripts, which
      penalized the newer model for being more accurate than the humans.
    quote: remember those universal-3 pro customers whose wer went up? when we pulled their reference files apart, the human transcripts were full of systematic
      errors, and the benchmark was penalizing the newer model for being more accurate than the humans.
    tier: PRIMARY
    contested: False
    source: How to measure transcription accuracy and evaluate speech recognition models

### id: c3e6595ffee6#63125de8bc

- **section:** 12.6 What this means for dictatr: sequencing
- **sentence:** Build vocabulary slices from earlier dictations plus distractors; lists drawn from references overstate gains [W3-C05, W1-C05].
- **cited:**
  - cid: W3-C05
    claim: In SpellMapper's evaluation, each user's custom vocabulary is built from capitalized multi-word phrases and rare words taken from that user's
      reference texts.
    quote: we select capitalized multi-word phrases and rare words from their reference texts to serve as custom vocabulary.
    tier: PRIMARY
    contested: False
    source: SpellMapper (full text, HTML v1)
  - cid: W1-C05
    claim: In ConEC's icefall baseline, simple shallow fusion with a synthesized context (all reference rare words plus 500 distractors per utterance) cut
      rare-word WER by 50% without harming common-word WER.
    quote: Simple shallow fusion method with the synthesized context consisting of all rare words in the reference transcription combined with 500 distractors
      for each utterance, remarkably reduces the rare words WERby50%withoutharmingcommonwordsWER.
    tier: PRIMARY
    contested: False
    source: ConEC: Earnings Call Dataset with Real-world Contexts for Benchmarking Contextual Speech Recognition

### id: aea085bc96dd#89d0dc0ee1

- **section:** 12.6 What this means for dictatr: sequencing
- **sentence:** Then ship the config-only changes: spinning, memory pattern, blank penalty (our recommendation) [W9-C26, W9-C34, W11-C23].
- **cited:**
  - cid: W9-C26
    claim: On one Linux host with all three NeMo transducer session pools at seven threads, five-second audio took 662.35 ms with spinning and 107.17 ms
      without.
    quote: On one Linux host, a control holding all three pools at seven threads measured **662.35 ms with spinning and 107.17 ms without spinning** for
      five-second audio.
    tier: PRIMARY
    contested: False
    source: KoljaB/sherpa-onnx-cpu-tuning: Experimental sherpa-ONNX CPU session tuning
  - cid: W9-C34
    claim: In sherpa-onnx 1.13.8, disabling the ORT memory pattern removed the doubling of retained memory with no measurable slowdown, while disabling the CPU
      memory arena returned memory to the OS at about 23% extra time per decode.
    quote: `EnableMemPattern=0` removes the doubling with no measurable slowdown, while `EnableCpuMemArena=0` returns memory to the OS at ~23% extra time per
      decode.
    tier: PRIMARY
    contested: False
    source: [BUG] Offline recognizer retains ~2x its decode working set after repeated decode (CPU memory arena / memory pattern) · Issue #4138
  - cid: W11-C23
    claim: In the PR's blank penalty sweep, 0.5 cut deletions from 89 to 47 (meeting 1) and from 43 to 23 (meeting 2) versus 0, while CER moved from 20.7% to
      19.8% and from 5.6% to 5.7%.
    quote: | blank penalty | 회의 1 CER · 대체·삭제·삽입 | 회의 2 CER · 대체·삭제·삽입 | |---|---|---| | 0 | 20.7% · 94·89·14 | 5.6% · 65·43·29 | | 0.25 | 19.6% · 107·60·19 |
      5.5% · 66·34·34 | | **0.5** | 19.8% · 111·47·30 | 5.7% · 74·23·41 | | 0.75 | 19.9% · 114·56·19 | 5.8% · 77·22·42 | | 1.0 | 20.9% · 93·57·49 | 6.5% ·
      79·24·56 |
    tier: PRIMARY
    contested: False
    source: blank penalty 기본 0.5, 마이크 장치 확인·입력 이상 경고 (nineouting-stt PR #6)

### id: b1700bf9d6e9#3b45deb453

- **section:** 12.6 What this means for dictatr: sequencing
- **sentence:** Speed settings should not change text (inferred), so a short WER check suffices before judging latency [W9-C26].
- **cited:**
  - cid: W9-C26
    claim: On one Linux host with all three NeMo transducer session pools at seven threads, five-second audio took 662.35 ms with spinning and 107.17 ms
      without.
    quote: On one Linux host, a control holding all three pools at seven threads measured **662.35 ms with spinning and 107.17 ms without spinning** for
      five-second audio.
    tier: PRIMARY
    contested: False
    source: KoljaB/sherpa-onnx-cpu-tuning: Experimental sherpa-ONNX CPU session tuning

### id: 325f1a909d01#d0c7986149

- **section:** 12.6 What this means for dictatr: sequencing
- **sentence:** Capture fixes follow, scored by first- and last-word recall [W13-C11, W13-C21].
- **cited:**
  - cid: W13-C11
    claim: Before Hex added a release tail, its replay of 102 clips with Unified English kept the final word on 10/10 real clips when the release came at 0 to
      +200 ms, but only 9/10 at -50 ms, 7/10 at -100 ms, 4/10 at -150 ms and 2/10 at -200 ms.
    quote: On 2026-10-15, before the tail, across 102 clips (70 real voice recordings, 20 macOS `say` clips, and 12 ElevenLabs `eleven_v4` clips) with Unified
      English, clips matched the release to the sample; releasing at `0 ms`..`+200 ms` kept the final word on 10/10 real clips (`-50 ms`: 9/10; `-100 ms`: 7/10;
      `-150 ms`: 4/10; `-200 ms`: 2/10).
    tier: PRIMARY
    contested: False
    source: Hex (Rust) docs/features/dictation.md
  - cid: W13-C21
    claim: In TypeWhisper's measurement, mean word overlap with the test phrase was 67-92% without pre-roll for speech onsets up to +100 ms and 100% with
      pre-roll at every offset, with about 434-447 ms of pre-roll handed off per dictation.
    quote: Mean word overlap with the phrase was 67–92 % before for onsets up to +100 ms and 100 % after for every offset. The log shows about 434–447 ms of
      pre-roll handed off per dictation.
    tier: PRIMARY
    contested: False
    source: Add opt-in microphone pre-roll so the first words after the hotkey are not lost #1497

### id: 3282442db66b#678c559722

- **section:** 12.6 What this means for dictatr: sequencing
- **sentence:** Next, rare words, the largest error class [L1-C02].
- **cited:**
  - cid: L1-C02
    claim: On the dictation set, rare/OOV reference words cause 34.9% of errors, near-homophone substitutions 17.0%, and homophones 1.9%.
    quote: On the dictation set, of 106 errors: rare/OOV 37 (34.9%), function/filler 19 (17.9%), near-homophone 18 (17.0%), other substitution 14 (13.2%), other
      insertion 10 (9.4%), other deletion 6 (5.7%), homophone 2 (1.9%).
    tier: PRIMARY
    contested: False
    source: L1 error census of the shipped recognizer (_local/census.md, generated by _local/census.py)

### id: 1f29c5618d7e#3a2c7131fc

- **section:** 12.6 What this means for dictatr: sequencing
- **sentence:** Try phonetic post-matching before any decoder fork, since stock hotwords failed locally (our recommendation) [L1-C24, L1-C25].
- **cited:**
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

### id: f44909968c7e#ffb6204df6

- **section:** 12.6 What this means for dictatr: sequencing
- **sentence:** An opt-in loop that suggests entries from user edits, with a deny-list and tombstones, can feed both the vocabulary and the test set (our
  recommendation) [W16-C01, W16-C02, W16-C03].
- **cited:**
  - cid: W16-C01
    claim: Wispr Flow on Mac and Windows auto-adds corrected words to the personal dictionary only when the auto-learn setting is on and the user changes the
      dictated text; not every correction becomes an entry, and learned words are announced in batched notifications.
    quote: On Mac and Windows, Flow adds corrected words to your personal dictionary automatically only when “auto-learn words” is on and you change the
      dictated text; with the setting off, nothing is learned. Not every correction becomes an entry, and Flow announces batches of learned words in a
      notification.
    tier: PRIMARY
    contested: False
    source: Teach Flow your words with the dictionary (Wispr Flow Help Center)
  - cid: W16-C02
    claim: Wispr Flow's auto-learn skips file names and paths, web addresses, partial emails, code symbols, keys, hashes, IDs, numbers, dates, markdown, emoji,
      everyday words, very common first names, globally famous names and everyday acronyms.
    quote: **Skipped:** File names and paths, web addresses and domains, partial email addresses, code symbols, keys, hashes, IDs, numbers, dates, markdown,
      emoji, everyday words, very common names such as John, Sarah, or Mike, globally famous names, and everyday acronyms such as PDF, CEO, or ASAP.
    tier: PRIMARY
    contested: False
    source: Teach Flow your words with the dictionary (Wispr Flow Help Center)
  - cid: W16-C03
    claim: In Wispr Flow, deleting a dictionary entry on desktop is permanent and auto-learning will not re-add a deleted word.
    quote: Deleting on desktop is permanent, and auto-learning will not re-add a deleted word.
    tier: PRIMARY
    contested: False
    source: Teach Flow your words with the dictionary (Wispr Flow Help Center)

### id: 6931ce3c6e76#f1746424a1

- **section:** 12.6 What this means for dictatr: sequencing
- **sentence:** Test every vocabulary change on audio without the terms, because boosting causes false insertions [W14-C17, W14-C20].
- **cited:**
  - cid: W14-C17
    claim: Deepgram warns that the higher a keyword intensifier is set, the more likely the model predicts the keyword when it was not said.
    quote: There is no upper limit on intensifiers. However, the higher the intensifier is set, the more likely it is that the model will inaccurately predict
      the keyword when it has not been said.
    tier: PRIMARY
    contested: False
    source: Keywords - Deepgram Docs
  - cid: W14-C20
    claim: Google states that boost can increase false positives, where the boosted word or phrase appears in the transcript although it was not in the audio.
    quote: However, boost can also increase the likelihood of false positives; that is, cases where the word or phrase appears in the transcription even though
      it didn't occur in the audio.
    tier: PRIMARY
    contested: False
    source: Model adaptation - Cloud Speech-to-Text

### id: 9624f6d74c6b#0df72cb8d3

- **section:** 12.6 What this means for dictatr: sequencing
- **sentence:** Log each change as fixed, broke or neutral [W4-C11].
- **cited:**
  - cid: W4-C11
    claim: LLM rescoring shows a trade-off: when deletion errors are reduced, insertion errors tend to increase.
    quote: First of all, in general we notice a trade-off between deletion and insertion error reduction, i.e. when deletion error is reduced (correct words are
      inserted), insertion error tends to increase (incorrect words are inserted).
    tier: PRIMARY
    contested: False
    source: Effect and Analysis of Large-scale Language Model Rescoring on Competitive ASR Systems

### id: 05c48357bb2d#b5d50f79ad

- **section:** 12.7 Open questions / [NFD]
- **sentence:** - Whether the sherpa-onnx homophone replacer works for English (secondary) [W3-C30].
- **cited:**
  - cid: W3-C30
    claim: sherpa-onnx's HomophoneReplacerConfig takes a lexicon file and a replacement rule FST, and its documentation describes homophone replacement
      resources as used by some Chinese ASR setups.
    quote:
    tier: SECONDARY
    contested: False
    source: sherpa-onnx C API: SherpaOnnxHomophoneReplacerConfig

