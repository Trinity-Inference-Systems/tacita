# Entailment batch batch-001: claims mode, rubric v4
This view has 463 lines and 50 items. The file reader shows at most 300 lines per call: read every line, paging with ranges such as `:301-600`, before writing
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
Write one JSON row per item to verdicts/<JUDGE>/batch-001.jsonl, with the label under the key "verdict": {"id": "<item id>", "verdict": "<label>", "reason":
"<one sentence>"} plus any fields the rubric adds.

## Items

### id: W2-C03#1ab731a75a

- **cid:** W2-C03
- **claim:** Greedy decoding with NGPU-LM gave relative WER reductions from 8.4% (both transducer models on SPGI) to 9.7% (TDT on SLURP).
- **quote:** With the proposed greedy decoding using NGPU-LM, we achieve relative word error rate reduction (WERR) ranging from 8.4% (both models on SPGI) to
  9.7% (TDT on SLURP).
- **tier:** PRIMARY
- **contested:** False

### id: W2-C04#58468f9385

- **cid:** W2-C04
- **claim:** Directly adding LM scores to transducer scores increased the deletion rate because the blank symbol, which the LM does not score, dominates.
- **quote:** In initial experiments, we found that directly combining transducer and language model scores led to an increased deletion rate. This issue arises
  due to the dominance of the blank symbol (which is not scored by LM), negatively impacting performance.
- **tier:** PRIMARY
- **contested:** False

### id: W2-C05#5f665da1dd

- **cid:** W2-C05
- **claim:** NGPU-LM avoids the blank problem with two-stage token selection that keeps blank and non-blank predictions separate at each decoding step.
- **quote:** To address this, we introduce a two-stage token selection algorithm that maintains a distinction between blank and non-blank predictions at each
  decoding step.
- **tier:** PRIMARY
- **contested:** False

### id: W2-C06#4e4748c1b9

- **cid:** W2-C06
- **claim:** In NGPU-LM experiments, beam search without an LM gave no significant accuracy improvement over greedy while being about 11x slower.
- **quote:** Notably, beam search without an LM fails to provide a significant accuracy improvement while causing a substantial 11x performance degradation.
- **tier:** PRIMARY
- **contested:** False

### id: W2-C07#e90d064c74

- **cid:** W2-C07
- **claim:** In the NGPU-LM experiments all LMs needed less than 100MB of GPU memory except the SPGI model, which used 1.5GB.
- **quote:** All models require less than 100MB on the GPU memory, with the exception of the model built on SPGI, which uses 1.5GB.
- **tier:** PRIMARY
- **contested:** False

### id: W2-C08#80c111e8c6

- **cid:** W2-C08
- **claim:** Full-vocabulary LM scoring at every greedy step is impractically slow with conventional CPU-bound sequential n-gram queries, according to the
  NGPU-LM authors.
- **quote:** Such approach would be impractically slow with conventional LM implementations due to CPU-bound sequential queries but is efficient with NGPU-LM.
- **tier:** PRIMARY
- **contested:** True

### id: W2-C09#6c23f48066

- **cid:** W2-C09
- **claim:** An NGPU-LM built only from a list of 200 target keywords was effective for keyword boosting, best with the LSTM RNN-T.
- **quote:** The language model for this set was built on the list of target keywords consisting of 200 elements. The obtained results showed the effectiveness
  of the proposed method in the conditions of keyword boosting with the best result for the RNN-TLSTM model.
- **tier:** PRIMARY
- **contested:** False

### id: W2-C10#16622b1d3f

- **cid:** W2-C10
- **claim:** In NGPU-LM's ablation, the LSTM HAT model (with ILM subtraction available) gave the best SLURP result but was slightly worse than the LSTM RNN-T on
  SPGI.
- **quote:** HATLSTM showed the best result on SLURP, but slightly inferior to RNN-TLSTM in the case of SPGI.
- **tier:** PRIMARY
- **contested:** True

### id: W2-C11#17d486a2fe

