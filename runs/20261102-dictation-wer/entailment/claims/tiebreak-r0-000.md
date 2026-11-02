# Entailment batch tiebreak-r0-000: claims mode, rubric v4
This view has 448 lines and 42 items. The file reader shows at most 300 lines per call: read every line, paging with ranges such as `:301-600`, before writing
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
Write one JSON row per item to verdicts/<JUDGE>/tiebreak-r0-000.jsonl, with the label under the key "verdict": {"id": "<item id>", "verdict": "<label>",
"reason": "<one sentence>"} plus any fields the rubric adds.

## Items

### id: L1-C01#520fa659f1

- **cid:** L1-C01
- **claim:** Scored with Whisper normalization and without compound merging, the shipped production stream makes 106 errors over 2,152 reference words (4.93%
  WER) on the 24 read dictations: 76 substitutions, 17 deletions and 13 insertions.
- **quote:** Source: `experiments/results/gpu/stream0-dict-sherpa-unified-norm.jsonl.gz`. 24 items, 2152 reference words, 106 errors, WER 4.93% (substitutions
  76, deletions 17, insertions 13).
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: L1-C02#8a3b2d8bfc

- **cid:** L1-C02
- **claim:** On the dictation set, rare or out-of-CMUdict reference words cause 34.9% of errors, near-homophone substitutions (one phoneme apart) 17.0%, and
  exact homophones 1.9%.
- **quote:** On the dictation set, of 106 errors: rare/OOV 37 (34.9%), function/filler 19 (17.9%), near-homophone 18 (17.0%), other substitution 14 (13.2%),
  other insertion 10 (9.4%), other deletion 6 (5.7%), homophone 2 (1.9%).
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: L1-C09#27c06bcedf

- **cid:** L1-C09
- **claim:** Level-normalizing each decode window lowered plain WER of the production dictation stream from 9.21% to 5.65%.
- **quote:** | Dictation, production stream | 24 dictations | 9.21% | 5.65% | +3.55 (+1.14, +6.88) |
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: L1-C10#8ee5c55bd5

- **cid:** L1-C10
- **claim:** Qwen3-ASR through sherpa-onnx returns no token times, which dictatr's incremental transcript and speaker labels need.
- **quote:** returns no token times, which the incremental transcript and speaker labels need
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: L1-C11#476150251c

- **cid:** L1-C11
- **claim:** dictatr loads the final Parakeet recognizer as a nemo_transducer with greedy_search decoding.
- **quote:** ModelType: "nemo_transducer", }, DecodingMethod: "greedy_search",
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W1-C04#dee381610b

- **cid:** W1-C04
- **claim:** Le et al. (2021) report that all of their proposed biasing techniques incurred minimal degradation of unbiased-word WER (U-WER) on the LibriSpeech
  biasing benchmark.
- **quote:** all of our proposed biasing techniques incur minimal degradation on U-WER, thus we focus exclusively on B-WER in the analysis.
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W1-C19#5a8402bd14

- **cid:** W1-C19
- **claim:** Combining keyword biasing with a word n-gram LM in one Aho-Corasick graph improved overall WER relative to keyword biasing alone by 3.8%, 21.6%,
  3.6%, 3.9%, 1% and 2.6% on DefinedAI, Earnings21 and CommonVoice EN, DE, FR, ES.
- **quote:** The overall WER is improved if keyword biasing is combined with n-gram LM: relative improvement w.r.t. keyword biasing alone is by 3.8%, 21.6%,
  3.6%, 3.9%, 1%, and 2.6% for DefinedAI, Earnings21, and CommonVoice EN, DE, FR, and ES respectively.
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W1-C20#db3edfe245

- **cid:** W1-C20
- **claim:** On LibriSpeech, the B-WER gain of DB-RNNT shrank progressively as the biasing list grew, and WFST shallow fusion showed the same trend to a much
  lesser extent.
- **quote:** DB-RNNT is also quite sensitive to the size of the biasing list, where the B-WER improvement compared to the baseline B1 gets progressively smaller
  as the biasing list gets larger. WFST shallow fusion exhibits a similar trend but to a much lesser extent.
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W1-C29#b1f566a905

- **cid:** W1-C29
- **claim:** Wispr Flow automatically adds corrected words to the personal dictionary only when 'auto-learn words' is on and the user edits the dictated text.
- **quote:** On Mac and Windows, Flow adds corrected words to your personal dictionary automatically only when “auto-learn words” is on and you change the
  dictated text; with the setting off, nothing is learned.
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W2-C09#6c23f48066

