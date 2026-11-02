# Entailment batch batch-003: claims mode, rubric v4
This view has 469 lines and 50 items. The file reader shows at most 300 lines per call: read every line, paging with ranges such as `:301-600`, before writing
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
Write one JSON row per item to verdicts/<JUDGE>/batch-003.jsonl, with the label under the key "verdict": {"id": "<item id>", "verdict": "<label>", "reason":
"<one sentence>"} plus any fields the rubric adds.

## Items

### id: W5-C22#4f6c332371

- **cid:** W5-C22
- **claim:** StreamCorrect used Ultravox-v0.5-Llama-3.2-1B, a roughly 1B-class speech LLM, as its fine-tuned error corrector.
- **quote:** For the error corrector, Ultravox-v0.5-Llama-3.2-1B (Fixie AI, 2024) is adopted as the primary SpeechLM and fine-tuned accordingly.
- **tier:** PRIMARY
- **contested:** False

### id: W5-C23#aa54a9b138

- **cid:** W5-C23
- **claim:** The Ultravox-1B corrector has 1.92B parameters and needs about 3.8 GB.
- **quote:** the Ultravox-1B SpeechLM corrector (1.92B parameters) requires approximately 3.8 GB.
- **tier:** PRIMARY
- **contested:** False

### id: W5-C24#7fc510605d

- **cid:** W5-C24
- **claim:** Adding the StreamCorrect corrector increased last-token latency by 96 ms on average across chunk sizes.
- **quote:** Across chunk sizes, the LTL increases by an average of 96ms and remains below 300ms for chunk sizes up to 500ms.
- **tier:** PRIMARY
- **contested:** False

### id: W5-C25#2a11564ba1

- **cid:** W5-C25
- **claim:** Over the first 1.5 s of audio, StreamCorrect's corrector made only minor edits and slightly hurt accuracy at chunk 2 through over-correction.
- **quote:** Figure 4 shows that during the first three chunks (0–1.5s), the error corrector makes only minor ed- its, with a slight degradation in accuracy at
  chunk 2 due to over-correction.
- **tier:** PRIMARY
- **contested:** False

### id: W5-C26#67c4472c23

- **cid:** W5-C26
- **claim:** StreamCorrect caps correction at 8 newly generated tokens per 500 ms chunk to bound work and prevent aberrant corrections.
- **quote:** The correction stage is constrained to at most 8 newly generated tokens per 500ms streaming chunk.
- **tier:** PRIMARY
- **contested:** False

### id: W5-C27#835cfe5090

- **cid:** W5-C27
- **claim:** With Apple Intelligence in macOS 27, Apple Dictation uses an on-device model to improve spelling, punctuation and capitalization, in English only,
  on M3-or-later Macs with at least 12GB of memory.
- **quote:** With Apple Intelligence* in macOS 27, dictation uses an on-device model to improve spelling, punctuation, and capitalization. Available in English
  on Mac models with M3 and later and at least 12GB of unified memory.
- **tier:** PRIMARY
- **contested:** False

### id: W5-C28#56cce113bd

- **cid:** W5-C28
- **claim:** Wispr Flow targets under 200 ms each for end-to-end ASR inference and LLM inference, plus a 200 ms network budget.
- **quote:** We need to optimize model inference so we can run E2E ASR inference in <200ms, E2E LLM inference in <200ms, and have a maximum networking budget of
  200ms from anywhere around the world with spotty internet connections.
- **tier:** PRIMARY
- **contested:** False

### id: W5-C29#7873b4d546

- **cid:** W5-C29
- **claim:** Wispr states that LLMs used for personalized formatting have high recall but very low precision.
- **quote:** The key challenge with deploying this: LLMs are phenomenal at recall, but very low precision.
- **tier:** PRIMARY
- **contested:** False

### id: W5-C30#064c8d1fff

- **cid:** W5-C30
- **claim:** Dragon's document-learning step adapts recognition to the words, phrasing and word order in the user's own documents.
- **quote:** This process modifies Dragon to better recognize the words, phrasing, and word order that you typically use in the selected documents.
- **tier:** PRIMARY
- **contested:** False

### id: W6-C01#5f1a686de5

- **cid:** W6-C01
- **claim:** ROVER merges the 1-best outputs of several ASR systems into one minimal-cost word transition network by iterative dynamic-programming alignments,
  then votes per slot.
