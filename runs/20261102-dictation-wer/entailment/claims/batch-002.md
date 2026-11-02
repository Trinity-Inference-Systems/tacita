# Entailment batch batch-002: claims mode, rubric v4
This view has 465 lines and 50 items. The file reader shows at most 300 lines per call: read every line, paging with ranges such as `:301-600`, before writing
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
Write one JSON row per item to verdicts/<JUDGE>/batch-002.jsonl, with the label under the key "verdict": {"id": "<item id>", "verdict": "<label>", "reason":
"<one sentence>"} plus any fields the rubric adds.

## Items

### id: W4-C03#aae1068976

- **cid:** W4-C03
- **claim:** Testing every token with unrestricted masked-LM fill-in would itself introduce new errors, which motivates restricting candidates to confusion
  sets.
- **quote:** Also, even if we are ready to invest the compute, blindly following this approach could introduce new errors.
- **tier:** PRIMARY
- **contested:** False

### id: W4-C04#a3e0b8bd25

- **cid:** W4-C04
- **claim:** Golding and Roth report that WinSpell, a Winnow-based classifier with an unpruned feature set, achieves significantly higher accuracy than the
  Bayesian BaySpell on context-sensitive spelling correction.
- **quote:** When run with a full (unpruned) set of features, WinSpell achieves accuracies significantly higher than BaySpell was able to achieve in either the
  pruned or unpruned condition
- **tier:** PRIMARY
- **contested:** False

### id: W4-C05#5666951fd4

- **cid:** W4-C05
- **claim:** Rescoring hypotheses with RoBERTa pseudo-log-likelihood reduced an end-to-end LibriSpeech model's WER by 30% relative.
- **quote:** By rescoring ASR and NMT hypotheses, RoBERTa reduces an end-to-end LibriSpeech model's WER by 30% relative
- **tier:** PRIMARY
- **contested:** True

### id: W4-C06#801bcbe4a4

- **cid:** W4-C06
- **claim:** MLMs can be finetuned to output sentence scores without masking, so scoring needs only a single inference pass.
- **quote:** One can finetune MLMs to give scores without masking, enabling computation in a single inference pass.
- **tier:** PRIMARY
- **contested:** False

### id: W4-C07#8f9cc7aca8

- **cid:** W4-C07
- **claim:** On a strong Conformer-Transducer evaluated on Switchboard, LLM rescoring of 16-best hypotheses achieved an absolute WER reduction of 0.3 on SWB.
- **quote:** Firstly, we note that LLM rescoring with 16-best hypotheses achieves absolute WER reduction of 0*.*3 for SWB
- **tier:** PRIMARY
- **contested:** False

### id: W4-C08#3d580d23af

- **cid:** W4-C08
- **claim:** On the competitive Conformer-Transducer baseline, GPT-2 rescoring did not improve WER by 0.1 or more for any interpolation weight or model
  configuration.
- **quote:** Results for the GPT-2 models are omitted since they did not improve WER (0*.*1 or more) with any value of *λ* or model configurations.
- **tier:** PRIMARY
- **contested:** False

### id: W4-C09#2db64fdf54

- **cid:** W4-C09
- **claim:** Bidirectional pseudo-log-likelihood scoring requires running the model once per word with that word masked, which can be slow or computationally
  expensive.
- **quote:** However, this comes with the cost of running the model *|W |* times (with each *w<sub>t</sub>* replaced by the [MASK] token), which can be slow or
  computationally expensive.
- **tier:** PRIMARY
- **contested:** False

### id: W4-C10#7ff74a0d8a

- **cid:** W4-C10
- **claim:** In context-augmented BERT/RoBERTa rescoring, the authors conclude that local context of about 20 nearby words has the highest impact.
- **quote:** Therefore, we expect that local context (nearby 20 words) has the highest impact on LLM rescoring.
- **tier:** PRIMARY
- **contested:** False

### id: W4-C11#0187235005

- **cid:** W4-C11
- **claim:** LLM rescoring shows a trade-off: when deletion errors are reduced, insertion errors tend to increase.
- **quote:** First of all, in general we notice a trade-off between deletion and insertion error reduction, i.e. when deletion error is reduced (correct words
  are inserted), insertion error tends to increase (incorrect words are inserted).
- **tier:** PRIMARY
- **contested:** False

### id: W4-C12#334dab3c64

