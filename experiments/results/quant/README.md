# int8 vs fp32 Parakeet Unified English, and a re-quantized int8

Plan row (runs/20261102-dictation-wer, 12.3): "fp32 vs int8 encoder A/B as a diagnostic
only; if int8 loses, per-channel MatMul-only int8". Same model throughout: no bigger
model, no change to product code or the model catalog.

## Question

1. Does sherpa-onnx's int8 export of Parakeet Unified English 0.6B, the one dictatr
   installs, lose accuracy against the fp32 export of the same checkpoint?
2. If it does, does a per-channel, MatMul-only int8 made with ONNX Runtime's dynamic
   quantization get the accuracy back, at the same speed and memory?

## Answer

- **On level-normalized input, which is what the daemon decodes, int8 loses nothing.**
  fp32 minus int8, Whisper normalization: FLEURS −0.01 points, 24 dictations −0.14, AMI
  −0.03. Every paired interval includes zero.
- **On raw input the installed int8 does lose.** FLEURS whisper WER is 5.13% against
  3.95% for fp32 (+1.18 [+0.87, +1.53]). The cause is its quantized convolutions
  (`ConvInteger`). A re-quantization that also quantizes Conv (`rqconv`) shows the same
  loss. The two that keep Conv in fp32 (`rq`, `rqpw`) do not. `audio.Normalized`
  already removes this loss in the daemon.
- **Unplanned result: `rqpw` runs the final recognizer about twice as fast at the same
  accuracy.** `rqpw` is the per-channel MatMul-only int8 after rewriting the encoder's
  48 pointwise Conv1d layers as MatMul. On the production dictation path (real time,
  live preview running, 4 threads), release-to-text p50/p90 is 0.208/0.283 s against
  0.360/0.547 s. With spinning and the memory pattern off it is 0.219/0.329 s against
  0.405/0.610 s, at 0.342 against 0.489 CPU-s per audio-s. Peak memory is about 200 MB
  higher (1,836 against 1,638 MB). It passes `--gate 0.5,0.1` on all three sets under
  both normalizations.
- **fp32 is not a candidate.** It adds about 1.2 GB after load and runs slower than
  int8.

## Models (provenance)

| Name | What | Source | Files (sha256) |
| --- | --- | --- | --- |
| `int8` | installed final model (catalog `final_en`) | HF `csukuangfj2/sherpa-onnx-nemo-parakeet-unified-en-0.6b-int8-non-streaming` @ `8c3a10fb13408c7a7054f6898958bf1c64a8d6c7` | encoder.int8 `6716910b…e577e0`, decoder.int8 `a5e22339…98fe6`, joiner.int8 `869f43f7…140f8a` |
| `fp32` | the official unquantized export of the same release | HF `csukuangfj2/sherpa-onnx-nemo-parakeet-unified-en-0.6b-non-streaming` @ `e69c9fb5322532e9995b116b6f1e4b34ab0c4b13` | encoder.onnx `b96ad329…20315a`, encoder.weights (2.44 GB) `c054b293…614bd87`, decoder `41136a36…74474f`, joiner `680ddf13…11a4` |
| `rq` | `fp32` → per-channel QInt8, op types MatMul | `experiments/quant/requant.py` | encoder.int8 (883 MB) `571fcf00…f6c79`, decoder `33fad12d…92cc0`, joiner `36432a28…493dc` |
| `rqconv` | `fp32` → per-channel QInt8, op types MatMul,Conv (diagnostic) | `requant.py … QInt8 MatMul,Conv` | encoder.int8 (656 MB) `74a4e591…ec25e` |
| `rqpw` | `fp32`, 48 pointwise Conv1d (kernel 1, group 1) rewritten as Transpose·MatMul·Add·Transpose, then per-channel QInt8 MatMul | `requant.py --pointwise-matmul` | encoder.int8 (657 MB) `9f17f175…83b63` |

Full hashes are in `experiments/quant/run.sh` (downloads) and below (requantized):

