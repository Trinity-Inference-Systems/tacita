# W4: Small local homophone / real-word error disambiguation
- Q4.1 Confusion-set methods: BERT fill-mask restricted to 52 confusion sets reaches .965 accuracy on news with synthetic errors (contested: it falls off on real text). Supervised per-set classifiers reported .973–.981, and WinSpell beat BaySpell, so a pure-Go linear/n-gram classifier is a valid cheap baseline. Open-vocabulary MLM replacement adds errors (W4-C01, C02, C03, C04).
- Q4.2 On ASR output: PLL rescoring cut WER by 30% relative on an older LibriSpeech E2E model. On a strong Conformer-T it gave only −0.3 absolute on SWB, with gains mostly on content and rare words, not function-word homophones. Phonetic search plus rescoring gave 4.4–7.6% relative on movie titles. In G-SPIN, MLM-only selection lost to LLM selection. A trigram+phonetic resolver fixed 60.3% of errors when the error positions were given. The 30% figure and dictatr's greedy-only 1-best mean no N-best rescoring; use confusion-set swaps on the 1-best (W4-C05, C07, C10, C12, C13, C15, C16).
- Q4.3 Encoders: MobileBERT ran at 62 ms on a Pixel 4. TinyBERT-4L has 14.3M params and measured 55 MB / 18 ms on CPU, or 41 MB in INT8. DistilBERT INT8 measured 132 MB and about 100+ ms. ELECTRA-small has ~14M params (SECONDARY), and its discriminator gives per-token "replaced?" scores in one pass. Full PLL costs one pass per word, so score only the triggered positions (W4-C06, C09, C18, C19, C20, C21, C22, C23, C24).
- Q4.4 Confusion sets: options are CMUdict (unrestricted licence; exact homophones = identical phone strings [INFERENCE]), the CMU/Townsend homophone list, and confusion counts from aligning ASR output with references, which is the data-driven route on dictatr's own asrlab alignments. Single-token fill-mask cannot handle its/it's or multi-word sets (W4-C25, C26, C27, C29).
- Q4.5 Counter-evidence:
  - False alarms rose about 100-fold on learner text (.001→.107) and about 10-fold on real Wikipedia errors.
  - GPT-2 rescoring did not help a strong recognizer.
  - LM rescoring trades deletions for insertions.
  - G-SPIN's gains come from noise-injected audio.
  - Detection without a human was not shown.
  - OOV and proper nouns cannot be scored by fill-mask.
  - Threshold µ=100 gave almost no false alarms and missed about 8% of errors.

  (W4-C08, C11, C14, C17, C28, C30, C31, C32)
- Build rec: a Go post-processor that triggers only on measured Parakeet confusion pairs. Gate it with confidence or disagreement with the live hypothesis (W6). Score with ELECTRA-small/TinyBERT-class int8 ONNX, ≤4 passes per dictation, conservative µ. Skip custom-vocab and capitalized words. Eval: paired fixes vs breaks on dictations + AMI.

Unresolved / [NFD]:
- [NFD] Any measured WER effect of confusion-set homophone correction on a strong modern English ASR (Parakeet/Whisper class) in dictation.
- [NFD] Share of Parakeet errors that are homophones or near-homophones. This needs the L1 census.
- [NFD] Measured over-correction rate of proper nouns by MLM homophone swaps. This is only implied by the OOV limitation (C28).
- [NFD] int8 ONNX size and latency of ELECTRA-small or MobileBERT on a desktop x86 CPU via onnxruntime. Search snippets only. TinyBERT MLM-head availability is unverified.
- [NFD] Numeric accuracies from Golding & Roth, and precision for trigram RWSE (Wilcox-O'Hearn 2008). Not read because of the read cap.
