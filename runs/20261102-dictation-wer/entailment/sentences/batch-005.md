# Entailment batch batch-005: sentences mode, rubric v4
This view has 902 lines and 50 items. The file reader shows at most 300 lines per call: read every line, paging with ranges such as `:301-600`, before writing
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
Write one JSON row per item to verdicts/<JUDGE>/batch-005.jsonl, with the label under the key "verdict": {"id": "<item id>", "verdict": "<label>", "reason":
"<one sentence>"} plus any fields the rubric adds.

## Items

### id: 4456638d43fd#edf3c8de65

- **section:** 5.3 Greedy-compatible fusion (NGPU-LM) and its CPU caveat
- **sentence:** NGPU-LM re-structures n-gram LMs for GPU inference and adds customizable greedy decoding for transducers, AED and CTC with under 7% compute
  overhead [W2-C01].
- **cited:**
  - cid: W2-C01
    claim: NGPU-LM rethinks data structures for statistical n-gram language models to enable GPU-optimized inference, introducing customizable greedy decoding
      for transducers, attention encoder-decoder models and CTC with less than 7% computational overhead.
    quote: this work rethinks data structures for statistical n-gram language models to enable fast and parallel operations for gpu-optimized inference. our
      approach, named ngpu-lm, introduces customizable greedy decoding for all major asr model types - including transducers, attention encoder-decoder models,
      and ctc - with less than 7% computational overhead.
    tier: PRIMARY
    contested: False
    source: NGPU-LM: GPU-Accelerated N-Gram Language Model for Context-Biasing in Greedy ASR Decoding

### id: 8c76a66a9a06#a5bb338674

- **section:** 5.3 Greedy-compatible fusion (NGPU-LM) and its CPU caveat
- **sentence:** Greedy decoding with it cut WER by 8.4% relative (both transducers, SPGI) to 9.7% relative (TDT, SLURP) [W2-C03].
- **cited:**
  - cid: W2-C03
    claim: Greedy decoding with NGPU-LM gave relative WER reductions from 8.4% (both transducer models on SPGI) to 9.7% (TDT on SLURP).
    quote: With the proposed greedy decoding using NGPU-LM, we achieve relative word error rate reduction (WERR) ranging from 8.4% (both models on SPGI) to 9.7%
      (TDT on SLURP).
    tier: PRIMARY
    contested: False
    source: NGPU-LM: GPU-Accelerated N-Gram Language Model for Context-Biasing in Greedy ASR Decoding

### id: 164b7e88c7f0#1c6b3fbd86

- **section:** 5.3 Greedy-compatible fusion (NGPU-LM) and its CPU caveat
- **sentence:** It closed more than 50% of the greedy-to-beam gap out of domain without beam search's slowdown [W2-C02].
- **cited:**
  - cid: W2-C02
    claim: Greedy decoding with NGPU-LM can eliminate more than 50% of the accuracy gap between greedy and beam search in out-of-domain scenarios while avoiding
      the significant slowdown of beam search.
    quote: The proposed approach can eliminate more than 50% of the accuracy gap between greedy and beam search for out-of-domain scenarios while avoiding
      significant slowdown caused by beam search.
    tier: PRIMARY
    contested: False
    source: NGPU-LM: GPU-Accelerated N-Gram Language Model for Context-Biasing in Greedy ASR Decoding

### id: 554479775683#4865551c5b

- **section:** 5.3 Greedy-compatible fusion (NGPU-LM) and its CPU caveat
- **sentence:** NeMo calls greedy NGPU-LM fusion less accurate than full beam search but a good speed/accuracy balance [W2-C20].
- **cited:**
  - cid: W2-C20
    claim: NeMo states greedy decoding with NGPU-LM fusion is less accurate than full beam search but offers a balance of speed and accuracy.
    quote: While not as accurate as full beam search, greedy decoding with NGPU-LM fusion offers a compelling balance between speed and accuracy.
    tier: PRIMARY
    contested: False
    source: NGPU-LM (GPU-based N-gram Language Model) Language Model Fusion - NeMo-Speech docs

### id: 691fec106c5b#99239b3ea0

- **section:** 5.3 Greedy-compatible fusion (NGPU-LM) and its CPU caveat
- **sentence:** NeMo also documents that applying the LM only to non-blank tokens can produce excessive blank predictions at higher LM weights [W2-C19].
- **cited:**
  - cid: W2-C19
    claim: NeMo documents that applying the LM only to non-blank tokens can produce excessive blank predictions at higher LM weights, increasing deletions.
    quote: during shallow fusion, the lm is typically applied only to non-blank tokens: [begin{split}ln p{text{tot}}[k] = begin{cases} ln p[k] + lambda ln
      p{text{lm}}[k], & k in v ln p[emptyset], & k = emptyset end{cases}end{split}] this can lead to excessive blank predictions at higher lm weights,
      increasing deletion errors.
    tier: PRIMARY
    contested: False
    source: NGPU-LM (GPU-based N-gram Language Model) Language Model Fusion - NeMo-Speech docs

### id: 06e94e4a4d9a#f1fa78071e

- **section:** 5.3 Greedy-compatible fusion (NGPU-LM) and its CPU caveat
- **sentence:** LMs used under 100 MB of GPU memory, except the SPGI LM at 1.5 GB [W2-C07].
- **cited:**
  - cid: W2-C07
    claim: In the NGPU-LM experiments all LMs needed less than 100MB of GPU memory except the SPGI model, which used 1.5GB.
    quote: All models require less than 100MB on the GPU memory, with the exception of the model built on SPGI, which uses 1.5GB.
    tier: PRIMARY
    contested: False
    source: NGPU-LM: GPU-Accelerated N-Gram Language Model for Context-Biasing in Greedy ASR Decoding

### id: e1f52efd40ec#d5939098f8

- **section:** 5.3 Greedy-compatible fusion (NGPU-LM) and its CPU caveat
- **sentence:** A greedy-path method matters for dictatr because its offline recognizer decodes greedily [L1-C11] and its beam path scored 12.06% against 10.28%
  greedy [L1-C07].