```
571fcf00ced922bc58f2c6fccb8bfc8584a061ff3320e1052f9c9706f33c6c79  unified-rq/encoder.int8.onnx
74a4e591181dcb352b42def1801642a354cafe8eda4bc9ceba11f19e1beec25e  unified-rqconv/encoder.int8.onnx
9f17f17513d28e92e5ccb73ca05fcf2db8a4694687ed18bf569a96cf49e83b63  unified-rqpw/encoder.int8.onnx
33fad12d9234605d0faa1ba0b1778956debcdc9aa29438214eb70796f2c92cc0  unified-rq*/decoder.int8.onnx (fp32 LSTM, 28.9 MB)
36432a28f5abc8e7ba45ce3826814af73bd6ad58a1d0789f913bad32840493dc  unified-rq*/joiner.int8.onnx
```

- **How the installed int8 was quantized** (`requant.py --inspect`): encoder 217
  `MatMulInteger` and 77 `ConvInteger`, every weight scale per-tensor, uint8 weights.
  Decoder 2 `DynamicQuantizeLSTM`. Joiner 3 `MatMulInteger`.
- **Conv layers in the encoder:** 5 subsampling 2-D convolutions. Per Conformer layer
  (24 layers): a 1024→2048 pointwise, a 1024-channel depthwise (kernel 9), and a
  1024→1024 pointwise.
- **What the re-quantizations change:**
  - `rq` leaves all 77 convolutions in fp32.
  - `rqpw` turns the 48 pointwise convolutions into int8 MatMuls. The 29 depthwise and
    subsampling convolutions (small) stay fp32.
  - MatMul-only quantization leaves the LSTM decoder in fp32 in all three.
- **Tool versions:** onnxruntime 1.28.0, onnx 1.23.2, no pre-processing. The
  quantizer's "consider pre-processing" warning was ignored.
- **Runtime:** sherpa-onnx 1.13.8 Go bindings. The bundled `libonnxruntime.so`
  contains the version string 1.28.2.
- **Loading:** each directory is loader-compatible. The `fp32` files are symlinked as
  `*.int8.onnx`, the same trick `experiments/gpubench/build.sh` uses for TDT v2.
  Nothing is in git: models live under `data/quant/`.

## Method

- **Harness:** `gpubench` (sherpa engine, 4 threads, greedy, as dictatr), built from
  the tree.
  - **FLEURS:** 647 utterances, `-mode oracle`, once each.
  - **Dictations:** 24, `transcript.Stream` at `-speed 0` (each decode awaited:
    deterministic).
  - **AMI:** headset subset, the 1000 clips of `data/english-bench/compare/ami-sub.json`,
    oracle.
  - **Input level:** every set twice, raw and `-norm`. `-norm` applies
    `audio.Normalized` to each decode window, as `internal/daemon/session.go` does
    before the final recognizer. The `-norm` rows are the production-relevant ones.
- **Scoring:** `experiments/eval/wer_normalized.py` (paired bootstrap; AMI also
  clustered by meeting in `scores-ami-block.txt`) and `metrics.py`. A − B > 0 means B
  is better. The ship gate is `--gate 0.5,0.1` under whisper and plain.
- **Timing:** all timing runs are `data/bench-run -x` (machine to itself). Each waits
  up to 10 min for the 1-minute load to drop below 3, and the load at start and end is
  in each `.txt`.
  - `timing-fleurs200-*`: the first 200 FLEURS clips, `-norm`, 3 passes; latency is
    each clip's median.
  - `speed-*`: the same command lines as `experiments/results/speed`, so its int8 rows
    are the baseline. FLEURS once. Dictations at real time (`-speed 1`) with the live
    preview recognizer fed every block (`-live`). Each with ONNX Runtime's defaults and
    with `-spin=false -mempattern=false`.
  - CPU-s per audio-s, latencies and RSS in the accuracy runs (`oracle-*`, `stream0-*`)
    are not comparable across variants. Those runs shared the machine, at loads up to
    20 after the 22:03 freeze.