- **cid:** W2-C11
- **claim:** LODR (low-order density ratio) consistently outperformed plain shallow fusion in all tested tasks and performed close to ILME.
- **quote:** It is shown that LODR consistently outperforms SF in all tasks, while performing generally close to ILME and better than DR in most tests.
- **tier:** PRIMARY
- **contested:** False

### id: W2-C12#edc825e061

- **cid:** W2-C12
- **claim:** With 30K-hour RNN-T and AED models, ILME gave up to 15.5% relative WER reduction over shallow fusion on out-of-domain LibriSpeech and 6.8% on
  in-domain Microsoft production test sets.
- **quote:** Experimented with 30K-hour trained RNN-T and AED models, ILME achieves up to 15.5% and 6.8% relative word error rate reductions from Shallow Fusion
  on out-of-domain LibriSpeech and in-domain Microsoft production test sets, respectively.
- **tier:** PRIMARY
- **contested:** False

### id: W2-C13#430f7a2ff3

- **cid:** W2-C13
- **claim:** In icefall's LODR tutorial, the best shallow-fusion WER with beam size 4 was 2.77/7.08 and LODR further improved on it.
- **quote:** with beam size of 4 is `2.77/7.08`, LODR indeed **further improves** the WER.
- **tier:** PRIMARY
- **contested:** False

### id: W2-C14#049be04f57

- **cid:** W2-C14
- **claim:** LODR requires an additional bigram LM estimated on the source domain, such as the ASR training corpus.
- **quote:** In LODR, an additional bi-gram LM estimated on the source domain (e.g training corpus) is required.
- **tier:** PRIMARY
- **contested:** False

### id: W2-C15#d660b21856

- **cid:** W2-C15
- **claim:** In sherpa-onnx v1.13.8, the offline LM config's model field is a path to an ONNX model.
- **quote:** // path to the onnx model
- **tier:** PRIMARY
- **contested:** False

### id: W2-C16#631bb951d2

- **cid:** W2-C16
- **claim:** sherpa-onnx v1.13.8's C++ OfflineLMConfig has a LODR FST field.
- **quote:** std::string lodr_fst;
- **tier:** PRIMARY
- **contested:** False

### id: W2-C17#0338bafd68

- **cid:** W2-C17
- **claim:** The sherpa-onnx v1.13.8 offline example documents the --lm option as a path to an RNN LM model.
- **quote:** Path to RNN LM model
- **tier:** PRIMARY
- **contested:** False

### id: W2-C18#97f7a753db

- **cid:** W2-C18
- **claim:** In the sherpa-onnx offline example, the LODR FST is used only when an RNN LM is also given.
- **quote:** Path to LODR FST model. Used only when --lm is given.
- **tier:** PRIMARY
- **contested:** False

### id: W2-C19#bc66eff94b

- **cid:** W2-C19
- **claim:** NeMo documents that applying the LM only to non-blank tokens can produce excessive blank predictions at higher LM weights, increasing deletions.
- **quote:** This can lead to excessive blank predictions at higher LM weights, increasing deletion errors.
- **tier:** PRIMARY
- **contested:** False

### id: W2-C20#e95171121f

- **cid:** W2-C20
- **claim:** NeMo states greedy decoding with NGPU-LM fusion is less accurate than full beam search but offers a balance of speed and accuracy.
- **quote:** While not as accurate as full beam search, greedy decoding with NGPU-LM fusion offers a compelling balance between speed and accuracy.
- **tier:** PRIMARY
- **contested:** False

### id: W2-C21#9d40c0d00f

- **cid:** W2-C21
- **claim:** Personalized LMs trained on each user's text-only data lowered average per-user WER on UserLibri in streaming and non-streaming models, by 2.5 for
  test-other users when streaming.
- **quote:** We are able to lower the average word error rate per user across both sets in streaming and nonstreaming models, including an improvement of 2.5
  for the harder set of test-other users when streaming.
- **tier:** PRIMARY
- **contested:** False

### id: W2-C22#37c3e99689

- **cid:** W2-C22
- **claim:** Whisper-LM reported up to 51% improvement in-distribution and up to 34% out-of-distribution from statistical (n-gram) LMs, with LLMs giving
  moderate but consistently robust gains.
