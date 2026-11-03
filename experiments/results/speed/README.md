# Same model, less CPU: ONNX Runtime settings and re-decode volume

Parakeet Unified English 0.6B int8 (final recognizer) and the zh-en streaming zipformer (live preview), sherpa-onnx 1.13.8 Go bindings, Ryzen 7 8845H (8 cores / 16 threads), Linux. Level normalization as in the daemon (`-norm`, `NORM=prod`).

## What was built

- `speech.EngineOptions{Threads, Spinning, MemPattern, BlankPenalty}` with `NewOfflineWith`, `NewRefinerWith`, `NewStreamingWith`; the old constructors keep ONNX Runtime's defaults. Non-default session options are written once to a content-named file in the cache directory (`ort-<hash>.conf`: `SessionConfig.session.intra_op.allow_spinning=0`, `SessionConfig.session.inter_op.allow_spinning=0`, `EnableMemPattern=0`) and passed as `Provider: "cpu:<file>"`. Applied: under `strace` sherpa-onnx's C++ side opens the file while loading, and the settings change CPU and RSS as measured below while leaving the text identical.
- `speech.Token.LogProb`: the decoder's per-token log-probability (see `../decoder`).
- asrlab and gpubench flags `-threads`, `-spin`, `-mempattern`, `-blank`; gpubench `-live DIR` (stream mode also feeds the live preview recognizer every 100 ms block and flushes it at Stop inside the timed span, as the daemon does) and `-mode live` (the preview recognizer alone, plus CPU while idle afterwards); gpubench prints RSS after decodes 1, 2, 3, 10 and 100.

## Method