- **cid:** W2-C09
- **claim:** An NGPU-LM built only from a list of 200 target keywords was effective for keyword boosting, best with the LSTM RNN-T.
- **quote:** The language model for this set was built on the list of target keywords consisting of 200 elements. The obtained results showed the effectiveness
  of the proposed method in the conditions of keyword boosting with the best result for the RNN-TLSTM model.
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W2-C17#0338bafd68

- **cid:** W2-C17
- **claim:** The sherpa-onnx v1.13.8 offline example documents the --lm option as a path to an RNN LM model.
- **quote:** Path to RNN LM model
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W2-C25#b69f542d22

- **cid:** W2-C25
- **claim:** Whisper-LM found that too many LM-weight optimization trials can overfit the tuning data and perform worse on new datasets.
- **quote:** The number of trials is essential: making too few trials will not improve the results, and too many trials may lead to overfitting to the dataset,
  performing worse in new datasets, and not generalizing correctly.
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W3-C07#957a67c056

- **cid:** W3-C07
- **claim:** SpellMapper false positives are user-vocabulary phrases hallucinated into unrelated text; the paper's example corrupts the phrase "an artist’s
  right to fail".
- **quote:** is affected by the ratio of false positives - hallucinating user phrases in the unrelated text, e.g., an artist’s right to fail
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W3-C09#a41c522baf

- **cid:** W3-C09
- **claim:** Apple's phonetic search plus rescoring improves WER by 4.4–7.6% relative on benchmarks of popular movie titles.
- **quote:** We find that our approach improves word error rate between 4.4 and 7.6% relative on benchmarks of popular movie titles
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W3-C10#a8c70ee5e8

- **cid:** W3-C10
- **claim:** In Apple's phonetic correction, phone confusion probabilities are learned by aligning phonetic hypotheses with ground-truth transcriptions and
  estimating the confusion probabilities directly from the alignment.
- **quote:** are learned by aligning phonetic hypothesis and ground-truth transcriptions and estimating the confusion probabilities directly from the alignment
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W3-C21#df6e5631a2

- **cid:** W3-C21
- **claim:** OpenPhonemizer is designed as a drop-in replacement for espeak's phonemizer so that it can be used in software that is not GPL licensed.
- **quote:** OpenPhonemizer is designed to be a drop-in replacement for espeak's phonemizer. This means you can use DeepPhonemizer in your software even if your
  software is not GPL licensed.
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W4-C13#6867e56c0a

- **cid:** W4-C13
- **claim:** In G-SPIN, selecting the correction with an LLM significantly outperformed selecting the highest masked-LM-probability candidate in WER.
- **quote:** the LLM-based method significantly outperforms MLM-based selection in terms of WER and achieves notable improvements in SeMA score, while both
  methods yield comparable BERTScore.
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W4-C30#3f67d3b378

- **cid:** W4-C30
- **claim:** Raising the magnitude threshold to 100 almost entirely eliminated false alarms while missing about 8% of real-word errors.
- **quote:** The chart also shows that e.g. with a value of 100, we could almost entirely eliminate false alarms and only miss about 8% of RWSEs.
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W4-C32#deeab35ac3

- **cid:** W4-C32
- **claim:** On naturally occurring real-word errors mined from Wikipedia, both false alarms and misses were an order of magnitude higher than on the news data.
- **quote:** False alarms and misses increase by one order of magnitude on the datasets of documented RWSEs from WIKIpedia.
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W5-C01#64574f4f29

- **cid:** W5-C01
- **claim:** In HyPoradise's fine-tuning setting, H2T-LoRA reduced relative WER by 77.1% on ATIS and 55.1% on WSJ.
- **quote:** we observe that 1) correction techniques achieve significant performance gain in specific scenarios, where H2T-*LoRA* respectively reduces 77.1%
  and 55.1% relative WER on ATIS and WSJ.
- **tier:** PRIMARY
- **contested:** True
- **_rubric_version:** 4

### id: W5-C05#4c78b3eaa7

- **cid:** W5-C05
- **claim:** For a Conformer-Transducer, a T5 corrector fed only the 1-best hypothesis did not improve WER, while 5-best and 10-best inputs gave 6.0% and 7.7%
  relative gains on the test-other set.
- **quote:** Training an EC model using the 1-best hypotheses from the Transducer ASR, as described in Section II, did not improve performance, highlighting the
  challenge of surpassing a strong baseline with limited input information. However, using 5-best and 10-best lists as model input, the T5 EC model can achieve
  relative performance gains of 6.0% and 7.7% on the test other set, respectively.
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W5-C08#23aaa9d00a

