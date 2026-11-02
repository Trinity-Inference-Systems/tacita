# W2: External LM fusion and rescoring (n-gram shallow fusion, ILM/LODR, N-best rescoring, personal/domain LMs)

- Q2.1 Shallow fusion gains: greedy n-gram fusion on TDT gave 8.4–9.7% relative WER reduction out-of-domain (SLURP, SPGI) and closed >50% of the gap between greedy and beam search. ILME gave up to 15.5% (out-of-domain) and 6.8% (in-domain) relative to shallow fusion. LODR beat shallow fusion in every task and was close to ILME, but it needs a bigram LM from the source domain, i.e. Parakeet's training text, which is not shipped. Whisper-LM's large gains are low-resource cases. (W2-C02, C03, C11, C12, C13, C14, C22)
- Q2.2 Greedy TDT + n-gram and sherpa-onnx: NeMo NGPU-LM fuses an n-gram LM into greedy TDT decoding at <7% overhead (measured on GPU). It keeps blank and non-blank tokens apart at each step. It has a PyTorch CPU fallback, but the authors call conventional CPU per-token lookups impractically slow. That is disputed for dictatr's batch-1 case. LMs were <100 MB except one at 1.5 GB. sherpa-onnx 1.13.8 offline LmConfig takes only an ONNX RNN LM, shown with modified_beam_search. LODR needs a neural LM too (`--lm`). The C++ core has the LODR fields, but the Go binding exposes only Model/Scale. There is no n-gram-only or greedy fusion path, so greedy fusion means writing a custom Go decoder over the ONNX files. (C01, C05, C07, C08, C15–C18, C20)
- Q2.3 N-best rescoring: LLM n-best rescoring and expansion (ProGRes) gives 5–25% relative improvement but needs Llama-3- or GPT-class models, far over the bar. A Transformer rescorer was >50% faster than an LSTM one on device (SECONDARY). No measured gain was found for small local LMs rescoring a strong modern model. (C26, C27)
- Q2.4 Personal or domain LMs: per-user text-only LMs lowered per-user WER on UserLibri, by 2.5 absolute on test-other when streaming (read audiobook speech). A greedy n-gram LM built from 200 keywords was effective for boosting (no numbers given). Google used LM interpolation for personalized dictation (SECONDARY). (C09, C21, C28)
- Q2.5 Counter-evidence:
  - Naive transducer+LM fusion raised deletions, and higher LM weight means more blanks and more deletions.
  - Beam search without an LM brought no gain at 11× the cost.
  - With a 5-gram LM, Whisper Large/V2/V3 showed minimal-to-negative change on Spanish out-of-distribution sets (large-v3 MLS −47% RER).
  - LM weights tuned on a small model did not transfer to large models, and over-tuning overfits.
  - ILM subtraction on HAT was not uniformly better.
  - (C04, C06, C10, C19, C23, C24, C25)
- Unresolved / [NFD]:
  - [NFD] Any measured LM fusion or rescoring result on Parakeet-TDT-0.6B or a comparable model trained on ≥100k h, or on spontaneous English dictation.
  - [NFD] CPU latency of greedy n-gram fusion with batch 1 (all numbers are GPU RTFx).
  - [NFD] Measured gains from an LM built on a user's writing history or code identifiers in real dictation (Apple's federated personalization paper 2102.08503 was not read because of the page-read cap).
  - [NFD] Gains and latency of a small (≤300 MB) neural LM rescoring 2 hypotheses (Parakeet greedy + zipformer alternate).
  - Cheapest next test: NeMo greedy TDT + `ngram_lm_alpha` with a KenLM built on user text, run offline on dictatr recordings. Sweep alpha on a dev split and track deletions. Port to Go only if the gain is ≥0.3 points.
