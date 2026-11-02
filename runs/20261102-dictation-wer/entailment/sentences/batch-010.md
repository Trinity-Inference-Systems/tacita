# Entailment batch batch-010: sentences mode, rubric v4
This view has 781 lines and 50 items. The file reader shows at most 300 lines per call: read every line, paging with ranges such as `:301-600`, before writing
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
Write one JSON row per item to verdicts/<JUDGE>/batch-010.jsonl, with the label under the key "verdict": {"id": "<item id>", "verdict": "<label>", "reason":
"<one sentence>"} plus any fields the rubric adds.

## Items

### id: 6466789649ab#be7e59cc18

- **section:** 9.1 What dictatr runs today
- **sentence:** In dictatr's own runs, modified beam search scored 12.06% WER against 10.28% for greedy with the same window options [L1-C07].
- **cited:**
  - cid: L1-C07
    claim: In dictatr's experiments, modified beam search on decode windows scored 12.06% WER against 10.28% for greedy decoding with the same window options.
    quote: `pv-beam`: modified beam search on windows, 12.06% against 10.28% greedy in `pc-3,20,0.6,1.0`.
    tier: PRIMARY
    contested: False
    source: dictatr experiments/README.md at f813a3c

### id: 1af78fbb0f3f#1f6009ac48

- **section:** 9.2 ONNX Runtime threads, spinning and memory
- **sentence:** Idle threads spin while they wait for work, which buys speed at the cost of CPU cycles and power [W9-C02].
- **cited:**
  - cid: W9-C02
    claim: ONNX Runtime thread-pool spinning, enabled by default, makes idle intra/inter-op threads spin waiting for work, giving faster inference at the cost
      of extra CPU cycles and power.
    quote: thread-pool spinning behavior controls whether additional intra or inter threads spin waiting for work. provides faster inference but consumes more
      cpu cycles, resources, and power default: 1 (enabled)
    tier: PRIMARY
    contested: False
    source: Thread management | onnxruntime

### id: 7157838d368c#c603c60b3b

- **section:** 9.2 ONNX Runtime threads, spinning and memory
- **sentence:** Exponential spin backoff lowers that cost, particularly on hybrid and mobile CPUs [W9-C03].
- **cited:**
  - cid: W9-C03
    claim: ONNX Runtime's exponential spin backoff (spin_backoff_max) lowers pause-instruction density and CPU/power use during the spin window, which the docs
      say particularly helps hybrid and mobile platforms.
    quote: the session.intraop.spinbackoffmax and session.interop.spinbackoffmax config keys activate an exponential-backoff mode: each successive iteration
      doubles the number of spinpause() calls (1, 2, 4, ... capped at spinbackoffmax). this reduces pause-instruction density and lowers cpu/power usage during
      the spin window - particularly beneficial on hybrid (p-core / e-core) and mobile platforms.
    tier: PRIMARY
    contested: False
    source: Thread management | onnxruntime

### id: ef71108c17e0#4dfffd0cda

- **section:** 9.2 ONNX Runtime threads, spinning and memory
- **sentence:** Parallel execution mode can hurt models that have few branches [W9-C04].
- **cited:**
  - cid: W9-C04
    claim: ONNX Runtime's parallel execution mode (ORT_PARALLEL) can hurt performance on models without many branches.
    quote: default: sessoptions.executionmode = rt.executionmode.ortsequential usually when a model has many branches, setting this option to ortparallel will
      provide better performance. this could also hurt performance on some models without many branches.
    tier: PRIMARY
    contested: False
    source: Thread management | onnxruntime

### id: 3ed0a1ddad0f#f85ea3f7e2

- **section:** 9.2 ONNX Runtime threads, spinning and memory
- **sentence:** The stock sherpa-onnx NeMo transducer loader gives the encoder, decoder and joiner sessions the same thread count, and their waiting pools can
  compete for the same cores [W9-C25].
- **cited:**
  - cid: W9-C25
    claim: The stock sherpa-onnx NeMo transducer loader gives the encoder, decoder and joiner sessions the same thread count, and their waiting worker pools can
      compete for the same cores.
    quote: the stock nemo transducer loader uses the same thread count for three separate native sessions. their waiting worker pools can compete for the same
      cores. the patch exposes encodernumthreads, decodernumthreads, joinernumthreads, interopnumthreads, and allowspinning in the existing provider config.
    tier: PRIMARY
    contested: False
    source: KoljaB/sherpa-onnx-cpu-tuning: Experimental sherpa-ONNX CPU session tuning

### id: 05f508255f2f#3b45deb453

- **section:** 9.2 ONNX Runtime threads, spinning and memory
- **sentence:** On one Linux host, with all three pools at seven threads, 5 s of audio took 662.35 ms with spinning and 107.17 ms without [W9-C26].
- **cited:**
  - cid: W9-C26
    claim: On one Linux host with all three NeMo transducer session pools at seven threads, five-second audio took 662.35 ms with spinning and 107.17 ms
      without.
    quote: On one Linux host, a control holding all three pools at seven threads measured **662.35 ms with spinning and 107.17 ms without spinning** for
      five-second audio.
    tier: PRIMARY
    contested: False
    source: KoljaB/sherpa-onnx-cpu-tuning: Experimental sherpa-ONNX CPU session tuning

### id: 8fffe600b7c9#0ee71f4f9a

