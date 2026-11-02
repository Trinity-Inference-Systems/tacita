# Entailment batch tiebreak-r1-000: claims mode, rubric v4
This view has 367 lines and 33 items. The file reader shows at most 300 lines per call: read every line, paging with ranges such as `:301-600`, before writing
verdicts.


## Rubric

CLAIM MODE. For each item, decide whether the QUOTE, read on its own, supports the CLAIM exactly as worded.
- supported: everything the claim asserts (subject, direction, numbers, scope, conditions, hedges) is stated in or directly entailed by the quote.
- partial: the quote supports the core, but the claim adds or strengthens something the quote does not state. Examples: a number; wider scope (all models vs the
one studied); causality; certainty (a dropped "may" or "suggests"); a condition.
- not_supported: the quote does not establish the claim (different topic, or the claim's key point is absent).
- contradicted: the quote says the opposite of the claim.
Judge only from the quote; never use outside knowledge. If unsure between two labels, choose the stricter one (later in the list).
reason: one sentence naming the exact word, number or scope at issue. It is required for every label except supported.
Source attribution: the claim may name the source it comes from (paper, authors, organization, system, benchmark, dataset, version label) even if the quote does
not; the ledger records the source separately. Everything else the claim asserts must be in the quote.

Labels, least to most severe: supported, partial, not_supported, contradicted
Write one JSON row per item to verdicts/<JUDGE>/tiebreak-r1-000.jsonl, with the label under the key "verdict": {"id": "<item id>", "verdict": "<label>",
"reason": "<one sentence>"} plus any fields the rubric adds.

## Items

### id: W1-C21#4503c1f0d2

- **cid:** W1-C21
- **claim:** Prefix-gated shallow-fusion biasing uses context prefixes to raise precision and avoid over-biasing, but does not generalize to open-domain use
  where such prefixes are absent.
- **quote:** the shallow fusion-based solutions [14, 2, 15] rely on strong context prefixes (e.g., call, play, message) to increase precision and avoid
  overbiasing. while effective for the targeted tasks, this method does not generalize well to open-domain use cases where such prefixes are not available.
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W10-C04#ab09ea1095

- **cid:** W10-C04
- **claim:** On 72 recordings, the Parakeet-derived model's GGUF on parakeet.cpp and its ONNX export on onnxruntime produced word-for-word identical text on 55,
  and where they differed the teacher model (Parakeet TDT v3) agreed with each about equally often.
- **quote:** On 72 of my recordings, the GGUF and the ONNX export of the model on onnxruntime gave the same text word for word on 55. Where they differed,
  Parakeet TDT v3 (the model it was distilled from) agreed with each about equally often.
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W10-C05#b99f631037

- **cid:** W10-C05
- **claim:** With parakeet.cpp on Vulkan, the first start after a new app build or GPU driver takes about 14 s while the driver compiles and caches shaders, and
  a warm-up at load (1, 30 and 60 s of silence) moves that wait out of the first dictations.
- **quote:** The first start after a new Sayso build or GPU driver takes about 14 s. During that time the driver compiles the shaders, which it then caches. A
  warm-up at load (1, 30 and 60 s of silence) moves that wait out of the first dictations.
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W10-C26#1ce51cad0c

- **cid:** W10-C26
- **claim:** In a sherpa-onnx issue, raising num-threads from 2 to 10 left the CoreML provider at RTF 0.457 while the CPU provider reached RTF 0.372.
- **quote:** after setting from --num-threads=2 to --num-threads=10, the results as follows: **coreml** * RTF = 0.457 **cpu** * RTF = 0.372
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W10-C32#24b46b2b8c

- **cid:** W10-C32
- **claim:** whisper-xdna found that overlapping host work with NPU work gained 1.4% instead of the predicted 25%, because both pull from the same LPDDR5x
  memory.
- **quote:** Overlapping host work with device work — 1.4%, not the 25% predicted. Both sides pull from the same LPDDR5x: the GEMM streams weights while numpy
  streams activations.
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W11-C05#dcc7aeef4f

- **cid:** W11-C05
- **claim:** WordFlow found the Parakeet v3 int8 accuracy loss comes from the int8 encoder: an fp32 encoder with the int8 decoder is fine, while an int8 encoder
  with the fp32 decoder is not.
- **quote:** The cause is the int8 **encoder**. An fp32 encoder with the int8 decoder is fine; an int8 encoder with the fp32 decoder is not.
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W11-C19#26f80ccbc6

- **cid:** W11-C19
- **claim:** sherpa-onnx's NeMo TDT greedy decoder (master) hard-codes the maximum tokens emitted per frame to 5.
- **quote:** int32_t max_tokens_per_frame = 5;
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W11-C20#8cbee2eb6b

- **cid:** W11-C20
- **claim:** sherpa-onnx's NeMo transducer greedy decoder implements blank penalty by subtracting the penalty from the blank logit.
- **quote:** p_logit[blank_id] -= blank_penalty;
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W11-C24#6a3bc12f51

- **cid:** W11-C24
- **claim:** In the same sweep, blank_penalty 1.0 raised CER to 20.9% and 6.5% (from 20.7% and 5.6% at 0) as insertions rose from 14 to 49 and from 29 to 56.
- **quote:** | blank penalty | 회의 1 CER · 대체·삭제·삽입 | 회의 2 CER · 대체·삭제·삽입 | |---|---|---| | 0 | 20.7% · 94·89·14 | 5.6% · 65·43·29 | | 0.25 | 19.6% · 107·60·19 |
  5.5% · 66·34·34 | | **0.5** | 19.8% · 111·47·30 | 5.7% · 74·23·41 | | 0.75 | 19.9% · 114·56·19 | 5.8% · 77·22·42 | | 1.0 | 20.9% · 93·57·49 | 6.5% · 79·24·56
  |
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W11-C28#be5b4e2717

- **cid:** W11-C28
- **claim:** Across nearly all Whisper quantization configurations tested, quantized models lost more accuracy on LibriSpeech test-other than on test-clean.
- **quote:** Across nearly all configurations, quantized models suffered larger accuracy drops on test-other than on test-clean, indicating reduced robustness
  under the more challenging conditions represented by the test-other split.
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W11-C30#fd3ee9f19f

- **cid:** W11-C30
- **claim:** The Whisper study's CPU recommendation is dynamic int8 for the best speed-accuracy trade-off, with HQQ dynamic int4 for stronger compression when
  memory is the tighter constraint.
- **quote:** On CPUs, PyTorch dynamic int8 offers the best speed–accuracy trade-off, while HQQ dynamic int4 offers stronger compression when memory is the
  tighter constraint.
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W12-C09#30b44a55de

- **cid:** W12-C09
- **claim:** Personalized fine-tuned models achieved 62% and 35% relative WER improvement on the two non-standard speech groups studied, and 71% of the
  improvement came from only 5 minutes of training data.
- **quote:** We train personalized models that achieve 62% and 35% relative WER improvement on these two groups, bringing the absolute WER for ALS speakers, on
  a test set of message bank phrases, down to 10% for mild dysarthria and 20% for more serious dysarthria. We show that 71% of the improvement comes from only 5
  minutes of training data.
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W12-C10#c29eb3aa01

- **cid:** W12-C10
- **claim:** Fine-tuning a particular subset of layers often gave better personalization results than fine-tuning the entire model.
- **quote:** Finetuning a particular subset of layers (with many fewer parameters) often gives better results than finetuning the entire model.
- **tier:** PRIMARY
- **contested:** True
- **_rubric_version:** 4

### id: W12-C16#4e5a37a05a

- **cid:** W12-C16
- **claim:** In the large-pretrained-model experiment, text-only finetuning reached 15.0% WER, a 36.2% relative improvement.
- **quote:** With text-only finetuning the system is able to achieve 15.0% WER (36.2% relative improvement)
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W12-C24#4c0cebd3e7

- **cid:** W12-C24
- **claim:** When quantizing, the sherpa-onnx Parakeet-TDT export script uses the QUInt8 weight type for the encoder and QInt8 for the other components (decoder
  and joiner).
- **quote:** weight_type=QuantType.QUInt8 if m == "encoder" else QuantType.QInt8,
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W12-C26#6215acd39d

- **cid:** W12-C26
- **claim:** Internal LM adaptation (ILMA) of 30K-hour transformer transducers with text-only data achieved up to 34.9% relative WER reduction from the
  unadapted baseline.
- **quote:** Experimented with 30K-hour trained transformer transducer models, ILMA achieves up to 34.9% relative word error rate reduction from the unadapted
  baseline.
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W12-C34#811621994d

- **cid:** W12-C34
- **claim:** Quantizing and dequantizing weights between personalization rounds erased the gains: the personalized model showed no improvement over baseline and
  weights changed only 0.2% on average.
- **quote:** However, with quantization, the personalized model achieves no improvement over the baseline. The average relative weight change between the
  initial and personalized models was only 0.2% (compared to 5.6% for the case without quantization).
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W12-C36#11912017ff

- **cid:** W12-C36
- **claim:** Always accepting the personalized model made 16.3% of 110 speaker models worse after supervised learning and all of them worse after
  semi-supervised learning.
- **quote:** accepting the personalized model caused 16.3% of the 110 speaker models to get worse after supervised learning and all of them to get worse after
  semi-supervised learning.
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W13-C12#3ef24aa33d

- **cid:** W13-C12
- **claim:** Hex's macOS coordinator blocks on its 200 ms post-release tail, so transcription and submission follow the key release by up to 200 ms (300 ms if
  the stream stalls).
