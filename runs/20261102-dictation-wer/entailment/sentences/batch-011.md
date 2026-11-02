# Entailment batch batch-011: sentences mode, rubric v4
This view has 1042 lines and 50 items. The file reader shows at most 300 lines per call: read every line, paging with ranges such as `:301-600`, before writing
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
Write one JSON row per item to verdicts/<JUDGE>/batch-011.jsonl, with the label under the key "verdict": {"id": "<item id>", "verdict": "<label>", "reason":
"<one sentence>"} plus any fields the rubric adds.

## Items

### id: 67ea22c792c4#69dd6f4c5a

- **section:** 9.5 Quantization recipes and their accuracy cost
- **sentence:** Per-channel generally needs reduce-range on AVX2/AVX512 [W11-C08].
- **cited:**
  - cid: W11-C08
    claim: ONNX Runtime docs say per-channel quantization can improve accuracy for models with large weight ranges, and that on AVX2 and AVX512 machines
      reduce-range generally needs to be enabled with per-channel.
    quote: Per-channel quantization can improve the accuracy for models whose weight ranges are large. Try it if the accuracy loss is large. On AVX2 and AVX512
      machines, you will generally need to enable reduce-range as well if per-channel is enabled.
    tier: PRIMARY
    contested: False
    source: Quantize ONNX Models (ONNX Runtime docs)

### id: 5215a94fec09#9e588fb3bb

- **section:** 9.5 Quantization recipes and their accuracy cost
- **sentence:** Quantized Whisper lost more on test-other than test-clean [W11-C28].
- **cited:**
  - cid: W11-C28
    claim: Across nearly all Whisper quantization configurations tested, quantized models lost more accuracy on LibriSpeech test-other than on test-clean.
    quote: Across nearly all configurations, quantized models suffered larger accuracy drops on test-other than on test-clean, indicating reduced robustness
      under the more challenging conditions represented by the test-other split.
    tier: PRIMARY
    contested: False
    source: Quantizing Whisper: How Design Choices Affect ASR Performance

### id: e43cb0f590a5#8d7e8e41a3

- **section:** 9.5 Quantization recipes and their accuracy cost
- **sentence:** In a Conformer study, int8 matched fp32 while int4 PTQ roughly doubled WER [W11-C11, W11-C16].
- **cited:**
  - cid: W11-C11
    claim: In the 4-bit Conformer study, int8 models matched float32 on a model trained with large-scale data, while native int4 QAT still lost accuracy there
      even with weight-only quantization.
    quote: Although we can easily obtain int4 quantized model that has no performance regression in LibriSpeech, we still see performance drops when applying
      native int4 QAT to the model trained with large-scale data, even only with weight quantization. Results are shown in Table 2. Comparing to float32 models
      (*B0*), the int8 models (*E0* and *E1*) have similar results.
    tier: PRIMARY
    contested: False
    source: 4-bit Conformer with Native Quantization Aware Training for Speech Recognition
  - cid: W11-C16
    claim: In the 4-bit Conformer study's Voice Search table, int4 post-training quantization raised WER from 8.0/5.7 (float32) to 17.7/16.0, while int8 PTQ
      stayed at 7.9/5.8 and int4 QAT reached 8.5/6.2.
    quote: Exp Model 1st pass <u>Voice Search WER</u> 2nd pass Model size (MB) B0 float32 model 8.0 5.7 460 E0 int8 PTQ 7.9 5.8 115 E1 int8 QAT 7.9 5.8 115 E2
      int4 PTQ 17.7 16.0 61 E3 int4 QAT 8.5 6.2 61
    tier: PRIMARY
    contested: False
    source: 4-bit Conformer with Native Quantization Aware Training for Speech Recognition

### id: 5ef93a74e1ff#b52a28225b

- **section:** 9.6 Greedy decoder settings
- **sentence:** sherpa-onnx's NeMo greedy decoder hard-codes max_tokens_per_frame = 5 [W11-C19].
- **cited:**
  - cid: W11-C19
    claim: sherpa-onnx's NeMo greedy transducer decoder (master) sets max_tokens_per_frame to the literal value 5 in its decoding code.
    quote: std::array<int64t, 3 encodershape{1, numcols, 1}; int32t maxtokensperframe = 5; int32t tokensthisframe = 0; int32t skip = 0;
    tier: PRIMARY
    contested: False
    source: sherpa-onnx offline-transducer-greedy-search-nemo-decoder.cc (master)

### id: 67f21169e939#40e686842f

- **section:** 9.6 Greedy decoder settings
- **sentence:** Blank penalty is subtracted from the blank logit [W11-C20], and Go exposes it [L1-C15].
- **cited:**
  - cid: W11-C20
    claim: sherpa-onnx's NeMo transducer greedy decoder implements blank penalty by subtracting the penalty from the blank logit.
    quote: p_logit[blank_id] -= blank_penalty;
    tier: PRIMARY
    contested: False
    source: sherpa-onnx offline-transducer-greedy-search-nemo-decoder.cc (master)
  - cid: L1-C15
    claim: sherpa-onnx 1.13.8's Go offline recognizer config offers greedy_search or modified_beam_search decoding plus hotwords file and score, blank penalty,
      rule FSTs/FARs and a homophone replacer.
    quote: // Valid decoding method: greedy_search, modified_beam_search DecodingMethod string // Used only when DecodingMethod is modified_beam_search.
      MaxActivePaths int HotwordsFile string HotwordsScore float32 BlankPenalty float32 RuleFsts string RuleFars string Hr HomophoneReplacerConfig
    tier: PRIMARY
    contested: False
    source: sherpa-onnx Go bindings v1.13.8 (sherpa_onnx.go, Linux module)

### id: 4e200c966ea8#074c802710

- **section:** 9.6 Greedy decoder settings
- **sentence:** In one sweep (Korean meetings, CER), 0.5 cut deletions 89→47 and 43→23, with CER 20.7→19.8% and 5.6→5.7% [W11-C23]; 1.0 raised CER and
  insertions [W11-C24].