- **cid:** W4-C12
- **claim:** For bidirectional LM rescoring, the LM's knowledge helped most on content words and on removing incorrect rare words, with smaller gains on
  high-frequency words.
- **quote:** Therefore, while LLM also improves on high frequency words, LLM’s knowledge is most helpful for improving ASR on content words and *removing*
  incorrect rare words.
- **tier:** PRIMARY
- **contested:** False

### id: W4-C13#6867e56c0a

- **cid:** W4-C13
- **claim:** In G-SPIN, selecting the correction with an LLM significantly outperformed selecting the highest masked-LM-probability candidate in WER.
- **quote:** the LLM-based method significantly outperforms MLM-based selection in terms of WER and achieves notable improvements in SeMA score, while both
  methods yield comparable BERTScore.
- **tier:** PRIMARY
- **contested:** False

### id: W4-C14#690d2b0c47

- **cid:** W4-C14
- **claim:** G-SPIN's evaluation data were built by injecting environmental and ambient noise into clean audio.
- **quote:** To create parallel noisy–clean pairs, we systematically injected pure environmental and ambient noise samples into the clean audio.
- **tier:** PRIMARY
- **contested:** True

### id: W4-C15#f8f32cf799

- **cid:** W4-C15
- **claim:** Phonetic search plus discriminative rescoring improved WER by 4.4% to 7.6% relative on popular-movie-title voice search benchmarks over competitive
  baselines.
- **quote:** We find that our approach improves word error rate between 4.4 and 7.6% relative on benchmarks of popular movie titles over a series of compet-
  itive baselines.
- **tier:** PRIMARY
- **contested:** False

### id: W4-C16#d44e44a565

- **cid:** W4-C16
- **claim:** On a manually tested subset of 500 English call-survey transcripts, a trigram plus word-embedding plus phonetic-encoding resolver fixed 60.3% of
  the targeted substitution errors.
- **quote:** We manually tested the app on a subset of 500 surveys for which we had verification data. Among these transcripts, the algorithm successfully
  resolved 60.3% of the errors of interest (95% CI [.469, .738]).
- **tier:** PRIMARY
- **contested:** False

### id: W4-C17#0120aab9f3

- **cid:** W4-C17
- **claim:** The call-transcript resolver did not detect errors itself; the user had to enter the context words and the suspected word.
- **quote:** The user inputs the previous two words, the candidate word, and the following word.
- **tier:** PRIMARY
- **contested:** False

### id: W4-C18#f7c1f2d8fa

- **cid:** W4-C18
- **claim:** MobileBERT reaches a GLUE score of 77.7, 0.6 below BERT-base, with 62 ms latency on a Pixel 4 phone.
- **quote:** On the natural language inference tasks of GLUE, MobileBERT achieves a GLUEscore o 77.7 (0.6 lower than BERT_BASE), and 62 ms latency on a Pixel 4
  phone.
- **tier:** PRIMARY
- **contested:** False

### id: W4-C19#e61afdaf43

- **cid:** W4-C19
- **claim:** In one 2026 CPU benchmark, TinyBERT-4L had 14.3M parameters, a 55 MB size and 18 ms CPU latency.
- **quote:** At 14.3M parameters, 55 MB, and 18 ms CPU latency, TinyBERT-4L achieves 87.8% F1 on C-MAPSS
- **tier:** PRIMARY
- **contested:** False

### id: W4-C20#806becee29

- **cid:** W4-C20
- **claim:** Dynamic INT8 quantization shrank TinyBERT-4L from 55 MB to 41 MB with negligible latency change.
- **quote:** TinyBERT-4L + INT8 achieves 86.9% F1 at 41 MB (25% size reduction from 55 MB) with negligible latency change.
- **tier:** PRIMARY
- **contested:** False

### id: W4-C21#891f892bd5

- **cid:** W4-C21
- **claim:** Dynamic INT8 quantization reduced DistilBERT from 255 MB to 132 MB with a 1.8% F1 loss.
- **quote:** DistilBERT + INT8 reduces from 255 MB to 132 MB (48% reduction) with 1.8% F1 loss.
- **tier:** PRIMARY
- **contested:** False

### id: W4-C22#4b17827927

- **cid:** W4-C22
- **claim:** The benchmark measured single-sample CPU latency averaged over 50-100 runs with warmup on a Colab CPU, not on dedicated hardware.
- **quote:** CPU inference latency (single-sample, averaged over 50–100 runs with warmup), measured on both T4 GPU and Colab CPU.
- **tier:** PRIMARY
- **contested:** False

