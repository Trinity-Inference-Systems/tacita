# Entailment batch tiebreak-r1-000: sentences mode, rubric v4
This view has 657 lines and 29 items. The file reader shows at most 300 lines per call: read every line, paging with ranges such as `:301-600`, before writing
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
Write one JSON row per item to verdicts/<JUDGE>/tiebreak-r1-000.jsonl, with the label under the key "verdict": {"id": "<item id>", "verdict": "<label>",
"reason": "<one sentence>"} plus any fields the rubric adds.

## Items

### id: adeba725041d#0ee71f4f9a

- **section:** 1.2 Key findings
- **sentence:** The repo's named host is an i9-13900KF [W9-C28]; dictatr runs 4 threads on the 8845H, so the gain may be far smaller [NFD].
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

### id: 187a248497e0#87cebc763d

- **section:** 1.2 Key findings
- **sentence:** Item-level intervals are too optimistic for one speaker's correlated dictations; speaker- or session-level resampling fixes that [W16-C16,
  W16-C19].
- **cited:**
  - cid: W16-C16
    claim: Bisani and Ney found that sentence-wise bootstrap gives considerably smaller standard errors and narrower intervals than speaker-wise bootstrap and
      that the sentence-level intervals are too optimistic because they wrongly assume independence.
    quote: Therefore we have applied the bootstrap method on the speaker level as well as on the sentence level: the sentence-wise bootstrap produces
      considerably smaller standard errors and narrower confidence intervals. Due their false assumption of independence the sentence-level confidence intervals
      are too optimistic and should not be trusted.
    tier: PRIMARY
    contested: False
    source: Bootstrap Estimates for Confidence Intervals in ASR Performance Evaluation
  - cid: W16-C19
    claim: Liu and Peng show that plain bootstrap significance analysis fails with dependent data such as correlated utterances from the same speaker, and
      propose blockwise bootstrap that resamples nonoverlapping blocks of utterances.
    quote: However, this method fails in dealing with dependent data, which is prevalent in speech world - for example, ASR performance on utterances from the
      same speaker could be correlated. In this paper we present blockwise bootstrap approach - by dividing evaluation utterances into nonoverlapping blocks,
      this method resamples these blocks instead of original data.
    tier: PRIMARY
    contested: False
    source: Statistical Testing on ASR Performance via Blockwise Bootstrap
- **_rubric_version:** 4

### id: 68863efd3c43#f1cf317e3c

- **section:** 2.5 Local probes
- **sentence:** - **Confidence is cheap to read, but not shown to find errors.** The Go result carries per-token log-probabilities next to tokens, timestamps
  and durations [L1-C20].
- **cited:**
  - cid: L1-C20
    claim: sherpa-onnx 1.13.8's Go offline result carries per-token log-probabilities alongside tokens, timestamps and durations.
    quote: Text string Tokens []string Timestamps []float32 Durations []float32 YsLogProbs []float32
    tier: PRIMARY
    contested: False
    source: sherpa-onnx Go bindings v1.13.8 (sherpa_onnx.go, Linux module)
- **_rubric_version:** 4

### id: 40c93b6b689b#b9fd0a5296

- **section:** 2.5 Local probes
- **sentence:** Yet the greedy output that wrote "Shenzhen visa" had a minimum token probability of 0.634, so this confident real-word substitution would pass a
  low-confidence gate [L1-C46].
- **cited:**
  - cid: L1-C46
    claim: In the probe, the greedy output that wrote 'Shenzhen visa' for fleurs-0104.wav had a minimum token probability of 0.634.
    quote: greedy_search hotwords=false fleurs-0104.wav: tokens=66 ys_log_probs=66 min_token_prob=0.634 text="Similarly, by having a Shenzhen visa
    tier: PRIMARY
    contested: False
    source: L1 local probes: installed model files and shipped sherpa-onnx decoder classes (_local/probes.md)
- **_rubric_version:** 4

### id: 180028f11097#8bd4047a7d

- **section:** 2.5 Local probes
- **sentence:** - **Hotwords helped little in a tiny probe.** The probe used one hotword (Schengen) on three files [L1-C25].
- **cited:**
  - cid: L1-C25
    claim: At hotword scores 5 and 8, sherpa-onnx modified beam search emitted hundreds of repeated hotword tokens on all probed files, including one whose
      reference lacks the word.
    quote: At hotword score 5 and 8, modified beam search emitted hundreds of repeated Schengen tokens on all three files, including fleurs-0000.wav, whose
      reference does not contain Schengen (511 and 1197 tokens against 41).
    tier: PRIMARY
    contested: False
    source: L1 local probes: installed model files and shipped sherpa-onnx decoder classes (_local/probes.md)