- **quote:** the outputs of multiple of ASR systems are combined into a single, minimal cost word transition network (WTN) via iterative applications of dynamic
  programming (DP) alignments.
- **tier:** PRIMARY
- **contested:** False

### id: W6-C02#2ff60467bc

- **cid:** W6-C02
- **claim:** In Fiscus's ROVER evaluation, frequency-of-occurrence voting (Nist1) gave 39.7% WER, a 5.3-point (11.8% relative) word error reduction.
- **quote:** From Table 1, note that the word error rate for Nist1 is 39.7%. This represents an incremental word error (WE) rate reduction of 5.3%, or an 11.8%
  relative reduction in word error rate.
- **tier:** PRIMARY
- **contested:** True

### id: W6-C03#c138950537

- **cid:** W6-C03
- **claim:** Frequency-only ROVER voting produces many ties that must be broken arbitrarily: 5320 ties among roughly 30000 development-set words.
- **quote:** The ties were arbitrarily broken. In fact, 5320 ties out of roughly 30000 words in the development test set were broken in this manner.
- **tier:** PRIMARY
- **contested:** False

### id: W6-C04#1856b82f31

- **cid:** W6-C04
- **claim:** ROVER works best when the combined models are diverse enough to make different categories of errors.
- **quote:** ROVER is known to perform best when using various models, so it can exploit differences in the categories of errors generated by the different ASR
  systems
- **tier:** PRIMARY
- **contested:** False

### id: W6-C05#a5b27f63f2

- **cid:** W6-C05
- **claim:** Audhkhasi et al. show that, per aligned cohort set, approximate ROVER WER equals the average approximate WER of the member systems minus the
  ensemble diversity.
- **quote:** Theorem 2 says that for any cohort set, the approximate ROVER WER equals the average approximate WER of the individual systems minus the diversity
  of the ASR system ensemble defined as
- **tier:** PRIMARY
- **contested:** False

### id: W6-C06#296601b507

- **cid:** W6-C06
- **claim:** CRF confidence-weighted ROVER beat unweighted ROVER in 40 of 48 cases, by 0.1 to 1.5 absolute WER points.
- **quote:** We observe that the CRF confidence weighted ROVER reduces WER beyond the unweighted ROVER in 40 out of all 48 cases. This reduction in WER ranges
  from 0.1% to 1.5% (absolute).
- **tier:** PRIMARY
- **contested:** False

### id: W6-C07#f25bd1ee9d

- **cid:** W6-C07
- **claim:** With only two systems, lattice/confusion-network combinations that use multiple hypotheses per system beat 1-best ROVER; ROVER only wins with three
  or more systems.
- **quote:** CNC and and fWER combination only out-perform ROVER when just two systems are available for combination. With only two systems, combination
  approaches that include multiple hypotheses from each system can obtain better results.
- **tier:** PRIMARY
- **contested:** False

### id: W6-C08#3e2a9b76bb

- **cid:** W6-C08
- **claim:** Entropy-based confidence detected incorrect words up to 2 times (Conformer-CTC) and 4 times (Conformer-RNN-T) better than maximum per-frame
  probability on LibriSpeech.
- **quote:** We evaluate the proposed confidence measures on LibriSpeech test sets, and show that they are up to 2 and 4 times better than confidence estimation
  based on the maximum per-frame probability at detecting incorrect words for Conformer-CTC and Conformer-RNN-T models, respectively.
- **tier:** PRIMARY
- **contested:** False

### id: W6-C09#1293d2907a

- **cid:** W6-C09
- **claim:** Laptev and Ginsburg call a model overconfident when the median probability of its incorrect predictions exceeds 0.9, and say this is typical of
  overtrained CTC and RNN-T models.
- **quote:** We consider a model to be overconfident when its median probability of incorrect predictions is above 0.9. This situation is typical for
  overtrained CTC and RNN-T models.
- **tier:** PRIMARY
- **contested:** False

### id: W6-C10#01f0b9fa83

- **cid:** W6-C10
- **claim:** Entropy-based confidence costs about the same compute as max-probability confidence while separating correct and incorrect words better.
- **quote:** Entropy-based confidence measures have similar computational complexity to confidence measures based on maximum per-frame probability, but they
  better separate the confidence distributions of correct and incorrect words.
- **tier:** PRIMARY
- **contested:** False

### id: W6-C11#08fa4920c3