- **cited:**
  - cid: W11-C23
    claim: In the PR's blank penalty sweep, 0.5 cut deletions from 89 to 47 (meeting 1) and from 43 to 23 (meeting 2) versus 0, while CER moved from 20.7% to
      19.8% and from 5.6% to 5.7%.
    quote: | blank penalty | 회의 1 CER · 대체·삭제·삽입 | 회의 2 CER · 대체·삭제·삽입 | |---|---|---| | 0 | 20.7% · 94·89·14 | 5.6% · 65·43·29 | | 0.25 | 19.6% · 107·60·19 |
      5.5% · 66·34·34 | | **0.5** | 19.8% · 111·47·30 | 5.7% · 74·23·41 | | 0.75 | 19.9% · 114·56·19 | 5.8% · 77·22·42 | | 1.0 | 20.9% · 93·57·49 | 6.5% ·
      79·24·56 |
    tier: PRIMARY
    contested: False
    source: blank penalty 기본 0.5, 마이크 장치 확인·입력 이상 경고 (nineouting-stt PR #6)
  - cid: W11-C24
    claim: In the same sweep, blank_penalty 1.0 raised CER to 20.9% and 6.5% (from 20.7% and 5.6% at 0) as insertions rose from 14 to 49 and from 29 to 56.
    quote: | blank penalty | 회의 1 CER · 대체·삭제·삽입 | 회의 2 CER · 대체·삭제·삽입 | |---|---|---| | 0 | 20.7% · 94·89·14 | 5.6% · 65·43·29 | | 0.25 | 19.6% · 107·60·19 |
      5.5% · 66·34·34 | | **0.5** | 19.8% · 111·47·30 | 5.7% · 74·23·41 | | 0.75 | 19.9% · 114·56·19 | 5.8% · 77·22·42 | | 1.0 | 20.9% · 93·57·49 | 6.5% ·
      79·24·56 |
    tier: PRIMARY
    contested: False
    source: blank penalty 기본 0.5, 마이크 장치 확인·입력 이상 경고 (nineouting-stt PR #6)

### id: f38971786977#fa757732e2

- **section:** 9.6 Greedy decoder settings
- **sentence:** The TDT runaway-token bug (3032–3068 duration-0 tokens on near-silent clips) concerns TDT [W11-C22], which Unified is not [L1-C26].
- **cited:**
  - cid: W11-C22
    claim: In the reported reproduction, 13 segments of mostly 1–4 s noisy or near-silent audio ran to the 3072-token cap, each emitting 3032–3068 consecutive
      non-blank duration-0 tokens without leaving one encoder frame.
    quote: 13 segments, mostly 1–4 s of noisy or near-silent audio, ran to the 3072-token cap. In each of them the decoder emitted 3032–3068 consecutive
      non-blank tokens with duration 0, i.e. it never left one encoder frame.
    tier: PRIMARY
    contested: False
    source: Parakeet TDT greedy decoding ignores max_symbols_per_step: unbounded token repeats on one encoder frame (transformers #49388)
  - cid: L1-C26
    claim: The installed Parakeet Unified export is an RNN-T model (EncDecRNNTBPEModel) whose joiner outputs 1025 classes (1024 tokens plus blank) with no
      duration outputs, so it is not a TDT model.
    quote: The installed Parakeet Unified export is an RNN-T model (encoder metadata model_type EncDecRNNTBPEModel) whose joiner outputs 1025 classes, the
      1024-token vocabulary plus blank, with no duration outputs, so it is not a TDT model.
    tier: PRIMARY
    contested: False
    source: L1 local probes: installed model files and shipped sherpa-onnx decoder classes (_local/probes.md)

### id: a4a99076d36e#12887fc8fb

- **section:** 9.7 Other hardware: claims and counter-evidence
- **sentence:** | Option | For | Against | cids |
- | Vulkan / ggml (parakeet.cpp) | ~200 MB RAM, 392 ms for 58 s; whisper.cpp iGPU 3–4x RTF on 680M | NVIDIA-only test; 14 s first-start shader compile; CPU path
  12 s vs sherpa 1.7 s; 17 of 72 transcripts differ | W10-C01, W10-C02, W10-C03, W10-C05, W10-C28, W10-C04 |
- **cited:**
  - cid: W10-C01
    claim: The whisper.cpp 1.8.3 integrated-GPU merge request, as quoted by Phoronix, reports a 3-4x better realtime factor than CPU-only processing on a Ryzen
      7 6800H with Radeon 680M and on a Core Ultra 7 155H with Intel Arc graphics.
    quote: On AMD Ryzen 7 6800H with Radeon 680M integrated graphics and Intel Core Ultra 7 155H with Intel Arc Graphics, achieved 3-4x better realtime factor
      compared to CPU-only processing
    tier: PRIMARY
    contested: False
    source: Whisper.cpp 1.8.3 Delivers A "12x Performance Boost" With Integrated Graphics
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
  - cid: W10-C05
    claim: With parakeet.cpp on Vulkan, the first start after a new app build or GPU driver takes about 14 s while the driver compiles and caches shaders, and a
      warm-up at load (1, 30 and 60 s of silence) moves that wait out of the first dictations.
    quote: so without a vulkan gpu the engine should refuse such a model, not fall back to the cpu. - the first start after a new sayso build or gpu driver
      takes about 14 s. during that time the driver compiles the shaders, which it then caches. a warm-up at load (1, 30 and 60 s of silence) moves that wait
      out of the first dictations.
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
  - cid: W10-C04
    claim: On 72 recordings, the Parakeet-derived model's GGUF on parakeet.cpp and its ONNX export on onnxruntime produced word-for-word identical text on 55,
      and where they differed the teacher model (Parakeet TDT v3) agreed with each about equally often.
    quote: On 72 of my recordings, the GGUF and the ONNX export of the model on onnxruntime gave the same text word for word on 55. Where they differed,
      Parakeet TDT v3 (the model it was distilled from) agreed with each about equally often.
    tier: PRIMARY
    contested: False
    source: Linux: run Parakeet on the GPU through parakeet.cpp and Vulkan

### id: dff481547225#0f743a8e80

- **section:** 9.7 Other hardware: claims and counter-evidence
- **sentence:** | Option | For | Against | cids |
- | Ryzen AI NPU | Whisper Base RTF 0.35 vs 0.7 (contested); 2.08x at 0.25 core (contested); lower power | Linux starts at Strix Point; compile can take
  minutes; static shapes preferred; int8 drift 21/27 identical; silent CPU fallback; DPU timeouts | W10-C11, W10-C12, W10-C15, W10-C17, W10-C10, W10-C09,
  W10-C13, W10-C30, W10-C16, W10-C31 |
- **cited:**
  - cid: W10-C11
    claim: AMD reports Whisper Base at RTF 0.35 on the Ryzen AI NPU versus 0.7 on CPU, and Whisper Small at 1.2 versus 2.2, for 30 s audio.
    quote: Whisper Base  | NPU        | 0.35                       | | Whisper Base  | CPU        | 0.7                        | | Whisper Small | NPU        |
      1.2                        | | Whisper Small | CPU        | 2.2                        | Table 1: Whisper Model Performance on Ryzen AI NPU vs CPU for 30s
      audio
    tier: PRIMARY
    contested: True
    source: Unlocking On-Device ASR with Whisper on Ryzen AI NPUs
  - cid: W10-C12
    claim: AMD's Whisper NPU-versus-CPU figures were measured on a Ryzen AI 9 HX 370 with Radeon 890M.
    quote: Processor: AMD Ryzen™ AI 9 HX 370 (12 cores, max clock 2000 MHz) with Integrated Radeon™ 890M
    tier: PRIMARY
    contested: False
    source: Unlocking On-Device ASR with Whisper on Ryzen AI NPUs
  - cid: W10-C15
    claim: whisper-xdna reports that at full context it is 2.08x faster than the CPU build shipped on the same machine, using 0.25 of a core instead of 15.3.
    quote: At full context it is 2.08x faster than the CPU build shipped on the same machine, using 0.25 of a core instead of 15.3 — it both beats the clock and
      frees the cores.
    tier: PRIMARY
    contested: True
    source: whisper-xdna: Whisper encoder on the AMD XDNA1 NPU (Ryzen AI, Phoenix) under Linux
  - cid: W10-C17
    claim: AMD states that NPUs are purpose-built for AI workloads and consume significantly less power than CPUs or GPUs, which translates to better battery
      life and cooler, quieter devices.
    quote: NPUs are purpose-built for AI workloads and consume significantly less power than CPUs or GPUs. This translates to better battery life and cooler,
      quieter devices.
    tier: PRIMARY
    contested: False
    source: Unlocking On-Device ASR with Whisper on Ryzen AI NPUs
  - cid: W10-C10
    claim: AMD's Ryzen AI Software Linux documentation states that Linux NPU support starts with Strix Point among consumer APUs and with Ryzen AI Embedded P100
      among embedded APUs.
    quote: Linux support is available on newer consumer APUs, beginning with Strix Point, and on newer embedded APUs, beginning with Ryzen™ AI Embedded P100.
    tier: PRIMARY
    contested: False
    source: Linux Installation Instructions — Ryzen AI Software 1.9.0 documentation
  - cid: W10-C09
    claim: The Vitis AI EP compiles the model when the ONNX Runtime session starts, compilation must finish before the first inference, and it may take a few
      minutes; the compiled executable can be cached for later runs.
    quote: the model is compiled when the onnx runtime session is started, and compilation must complete prior to the first inference pass. the length of time
      required for compilation varies, but may take a few minutes to complete. once the model has been compiled, the model executable is cached and for
      subsequent inference runs, the cached executable model can optionally be used
    tier: PRIMARY
    contested: False
    source: Vitis AI Execution Provider | onnxruntime
  - cid: W10-C13
    claim: AMD states that the Ryzen AI NPU prefers static input shapes, because dynamic shapes are harder to optimize and can introduce latency.
    quote: For optimal performance, the NPU prefers static input shapes. Unlike dynamic shapes, which are harder to optimize and can introduce latency, static
      shapes allow the NPU to run faster and more efficiently.
    tier: PRIMARY
    contested: False
    source: Unlocking On-Device ASR with Whisper on Ryzen AI NPUs
  - cid: W10-C30
    claim: In whisper-xdna, int8 projection and MLP GEMMs with per-channel weights and per-token activations left 21 of 27 transcripts identical to the torch
      reference, versus 27 of 27 for the fp32 control on the same path.
    quote: configuration | transcripts identical to the torch reference | cosine | | ------------------------------------------------ |
      -------------------------------------------- | ------------- | | fp32 control (same path, no quantisation) | 27 / 27 | ~1.00000 | | int8, per-channel
      weights, per-token activations | 21 / 27 | 0.784 – 0.925 |
    tier: PRIMARY
    contested: False
    source: whisper-xdna: Whisper encoder on the AMD XDNA1 NPU (Ryzen AI, Phoenix) under Linux
  - cid: W10-C16
    claim: A Phoenix user advised using only VitisAIExecutionProvider and not including CPUExecutionProvider, and listed among the causes of the earlier
      failures including CPUExecutionProvider as fallback (silent CPU routing) and missing the xclbin path (PHX requires the 4x4.xclbin explicitly).
    quote: use only vitisaiexecutionprovider - do not include cpuexecutionprovider providers = ['vitisaiexecutionprovider'] what caused the earlier failures: 1.
      including cpuexecutionprovider as fallback causes silent cpu routing 2. missing the xclbin path - phx requires the 4x4.xclbin explicitly
    tier: PRIMARY
    contested: False
    source: Ryzen AI 1.7.0 clean install on Phoenix/Hawk Point still fails in quicktest, OGA, and Stable Diffusion with Vitis AI / runtime errors
  - cid: W10-C31
    claim: A RyzenAI-SW user reported that INT8 quantized CNN models compiled but hit a DPU timeout (ERT_CMD_STATE_ERROR), while FP32 models fell back silently
      to CPU with 0% NPU utilization.
    quote: INT8 quantized CNN models compile but hit DPU timeout (ERT_CMD_STATE_ERROR) - FP32 models fall back silently to CPU with 0% NPU utilization
    tier: PRIMARY
    contested: False
    source: Ryzen AI 1.7.0 clean install on Phoenix/Hawk Point still fails in quicktest, OGA, and Stable Diffusion with Vitis AI / runtime errors

### id: de37248561d0#e0fb33bdc6

- **section:** 9.7 Other hardware: claims and counter-evidence
- **sentence:** | Option | For | Against | cids |
- | ROCm on 780M | — | no gfx1103 MIOpen DBs; overrides hang; ROCm EP removed (hearsay) | W10-C18, W10-C19, W10-C20, W10-C21 |
- **cited:**
  - cid: W10-C18
    claim: MIOpen does not ship precompiled convolution databases for gfx1103, the Radeon 780M/760M iGPU in Phoenix and Hawk Point APUs.
    quote: MIOpen does not ship precompiled convolution databases for gfx1103 (AMD Phoenix/HawkPoint APU iGPU — Radeon 780M/760M).
    tier: PRIMARY
    contested: False
    source: [Feature]: Add gfx1103 (Phoenix/HawkPoint APU) support
  - cid: W10-C19
    claim: In a MIOpen issue about gfx1103 (Radeon 780M/760M) support, HSA_OVERRIDE_GFX_VERSION=11.0.0 causes GPU page faults and hard hangs and 11.0.2 causes
      full system hard locks, so the override is not a viable workaround.
    quote: why hsaoverridegfxversion doesn't work hsaoverridegfxversion=11.0.0 causes gpu page faults and hard hangs. hsaoverridegfxversion=11.0.2 causes full
      system hard locks. the isa differences are significant enough that override is not a viable workaround.
    tier: PRIMARY
    contested: False
    source: [Feature]: Add gfx1103 (Phoenix/HawkPoint APU) support
  - cid: W10-C20
    claim: Search summaries of AMD's MIGraphX install documentation list supported targets gfx950, gfx942, gfx1200, gfx1201, gfx1100, gfx1101 and gfx1102,
      without gfx1103.
    quote:
    tier: SECONDARY
    contested: False
    source: Install MIGraphX — AMD ROCm AI Ecosystem
  - cid: W10-C21
    claim: A reply in an ONNX Runtime discussion relays that the ROCm execution provider was removed starting with ONNX Runtime 1.23, with ROCm 7.0 its last
      supported release and MIGraphX the migration path.
    quote:
    tier: HEARSAY
    contested: False
    source: AMD GPU NPU Setup · microsoft/onnxruntime Discussion #25139

### id: 1c7a604d82f3#b9a5ad9602

- **section:** 9.7 Other hardware: claims and counter-evidence
- **sentence:** | Option | For | Against | cids |
- | CoreML | — | slower than CPU for dynamic-shape Parakeet; RTF 0.457 vs 0.372 | W10-C22, W10-C26 |
- **cited:**
  - cid: W10-C22
    claim: The parakeet-rs crate notes that the CoreML EP runs slower than CPU for Parakeet ONNX models because their dynamic input shapes prevent CoreML from
      building optimised ANE/GPU plans, so CoreML claims nodes but runs them on CPU with overhead.
    quote: Note: CoreML EP currently runs slower than CPU for Sortformer/Parakeet models because // the ONNX graphs have dynamic input shapes, preventing CoreML
      from building optimised // execution plans for ANE/GPU. CoreML claims nodes but runs them on CPU with overhead.
    tier: PRIMARY
    contested: False
    source: parakeet-rs 0.4.3 src/execution.rs
  - cid: W10-C26
    claim: In a sherpa-onnx issue, after raising num-threads from 2 to 10, the CoreML provider gave RTF 0.457 and the CPU provider RTF 0.372.
    quote: after setting from --num-threads=2 to --num-threads=10, the results as follows: **coreml** * RTF = 0.457 **cpu** * RTF = 0.372
    tier: PRIMARY
    contested: False
    source: Is this expected that CoreML is slower than CPU by using FireRedASR in MacOS 26.0.1 (m2) ?

### id: ca7b87ae6407#d4ee098ed3

- **section:** 9.7 Other hardware: claims and counter-evidence
- **sentence:** | Option | For | Against | cids |
- | DirectML | — | sustained engineering only; one Run at a time; RTF 10+ vs 0.2 CPU | W10-C23, W10-C24, W10-C27 |
- **cited:**
  - cid: W10-C23
    claim: ONNX Runtime documents the DirectML execution provider as in sustained engineering, with new feature development moved to WinML for Windows
      deployments.
    quote: Note: DirectML is in sustained engineering. DirectML continues to be supported, but new feature development has moved to
      [WinML](/docs/get-started/with-windows.html) for Windows-based ONNX Runtime deployments.
    tier: PRIMARY
    contested: False
    source: Windows - DirectML | onnxruntime
  - cid: W10-C24
    claim: With the DirectML execution provider, only one thread may call Run on a given inference session at a time.
    quote: That is, if an inference session using the DirectML execution provider, only one thread may call `Run` at a time.
    tier: PRIMARY
    contested: False
    source: Windows - DirectML | onnxruntime
  - cid: W10-C27
    claim: On an Intel i7-1165G7 with Iris Xe graphics, a sherpa-onnx speaker-diarization pipeline ran at RTF 0.2 on the CPU EP but 10+ on the DirectML EP.
    quote: Hi, I built sherpa-onnx with directml on a Thinkpad X1 Carbon(Intel 11th-Gen Core  i7-1165G7 CPU and Intel Iris Xe Graphics). When testing speaker
      diarization, the RTF for CPU EP is 0.2, and 10+ for directml EP, which was unexpected.
    tier: PRIMARY
    contested: False
    source: inference is low with directml

### id: 2b1a05193dcb#ea6abb7431

- **section:** 9.8 What this means for dictatr
- **sentence:** Turn spinning off and give decoder/joiner one thread each, via the `cpu:` config file (our recommendation) [W9-C26, W9-C25, W9-C39].
- **cited:**
  - cid: W9-C26
    claim: On one Linux host with all three NeMo transducer session pools at seven threads, five-second audio took 662.35 ms with spinning and 107.17 ms
      without.
    quote: On one Linux host, a control holding all three pools at seven threads measured **662.35 ms with spinning and 107.17 ms without spinning** for
      five-second audio.
    tier: PRIMARY
    contested: False
    source: KoljaB/sherpa-onnx-cpu-tuning: Experimental sherpa-ONNX CPU session tuning
  - cid: W9-C25
    claim: The stock sherpa-onnx NeMo transducer loader gives the encoder, decoder and joiner sessions the same thread count, and their waiting worker pools can
      compete for the same cores.
    quote: the stock nemo transducer loader uses the same thread count for three separate native sessions. their waiting worker pools can compete for the same
      cores. the patch exposes encodernumthreads, decodernumthreads, joinernumthreads, interopnumthreads, and allowspinning in the existing provider config.
    tier: PRIMARY
    contested: False
    source: KoljaB/sherpa-onnx-cpu-tuning: Experimental sherpa-ONNX CPU session tuning
  - cid: W9-C39
    claim: A merged sherpa FAQ states that the cpu:<config-file> provider syntax is the intended interface for advanced ONNX Runtime session options in
      sherpa-onnx.
    quote: the `cpu:<config-file>` provider syntax is the intended interface for advanced ONNX Runtime session options, but it was only discoverable from code
      comments and one example in `nodejs-addon-examples/README.md`.
    tier: PRIMARY
    contested: False
    source: Add FAQ: reduce memory usage after decoding long audio files · Pull Request #853 · k2-fsa/sherpa

### id: dba0d701fe63#5a47273426

- **section:** 9.8 What this means for dictatr
- **sentence:** Disable the memory pattern; keep the arena unless idle RSS matters more than ~23% decode time (our recommendation) [W9-C34, W9-C38].
- **cited:**
  - cid: W9-C34
    claim: In sherpa-onnx 1.13.8, disabling the ORT memory pattern removed the doubling of retained memory with no measurable slowdown, while disabling the CPU
      memory arena returned memory to the OS at about 23% extra time per decode.
    quote: `EnableMemPattern=0` removes the doubling with no measurable slowdown, while `EnableCpuMemArena=0` returns memory to the OS at ~23% extra time per
      decode.
    tier: PRIMARY
    contested: False
    source: [BUG] Offline recognizer retains ~2x its decode working set after repeated decode (CPU memory arena / memory pattern) · Issue #4138
  - cid: W9-C38
    claim: A sherpa-onnx commenter states that with one model per worker and infrequent inference, the arena and pattern buffer are mostly wasted and keep about
      200 MB of pre-allocated native memory alive between requests.
    quote: If you have one model loaded per worker, infrequent re-inference on the same session, the arena and pattern buffer are mostly wasted — they keep ~200
      MB of pre-allocated native memory alive between requests.
    tier: PRIMARY
    contested: True
    source: [Feature Request] Add option to configure ONNX Runtime CPU Memory Arena · Issue #3032 · k2-fsa/sherpa-onnx

### id: f289f7ce539c#e067e62731

- **section:** 9.8 What this means for dictatr
- **sentence:** Sweep left context (5.6 s down) on the buffered stream and plot WER vs CPU per audio second (our recommendation) [W9-C21, W9-C15].
- **cited:**
  - cid: W9-C21
    claim: Parakeet-unified-en-0.6b uses 5.6 s of left context by default in streaming, the value used in training, and NVIDIA suggests tuning it for the
      accuracy/speed trade-off.
    quote: For the left context we use 5.6s by default (5.6s was used during the model training), but you can try to find the optimal value for better
      accuracy/speed trade-off.
    tier: PRIMARY
    contested: False
    source: nvidia/parakeet-unified-en-0.6b model card
  - cid: W9-C15
    claim: Adding large overlapping left/right context buffers to each chunk narrows the streaming-offline accuracy gap but requires significant redundant
      computation on the overlapping segments.
    quote: The accuracy gap between streaming and offline models can be reduced by using large overlapping buffers where left and right contexts are added to
      each chunk of audio, however, this requires significant redundant computations for overlapping segments.
    tier: PRIMARY
    contested: False
    source: Stateful Conformer with Cache-based Inference for Streaming Automatic Speech Recognition

### id: 6ab7b2786c1e#50ff8135b9

- **section:** 9.8 What this means for dictatr
- **sentence:** Build a fp32-encoder control and a per-channel MatMul-only int8 encoder; test before swapping (our recommendation) [W11-C05, W11-C06, W11-C04].
- **cited:**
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
  - cid: W11-C04
    claim: In that model card's table, the fp32 encoder had 6.5% English WER at 2.6x real time, the per-tensor int8 encoder 23.2% at 5.8x, and the per-channel
      int8 encoder 7.0% at 5.3x.
    quote: | Encoder | English WER | Russian WER | Speed | |---|---|---|---| | fp32 (ysdede) | 6.5% | 3.3% | 2.6× real time | | int8 per-tensor (ysdede) | 23.2%
      | 7.1% | 5.8× | | **this (int8 per-channel)** | **7.0%** | **3.3%** | **5.3×** |
    tier: PRIMARY
    contested: True
    source: zelenye/parakeet-tdt-0.6b-v3-cpu-int8 (model card)

### id: 64960d934d82#22b4cd371b

- **section:** 9.8 What this means for dictatr
- **sentence:** Risk: Unified may already be fine at int8, and int4 showed no gain on it [W11-C14].
- **cited:**
  - cid: W11-C14
    claim: For Parakeet v2 and Parakeet Unified, 4-bit weight-only showed no gain on 94 held-out clips (v2 4.95% to 5.05%, Unified 5.45% to 5.75%), both within
      noise and slower.
    quote: Parakeet v2 and Unified: 4-bit weight-only showed no gain on 94 held-out clips (v2 4.95% → 5.05%, Unified 5.45% → 5.75%; both within noise and
      slower).
    tier: PRIMARY
    contested: False
    source: Replace dynamic INT8 Parakeet CPU artifacts with 4-bit weight-only quantization (Vesper issue #251)

### id: ff48d5c39580#61f5c93f74

- **section:** 9.8 What this means for dictatr
- **sentence:** Sweep blank penalty 0–1.0 in steps of 0.25 and count deletions vs insertions (our recommendation) [W11-C23, W11-C24, L1-C15].
- **cited:**
  - cid: W11-C23
    claim: In the PR's blank penalty sweep, 0.5 cut deletions from 89 to 47 (meeting 1) and from 43 to 23 (meeting 2) versus 0, while CER moved from 20.7% to
      19.8% and from 5.6% to 5.7%.
    quote: | blank penalty | 회의 1 CER · 대체·삭제·삽입 | 회의 2 CER · 대체·삭제·삽입 | |---|---|---| | 0 | 20.7% · 94·89·14 | 5.6% · 65·43·29 | | 0.25 | 19.6% · 107·60·19 |
      5.5% · 66·34·34 | | **0.5** | 19.8% · 111·47·30 | 5.7% · 74·23·41 | | 0.75 | 19.9% · 114·56·19 | 5.8% · 77·22·42 | | 1.0 | 20.9% · 93·57·49 | 6.5% ·
      79·24·56 |
    tier: PRIMARY
    contested: False
    source: blank penalty 기본 0.5, 마이크 장치 확인·입력 이상 경고 (nineouting-stt PR #6)
  - cid: W11-C24
    claim: In the same sweep, blank_penalty 1.0 raised CER to 20.9% and 6.5% (from 20.7% and 5.6% at 0) as insertions rose from 14 to 49 and from 29 to 56.
    quote: | blank penalty | 회의 1 CER · 대체·삭제·삽입 | 회의 2 CER · 대체·삭제·삽입 | |---|---|---| | 0 | 20.7% · 94·89·14 | 5.6% · 65·43·29 | | 0.25 | 19.6% · 107·60·19 |
      5.5% · 66·34·34 | | **0.5** | 19.8% · 111·47·30 | 5.7% · 74·23·41 | | 0.75 | 19.9% · 114·56·19 | 5.8% · 77·22·42 | | 1.0 | 20.9% · 93·57·49 | 6.5% ·
      79·24·56 |
    tier: PRIMARY
    contested: False
    source: blank penalty 기본 0.5, 마이크 장치 확인·입력 이상 경고 (nineouting-stt PR #6)
  - cid: L1-C15
    claim: sherpa-onnx 1.13.8's Go offline recognizer config offers greedy_search or modified_beam_search decoding plus hotwords file and score, blank penalty,
      rule FSTs/FARs and a homophone replacer.
    quote: // Valid decoding method: greedy_search, modified_beam_search DecodingMethod string // Used only when DecodingMethod is modified_beam_search.
      MaxActivePaths int HotwordsFile string HotwordsScore float32 BlankPenalty float32 RuleFsts string RuleFars string Hr HomophoneReplacerConfig
    tier: PRIMARY
    contested: False
    source: sherpa-onnx Go bindings v1.13.8 (sherpa_onnx.go, Linux module)

### id: ad33ff3754d6#4a769d2afe

- **section:** 9.8 What this means for dictatr
- **sentence:** Try saving the optimized graph per machine to cut load time, keyed on CPU features (our recommendation) [W9-C31, W9-C32].
- **cited:**
  - cid: W9-C31
    claim: ONNX Runtime's offline mode serializes the graph-optimized model to disk, so later startups can load it with all optimizations disabled to reduce
      startup time.
    quote: In offline mode, after performing graph optimizations, ONNX Runtime serializes the resulting model to disk. Subsequently, we can reduce startup time
      by using the already optimized model and disabling all optimizations.
    tier: PRIMARY
    contested: False
    source: Graph optimizations | onnxruntime
  - cid: W9-C32
    claim: Offline-optimized ONNX models with layout optimizations are tied to the CPU features of the machine that saved them, e.g. requiring AVX2 if optimized
      for AVX2.
    quote: When layout optimizations are enabled, the offline mode can only be used on compatible hardware to the environment when the offline model is saved.
      For example, if model has layout optimized for AVX2, the offline model would require CPUs that support AVX2.
    tier: PRIMARY
    contested: False
    source: Graph optimizations | onnxruntime

### id: e59ca2cc96f1#9568d70cb9

- **section:** 9.8 What this means for dictatr
- **sentence:** Avoid CoreML, DirectML and ROCm on the 780M; treat Vulkan and NPU as later experiments needing AMD-specific benchmarks (our recommendation)
  [W10-C22, W10-C27, W10-C19, W10-C03, W10-C10].
- **cited:**
  - cid: W10-C22
    claim: The parakeet-rs crate notes that the CoreML EP runs slower than CPU for Parakeet ONNX models because their dynamic input shapes prevent CoreML from
      building optimised ANE/GPU plans, so CoreML claims nodes but runs them on CPU with overhead.
    quote: Note: CoreML EP currently runs slower than CPU for Sortformer/Parakeet models because // the ONNX graphs have dynamic input shapes, preventing CoreML
      from building optimised // execution plans for ANE/GPU. CoreML claims nodes but runs them on CPU with overhead.
    tier: PRIMARY
    contested: False
    source: parakeet-rs 0.4.3 src/execution.rs
  - cid: W10-C27
    claim: On an Intel i7-1165G7 with Iris Xe graphics, a sherpa-onnx speaker-diarization pipeline ran at RTF 0.2 on the CPU EP but 10+ on the DirectML EP.
    quote: Hi, I built sherpa-onnx with directml on a Thinkpad X1 Carbon(Intel 11th-Gen Core  i7-1165G7 CPU and Intel Iris Xe Graphics). When testing speaker
      diarization, the RTF for CPU EP is 0.2, and 10+ for directml EP, which was unexpected.
    tier: PRIMARY
    contested: False
    source: inference is low with directml
  - cid: W10-C19
    claim: In a MIOpen issue about gfx1103 (Radeon 780M/760M) support, HSA_OVERRIDE_GFX_VERSION=11.0.0 causes GPU page faults and hard hangs and 11.0.2 causes
      full system hard locks, so the override is not a viable workaround.
    quote: why hsaoverridegfxversion doesn't work hsaoverridegfxversion=11.0.0 causes gpu page faults and hard hangs. hsaoverridegfxversion=11.0.2 causes full
      system hard locks. the isa differences are significant enough that override is not a viable workaround.
    tier: PRIMARY
    contested: False
    source: [Feature]: Add gfx1103 (Phoenix/HawkPoint APU) support
  - cid: W10-C03
    claim: The sayso parakeet.cpp Vulkan benchmark was measured only on NVIDIA; the maintainer asked for it to be run on one AMD (RADV) or Intel (ANV) GPU, if
      available, before offering it in onboarding.
    quote: You measured only on NVIDIA. Before we offer it in onboarding, please run your benchmark on one AMD (RADV) or Intel (ANV) GPU, if you or someone you
      know has one.
    tier: PRIMARY
    contested: False
    source: Linux: run Parakeet on the GPU through parakeet.cpp and Vulkan
  - cid: W10-C10
    claim: AMD's Ryzen AI Software Linux documentation states that Linux NPU support starts with Strix Point among consumer APUs and with Ryzen AI Embedded P100
      among embedded APUs.
    quote: Linux support is available on newer consumer APUs, beginning with Strix Point, and on newer embedded APUs, beginning with Ryzen™ AI Embedded P100.
    tier: PRIMARY
    contested: False
    source: Linux Installation Instructions — Ryzen AI Software 1.9.0 documentation

### id: 53706e0dd1f7#bc5e5ce371

- **section:** 10.1 Small-data adaptation and forgetting
- **sentence:** Residual adapters in the encoder layers matched full fine-tuning on atypical and accented speech while updating under 0.5% of parameters
  [W12-C08].
- **cited:**
  - cid: W12-C08
    claim: Residual adapters added to encoder layers achieved adaptation gains similar to full fine-tuning on atypical and accented speech while updating less
      than 0.5% of model parameters.
    quote: we show that by adding a relatively small number of extra parameters to the encoder layers via so-called residual adapter, we can achieve similar
      adaptation gains compared to model fine-tuning, while only updating a tiny fraction (less than 0.5%) of the model parameters. we demonstrate this on two
      speech adaptation tasks (atypical and accented speech)
    tier: PRIMARY
    contested: False
    source: Residual Adapters for Parameter-Efficient ASR Adaptation to Atypical and Accented Speech

### id: a30f2814feee#8b9648209d

- **section:** 10.1 Small-data adaptation and forgetting
- **sentence:** In personalization for ALS and accented speech, personalized models cut WER by 62% and 35% relative [W12-C09].
- **cited:**
  - cid: W12-C09
    claim: Shor et al. trained personalized models that achieve 62% and 35% relative WER improvement on two types of non-standard speech: speech from people
      with ALS and accented speech.
    quote: we focus on two types of non-standard speech: speech from people with amyotrophic lateral sclerosis (als) and accented speech. we train personalized
      models that achieve 62% and 35% relative wer improvement on these two groups
    tier: PRIMARY
    contested: False
    source: Personalizing ASR for Dysarthric and Accented Speech with Limited Data

### id: 2a0c5d20634f#b5ebb59b05

- **section:** 10.1 Small-data adaptation and forgetting
- **sentence:** In that work, fine-tuning a subset of layers often beat fine-tuning the whole model (contested) [W12-C10].
- **cited:**
  - cid: W12-C10
    claim: In Shor et al.'s work on personalizing ASR for dysarthric and accented speech, fine-tuning a particular subset of layers (with many fewer parameters)
      often gave better results than fine-tuning the entire model.
    quote: we show that 71% of the improvement comes from only 5 minutes of training data. finetuning a particular subset of layers (with many fewer parameters)
      often gives better results than finetuning the entire model.
    tier: PRIMARY
    contested: True
    source: Personalizing ASR for Dysarthric and Accented Speech with Limited Data

### id: f7226c84a26e#e9900c589a

- **section:** 10.1 Small-data adaptation and forgetting
- **sentence:** The authors note that this little data lets any adaptation overfit quickly and damage accuracy on the original domain [W12-C03].
- **cited:**
  - cid: W12-C03
    claim: The UK and Ireland dialect groups had between 28 minutes and 7.5 hours of audio each, and the authors note that so little data lets any adaptation
      process rapidly overfit and damage original-domain accuracy.
    quote: The total audio duration for each group within the dataset ranges from 28 minutes to 7.5 hours. It is a partic- ularly challenging dataset for the
      purpose of domain adaptation, as the minute amount of data per group allows any adaptation process to rapidly overfit to the new domain, significantly
      damaging accuracy in the original domain.
    tier: PRIMARY
    contested: False
    source: Damage Control During Domain Adaptation for Transducer Based Automatic Speech Recognition

### id: 3b40ca3c30c4#7a6c184b0a

- **section:** 10.1 Small-data adaptation and forgetting
- **sentence:** Unconstrained adaptation gave the best new-domain results but raised original-domain WER significantly [W12-C04].
- **cited:**
  - cid: W12-C04
    claim: Unconstrained domain adaptation showed increased degradation on the original domain, significantly increasing WER, while also attaining the best
      results on the new domain.
    quote: as can be seen from the result in table 1, even after we select candidates that limit degradation on the original domain by a maximum value of,
      unconstrained domain adaptation shows increased degradation on the original domain, significantly increasing the wer, while also attaining the best
      results on the new domain.
    tier: PRIMARY
    contested: False
    source: Damage Control During Domain Adaptation for Transducer Based Automatic Speech Recognition

### id: 2640514d4678#b60d9b6c5c

- **section:** 10.1 Small-data adaptation and forgetting
- **sentence:** Keeping adapters to about 0.25–0.5% of the original parameter count slowed adaptation enough to protect the original domain [W12-C02].
- **cited:**
  - cid: W12-C02
    claim: Under constrained domain adaptation, keeping adapter size to roughly 0.25-0.5% of the original parameter count helped prevent too-rapid adaptation
      that impairs original-domain accuracy.
    quote: Under the constrained domain adaptation scenario, we find that limiting the adapter size to roughly 0*:* 25 0*:* 5% of the original parameter count
      helps to prevent too rapid adaptation to the new domain, which impairs the model’s accuracy on the original domain.
    tier: PRIMARY
    contested: False
    source: Damage Control During Domain Adaptation for Transducer Based Automatic Speech Recognition

### id: 5b7a6ae436b2#ea738972bb

- **section:** 10.1 Small-data adaptation and forgetting
- **sentence:** With those constraints, they got strong target-domain results with limited original-domain loss [W12-C01].
- **cited:**
  - cid: W12-C01
    claim: Majumdar et al. apply their methods to Google Speech Commands and the UK and Ireland English dialect speech data set and obtain strong results on the
      new target domain while limiting degradation on the original domain.
    quote: We apply these methods to the Google Speech Commands and to the UK and Ireland English Dialect speech data set and obtain strong results on the new
      target domain while limiting the degradation on the original domain.
    tier: PRIMARY
    contested: False
    source: Damage Control During Domain Adaptation for Transducer Based Automatic Speech Recognition

### id: a8bd330f4e1b#18cbcf5c91

- **section:** 10.1 Small-data adaptation and forgetting
- **sentence:** Joint adapters adapt both [W12-C05].
- **cited:**
  - cid: W12-C05
    claim: In a transducer, encoder adapters adapt acoustics, decoder (prediction network) adapters adapt vocabulary, and joint adapters adapt both acoustics
      and text.
    quote: In a transducer architecture, acoustic information can be adapted via encoder adapter, vocabulary adaptation can be done via decoder adapters, and
      joint acoustic and text adaptation can be done via the joint adapter.
    tier: PRIMARY
    contested: False
    source: Damage Control During Domain Adaptation for Transducer Based Automatic Speech Recognition

### id: f43e176c81c7#27bd91d7b8

- **section:** 10.1 Small-data adaptation and forgetting
- **sentence:** Decoder adapters helped little on dialect transfer because that shift is acoustic [W12-C06].
- **cited:**
  - cid: W12-C06
    claim: Decoder adapters mainly affect the transducer's internal language modeling, which the authors use to explain their limited improvement for dialect
      transfer where the shift is acoustic.
    quote: Decoder adapters primarily affect language modeling within a transducer which can provide a reasonable explanation for the limited improvement of
      such adapters for dialect transfer, where acoustic features are the source of the distribution shift.
    tier: PRIMARY
    contested: False
    source: Damage Control During Domain Adaptation for Transducer Based Automatic Speech Recognition

### id: 363fa624a655#397c10a3e6

- **section:** 10.1 Small-data adaptation and forgetting
- **sentence:** Models trained on 15–20 s segments lack context on single words of 1 s or less [W12-C07].
- **cited:**
  - cid: W12-C07
    claim: Speech Commands is challenging because ASR models trained on segments roughly 15-20 seconds long are global context models that require substantial
      context, while the dataset's single-word utterances of at most 1 second give insufficient context.
    quote: since asr models are trained on seg- ments roughly 15-20 seconds long, global context models require substantial context in order to accurately
      transcribe speech. this dataset is challenging since it contains single-word utterances of at most 1 second in duration and therefore the asr model must
      predict the correct label given insuf- ficient context.
    tier: PRIMARY
    contested: False
    source: Damage Control During Domain Adaptation for Transducer Based Automatic Speech Recognition

### id: c9a86f17753b#468fd1034d

- **section:** 10.1 Small-data adaptation and forgetting
- **sentence:** One report says updating only the encoder prevented catastrophic forgetting when adapting from LibriSpeech to AMI (secondary, contested)
  [W12-C40].
- **cited:**
  - cid: W12-C40
    claim: In incremental adaptation from LibriSpeech to AMI, updating only the encoder prevented catastrophic forgetting of end-to-end ASR models
      (search-snippet report).
    quote:
    tier: SECONDARY
    contested: True
    source: Updating Only Encoders Prevents Catastrophic Forgetting of End-to-End ASR Models

### id: e352a064e481#709b93e53d

- **section:** 10.1 Small-data adaptation and forgetting
- **sentence:** Another says on-device encoder fine-tuning helped speech-impaired users with about 1.5 h of data per user (secondary) [W12-C39].
- **cited:**
  - cid: W12-C39
    claim: Fine-tuning RNN-T encoder layers on device improved recognition for speech-impaired users using an average of 1.5 hours of training data per user
      (search-snippet report).
    quote:
    tier: SECONDARY
    contested: False
    source: An Investigation Into On-device Personalization of End-to-end Automatic Speech Recognition Models

### id: 3d2ddb26591c#4a2924dfea

- **section:** 10.1 Small-data adaptation and forgetting
- **sentence:** On dysarthric speech, freezing the TDT decoder and joint network did worse on Test1 than freezing nothing (contested) [W12-C12].
- **cited:**
  - cid: W12-C12
    claim: When fine-tuning Parakeet-TDT, freezing the decoder and joint network led to a decline in recognition performance on the Test1 set compared with a
      model in which no components were frozen.
    quote: one in which the joint network and decoder of parakeet-tdt were frozen during fine-tuning, and one in which no components were frozen. the
      comparative results of these two models are presented in table 2. our results show that freezing the decoder and joint network during fine-tuning led to a
      decline in recognition performance on the test1 set.
    tier: PRIMARY
    contested: True
    source: Fine-tuning Parakeet-TDT for Dysarthric Speech Recognition in the Speech Accessibility Project Challenge

### id: 814914f6a21c#87c7f32656

- **section:** 10.1 Small-data adaptation and forgetting
- **sentence:** That system reached 5.97 WER on Test1 with beam width 40 and temperature 1.2 [W12-C11].
- **cited:**
  - cid: W12-C11
    claim: The authors' Speech Accessibility Project Challenge submission (beam width 40, temperature 1.2) achieved 5.97 WER on Test1, the highest accuracy in
      that challenge.
    quote: Subsequently, to further improve recognition performance, we set the beam width to 40 and the temperature parameter to 1.2 for our submission. This
      achieved a WER of 5.97 and a SemScore of 92.53 for *Test1*, representing the highest recognition accuracy in this challenge.
    tier: PRIMARY
    contested: False
    source: Fine-tuning Parakeet-TDT for Dysarthric Speech Recognition in the Speech Accessibility Project Challenge

### id: 2305f0a9c847#0fdf5d8895

- **section:** 10.1 Small-data adaptation and forgetting
- **sentence:** Fine-tuning only on audio with repetitions lowered Dev accuracy [W12-C13].
- **cited:**
  - cid: W12-C13
    claim: Fine-tuning the Parakeet-TDT model only on audio containing repetitions decreased recognition accuracy on the Dev set.
    quote: To address this, we performed fine-tuning using only audio containing repetitions. However, this approach resulted in a decrease in recognition
      accuracy on the *Dev* set.
    tier: PRIMARY
    contested: False
    source: Fine-tuning Parakeet-TDT for Dysarthric Speech Recognition in the Speech Accessibility Project Challenge

### id: 56cd33b9e9e2#8c1162d7d7

- **section:** 10.1 Small-data adaptation and forgetting
- **sentence:** NVIDIA's v3 report says weight-scheduled fine-tuning beat fine-tuning on high-quality data alone by 1.5% absolute WER on CoVoST2, and credits
  less forgetting (secondary) [W12-C41].
- **cited:**
  - cid: W12-C41
    claim: NVIDIA's Parakeet-TDT-0.6B-v3 report found weight-scheduled (balancing) fine-tuning gave 1.5% absolute better WER on CoVoST2 than fine-tuning only on
      high-quality data, which the authors attribute to less forgetting (search-snippet report).
    quote:
    tier: SECONDARY
    contested: False
    source: Canary-1B-v2 & Parakeet-TDT-0.6B-v3: Efficient and High-Performance Models for Multilingual ASR and AST

### id: 41d82f0935e2#582eec0d73

- **section:** 10.2 Text-only and TTS-based adaptation
- **sentence:** In a TTS-based system, text-only fine-tuning brought a NeMo Conformer-L transducer, pretrained on 24K hours, to 15.0% WER, a 36.2% relative gain
  [W12-C15, W12-C16].
- **cited:**
  - cid: W12-C15
    claim: Text-only adaptation helped even a Conformer-L (from a public NeMo Conformer transducer large checkpoint) pretrained on a 24K-hour corpus of read and
      conversational speech (not including SLURP).
    quote: text-only adaptation helps even when the asr model has been trained on a large amount of speech data. for this scenario we finetuned conformer-l
      pretrained on a large corpus of 24k hours of read and conversational speech data (not including slurp) starting from a publicly available checkpoint44 4
      <https://catalog.ngc.nvidia.com/orgs/nvidia/teams/nemo/models/sttenconformertransducerlarge.
    tier: PRIMARY
    contested: False
    source: Text-only domain adaptation for end-to-end ASR using integrated text-to-mel-spectrogram generator
  - cid: W12-C16
    claim: In the large-pretrained-model experiment, text-only finetuning reached 15.0% WER, a 36.2% relative improvement.
    quote: for this scenario we finetuned conformer-l pretrained on a large corpus of 24k hours of read and conversational speech data (not including slurp)
      starting from a publicly available checkpoint44 4 <https://catalog.ngc.nvidia.com/orgs/nvidia/teams/nemo/models/sttenconformertransducerlarge. with
      text-only finetuning the system is able to achieve 15.0% wer (36.2% relative improvement)
    tier: PRIMARY
    contested: False
    source: Text-only domain adaptation for end-to-end ASR using integrated text-to-mel-spectrogram generator

### id: e8ebb8ec90af#41edf33abd

- **section:** 10.2 Text-only and TTS-based adaptation
- **sentence:** On WSJ eval-92 it gave 47% relative improvement from text alone [W12-C17].
- **cited:**
  - cid: W12-C17
    claim: On WSJ, the system achieved 47% relative improvement on eval-92 using only texts.
    quote: we use the wsj [37] corpus. the audio conditions are similar to librispeech, however the domain of text is different. to compare the text-only
      adaptation with text-audio pairs we use text-only training data. the results are in table 7. our system achieves 47% relative improvement on eval-92 using
      only texts
    tier: PRIMARY
    contested: False
    source: Text-only domain adaptation for end-to-end ASR using integrated text-to-mel-spectrogram generator

### id: 240adac512c3#6fb743f538

- **section:** 10.2 Text-only and TTS-based adaptation
- **sentence:** It still trailed adaptation on real audio-text pairs, but the authors call the gap small [W12-C18].
- **cited:**
  - cid: W12-C18
    claim: Text-only adaptation remained below adaptation on real audio-text pairs, though the authors call the difference small.
    quote: The quality of text-only adaptation is still below than the quality of training on real data, but the difference is small.
    tier: PRIMARY
    contested: False
    source: Text-only domain adaptation for end-to-end ASR using integrated text-to-mel-spectrogram generator

### id: 01e9d746fc4b#d36b8857ed

- **section:** 10.2 Text-only and TTS-based adaptation
- **sentence:** In a transducer, decoder (prediction network) adapters adapt vocabulary [W12-C05], and they mainly affect the transducer's internal language
  modeling [W12-C06].
- **cited:**
  - cid: W12-C05
    claim: In a transducer, encoder adapters adapt acoustics, decoder (prediction network) adapters adapt vocabulary, and joint adapters adapt both acoustics
      and text.
    quote: In a transducer architecture, acoustic information can be adapted via encoder adapter, vocabulary adaptation can be done via decoder adapters, and
      joint acoustic and text adaptation can be done via the joint adapter.
    tier: PRIMARY
    contested: False
    source: Damage Control During Domain Adaptation for Transducer Based Automatic Speech Recognition
  - cid: W12-C06
    claim: Decoder adapters mainly affect the transducer's internal language modeling, which the authors use to explain their limited improvement for dialect
      transfer where the shift is acoustic.
    quote: Decoder adapters primarily affect language modeling within a transducer which can provide a reasonable explanation for the limited improvement of
      such adapters for dialect transfer, where acoustic features are the source of the distribution shift.
    tier: PRIMARY
    contested: False
    source: Damage Control During Domain Adaptation for Transducer Based Automatic Speech Recognition

### id: 86358053ee49#d36b8857ed

- **section:** 10.2 Text-only and TTS-based adaptation
- **sentence:** That is why text-only routes suit new words and phrasing rather than new voices or rooms (inferred) [W12-C05, W12-C06].
- **cited:**
  - cid: W12-C05
    claim: In a transducer, encoder adapters adapt acoustics, decoder (prediction network) adapters adapt vocabulary, and joint adapters adapt both acoustics
      and text.
    quote: In a transducer architecture, acoustic information can be adapted via encoder adapter, vocabulary adaptation can be done via decoder adapters, and
      joint acoustic and text adaptation can be done via the joint adapter.
    tier: PRIMARY
    contested: False
    source: Damage Control During Domain Adaptation for Transducer Based Automatic Speech Recognition
  - cid: W12-C06
    claim: Decoder adapters mainly affect the transducer's internal language modeling, which the authors use to explain their limited improvement for dialect
      transfer where the shift is acoustic.
    quote: Decoder adapters primarily affect language modeling within a transducer which can provide a reasonable explanation for the limited improvement of
      such adapters for dialect transfer, where acoustic features are the source of the distribution shift.
    tier: PRIMARY
    contested: False
    source: Damage Control During Domain Adaptation for Transducer Based Automatic Speech Recognition

### id: 515b1c2f33de#5806a5a34f

- **section:** 10.2 Text-only and TTS-based adaptation
- **sentence:** On 30K-hour transformer transducers it cut WER by up to 34.9% relative [W12-C26].
- **cited:**
  - cid: W12-C26
    claim: Internal LM adaptation (ILMA) of 30K-hour transformer transducers with text-only data achieved up to 34.9% relative WER reduction from the unadapted
      baseline.
    quote: ilma enables a fast text-only adaptation of the e2e model without increasing the run-time computational cost. experimented with 30k-hour trained
      transformer transducer models, ilma achieves up to 34.9% relative word error rate reduction from the unadapted baseline.
    tier: PRIMARY
    contested: False
    source: Internal Language Model Adaptation with Text-Only Data for End-to-End Speech Recognition

### id: b3ed252d78fe#1abf691b4d

- **section:** 10.2 Text-only and TTS-based adaptation
- **sentence:** It works best when only the joint network's last linear layer is updated, and it adds no run-time cost [W12-C27].
- **cited:**
  - cid: W12-C27
    claim: ILMA works best when only the last linear layer of the joint network is updated, and it adds no run-time computational cost.
    quote: ILMA is the most effective when we update only the last linear layer of the joint network. ILMA enables a fast text-only adaptation of the E2E model
      without increasing the run-time computational cost.
    tier: PRIMARY
    contested: False
    source: Internal Language Model Adaptation with Text-Only Data for End-to-End Speech Recognition

### id: e99af2340931#194775c851

- **section:** 10.2 Text-only and TTS-based adaptation
- **sentence:** It needs a model trained with an internal-LM loss as well as the usual loss (contested) [W12-C28].
- **cited:**
  - cid: W12-C28
    claim: ILMA requires the end-to-end model to have been trained with an internal LM loss in addition to the standard loss to be effective.
    quote: To make ILMA effective, it is essential to train the E2E model with an internal LM loss besides the standard E2E loss.
    tier: PRIMARY
    contested: True
    source: Internal Language Model Adaptation with Text-Only Data for End-to-End Speech Recognition

### id: f8b2edc89e9e#11257169d2

- **section:** 10.3 Pitfalls of synthetic audio
- **sentence:** Training on TTS-synthesized LibriSpeech text gave 45.5% WER on test-other, against 6.3% with real audio [W12-C19].
- **cited:**
  - cid: W12-C19
    claim: ASR trained on TTS-synthesized LibriSpeech text still showed a considerable gap to real audio: 45.5% vs 6.3% WER on test-other.
    quote: text from the librispeech [42] audio-text paired dataset to generate spectrograms with random speakers, to train a conformer-m model with layernorm.
      we can see that using more data for tts model leads to a significantly lower wer on both "clean" and "other" parts of the dataset (see table 2), but the
      difference compared to real audio (6.3% vs 45.5% wer on test-other) is still considerable.
    tier: PRIMARY
    contested: False
    source: Text-only domain adaptation for end-to-end ASR using integrated text-to-mel-spectrogram generator

### id: ec9d695fbed6#8b4c94df8f

- **section:** 10.3 Pitfalls of synthetic audio
- **sentence:** BatchNorm layers cause extra trouble when fine-tuning on synthetic audio, because their stored statistics do not match it [W12-C20].
- **cited:**
  - cid: W12-C20
    claim: BatchNorm layers cause extra problems when fine-tuning on synthetic audio because their inference statistics come from training-time data and
      mismatch synthetic audio.
    quote: Since BN layers in inference mode use statistics accumulated at training time, due to the mismatch between synthetic and real audio additional issues
      are introduced when using synthetic audio for finetuning.
    tier: PRIMARY
    contested: False
    source: Text-only domain adaptation for end-to-end ASR using integrated text-to-mel-spectrogram generator

### id: 4ae5d3401a9b#37f45ad964

- **section:** 10.4 Personalization from corrections and names
- **sentence:** Baseline proper-name recall was 2.4% [W12-C30].
- **cited:**
  - cid: W12-C30
    claim: In the named-entity personalization dataset the baseline recall for proper names was 2.4%.
    quote: Therefore, the baseline recall rate for proper names in this dataset is very low: 2.4%.
    tier: PRIMARY
    contested: False
    source: Personalization of End-to-end Speech Recognition On Mobile Devices For Named Entities

### id: 0ac39944868b#7c410480ba

- **section:** 10.4 Personalization from corrections and names
- **sentence:** Correcting all errors gave 73.5% [W12-C29].
- **cited:**
  - cid: W12-C29
    claim: For proper-name personalization, a data synthesis approach with no user speech input raised name recall to 48.6%; with speech input, correcting only
      the names raised it to 64.4%, and correcting all recognition errors gave the best recall of 73.5%.
    quote: A data synthesis approach we developed brings it to 48.6%, with no need for speech input from the user. With speech input, if the user corrects only
      the names, the name recall rate improves to 64.4%. If the user corrects all the recognition errors, we achieve the best recall of 73.5%.
    tier: PRIMARY
    contested: False
    source: Personalization of End-to-end Speech Recognition On Mobile Devices For Named Entities

### id: baec3447480e#57a6d45a1d

- **section:** 10.4 Personalization from corrections and names
- **sentence:** A validation split decides whether to accept the new model [W12-C31].
- **cited:**
  - cid: W12-C31
    claim: In Google's continuous on-device personalization workflow, fine-tuning runs when the device is idle and charging, and a validation split decides
      whether the personalized model is accepted or rejected.
    quote: When the device is idle and charging, the training data set is used to fine-tune the model for personalization while the validation data set is used
      to determine whether the personalized model should be accepted or rejected.
    tier: PRIMARY
    contested: False
    source: Robust Continuous On-device Personalization for Automatic Speech Recognition

### id: 21fefdd8e426#2fd58f2337

- **section:** 10.4 Personalization from corrections and names
- **sentence:** Their simulations tuned only the joint layers, about 3.4M parameters [W12-C32].
- **cited:**
  - cid: W12-C32
    claim: For the simulation experiments, only the joint layers, about 3.4 million parameters, were fine-tuned.
    quote: for the simulation experiments, we fine-tune only the joint layers, which amount to about 3.4 million parameters.
    tier: PRIMARY
    contested: False
    source: Robust Continuous On-device Personalization for Automatic Speech Recognition