- **_rubric_version:** 4

### id: 2982308ad5eb#bee01d0532

- **section:** 3.1 Why vocabulary matters for dictatr
- **sentence:** A user lexicon can reach at most about a third of these errors; the real share is lower, since some of the class may be compound or
  number-format scoring artefacts (the census does not merge compounds) and a lexicon only fixes words the user lists (inferred) [L1-C02, L1-C01].
- **cited:**
  - cid: L1-C02
    claim: On the dictation set, rare/OOV reference words cause 34.9% of errors, near-homophone substitutions 17.0%, and homophones 1.9%.
    quote: On the dictation set, of 106 errors: rare/OOV 37 (34.9%), function/filler 19 (17.9%), near-homophone 18 (17.0%), other substitution 14 (13.2%), other
      insertion 10 (9.4%), other deletion 6 (5.7%), homophone 2 (1.9%).
    tier: PRIMARY
    contested: False
    source: L1 error census of the shipped recognizer (_local/census.md, generated by _local/census.py)
  - cid: L1-C01
    claim: On the 24 read dictations, the production stream makes 106 errors over 2,152 reference words (4.93% WER): 76 substitutions, 17 deletions and 13
      insertions.
    quote: dictation, production stream (24 read dictations, levelled) source: experiments/results/gpu/stream0-dict-sherpa-unified-norm.jsonl.gz. 24 items, 2152
      reference words, 106 errors, wer 4.93% (substitutions 76, deletions 17, insertions 13).
    tier: PRIMARY
    contested: False
    source: L1 error census of the shipped recognizer (_local/census.md, generated by _local/census.py)
- **_rubric_version:** 4

### id: 171a097e8a4b#1d969c8e48

- **section:** 3.4 G2P options
- **sentence:** | Option | Method | Licence | Notes | cids |
- | Phonetisaurus | OpenFst-based (C++) | BSD-3 | Built for ASR | W3-C16, W3-C17 |
- **cited:**
  - cid: W3-C16
    claim: Phonetisaurus trains and applies grapheme-to-phoneme models for speech recognition using the OpenFst framework.
    quote: This repository contains scripts suitable for training, evaluating and using grapheme-to-phoneme models for speech recognition using the OpenFst
      framework.
    tier: PRIMARY
    contested: False
    source: Phonetisaurus G2P
  - cid: W3-C17
    claim: Phonetisaurus is licensed under the BSD 3-Clause licence.
    quote: BSD-3-Clause license
    tier: PRIMARY
    contested: False
    source: Phonetisaurus G2P
- **_rubric_version:** 4

### id: f2865f303eac#44f6bd00bb

- **section:** 3.6 Decode-time biasing
- **sentence:** In a small probe with one hotword, plain-word hotwords failed to encode and were skipped; BPE pieces worked [L1-C22].
- **cited:**
  - cid: L1-C22
    claim: For the installed Parakeet model, hotwords written as plain words failed to encode and were skipped, while the same word written as BPE pieces
      encoded without error.
    quote: Hotwords written as plain words (Schengen, Shenzhen) failed to encode for the installed model and were skipped; the same word written as BPE pieces
      encoded without error.
    tier: PRIMARY
    contested: False
    source: L1 local probes: installed model files and shipped sherpa-onnx decoder classes (_local/probes.md)
- **_rubric_version:** 4

### id: 7a0f3d6a8a77#f63ada6066

- **section:** 4.1 How big the problem is in dictatr's census
- **sentence:** The near-homophone examples among the top dictation substitutions are function-word and inflection swaps such as the → a, rip → rib, pa → pay
  and year → years, which need context rather than vocabulary (inferred) [L1-C05].
- **cited:**
  - cid: L1-C05
    claim: The dictation-set top substitutions include the → a (2), kundalini → kadali (2), schengen → shenzhen (1) and asus → asis (1).
    quote: Top substitutions on the dictation set (reference → hypothesis): the → a (2); kundalini → kadali (2); schengen → shenzhen (1); purposefully →
      purposely (1); rip → rib (1); pa → pay (1); amb → am (1); tunafish → tuna (1); etc → fish (1); year → years (1); asus → asis (1); eee → epc (1).
    tier: PRIMARY
    contested: False
    source: L1 error census of the shipped recognizer (_local/census.md, generated by _local/census.py)