- **cid:** W6-C11
- **claim:** Token-level confidence of this kind cannot score deletions: the authors removed deletions because no confidence exists for units that were not
  emitted.
- **quote:** Then all deletions were removed because our methods cannot produce confidence for not-emitted units, and the words were classified as correct and
  incorrect (substitutions and insertions).
- **tier:** PRIMARY
- **contested:** False

### id: W6-C12#a7faea7d71

- **cid:** W6-C12
- **claim:** Common confidence metrics give unreasonably high scores on modern ASR because correct words vastly outnumber incorrect ones.
- **quote:** produce unreasonably high scores induced by high accuracy of modern ASR with heavy imbalance between correctly and incorrectly recognized words.
- **tier:** PRIMARY
- **contested:** False

### id: W6-C13#b2bfb62f6e

- **cid:** W6-C13
- **claim:** In sherpa-onnx v1.13.8, the NeMo TDT greedy decoder applies LogSoftmax to the token logits and keeps the log-probability of the selected token.
- **quote:** // Apply LogSoftmax to token logits and get log probability
- **tier:** PRIMARY
- **contested:** False

### id: W6-C14#a3cff1d98f

- **cid:** W6-C14
- **claim:** dictatr's Go binding (sherpa-onnx-go v1.13.8) exposes per-token log-probabilities in OfflineRecognizerResult as YsLogProbs []float32.
- **quote:** YsLogProbs []float32
- **tier:** PRIMARY
- **contested:** False

### id: W6-C15#f2b807a87e

- **cid:** W6-C15
- **claim:** The sherpa-onnx per-token scores are log-probabilities, always at most zero.
- **quote:** Values are log probabilities (always ≤ 0)
- **tier:** PRIMARY
- **contested:** False

### id: W6-C16#d23dd06fc7