### id: W4-C23#83de801fd3

- **cid:** W4-C23
- **claim:** ELECTRA's discriminator is pretrained to predict, for every input token, whether it was replaced by a plausible generator sample.
- **quote:** we train a discriminative model that predicts whether each token in the corrupted input was replaced by a generator sample or not.
- **tier:** PRIMARY
- **contested:** False

### id: W4-C25#e4516c480a

- **cid:** W4-C25
- **claim:** Phone confusion probabilities for the phonetic search were learned by aligning ASR phonetic hypotheses with ground-truth transcriptions and
  counting confusions.
- **quote:** are learned by aligning phonetic hypothesis and ground-truth transcriptions and estimating the confusion probabilities directly from the alignment
- **tier:** PRIMARY
- **contested:** False

### id: W4-C26#0b9d1fadb8

- **cid:** W4-C26
- **claim:** The CMU AI Repository hosts a list of General American English homophones based on Townsend's 1975 Handbook of Homophones.
- **quote:** This list is based on the book "Handbook of Homophones" by William Cameron Townsend, 1975.
- **tier:** PRIMARY
- **contested:** False

### id: W4-C27#d6f6aa2e21

- **cid:** W4-C27
- **claim:** CMUdict may be used for any research or commercial purpose without restriction.
- **quote:** Use of this dictionary for any research or commercial purpose is completely unrestricted.
- **tier:** PRIMARY
- **contested:** False

### id: W4-C28#71ade58d23

- **cid:** W4-C28
- **claim:** Because fill-mask cannot return probabilities for words outside the model vocabulary, confusion sets with any out-of-vocabulary member were
  discarded.
- **quote:** As a limitation of the fill-mask task is that it cannot directly return probabilities for words that are not in the model vocabulary, we discard
  confusion sets where at least one element of the set is out-of-vocabulary.
- **tier:** PRIMARY
- **contested:** False

### id: W4-C29#0020945193

- **cid:** W4-C29
- **claim:** The masked-LM confusion-set method covers only single-word errors and excludes multi-word sets such as {a life, alive} and apostrophe sets such as
  {its, it’s}.
- **quote:** Another limitation is that we only cover single word errors excluding confusion sets with multi-word tokens, like {a life, alive}, or with
  apostrophes, like {its, it’s}.
- **tier:** PRIMARY
- **contested:** False

### id: W4-C30#3f67d3b378

- **cid:** W4-C30
- **claim:** Raising the magnitude threshold to 100 almost entirely eliminated false alarms while missing about 8% of real-word errors.
- **quote:** The chart also shows that e.g. with a value of 100, we could almost entirely eliminate false alarms and only miss about 8% of RWSEs.
- **tier:** PRIMARY
- **contested:** False

### id: W4-C31#afd840d56e

- **cid:** W4-C31
- **claim:** On learner text (EDUCATIONAL), the detector's false-alarm rate was about 100 times higher than on news, rising from .001 to .107.
- **quote:** Also on the EDUCATIONAL dataset, the false-alarm rate increases about 100-fold compared to the NEWS dataset (from .001 to .107).
- **tier:** PRIMARY
- **contested:** False

### id: W4-C32#deeab35ac3

- **cid:** W4-C32
- **claim:** On naturally occurring real-word errors mined from Wikipedia, both false alarms and misses were an order of magnitude higher than on the news data.
- **quote:** False alarms and misses increase by one order of magnitude on the datasets of documented RWSEs from WIKIpedia.
- **tier:** PRIMARY
- **contested:** False

### id: W5-C01#64574f4f29

- **cid:** W5-C01
- **claim:** In HyPoradise's fine-tuning setting, H2T-LoRA reduced relative WER by 77.1% on ATIS and 55.1% on WSJ.
- **quote:** we observe that 1) correction techniques achieve significant performance gain in specific scenarios, where H2T-*LoRA* respectively reduces 77.1%
  and 55.1% relative WER on ATIS and WSJ.
- **tier:** PRIMARY
- **contested:** True

### id: W5-C02#2d1986a8ab

- **cid:** W5-C02
- **claim:** HyPoradise's best LoRA-tuned corrector was LLaMA-13B.
- **quote:** We select LLaMA-13B for LoRA adaptation in H2T-*LoRA* method as one best setup under ablations.
- **tier:** PRIMARY
- **contested:** False

### id: W5-C03#3e070ee5cf