- **_rubric_version:** 4

### id: 63e961680608#b9fd0a5296

- **section:** 5.7 What this means for dictatr
- **sentence:** Expect misses on confident real-word substitutions (Shenzhen at 0.634) [L1-C46].
- **cited:**
  - cid: L1-C46
    claim: In the probe, the greedy output that wrote 'Shenzhen visa' for fleurs-0104.wav had a minimum token probability of 0.634.
    quote: greedy_search hotwords=false fleurs-0104.wav: tokens=66 ys_log_probs=66 min_token_prob=0.634 text="Similarly, by having a Shenzhen visa
    tier: PRIMARY
    contested: False
    source: L1 local probes: installed model files and shipped sherpa-onnx decoder classes (_local/probes.md)
- **_rubric_version:** 4

### id: 0ee4c221f87f#b95b48daf3

- **section:** 6.4 Small correctors: sizes and latency
- **sentence:** | Corrector | Size / cost | Result | cid |
- | ECLM (Gu et al.) on Parakeet output | 69M–1B params, WER falls with size; 44 ms (size/hardware not stated) | −24% CHiME-6, −13% CallHome, −7% Switchboard
  (rel.) | W5-C14, W5-C16, W5-C17 |
- **cited:**
  - cid: W5-C14
    claim: An ECLM correcting Parakeet outputs cut relative WER by 24% on CHiME-6, 13% on CallHome and 7% on Switchboard.
    quote: On conversational and noisy datasets (CHiME-6, CallHome, Switchboard), where Parakeet produces frequent errors due to overlapping speech,
      disfluencies, and background noise, the ECLM provides substantial improvements: 24% relative reduction on CHiME-6, 13% on CallHome, and 7% on Switchboard.
    tier: PRIMARY
    contested: False
    source: Revisiting ASR Error Correction with Specialized Models (Gu et al., Apple)
  - cid: W5-C16
    claim: ECLM WER fell steadily as model size grew from 69M to 1B parameters, under both greedy and correction-first decoding.
    quote: WER decreases consistently as model size increases from 69M to 1B for both greedy and correction-first decoding
    tier: PRIMARY
    contested: False
    source: Revisiting ASR Error Correction with Specialized Models (Gu et al., Apple)
  - cid: W5-C17
    claim: Gu et al. report their ECLM's latency as 44 ms.
    quote: Our ECLM runs at 44 ms
    tier: PRIMARY
    contested: False
    source: Revisiting ASR Error Correction with Specialized Models (Gu et al., Apple)
- **_rubric_version:** 4

### id: 76671fd15b05#b9fd0a5296

- **section:** 6.8 What this means for dictatr
- **sentence:** Expect misses on confident substitutions like Shenzhen (0.634) [L1-C46].
- **cited:**
  - cid: L1-C46
    claim: In the probe, the greedy output that wrote 'Shenzhen visa' for fleurs-0104.wav had a minimum token probability of 0.634.
    quote: greedy_search hotwords=false fleurs-0104.wav: tokens=66 ys_log_probs=66 min_token_prob=0.634 text="Similarly, by having a Shenzhen visa
    tier: PRIMARY
    contested: False
    source: L1 local probes: installed model files and shipped sherpa-onnx decoder classes (_local/probes.md)
- **_rubric_version:** 4

### id: adc923cdc7fe#6f539403da

- **section:** 6.8 What this means for dictatr
- **sentence:** 5. **Defer N-best LLM correction.** Revisit only if (a) sherpa-onnx exposes an N-best list through the Go API (not evidenced) and (b) a beam
  configuration matches greedy on asrlab (our recommendation) [L1-C07, L1-C20]; 1-best correction gave nothing [W5-C05].