- **Determinism:** int8 FLEURS hypotheses are identical to the committed
  `../gpu/oracle-fleurs-sherpa-unified.jsonl.gz` (0 of 647 differ).
  - `rqpw` gives the same text with spinning on and off, and at speed 0 and real time
    (identical counts in every run).
  - The int8 real-time runs in `../speed` match `stream0-dict-int8-norm` exactly.

## Accuracy

Normalized input (production). WER %, S/D/I in brackets, difference = int8 minus
variant with 95% paired interval (negative = variant worse):

| Set | Norm | int8 | fp32 | rq | rqconv | rqpw |
| --- | --- | --- | --- | --- | --- | --- |
| FLEURS 647 | whisper | 3.53 (371/88/55) | 3.52, +0.01 [−0.08, +0.11] | 3.53, +0.00 [−0.10, +0.10] | 3.65, −0.12 [−0.26, +0.02] | 3.60, −0.07 [−0.18, +0.04] |
| | plain | 4.71 | 4.80, −0.10 [−0.26, +0.05] | 4.78, −0.08 [−0.22, +0.06] | 4.67, +0.03 [−0.16, +0.25] | 4.85, −0.15 [−0.28, −0.02] |
| Dictations 24 | whisper | 4.37 (70/15/9) | 4.23, +0.14 [−0.10, +0.42] | 4.18, +0.19 [−0.05, +0.44] | 4.37, +0.00 [−0.49, +0.36] | 4.28, +0.09 [−0.14, +0.36] |
| | plain | 5.65 | 6.12, −0.47 [−1.88, +0.55] | 5.79, −0.14 [−0.62, +0.24] | 5.42, +0.23 [−0.37, +0.88] | 5.84, −0.19 [−0.67, +0.22] |
| AMI 1000 | whisper | 8.90 (232/311/96) | 8.87, +0.03 [−0.31, +0.37] | 8.98, −0.08 [−0.40, +0.23] | 9.00, −0.10 [−0.51, +0.31] | 8.90, +0.00 [−0.36, +0.37] |
| | plain, by meeting | 10.58 | 10.68, −0.10 [−0.26, +0.06] | 10.74, −0.17 [−0.38, +0.08] | 10.86, −0.28 [−0.78, +0.16] | 10.65, −0.07 [−0.30, +0.18] |

Raw input (no levelling; diagnostic):

| Set | Norm | int8 | fp32 | rq | rqconv | rqpw |
| --- | --- | --- | --- | --- | --- | --- |
| FLEURS 647 | whisper | 5.13 (550/115/82) | 3.95, **+1.18 [+0.87, +1.53]** | 3.98, **+1.15 [+0.82, +1.51]** | 5.11, +0.02 [−0.16, +0.21] | 4.03, **+1.10 [+0.77, +1.46]** |
| | plain | 5.97 | 5.03, **+0.94 [+0.59, +1.32]** | 5.10, **+0.86 [+0.50, +1.26]** | 5.85, +0.12 [−0.11, +0.36] | 5.15, **+0.82 [+0.45, +1.20]** |
| Dictations 24 | whisper | 8.09 (106/54/14) | 6.37, +1.72 [−0.49, +4.57] | 5.67, **+2.42 [+0.57, +4.92]** | 8.13, −0.05 [−3.05, +2.46] | 5.72, **+2.37 [+0.46, +5.01]** |
| AMI 1000 | whisper | 9.19 (255/308/97) | 9.09, +0.10 [−0.25, +0.44] | 9.05, +0.14 [−0.19, +0.48] | 9.39, −0.19 [−0.51, +0.11] | 9.14, +0.06 [−0.26, +0.39] |

- **The installed int8's loss is level-dependent.** It shows on quiet input, FLEURS
  and the dictations (deletions 54 against 30 for fp32 on the dictations). It does
  not show on AMI headset audio or after levelling.