- **cid:** W5-C03
- **claim:** HyPoradise's fully fine-tuned H2T-ft correctors failed to improve WER on CORAAL and SwitchBoard.
- **quote:** H2T-*ft* results on CORAAL (long-form speech) and SwitchBoard (large variance in length) both fail to enhance ASR performance.
- **tier:** PRIMARY
- **contested:** False

### id: W5-C04#bf1a55542c

- **cid:** W5-C04
- **claim:** HyPoradise reports little room for correction on LibriSpeech when the baseline WER is already low (1.8% with WavLM).
- **quote:** On LibriSpeech, when the WER is low (1.8% by WavLM), there is less room to correct recognition errors with proposed framework.
- **tier:** PRIMARY
- **contested:** False

### id: W5-C05#4c78b3eaa7

- **cid:** W5-C05
- **claim:** For a Conformer-Transducer, a T5 corrector fed only the 1-best hypothesis did not improve WER, while 5-best and 10-best inputs gave 6.0% and 7.7%
  relative gains on the test-other set.
- **quote:** Training an EC model using the 1-best hypotheses from the Transducer ASR, as described in Section II, did not improve performance, highlighting the
  challenge of surpassing a strong baseline with limited input information. However, using 5-best and 10-best lists as model input, the T5 EC model can achieve
  relative performance gains of 6.0% and 7.7% on the test other set, respectively.
- **tier:** PRIMARY
- **contested:** False

### id: W5-C06#236a0a06f5

- **cid:** W5-C06
- **claim:** Zero-shot GPT-4 N-best correction averaged 25.2% relative WER reduction on Transducer outputs but only 2.6% on Whisper outputs across the same
  three test sets.
- **quote:** Specifically, GPT-4 achieves an average WERR of 25.2% on the three test sets for Transducer outputs, while only an average of 2.6% WERR is achieved
  on the three sets for Whisper outputs.
- **tier:** PRIMARY
- **contested:** False

### id: W5-C07#5a4d27559f

- **cid:** W5-C07
- **claim:** Whisper N-best lists often differ only in formatting, which limits the diversity that N-best correction needs.
- **quote:** As a result, multiple hypotheses in an N-best list often differ only in format rather than content. This limits the diversity of the N-best list
  which is crucial for our proposed methods to work well.
- **tier:** PRIMARY
- **contested:** False

### id: W5-C08#23aaa9d00a

- **cid:** W5-C08
- **claim:** Zero-shot GPT-4 correction gains shrink as the Whisper model gets stronger: 7.5% to 17.6% relative WER reduction for models below large-v2, with
  large-v2 as the exception.
- **quote:** Specifically, error correction yields higher WERR with smaller Whisper models. Except for Whisper large-v2, our method achieves a WERR ranging from
  7.5% to 17.6%, demonstrating the effectiveness of zero-shot error correction.
- **tier:** PRIMARY
- **contested:** False

### id: W5-C09#8af7483115

- **cid:** W5-C09
- **claim:** ChatGPT-based correction can lower accuracy when given only the top-1 ASR hypothesis.
- **quote:** When only the top one ASR hypothesis is used as input, ChatGPT-based error correction may experience a degradation in performance.
- **tier:** PRIMARY
- **contested:** False

### id: W5-C10#3f164fd54f

- **cid:** W5-C10
- **claim:** Unconstrained GPT-3.5 correction increased deletion errors because some outputs were truncated to the first few words.
- **quote:** GPT-3.5 with unconstrained decoding shows improvement, however, further analysis reveals an increase in deletion errors on the test sets. This is
  due to the fact that some sentences are truncated in the ChatGPT output, displaying only the initial few words instead of complete sentences.
- **tier:** PRIMARY
- **contested:** False

### id: W5-C11#bdcdf49c89

- **cid:** W5-C11
- **claim:** Ma et al.'s Transducer fit its training set so well that its own decodes were unusable for training a corrector, so they generated errorful
  transcripts with data augmentation.
- **quote:** The Transducer model fit the ASR training set so well that it achieved an extremely low WER, making the development of an ASR error correction
  model impractical. To address this, we employed data augmentation methods to generate erroneous transcriptions for training the correction model.
- **tier:** PRIMARY
- **contested:** False

### id: W5-C12#3d3c1789d3

- **cid:** W5-C12
- **claim:** In Gu et al.'s LibriSpeech comparison, every prompted generic LLM made the baseline ASR worse; the best, Llama-70B zero-shot, reached 8.8%/13.0%
  WER.