- **cited:**
  - cid: L1-C07
    claim: In dictatr's experiments, modified beam search on decode windows scored 12.06% WER against 10.28% for greedy decoding with the same window options.
    quote: `pv-beam`: modified beam search on windows, 12.06% against 10.28% greedy in `pc-3,20,0.6,1.0`.
    tier: PRIMARY
    contested: False
    source: dictatr experiments/README.md at f813a3c
  - cid: L1-C20
    claim: sherpa-onnx 1.13.8's Go offline result carries per-token log-probabilities alongside tokens, timestamps and durations.
    quote: Text string Tokens []string Timestamps []float32 Durations []float32 YsLogProbs []float32
    tier: PRIMARY
    contested: False
    source: sherpa-onnx Go bindings v1.13.8 (sherpa_onnx.go, Linux module)
  - cid: W5-C05
    claim: For the Transducer ASR, a T5 error-correction model trained on 1-best hypotheses did not improve performance, while 5-best and 10-best inputs gave
      6.0% and 7.7% relative gains on the test-other set.
    quote: training an ec model using the 1-best hypotheses from the transducer asr, as described in section ii, did not improve performance, highlighting the
      challenge of surpassing a strong baseline with limited input information. however, using 5-best and 10-best lists as model input, the t5 ec model can
      achieve relative performance gains of 6.0% and 7.7% on the test other set, respectively.
    tier: PRIMARY
    contested: False
    source: ASR Error Correction using Large Language Models (full text v2)
- **_rubric_version:** 4

### id: e19ce372aa56#3c0f5d49dd

- **section:** 6.8 What this means for dictatr
- **sentence:** They report 44 ms, but neither model size nor hardware is stated for that figure [W5-C17]; CPU latency and MB are [NFD].
- **cited:**
  - cid: W5-C17
    claim: Gu et al. report their ECLM's latency as 44 ms.
    quote: Our ECLM runs at 44 ms
    tier: PRIMARY
    contested: False
    source: Revisiting ASR Error Correction with Specialized Models (Gu et al., Apple)
- **_rubric_version:** 4

### id: eb8464442cc8#757e2d01c7

- **section:** 7.3 Spoken commands vs literal words
- **sentence:** A 2022 community blog reports that Talon capitalizes after a sentence-ending mark it heard [W15-C15], but that state goes stale when the cursor
  moves [W15-C16].
- **cited:**
  - cid: W15-C15
    claim: Talon's dictation mode tracks whether the last spoken mark ended a sentence (period, exclamation point, question mark) and then automatically spaces
      and capitalizes the next phrase.
    quote: When in dictation mode, it keeps track of when you have said a sentence-terminating character like a period, an exclamation point, or a question
      mark. When it hears those characters, it will automatically space and capitalize the next phrase.
    tier: PRIMARY
    contested: False
    source: Getting Started With Dictation Mode – Ataraxy
  - cid: W15-C16
    claim: Talon's dictation auto-capitalization decides from the commands the user last spoke, so after the cursor is moved elsewhere it keeps capitalizing (or
      not) based on stale state.
    quote: whether the dictation.py file thinks a word should be auto-capitalized depends entirely on the last commands you said- so if you say a command, then
      move the cursor to a different place in the document, the dictation.py command will have no idea that you moved elsewhere in the document and will still
      be capitalizing (or not capitalizing) things based on the things you said
    tier: PRIMARY
    contested: False
    source: Getting Started With Dictation Mode – Ataraxy
- **_rubric_version:** 4

### id: fc72848cdacf#28e8193c81

- **section:** 7.6 What this means for dictatr
- **sentence:** Score raw vs cleaned output with fillers in and out of the reference, and remember `wer_normalized.py` drops only listed fillers [W7-C17].
- **cited:**
  - cid: W7-C17
    claim: Whisper's EnglishTextNormalizer sets ignore_patterns to the regex \b(hmm|mm|mhm|mmm|uh|um)\b, matching the filler tokens hmm, mm, mhm, mmm, uh and
      um.
    quote: self.ignore_patterns = r"\b(hmm|mm|mhm|mmm|uh|um)\b"
    tier: PRIMARY
    contested: False
    source: Whisper EnglishTextNormalizer source (whisper/normalizers/english.py)
- **_rubric_version:** 4

### id: ffab0acef930#fc1a96eee4