- **`rqconv` isolates the cause.** It differs from `rq` only in quantizing Conv, and it
  reproduces the installed int8's raw-input loss almost exactly (FLEURS 5.11 against
  5.13). So int8 activations entering the convolution module (dynamic per-tensor
  `ConvInteger`) are where the loss comes from, not the MatMul weights.
- **`audio.Normalized` hides the loss** by raising quiet windows, which is why the
  daemon never saw it. Its gain is capped (`maxGainDB`), so very quiet input would
  still reach the model quiet. `rq`/`rqpw` would be more robust there [INFERENCE: not
  measured beyond these sets].
- **PC-WER (case and punctuation), normalized** (`metrics.txt`): FLEURS int8 26.03, rqpw
  25.74. Dictations 26.18 / 25.67. AMI 20.12 / 20.19. No hallucination signal: 0 words
  on empty references everywhere, runs of ≥3 inserted words 5/6, 0/0, 4/3.

Gate, rqpw (B) against int8 (A), normalized sets (`gate-rqpw.txt`): whisper FLEURS
+0.07, dictations −0.09, AMI +0.00 points. Plain +0.15, +0.19, +0.07 points. All PASS
at `--gate 0.5,0.1`. FLEURS plain is the only interval that excludes zero against
rqpw: −0.15 [−0.28, −0.02], 3% relative.

## Speed and memory

Quiet-machine runs only. Production dictation path: 24 dictations at real time, live
preview running, 4 threads:

| Final model, ORT settings | Release-to-text p50 / p90 / max | CPU-s per audio-s | RSS after load / peak |
| --- | --- | --- | --- |
| int8, defaults (today; `../speed`) | 0.360 / 0.547 / 0.740 s | 1.111 | 981 / 1,833 MB |
| **rqpw, defaults** | **0.208 / 0.283 / 0.413 s** | 0.911 | 1,204 / 2,076 MB |
| int8, spinning off, memory pattern off (`../speed`) | 0.405 / 0.610 / 0.815 s | 0.489 | 975 / 1,638 MB |
| **rqpw, spinning off, memory pattern off** | **0.219 / 0.329 / 0.472 s** | **0.342** | 1,193 / 1,836 MB |

FLEURS, 647 clips decoded whole, `-norm`:

| Final model, ORT settings | Decode p50 / p90 | CPU-s per audio-s | RSS after load / peak |
| --- | --- | --- | --- |
| int8, defaults (`../speed`) | 0.385 / 0.576 s | 0.185 | 972 / 2,145 MB |
| rqpw, defaults | 0.204 / 0.304 s | 0.116 | 1,205 / 2,532 MB |
| int8, spinning off, pattern off (`../speed`) | 0.410 / 0.608 s | 0.128 | 961 / 2,069 MB |
| rqpw, spinning off, pattern off | 0.213 / 0.310 s | 0.072 | 1,198 / 2,477 MB |

All variants back to back, first 200 FLEURS clips, 3 passes, defaults (`timing-fleurs200-*`):

| Variant | p50 / p90 | CPU-s per audio-s | RSS after load / peak | Load at start |
| --- | --- | --- | --- | --- |
| int8 | 0.385 / 0.575 s | 0.187 | 974 / 1,709 MB | 2.6 |
| fp32 | 0.500 / 0.753 s | 0.247 | 2,159 / 3,191 MB | 2.2 |
| rq | 0.245 / 0.362 s | 0.134 | 1,419 / 2,160 MB | 1.3 |
| rqconv | 0.502 / 0.744 s | 0.244 | 1,184 / 1,917 MB | 3.0 |
| rqpw | 0.196 / 0.291 s | 0.113 | 1,205 / 1,945 MB | 2.7 |

- **`ConvInteger` is also the slow part.** Converting those layers to int8 MatMul
  (`rqpw`) or leaving them fp32 (`rq`) roughly halves latency. `rqconv` keeps
  `ConvInteger` and is as slow as the installed int8.
- **`rq` pays for its speed with memory:** 883 MB encoder, +445 MB after load.
  `rqpw` keeps the speed with weights the size of the installed int8.