- **section:** 9.2 ONNX Runtime threads, spinning and memory
- **sentence:** That project later picked official sherpa-onnx 1.13.8 with seven threads and spinning off, on an Intel i9-13900KF [W9-C28].
- **cited:**
  - cid: W9-C28
    claim: The repo's 2026-09-18 comparison chose official sherpa-onnx 1.13.8 with seven threads and spinning disabled, which outperformed its earlier custom
      wheel on an Intel i9-13900KF host.
    quote: The 2026-09-18 comparison selected **official sherpa-ONNX 1.13.8 with seven threads and spinning disabled**. It outperformed our earlier custom wheel
      on the tested Ubuntu 24.04 x86-64 / CPython 3.12 / Intel i9-13900KF host.
    tier: PRIMARY
    contested: False
    source: KoljaB/sherpa-onnx-cpu-tuning: Experimental sherpa-ONNX CPU session tuning

### id: dab8653974db#684ab4d2c2

- **section:** 9.2 ONNX Runtime threads, spinning and memory
- **sentence:** Another user reports that the Parakeet TDT v3 int8 backends keep all CPU threads busy after a transcript, and that one thread roughly doubles
  STT time (secondary) [W9-C30].
- **cited:**
  - cid: W9-C30
    claim: An issue reports that sherpa-onnx's onnxruntime backends (Parakeet TDT 0.6b v3 int8) keep all CPU threads busy after a transcript, and that limiting
      to one thread to avoid it roughly doubles STT time.
    quote:
    tier: SECONDARY
    contested: False
    source: onnxruntime backends keep all --cpu-threads busy for seconds after a transcript (thread spinning) · Issue #135

### id: f6b90d7469a8#7619d68b19

- **section:** 9.2 ONNX Runtime threads, spinning and memory
- **sentence:** On a Cortex A76, sherpa-onnx reports RTF 0.220, 0.142, 0.118 and 0.088 at 1–4 threads for parakeet-tdt-0.6b-v2-int8 [W9-C29].
- **cited:**
  - cid: W9-C29
    claim: sherpa-onnx docs report RTF for parakeet-tdt-0.6b-v2-int8 on a Cortex A76 of 0.220, 0.142, 0.118 and 0.088 at 1, 2, 3 and 4 threads.
    quote: | Number of threads     | 1     | 2     | 3     | 4     | | --------------------- | ----- | ----- | ----- | ----- | | RTF on Cortex A76 CPU | 0.220 |
      0.142 | 0.118 | 0.088 |
    tier: PRIMARY
    contested: False
    source: sherpa-onnx-nemo-parakeet-tdt-0.6b-v2-int8 (English) — sherpa documentation

### id: 14d29ae100f3#c93d8790b1

- **section:** 9.2 ONNX Runtime threads, spinning and memory
- **sentence:** With explicit intra-op thread counts, ONNX Runtime sets no thread affinity [W9-C01].
- **cited:**
  - cid: W9-C01
    claim: When the number of intra-op threads is set explicitly (e.g., 3 total threads in the intra pool), ONNX Runtime sets no affinity on any of the created
      threads.
    quote: with the above configuration of 3 total threads, two extra threads will be created in the addtional intra pool, so along with the main calling
      thread, there will be three threads in total to participate in intra-op computation. however, if customer explicitly set the number of threads like
      showcased above, there will be no affinity set to any of the created thread.
    tier: PRIMARY
    contested: False
    source: Thread management | onnxruntime

### id: 64d5b1024680#29e31559c4

- **section:** 9.2 ONNX Runtime threads, spinning and memory
- **sentence:** sherpa-onnx exposes advanced session options through a `cpu:<config-file>` provider string [W9-C39].
- **cited:**
  - cid: W9-C39
    claim: A merged sherpa FAQ states that the cpu:<config-file> provider syntax is the intended interface for advanced ONNX Runtime session options in
      sherpa-onnx.
    quote: the `cpu:<config-file>` provider syntax is the intended interface for advanced ONNX Runtime session options, but it was only discoverable from code
      comments and one example in `nodejs-addon-examples/README.md`.
    tier: PRIMARY
    contested: False
    source: Add FAQ: reduce memory usage after decoding long audio files · Pull Request #853 · k2-fsa/sherpa

### id: 1094b7225d59#0166985d69

- **section:** 9.2 ONNX Runtime threads, spinning and memory
- **sentence:** That file accepts GraphOptimizationLevel, SessionConfig.* entries and provider options [W9-C05].
- **cited:**
  - cid: W9-C05
    claim: A merged sherpa FAQ documents that the sherpa-onnx provider config file supports GraphOptimizationLevel, LogSeverityLevel, ProfilingFilePrefix,
      SessionConfig.* entries and provider options.
    quote: the other keys the config file supports (GraphOptimizationLevel, LogSeverityLevel, ProfilingFilePrefix, `SessionConfig.*`, provider options) with a
      pointer to the comments in `sherpa-onnx/csrc/session.cc`
    tier: PRIMARY
    contested: False
    source: Add FAQ: reduce memory usage after decoding long audio files · Pull Request #853 · k2-fsa/sherpa

### id: a422b23a47d7#d78b493f71

- **section:** 9.2 ONNX Runtime threads, spinning and memory
- **sentence:** Memory: with default options, the second offline decode in sherpa-onnx 1.13.8 doubled retained memory and the third reused it; this is
  retention, not a leak [W9-C35].
