# Entailment batch batch-000: claims mode, rubric v4
This view has 478 lines and 50 items. The file reader shows at most 300 lines per call: read every line, paging with ranges such as `:301-600`, before writing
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
Write one JSON row per item to verdicts/<JUDGE>/batch-000.jsonl, with the label under the key "verdict": {"id": "<item id>", "verdict": "<label>", "reason":
"<one sentence>"} plus any fields the rubric adds.

## Items

### id: L1-C01#520fa659f1

- **cid:** L1-C01
- **claim:** Scored with Whisper normalization and without compound merging, the shipped production stream makes 106 errors over 2,152 reference words (4.93%
  WER) on the 24 read dictations: 76 substitutions, 17 deletions and 13 insertions.
- **quote:** Source: `experiments/results/gpu/stream0-dict-sherpa-unified-norm.jsonl.gz`. 24 items, 2152 reference words, 106 errors, WER 4.93% (substitutions
  76, deletions 17, insertions 13).
- **tier:** PRIMARY
- **contested:** False

### id: L1-C02#8a3b2d8bfc

- **cid:** L1-C02
- **claim:** On the dictation set, rare or out-of-CMUdict reference words cause 34.9% of errors, near-homophone substitutions (one phoneme apart) 17.0%, and
  exact homophones 1.9%.
- **quote:** On the dictation set, of 106 errors: rare/OOV 37 (34.9%), function/filler 19 (17.9%), near-homophone 18 (17.0%), other substitution 14 (13.2%),
  other insertion 10 (9.4%), other deletion 6 (5.7%), homophone 2 (1.9%).
- **tier:** PRIMARY
- **contested:** False

### id: L1-C03#7c6de565bf

- **cid:** L1-C03
- **claim:** On FLEURS read sentences, rare or out-of-CMUdict words cause 31.5% of errors, near-homophones 16.2% and exact homophones 4.4%.
- **quote:** On FLEURS, of 591 errors: rare/OOV 186 (31.5%), function/filler 120 (20.3%), near-homophone 96 (16.2%), other substitution 81 (13.7%), other
  deletion 44 (7.4%), other insertion 38 (6.4%), homophone 26 (4.4%).
- **tier:** PRIMARY
- **contested:** False

### id: L1-C04#deecd76721

- **cid:** L1-C04
- **claim:** On AMI headset meeting clips, function words and fillers cause 51.5% of errors, while rare words cause 5.1% and exact homophones 0.5%.
- **quote:** On AMI headset, of 9570 errors: function/filler 4925 (51.5%), other deletion 1870 (19.5%), other substitution 1079 (11.3%), near-homophone 657
  (6.9%), other insertion 505 (5.3%), rare/OOV 486 (5.1%), homophone 48 (0.5%).
- **tier:** PRIMARY
- **contested:** False

### id: L1-C05#e2503a398f

- **cid:** L1-C05
- **claim:** The most frequent dictation-set substitutions are proper nouns and rare words, such as kundalini heard as kadali, Schengen as Shenzhen and Asus as
  asis.
- **quote:** Top substitutions on the dictation set (reference → hypothesis): the → a (2); kundalini → kadali (2); schengen → shenzhen (1); purposefully →
  purposely (1); rip → rib (1); pa → pay (1); amb → am (1); tunafish → tuna (1); etc → fish (1); year → years (1); asus → asis (1); eee → epc (1).
- **tier:** PRIMARY
- **contested:** False

### id: L1-C06#0d8922cb25

- **cid:** L1-C06
- **claim:** On AMI headset clips, acronym spelling conventions produce the top substitutions: t scored as tv 84 times, l as lcd 39 times and x as xml 21 times.
- **quote:** Top substitutions on AMI headset (reference → hypothesis): t → tv (84); l → lcd (39); a → the (31); yep → yeah (30); that → it (29); yeah → no
  (25); kay → okay (25); yeah → yep (21); x → xml (21);
