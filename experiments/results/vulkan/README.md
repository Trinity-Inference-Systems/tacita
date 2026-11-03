# Vulkan final recognizer (transcribe.cpp) in the daemon

The GPU benchmark (`../gpu`, GPU section of `experiments/README.md`) found that transcribe.cpp v0.4.1 on Vulkan, running the GGUF Q8_0 export of Parakeet Unified English, matched sherpa-onnx's accuracy and cut release-to-text and CPU time. This directory checks the product port of that path:

- `internal/speech/vulkan.go`: the recognizer, built with `-tags vulkan`.
- `internal/daemon/build.go`: `asr.engine = "vulkan"`, with sherpa-onnx as the fallback.
- `internal/models`: the GGUF file, installed by `dictatr models install --vulkan`.
- `scripts/install --vulkan`: the build and install script.

It also measures how memory develops over long runs and picks the session policy.

Machine: Ryzen 7 8845H, Radeon 780M (Mesa RADV), as in `../gpu`. Every run used the same Unified Q8_0 GGUF (`handy-computer/parakeet-unified-en-0.6b-gguf` at `7e948f21…`, sha256 `4b50b6dd…f38795`) and 4 CPU threads. Each run took the whole machine through `data/bench-run -x`. The machine was shared with other agents' work: each `.txt` records the 1-minute load at its start and after every pass. Where the load at the start of a run is high, it is lagging load from jobs that finished as the run began.

## Reproduce

```sh
experiments/gpubench/build.sh        # data/gpu: transcribe.cpp v0.4.1 (Vulkan) and the GGUF models
experiments/vulkanbench/build.sh     # data/vulkan/bin/{vulkanbench,evaldaemon-vk}, -tags vulkan
experiments/vulkanbench/run.sh       # mem-*.txt: memory under each session policy (FLEURS, 647 clips)
experiments/vulkanbench/e2e.sh       # e2e-*.txt, *.jsonl.gz: the 24 dictations through the daemon
cd experiments/results/vulkan
uv run --script ../../eval/wer_normalized.py e2e-dict-sherpa-speed1.jsonl.gz e2e-dict-vk-speed1.jsonl.gz
```

`vulkanbench` decodes each FLEURS clip whole through `speech.Vulkan`, pass after pass. Every 50 decodes it reports:

- RSS from `/proc/self/status`: anonymous memory, file pages and the peak.
- The amdgpu GTT and VRAM of the process, from its DRM fdinfo.

Go's own heap is returned to the system before each sample. It reads each WAV just before decoding it, so the anonymous RSS is the library's (`go=` stays at 1 MB). `evaldaemon` (`experiments/evaldaemon`, built with the tag) replays the dictations through `daemon.BuildEngines` and the real daemon. `EVAL_GGUF` sets `asr.engine = "vulkan"` and `asr.final_gguf`.

## The port is the benchmarked decoder

`speech.Vulkan` produced the same transcripts as gpubench's `tcpp` engine for all 647 FLEURS utterances (`mem-fleurs-keep.jsonl.gz` against `../gpu/oracle-fleurs-vk-unified.jsonl.gz`), so FLEURS WER is unchanged (4.88% plain in gpubench's scoring, 3.48% whisper-normalized). This held for every session policy below, each checked on its first pass; only the first run's transcripts are kept. Whole-clip latency was p50 0.145–0.157 s and p90 0.197–0.220 s (no trimming, at loads of 2.7–3.9), against 0.127 s and 0.174 s in `../gpu` at load 1.6. Loading the model and running the probe decode took 0.36–0.77 s.

## Memory: trim when idle

The GPU README reported anonymous RSS growing from 0.05 to 0.69 GB over 647 decodes. In that run gpubench had read all 647 clips into memory first, which is 390 MiB of float32 audio (6,388 s at 16 kHz). Without the clips, the library's own growth is about 0.2 GB, and it levels off.

Anonymous RSS (MB) after warm-up and after each pass of 647 FLEURS decodes. GTT stayed at 706 MB and VRAM at 4–5 MB in every run.