- **section:** 7.6 What this means for dictatr
- **sentence:** Avoid a learned disfluency detector: one raised fluent-word error, and ASR errors drove its mistakes [W7-C25, W7-C26].
- **cited:**
  - cid: W7-C25
    claim: Applying an off-the-shelf disfluency detector to baseline ASR output significantly increased the error rate on fluent words (FER).
    quote: the baseline asr models (without disfluency detection) have the lowest error rate on fluent areas (i.e. fer). however, when we apply the
      "off-the-shelf" disfluency detection model on the output of the baseline asr models, fer significantly increases
    tier: PRIMARY
    contested: False
    source: End-to-End Speech Recognition and Disfluency Removal
  - cid: W7-C26
    claim: In the pipeline system, ASR errors usually caused disfluency detection errors.
    quote: ASR errors usually lead to disfluency detection errors in the pipeline model (see #1-3).
    tier: PRIMARY
    contested: False
    source: End-to-End Speech Recognition and Disfluency Removal
- **_rubric_version:** 4

### id: e2833abde0a9#90e816ee80

- **section:** 7.6 What this means for dictatr
- **sentence:** The source for stale state is a 2022 community blog [W15-C16]; context reading by select-and-copy may be slow or fail in some apps [W15-C14].
- **cited:**
  - cid: W15-C16
    claim: Talon's dictation auto-capitalization decides from the commands the user last spoke, so after the cursor is moved elsewhere it keeps capitalizing (or
      not) based on stale state.
    quote: whether the dictation.py file thinks a word should be auto-capitalized depends entirely on the last commands you said- so if you say a command, then
      move the cursor to a different place in the document, the dictation.py command will have no idea that you moved elsewhere in the document and will still
      be capitalizing (or not capitalizing) things based on the things you said
    tier: PRIMARY
    contested: False
    source: Getting Started With Dictation Mode – Ataraxy
  - cid: W15-C14
    claim: Talon's context-sensitive dictation setting can be enabled to improve automatic spacing and capitalization in dictation mode, but it may be slow and
      may not work in some applications because it relies on selecting and copying the text near the cursor.
    quote: to improve automatic spacing and capitalization in dictation mode, you can enable the user.contextsensitivedictation setting. you can enable this
      globally in the settings.talon file, which you can open by saying customize settings. context sensitive dictation may be slow and may not work in some
      applications because it relies on selecting and copying the text near the cursor
    tier: PRIMARY
    contested: False
    source: Basic Usage | Talon Community Wiki
- **_rubric_version:** 4

### id: 2390cad82e27#81bc2ddd95

- **section:** 8.1 Speech enhancement and noise suppression
- **sentence:** None of the enhancement evidence above measures WebRTC processing: it tests other enhancers [W8-C05, W8-C11, W8-C12].
- **cited:**
  - cid: W8-C05
    claim: Chondhekar et al. found unenhanced noisy audio had lower semWER than enhanced audio in all 40 tested model-by-condition configurations, with absolute
      semWER increases from 1.1% to 46.6%.
    quote: original noisy audio achieves lower semwer than enhanced audio in all 40 tested configurations (4 models ×times 10 conditions), with degradations
      ranging from 1.1% to 46.6% absolute semwer increase.
    tier: PRIMARY
    contested: True
    source: When De-noising Hurts: A Systematic Study of Speech Enhancement Effects on Modern Medical ASR Systems
  - cid: W8-C11
    claim: In Sapeha et al.'s pipeline study, denoising tended to help wav2vec2 under noise but was neutral to slightly adverse for faster-whisper, and VAD
      effects were negligible on GTA but detectable on AMI.
    quote: denoising tended to benefit wav2vec2 under noisy conditions while being neutral to slightly adverse for faster-whisper, and VAD effects were
      dataset-dependent (negligible on GTA, but statistically detectable on AMI).
    tier: PRIMARY
    contested: False
    source: A Comparative Study of Noise Effects, VAD, and ASR Methods in Speech Recognition
  - cid: W8-C12
    claim: Sapeha et al. conclude that for faster-whisper DeepFilterNet and VAD do not yield consistent WER gains and may increase runtime, so unnecessary
      preprocessing should be avoided.
    quote: As a practical guideline, the best accuracy-first configuration is obtained by selecting faster-whisper and avoiding unnecessary preprocessing
      stages: DeepFilterNet and VAD do not yield consistent WER gains for faster-whisper and may increase runtime.
    tier: PRIMARY
    contested: False
    source: A Comparative Study of Noise Effects, VAD, and ASR Methods in Speech Recognition
- **_rubric_version:** 4

### id: 99acdad7cf7e#d443ac2819