- **cited:**
  - cid: W9-C35
    claim: With default session options, the second sherpa-onnx offline decode doubled retained memory and the third reused it, indicating retention rather than
      an unbounded leak.
    quote: with defaults the second decode doubles retained memory and the third reuses it, so it is retention rather than an unbounded leak
    tier: PRIMARY
    contested: False
    source: [BUG] Offline recognizer retains ~2x its decode working set after repeated decode (CPU memory arena / memory pattern) · Issue #4138

### id: a023a7b675ba#71b63b295e

- **section:** 9.2 ONNX Runtime threads, spinning and memory
- **sentence:** Disabling the CPU arena returned memory to the OS but cost about 23% more time per decode [W9-C34].
- **cited:**
  - cid: W9-C34
    claim: In sherpa-onnx 1.13.8, disabling the ORT memory pattern removed the doubling of retained memory with no measurable slowdown, while disabling the CPU
      memory arena returned memory to the OS at about 23% extra time per decode.
    quote: `EnableMemPattern=0` removes the doubling with no measurable slowdown, while `EnableCpuMemArena=0` returns memory to the OS at ~23% extra time per
      decode.
    tier: PRIMARY
    contested: False
    source: [BUG] Offline recognizer retains ~2x its decode working set after repeated decode (CPU memory arena / memory pattern) · Issue #4138

### id: 63174d8de5e5#0d895484a9

- **section:** 9.2 ONNX Runtime threads, spinning and memory
- **sentence:** The test used the prebuilt Linux x64 libraries with onnxruntime 1.28.2 [W9-C40].
- **cited:**
  - cid: W9-C40
    claim: The #4138 reproduction ran sherpa-onnx 1.13.8 prebuilt Linux x64 libraries bundling onnxruntime 1.28.2.
    quote: `sherpa-onnx` version: 1.13.8 (prebuilt Linux x64 static lib, bundled onnxruntime 1.28.2); behavior confirmed unchanged on current master's
      `session.cc`
    tier: PRIMARY
    contested: False
    source: [BUG] Offline recognizer retains ~2x its decode working set after repeated decode (CPU memory arena / memory pattern) · Issue #4138

### id: a6e3e5c175b1#262dbc266e

- **section:** 9.2 ONNX Runtime threads, spinning and memory
- **sentence:** The effect was much smaller with a smaller SenseVoice model [W9-C36].
- **cited:**
  - cid: W9-C36
    claim: With a smaller SenseVoice model on 300 s audio, the retention effect was much smaller, suggesting it scales with the encoder's working set.
    quote: With a smaller model (SenseVoice 2024-07-17, 300 s audio) the effect is much smaller (1812 -> 2291 MB with defaults, 1811 -> 1822 MB with
      `EnableMemPattern=0`), so it scales with the encoder's working set.
    tier: PRIMARY
    contested: False
    source: [BUG] Offline recognizer retains ~2x its decode working set after repeated decode (CPU memory arena / memory pattern) · Issue #4138

### id: 235e11ad0173#dc570b2135

- **section:** 9.2 ONNX Runtime threads, spinning and memory
- **sentence:** One reporter found the arena made little difference for a model loaded once and used continuously (contested) [W9-C37].
- **cited:**
  - cid: W9-C37
    claim: The sherpa-onnx #3032 reporter found that disabling the CPU memory arena made little memory difference when a model is loaded once and used for
      continuous inference, because the arena memory is reused.
    quote: - with memory arena enabled: memory remains stable during inference - with memory arena disabled: the difference in memory usage is not significant
      reason analysis: 1. disablecpumemarena mainly affects scenarios with frequent creation/destruction of detectors 2. in actual use (loading the model once
      and continuous inference), the arena's memory will be reused and will not continue to grow
    tier: PRIMARY
    contested: True
    source: [Feature Request] Add option to configure ONNX Runtime CPU Memory Arena · Issue #3032 · k2-fsa/sherpa-onnx

### id: a8b0d9e32c45#ef76338f64

- **section:** 9.2 ONNX Runtime threads, spinning and memory
- **sentence:** Another says that with infrequent inference the arena and pattern buffer keep about 200 MB alive between requests (contested) [W9-C38].
- **cited:**
  - cid: W9-C38
    claim: A sherpa-onnx commenter states that with one model per worker and infrequent inference, the arena and pattern buffer are mostly wasted and keep about
      200 MB of pre-allocated native memory alive between requests.
    quote: If you have one model loaded per worker, infrequent re-inference on the same session, the arena and pattern buffer are mostly wasted — they keep ~200
      MB of pre-allocated native memory alive between requests.
    tier: PRIMARY
    contested: True
    source: [Feature Request] Add option to configure ONNX Runtime CPU Memory Arena · Issue #3032 · k2-fsa/sherpa-onnx

### id: d4c49ddb05a7#aaeb80a29f

- **section:** 9.2 ONNX Runtime threads, spinning and memory
- **sentence:** Dictation sits between those two cases (inferred) [W9-C37, W9-C38].
- **cited:**
  - cid: W9-C37
    claim: The sherpa-onnx #3032 reporter found that disabling the CPU memory arena made little memory difference when a model is loaded once and used for
      continuous inference, because the arena memory is reused.
    quote: - with memory arena enabled: memory remains stable during inference - with memory arena disabled: the difference in memory usage is not significant
      reason analysis: 1. disablecpumemarena mainly affects scenarios with frequent creation/destruction of detectors 2. in actual use (loading the model once
      and continuous inference), the arena's memory will be reused and will not continue to grow
    tier: PRIMARY
    contested: True
    source: [Feature Request] Add option to configure ONNX Runtime CPU Memory Arena · Issue #3032 · k2-fsa/sherpa-onnx
  - cid: W9-C38
    claim: A sherpa-onnx commenter states that with one model per worker and infrequent inference, the arena and pattern buffer are mostly wasted and keep about
      200 MB of pre-allocated native memory alive between requests.
    quote: If you have one model loaded per worker, infrequent re-inference on the same session, the arena and pattern buffer are mostly wasted — they keep ~200
      MB of pre-allocated native memory alive between requests.
    tier: PRIMARY
    contested: True
    source: [Feature Request] Add option to configure ONNX Runtime CPU Memory Arena · Issue #3032 · k2-fsa/sherpa-onnx