| Policy (`vulkanbench` flags) | After warm-up | Pass 1 | Pass 2 | Pass 3 | Pass 4 | Peak RSS (anon + file) |
| --- | --- | --- | --- | --- | --- | --- |
| Keep one session (`mem-fleurs-keep`) | 55 | 248 | 253 | 256 | 257 | 340 |
| New session after every decode, as Hex does (`-rotate 1`) | 55 | 266 | 266 | 285 | 288 | 375 |
| `malloc_trim` after every decode (`-trim`) | 55 | 108 | 114 | 119 | 122 | 226 |
| Both (`-rotate 1 -trim`) | 45 | 118 | 128 | 133 | 138 | 241 |

The pass columns are the samples at decodes 650, 1300, 1950 and 2588.

- **Bounded either way:** with one session kept, anonymous memory reaches about 250 MB in the first pass and gains 9 MB over the next three.
- **Rotation does not help:** a new session after every decode (Hex's policy) ends 30 MB higher.
- **The growth is freed heap that glibc keeps:** `malloc_trim(0)` hands it back. After every decode it holds memory at 108–138 MB, half of the 250 MB, and takes p50 1 ms, max 3 ms (`mem-fleurs-trim`). Decodes in that run were 0.161–0.175 s p50, against 0.145–0.157 s without trimming. Every decode may then fault its pages back in, but the run started at load 10, so that cost is not resolved.

The daemon decodes in bursts during a dictation, then sits idle. So the daemon trims once no decode has run for 1 s (`speech.VulkanConfig.TrimIdle`). This was tested with two interleaved pairs of runs. Each run made two passes and paused 1.5 s every 50 decodes, standing in for the gap between dictations:

| Run | Anon at rest after pass 1 / 2 (MB) | Peak RSS (MB) | Decode p50 / p90 (pass 1, pass 2) | First decode after a pause, p50 (pass 1, pass 2) |
| --- | --- | --- | --- | --- |
| keep a | 242 / 249 | 334 | 0.156 / 0.216, 0.143 / 0.199 s | 0.197, 0.177 s |
| idle trim a | 113 / 112 | 305 | 0.139 / 0.190, 0.135 / 0.188 s | 0.197, 0.183 s |
| keep b | 240 / 245 | 330 | 0.146 / 0.205, 0.150 / 0.205 s | 0.194, 0.183 s |
| idle trim b | 108 / 119 | 321 | 0.155 / 0.213, 0.165 / 0.228 s | 0.209, 0.199 s |

- **Memory at rest halves:** with the idle trim it sits at 108–119 MB between bursts, against 240–249 MB.
- **Peak barely moves:** the peak inside a burst stays near the untrimmed level (305–321 MB against 330–334 MB).
- **Decode times are unchanged:** within the run-to-run spread.
- **The first decode after a pause is slower in both arms** (by about 40 ms; GPU clocks ramping down when idle, not measured). The idle trim adds 9 ms to it on average (13 such decodes per pass), within the spread between the two pairs.

## Through the daemon: 24 dictations

These runs used `evaldaemon` and one binary built with `-tags vulkan`. Only `asr.engine` differs between engines, with the defaults otherwise (pre-roll 0.4 s, VAD threshold 0.5). Latency is from Stop to paste. WER is from `wer_normalized.py`, with a paired bootstrap over the dictations; `whisper` is the normalization `../gpu` uses.

| Run | Engine | WER plain | WER whisper | Stop to paste p50 / p90 / max | 1-minute load |
| --- | --- | --- | --- | --- | --- |
| Real time (`-speed 1`) | sherpa-onnx | 5.65% | 4.32% | 0.30 / 0.55 / 0.65 s | 12.5 → 2.2 (lagging) |
| Real time (`-speed 1`) | Vulkan | 5.47% | 4.14% | 0.08 / 0.19 / 0.30 s | 2.0 → 2.7 |
| Unpaced (`-speed 0`) | sherpa-onnx | 6.26% | 5.07% | 1.14 / 1.76 / 2.08 s | 6–13 |
| Unpaced (`-speed 0`) | Vulkan | 6.17% | 4.32% | 0.24 / 0.34 / 0.38 s | 10–13 |

- **Accuracy ties, as in `../gpu`:** in real time Vulkan scores 4.14% against 4.32%, a difference of −0.19 points (95% interval −0.56 to +0.19). The GPU README had 4.18% against 4.37% in `transcript.Stream`.
  - In the unpaced runs the difference is −0.74 points (−1.33 to −0.23). Those runs were not quiet, and unpaced evaldaemon does not give run-independent text: its sherpa run and the fallback run below disagree on one of three dictations. Read that as noise, not a gain.
- **Latency falls as in `../gpu`:**
  - **Release to text:** p50 0.30 s becomes 0.08 s, and p90 0.55 s becomes 0.19 s. Paired by dictation, Vulkan was faster on 20 of 24, by a median of 0.14 s.
  - **Comparison with `../gpu`:** its Finish times were 0.33 / 0.51 s for sherpa-onnx and 0.15 / 0.20 s for Vulkan. Stop to paste is lower at p50 because some dictations are already decoded at Stop: 7 sherpa-onnx and 10 Vulkan dictations pasted within 10 ms.
  - **Unpaced:** audio arrives faster than sherpa-onnx decodes, so a queue builds before Stop. Vulkan clears it in 0.24 s p50 against 1.14 s.
  - **Earlier sherpa-onnx run:** a real-time sherpa-onnx run made while other jobs were finishing gave the same transcripts and 0.30 / 0.52 / 0.66 s. It was replaced by the run above.

## Fallback and install

- **Broken model** (`e2e-dict-fallback-speed0`): with `EVAL_GGUF` pointing at the first 1 MB of the GGUF file, warm-up logged `Vulkan final ASR failed, using sherpa-onnx: transcribe.cpp loading …/broken.gguf: gguf load error`. All three dictations were transcribed and pasted by sherpa-onnx.
- **Missing model or a build without the tag:** `daemon.BuildEngines` logs `Vulkan final ASR unavailable, using sherpa-onnx: …` and builds the sherpa-onnx refiner (`TestFinalRefinerChoice`, both with and without `-tags vulkan`).
- **Decode failure:** a failed decode is retried on sherpa-onnx, and the GPU model is freed and not used again until the engines are rebuilt (`TestFallbackRefiner*`).
- **`scripts/install --vulkan`,** run with `HOME` pointing at a temporary directory (`CMAKE_BUILD_PARALLEL_LEVEL=4`):
  - It built transcribe.cpp at the pinned commit and cached the build under `$XDG_CACHE_HOME/dictatr`. A second run, after deleting the cache's completion stamp, rebuilt incrementally and wrote its output to `build.log`. The clean build time was not measured: the first run continued a build that had been interrupted, and its install took 1 m 59 s.
  - It shipped `libtranscribe.so.0.4` and `libggml{,-base,-cpu,-vulkan}.so.0` in `lib/` beside the binary. They have a `$ORIGIN` runpath, and `ldd` resolves them all from there.
  - It added the transcribe.cpp and ggml licenses.
  - The installed binary, run headless (`dictatr run --input … --no-ui`) with `asr.engine = "vulkan"`, logged `final ASR on Vulkan0 (transcribe.cpp)`.
- **Plain `scripts/install`** in a temporary `HOME` installed the same files as before: the binary, the two sherpa-onnx libraries and seven license files.

## Recommendation

- **Ship it optional, off by default.** sherpa-onnx stays the default engine, and plain installs are unchanged.
- **On a machine with a working Vulkan driver, opt in with:**
  - `scripts/install --vulkan`
  - `dictatr models install --vulkan`
  - `asr.engine = "vulkan"`

  This gives the same accuracy, release-to-text p90 0.55 → 0.19 s, and about a sixth of the CPU time (`../gpu`).
- **Session policy:** keep one session and trim the heap after 1 s idle. Do not rotate sessions.

## Open

- **Hardware:** only Mesa RADV on this RDNA3 iGPU was measured.
- **Startup with no Vulkan loader:** the `-tags vulkan` binary links `libvulkan.so.1` through `libggml-vulkan`. It does not start on a system without a Vulkan loader. A broken driver can also crash the process while the backend registers, before any fallback can run (transcribe.cpp's documented limitation). Only machines that can build it (`glslc`, Vulkan headers) should use `--vulkan`.
- **Library log line:** on a load failure, transcribe.cpp writes its warning to stderr without a trailing newline (`parakeet: short read for tensor …`).