- **quote:** We obtained improvements up to 51% for in-distribution datasets and up to 34% for out-of-distribution sentences using statistical language models,
  while large language models provided moderate but consistently robust improvement across diverse linguistic contexts.
- **tier:** PRIMARY
- **contested:** True

### id: W2-C23#ab5459090a

- **cid:** W2-C23
- **claim:** In Whisper-LM, the Large, Large-V2 and Large-V3 models often showed minimal to negative improvements on the Spanish out-of-distribution datasets
  FLEURS and MLS.
- **quote:** For example, when tested on Spanish OOD datasets like FLEURS and MLS, the Large, Large-V2, and Large-V3 models often show minimal to negative
  improvements.
- **tier:** PRIMARY
- **contested:** True

### id: W2-C24#f230437e18

- **cid:** W2-C24
- **claim:** Whisper-LM attributes the weak large-model results partly to LM parameters tuned on Tiny models that may not scale to larger architectures.
- **quote:** This could be indicative of the limitations of the current LM parameters used, which were optimized based on the Tiny models and may not scale
  correctly across larger model architectures.
- **tier:** PRIMARY
- **contested:** False

### id: W2-C25#b69f542d22

- **cid:** W2-C25
- **claim:** Whisper-LM found that too many LM-weight optimization trials can overfit the tuning data and perform worse on new datasets.
- **quote:** The number of trials is essential: making too few trials will not improve the results, and too many trials may lead to overfitting to the dataset,
  performing worse in new datasets, and not generalizing correctly.
- **tier:** PRIMARY
- **contested:** False

### id: W2-C26#4cf9cbdf56

- **cid:** W2-C26
- **claim:** ProGRes, which rescores and expands ASR n-best lists with LLMs, reported 5% to 25% relative WER improvement across different speech recognizers.
- **quote:** We evaluated our approach using different speech recognizers and observed significant relative improvement in the word error rate (WER) ranging
  from 5% to 25%.
- **tier:** PRIMARY
- **contested:** False

### id: W3-C01#cd2c990d65

- **cid:** W3-C01
- **claim:** SpellMapper's candidate retrieval based on misspelled n-gram mappings reaches up to 90% recall with only the top 10 candidates on Spoken Wikipedia.
- **quote:** a novel algorithm for candidate retrieval, based on misspelled n-gram mappings, which gives up to 90% recall with just the top 10 candidates on
  Spoken Wikipedia
- **tier:** PRIMARY
- **contested:** False

### id: W3-C02#6c4f7c8a79

- **cid:** W3-C02
- **claim:** SpellMapper post-correction gives a 6.4–21.4% relative WER decrease on three public datasets from different domains.
- **quote:** The proposed spellchecking approach demonstrates sustainable improvement (6.4-21.4% relative WER decrease) on three public datasets from different
  domains
- **tier:** PRIMARY
- **contested:** True

### id: W3-C03#c86bfb6048

- **cid:** W3-C03
- **claim:** Applied to a transducer ASR model that was not used in its data preparation, SpellMapper gives a WER improvement similar to that on the CTC model,
  with recall lower by 1.8–7.2% and precision lower by 0.2–4.7%.
- **quote:** Note that transducer ASR model was not used in any stage of data preparation for the spellchecking model. Still, the post-correction gives a
  similar WER improvement, though recall and precision are slightly decreased (recall by 1.8-7.2%, precision by 0.2-4.7%), compared to the CTC model.
- **tier:** PRIMARY
- **contested:** False

### id: W3-C04#0410d301cc

- **cid:** W3-C04
- **claim:** SpellMapper's corrector uses a pre-trained BERT backbone with 67M parameters.
- **quote:** We use a pre-trained BERT model with 67M parameters as a backbone model
- **tier:** PRIMARY
- **contested:** False

### id: W3-C05#b13d03f413

- **cid:** W3-C05
- **claim:** In SpellMapper's evaluation, each user's custom vocabulary is built from capitalized multi-word phrases and rare words taken from that user's
  reference texts.
- **quote:** we select capitalized multi-word phrases and rare words from their reference texts to serve as custom vocabulary.
- **tier:** PRIMARY
- **contested:** False

