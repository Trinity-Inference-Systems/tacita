# Sensitivity-Guided Mixed-Precision & Hessian GPTQ `MXFP4` Quantization (`parakeet-unified-en-0.6b`)

Reproducible source code, per-layer recipes, evaluation drivers, and patches for the 50-model Parakeet Unified English 0.6B quantization study behind Tacita's shipped `parakeet-unified-en-0.6b-UD-MXFP4-Q6-GPTQ-d10.gguf` (`356.4 MB`, `4.84 bpw`) and `transcribe.cpp v0.6.0` `CPU_REPACK` speedup patch.

## Key Files

| File | Purpose |
| --- | --- |
| `tacita_imatrix.h` | Hook added to `transcribe.cpp v0.6.0` Parakeet encoder to collect 1st-order activation importance (`speech-giga300.timx`) and all 265 exact `float64` input Hessians $H_\ell = \frac{1}{N} \sum X_\ell^T X_\ell$ via GPU `cuBLAS` `Sgemm` on disjoint `giga-calib300` (300 GigaSpeech utterances, 34.1 min). |
| `tacita_gptq.cpp` | GPU `cuSOLVER` (`dpotrf`) + `cuBLAS` (`dtrsm`/`dgemm`) `float64` Cholesky $H^{-1}$ GPTQ quantizer for `GGML_TYPE_MXFP4` with block-32 error compensation, 2nd-order E8M0 scale search over $\{e_0-1, e_0, e_0+1\}$, Tikhonov damping (`--damp 0.10`), and runtime inverse verification $\|U^T U H_d v - v\|/\|v\| \le 4\times 10^{-12}$. |
| `tacita_quantize.cpp` | Per-tensor recipe quantizer (`recipes/*.txt`) supporting `Q8_0`, `Q6_K`, `Q5_K`, `Q5_0`, `Q4_K`, `Q4_0`, `IQ4_XS`, `IQ4_NL`, `IQ3_S`, `IQ3_XXS`, `IQ2_S`, `Q3_K`, `Q2_K`, `MXFP4`, and 1st-order importance weighting. |
| `recipes/*.txt` | Sensitivity-guided mixed-precision layer maps (`UD-MXFP4-Q6.txt` protects `pred`/`joint`/`pre_encode` at `Q8_0` and 83 outlier projections at `Q6_K`, leaving 182 bulk projections in `MXFP4`). |
| `orthanc_ablation.py` | Per-layer sensitivity ablation ranking all 265 linear/pointwise projections on held-out `giga-val300`. |
| `orthanc_seq_gptq.py` | True sequential block-by-block re-calibrated `SeqGPTQ` (`pre_encode` -> `blocks 0..23`) using bit-exact `--dequant-f16` so downstream blocks observe cumulative quantization error without W4A4 contamination. |
| `orthanc_gptq_eval.py`, `orthanc_w4a16_eval.py` | Clean W4A8 (CPU) and true W4A16 (dequant F16 on GPU) 7-suite evaluators avoiding NVIDIA Blackwell `sm_120` W4A4 CUDA MMQ activation distortion. |
| `score_phase0_all.py` | Canonical 10,000-resample paired bootstrap scorer (`--gate 0.5,0.1`, per-meeting block bootstrap on AMI) over all 50 models. |
| `score_mobile_parity90.py` | 4-backend clip-by-clip parity audit across x86_64 CPU, Pixel 8 NEON, iPhone 17 Pro CPU, and iPhone 17 Pro Metal W4A16 (90 multi-domain clips). |
| `transcribe-cpu-repack-mxfp4.patch` | Same patch shipped in `packaging/patches/transcribe-cpu-repack-mxfp4.patch`: routes 2D `MXFP4` weights into `ggml`'s `CPU_REPACK` buffer (guarded by a safe `probe->extra != nullptr` ISA capability check), unlocking `ggml_gemm_mxfp4_8x8_q8_0` (x86 AVX2/AVX-512) and `ggml_gemm_mxfp4_4x4_q8_0` (ARM64 NEON `dotprod`) for a **2.07×–2.23× CPU speedup**. |

## Results

See `experiments/results/quant-mxfp4/README.md` and `score-all-50-final.txt`.