- **cid:** W5-C08
- **claim:** Zero-shot GPT-4 correction gains shrink as the Whisper model gets stronger: 7.5% to 17.6% relative WER reduction for models below large-v2, with
  large-v2 as the exception.
- **quote:** Specifically, error correction yields higher WERR with smaller Whisper models. Except for Whisper large-v2, our method achieves a WERR ranging from
  7.5% to 17.6%, demonstrating the effectiveness of zero-shot error correction.
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W5-C20#41f1b4d4ee

- **cid:** W5-C20
- **claim:** FastCorrect 2, which takes multiple ASR candidates, lowered WER by a further 3.2% (in-house) and 2.6% (AISHELL-1) relative to the single-candidate
  corrector.
- **quote:** Experiments on our inhouse dataset and AISHELL-1 show that FastCorrect 2 can further reduce the WER over the previous correction model with single
  candidate by 3.2% and 2.6%, demonstrating the effectiveness of leveraging multiple candidates in ASR error correction.
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W5-C24#7fc510605d

- **cid:** W5-C24
- **claim:** Adding the StreamCorrect corrector increased last-token latency by 96 ms on average across chunk sizes.
- **quote:** Across chunk sizes, the LTL increases by an average of 96ms and remains below 300ms for chunk sizes up to 500ms.
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W5-C27#835cfe5090

- **cid:** W5-C27
- **claim:** With Apple Intelligence in macOS 27, Apple Dictation uses an on-device model to improve spelling, punctuation and capitalization, in English only,
  on M3-or-later Macs with at least 12GB of memory.
- **quote:** With Apple Intelligence* in macOS 27, dictation uses an on-device model to improve spelling, punctuation, and capitalization. Available in English
  on Mac models with M3 and later and at least 12GB of unified memory.
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W6-C02#2ff60467bc

- **cid:** W6-C02
- **claim:** In Fiscus's ROVER evaluation, frequency-of-occurrence voting (Nist1) gave 39.7% WER, a 5.3-point (11.8% relative) word error reduction.
- **quote:** From Table 1, note that the word error rate for Nist1 is 39.7%. This represents an incremental word error (WE) rate reduction of 5.3%, or an 11.8%
  relative reduction in word error rate.
- **tier:** PRIMARY
- **contested:** True
- **_rubric_version:** 4

### id: W6-C13#b2bfb62f6e

- **cid:** W6-C13
- **claim:** In sherpa-onnx v1.13.8, the NeMo TDT greedy decoder applies LogSoftmax to the token logits and keeps the log-probability of the selected token.
- **quote:** // Apply LogSoftmax to token logits and get log probability
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W6-C26#f9e947a0c1

- **cid:** W6-C26
- **claim:** Audhkhasi et al. conclude that word-frequency ROVER may not reduce WER below that of the best component system.
- **quote:** This leads us to conclude that the word frequency-based ROVER algorithm may not always reduce the WER beyond the WER of the best component ASR
  system.
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W6-C27#c4d30b78f9

- **cid:** W6-C27
- **claim:** In Doutre et al.'s Spanish results, the teacher ensemble had a teacher WER of 18.1, worse than the 16.4 of the single MD-RNNT teacher.
- **quote:** | Spanish    | MD-RNNT          | 16.4                   | 33.4                   | |            | YT-RNNT          | 18.6                   | 23.4
  | |            | YT-CTC           | 20.2                   | 16.9                   | |            | Teacher ensemble | 18.1                   | 16.4
  |
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W6-C28#11a012d927

- **cid:** W6-C28
- **claim:** In Doutre et al.'s French results, the teacher ensemble's WER of 20.2 was worse than the 18.8 of the single YT-RNNT teacher.
- **quote:** | French     | MD-RNNT          | 31.9                   | 42.8                   | |            | YT-RNNT          | 18.8                   | 23.6
  | |            | YT-CTC           | 21.0                   | 16.6                   | |            | Teacher ensemble | 20.2                   | 16.7
  |
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W6-C29#7258ec9946

- **cid:** W6-C29
- **claim:** In Naderi et al.'s Table 3 (LLM correction of Whisper output), the Whisper Large V3 row shows WER 3.11 before and 3.34 after correction, a +7.4%
  relative change.
- **quote:** | Large V3  | 3.11  | 3.34            | (+7.4)  | 1.16 | 1.21            | (+4.3)  |
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W7-C05#9609e23814