### id: W3-C06#6b037f788a

- **cid:** W3-C06
- **claim:** SpellMapper's precision of 77–87% means it generates many false positives.
- **quote:** The precision metrics between 77-87% show that the model generates many false positives.
- **tier:** PRIMARY
- **contested:** False

### id: W3-C07#957a67c056

- **cid:** W3-C07
- **claim:** SpellMapper false positives are user-vocabulary phrases hallucinated into unrelated text; the paper's example corrupts the phrase "an artist’s
  right to fail".
- **quote:** is affected by the ratio of false positives - hallucinating user phrases in the unrelated text, e.g., an artist’s right to fail
- **tier:** PRIMARY
- **contested:** False

### id: W3-C08#9a662294b7

- **cid:** W3-C08
- **claim:** SpellMapper's authors state that edit-distance candidate retrieval is slow, non-trainable and may have low recall because it relies only on common
  letters.
- **quote:** However, the edit-distance approach is slow, non-trainable, and may have low recall as it relies only on common letters.
- **tier:** PRIMARY
- **contested:** False

### id: W3-C09#a41c522baf

- **cid:** W3-C09
- **claim:** Apple's phonetic search plus rescoring improves WER by 4.4–7.6% relative on benchmarks of popular movie titles.
- **quote:** We find that our approach improves word error rate between 4.4 and 7.6% relative on benchmarks of popular movie titles
- **tier:** PRIMARY
- **contested:** False

### id: W3-C10#a8c70ee5e8

- **cid:** W3-C10
- **claim:** In Apple's phonetic correction, phone confusion probabilities are learned by aligning phonetic hypotheses with ground-truth transcriptions and
  estimating the confusion probabilities directly from the alignment.
- **quote:** are learned by aligning phonetic hypothesis and ground-truth transcriptions and estimating the confusion probabilities directly from the alignment
- **tier:** PRIMARY
- **contested:** False

### id: W3-C11#7bf43860fa

- **cid:** W3-C11
- **claim:** Van Gysel et al. argue that relying on TTS to inject text-only data such as new entities into correction training can bias the system towards
  errors that only occur in synthetic audio.
- **quote:** (2) reliance on TTS to inject text-only data (such as new entities) can bias the system towards errors that only occur in synthetic audio.
- **tier:** PRIMARY
- **contested:** True

### id: W3-C12#de3b7cc37f

- **cid:** W3-C12
- **claim:** In an ablation of Apple's phonetic-correction rescorer, removal of the phonetic features improved quality slightly.
- **quote:** and removal of the phonetic features improves quality slightly.
- **tier:** PRIMARY
- **contested:** True

### id: W3-C13#e801f34b75

- **cid:** W3-C13
- **claim:** g2p_en predicts pronunciations for out-of-vocabulary words with a neural network model.
- **quote:** For OOVs, we predict their pronunciations using our neural net model.
- **tier:** PRIMARY
- **contested:** False

### id: W3-C14#29561d7d80

- **cid:** W3-C14
- **claim:** The g2p_en repository is licensed under Apache License 2.0.
- **quote:** License: Apache License 2.0
- **tier:** PRIMARY
- **contested:** False

### id: W3-C15#8ea6c7a205

- **cid:** W3-C15
- **claim:** DeepPhonemizer by default applies a stored word-phoneme dictionary first and uses its Transformer model only to predict out-of-dictionary words.
- **quote:** By default, the phonemizer stores a dictionary of word-phoneme mappings that is applied first, and it uses the Transformer model only to predict
  out-of-dictionary words.
- **tier:** PRIMARY
- **contested:** False

### id: W3-C16#c89bea125f

- **cid:** W3-C16
- **claim:** Phonetisaurus trains and applies grapheme-to-phoneme models for speech recognition using the OpenFst framework.
- **quote:** This repository contains scripts suitable for training, evaluating and using grapheme-to-phoneme models for speech recognition using the OpenFst
  framework.
- **tier:** PRIMARY
- **contested:** False

### id: W3-C17#0960d2cba9

- **cid:** W3-C17
- **claim:** Phonetisaurus is licensed under the BSD 3-Clause licence.
- **quote:** BSD-3-Clause license
- **tier:** PRIMARY
- **contested:** False