- **quote:** The macOS coordinator blocks on the tail, so HUD Transcribing and submission follow the release by up to 200 ms (300 ms on a stalled stream).
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W13-C22#0c1fa60706

- **cid:** W13-C22
- **claim:** A TypeWhisper user reported that dictionary corrections ran after LLM post-processing, so the LLM often rewrote misrecognitions into forms the
  exact-match correction no longer recognized.
- **quote:** Dictionary corrections run after LLM post-processing, so when a workflow is active the model sees the raw misrecognition first and often rewrites
  it into a form the exact-match correction no longer recognizes.
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W14-C16#af51145c3b

- **cid:** W14-C16
- **claim:** Deepgram find-and-replace operates on recognized words: replacing one word with three divides the original word's time span roughly evenly among
  the new words.
- **quote:** the replacement words have different `end` values than the original word `kpis`. This is because we replaced one word with three words, so the
  total time was divided roughly evenly between the words.
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W15-C07#974fea5127

- **cid:** W15-C07
- **claim:** Windows 'Fluid dictation' on Copilot+ PCs uses on-device small language models to correct grammar, punctuation and filler words during voice
  typing.
- **quote:** It automatically corrects grammar, punctuation, and filler words as you speak, reducing the need for manual editing. This experience is powered by
  on-device small language models (SLMs) to ensure fast and private processing.
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W17-C11#4e13479938

