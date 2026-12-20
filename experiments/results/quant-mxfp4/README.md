# Quantization & Multi-Device Benchmark Results (`quant-mxfp4`)

Full text logs and paired-bootstrap scores from the 50-model Parakeet Unified English 0.6B quantization study across 4 physical hardware targets:

- **RTX 5090 + Core Ultra 9 285K (`orthanc`):** 100% held-out 7-suite accuracy sweep (`FLEURS 647` norm+raw, `24 dictations` `stream0` norm+raw, `1,000 AMI` norm, `-20 dB` quiet `att20`, `18 nonspeech`), W4A4 vs W4A8 vs W4A16 ablation, and GPU `float64` Cholesky $H^{-1}$ GPTQ / sequential `SeqGPTQ`.
- **Ryzen 7 8845H + Radeon 780M (`waffle`):** Vulkan W4A16 & CPU W4A8 finalist benchmarks before and after the `CPU_REPACK` `MXFP4` patch.
- **iPhone 17 Pro (`A19 Pro`, iOS `27.2.1`):** Thermally controlled pure-Metal cold sweep (14 formats, `+2.3%` anchor drift), CPU thread scaling (`1t..6t`), and 90-clip Metal/CPU parity audit.
- **Pixel 8 (`Tensor G3`, GrapheneOS):** Cold-start format sweep, latency curves, ARM64 `dotprod` vs `i8mm` vs Mali Vulkan comparison, and 90-clip NEON parity audit.

## Winning Model: `parakeet-unified-en-0.6b-UD-MXFP4-Q6-GPTQ-d10.gguf` (`356.4 MB`, `4.84 bpw`)

- **Recipe:** `Q8_0` on `pred`/`joint`/`pre_encode`, `Q6_K` on the 83 outlier projections (`recipes/UD-MXFP4-Q6.txt`), and GPU `float64` Cholesky $H^{-1}$ Hessian GPTQ `MXFP4` with Tikhonov damping `--damp 0.10` (`max_chol_chk = 2.76e-13`, `0` fallbacks) on the 182 bulk layers.
- **Why `--damp 0.10` won:** `--damp 0.01` overfitted to the clean `giga-calib300` nullspace (setting a Dictation record of `4.04%` while nudging noisy AMI `8.91% → 9.14%`). Increasing Tikhonov damping to `0.10` preserved 96% of the Hessian MSE reduction while eliminating clean-nullspace overfitting.

### Held-Out Accuracy (`score-all-50-final.txt`, Whisper normalization, 10k paired bootstrap)

| Model | Size | Act. | FLEURS | Dict `stream0` | Dict Raw | AMI-1000 | `-20 dB` | Non-speech | Gate vs `rqpw` |
| --- | ---: | --- | ---: | ---: | ---: | ---: | ---: | ---: | --- |
| Shipped `rqpw` (ONNX int8) | 688 MB | INT8 | 3.60% | 4.28% | — | 8.90% | — | 0 | baseline |
| `F16-pw` (unquantized) | 1,182 MB | FP16 | 3.52% | 4.23% | 4.28% | 8.91% | 17.24% | 0 | `PASS/PASS/PASS` |
| `Q8_0-pw` | 630 MB | W8A8 | 3.51% | 4.23% | 4.32% | 8.90% | 16.87% | 0 | `PASS/PASS/PASS` |
| `MXFP4-pw` (Blackwell CUDA) | 322 MB | **W4A4** | 3.70% | 5.07% | 6.55% | 9.85% | 20.26% | 0 | `PASS/FAIL/FAIL` |
| `MXFP4-pw` (Blind RTN) | 322 MB | W4A8 | 3.56% | 4.37% | 5.86% | 9.28% | 18.54% | 0 | `PASS/PASS/PASS` |
| `MXFP4-GPTQ-pw` (`d=0.01`) | 322 MB | W4A8 | 3.57% | 4.14% | 4.37% | 9.28% | 17.98% | 0 | `PASS/PASS/PASS` |
| `UD-MXFP4-Q6` (RTN) | 356 MB | W4A8 | 3.51% | 4.28% | 4.28% | 8.91% | 17.98% | 0 | `PASS/PASS/PASS` |
| `UD-MXFP4-Q6-GPTQ` (`d=0.01`) | 356 MB | W4A8 | 3.57% | **4.04%** | **4.23%** | 9.14% | 17.43% | 0 | `PASS/PASS/PASS` |
| **`UD-MXFP4-Q6-GPTQ-d10`** | **356 MB** | **W4A8** | **3.57%** | **4.18%** | **4.32%** | **8.80%** | **16.50%** | **0** | **`PASS/PASS/PASS`** |
| **`UD-MXFP4-Q6-GPTQ-d10`** | **356 MB** | **W4A16** | **3.59%** | **4.14%** | **4.32%** | **8.82%** | **16.73%** | **0** | **`PASS/PASS/PASS`** |

### Desktop Speed & `CPU_REPACK` Patch Impact (`Ryzen 7 8845H + Radeon 780M`)

Upstream `transcribe.cpp v0.6.0` never routed `MXFP4` weights to `ggml`'s `CPU_REPACK` buffer (`ggml_gemm_mxfp4_8x8_q8_0` AVX2 / `ggml_gemm_mxfp4_4x4_q8_0` NEON `dotprod`), falling back to un-repacked scalar dot loops. Applying `packaging/patches/transcribe-cpu-repack-mxfp4.patch` doubled CPU throughput:

- **`UD-MXFP4-Q6-GPTQ-d10` CPU (4t, `fleurs10`):** `0.0986 RTF → 0.0476 RTF` (**2.07× faster**, `p50 = 502 ms`, `591 MB` peak RSS — faster than `Q8_0`'s `0.0530 RTF` and 3× less RAM than `sherpa-onnx`'s `1,840 MB`).
- **`MXFP4-GPTQ-pw` CPU (4t):** `0.1057 RTF → 0.0475 RTF` (**2.23× faster**).
- **`UD-MXFP4-Q6-GPTQ-d10` Radeon 780M Vulkan (W4A16):** `0.025 RTF` (~40× RT), `182 MB` RSS + `~360 MB` GTT.
- **`UD-MXFP4-Q6-GPTQ-d10` iPhone 17 Pro Metal (W4A16):** `0.0143 RTF` (70× RT, `59 ms` for 2s / `204 ms` for 15.6s, `233 MB` peak phys, `>3.1 GB` Jetsam headroom).

## Files

- `score-all-50-final.txt`: Complete 50-model 7-suite leaderboard & paired bootstrap intervals.
- `parity90-13models-final.txt`: 4-backend clip-by-clip parity across x86_64, Pixel 8, iPhone CPU, and iPhone Metal.
- `desktop-waffle-finalists.txt`, `desktop-waffle-v060-speed.txt`: Ryzen + Radeon 780M Vulkan/CPU speed logs.
- `iphone_cold_metal_log.txt`: Thermally controlled 14-model pure-Metal cold sweep + `UD-MXFP4-Q6-GPTQ` 95-clip parity.
- `pixel8-*.txt`: Pixel 8 Tensor G3 cold format sweep, latency curves, thread affinity, and 90-clip parity logs.
- `hessian-collect.log`, `ablation-log.txt`, `*.log`: GPU `float64` Hessian audit (`265/265`, `corr ≥ 0.99984`) and Cholesky GPTQ solve logs (`max_chol_chk ≤ 4.06e-12`).