### id: 824ce2cd8438#b7935c085a

- **section:** 9.2 ONNX Runtime threads, spinning and memory
- **sentence:** Load time: ONNX Runtime can save the graph-optimized model to disk and load it later with optimizations off, which shortens startup [W9-C31].
- **cited:**
  - cid: W9-C31
    claim: ONNX Runtime's offline mode serializes the graph-optimized model to disk, so later startups can load it with all optimizations disabled to reduce
      startup time.
    quote: In offline mode, after performing graph optimizations, ONNX Runtime serializes the resulting model to disk. Subsequently, we can reduce startup time
      by using the already optimized model and disabling all optimizations.
    tier: PRIMARY
    contested: False
    source: Graph optimizations | onnxruntime

### id: ca18575a9273#136c09a0c6

- **section:** 9.2 ONNX Runtime threads, spinning and memory
- **sentence:** Models saved with layout optimizations are tied to the CPU features of the machine that saved them [W9-C32].
- **cited:**
  - cid: W9-C32
    claim: Offline-optimized ONNX models with layout optimizations are tied to the CPU features of the machine that saved them, e.g. requiring AVX2 if optimized
      for AVX2.
    quote: When layout optimizations are enabled, the offline mode can only be used on compatible hardware to the environment when the offline model is saved.
      For example, if model has layout optimized for AVX2, the offline model would require CPUs that support AVX2.
    tier: PRIMARY
    contested: False
    source: Graph optimizations | onnxruntime

### id: fb0fbd06adb4#7b6d8dc22a

- **section:** 9.2 ONNX Runtime threads, spinning and memory
- **sentence:** The v2 int8 encoder alone is 622 MB [W9-C33].
- **cited:**
  - cid: W9-C33
    claim: The sherpa-onnx parakeet-tdt-0.6b-v2-int8 package's encoder file is 622 MB.
    quote: -rw-r--r--  1 fangjun  staff   622M May  6 16:24 encoder.int8.onnx
    tier: PRIMARY
    contested: False
    source: sherpa-onnx-nemo-parakeet-tdt-0.6b-v2-int8 (English) — sherpa documentation

### id: 5f4bcfc7cc73#a78a0fe02a

- **section:** 9.3 Int8 kernels and Zen 4
- **sentence:** On AVX2 and AVX512 machines, ONNX Runtime's U8S8 path uses VPMADDUBSW and can saturate [W9-C06].
- **cited:**
  - cid: W9-C06
    claim: On x86-64 machines with AVX2 and AVX512 extensions, ONNX Runtime uses the VPMADDUBSW instruction for U8S8, which might suffer saturation when the
      output does not fit into a 16-bit integer.
    quote: on x86-64 machines with avx2 and avx512 extensions, onnx runtime uses the vpmaddubsw instruction for u8s8 for performance. this instruction might
      suffer from saturation issues: it can happen that the output does not fit into a 16-bit integer and has to be clamped (saturated) to fit.
    tier: PRIMARY
    contested: False
    source: Quantize ONNX models | onnxruntime

### id: 396cf9ccb287#0c5a967c1e