- **cid:** W7-C05
- **claim:** Pynini, which NeMo ITN uses, compiles WFST grammars and exports them as OpenFst finite-state archive (FAR) files.
- **quote:** *Pynini* [9] is a popular Python package for writing WFST-based grammars with *OpenFst* as a backend and can export compiled grammars into
  *OpenFst* finite-state archive (FAR) files.
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W7-C10#c95f46a492

- **cid:** W7-C10
- **claim:** Post-processing ASR output with a punctuation and case restoration model increases model size and inference time and lacks acoustic cues for
  punctuation.
- **quote:** While this avoids punctuated transcripts in ASR training, it increases model size, inference time, and lacks acoustic cues for punctuation.
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W7-C25#b48f2cfb7f

- **cid:** W7-C25
- **claim:** Applying an off-the-shelf disfluency detector to baseline ASR output significantly increased the error rate on fluent words (FER).
- **quote:** However, when we apply the “off-the-shelf” disfluency detection model on the output of the baseline ASR models, FER significantly increases
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W7-C27#1705215303

- **cid:** W7-C27
- **claim:** ITN errors can be catastrophic when they change meaning, e.g. 'one hundred and twenty three dollars' becoming $23.
- **quote:** Further, some errors can be catastrophic if they alter the semantics of the input, e.g. *“one hundred and twenty three dollars” ! $23*, see [5].
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W7-C30#ca09f6df77

- **cid:** W7-C30
- **claim:** FluidAudio's number formatter fixed money and dates but also produced wrong output such as '1 of the things', '1.17 1000000000', and dropped an
  'and'.
- **quote:** It fixed money and dates ("$1,250.", "January 5, 2025") but also wrote "1 of the things", turned "1.17 billion" into "1.17 1000000000", and dropped
  the "and" from "one question and two ideas".
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W8-C05#41503c9fda

- **cid:** W8-C05
- **claim:** Chondhekar et al. found unenhanced noisy audio had lower semWER than enhanced audio in all 40 tested model-by-condition configurations, with
  absolute semWER increases from 1.1% to 46.6%.
- **quote:** Original noisy audio achieves lower semWER than enhanced audio in all 40 tested configurations ... with degradations ranging from 1.1% to 46.6%
  absolute semWER increase.
- **tier:** PRIMARY
- **contested:** True
- **_rubric_version:** 4

### id: W8-C06#8b3d1efeb4

- **cid:** W8-C06
- **claim:** Under Gaussian noise at amplitude 0.017, Parakeet's semWER rose from 15.58% to 27.48% and Whisper's from 16.19% to 51.11% when the noisy audio was
  enhanced.
- **quote:** Gaussian Noise: ... At amplitude 0.017, Whisper’s semWER increases from 16.19% to 51.11% ... Parakeet also experiences a significant rise from
  15.58% to 27.48%.
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W8-C08#55bba78455

- **cid:** W8-C08
- **claim:** Chondhekar et al. note that desktop audio is captured through an OS-managed pipeline that often applies noise suppression or echo cancellation by
  default.
- **quote:** The audio is captured through an operating system (OS) managed audio pipeline, which often applies signal processing such as noise suppression or
  echo cancellation by default.
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W8-C09#db670ed3da

- **cid:** W8-C09
- **claim:** Braun and Gamper state that speech distortion and artifacts introduced by deep-learning noise suppression often significantly degrade ASR rates.
- **quote:** Furthermore, the introduced speech distortion and artifacts greatly harm speech quality and intelligibility, and often significantly degrade
  automatic speech recognition (ASR) rates.
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

### id: W8-C14#8748d5f41e

- **cid:** W8-C14
- **claim:** With FRCRN on VoiceBank+DEMAND, Whisper's WER was best under weak mask-magnitude correction (6.44 to 5.57 at alpha .25) and returned to 6.46 at
  full correction, while wav2vec2 improved from 17.13 to 10.20 near full correction.
- **quote:** On VoiceBank+DEMAND with FRCRN, wav2vec2.0 improves from 17.13 to 10.20 WER near full magnitude correction ($\alpha=.85$), while Whisper reaches
  its best WER under much weaker correction, improving from 6.44 to 5.57 at $\alpha=.25$ and returning to 6.46 at full magnitude.
- **tier:** PRIMARY
- **contested:** True
- **_rubric_version:** 4

### id: W8-C23#d83c7d4b8b

- **cid:** W8-C23
- **claim:** NeMo's buffered RNNT script defaults to the 'tdt' merge algorithm for TDT models and 'middle' for RNNT models.
- **quote:** if None, we use 'middle' for rnnt and 'tdt' for tdt.
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