- **tier:** PRIMARY
- **contested:** False

### id: L1-C07#b41150c75b

- **cid:** L1-C07
- **claim:** In dictatr's experiments, modified beam search on decode windows scored 12.06% WER against 10.28% for greedy decoding with the same window options.
- **quote:** `pv-beam`: modified beam search on windows, 12.06% against 10.28% greedy in `pc-3,20,0.6,1.0`.
- **tier:** PRIMARY
- **contested:** False

### id: L1-C08#06f1a35920

- **cid:** L1-C08
- **claim:** dictatr's experiments found that AMI writes acronyms as spelled letters while Parakeet Unified writes them as words, which counts as errors.
- **quote:** **Scoring conventions:** AMI spells acronyms as letters ("T. V.", "L. C. D."). Unified writes "TV" and "LCD", which counts as errors
- **tier:** PRIMARY
- **contested:** False

### id: L1-C09#27c06bcedf

- **cid:** L1-C09
- **claim:** Level-normalizing each decode window lowered plain WER of the production dictation stream from 9.21% to 5.65%.
- **quote:** | Dictation, production stream | 24 dictations | 9.21% | 5.65% | +3.55 (+1.14, +6.88) |
- **tier:** PRIMARY
- **contested:** False

### id: L1-C10#8ee5c55bd5

- **cid:** L1-C10
- **claim:** Qwen3-ASR through sherpa-onnx returns no token times, which dictatr's incremental transcript and speaker labels need.
- **quote:** returns no token times, which the incremental transcript and speaker labels need
- **tier:** PRIMARY
- **contested:** False

### id: L1-C11#476150251c

- **cid:** L1-C11
- **claim:** dictatr loads the final Parakeet recognizer as a nemo_transducer with greedy_search decoding.
- **quote:** ModelType: "nemo_transducer", }, DecodingMethod: "greedy_search",
- **tier:** PRIMARY
- **contested:** False

### id: L1-C12#8960c02a3d

- **cid:** L1-C12
- **claim:** dictatr's custom-word correction replaces whole words case-insensitively, with no phonetic or fuzzy matching.
- **quote:** ApplyCustomWords replaces whole-word, case-insensitive mishearings.
- **tier:** PRIMARY
- **contested:** False

### id: L1-C13#56f5af31a6

- **cid:** L1-C13
- **claim:** dictatr's optional LLM polish output is shipped only when a guard judges it a plausible copy-edit.
- **quote:** PolishGuard ships polished only when it is a plausible copy-edit of
- **tier:** PRIMARY
- **contested:** False

### id: L1-C14#46abff68a1

- **cid:** L1-C14
- **claim:** dictatr's polish prompt contains the primary transcript and an optional alternate hypothesis.
- **quote:** PolishPrompt returns messages containing the primary transcript, an optional
- **tier:** PRIMARY
- **contested:** False

### id: L1-C15#2c56a64848

- **cid:** L1-C15
- **claim:** sherpa-onnx 1.13.8's Go offline recognizer config offers greedy_search or modified_beam_search decoding plus hotwords file and score, blank
  penalty, rule FSTs/FARs and a homophone replacer.
- **quote:** // Valid decoding method: greedy_search, modified_beam_search DecodingMethod string // Used only when DecodingMethod is modified_beam_search.
  MaxActivePaths int HotwordsFile string HotwordsScore float32 BlankPenalty float32 RuleFsts string RuleFars string Hr HomophoneReplacerConfig
- **tier:** PRIMARY
- **contested:** False

### id: L1-C16#a554528f37

- **cid:** L1-C16
- **claim:** sherpa-onnx 1.13.8's Go offline LM config takes a model path and an LM score scale.
- **quote:** Model string // Path to the model Scale float32 // scale for LM score
- **tier:** PRIMARY
- **contested:** False

### id: L1-C17#62e1039b5e