- **cited:**
  - cid: L1-C11
    claim: dictatr's offline English Parakeet transducer recognizer decodes greedily.
    quote: offline is the english parakeet transducer recognizer. it is safe for // concurrent use; decodes are serialized. // // it decodes greedily.
    tier: PRIMARY
    contested: False
    source: dictatr internal/speech/engines.go at f813a3c
  - cid: L1-C07
    claim: In dictatr's experiments, modified beam search on decode windows scored 12.06% WER against 10.28% for greedy decoding with the same window options.
    quote: `pv-beam`: modified beam search on windows, 12.06% against 10.28% greedy in `pc-3,20,0.6,1.0`.
    tier: PRIMARY
    contested: False
    source: dictatr experiments/README.md at f813a3c

### id: 6e6f26f95d12#b017dbc068

- **section:** 5.3 Greedy-compatible fusion (NGPU-LM) and its CPU caveat
- **sentence:** The authors say this would be impractically slow with conventional CPU-bound sequential LM queries (contested) [W2-C08].
- **cited:**
  - cid: W2-C08
    claim: According to the NGPU-LM authors, using an LM in greedy mode requires full-vocabulary scoring at each step, which would be impractically slow with
      conventional LM implementations due to CPU-bound sequential queries but is efficient with NGPU-LM.
    quote: to enable the use of lm in greedy mode, we need to use full vocabulary scoring, first adding language model weight to the expanded hypotheses in each
      step and then applying greedy selection. such approach would be impractically slow with conventional lm implementations due to cpu-bound sequential
      queries but is efficient with ngpu-lm.
    tier: PRIMARY
    contested: True
    source: NGPU-LM: GPU-Accelerated N-Gram Language Model for Context-Biasing in Greedy ASR Decoding

### id: 6ccc0c10ecf2#9cb37fb043

- **section:** 5.3 Greedy-compatible fusion (NGPU-LM) and its CPU caveat
- **sentence:** All their speed numbers are GPU numbers [W2-C01, W2-C07]. dictatr runs on CPU, so the <7% overhead does not carry over [NFD].
- **cited:**
  - cid: W2-C01
    claim: NGPU-LM rethinks data structures for statistical n-gram language models to enable GPU-optimized inference, introducing customizable greedy decoding
      for transducers, attention encoder-decoder models and CTC with less than 7% computational overhead.
    quote: this work rethinks data structures for statistical n-gram language models to enable fast and parallel operations for gpu-optimized inference. our
      approach, named ngpu-lm, introduces customizable greedy decoding for all major asr model types - including transducers, attention encoder-decoder models,
      and ctc - with less than 7% computational overhead.
    tier: PRIMARY
    contested: False
    source: NGPU-LM: GPU-Accelerated N-Gram Language Model for Context-Biasing in Greedy ASR Decoding
  - cid: W2-C07
    claim: In the NGPU-LM experiments all LMs needed less than 100MB of GPU memory except the SPGI model, which used 1.5GB.
    quote: All models require less than 100MB on the GPU memory, with the exception of the model built on SPGI, which uses 1.5GB.
    tier: PRIMARY
    contested: False
    source: NGPU-LM: GPU-Accelerated N-Gram Language Model for Context-Biasing in Greedy ASR Decoding

### id: 9aecc467b800#f259c6b047

- **section:** 5.3 Greedy-compatible fusion (NGPU-LM) and its CPU caveat
- **sentence:** The TDT result also does not transfer directly: the installed Parakeet Unified is RNN-T with a 1025-class joiner and no duration outputs
  [L1-C26].
- **cited:**
  - cid: L1-C26
    claim: The installed Parakeet Unified export is an RNN-T model (EncDecRNNTBPEModel) whose joiner outputs 1025 classes (1024 tokens plus blank) with no
      duration outputs, so it is not a TDT model.
    quote: The installed Parakeet Unified export is an RNN-T model (encoder metadata model_type EncDecRNNTBPEModel) whose joiner outputs 1025 classes, the
      1024-token vocabulary plus blank, with no duration outputs, so it is not a TDT model.
    tier: PRIMARY
    contested: False
    source: L1 local probes: installed model files and shipped sherpa-onnx decoder classes (_local/probes.md)

### id: 1b63244ae011#f1d4e7d251

- **section:** 5.4 What sherpa-onnx 1.13.8 offline actually supports
- **sentence:** The Go offline config offers `greedy_search` or `modified_beam_search`, plus hotwords file and score, blank penalty, rule FSTs/FARs and a
  homophone replacer [L1-C15].
- **cited:**
  - cid: L1-C15
    claim: sherpa-onnx 1.13.8's Go offline recognizer config offers greedy_search or modified_beam_search decoding plus hotwords file and score, blank penalty,
      rule FSTs/FARs and a homophone replacer.
    quote: // Valid decoding method: greedy_search, modified_beam_search DecodingMethod string // Used only when DecodingMethod is modified_beam_search.
      MaxActivePaths int HotwordsFile string HotwordsScore float32 BlankPenalty float32 RuleFsts string RuleFars string Hr HomophoneReplacerConfig
    tier: PRIMARY
    contested: False
    source: sherpa-onnx Go bindings v1.13.8 (sherpa_onnx.go, Linux module)

### id: fe52ead7597b#ac3e79c82e

- **section:** 5.4 What sherpa-onnx 1.13.8 offline actually supports
- **sentence:** The Go LM config takes only a model path and a scale [L1-C16].
- **cited:**
  - cid: L1-C16
    claim: sherpa-onnx 1.13.8's Go offline LM config takes a model path and an LM score scale.
    quote: Model string // Path to the model Scale float32 // scale for LM score
    tier: PRIMARY
    contested: False
    source: sherpa-onnx Go bindings v1.13.8 (sherpa_onnx.go, Linux module)

### id: a048aba66ce1#6243c8b234