- **cid:** W17-C11
- **claim:** Chiu et al. note that fixed-length segmentation can cut through the middle of a word so that neither segment can recover it.
- **quote:** a segment boundary may cut through the middle of a word, making it impossible to recover the original word from either of the segments
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W17-C12#1f2293feb5

- **cid:** W17-C12
- **claim:** WhisperX caps segment length by cutting long speech segments at the point of minimum voice-activation score (min-cut).
- **quote:** This is achieved by cutting longer speech segments at the point of minimum voice activation score (min-cut).
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W17-C24#4daa654e7a

- **cid:** W17-C24
- **claim:** WhisperX found that batched sliding-window inference without VAD significantly degrades Whisper's WER through boundary effects, even with Hugging
  Face's heuristic overlapped chunking.
- **quote:** Batch inference without VAD, using a sliding window, significantly degrades WER due to boundary effects, even with heuristic overlapped chunking as
  in huggingface
- **tier:** PRIMARY
- **contested:** True
- **_rubric_version:** 4

### id: W17-C27#04cf0f9a17

- **cid:** W17-C27
- **claim:** In AssemblyAI's Conformer-1 ablation, using VAD to strip silences before decoding had no effect on accuracy.
- **quote:** First, we show that using voice activity detector (VAD) to strip out silences prior to decoding has no effect on accuracy, which indicates that the
  model already does well in the presence of silences (i.e. does not produce hallucinations).
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W4-C15#05df9e1a11