### id: W3-C18#5b17a7e7dc

- **cid:** W3-C18
- **claim:** CMUdict 0.7b contains about 138k manual pronunciation entries in the ARPAbet phoneme set.
- **quote:** For English we use CMUDICT 0.7b with about 138k manual pronunciation entries using the ARPAbet phoneme set.
- **tier:** PRIMARY
- **contested:** False

### id: W3-C19#1c62c171b7

- **cid:** W3-C19
- **claim:** Milde et al. found that, comparing individual models, traditional joint-sequence n-gram G2P (Sequitur) was still largely favored over their seq2seq
  models.
- **quote:** Our results still largely favor traditional joint sequence n-gram modelling (with Sequitur G2P) if individual models are com- pared, similarly to
  related work.
- **tier:** PRIMARY
- **contested:** False

### id: W3-C21#df6e5631a2

- **cid:** W3-C21
- **claim:** OpenPhonemizer is designed as a drop-in replacement for espeak's phonemizer so that it can be used in software that is not GPL licensed.
- **quote:** OpenPhonemizer is designed to be a drop-in replacement for espeak's phonemizer. This means you can use DeepPhonemizer in your software even if your
  software is not GPL licensed.
- **tier:** PRIMARY
- **contested:** False

### id: W3-C22#d7b605070a

- **cid:** W3-C22
- **claim:** Loading OpenPhonemizer's built-in word/phoneme dictionary makes the model about 100 MB larger and use more memory, but much faster.
- **quote:** Please note that by default, OpenPhonemizer loads a built-in dictionary of words/phonemes. Because storage is quite inefficient, the model is
  ~100MB larger and uses more memory, however it is _much_ faster.
- **tier:** PRIMARY
- **contested:** False

### id: W3-C23#3511365dc0

- **cid:** W3-C23
- **claim:** Dragon's spelling mode understands only letters and numbers, which makes it less likely to misinterpret speech.
- **quote:** It *only* understands letters and numbers, so it is less likely to misinterpret your speech.
- **tier:** PRIMARY
- **contested:** False

### id: W3-C24#a316615b60

- **cid:** W3-C24
- **claim:** In Dragon's dictation mode, dictated letters are assumed to be initials or acronyms and are uppercase by default unless Dragon interprets the
  letter as a word such as "a".
- **quote:** Because **Dictation mode** is not optimal for spelling out words, it assumes dictated letters are initials or acronyms (see examples below).
  Letters are uppercase by default, unless Dragon interprets the letter as a word (such as "a").
- **tier:** PRIMARY
- **contested:** False

### id: W3-C25#eaefaf3031

- **cid:** W3-C25
- **claim:** Dragon recognizes many acronyms and formats them automatically, whether they are pronounced as words (NATO, AIDS) or as letters (HTML, BBC).
- **quote:** Dragon recognizes many acronyms and will automatically format them correctly. In Dictation mode, you can pronounce acronyms the way you would
  normally, whether they are pronounced as words (e.g. NATO, AIDS) or letters (e.g. HTML, BBC).
- **tier:** PRIMARY
- **contested:** False

### id: W3-C26#cfafb78e46

- **cid:** W3-C26
- **claim:** A lightweight seq2seq system that generates a name spelling from varied user input outperforms a strong LM-driven rule-based baseline for spoken
  name capture.
- **quote:** we propose a lightweight Seq-2-Seq system which generates a name spell from a varying user input. Our proposed method outperforms the strong
  baseline which is based on LM-driven rule-based approach.
- **tier:** PRIMARY
- **contested:** False

### id: W4-C01#0076b762bb

- **cid:** W4-C01
- **claim:** Converted to accuracy, the Zesch et al. confusion-set detector scores .965 on the NEWS dataset with 52 confusion sets and a magnitude threshold of
  10.
- **quote:** Converting our metrics into accuracy, we obtain on the NEWS dataset an accuracy of .965 (for our 52 confusion sets and *µ* = 10), which is in the
  same ballpark
- **tier:** PRIMARY
- **contested:** True