- **cid:** L1-C17
- **claim:** sherpa-onnx 1.13.8's Go homophone replacer config takes a lexicon and rule FSTs, and its dictionary-directory field is unused.
- **quote:** DictDir string // unused Lexicon string RuleFsts string
- **tier:** PRIMARY
- **contested:** False

### id: L1-C18#50f5100f95

- **cid:** L1-C18
- **claim:** The installed Parakeet Unified export has only encoder, decoder, joiner and tokens files, so it ships no CTC head.
- **quote:** The installed Parakeet Unified model directory contains exactly these files: decoder.int8.onnx encoder.int8.onnx joiner.int8.onnx tokens.txt
- **tier:** PRIMARY
- **contested:** False

### id: L1-C19#d7f6af62b2

- **cid:** L1-C19
- **claim:** The sherpa-onnx 1.13.8 library that dictatr ships contains a modified-beam-search decoder for NeMo transducers.
- **quote:** The shipped sherpa-onnx 1.13.8 C API library contains the class OfflineTransducerModifiedBeamSearchNeMoDecoder.
- **tier:** PRIMARY
- **contested:** False

### id: L1-C20#b6a3e8931a

- **cid:** L1-C20
- **claim:** sherpa-onnx 1.13.8's Go offline result carries per-token log-probabilities alongside tokens, timestamps and durations.
- **quote:** Text string Tokens []string Timestamps []float32 Durations []float32 YsLogProbs []float32
- **tier:** PRIMARY
- **contested:** False

### id: W1-C01#eb3dd8c930

- **cid:** W1-C01
- **claim:** GPU-PB phrase boosting improved key-phrase F-score by 8-10% absolute with greedy decoding and 17-23% absolute with beam search, with an additional
  improvement in overall WER relative to no boosting.
- **quote:** The obtained results showed an improvement of key phrases recognition (F-score) by 8-10% in greedy and 17-23% absolute in beam search decoding,
  with an additional improvement in overall WER relative to the baseline without phrase-boosting.
- **tier:** PRIMARY
- **contested:** False

### id: W1-C02#42e80a5d6c

- **cid:** W1-C02
- **claim:** GPU-PB slowed decoding by an average of 2-5% RTFx across all models and datasets tested, including context lists of up to 1000 phrases, even with
  beam search.
- **quote:** GPU-PB demonstrated an average slowdown of 2-5% in RTFx across all ASR models and datasets considered (including test sets with a context list size
  of up to 1000 phrases – MultiMed), even in the case of beam search.
- **tier:** PRIMARY
- **contested:** False

### id: W1-C03#5fa2783d14

- **cid:** W1-C03
- **claim:** GPU-PB's overall WER gain was largest on CSTalks, the test set with the highest density of context-list key phrases.
- **quote:** GPU-PB improved the accuracy of key phrase recognition (F-score) and also achieved additional improvements in overall speech recognition accuracy
  (WER) for almost all cases considered. This effect is most noticeable for the CSTalks dataset, as it has the highest density of key phrases from the context
  list, for which recognition accuracy can be improved.
- **tier:** PRIMARY
- **contested:** False

### id: W1-C04#dee381610b

- **cid:** W1-C04
- **claim:** Le et al. (2021) report that all of their proposed biasing techniques incurred minimal degradation of unbiased-word WER (U-WER) on the LibriSpeech
  biasing benchmark.
- **quote:** all of our proposed biasing techniques incur minimal degradation on U-WER, thus we focus exclusively on B-WER in the analysis.
- **tier:** PRIMARY
- **contested:** False

### id: W1-C05#4131dedeeb

- **cid:** W1-C05
- **claim:** In ConEC's icefall baseline, simple shallow fusion with a synthesized context (all reference rare words plus 500 distractors per utterance) cut
  rare-word WER by 50% without harming common-word WER.
- **quote:** Simple shallow fusion method with the synthesized context consisting of all rare words in the reference transcription combined with 500 distractors
  for each utterance, remarkably reduces the rare words WERby50%withoutharmingcommonwordsWER.