- **section:** 5.4 What sherpa-onnx 1.13.8 offline actually supports
- **sentence:** In C++, that model is a path to an ONNX model [W2-C15], and the offline example documents `--lm` as an RNN LM [W2-C17].
- **cited:**
  - cid: W2-C15
    claim: In sherpa-onnx v1.13.8, the offline LM config's model field is a path to an ONNX model.
    quote: struct offlinelmconfig { // path to the onnx model std::string model;
    tier: PRIMARY
    contested: False
    source: sherpa-onnx v1.13.8 offline-lm-config.h
  - cid: W2-C17
    claim: The sherpa-onnx v1.13.8 offline example documents the --lm option as a path to an RNN LM model.
    quote: "--lm", metavar="file", type=str, default="", help="path to rnn lm model"
    tier: PRIMARY
    contested: False
    source: sherpa-onnx v1.13.8 python-api-examples/offline-decode-files.py

### id: aab5764e0daf#c67b9aecca

- **section:** 5.4 What sherpa-onnx 1.13.8 offline actually supports
- **sentence:** The C++ `OfflineLMConfig` has a LODR FST field [W2-C16], but the example uses it only when an RNN LM is also given [W2-C18].
- **cited:**
  - cid: W2-C16
    claim: sherpa-onnx v1.13.8's C++ OfflineLMConfig has a LODR FST field.
    quote: struct offlinelmconfig { // path to the onnx model std::string model; // lm scale float scale = 0.5; int32t lmnumthreads = 1; std::string lmprovider
      = "cpu"; // lodr std::string lodrfst;
    tier: PRIMARY
    contested: False
    source: sherpa-onnx v1.13.8 offline-lm-config.h
  - cid: W2-C18
    claim: In the sherpa-onnx offline example, the LODR FST is used only when an RNN LM is also given.
    quote: "--lm", metavar="file", type=str, default="", help="path to rnn lm model", ) parser.addargument( "--lm-scale", metavar="lmscale", type=float,
      default=0.1, help="lm model scale for rescoring", ) parser.addargument( "--lodr-fst", metavar="file", type=str, default="", help="path to lodr fst model.
      used only when --lm is given."
    tier: PRIMARY
    contested: False
    source: sherpa-onnx v1.13.8 python-api-examples/offline-decode-files.py

### id: 03b4d9d90fc3#ac3e79c82e

- **section:** 5.4 What sherpa-onnx 1.13.8 offline actually supports
- **sentence:** The Go config exposes no LODR field (inferred) [L1-C16].
- **cited:**
  - cid: L1-C16
    claim: sherpa-onnx 1.13.8's Go offline LM config takes a model path and an LM score scale.
    quote: Model string // Path to the model Scale float32 // scale for LM score
    tier: PRIMARY
    contested: False
    source: sherpa-onnx Go bindings v1.13.8 (sherpa_onnx.go, Linux module)

### id: 0c8805e83fec#f1d4e7d251

- **section:** 5.4 What sherpa-onnx 1.13.8 offline actually supports
- **sentence:** There is no greedy-path LM option in the config [L1-C15].
- **cited:**
  - cid: L1-C15
    claim: sherpa-onnx 1.13.8's Go offline recognizer config offers greedy_search or modified_beam_search decoding plus hotwords file and score, blank penalty,
      rule FSTs/FARs and a homophone replacer.
    quote: // Valid decoding method: greedy_search, modified_beam_search DecodingMethod string // Used only when DecodingMethod is modified_beam_search.
      MaxActivePaths int HotwordsFile string HotwordsScore float32 BlankPenalty float32 RuleFsts string RuleFars string Hr HomophoneReplacerConfig
    tier: PRIMARY
    contested: False
    source: sherpa-onnx Go bindings v1.13.8 (sherpa_onnx.go, Linux module)

### id: 5b0c27f346d6#4f9fa1fabc

- **section:** 5.4 What sherpa-onnx 1.13.8 offline actually supports
- **sentence:** The shipped library contains a modified-beam-search decoder for NeMo transducers [L1-C19]. dictatr's offline recognizer decodes greedily
  [L1-C11].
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

### id: 352d88bb14de#be7e59cc18

- **section:** 5.4 What sherpa-onnx 1.13.8 offline actually supports
- **sentence:** In dictatr's own test, modified beam search on windows scored 12.06% WER against 10.28% greedy [L1-C07].
- **cited:**
  - cid: L1-C07
    claim: In dictatr's experiments, modified beam search on decode windows scored 12.06% WER against 10.28% for greedy decoding with the same window options.
    quote: `pv-beam`: modified beam search on windows, 12.06% against 10.28% greedy in `pc-3,20,0.6,1.0`.
    tier: PRIMARY
    contested: False
    source: dictatr experiments/README.md at f813a3c

### id: 5ae705f83b74#44f6bd00bb

- **section:** 5.4 What sherpa-onnx 1.13.8 offline actually supports
- **sentence:** Plain-word hotwords failed to encode and were skipped; BPE-piece hotwords encoded [L1-C22].
- **cited:**
  - cid: L1-C22
    claim: For the installed Parakeet model, hotwords written as plain words failed to encode and were skipped, while the same word written as BPE pieces
      encoded without error.
    quote: Hotwords written as plain words (Schengen, Shenzhen) failed to encode for the installed model and were skipped; the same word written as BPE pieces
      encoded without error.
    tier: PRIMARY
    contested: False
    source: L1 local probes: installed model files and shipped sherpa-onnx decoder classes (_local/probes.md)

### id: a07623267548#8370cc74e0

- **section:** 5.4 What sherpa-onnx 1.13.8 offline actually supports
- **sentence:** At score 3, beam search fixed one of two Schengen errors in one file and neither Shenzhen error in another [L1-C24].
- **cited:**
  - cid: L1-C24
    claim: At hotword score 3, sherpa-onnx modified beam search corrected one of two Schengen errors in one recording and none of the Shenzhen errors in the
      other.
    quote: At hotword score 3, modified beam search corrected the second Schengen in fleurs-0073.wav but not the first, and left both Shenzhen errors in
      fleurs-0104.wav.
    tier: PRIMARY
    contested: False
    source: L1 local probes: installed model files and shipped sherpa-onnx decoder classes (_local/probes.md)

### id: 7e2648a234ac#8bd4047a7d

- **section:** 5.4 What sherpa-onnx 1.13.8 offline actually supports
- **sentence:** At scores 5 and 8 it emitted hundreds of repeated hotword tokens on every file, including one whose reference lacks the word [L1-C25].
- **cited:**
  - cid: L1-C25
    claim: At hotword scores 5 and 8, sherpa-onnx modified beam search emitted hundreds of repeated hotword tokens on all probed files, including one whose
      reference lacks the word.
    quote: At hotword score 5 and 8, modified beam search emitted hundreds of repeated Schengen tokens on all three files, including fleurs-0000.wav, whose
      reference does not contain Schengen (511 and 1197 tokens against 41).
    tier: PRIMARY
    contested: False
    source: L1 local probes: installed model files and shipped sherpa-onnx decoder classes (_local/probes.md)

### id: 949c37cb92e2#e8228374df

- **section:** 5.5 N-best rescoring and personal LMs
- **sentence:** ProGRes, combining confidence scores, LLM sequence scoring and prompt-generated hypotheses, reported 5% to 25% relative WER gains across
  recognizers [W2-C26].
- **cited:**
  - cid: W2-C26
    claim: ProGRes, an ASR n-best rescoring method combining confidence scores, LLM sequence scoring and prompt-based hypothesis generation, reported 5% to 25%
      relative WER improvement across different speech recognizers.
    quote: n-best rescoring, which combines confidence scores, llm sequence scoring, and prompt-based hypothesis generation. we compare llama-3-instruct,
      gpt-3.5 turbo, and gpt-4 turbo as prompt-based generators with llama-3 as sequence scorer llm. we evaluated our approach using different speech
      recognizers and observed significant relative improvement in the word error rate (wer) ranging from 5% to 25%.
    tier: PRIMARY
    contested: False
    source: ProGRes: Prompted Generative Rescoring on ASR n-Best

### id: bb1cb10bcd67#c40a97a1d4

- **section:** 5.5 N-best rescoring and personal LMs
- **sentence:** A Transformer second-pass rescorer for streaming on-device ASR cut latency by over 50% versus an LSTM rescorer while improving quality
  (secondary) [W2-C27]. sherpa-onnx's Go result carries per-token log-probabilities [L1-C20], and greedy decoding returned one per token on every probed file
  [L1-C21].
- **cited:**
  - cid: W2-C27
    claim: A Transformer second-pass rescorer for streaming on-device ASR cut latency by more than 50% versus an LSTM rescorer while improving quality.
    quote:
    tier: SECONDARY
    contested: False
    source: Parallel Rescoring with Transformer for Streaming On-Device Speech Recognition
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

### id: 4b949cfdf256#1ddd41f0e9

- **section:** 5.5 N-best rescoring and personal LMs
- **sentence:** On UserLibri (55 test-clean and 52 test-other users), text-only personalization lowered average per-user WER in streaming and non-streaming
  models, including 2.5 for test-other users when streaming [W2-C21].
- **cited:**
  - cid: W2-C21
    claim: On UserLibri, where LibriSpeech pairs are grouped into 55 test-clean and 52 test-other users, the authors lowered average per-user WER across both
      sets in streaming and non-streaming models, including a 2.5 improvement for test-other users when streaming.
    quote: librispeech audio-transcript pairs are grouped into 55 users from the test-clean dataset and 52 users from test-other. we are able to lower the
      average word error rate per user across both sets in streaming and nonstreaming models, including an improvement of 2.5 for the harder set of test-other
      users when streaming.
    tier: PRIMARY
    contested: False
    source: UserLibri: A Dataset for ASR Personalization Using Only Text

### id: 63925707d0bf#b50ebb43a2

- **section:** 5.5 N-best rescoring and personal LMs
- **sentence:** In the NGPU-LM paper, an LM built from a list of 200 target keywords worked for keyword boosting [W2-C09].
- **cited:**
  - cid: W2-C09
    claim: In the NGPU-LM paper, an LM built on a list of 200 target keywords showed the effectiveness of the proposed method for keyword boosting, with the
      best result for the LSTM RNN-T.
    quote: The language model for this set was built on the list of target keywords consisting of 200 elements. The obtained results showed the effectiveness of
      the proposed method in the conditions of keyword boosting with the best result for the RNN-TLSTM model.
    tier: PRIMARY
    contested: False
    source: NGPU-LM: GPU-Accelerated N-Gram Language Model for Context-Biasing in Greedy ASR Decoding

### id: aa8e11db31cd#1c5c8b7f85

- **section:** 5.5 N-best rescoring and personal LMs
- **sentence:** Google's embedded personalized recognizer was evaluated on dictation and commands and used LM interpolation to share one model and limit disk
  (secondary) [W2-C28]. dictatr already has a user text channel: exact whole-word mishearing replacement [L1-C12] and an LLM polish prompt with both hypotheses
  and preferred spellings [L1-C14], shipped only past a copy-edit guard [L1-C13].
- **cited:**
  - cid: W2-C28
    claim: Google's embedded personalized recognizer was evaluated on dictation and voice commands and used LM interpolation to share one model and limit disk
      space.
    quote:
    tier: SECONDARY
    contested: False
    source: Personalized Speech Recognition on Mobile Devices
  - cid: L1-C12
    claim: dictatr's ApplyCustomWords replaces whole-word, case-insensitive mishearings.
    quote: ApplyCustomWords replaces whole-word, case-insensitive mishearings.
    tier: PRIMARY
    contested: False
    source: dictatr internal/text/cleanup.go at f813a3c
  - cid: L1-C14
    claim: dictatr's polish prompt contains the primary transcript, an optional independent ASR hypothesis and the user's preferred spellings.
    quote: polishprompt returns messages containing the primary transcript, an optional // independent asr hypothesis and the user's preferred spellings.
    tier: PRIMARY
    contested: False
    source: dictatr internal/text/polish.go at f813a3c
  - cid: L1-C13
    claim: dictatr's optional LLM polish output is shipped only when a guard judges it a plausible copy-edit.
    quote: PolishGuard ships polished only when it is a plausible copy-edit of
    tier: PRIMARY
    contested: False
    source: dictatr internal/text/polish.go at f813a3c

### id: 8582f0178a29#5014de89c9

- **section:** 5.6 Counter-evidence
- **sentence:** | Failure | Evidence | cids |
- | Deletions | Adding LM scores to transducer scores raised deletions because the unscored blank dominates; NGPU-LM needed two-stage blank/non-blank selection
  | W2-C04, W2-C05 |
- **cited:**
  - cid: W2-C04
    claim: Directly adding LM scores to transducer scores increased the deletion rate because the blank symbol, which the LM does not score, dominates.
    quote: In initial experiments, we found that directly combining transducer and language model scores led to an increased deletion rate. This issue arises
      due to the dominance of the blank symbol (which is not scored by LM), negatively impacting performance.
    tier: PRIMARY
    contested: False
    source: NGPU-LM: GPU-Accelerated N-Gram Language Model for Context-Biasing in Greedy ASR Decoding
  - cid: W2-C05
    claim: NGPU-LM addresses the performance loss caused by blank-symbol dominance with two-stage token selection that keeps blank and non-blank predictions
      separate at each decoding step.
    quote: this issue arises due to the dominance of the blank symbol (which is not scored by lm), negatively impacting performance. to address this, we
      introduce a two-stage token selection algorithm that maintains a distinction between blank and non-blank predictions at each decoding step.
    tier: PRIMARY
    contested: False
    source: NGPU-LM: GPU-Accelerated N-Gram Language Model for Context-Biasing in Greedy ASR Decoding

### id: 7eeb99f62978#99239b3ea0

- **section:** 5.6 Counter-evidence
- **sentence:** | Failure | Evidence | cids |
- | Weight sensitivity | NeMo: higher LM weights on non-blank only cause excess blanks and deletions | W2-C19 |
- **cited:**
  - cid: W2-C19
    claim: NeMo documents that applying the LM only to non-blank tokens can produce excessive blank predictions at higher LM weights, increasing deletions.
    quote: during shallow fusion, the lm is typically applied only to non-blank tokens: [begin{split}ln p{text{tot}}[k] = begin{cases} ln p[k] + lambda ln
      p{text{lm}}[k], & k in v ln p[emptyset], & k = emptyset end{cases}end{split}] this can lead to excessive blank predictions at higher lm weights,
      increasing deletion errors.
    tier: PRIMARY
    contested: False
    source: NGPU-LM (GPU-based N-gram Language Model) Language Model Fusion - NeMo-Speech docs

### id: f2d47c7edde7#df1a5ea6f4

- **section:** 5.6 Counter-evidence
- **sentence:** | Failure | Evidence | cids |
- | Strong model / OOD | Whisper-LM: up to 51% in-distribution and 34% OOD gains (contested), but Large models often saw minimal to negative gains on Spanish
  FLEURS and MLS (contested) | W2-C22, W2-C23 |
- **cited:**
  - cid: W2-C22
    claim: Whisper-LM reported improvements of up to 51% in-distribution and up to 34% out-of-distribution from statistical language models, with large language
      models giving moderate but consistently robust improvements.
    quote: We obtained improvements up to 51% for in-distribution datasets and up to 34% for out-of-distribution sentences using statistical language models,
      while large language models provided moderate but consistently robust improvement across diverse linguistic contexts.
    tier: PRIMARY
    contested: True
    source: Whisper-LM: Improving ASR Models with Language Models for Low-Resource Languages
  - cid: W2-C23
    claim: In Whisper-LM, the Large, Large-V2 and Large-V3 models often showed minimal to negative improvements on the Spanish out-of-distribution datasets
      FLEURS and MLS.
    quote: For example, when tested on Spanish OOD datasets like FLEURS and MLS, the Large, Large-V2, and Large-V3 models often show minimal to negative
      improvements.
    tier: PRIMARY
    contested: True
    source: Whisper-LM: Improving ASR Models with Language Models for Low-Resource Languages

### id: 3119e822512d#874209f3a0

- **section:** 5.6 Counter-evidence
- **sentence:** | Failure | Evidence | cids |
- | Tuning transfer | Whisper-LM suspects Tiny-tuned LM parameters do not scale; too many tuning trials may overfit | W2-C24, W2-C25 |
- **cited:**
  - cid: W2-C24
    claim: Whisper-LM says the minimal-to-negative gains of large models on Spanish OOD datasets (FLEURS, MLS) could be indicative of limitations of LM
      parameters optimized on Tiny models that may not scale correctly to larger architectures.
    quote: for example, when tested on spanish ood datasets like fleurs and mls, the large, large-v2, and large-v3 models often show minimal to negative
      improvements. this could be indicative of the limitations of the current lm parameters used, which were optimized based on the tiny models and may not
      scale correctly across larger model architectures.
    tier: PRIMARY
    contested: False
    source: Whisper-LM: Improving ASR Models with Language Models for Low-Resource Languages
  - cid: W2-C25
    claim: Whisper-LM ran its parameter optimization over 100 trials and notes that too many trials may overfit the dataset, performing worse on new datasets.
    quote: the optimization was conducted in over 100 trials, systematically exploring the parameter space. the number of trials is essential: making too few
      trials will not improve the results, and too many trials may lead to overfitting to the dataset, performing worse in new datasets, and not generalizing
      correctly.
    tier: PRIMARY
    contested: False
    source: Whisper-LM: Improving ASR Models with Language Models for Low-Resource Languages

### id: 6b6a454f8b54#8837a527bf

- **section:** 5.6 Counter-evidence
- **sentence:** | Failure | Evidence | cids |
- | Beam path | Beam search worse than greedy in dictatr; hotword runaway at score ≥ 5 | L1-C07, L1-C25 |
- **cited:**
  - cid: L1-C07
    claim: In dictatr's experiments, modified beam search on decode windows scored 12.06% WER against 10.28% for greedy decoding with the same window options.
    quote: `pv-beam`: modified beam search on windows, 12.06% against 10.28% greedy in `pc-3,20,0.6,1.0`.
    tier: PRIMARY
    contested: False
    source: dictatr experiments/README.md at f813a3c
  - cid: L1-C25
    claim: At hotword scores 5 and 8, sherpa-onnx modified beam search emitted hundreds of repeated hotword tokens on all probed files, including one whose
      reference lacks the word.
    quote: At hotword score 5 and 8, modified beam search emitted hundreds of repeated Schengen tokens on all three files, including fleurs-0000.wav, whose
      reference does not contain Schengen (511 and 1197 tokens against 41).
    tier: PRIMARY
    contested: False
    source: L1 local probes: installed model files and shipped sherpa-onnx decoder classes (_local/probes.md)

### id: 86c51cfb143c#8231f2961c

- **section:** 5.7 What this means for dictatr
- **sentence:** - **Do not ship LM fusion via `LmConfig` on the beam path now.** It requires modified beam search, which already raised WER 10.28% → 12.06%
  [L1-C07], and wants an RNN LM in ONNX [W2-C15, W2-C17].
- **cited:**
  - cid: L1-C07
    claim: In dictatr's experiments, modified beam search on decode windows scored 12.06% WER against 10.28% for greedy decoding with the same window options.
    quote: `pv-beam`: modified beam search on windows, 12.06% against 10.28% greedy in `pc-3,20,0.6,1.0`.
    tier: PRIMARY
    contested: False
    source: dictatr experiments/README.md at f813a3c
  - cid: W2-C15
    claim: In sherpa-onnx v1.13.8, the offline LM config's model field is a path to an ONNX model.
    quote: struct offlinelmconfig { // path to the onnx model std::string model;
    tier: PRIMARY
    contested: False
    source: sherpa-onnx v1.13.8 offline-lm-config.h
  - cid: W2-C17
    claim: The sherpa-onnx v1.13.8 offline example documents the --lm option as a path to an RNN LM model.
    quote: "--lm", metavar="file", type=str, default="", help="path to rnn lm model"
    tier: PRIMARY
    contested: False
    source: sherpa-onnx v1.13.8 python-api-examples/offline-decode-files.py

### id: 59489bbeed68#7ece1cd63d

- **section:** 5.7 What this means for dictatr
- **sentence:** Revisit only if a beam config first matches greedy on asrlab (our recommendation) [L1-C07, L1-C16].
- **cited:**
  - cid: L1-C07
    claim: In dictatr's experiments, modified beam search on decode windows scored 12.06% WER against 10.28% for greedy decoding with the same window options.
    quote: `pv-beam`: modified beam search on windows, 12.06% against 10.28% greedy in `pc-3,20,0.6,1.0`.
    tier: PRIMARY
    contested: False
    source: dictatr experiments/README.md at f813a3c
  - cid: L1-C16
    claim: sherpa-onnx 1.13.8's Go offline LM config takes a model path and an LM score scale.
    quote: Model string // Path to the model Scale float32 // scale for LM score
    tier: PRIMARY
    contested: False
    source: sherpa-onnx Go bindings v1.13.8 (sherpa_onnx.go, Linux module)

### id: 8c73aad9bc99#54f6cc3396

- **section:** 5.7 What this means for dictatr
- **sentence:** NGPU-LM saw no beam gain without LM [W2-C06]; blank dominance drives deletions [W2-C04].
- **cited:**
  - cid: W2-C06
    claim: In NGPU-LM experiments, beam search without an LM gave no significant accuracy improvement over greedy while being about 11x slower.
    quote: Notably, beam search without an LM fails to provide a significant accuracy improvement while causing a substantial 11x performance degradation.
    tier: PRIMARY
    contested: False
    source: NGPU-LM: GPU-Accelerated N-Gram Language Model for Context-Biasing in Greedy ASR Decoding
  - cid: W2-C04
    claim: Directly adding LM scores to transducer scores increased the deletion rate because the blank symbol, which the LM does not score, dominates.
    quote: In initial experiments, we found that directly combining transducer and language model scores led to an increased deletion rate. This issue arises
      due to the dominance of the blank symbol (which is not scored by LM), negatively impacting performance.
    tier: PRIMARY
    contested: False
    source: NGPU-LM: GPU-Accelerated N-Gram Language Model for Context-Biasing in Greedy ASR Decoding

### id: a9427167247a#ecd2262a43

- **section:** 5.7 What this means for dictatr
- **sentence:** Cost: a day of runs; low risk (our recommendation) [L1-C07, L1-C15].
- **cited:**
  - cid: L1-C07
    claim: In dictatr's experiments, modified beam search on decode windows scored 12.06% WER against 10.28% for greedy decoding with the same window options.
    quote: `pv-beam`: modified beam search on windows, 12.06% against 10.28% greedy in `pc-3,20,0.6,1.0`.
    tier: PRIMARY
    contested: False
    source: dictatr experiments/README.md at f813a3c
  - cid: L1-C15
    claim: sherpa-onnx 1.13.8's Go offline recognizer config offers greedy_search or modified_beam_search decoding plus hotwords file and score, blank penalty,
      rule FSTs/FARs and a homophone replacer.
    quote: // Valid decoding method: greedy_search, modified_beam_search DecodingMethod string // Used only when DecodingMethod is modified_beam_search.
      MaxActivePaths int HotwordsFile string HotwordsScore float32 BlankPenalty float32 RuleFsts string RuleFars string Hr HomophoneReplacerConfig
    tier: PRIMARY
    contested: False
    source: sherpa-onnx Go bindings v1.13.8 (sherpa_onnx.go, Linux module)

### id: 0d5ebe4e5047#280ca67e42

- **section:** 5.7 What this means for dictatr
- **sentence:** - **Prototype CPU greedy fusion only behind a latency gate.** Implement two-stage blank/non-blank greedy fusion [W2-C05] in a custom decode loop
  with a small token n-gram.
- **cited:**
  - cid: W2-C05
    claim: NGPU-LM addresses the performance loss caused by blank-symbol dominance with two-stage token selection that keeps blank and non-blank predictions
      separate at each decoding step.
    quote: this issue arises due to the dominance of the blank symbol (which is not scored by lm), negatively impacting performance. to address this, we
      introduce a two-stage token selection algorithm that maintains a distinction between blank and non-blank predictions at each decoding step.
    tier: PRIMARY
    contested: False
    source: NGPU-LM: GPU-Accelerated N-Gram Language Model for Context-Biasing in Greedy ASR Decoding

### id: 8fc81ba20b26#b017dbc068

- **section:** 5.7 What this means for dictatr
- **sentence:** Risk is high: the authors call CPU full-vocabulary scoring impractical (contested) [W2-C08].
- **cited:**
  - cid: W2-C08
    claim: According to the NGPU-LM authors, using an LM in greedy mode requires full-vocabulary scoring at each step, which would be impractically slow with
      conventional LM implementations due to CPU-bound sequential queries but is efficient with NGPU-LM.
    quote: to enable the use of lm in greedy mode, we need to use full vocabulary scoring, first adding language model weight to the expanded hypotheses in each
      step and then applying greedy selection. such approach would be impractically slow with conventional lm implementations due to cpu-bound sequential
      queries but is efficient with ngpu-lm.
    tier: PRIMARY
    contested: True
    source: NGPU-LM: GPU-Accelerated N-Gram Language Model for Context-Biasing in Greedy ASR Decoding

### id: 7b97c8e36d4f#f259c6b047

- **section:** 5.7 What this means for dictatr
- **sentence:** Note Unified is RNN-T, not TDT [L1-C26] (our recommendation).
- **cited:**
  - cid: L1-C26
    claim: The installed Parakeet Unified export is an RNN-T model (EncDecRNNTBPEModel) whose joiner outputs 1025 classes (1024 tokens plus blank) with no
      duration outputs, so it is not a TDT model.
    quote: The installed Parakeet Unified export is an RNN-T model (encoder metadata model_type EncDecRNNTBPEModel) whose joiner outputs 1025 classes, the
      1024-token vocabulary plus blank, with no duration outputs, so it is not a TDT model.
    tier: PRIMARY
    contested: False
    source: L1 local probes: installed model files and shipped sherpa-onnx decoder classes (_local/probes.md)

### id: efc6e2156667#3b3754cb36

- **section:** 5.7 What this means for dictatr
- **sentence:** - **Build a personal LM from user text, start with a keyword list.** A 200-keyword LM worked for boosting [W2-C09]; text-only personalization
  helped per user [W2-C21].
- **cited:**
  - cid: W2-C09
    claim: In the NGPU-LM paper, an LM built on a list of 200 target keywords showed the effectiveness of the proposed method for keyword boosting, with the
      best result for the LSTM RNN-T.
    quote: The language model for this set was built on the list of target keywords consisting of 200 elements. The obtained results showed the effectiveness of
      the proposed method in the conditions of keyword boosting with the best result for the RNN-TLSTM model.
    tier: PRIMARY
    contested: False
    source: NGPU-LM: GPU-Accelerated N-Gram Language Model for Context-Biasing in Greedy ASR Decoding
  - cid: W2-C21
    claim: On UserLibri, where LibriSpeech pairs are grouped into 55 test-clean and 52 test-other users, the authors lowered average per-user WER across both
      sets in streaming and non-streaming models, including a 2.5 improvement for test-other users when streaming.
    quote: librispeech audio-transcript pairs are grouped into 55 users from the test-clean dataset and 52 users from test-other. we are able to lower the
      average word error rate per user across both sets in streaming and nonstreaming models, including an improvement of 2.5 for the harder set of test-other
      users when streaming.
    tier: PRIMARY
    contested: False
    source: UserLibri: A Dataset for ASR Personalization Using Only Text

### id: da5003e28d98#274b953516

- **section:** 5.7 What this means for dictatr
- **sentence:** Source it from custom words and polish-accepted edits [L1-C12, L1-C13].
- **cited:**
  - cid: L1-C12
    claim: dictatr's ApplyCustomWords replaces whole-word, case-insensitive mishearings.
    quote: ApplyCustomWords replaces whole-word, case-insensitive mishearings.
    tier: PRIMARY
    contested: False
    source: dictatr internal/text/cleanup.go at f813a3c
  - cid: L1-C13
    claim: dictatr's optional LLM polish output is shipped only when a guard judges it a plausible copy-edit.
    quote: PolishGuard ships polished only when it is a plausible copy-edit of
    tier: PRIMARY
    contested: False
    source: dictatr internal/text/polish.go at f813a3c

### id: 75275755a258#678c559722

- **section:** 5.7 What this means for dictatr
- **sentence:** Evaluate on the 24 dictations plus a held-out personal set, reporting rare/OOV error counts (our recommendation) [L1-C02].
- **cited:**
  - cid: L1-C02
    claim: On the dictation set, rare/OOV reference words cause 34.9% of errors, near-homophone substitutions 17.0%, and homophones 1.9%.
    quote: On the dictation set, of 106 errors: rare/OOV 37 (34.9%), function/filler 19 (17.9%), near-homophone 18 (17.0%), other substitution 14 (13.2%), other
      insertion 10 (9.4%), other deletion 6 (5.7%), homophone 2 (1.9%).
    tier: PRIMARY
    contested: False
    source: L1 error census of the shipped recognizer (_local/census.md, generated by _local/census.py)

### id: 7308196d9363#33d3b865fd

- **section:** 5.7 What this means for dictatr
- **sentence:** - **Use log-probabilities as a cheap confidence gate.** Flag low-probability tokens to decide when to invoke polish or a lexicon match [L1-C20,
  L1-C21].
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

### id: 9a5f3bc58cb9#96469ba537

- **section:** 5.7 What this means for dictatr
- **sentence:** Measure precision of flagged tokens against census errors (our recommendation) [L1-C01].
- **cited:**
  - cid: L1-C01
    claim: On the 24 read dictations, the production stream makes 106 errors over 2,152 reference words (4.93% WER): 76 substitutions, 17 deletions and 13
      insertions.
    quote: dictation, production stream (24 read dictations, levelled) source: experiments/results/gpu/stream0-dict-sherpa-unified-norm.jsonl.gz. 24 items, 2152
      reference words, 106 errors, wer 4.93% (substitutions 76, deletions 17, insertions 13).
    tier: PRIMARY
    contested: False
    source: L1 error census of the shipped recognizer (_local/census.md, generated by _local/census.py)

### id: e02ffcbaa397#e388676333

- **section:** 5.7 What this means for dictatr
- **sentence:** - **Tune any LM weight on one set and test on another.** Report FLEURS and AMI separately, since gains can turn negative out of domain (our
  recommendation) [W2-C23, W2-C25].
- **cited:**
  - cid: W2-C23
    claim: In Whisper-LM, the Large, Large-V2 and Large-V3 models often showed minimal to negative improvements on the Spanish out-of-distribution datasets
      FLEURS and MLS.
    quote: For example, when tested on Spanish OOD datasets like FLEURS and MLS, the Large, Large-V2, and Large-V3 models often show minimal to negative
      improvements.
    tier: PRIMARY
    contested: True
    source: Whisper-LM: Improving ASR Models with Language Models for Low-Resource Languages
  - cid: W2-C25
    claim: Whisper-LM ran its parameter optimization over 100 trials and notes that too many trials may overfit the dataset, performing worse on new datasets.
    quote: the optimization was conducted in over 100 trials, systematically exploring the parameter space. the number of trials is essential: making too few
      trials will not improve the results, and too many trials may lead to overfitting to the dataset, performing worse in new datasets, and not generalizing
      correctly.
    tier: PRIMARY
    contested: False
    source: Whisper-LM: Improving ASR Models with Language Models for Low-Resource Languages

### id: effcc9dd3931#c3a3171f58

- **section:** 5.7 What this means for dictatr
- **sentence:** - **Keep hotword scores ≤ 3 and BPE-encoded if tried at all**, with a no-hotword file in the test set (our recommendation) [L1-C22, L1-C25].
- **cited:**
  - cid: L1-C22
    claim: For the installed Parakeet model, hotwords written as plain words failed to encode and were skipped, while the same word written as BPE pieces
      encoded without error.
    quote: Hotwords written as plain words (Schengen, Shenzhen) failed to encode for the installed model and were skipped; the same word written as BPE pieces
      encoded without error.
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

### id: e5508e1896d4#96469ba537

- **section:** 6.1 What a correction pass would be fixing
- **sentence:** The shipped stream makes 106 errors over 2,152 words on the 24 read dictations (4.93% WER) [L1-C01].
- **cited:**
  - cid: L1-C01
    claim: On the 24 read dictations, the production stream makes 106 errors over 2,152 reference words (4.93% WER): 76 substitutions, 17 deletions and 13
      insertions.
    quote: dictation, production stream (24 read dictations, levelled) source: experiments/results/gpu/stream0-dict-sherpa-unified-norm.jsonl.gz. 24 items, 2152
      reference words, 106 errors, wer 4.93% (substitutions 76, deletions 17, insertions 13).
    tier: PRIMARY
    contested: False
    source: L1 error census of the shipped recognizer (_local/census.md, generated by _local/census.py)

### id: 11c2515e7791#678c559722

- **section:** 6.1 What a correction pass would be fixing
- **sentence:** Rare/OOV words cause 34.9% of them, near-homophones 17.0% and exact homophones 1.9% [L1-C02].
- **cited:**
  - cid: L1-C02
    claim: On the dictation set, rare/OOV reference words cause 34.9% of errors, near-homophone substitutions 17.0%, and homophones 1.9%.
    quote: On the dictation set, of 106 errors: rare/OOV 37 (34.9%), function/filler 19 (17.9%), near-homophone 18 (17.0%), other substitution 14 (13.2%), other
      insertion 10 (9.4%), other deletion 6 (5.7%), homophone 2 (1.9%).
    tier: PRIMARY
    contested: False
    source: L1 error census of the shipped recognizer (_local/census.md, generated by _local/census.py)

### id: 16807c582fe0#7c06488239

- **section:** 6.1 What a correction pass would be fixing
- **sentence:** FLEURS has a similar mix: 31.5% rare/OOV, 16.2% near-homophone, 4.4% homophone [L1-C03].
- **cited:**
  - cid: L1-C03
    claim: On FLEURS read sentences, rare or out-of-CMUdict words cause 31.5% of errors, near-homophones 16.2% and exact homophones 4.4%.
    quote: On FLEURS, of 591 errors: rare/OOV 186 (31.5%), function/filler 120 (20.3%), near-homophone 96 (16.2%), other substitution 81 (13.7%), other deletion
      44 (7.4%), other insertion 38 (6.4%), homophone 26 (4.4%).
    tier: PRIMARY
    contested: False
    source: L1 error census of the shipped recognizer (_local/census.md, generated by _local/census.py)

### id: b293033b8e5f#40e3f0a701

- **section:** 6.1 What a correction pass would be fixing
- **sentence:** Rare words with no acoustic evidence are where hallucination risk is highest (inferred) [L1-C02, W5-C13].
- **cited:**
  - cid: L1-C02
    claim: On the dictation set, rare/OOV reference words cause 34.9% of errors, near-homophone substitutions 17.0%, and homophones 1.9%.
    quote: On the dictation set, of 106 errors: rare/OOV 37 (34.9%), function/filler 19 (17.9%), near-homophone 18 (17.0%), other substitution 14 (13.2%), other
      insertion 10 (9.4%), other deletion 6 (5.7%), homophone 2 (1.9%).
    tier: PRIMARY
    contested: False
    source: L1 error census of the shipped recognizer (_local/census.md, generated by _local/census.py)
  - cid: W5-C13
    claim: Prompted LLM correctors had 3-12% hallucinated words, whereas the specialized ECLM had none.
    quote: More critically, all LLMs exhibit high hallucination rates (3–12%), whereas our ECLM produces zero hallucinations.
    tier: PRIMARY
    contested: False
    source: Revisiting ASR Error Correction with Specialized Models (Gu et al., Apple)

### id: 131d00d49609#ebf2c762dd

- **section:** 6.1 What a correction pass would be fixing
- **sentence:** dictatr already has three text-side hooks: whole-word custom-word replacement [L1-C12], an optional LLM polish whose prompt carries the primary
  transcript, an optional independent ASR hypothesis and preferred spellings [L1-C14], and a guard that ships the polish only if it looks like a plausible
  copy-edit [L1-C13].
- **cited:**
  - cid: L1-C12
    claim: dictatr's ApplyCustomWords replaces whole-word, case-insensitive mishearings.
    quote: ApplyCustomWords replaces whole-word, case-insensitive mishearings.
    tier: PRIMARY
    contested: False
    source: dictatr internal/text/cleanup.go at f813a3c
  - cid: L1-C14
    claim: dictatr's polish prompt contains the primary transcript, an optional independent ASR hypothesis and the user's preferred spellings.
    quote: polishprompt returns messages containing the primary transcript, an optional // independent asr hypothesis and the user's preferred spellings.
    tier: PRIMARY
    contested: False
    source: dictatr internal/text/polish.go at f813a3c
  - cid: L1-C13
    claim: dictatr's optional LLM polish output is shipped only when a guard judges it a plausible copy-edit.
    quote: PolishGuard ships polished only when it is a plausible copy-edit of
    tier: PRIMARY
    contested: False
    source: dictatr internal/text/polish.go at f813a3c