- **cid:** W4-C15
- **claim:** Van Gysel et al.'s voice-search correction system, whose rescorer combines ASR recognition with phonetic alternatives, improved WER by 4.4% to 7.6%
  relative on popular-movie-title benchmarks over a series of competitive baselines.
- **quote:** (b) a rescorer component that combines the asr model recognition and the phonetic alternatives, and select a final system output. we find that our
  approach improves word error rate between 4.4 and 7.6% relative on benchmarks of popular movie titles over a series of compet- itive baselines.
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W4-C16#b681a8120e

- **cid:** W4-C16
- **claim:** Manually tested on a subset of 500 surveys with verification data, the transcript-correction algorithm resolved 60.3% of the errors of interest
  (95% CI [.469, .738]).
- **quote:** We manually tested the app on a subset of 500 surveys for which we had verification data. Among these transcripts, the algorithm successfully
  resolved 60.3% of the errors of interest (95% CI [.469, .738]).
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W4-C23#48bf3f4d46

- **cid:** W4-C23
- **claim:** ELECTRA's discriminator is pretrained to predict, for every input token, whether it was replaced by a plausible generator sample.
- **quote:** instead of masking the input, our approach corrupts it by replacing some tokens with plausible alternatives sampled from a small generator network.
  then, instead of training a model that predicts the original identities of the corrupted tokens, we train a discriminative model that predicts whether each
  token in the corrupted input was replaced by a generator sample or not.
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W5-C06#ccb089da42

- **cid:** W5-C06
- **claim:** Zero-shot GPT-4 correction averaged 25.2% relative WER reduction on Transducer outputs but only 2.6% on Whisper outputs across the three test sets,
  which the authors attribute to the nature of the N-best lists.
- **quote:** the ineffectiveness of zero-shot methods on ted-lium3 decoded by whisper will be discussed in section vi-c). specifically, gpt-4 achieves an
  average werr of 25.2% on the three test sets for transducer outputs, while only an average of 2.6% werr is achieved on the three sets for whisper outputs.
  this is likely due to the nature of the n-best lists
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W9-C11#a52be27567

- **cid:** W9-C11
- **claim:** In the rnnoise-rs int8 kernel, the AVX-512 VNNI path measured slower than the AVX2 path on Zen 4.
- **quote:** x86-64: tier v4 (VNNI) measures slower than tier v3 (AVX2) on Zen 4
- **tier:** PRIMARY
- **contested:** True
- **_rubric_version:** 4

### id: W9-C17#f325a4f818

- **cid:** W9-C17
- **claim:** Cache-aware streaming models were significantly faster than buffered streaming, and the gap grows with larger buffers or smaller chunks.
- **quote:** It makes the cache-aware streaming models significantly faster than buffered streaming models. This speed gap can be significantly higher with a
  larger buffer size or smaller chunk size.
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W9-C26#e060781266

- **cid:** W9-C26
- **claim:** On one Linux host with all three NeMo transducer session pools at seven threads, five-second audio took 662.35 ms with spinning and 107.17 ms
  without.
- **quote:** On one Linux host, a control holding all three pools at seven threads measured **662.35 ms with spinning and 107.17 ms without spinning** for
  five-second audio.
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