- **section:** 8.5 What this means for dictatr
- **sentence:** | Action | Cost / risk | Evaluation | Claims |
- | Release tail of at most ~100 ms, or one kept only while speech is still active at release. A fixed 200 ms blocking tail breaks the 100 ms p90 bar (our
  recommendation) | Up to the tail length added on release, plus decode cost of finalize silence padding (unmeasured) | Last-word recall at release offsets
  −200…0 ms and added p90 release-to-text in evaldaemon, including finalize padding | W13-C11, W13-C12, W13-C13 |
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
  - cid: W13-C12
    claim: Hex's macOS coordinator blocks on its 200 ms post-release tail, so transcription and submission follow the key release by up to 200 ms (300 ms if the
      stream stalls).
    quote: The macOS coordinator blocks on the tail, so HUD Transcribing and submission follow the release by up to 200 ms (300 ms on a stalled stream).
    tier: PRIMARY
    contested: False
    source: Hex (Rust) docs/features/dictation.md
  - cid: W13-C13
    claim: When finishing a Unified English stream on macOS, Hex feeds 400 ms of silence, the same padding the whole-clip path receives.
    quote: collect the 200 ms tail - finish with the complete clip - feed any unfed remainder - macos unified english: feed 400 ms of silence, as the whole clip
      gets - finalize
    tier: PRIMARY
    contested: False
    source: Hex (Rust) docs/features/dictation.md
- **_rubric_version:** 4

### id: 82b04d3e3db5#7f8f3a81ba

- **section:** 9.5 Quantization recipes and their accuracy cost
- **sentence:** | Recipe | Model / data | Result | cids |
- | Per-channel int8, MatMul only, Conv fp32 | TDT v3, author's test | 7.0% at 5.3x RT vs per-tensor 23.2% at 5.8x, fp32 6.5% at 2.6x; speed from the author's
  runtime (onnxruntime-web) (contested) | W11-C03, W11-C04 |
- **cited:**
  - cid: W11-C03
    claim: A community int8 encoder uses per-channel weight scales on MatMul only with Conv left in fp32; its author reports that per-tensor int8 encoders
      published elsewhere drop whole English sentences on longer inputs (about 23% WER on their test) and that also quantizing Conv was slower in
      onnxruntime-web and less accurate.
    quote: Per-channel weight scales, MatMul only (Conv stays fp32). The int8 encoders published elsewhere use per-tensor scales and drop whole English
      sentences on longer inputs (≈23% WER on the test below); quantising Conv as well was slower in onnxruntime-web and less accurate.
    tier: PRIMARY
    contested: True
    source: zelenye/parakeet-tdt-0.6b-v3-cpu-int8 (model card)
  - cid: W11-C04
    claim: In that model card's table, the fp32 encoder had 6.5% English WER at 2.6x real time, the per-tensor int8 encoder 23.2% at 5.8x, and the per-channel
      int8 encoder 7.0% at 5.3x.
    quote: | Encoder | English WER | Russian WER | Speed | |---|---|---|---| | fp32 (ysdede) | 6.5% | 3.3% | 2.6× real time | | int8 per-tensor (ysdede) | 23.2%
      | 7.1% | 5.8× | | **this (int8 per-channel)** | **7.0%** | **3.3%** | **5.3×** |
    tier: PRIMARY
    contested: True
    source: zelenye/parakeet-tdt-0.6b-v3-cpu-int8 (model card)
- **_rubric_version:** 4

### id: 6978278809ec#8d1b2a7f37