- **cid:** W6-C16
- **claim:** The sherpa-onnx v1.13.8 NeMo transducer recognizer builds its final result by passing decoder output through the shared Convert function.
- **quote:** auto r = Convert(results[i], symbol_table_, frame_shift_ms,
- **tier:** PRIMARY
- **contested:** False

### id: W6-C17#d723f54d0e

- **cid:** W6-C17
- **claim:** For confidence-gated LLM correction of Whisper output, a lowest-word confidence threshold of 0.7 balanced stable WER against the number of
  utterances sent to the LLM.
- **quote:** shows the effect of varying the lowest-word confidence thresholds. A value of 0.7 provides a good trade-off of stable ASR performance and reducing
  the number of utterances that needs to be corrected by the LLM.
- **tier:** PRIMARY
- **contested:** False

### id: W6-C18#6f5e5d6526

- **cid:** W6-C18
- **claim:** The sentence-level confidence threshold mattered for Whisper Tiny and Medium (optimum 0.95) but the Large model was not sensitive to it.
- **quote:** The Figure shows that the optimal value for the threshold is 0.95 for Tiny and Medium models while the Large model is not sensitive to the
  threshold.
- **tier:** PRIMARY
- **contested:** False

### id: W6-C19#d8965dac7f

- **cid:** W6-C19
- **claim:** A deliberation second pass that attends to acoustics and first-pass hypotheses gave 12% relative WER reduction over LAS rescoring on Google Voice
  Search and 23% on a proper-noun set.
- **quote:** The proposed deliberation model achieves 12% relative WER reduction compared to LAS rescoring in Google Voice Search (VS) tasks, and 23% reduction
  on a proper noun test set.
- **tier:** PRIMARY
- **contested:** False

### id: W6-C20#d815196819

- **cid:** W6-C20
- **claim:** The deliberation decoder is larger than the LAS decoder and needs more second-pass computation.
- **quote:** In terms of computational complexity, the deliberation decoder has a larger size than the LAS decoder, and hence requires more computations in
  second-pass decoding.
- **tier:** PRIMARY
- **contested:** False

### id: W6-C22#c7250466ad

- **cid:** W6-C22
- **claim:** Iterative ROVER alignment is not guaranteed optimal and depends on the order in which hypotheses are merged.
- **quote:** Iteratively combining WTNs does not guarantee an optimal composite WTN. The composite WTN is to some extent affected by the order in which the WTNs
  are combined.
- **tier:** PRIMARY
- **contested:** False

### id: W6-C23#615d3a3815

- **cid:** W6-C23
- **claim:** Before combining systems, Hoffmeister et al. normalized compounds and abbreviations by splitting them into chunks, e.g. EU into E. U.
- **quote:** For compound words and abbreviations we split them into the largest possible sequence of chunks, e.g. “EU” to “E. U.”.
- **tier:** PRIMARY
- **contested:** False

### id: W6-C24#c62f7134da

- **cid:** W6-C24
- **claim:** The sherpa-onnx v1.13.8 Go binding returns per-token timestamps as Timestamps []float32 in recognizer results.
- **quote:** Timestamps []float32
- **tier:** PRIMARY
- **contested:** False

### id: W6-C25#fa4c0767cf

- **cid:** W6-C25
- **claim:** ROVER sometimes outvotes the only system that had the correct hypothesis with more errorful systems.
- **quote:** In some cases, only one of the systems has the correct hypothesis, and its hypothesis is *out voted* by more errorful systems.
- **tier:** PRIMARY
- **contested:** False

### id: W6-C26#f9e947a0c1

- **cid:** W6-C26
- **claim:** Audhkhasi et al. conclude that word-frequency ROVER may not reduce WER below that of the best component system.
- **quote:** This leads us to conclude that the word frequency-based ROVER algorithm may not always reduce the WER beyond the WER of the best component ASR
  system.
- **tier:** PRIMARY
- **contested:** False

### id: W6-C27#c4d30b78f9

- **cid:** W6-C27
- **claim:** In Doutre et al.'s Spanish results, the teacher ensemble had a teacher WER of 18.1, worse than the 16.4 of the single MD-RNNT teacher.
- **quote:** | Spanish    | MD-RNNT          | 16.4                   | 33.4                   | |            | YT-RNNT          | 18.6                   | 23.4
  | |            | YT-CTC           | 20.2                   | 16.9                   | |            | Teacher ensemble | 18.1                   | 16.4
  |
- **tier:** PRIMARY
- **contested:** False

### id: W6-C28#11a012d927

- **cid:** W6-C28
- **claim:** In Doutre et al.'s French results, the teacher ensemble's WER of 20.2 was worse than the 18.8 of the single YT-RNNT teacher.
- **quote:** | French     | MD-RNNT          | 31.9                   | 42.8                   | |            | YT-RNNT          | 18.8                   | 23.6
  | |            | YT-CTC           | 21.0                   | 16.6                   | |            | Teacher ensemble | 20.2                   | 16.7
  |
- **tier:** PRIMARY
- **contested:** False

### id: W6-C29#7258ec9946

- **cid:** W6-C29
- **claim:** In Naderi et al.'s Table 3 (LLM correction of Whisper output), the Whisper Large V3 row shows WER 3.11 before and 3.34 after correction, a +7.4%
  relative change.
- **quote:** | Large V3  | 3.11  | 3.34            | (+7.4)  | 1.16 | 1.21            | (+4.3)  |
- **tier:** PRIMARY
- **contested:** False

### id: W6-C30#468410c41a

- **cid:** W6-C30
- **claim:** In Imai et al., GPT-4 correction over the ensemble's hypotheses had higher WER on complex datasets, underperforming even the mean system WER on the
  Sawyer child-speech set.
- **quote:** Conversely, GPT-4 exhibits a higher WER, particularly for more complex datasets like Sawyer, where it even underper- forms compared to the mean
  WER.
- **tier:** PRIMARY
- **contested:** False

### id: W6-C31#1475f4b53a

- **cid:** W6-C31
- **claim:** NeMo's confidence configuration supports a TDT-specific option to include duration-prediction confidence.
- **quote:** For TDT models, set `tdt_include_duration_confidence: true` to include duration prediction confidence.
- **tier:** PRIMARY
- **contested:** False

### id: W7-C01#4694595b84

- **cid:** W7-C01
- **claim:** Production ITN systems mostly use hand-written WFST grammars because ITN has extremely low tolerance for unrecoverable errors.
- **quote:** Many state-of-the-art ITN systems use hand-written weighted finite-state transducer(WFST) grammars since this task has extremely low tolerance to
  unrecoverable errors.
- **tier:** PRIMARY
- **contested:** False

### id: W7-C02#6b7364f048

- **cid:** W7-C02
- **claim:** NeMo's English WFST ITN grammars score 12.7% WER on full sentences of the Google Text Normalization test data, against 0.9% for Sunkara et al.'s
  neural model with covering grammars, which the authors call not comparable.
- **quote:** Their best results of 0.9% WER on full sentences on the test data is not comparable to the 12.7% that we achieve with our tool, see Table 1.
- **tier:** PRIMARY
- **contested:** False

### id: W7-C03#9589461058

- **cid:** W7-C03
- **claim:** Most NeMo ITN failures come from contextual disambiguation (e.g. 'two pounds' as weight or money) or from the long tail of special cases.
- **quote:** Most failing cases come from contextual disambiguation or the long tail of special cases.
- **tier:** PRIMARY
- **contested:** False

### id: W7-C04#6345289542

- **cid:** W7-C04
- **claim:** The naive word2number converter scored lower exact match than NeMo ITN on the cleaned dataset: 98.5% on CARDINAL and 78.65% on DECIMAL.
- **quote:** In general, the exact match scores of *word2number* are lower than those of NeMo ITN, with a exact match of 98.5% for CARDINAL, and 78.65% for
  DECIMAL on the cleaned dataset.
- **tier:** PRIMARY
- **contested:** False

### id: W7-C05#9609e23814

- **cid:** W7-C05
- **claim:** Pynini, which NeMo ITN uses, compiles WFST grammars and exports them as OpenFst finite-state archive (FAR) files.
- **quote:** *Pynini* [9] is a popular Python package for writing WFST-based grammars with *OpenFst* as a backend and can export compiled grammars into
  *OpenFst* finite-state archive (FAR) files.
- **tier:** PRIMARY
- **contested:** False

### id: W7-C06#464dc0aa83

- **cid:** W7-C06
- **claim:** WeTextProcessing (Pynini/OpenFst WFST TN and ITN) ships English in its published package, alongside Chinese and Japanese.
- **quote:** The published package includes Chinese, English, and Japanese.
- **tier:** PRIMARY
- **contested:** False

### id: W7-C07#2a7a3ffec8

- **cid:** W7-C07
- **claim:** sherpa-onnx's ITN example passes a Chinese number rule FST (itn_zh_number.fst) to the recognizer as rule_fsts.
- **quote:** rule_fsts = "./itn_zh_number.fst"
- **tier:** PRIMARY
- **contested:** False

### id: W7-C09#d297d811e7

- **cid:** W7-C09
- **claim:** Comparing a cascade (normalized ASR plus punctuation/case restoration LM) with E2E punctuated transducers, the 2-Decoder E2E model cut
  punctuation-case-aware WER by up to 24% relative (11.70% to 8.85%).
- **quote:** Comparison of error rates of the cascaded system and E2E models trained using punctuated data shows that the latter can lead to significant
  reductions in PC-WER. For instance, when using the 2-Decoder ASR model (P + N) we obtain a relative PC-WER reduction of up to 24% (from 11.70% to 8.85%).
- **tier:** PRIMARY
- **contested:** False

### id: W7-C10#c95f46a492

- **cid:** W7-C10
- **claim:** Post-processing ASR output with a punctuation and case restoration model increases model size and inference time and lacks acoustic cues for
  punctuation.
- **quote:** While this avoids punctuated transcripts in ASR training, it increases model size, inference time, and lacks acoustic cues for punctuation.
- **tier:** PRIMARY
- **contested:** False

### id: W7-C11#fcd2d40e14

- **cid:** W7-C11
- **claim:** In Cui et al.'s measurements the conditioned-predictor E2E model had RTF 0.44, 0.35 lower than the traditional cascaded system (0.79).
- **quote:** Notably, the proposed Conditioned Predictor ASR model has the lowest RTF, which is 0.35 lower (from 0.79 to 0.44) than the traditional cascaded
  system and 0.15 lower (from 0.59 to 0.44) than the 2-Decoder model, while maintaining similar performance.
- **tier:** PRIMARY
- **contested:** False

### id: W7-C13#ecbf49cd1c

- **cid:** W7-C13
- **claim:** Cui et al. define Punctuation-only Error Rate (PuncER), Case-only Error Rate (CaseER) and Punctuation-Case-aware WER (PC-WER) to score punctuation
  and casing alongside WER.
- **quote:** To better assess punctuation and casing performance and standardize error comparisons, we introduce Punctuation-only Error Rate (PuncER), Case-only
  Error Rate (CaseER) and Punctuation-Case-aware WER (PC-WER) alongside the WER.
- **tier:** PRIMARY
- **contested:** False