- **Timing** (`experiments/gpubench/speed.sh`): each run has the machine to itself (`data/bench-run -x`) and starts below 1-minute load 3; the load during the run is in each `.txt` (mean 1.0–3.2 for the stream and live runs; 3.7–5.0 for the FLEURS runs, 9.4 for 8 spinning threads, which is the run's own threads).
  - *Stream*: the 24 dictations (1,124 s) through `transcript.Stream` at real time, live preview fed alongside; latency = Stop to final text (preview flush + `Finish`), the daemon's release-to-text. CPU = whole-process CPU over the run / audio seconds.
  - *FLEURS*: the 647 sentences (6,388 s) decoded whole, one pass; latency = decode time.
  - *Live*: 6 dictations (274 s) into the preview recognizer alone at real time.
- **Same text**: deterministic `SPEED=0` stream (`redecode.sh`, `same.txt`) and FLEURS one-pass hypotheses (`identical.txt`).
- **Re-decode sweep** (`experiments/asrlab/redecode.sh`): `transcript.Stream` options one at a time on the 24 dictations, `SPEED=0`; WER paired against the default with `experiments/eval/wer_normalized.py` (`redecode-scores.txt`). Finish latency here is decode-awaited on a shared machine and only indicative. The whispered copies (`redecode-whisper-*`) were to test finalists; no setting qualified, so only the default ran there (11.26% plain WER, decoded/audio 2.97).

Reproduce (from the repository root):

```
go build -o /tmp/gpubench ./experiments/gpubench && experiments/gpubench/speed.sh     # ~2 h 40 min, exclusive
go build -o /tmp/asrlab ./experiments/asrlab && experiments/asrlab/redecode.sh        # 16 runs, one bench slot each
```

## Thread-pool spinning and threads

Production stream with the live preview, 24 dictations at real time:

| Threads, spinning | Release-to-text p50 / p90 / max | CPU-s per audio-s | RSS peak |
| --- | --- | --- | --- |
| 4, on (today) | 0.360 / 0.547 / 0.740 s | 1.111 | 1,833 MB |
| **4, off** | 0.411 / 0.581 / 0.787 s | **0.488** | 1,819 MB |
| 8, on | 0.324 / 0.506 / 0.614 s | 2.117 | 1,818 MB |
| **8, off** | 0.352 / 0.484 / 0.714 s | 0.637 | 1,839 MB |
| 4, off, memory pattern off | 0.405 / 0.610 / 0.815 s | 0.489 | 1,638 MB |
| 4, on, no live preview (as `../gpu`) | 0.325 / 0.520 / 0.689 s | 0.519 | 1,781 MB |

FLEURS sentences decoded whole:

| Threads, spinning | Decode p50 / p90 | CPU-s per audio-s |
| --- | --- | --- |
| 4, on (today) | 0.385 / 0.576 s | 0.185 |
| 4, off | 0.415 / 0.620 s | 0.129 |
| 8, on | 0.347 / 0.511 s | 0.343 |
| 8, off | 0.374 / 0.545 s | 0.175 |

Live preview recognizer alone (4 threads): spinning on 0.582 CPU-s per audio-s, block decode p50 1 ms / p90 22 ms, 0.028 cores in the 5 s after the stream; off 0.105 CPU-s per audio-s, p50 1 ms / p90 25 ms, 0.000 cores idle.

- **Spinning is most of the daemon's dictation CPU.** The preview recognizer gets 100 ms of audio at a time and works ~1 ms of it; with spinning its 4 threads busy-wait the rest. Turning it off cuts the preview's CPU 5.5× and the whole dictation path from 1.11 to 0.49 CPU-s per audio-s (−56%), now below the final recognizer alone with spinning (0.52).
- Cost at 4 threads: release-to-text +51 ms p50, +34 ms p90; whole-sentence decodes +30 / +44 ms. Inside the 100 ms added-latency bar.
- **8 threads without spinning beats today's default on both axes on this machine**: p50 0.352 vs 0.360 s, p90 0.484 vs 0.547 s, 0.637 vs 1.111 CPU-s per audio-s. 8 threads with spinning is fastest at p50 but doubles CPU (2.1).
- Text is unchanged by every setting: 0 of 24 dictations differ at `SPEED=0` (spinning off, memory pattern off, 8 threads, both off; the default run twice also matches) and 0 of 647 FLEURS hypotheses differ.

## Memory pattern

RSS after the first decodes (FLEURS, 10.6 s, 10.6 s, 8.8 s clips; peak after all 647):

| Setting | After 1 / 2 / 3 decodes | Peak | Decode p50 / p90 |
| --- | --- | --- | --- |
| Pattern on, spinning on | 1,498 / 1,567 / 1,611 MB | 2,145 MB | 0.385 / 0.576 s |
| Pattern off, spinning on | 1,472 / 1,474 / 1,518 MB | 2,078 MB | 0.385 / 0.574 s |
| Pattern on, spinning off | 1,484 / 1,553 / 1,597 MB | 2,128 MB | 0.415 / 0.620 s |
| Pattern off, spinning off | 1,486 / 1,487 / 1,532 MB | 2,069 MB | 0.410 / 0.608 s |

- With the pattern on, the second decode of a same-length clip adds ~70 MB; off, nothing. Off saves 60–70 MB at peak on whole sentences and 181 MB on the production stream (1,819 → 1,638 MB), at no measurable time cost (identical FLEURS latency; stream p90 +29 ms within run-to-run noise of the other columns). Memory still grows with input length either way (the arena is kept; it was not tested off).

## Re-decode volume (`transcript.Stream` options)

24 dictations, `SPEED=0`; Context,MaxWindow,MinGap,PauseCut,StableTail, 0 = default 4,15,0.6,1,1. Difference = default minus setting, Whisper normalization, paired 95% interval (negative = worse).

| Setting | Decoded / audio | WER | Difference | S/D/I |
| --- | --- | --- | --- | --- |
| default | 2.89 | 4.37% | | 70/15/9 |
| Context 3 | 2.69 | 5.72% | −1.35 [−3.39, −0.14] | 70/45/8 |
| Context 2 | 2.48 | 4.97% | −0.60 [−1.23, −0.09] | 74/23/10 |
| no context | 2.08 | 5.20% | −0.84 [−1.52, −0.19] | 79/24/9 |
| MaxWindow 10 | 3.38 | 4.23% | +0.14 [−0.27, +0.52] | 66/16/9 |
| MaxWindow 8 | 3.83 | 4.79% | −0.42 [−1.08, +0.14] | 65/31/7 |
| MinGap 0.4 | 2.88 | 4.32% | +0.05 [+0.00, +0.14] | 69/15/9 |
| PauseCut 0.7 | 2.52 | 4.60% | −0.23 [−0.53, +0.05] | 72/18/9 |
| PauseCut 0.8 | 2.63 | 4.55% | −0.19 [−0.51, +0.10] | 73/16/9 |
| StableTail 0.5 | 2.84 | 4.41% | −0.05 [−0.15, +0.00] | 70/15/10 |
| StableTail 0.7 | 2.86 | 4.41% | −0.05 [−0.15, +0.00] | 70/15/10 |

- Nothing lowers decode volume without costing accuracy. Less context is reliably worse (all three intervals exclude zero), and the loss is deletions: with Context 3, `dict-17` loses "have shade provided by pohutukawa trees" and `dict-14` its last ~15 words at window seams (reported to the `internal/transcript` owner; the same seam drop appears with blank penalty 0.5 in `../decoder`). PauseCut 0.7 saves 13% of decoding at −0.23 points (interval reaches −0.53). Shorter maximum windows decode *more*, since forced cuts re-decode the tail. MinGap and StableTail change almost nothing.
- Spinning off removes more CPU (−56%) than any windowing setting could (no context: −28% decode volume, at +0.84 points WER).
- **Recommendation: keep the `transcript.Stream` defaults.**

## Recommendations

| Setting | Go / no-go | Evidence |
| --- | --- | --- |
| `asr.spinning = false` (both recognizers) | **Go** | −56% dictation CPU (1.11 → 0.49 CPU-s per audio-s), +51 / +34 ms release-to-text p50 / p90, identical text |
| Memory pattern off (`EngineOptions.MemPattern = false`, no config key needed) | **Go** | −181 MB peak on the stream, −70 MB on whole sentences, no time cost, identical text |
| `asr.threads = 8` with spinning off | Optional, machine-dependent | on this 8-core CPU faster than today (p90 0.484 vs 0.547 s) at 57% of today's CPU; untested on 4-core machines, so keep 4 as the default |
| `transcript.Stream` options | No change | every decode-volume reduction cost WER |
| Idle CPU | Fixed by spinning off | preview 0.028 → 0.000 cores after a stream |

Not done: CPU arena off (reported ~23% slower elsewhere), per-session thread counts (needs a patched sherpa-onnx), saving the optimized graph (no `cpu:` key for it).

## Files

- `stream1-dict-*`, `oracle-fleurs-*`, `live-dict-*`: gpubench logs (`.txt`) and hypotheses (`.jsonl.gz`); `identical.txt`.
- `redecode-*`, `same-dict-*`: asrlab logs and hypotheses; `redecode-scores.txt`, `same.txt`.