- **tier:** PRIMARY
- **contested:** False

### id: W1-C06#b406d33982

- **cid:** W1-C06
- **claim:** CTC-WS matches CTC log-probabilities against a compact context graph to find biasing candidates and replaces the corresponding greedy-recognition
  spans with valid candidates.
- **quote:** The proposed method matches CTC log-probabilities against a compact context graph to detect potential context-biasing candidates. The valid
  candidates then replace their greedy recognition counterparts in corresponding frame intervals.
- **tier:** PRIMARY
- **contested:** False

### id: W1-C07#a95a2cb7f4

- **cid:** W1-C07
- **claim:** Applying CTC-WS to a transducer requires a hybrid Transducer-CTC model.
- **quote:** A Hybrid Transducer-CTC model enables the CTC-WS application for the Transducer model.
- **tier:** PRIMARY
- **contested:** False

### id: W1-C08#ca8e94f48d

- **cid:** W1-C08
- **claim:** In TurboBias's comparison, CTC-WS gave the best accuracy in greedy decoding, but its word detector needs the full audio file, which limits it to
  non-streaming use.
- **quote:** The CTC-WS approach showed the best accuracy in greedy decoding due to the presence of an additional word detector, which requires access to the
  full audio file. This limitation restricts the use of CTC-WS in streaming mode.
- **tier:** PRIMARY
- **contested:** False

### id: W1-C09#ec0cac6a6b

- **cid:** W1-C09
- **claim:** In GPU-PB greedy decoding, when the unboosted greedy choice is not blank, the non-blank tokens are reweighted with the boosting tree and the output
  is re-selected greedily.
- **quote:** Otherwise, we reweight the rest of the tokens (non-blank tokens for RNN-T, non-blank and not repeated tokens for CTC) using the boosting tree and
  reselect the output greedily from this category.
- **tier:** PRIMARY
- **contested:** False

### id: W1-C11#fba6aa4377

- **cid:** W1-C11
- **claim:** sherpa-onnx hotwords require the modified_beam_search decoding method; the default greedy_search does not support hotwords.
- **quote:** Also, you have to change the decoding method to `modified_beam_search` to use hotwords. The default decoding method `greedy_search` does not
  support hotwords.
- **tier:** PRIMARY
- **contested:** False

### id: W1-C12#97847494c0

- **cid:** W1-C12
- **claim:** sherpa-onnx's Aho-Corasick hotword graph boosts a path on any partial match and cancels the accumulated boost if the path fails to complete a
  hotword.
- **quote:** we will boost the path when any partial sequence is matched, if the path finally fails to full match any hotwords, the boosted score will be
  canceled
- **tier:** PRIMARY
- **contested:** False

### id: W1-C13#3c3922e01e

- **cid:** W1-C13
- **claim:** sherpa-onnx PR #3077 adds a modified beam search decoder for NeMo transducer models, including TDT models like Parakeet, which enables hotwords for
  them.
- **quote:** Adds `OfflineTransducerModifiedBeamSearchNeMoDecoder` class that implements modified beam search decoding for NeMo transducer models (including TDT
  models like Parakeet)
- **tier:** PRIMARY
- **contested:** False

### id: W1-C15#26e5eca286

- **cid:** W1-C15
- **claim:** NeMo's docs say key phrases must be capitalized in advance for models that output capitalization by default, such as parakeet-tdt-0.6b-v2,
  including full capitalization of abbreviations.
- **quote:** for ASR models that support capitalization by default (e.g., Canary or parakeet-tdt-0.6b-v2), you need to capitalize all the key phrases in advance
  (and capitalize the full word for abbreviations).
- **tier:** PRIMARY
- **contested:** False

### id: W1-C16#f325ceadbd

- **cid:** W1-C16
- **claim:** The author of sherpa-onnx PR #3077 reported that tuning hotwords on the NeMo TDT beam search either raised hallucination and WER too much or made
  the hotwords rarely take effect.