- **section:** 9.8 What this means for dictatr
- **sentence:** Cost: for v3 the recipe grew the encoder to 881 MB and 1.45 GB of memory [W11-C06], which may break the ≤ 300 MB bar.
- **cited:**
  - cid: W11-C06
    claim: WordFlow's own per-channel dynamic int8 re-quantization of the fp32 encoder, MatMuls only, gave 11.1% WER with no truncations at 881 MB and 1.45 GB
      of memory, and ran faster than the existing int8.
    quote: Re-quantizing the fp32 encoder ourselves (per-channel dynamic int8 on MatMuls only) gave **11.1% WER with no truncations, at 881 MB and 1.45 GB of
      memory**. It also ran faster than the current int8.
    tier: PRIMARY
    contested: False
    source: Run Parakeet v3 in full precision: its int8 encoder drops sentences (WordFlow PR #88)
- **_rubric_version:** 4

### id: 53d5c6e5b35c#a7916ce80e

- **section:** 9.8 What this means for dictatr
- **sentence:** Evaluate RSS and WER in asrlab with wer_normalized.py and bootstrap intervals [L1-C43].
- **cited:**
  - cid: L1-C43
    claim: dictatr's wer_normalized.py already computes the interval on the WER difference with a paired bootstrap over items.
    quote: The interval on the difference is a paired bootstrap over items.
    tier: PRIMARY
    contested: False
    source: dictatr experiments/README.md at f813a3c
- **_rubric_version:** 4

### id: 00acf1892bd9#5214a71d59

- **section:** 10.5 Deployment through sherpa-onnx and int8
- **sentence:** The export path is shown only for the TDT sibling. sherpa-onnx's Parakeet-TDT v3 script loads a local `.nemo` checkpoint if one is present
  [W12-C23].
- **cited:**
  - cid: W12-C23
    claim: sherpa-onnx's Parakeet-TDT export script loads a local parakeet-tdt-0.6b-v3.nemo checkpoint when that file is present.
    quote: if path("./parakeet-tdt-0.6b-v3.nemo").isfile(): asrmodel = nemoasr.models.asrmodel.restorefrom( restorepath="./parakeet-tdt-0.6b-v3.nemo" )
    tier: PRIMARY
    contested: False
    source: sherpa-onnx scripts/nemo/parakeet-tdt-0.6b-v3/export_onnx.py
- **_rubric_version:** 4

### id: e6861455b10c#cdc04f96c2

- **section:** 10.5 Deployment through sherpa-onnx and int8
- **sentence:** Keeping the full model in fp32 is not an escape: an fp32 control cost +1.32 GB RSS over int8 (3.39 vs 2.07 GB, TDT v2) [L1-C42], far over the
  300 MB bar, so fp32 is a diagnostic only.
- **cited:**
  - cid: L1-C42
    claim: In dictatr's whole-clip benchmark, the Parakeet TDT v2 fp32 sherpa-onnx control peaked at 3.39 GB RSS against 2.07 GB for v2 int8.
    quote: | Engine | Model | Path | WER | Latency p50 / p90 / max | CPU-s per audio-s | Peak memory | | --- | --- | --- | --- | --- | --- | --- | | sherpa-onnx
      CPU | Unified int8 | whole clip | 15.61% | 1.96 / 3.12 / 3.36 s | 0.185 | RSS 2.73 GB | | sherpa-onnx CPU | v2 int8 | whole clip | 10.36% | 1.87 / 3.01 /
      3.28 s | 0.178 | RSS 2.07 GB | | sherpa-onnx CPU | v2 fp32 | whole clip | 10.13% | 2.29 / 3.64 / 3.91 s | 0.219 | RSS 3.39 GB |
    tier: PRIMARY
    contested: False
    source: dictatr experiments/README.md at f813a3c
- **_rubric_version:** 4

### id: 489fb78e49e1#102b9addd7

- **section:** 11.2 Context, warm-up, pre-roll and finalize latency
- **sentence:** On this 8845H, Hex's buffered stream for the same Unified weights scored 7.16% WER against 4.18% for dictatr's levelled windowing, with 73
  deletions against 14 [L1-C40], and held 1.4 cores for the whole dictation [L1-C41].
- **cited:**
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

### id: cbf9694e82e3#409ffd1b07

- **section:** 12.1 Basis for the ranking
- **sentence:** The LLM polish calls an external endpoint [L1-C31] with 600 tokens and a 12 s timeout [L1-C32], so it sits outside the 100 ms local budget
  (inferred).
- **cited:**
  - cid: L1-C31
    claim: dictatr runs the LLM polish only when polish is enabled, an LLM endpoint is configured and the text is between 8 and 6,000 characters.
    quote: if !cfg.Polish.Enabled || cfg.LLM.Endpoint == "" || len(primary) < 8 || len(primary) > 6000 {
    tier: PRIMARY
    contested: False
    source: dictatr internal/daemon/workers.go at f813a3c
  - cid: L1-C32
    claim: dictatr's polish request allows up to 600 completion tokens with a 12-second timeout.
    quote: MaxTokens: 600, Temperature: 0.2, Timeout: 12 * time.Second})
    tier: PRIMARY
    contested: False
    source: dictatr internal/daemon/workers.go at f813a3c
- **_rubric_version:** 4

### id: bda13a7c1596#48960ee9eb

- **section:** 12.2 Do first
- **sentence:** | Change | Targets | Evidence | Expected effect | Cost/risk | Evaluate |
- | ORT config via `cpu:<file>`: spinning off, memory pattern off; then threads 4/6/7 | Latency, CPU, RSS | W9-C02, W9-C05, W9-C26, W9-C28, W9-C34, W9-C36,
  W9-C39, W9-C40 | One Linux host with three 7-thread session pools: 662→107 ms for 5 s audio (experimental repo; its named host is an i9-13900KF) [W9-C26,
  W9-C28]; dictatr runs 4 threads on the 8845H, so the gain may be much smaller [NFD]. Memory pattern off removed doubled retained memory without slowdown
  [W9-C34]; the effect scales with encoder working set [W9-C36] | Config only; spinning normally buys speed for CPU [W9-C02]; check keys in ORT 1.28.2 [W9-C40]
  | evaldaemon p90, CPU-s/audio-s, RSS after 1, 2, 3 decodes |