- **`rqpw` still uses more memory than the installed int8.**
  - At steady state it uses +210 to +250 MB after load, in every run. About 21 MB of
    that is the fp32 LSTM decoder. The rest is not attributed: per-channel int8
    weights' packed copies or the extra Transpose and quantize activations are the
    likely causes [INFERENCE].
  - On the production stream the peak is +198 MB with spinning and the pattern off,
    and +243 MB with defaults.
  - Whole FLEURS clips (up to 29.3 s in one decode) peak +390 to +410 MB.
- **Spinning off and `rqpw` stack.**
  - Against today's default: release-to-text −141 ms p50 and −218 ms p90, CPU
    −69% (1.111 → 0.342 CPU-s per audio-s).
  - Against spinning off alone: −186 / −281 ms, CPU −30%.

## Conclusion and recommendation

- **fp32: don't ship.** On normalized input it is no more accurate than the installed
  int8 on any set. It costs +1.2 GB after load (+1.4 to +1.5 GB at peak) and is 30%
  slower.
- **Accuracy: no int8 gap to recover in production.** The plan row's residual int8 loss
  after levelling is not there on these sets. The loss on raw input is real, but
  `audio.Normalized` hides it.
- **`rqpw` as the CPU final model: recommended, but not shipped by this work** (no
  catalog or product change, as assigned).
  - It passes the accuracy gate on all three sets and roughly halves release-to-text
    latency.
  - Peak RSS on the dictation path rises by about 200 MB with the recommended ORT
    settings, under the brief's ~300 MB bar. Whole-clip decodes of 20 to 30 s peak
    about 400 MB higher.
  - Before a catalog switch:
    1. Host the artifact with a pinned revision and sha256: dictatr's catalog only
       downloads pinned HF/GitHub files, and this model exists only locally. Check that
       the NVIDIA Open Model License allows redistributing a re-quantized derivative.
    2. Measure on an AVX2-only x86 CPU and on macOS/arm64. All numbers here are from a
       Zen 4 (8845H, AVX-512 VNNI). How `MatMulInteger` compares to `ConvInteger` on
       other ISAs is unmeasured.
    3. Decide whether the 3%-relative plain-WER difference on FLEURS (−0.15
       [−0.28, −0.02]; whisper −0.07 [−0.18, +0.04]) matters.
- **`rq` and `rqconv`: don't ship.** `rq` costs +445 MB. `rqconv` has no speed gain
  and the raw-input loss.
- **Update: `rqpw` now ships as the default final model** (decided by the user after
  this report). Step 1 is done: the files are in the project's GitLab package registry
  (`parakeet-unified-en-0.6b-int8-pw` 1.0.0, SHA-256 pinned in
  `internal/models/catalog.go`) with the NVIDIA Open Model License and the
  `NOTICE.txt` its section 3 requires; the license allows distributing derivative
  models. Step 2 is still open, and step 3 was accepted as is.

## Reproduce

```
# from the repository root; models -> data/quant/, results -> here (~4 h of decoding)
VARIANTS="int8 fp32 rq rqconv rqpw" experiments/quant/run.sh
uv run --script experiments/quant/requant.py --inspect ~/.local/share/dictatr/models/sherpa-onnx-nemo-parakeet-unified-en-0.6b-int8-non-streaming
```

- **`run.sh`:** downloads and checks the fp32 export, builds gpubench, runs
  `requant.py` (through `data/bench-run`), then every decode through `data/bench-run`
  (`-x` for timing). Finished runs are skipped. It ends by writing `scores.txt`,
  `scores-ami-block.txt`, `metrics.txt` and `gate-rqpw.txt`.
- **Files:**
  - `{oracle-fleurs,stream0-dict,oracle-ami}-<variant>[-norm]`: accuracy runs.
  - `timing-fleurs200-<variant>` and `speed-{fleurs,stream1-dict}-rqpw-{spin1,spin0}`:
    timing runs.
  - `.txt` is the gpubench log; `.jsonl.gz` holds hypotheses with references.