- **quote:** Whenever I get it to actually utilize the hotwords to a level that would make them useful, it increases hallucination and WER too much. On the flip
  side, whenever I tune it to be more stable, the hotwords very rarely take hold, making hotwords as a feature fairly useless to begin with.
- **tier:** PRIMARY
- **contested:** True

### id: W1-C17#e0a9dffeaf

- **cid:** W1-C17
- **claim:** A user reported that repeated 'four four two four one' utterances came out as 'four four one', 'four four four' or 'four two four one', while
  standard greedy search was almost always correct.
- **quote:** When I say "four four two four one" over and over I get results like "four four one", "four four four", "four two four one". When I use the
  standard greedy search it is pretty much exactly correct every time.
- **tier:** PRIMARY
- **contested:** True

### id: W1-C18#3fb66ffcc6

- **cid:** W1-C18
- **claim:** In Thorbecke et al., Aho-Corasick keyword biasing alone improved named entities but did not improve overall WER, and degraded it on Earnings21.
- **quote:** Yet, the overall WER does not improve or even degrades, e.g., in the case of Earnings21.
- **tier:** PRIMARY
- **contested:** True

### id: W1-C19#5a8402bd14

- **cid:** W1-C19
- **claim:** Combining keyword biasing with a word n-gram LM in one Aho-Corasick graph improved overall WER relative to keyword biasing alone by 3.8%, 21.6%,
  3.6%, 3.9%, 1% and 2.6% on DefinedAI, Earnings21 and CommonVoice EN, DE, FR, ES.
- **quote:** The overall WER is improved if keyword biasing is combined with n-gram LM: relative improvement w.r.t. keyword biasing alone is by 3.8%, 21.6%,
  3.6%, 3.9%, 1%, and 2.6% for DefinedAI, Earnings21, and CommonVoice EN, DE, FR, and ES respectively.
- **tier:** PRIMARY
- **contested:** False

### id: W1-C20#db3edfe245

- **cid:** W1-C20
- **claim:** On LibriSpeech, the B-WER gain of DB-RNNT shrank progressively as the biasing list grew, and WFST shallow fusion showed the same trend to a much
  lesser extent.
- **quote:** DB-RNNT is also quite sensitive to the size of the biasing list, where the B-WER improvement compared to the baseline B1 gets progressively smaller
  as the biasing list gets larger. WFST shallow fusion exhibits a similar trend but to a much lesser extent.
- **tier:** PRIMARY
- **contested:** False

### id: W1-C21#a1c2b9b839

- **cid:** W1-C21
- **claim:** Prefix-gated shallow-fusion biasing uses context prefixes to raise precision and avoid over-biasing, but does not generalize to open-domain use
  where such prefixes are absent.
- **quote:** to increase precision and avoid overbiasing. While effective for the targeted tasks, this method does not generalize well to open-domain use cases
  where such prefixes are not available.
- **tier:** PRIMARY
- **contested:** False

### id: W1-C22#5ba414d2e0

- **cid:** W1-C22
- **claim:** TurboBias notes that greedy decoding with GPU-PB can degrade the accuracy of words that are not in the context list.
- **quote:** Another feature of greedy decoding with GPU-PB for all ASR models is the potential for recognition accuracy degradation of words not included in
  the context list.
- **tier:** PRIMARY
- **contested:** False

### id: W1-C23#67ade800fb

- **cid:** W1-C23
- **claim:** In TurboBias's list-size robustness test, key-phrase F-score fell from 81.1% to 78.4% and WER rose from 9.86% to 11.42% due to additional false
  accepts, though both stayed better than the no-boosting baseline (44.2% F-score, 12.83% WER).
- **quote:** Recognition accuracy has deteriorated from 81.1% to 78.4% F-score (gradient circles) and from 9.86% to 11.42% WER (purple plot) due to additional
  false accepts, but remains noticeably better than the baseline (44.2% F-score and 12.83% WER).