- **cited:**
  - cid: W9-C02
    claim: ONNX Runtime thread-pool spinning, enabled by default, makes idle intra/inter-op threads spin waiting for work, giving faster inference at the cost
      of extra CPU cycles and power.
    quote: thread-pool spinning behavior controls whether additional intra or inter threads spin waiting for work. provides faster inference but consumes more
      cpu cycles, resources, and power default: 1 (enabled)
    tier: PRIMARY
    contested: False
    source: Thread management | onnxruntime
  - cid: W9-C05
    claim: A merged sherpa FAQ documents that the sherpa-onnx provider config file supports GraphOptimizationLevel, LogSeverityLevel, ProfilingFilePrefix,
      SessionConfig.* entries and provider options.
    quote: the other keys the config file supports (GraphOptimizationLevel, LogSeverityLevel, ProfilingFilePrefix, `SessionConfig.*`, provider options) with a
      pointer to the comments in `sherpa-onnx/csrc/session.cc`
    tier: PRIMARY
    contested: False
    source: Add FAQ: reduce memory usage after decoding long audio files · Pull Request #853 · k2-fsa/sherpa
  - cid: W9-C26
    claim: On one Linux host with all three NeMo transducer session pools at seven threads, five-second audio took 662.35 ms with spinning and 107.17 ms
      without.
    quote: On one Linux host, a control holding all three pools at seven threads measured **662.35 ms with spinning and 107.17 ms without spinning** for
      five-second audio.
    tier: PRIMARY
    contested: False
    source: KoljaB/sherpa-onnx-cpu-tuning: Experimental sherpa-ONNX CPU session tuning
  - cid: W9-C28
    claim: The repo's 2026-09-18 comparison chose official sherpa-onnx 1.13.8 with seven threads and spinning disabled, which outperformed its earlier custom
      wheel on an Intel i9-13900KF host.
    quote: The 2026-09-18 comparison selected **official sherpa-ONNX 1.13.8 with seven threads and spinning disabled**. It outperformed our earlier custom wheel
      on the tested Ubuntu 24.04 x86-64 / CPython 3.12 / Intel i9-13900KF host.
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
  - cid: W9-C36
    claim: With a smaller SenseVoice model on 300 s audio, the retention effect was much smaller, suggesting it scales with the encoder's working set.
    quote: With a smaller model (SenseVoice 2024-07-17, 300 s audio) the effect is much smaller (1812 -> 2291 MB with defaults, 1811 -> 1822 MB with
      `EnableMemPattern=0`), so it scales with the encoder's working set.
    tier: PRIMARY
    contested: False
    source: [BUG] Offline recognizer retains ~2x its decode working set after repeated decode (CPU memory arena / memory pattern) · Issue #4138
  - cid: W9-C39
    claim: A merged sherpa FAQ states that the cpu:<config-file> provider syntax is the intended interface for advanced ONNX Runtime session options in
      sherpa-onnx.
    quote: the `cpu:<config-file>` provider syntax is the intended interface for advanced ONNX Runtime session options, but it was only discoverable from code
      comments and one example in `nodejs-addon-examples/README.md`.
    tier: PRIMARY
    contested: False
    source: Add FAQ: reduce memory usage after decoding long audio files · Pull Request #853 · k2-fsa/sherpa
  - cid: W9-C40
    claim: The #4138 reproduction ran sherpa-onnx 1.13.8 prebuilt Linux x64 libraries bundling onnxruntime 1.28.2.
    quote: `sherpa-onnx` version: 1.13.8 (prebuilt Linux x64 static lib, bundled onnxruntime 1.28.2); behavior confirmed unchanged on current master's
      `session.cc`
    tier: PRIMARY
    contested: False
    source: [BUG] Offline recognizer retains ~2x its decode working set after repeated decode (CPU memory arena / memory pattern) · Issue #4138
- **_rubric_version:** 4

### id: 2743237291c1#a360cdc9ac

- **section:** 12.5 Don't
- **sentence:** | Change | Evidence | Why not |
- | Neural denoiser | W8-C05, W8-C06 | Raw beat enhanced audio in 40/40 medical-ASR configurations, including a Parakeet TDT sibling (semWER, contested)
  [W8-C05, W8-C06] |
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
- **_rubric_version:** 4