- **section:** 9.3 Int8 kernels and Zen 4
- **sentence:** This does not occur on CPUs with VNNI or on Arm [W9-C07]. reduce-range (7-bit weights) mitigates it and is not needed with VNNI [W11-C09].
- **cited:**
  - cid: W9-C07
    claim: The ONNX Runtime docs state that the U8S8 saturation issue does not occur on x64 CPUs with VNNI or on Arm.
    quote: There is no such issue on other CPU architectures (x64 with VNNI and Arm®).
    tier: PRIMARY
    contested: False
    source: Quantize ONNX models | onnxruntime
  - cid: W11-C09
    claim: ONNX Runtime's reduce-range option quantizes weights to 7 bits to mitigate U8S8 saturation on AVX2 and non-VNNI AVX512 machines and is not needed on
      machines that support VNNI.
    quote: Reduce-range will quantize the weights to 7 bits. It is designed for the U8S8 format on AVX2 and AVX512 (non-VNNI) machines to mitigate [saturation
      issues](#data-type-selection). This is not needed on machines supporting VNNI.
    tier: PRIMARY
    contested: False
    source: Quantize ONNX Models (ONNX Runtime docs)

### id: e81c24012fdd#0602a204e9

- **section:** 9.3 Int8 kernels and Zen 4
- **sentence:** S8S8 in QOperator format is slow on x86-64 [W9-C08].
- **cited:**
  - cid: W9-C08
    claim: ONNX Runtime docs warn that S8S8 quantization in QOperator format is slow on x86-64 CPUs.
    quote: Note that S8S8 with QOperator will be slow on x86-64 CPUs and should be avoided in general.
    tier: PRIMARY
    contested: False
    source: Quantize ONNX models | onnxruntime

### id: 5626514340b0#335854061b

- **section:** 9.3 Int8 kernels and Zen 4
- **sentence:** Quantize/dequantize overhead can make int8 slower on old devices [W9-C10].
- **cited:**
  - cid: W9-C10
    claim: ONNX Runtime docs note that quantization has overhead (from quantizing and dequantizing), so it is not rare to get worse performance on old devices.
    quote: And quantization has overhead (from quantizing and dequantizing), so it is not rare to get worse performance on old devices.
    tier: PRIMARY
    contested: False
    source: Quantize ONNX models | onnxruntime

### id: d3bc3e2b7fb4#712c65b3ee

- **section:** 9.3 Int8 kernels and Zen 4
- **sentence:** Several ONNX Runtime issues report int8 slower than fp32 on CPU (secondary) [W9-C13].
- **cited:**
  - cid: W9-C13
    claim: Several ONNX Runtime GitHub issues report int8-quantized models running slower than their fp32 versions on CPU.
    quote:
    tier: SECONDARY
    contested: False
    source: [Performance] INT8 quantized model run slower than FP32 model · Issue #20052 · microsoft/onnxruntime

### id: e47518148824#30295b9282

- **section:** 9.3 Int8 kernels and Zen 4
- **sentence:** In one int8 kernel (rnnoise-rs), the AVX-512 VNNI path was slower than AVX2 on Zen 4 (contested) [W9-C11].
- **cited:**
  - cid: W9-C11
    claim: In the rnnoise-rs int8 kernel, the AVX-512 VNNI path measured slower than the AVX2 path on Zen 4.
    quote: found by measuring on a zen 4 core (ryzen 7 7800x3d, reports avx512f + avx512bw + avx512vnni), same binary, same machine, one run each, int8 path
      only, plain cargo bench with runtime detection: int8 neural net full frame tier v4 (vpdpbu..." title: "x86-64: tier v4 (vnni) measures slower than tier v3
      (avx2) on zen 4
    tier: PRIMARY
    contested: True
    source: x86-64: tier v4 (VNNI) measures slower than tier v3 (AVX2) on Zen 4 · Issue #16 · Mumcord/rnnoise-rs

### id: b23c54a3f022#77107e69af

- **section:** 9.3 Int8 kernels and Zen 4
- **sentence:** The stated reason: Zen 4 double-pumps 512-bit µops, and VNNI needs an extra bias step, so the MAC rate per cycle matches AVX2 with more work
  [W9-C12].
- **cited:**
  - cid: W9-C12
    claim: The rnnoise-rs issue explains that VNNI's VPDPBUSD needs a per-64-byte-chunk bias step and that Zen 4 double-pumps 512-bit µops, so a chunk costs 2
      µops for the multiply-accumulate plus 2 for the bias plus the loads, which gives the same per-cycle MAC rate as the AVX2 tier with extra work.
    quote: vpdpbusd is unsigned × signed, so simd/x8664/vnni.rs pays one vpaddb per 64-byte chunk to bias the weights by +128. zen 4 double-pumps 512-bit μops,
      so a chunk costs 2 μops for the multiply-accumulate plus 2 for the bias plus the loads - the same per-cycle mac rate as the avx2 tier (pmovsxbw + pmaddwd,
      one μop each), with extra work.
    tier: PRIMARY
    contested: False
    source: x86-64: tier v4 (VNNI) measures slower than tier v3 (AVX2) on Zen 4 · Issue #16 · Mumcord/rnnoise-rs

### id: c2999f3f65ee#954fbe4964

- **section:** 9.4 Overlapping windows: the re-decode cost
- **sentence:** Buffered streaming with large overlapping context narrows the streaming–offline gap but adds a lot of redundant computation [W9-C15].
- **cited:**
  - cid: W9-C15
    claim: Adding large overlapping left/right context buffers to each chunk narrows the streaming-offline accuracy gap but requires significant redundant
      computation on the overlapping segments.
    quote: The accuracy gap between streaming and offline models can be reduced by using large overlapping buffers where left and right contexts are added to
      each chunk of audio, however, this requires significant redundant computations for overlapping segments.
    tier: PRIMARY
    contested: False
    source: Stateful Conformer with Cache-based Inference for Streaming Automatic Speech Recognition

### id: 9eeb8bed1c91#797c26f9a1

- **section:** 9.4 Overlapping windows: the re-decode cost
- **sentence:** NVIDIA's Parakeet Unified pipeline supports only buffered streaming, recomputing left context for each chunk [W9-C20].
- **cited:**
  - cid: W9-C20
    claim: NVIDIA's model card says the current Parakeet-unified-en-0.6b inference pipeline supports only buffered streaming, recomputing left context for each
      chunk.
    quote: The current inference pipeline supports only buffered streaming (left context is recomputed for each chunk) that can be longer than cache-aware
      streaming.
    tier: PRIMARY
    contested: False
    source: nvidia/parakeet-unified-en-0.6b model card

### id: 346117867947#6020bec08a

- **section:** 9.4 Overlapping windows: the re-decode cost
- **sentence:** Its default left context is 5.6 s, the training value, and NVIDIA suggests tuning it for accuracy versus speed [W9-C21].
- **cited:**
  - cid: W9-C21
    claim: Parakeet-unified-en-0.6b uses 5.6 s of left context by default in streaming, the value used in training, and NVIDIA suggests tuning it for the
      accuracy/speed trade-off.
    quote: For the left context we use 5.6s by default (5.6s was used during the model training), but you can try to find the optimal value for better
      accuracy/speed trade-off.
    tier: PRIMARY
    contested: False
    source: nvidia/parakeet-unified-en-0.6b model card

### id: ebd191ea0474#d31192cd7f

- **section:** 9.4 Overlapping windows: the re-decode cost
- **sentence:** Accuracy holds down to 240 ms latency and degrades at 160 ms [W9-C22].
- **cited:**
  - cid: W9-C22
    claim: NVIDIA reports Parakeet-unified-en-0.6b beats earlier NVIDIA transducers offline and in streaming down to 240 ms latency, but degrades at 160 ms for
      lack of right context.
    quote: Parakeet-unified-en-0.6b model outperforms previous NVIDIA transducer-based models in offline and streaming (up to 240ms latency) inference modes. At
      160ms latency, the unified model start to degrade because of the ansence of enough right context, yielding slightly to the strong streaming baseline.
    tier: PRIMARY
    contested: False
    source: nvidia/parakeet-unified-en-0.6b model card

### id: fe1891429f8c#9bd9d21448

- **section:** 9.4 Overlapping windows: the re-decode cost
- **sentence:** A sherpa-onnx PR changes left-context handling to fix buffered streaming for this model (secondary) [W9-C24].
- **cited:**
  - cid: W9-C24
    claim: A sherpa-onnx pull request changes left-context handling and reset behaviour to fix buffered streaming for NeMo Parakeet Unified.
    quote:
    tier: SECONDARY
    contested: False
    source: Fix buffered streaming for NeMo Parakeet Unified · Pull Request #4133 · k2-fsa/sherpa-onnx

### id: 6373271e2bfe#efea4dfea3

- **section:** 9.4 Overlapping windows: the re-decode cost
- **sentence:** Cache-aware models avoid overlap, are much faster than buffered ones, and the gap grows with bigger buffers or smaller chunks [W9-C16, W9-C17].
- **cited:**
  - cid: W9-C16
    claim: Caching intermediate activations from previous chunks removes the need for buffers or overlapping chunks and drastically reduces computation compared
      with buffer-based methods.
    quote: The caching removes the requirement of any buffer or overlapping chunks which results in avoiding any unnecessary duplicate computations. It
      drastically reduces the computation cost when compared to traditional buffer-based methods.
    tier: PRIMARY
    contested: False
    source: Stateful Conformer with Cache-based Inference for Streaming Automatic Speech Recognition
  - cid: W9-C17
    claim: Cache-aware streaming models were significantly faster than buffered streaming models, and this speed gap can be significantly higher with a larger
      buffer size or smaller chunk size.
    quote: It makes the cache-aware streaming models significantly faster than buffered streaming models. This speed gap can be significantly higher with a
      larger buffer size or smaller chunk size.
    tier: PRIMARY
    contested: False
    source: Stateful Conformer with Cache-based Inference for Streaming Automatic Speech Recognition

### id: 4da1c9d0ee27#deae0d77c8

- **section:** 9.4 Overlapping windows: the re-decode cost
- **sentence:** Buffered RNNT was less robust to buffer and chunk settings [W9-C18].
- **cited:**
  - cid: W9-C18
    claim: In NVIDIA's experiments, buffered RNNT streaming was not robust to buffer and chunk size settings, while cache-aware models were more robust and more
      accurate at lower latency.
    quote: Additionally, in our experiments the performance of the buffered RNNT was not robust to the buffer and chunk size parameters, while cache-aware
      models were more robust and showed better accuracy with lower latency.
    tier: PRIMARY
    contested: False
    source: Stateful Conformer with Cache-based Inference for Streaming Automatic Speech Recognition

### id: dd3b631dbf15#eaf93ef348

- **section:** 9.4 Overlapping windows: the re-decode cost
- **sentence:** Caching needs a model trained with limited contexts [W9-C19], so for dictatr's fixed model the reachable lever is the left-context length
  (inferred) [W9-C19, W9-C21].
- **cited:**
  - cid: W9-C19
    claim: For the cache-aware chunk-aware model, accuracy is identical in offline and streaming evaluation because training and evaluation use the same limited
      contexts.
    quote: The accuracy of our streaming model is exactly the same when evaluated in offline and streaming modes as training and evaluation have the same
      limited contexts.
    tier: PRIMARY
    contested: False
    source: Stateful Conformer with Cache-based Inference for Streaming Automatic Speech Recognition
  - cid: W9-C21
    claim: Parakeet-unified-en-0.6b uses 5.6 s of left context by default in streaming, the value used in training, and NVIDIA suggests tuning it for the
      accuracy/speed trade-off.
    quote: For the left context we use 5.6s by default (5.6s was used during the model training), but you can try to find the optimal value for better
      accuracy/speed trade-off.
    tier: PRIMARY
    contested: False
    source: nvidia/parakeet-unified-en-0.6b model card

### id: 8555d87efdc3#beb1585cf0

- **section:** 9.5 Quantization recipes and their accuracy cost
- **sentence:** | Recipe | Model / data | Result | cids |
- | Dynamic int8, per-tensor (sherpa upstream) | TDT v3, 72 FLEURS clips | 18.26% vs 8.28% fp32 WER | W11-C01 |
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

### id: ac55861427e9#9e0c47d5db

- **section:** 9.5 Quantization recipes and their accuracy cost
- **sentence:** | Recipe | Model / data | Result | cids |
- | Per-channel int8 | same | 20.23% (contested) | W11-C02 |
- **cited:**
  - cid: W11-C02
    claim: In the same Vesper FLEURS test, per-channel INT8 did not help Parakeet TDT v3, scoring 20.23% WER against 18.26% for the shipped INT8 and 8.28% for
      FP32.
    quote: Parakeet TDT v3 INT8 scored **18.26% WER** against **8.28%** for the same model in FP32. Per-channel INT8 did not help (20.23%).
    tier: PRIMARY
    contested: True
    source: Replace dynamic INT8 Parakeet CPU artifacts with 4-bit weight-only quantization (Vesper issue #251)

### id: f4fb66aa8305#7f8f3a81ba

- **section:** 9.5 Quantization recipes and their accuracy cost
- **sentence:** | Recipe | Model / data | Result | cids |
- | Per-channel int8, MatMul only, Conv fp32 | TDT v3, author's test | 7.0% at 5.3x RT vs per-tensor 23.2% at 5.8x, fp32 6.5% at 2.6x (contested) | W11-C03,
  W11-C04 |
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

### id: 4c18b28bd5fb#8d1b2a7f37

- **section:** 9.5 Quantization recipes and their accuracy cost
- **sentence:** | Recipe | Model / data | Result | cids |
- | Per-channel MatMul-only re-quant | TDT v3, WordFlow | 11.1%, no truncations, faster than shipped int8 | W11-C06 |
- **cited:**
  - cid: W11-C06
    claim: WordFlow's own per-channel dynamic int8 re-quantization of the fp32 encoder, MatMuls only, gave 11.1% WER with no truncations at 881 MB and 1.45 GB
      of memory, and ran faster than the existing int8.
    quote: Re-quantizing the fp32 encoder ourselves (per-channel dynamic int8 on MatMuls only) gave **11.1% WER with no truncations, at 881 MB and 1.45 GB of
      memory**. It also ran faster than the current int8.
    tier: PRIMARY
    contested: False
    source: Run Parakeet v3 in full precision: its int8 encoder drops sentences (WordFlow PR #88)

### id: 710899438020#73572dd844

- **section:** 9.5 Quantization recipes and their accuracy cost
- **sentence:** | Recipe | Model / data | Result | cids |
- | Weight-only int4 (MatMulNBits, block 32) | TDT v3 | 8.72%, 680 MB encoder, 421 vs 261 ms/clip | W11-C13 |
- **cited:**
  - cid: W11-C13
    claim: In Vesper's test, 4-bit weight-only quantization (ONNX Runtime MatMulNBits, block 32, symmetric, FP32 activations) scored 8.72% WER with a 680 MB
      encoder versus 652 MB for the shipped INT8, at about 1.6x the median decode time (421 vs 261 ms per clip).
    quote: **4-bit weight-only quantization** (ONNX Runtime `MatMulNBits`, block 32, symmetric; activations stay FP32) scored **8.72%**. Its encoder is 680 MB,
      against 652 MB for the shipped INT8, and median decode time is about 1.6× (421 vs 261 ms per clip).
    tier: PRIMARY
    contested: False
    source: Replace dynamic INT8 Parakeet CPU artifacts with 4-bit weight-only quantization (Vesper issue #251)

### id: f7ca67c34d29#22b4cd371b

- **section:** 9.5 Quantization recipes and their accuracy cost
- **sentence:** | Recipe | Model / data | Result | cids |
- | Weight-only int4 | v2 / Unified, 94 clips | 4.95→5.05%, 5.45→5.75%, within noise, slower | W11-C14 |
- **cited:**
  - cid: W11-C14
    claim: For Parakeet v2 and Parakeet Unified, 4-bit weight-only showed no gain on 94 held-out clips (v2 4.95% to 5.05%, Unified 5.45% to 5.75%), both within
      noise and slower.
    quote: Parakeet v2 and Unified: 4-bit weight-only showed no gain on 94 held-out clips (v2 4.95% → 5.05%, Unified 5.45% → 5.75%; both within noise and
      slower).
    tier: PRIMARY
    contested: False
    source: Replace dynamic INT8 Parakeet CPU artifacts with 4-bit weight-only quantization (Vesper issue #251)

### id: 3fc419492ef7#9eabb9970d

- **section:** 9.5 Quantization recipes and their accuracy cost
- **sentence:** | Recipe | Model / data | Result | cids |
- | fp16 on CPU | TDT v3, WordFlow | matches fp32 at 10.3%, 3x slower | W11-C18 |
- **cited:**
  - cid: W11-C18
    claim: In WordFlow's Parakeet v3 comparison, fp16 matched fp32 at 10.3% WER with no cut-short outputs but was 3x slower on CPU, while the int8 export had
      19.3% WER and 5 cut-short or empty outputs.
    quote: | model                 | word error rate | cut short / empty        | | --------------------- | --------------- | ------------------------ | | v3
      int8 (before)      | 19.3%           | 5                        | | **v3 fp32 (this PR)** | **10.3%**       | **0**                    | | v3 fp16
      | 10.3%           | 0 (but 3x slower on CPU) |
    tier: PRIMARY
    contested: False
    source: Run Parakeet v3 in full precision: its int8 encoder drops sentences (WordFlow PR #88)

### id: 7a626513ee4f#889de1abce

- **section:** 9.5 Quantization recipes and their accuracy cost
- **sentence:** The v3 int8 loss comes from the encoder, not the decoder [W11-C05].
- **cited:**
  - cid: W11-C05
    claim: WordFlow found the Parakeet v3 int8 accuracy loss comes from the int8 encoder: an fp32 encoder with the int8 decoder is fine, while an int8 encoder
      with the fp32 decoder is not.
    quote: v3 int8 (before) 19.3% 5 v3 fp32 (this pr) 10.3% 0 v3 fp16 10.3% 0 (but 3x slower on cpu) v2 int8 11.0% 0 - the cause is the int8 encoder. an fp32
      encoder with the int8 decoder is fine; an int8 encoder with the fp32 decoder is not.
    tier: PRIMARY
    contested: False
    source: Run Parakeet v3 in full precision: its int8 encoder drops sentences (WordFlow PR #88)

### id: 02047827117b#9d2b5ea066

- **section:** 9.5 Quantization recipes and their accuracy cost
- **sentence:** The v3 int8 export drops whole sentences, especially quiet speech [W11-C26], and +2 dB brought one back [W11-C27].
- **cited:**
  - cid: W11-C26
    claim: WordFlow reports that Parakeet v3's int8 export drops whole sentences, especially quieter speech, and sometimes returns nothing.
    quote: Parakeet v3's **int8** export drops whole sentences, especially quieter speech, and sometimes returns nothing at all.
    tier: PRIMARY
    contested: False
    source: Run Parakeet v3 in full precision: its int8 encoder drops sentences (WordFlow PR #88)
  - cid: W11-C27
    claim: WordFlow reports that Parakeet v3's int8 export drops whole sentences and is also very sensitive to input level: +2 dB was enough to bring back a
      dropped sentence.
    quote: parakeet v3's int8 export drops whole sentences, especially quieter speech, and sometimes returns nothing at all. for example, "help me update and
      modernize this resume" came back as "", and "here make it an html demo link to start" came back as "here.". it is also very sensitive to input level: +2
      db was enough to bring back a dropped sentence.
    tier: PRIMARY
    contested: False
    source: Run Parakeet v3 in full precision: its int8 encoder drops sentences (WordFlow PR #88)

### id: 3b456af26537#3b81f4d4ee

- **section:** 9.5 Quantization recipes and their accuracy cost
- **sentence:** A third party puts the upstream int8 cost at about 1.1 WER points (secondary) (contested) [W9-C14].
- **cited:**
  - cid: W9-C14
    claim: A third-party release states that the upstream sherpa-onnx Parakeet int8 files use quantize_dynamic with per-tensor uint8 activations, costing about
      1.1 WER points, while weight-only int8 (MatMulNBits) avoids this at about 1.5x the CPU time.
    quote:
    tier: SECONDARY
    contested: True
    source: Release Parakeet TDT 0.6B v3 weight-only int8 (sherpa-onnx) · oldcai/LazyTyper-releases

### id: 6a50dcede859#22b4cd371b

- **section:** 9.5 Quantization recipes and their accuracy cost
- **sentence:** Note that for Unified itself the measured int4 comparison showed no gain [W11-C14].
- **cited:**
  - cid: W11-C14
    claim: For Parakeet v2 and Parakeet Unified, 4-bit weight-only showed no gain on 94 held-out clips (v2 4.95% to 5.05%, Unified 5.45% to 5.75%), both within
      noise and slower.
    quote: Parakeet v2 and Unified: 4-bit weight-only showed no gain on 94 held-out clips (v2 4.95% → 5.05%, Unified 5.45% → 5.75%; both within noise and
      slower).
    tier: PRIMARY
    contested: False
    source: Replace dynamic INT8 Parakeet CPU artifacts with 4-bit weight-only quantization (Vesper issue #251)

### id: e6ddd7bc7c53#64aa6e924e

- **section:** 9.5 Quantization recipes and their accuracy cost
- **sentence:** CPU fp16 MatMul is gated on hardware support and falls back to fp32 otherwise [W11-C17].
- **cited:**
  - cid: W11-C17
    claim: The ONNX Runtime v1.30.0 release notes state that CPU FP16 Gemm and MatMul execution is gated on hardware acceleration and that CPU-assigned FP16
      nodes without a matching kernel fall back to FP32.
    quote: CPU FP16 `Gemm` and `MatMul` execution is gated on hardware acceleration. CPU-assigned FP16 nodes without a matching kernel now fall back to FP32
    tier: PRIMARY
    contested: False
    source: ONNX Runtime v1.30.0 release notes

### id: 406341092d1f#a699293a9c

- **section:** 9.5 Quantization recipes and their accuracy cost
- **sentence:** ONNX Runtime recommends dynamic quantization for transformer-type models [W11-C07]; on Whisper-small, static was slower and less accurate
  [W11-C10].
- **cited:**
  - cid: W11-C07
    claim: ONNX Runtime recommends dynamic quantization for RNNs and transformer-based models and static quantization for CNN models.
    quote: In general, it is recommended to use dynamic quantization for RNNs and transformer-based models, and static quantization for CNN models.
    tier: PRIMARY
    contested: False
    source: Quantize ONNX Models (ONNX Runtime docs)
  - cid: W11-C10
    claim: On Whisper-small, static quantization was both slower and less accurate than dynamic quantization, contrary to the authors' expectation.
    quote: 7.2. dynamic vs. static quantization in theory, static quantization should reduce runtime overhead by fixing scales in advance, trading a small loss
      in accuracy for faster inference. surprisingly, in whisper-small we observed the opposite: static quantization was both slower and less accurate.
    tier: PRIMARY
    contested: False
    source: Quantizing Whisper: How Design Choices Affect ASR Performance