- **quote:** All LLMs degrade the baseline ASR, even the best result—Llama-70B zero-shot (8.8%/13.0%)
- **tier:** PRIMARY
- **contested:** True

### id: W5-C13#8b97b7fdb4

- **cid:** W5-C13
- **claim:** Prompted LLM correctors had 3-12% hallucinated words, whereas the specialized ECLM had none.
- **quote:** More critically, all LLMs exhibit high hallucination rates (3–12%), whereas our ECLM produces zero hallucinations.
- **tier:** PRIMARY
- **contested:** False

### id: W5-C14#107b875048

- **cid:** W5-C14
- **claim:** An ECLM correcting Parakeet outputs cut relative WER by 24% on CHiME-6, 13% on CallHome and 7% on Switchboard.
- **quote:** On conversational and noisy datasets (CHiME-6, CallHome, Switchboard), where Parakeet produces frequent errors due to overlapping speech,
  disfluencies, and background noise, the ECLM provides substantial improvements: 24% relative reduction on CHiME-6, 13% on CallHome, and 7% on Switchboard.
- **tier:** PRIMARY
- **contested:** False

### id: W5-C15#508a407c09

- **cid:** W5-C15
- **claim:** On prepared, low-WER speech (LibriSpeech, TED-LIUM, VoxPopuli) the ECLM left Parakeet's WER unchanged.
- **quote:** On prepared speech datasets (LibriSpeech, TED-LIUM, VoxPopuli), where Parakeet already performs well, the ECLM preserves performance without
  degradation.
- **tier:** PRIMARY
- **contested:** False

### id: W5-C16#346ba89c9e

- **cid:** W5-C16
- **claim:** ECLM WER fell steadily as model size grew from 69M to 1B parameters, under both greedy and correction-first decoding.
- **quote:** WER decreases consistently as model size increases from 69M to 1B for both greedy and correction-first decoding
- **tier:** PRIMARY
- **contested:** False

### id: W5-C17#e03a8d7726

- **cid:** W5-C17
- **claim:** Gu et al. report their ECLM's latency as 44 ms.
- **quote:** Our ECLM runs at 44 ms
- **tier:** PRIMARY
- **contested:** False

### id: W5-C18#2fa5971baa

- **cid:** W5-C18
- **claim:** Matching the diversity and structure of real ASR errors mattered more for training ECLMs than the perceptual quality of the synthetic speech.
- **quote:** Through systematic ablations, we find that the effectiveness of ECLMs depends less on the perceptual quality of synthetic speech and more on
  matching the diversity and structure of realistic ASR error distributions.
- **tier:** PRIMARY
- **contested:** False

### id: W5-C19#a64f4fba23

- **cid:** W5-C19
- **claim:** On AISHELL-1 and an internal industrial dataset, the non-autoregressive FastCorrect ran inference 6-9 times faster than an autoregressive corrector
  with the same accuracy (8-14% WER reduction).
- **quote:** Experiments on the public AISHELL-1 dataset and an internal industrial-scale ASR dataset show the effectiveness of FastCorrect for ASR error
  correction: 1) it speeds up the inference by 6-9 times and maintains the accuracy (8-14% WER reduction) compared with the autoregressive correction model
- **tier:** PRIMARY
- **contested:** False

### id: W5-C20#41f1b4d4ee

- **cid:** W5-C20
- **claim:** FastCorrect 2, which takes multiple ASR candidates, lowered WER by a further 3.2% (in-house) and 2.6% (AISHELL-1) relative to the single-candidate
  corrector.
- **quote:** Experiments on our inhouse dataset and AISHELL-1 show that FastCorrect 2 can further reduce the WER over the previous correction model with single
  candidate by 3.2% and 2.6%, demonstrating the effectiveness of leveraging multiple candidates in ASR error correction.
- **tier:** PRIMARY
- **contested:** False

### id: W5-C21#23df064e3c

- **cid:** W5-C21
- **claim:** SoftCorrect reduced CER by 26.1% on AISHELL-1 and 9.4% on Aidatatang while keeping parallel (non-autoregressive) generation speed.
- **quote:** Experiments on AISHELL-1 and Aidatatang datasets show that SoftCorrect achieves 26.1% and 9.4% CER reduction respectively, outperforming previous
  works by a large margin, while still enjoying fast speed of parallel generation.
- **tier:** PRIMARY
- **contested:** False