- **tier:** PRIMARY
- **contested:** False

### id: W1-C24#6e343dda54

- **cid:** W1-C24
- **claim:** For greedy GPU-PB, the authors recommend setting the unknown-token score close to the score of the tree's first transition to limit degradation of
  non-list words.
- **quote:** In this case, we recommend using an unknown score value close to the score of the first transition along the tree
- **tier:** PRIMARY
- **contested:** False

### id: W1-C25#36afbaefdd

- **cid:** W1-C25
- **claim:** In Le et al.'s Assistant evaluation, per-utterance contact-name biasing lists covered 8.1K of 60.6K reference words (13.4% coverage).
- **quote:** contact names, covering 8.1K out of 60.6K total reference words excluding the wakeword (i.e., 13.4% coverage)
- **tier:** PRIMARY
- **contested:** False

### id: W1-C26#d3ad5690cf

- **cid:** W1-C26
- **claim:** On ConEC, biasing with the real-world contexts raised common-word and non-entity WERs, which the authors take as evidence that such contexts are
  noisier.
- **quote:** On the other hand, common words and non-entity words have higher WERs, which indicates such real-world contexts are noisier.
- **tier:** PRIMARY
- **contested:** False

### id: W1-C27#f23a8794dd

- **cid:** W1-C27
- **claim:** In ConEC, PERSON and ORG entity coverage was highest once participant names and affiliations were included; slides and earnings releases alone
  covered only 30% (PERSON) and 56% (ORG).
- **quote:** From Table 1, PERSON and ORG have the highest coverage after including names and affiliation information. Otherwise, the coverage is only 30% and
  56% for PERSON and ORG from the slides and earnings releases.
- **tier:** PRIMARY
- **contested:** False

### id: W1-C28#1f25edeb02

- **cid:** W1-C28
- **claim:** Wispr Flow uses names and context visible on screen, such as email recipients, to recognize proper nouns and preserve their capitalization.
- **quote:** Flow uses names and context visible on screen, such as email recipients, to recognize proper nouns and preserve capitalization.
- **tier:** PRIMARY
- **contested:** False

### id: W1-C29#b1f566a905

- **cid:** W1-C29
- **claim:** Wispr Flow automatically adds corrected words to the personal dictionary only when 'auto-learn words' is on and the user edits the dictated text.
- **quote:** On Mac and Windows, Flow adds corrected words to your personal dictionary automatically only when “auto-learn words” is on and you change the
  dictated text; with the setting off, nothing is learned.
- **tier:** PRIMARY
- **contested:** False

### id: W1-C30#dd445eb7d8

- **cid:** W1-C30
- **claim:** Wispr Flow's auto-learning skips everyday words, very common names, globally famous names and everyday acronyms.
- **quote:** everyday words, very common names such as John, Sarah, or Mike, globally famous names, and everyday acronyms such as PDF, CEO, or ASAP.
- **tier:** PRIMARY
- **contested:** False

### id: W2-C01#d2e9262128

- **cid:** W2-C01
- **claim:** NGPU-LM adds n-gram LM fusion to greedy decoding for transducers, AED and CTC models with less than 7% computational overhead.
- **quote:** Our approach, named NGPU-LM, introduces customizable greedy decoding for all major ASR model types - including transducers, attention
  encoder-decoder models, and CTC - with less than 7% computational overhead.
- **tier:** PRIMARY
- **contested:** False

### id: W2-C02#ac20fc8619

- **cid:** W2-C02
- **claim:** Greedy decoding with NGPU-LM fusion can close more than 50% of the accuracy gap between greedy and beam search in out-of-domain scenarios without
  the beam-search slowdown.
- **quote:** The proposed approach can eliminate more than 50% of the accuracy gap between greedy and beam search for out-of-domain scenarios while avoiding
  significant slowdown caused by beam search.
- **tier:** PRIMARY
- **contested:** False

