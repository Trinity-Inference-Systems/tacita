# Entailment batch batch-004: claims mode, rubric v4
This view has 439 lines and 46 items. The file reader shows at most 300 lines per call: read every line, paging with ranges such as `:301-600`, before writing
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
Write one JSON row per item to verdicts/<JUDGE>/batch-004.jsonl, with the label under the key "verdict": {"id": "<item id>", "verdict": "<label>", "reason":
"<one sentence>"} plus any fields the rubric adds.

## Items

### id: W7-C14#425ee6738c

- **cid:** W7-C14
- **claim:** In the tamka benchmark, Granite Speech 2B with keywords often dropped punctuation and capitals entirely.
- **quote:** Granite is the most accurate but impractical at 4.8 GB (13 GB at peak on long clips). With keywords, it often drops punctuation and capitals
  entirely.
- **tier:** PRIMARY
- **contested:** False

### id: W7-C15#94d51adb54

- **cid:** W7-C15
- **claim:** Tamka's 'formatting errors' metric is WER counting punctuation and capitals, scored only on FLEURS and Earnings-22 because their references are
  punctuated.
- **quote:** Formatting errors is the same measure counting punctuation and capitals. It is scored only on FLEURS and Earnings-22, whose references are
  punctuated.
- **tier:** PRIMARY
- **contested:** False

### id: W7-C16#d953e885bc

- **cid:** W7-C16
- **claim:** The Open ASR Leaderboard's normalization pipeline converts number words to digits, standardizes spelling and removes filler words before computing
  WER.
- **quote:** The pipeline includes number normalization (*e.g.*, “zero” to “0”), spelling standardization, and the removal of filler words.
- **tier:** PRIMARY
- **contested:** False

### id: W7-C17#1ff0f6441b

- **cid:** W7-C17
- **claim:** Whisper's EnglishTextNormalizer deletes the tokens hmm, mm, mhm, mmm, uh and um before scoring.
- **quote:** self.ignore_patterns = r"\b(hmm|mm|mhm|mmm|uh|um)\b"
- **tier:** PRIMARY
- **contested:** False

### id: W7-C18#a2205ce1ab

- **cid:** W7-C18
- **claim:** Whisper's English number normalizer converts spelled-out numbers into Arabic numerals.
- **quote:** Convert any spelled-out numbers into arabic numbers, while handling:
- **tier:** PRIMARY
- **contested:** False

### id: W7-C19#5eec7a72d5

- **cid:** W7-C19
- **claim:** Applying Whisper's normalization lowered measured English WER by 5.1 points absolute (Finnish 3.2), while Indic languages showed suspicious
  reductions of 21.9 to 152.2 points.
- **quote:** While the application of Whisper’s normalization results in modest WER improvements for English and Finnish, with an absolute reduction of 5.1% and
  3.2% respectively, Indic languages experience suspicious absolute WER reductions: 21.9% for Hindi, 41.5% for Tamil, and a substantial 152.2% for Malayalam.
- **tier:** PRIMARY
- **contested:** False

### id: W7-C20#e60a7bae2b

- **cid:** W7-C20
- **claim:** Scoring against multiple references transcribed in opposing styles suggests existing WER reports significantly over-estimate contentful errors of
  state-of-the-art ASR.
- **quote:** As a result, we find that existing WER reports are likely significantly over-estimating the number of contentful errors made by state-of-the-art
  ASR systems.
- **tier:** PRIMARY
- **contested:** False

### id: W7-C21#c21be1b998

- **cid:** W7-C21
- **claim:** Earnings-21 found ASR accuracy poor for certain named-entity categories, a significant impediment to transcript comprehension.
- **quote:** Our analysis finds that ASR accuracy for certain NER categories is poor, presenting a significant impediment to transcript comprehension and usage.
- **tier:** PRIMARY
- **contested:** False

### id: W7-C22#ee2a642e0e

- **cid:** W7-C22
- **claim:** For the Open ASR Leaderboard's normalized transcriptions, punctuation, casing and disfluencies (fillers, repetitions, repairs) are removed.
- **quote:** For normalized transcriptions, punctuation and casing is removed, as well as disfluencies such as fillers (*e.g.*, “ah”, “uh”, “um”), repetitions,
  and repairs.
- **tier:** PRIMARY
- **contested:** False

### id: W7-C23#a659053c5d

- **cid:** W7-C23
- **claim:** The Open ASR Leaderboard authors suggest separating tasks by whether disfluencies are modeled or verbatim transcription is required, because models
  differ in disfluency handling.
- **quote:** Additionally, because models vary in how they handle disfluencies, it may be valuable to differentiate tasks based on whether disfluencies are
  explicitly modeled or whether verbatim transcription is required.
- **tier:** PRIMARY
- **contested:** False

### id: W7-C24#564d087098

- **cid:** W7-C24
- **claim:** End-to-end ASR trained to output fluent transcripts learns to drop disfluencies but performs slightly worse than an ASR plus specialized
  disfluency-detector pipeline.
- **quote:** We show that end-to-end models do learn to directly generate fluent transcripts; however, their performance is slightly worse than a baseline
  pipeline approach consisting of an ASR system and a specialized disfluency detection model.
- **tier:** PRIMARY
- **contested:** False

### id: W7-C25#b48f2cfb7f

- **cid:** W7-C25
- **claim:** Applying an off-the-shelf disfluency detector to baseline ASR output significantly increased the error rate on fluent words (FER).
- **quote:** However, when we apply the “off-the-shelf” disfluency detection model on the output of the baseline ASR models, FER significantly increases
- **tier:** PRIMARY
- **contested:** False

### id: W7-C26#96746c7d5f

- **cid:** W7-C26
- **claim:** In the pipeline system, ASR errors usually caused disfluency detection errors.
- **quote:** ASR errors usually lead to disfluency detection errors in the pipeline model (see #1-3).
- **tier:** PRIMARY
- **contested:** False

### id: W7-C27#1705215303

- **cid:** W7-C27
- **claim:** ITN errors can be catastrophic when they change meaning, e.g. 'one hundred and twenty three dollars' becoming $23.
- **quote:** Further, some errors can be catastrophic if they alter the semantics of the input, e.g. *“one hundred and twenty three dollars” ! $23*, see [5].
- **tier:** PRIMARY
- **contested:** False

### id: W7-C28#4f7636557b

- **cid:** W7-C28
- **claim:** Tamka runs a cleanup step after Parakeet that removes fillers and collapses immediate repeats, then applies spoken-command rules.
- **quote:** Tamka runs a cleanup step after Parakeet that removes fillers and collapses immediate repeats, followed by its spoken-command rules.
- **tier:** PRIMARY
- **contested:** True

### id: W7-C29#dff1309af3

- **cid:** W7-C29
- **claim:** Parakeet transcribes verbatim: it keeps 'uh', 'um' and repeats, sometimes spells numbers out, and once invented a currency sign.
- **quote:** Parakeet writes verbatim. It keeps "uh", "um" and repeats ("at the at the"), sometimes spells numbers out ("seventy percent to one point one
  seven"), and once invented a currency sign.
- **tier:** PRIMARY
- **contested:** False

### id: W7-C30#ca09f6df77

- **cid:** W7-C30
- **claim:** FluidAudio's number formatter fixed money and dates but also produced wrong output such as '1 of the things', '1.17 1000000000', and dropped an
  'and'.
- **quote:** It fixed money and dates ("$1,250.", "January 5, 2025") but also wrote "1 of the things", turned "1.17 billion" into "1.17 1000000000", and dropped
  the "and" from "one question and two ideas".
- **tier:** PRIMARY
- **contested:** False

### id: W8-C01#0dd220bb75

- **cid:** W8-C01
- **claim:** Iwamoto et al. state that most single-channel speech enhancement approaches only slightly improve or even degrade ASR performance.
- **quote:** Most single-channel SE approaches tend to only slightly improve or even degrade ASR performance
- **tier:** PRIMARY
- **contested:** False

### id: W8-C02#f2408659ce

- **cid:** W8-C02
- **claim:** In Iwamoto et al.'s error decomposition, the artifact component of enhancement error (not residual noise) is the main cause of ASR degradation, and
  mitigating it can greatly improve ASR.
- **quote:** We experimentally identify the artifact component as the main cause of performance degradation, and we find that mitigating the artifact can
  greatly improve ASR performance.
- **tier:** PRIMARY
- **contested:** False

### id: W8-C03#91eadf8cc1

- **cid:** W8-C03
- **claim:** In Iwamoto et al.'s experiment, the unmodified enhanced signals did not improve ASR performance even compared to the unprocessed observed signals.
- **quote:** From the figure, we confirm that the original enhanced signals do not improve the ASR performance even compared to the observed signals.
- **tier:** PRIMARY
- **contested:** False

### id: W8-C04#e85f0ba94c

- **cid:** W8-C04
- **claim:** Adding a scaled copy of the unprocessed observation back to the enhanced signal (observation adding) gave about 20% relative WER improvement on
  CHiME-3 real recordings for mixing weights 0.3 to 0.8.
- **quote:** it could provide about 20 % relative WER improvement for scaling ... in the range of [0.3, 0.8] on the popular CHiME-3 real-recording test set.
- **tier:** PRIMARY
- **contested:** False

### id: W8-C05#41503c9fda

- **cid:** W8-C05
- **claim:** Chondhekar et al. found unenhanced noisy audio had lower semWER than enhanced audio in all 40 tested model-by-condition configurations, with
  absolute semWER increases from 1.1% to 46.6%.
- **quote:** Original noisy audio achieves lower semWER than enhanced audio in all 40 tested configurations ... with degradations ranging from 1.1% to 46.6%
  absolute semWER increase.
- **tier:** PRIMARY
- **contested:** True

### id: W8-C06#8b3d1efeb4

- **cid:** W8-C06
- **claim:** Under Gaussian noise at amplitude 0.017, Parakeet's semWER rose from 15.58% to 27.48% and Whisper's from 16.19% to 51.11% when the noisy audio was
  enhanced.
- **quote:** Gaussian Noise: ... At amplitude 0.017, Whisper’s semWER increases from 16.19% to 51.11% ... Parakeet also experiences a significant rise from
  15.58% to 27.48%.
- **tier:** PRIMARY
- **contested:** False

### id: W8-C07#c957cedc7a

- **cid:** W8-C07
- **claim:** For transient short-noise bursts at 10 dB SNR, enhancement raised Parakeet's semWER from 10.05% to 13.29% (Whisper 8.0% to 17.68%).
- **quote:** Short Noise: ... At SNR 10dB, Whisper’s semWER increases from 8.0% to 17.68%. Parakeet: 10.05% to 13.29%.
- **tier:** PRIMARY
- **contested:** False

### id: W8-C08#55bba78455

- **cid:** W8-C08
- **claim:** Chondhekar et al. note that desktop audio is captured through an OS-managed pipeline that often applies noise suppression or echo cancellation by
  default.
- **quote:** The audio is captured through an operating system (OS) managed audio pipeline, which often applies signal processing such as noise suppression or
  echo cancellation by default.
- **tier:** PRIMARY
- **contested:** False

### id: W8-C09#db670ed3da

- **cid:** W8-C09
- **claim:** Braun and Gamper state that speech distortion and artifacts introduced by deep-learning noise suppression often significantly degrade ASR rates.
- **quote:** Furthermore, the introduced speech distortion and artifacts greatly harm speech quality and intelligibility, and often significantly degrade
  automatic speech recognition (ASR) rates.
- **tier:** PRIMARY
- **contested:** False

### id: W8-C10#c00aa112ba

- **cid:** W8-C10
- **claim:** Braun and Gamper report that enhancement quality scales with model size and small models often cannot reach sufficient quality.
- **quote:** However, the speech quality scales directly with the model size, and small models are often still unable to achieve sufficient quality.
- **tier:** PRIMARY
- **contested:** False

### id: W8-C11#0320f13c49

- **cid:** W8-C11
- **claim:** In Sapeha et al.'s pipeline study, denoising tended to help wav2vec2 under noise but was neutral to slightly adverse for faster-whisper, and VAD
  effects were negligible on GTA but detectable on AMI.
- **quote:** denoising tended to benefit wav2vec2 under noisy conditions while being neutral to slightly adverse for faster-whisper, and VAD effects were
  dataset-dependent (negligible on GTA, but statistically detectable on AMI).
- **tier:** PRIMARY
- **contested:** False

### id: W8-C12#97002016f9

- **cid:** W8-C12
- **claim:** Sapeha et al. conclude that for faster-whisper DeepFilterNet and VAD do not yield consistent WER gains and may increase runtime, so unnecessary
  preprocessing should be avoided.
- **quote:** As a practical guideline, the best accuracy-first configuration is obtained by selecting faster-whisper and avoiding unnecessary preprocessing
  stages: DeepFilterNet and VAD do not yield consistent WER gains for faster-whisper and may increase runtime.
- **tier:** PRIMARY
- **contested:** False

### id: W8-C13#4d33d240cd

- **cid:** W8-C13
- **claim:** In Sapeha et al.'s study, noise suppression primarily benefited wav2vec2, especially at low SNR, while its effect on faster-whisper was small.
- **quote:** As on AMI, NS primarily benefits wav2vec2 (especially at low SNR), while its effect on faster-whisper is small.
- **tier:** PRIMARY
- **contested:** True

### id: W8-C14#8748d5f41e

- **cid:** W8-C14
- **claim:** With FRCRN on VoiceBank+DEMAND, Whisper's WER was best under weak mask-magnitude correction (6.44 to 5.57 at alpha .25) and returned to 6.46 at
  full correction, while wav2vec2 improved from 17.13 to 10.20 near full correction.
- **quote:** On VoiceBank+DEMAND with FRCRN, wav2vec2.0 improves from 17.13 to 10.20 WER near full magnitude correction ($\alpha=.85$), while Whisper reaches
  its best WER under much weaker correction, improving from 6.44 to 5.57 at $\alpha=.25$ and returning to 6.46 at full magnitude.
- **tier:** PRIMARY
- **contested:** True

### id: W8-C15#2485507fe7

- **cid:** W8-C15
- **claim:** In Katkov et al.'s noise benchmark, large models (Fast-Conformer, Conformer-Transducer, Whisper-Large-v3) stay below 25% WER down to 10 dB SNR,
  around 30-35% at 0 dB, with a marked cliff only below -10 dB.
- **quote:** All large-capacity models—Fast-Conformer, Conformer-Transducer, and Whisper-Large-v3—stay below 25 % WER down to 10 dB and hover around 30–35 %
  even at 0 dB. A marked quality cliff appears only after the SNR drops past –10 dB
- **tier:** PRIMARY
- **contested:** False

### id: W8-C16#60a15dbc96

- **cid:** W8-C16
- **claim:** In extreme noise, Conformer-based models tended to fail through empty or near-empty outputs, while Whisper Base produced long repetitive
  hallucinated hypotheses.
- **quote:** In extreme noise regimes, Whisper Base frequently entered hallucination-dominated failure modes, producing excessively long and repetitive
  hypotheses, whereas Conformer-based models tended to fail more consistently through empty or near-empty outputs.
- **tier:** PRIMARY
- **contested:** False

### id: W8-C17#5747fc18d5

- **cid:** W8-C17
- **claim:** Clipped-signal restoration yielded over 4% relative WER reduction on utterances with more than 0.5% clipped samples.
- **quote:** The effects of these methods on the accuracy of speech recognition are studied, and it is shown that over 4% relative word error rate reduction can
  be achieved on speech utterances with more than 0.5% clipped samples.
- **tier:** PRIMARY
- **contested:** False

### id: W8-C18#a688fd4d02

- **cid:** W8-C18
- **claim:** Clipping cannot be perfectly restored, so avoiding it at capture is preferable to repairing it.
- **quote:** Clipping distorts the signal in a way that cannot be perfectly restored. ... It is therefore preferable to avoid clipping in the first place.
- **tier:** PRIMARY
- **contested:** False

### id: W8-C19#66ffbae566

- **cid:** W8-C19
- **claim:** A forum user reports that quiet far-field audio (about ±0.05 amplitude) gave subpar ASR and that peak normalisation before the model's processor
  fixed it.
- **quote:** when the audio is quiet (+-0.05 amplitude), I find the ASR performance subpar. ... Doing the peak normalisation before the processor seems to fix
  the ASR issue, and I get numbers that I'd expect from the dataset.
- **tier:** PRIMARY
- **contested:** False

### id: W8-C20#e0d144456f

- **cid:** W8-C20
- **claim:** IBM states it uses AGC in its Watson STT models but its open granite-speech model only scales samples to [-1, 1].
- **quote:** The only normalization that we perform is ensuring that the wav samples are in [-1, 1] which is done by torchaudio.load with the normalize flag set
  to True which may be insufficient in your case. We are using AGC for our Watson STT models but not for this particular model which is something we may revisit
  in the future.
- **tier:** PRIMARY
- **contested:** False

### id: W8-C21#33237608ff

- **cid:** W8-C21
- **claim:** NVIDIA's NeMo describes buffered inference as the primary transcription mode when the audio segment is longer than 20-30 seconds.
- **quote:** Buffered inference is the primary form of audio transcription when the audio segment is longer than 20-30 seconds.
- **tier:** PRIMARY
- **contested:** False

### id: W8-C22#35de4752cb

- **cid:** W8-C22
- **claim:** NeMo's buffered inference uses large chunks of 5-10 seconds plus an extra buffer for context.
- **quote:** Buffered inference will use large chunk sizes (5-10 seconds) + some additional buffer for context.
- **tier:** PRIMARY
- **contested:** False

### id: W8-C23#d83c7d4b8b

- **cid:** W8-C23
- **claim:** NeMo's buffered RNNT script defaults to the 'tdt' merge algorithm for TDT models and 'middle' for RNNT models.
- **quote:** if None, we use 'middle' for rnnt and 'tdt' for tdt.
- **tier:** PRIMARY
- **contested:** False

### id: W8-C24#43b0cf6514

- **cid:** W8-C24
- **claim:** WhisperX reports that pre-segmenting audio with VAD Cut & Merge improves long-form transcription quality and enables a twelve-fold speedup via
  batched inference.
- **quote:** Additionally, we show that pre-segmenting audio with our proposed VAD Cut & Merge strategy improves transcription quality and enables a twelve-fold
  transcription speedup via batched inference.
- **tier:** PRIMARY
- **contested:** False

### id: W8-C25#c3e3d177b7

- **cid:** W8-C25
- **claim:** In Sapeha et al.'s study, VAD choice had a comparatively minor influence on WER, with curves for different VAD variants largely overlapping within
  each ASR and noise-suppression group.
- **quote:** VAD has a comparatively minor influence on WER, as curves for different VAD variants largely overlap within each ASR/NS group.
- **tier:** PRIMARY
- **contested:** False

### id: W8-C26#9dd5841e60

- **cid:** W8-C26
- **claim:** In Tran et al.'s study, variation across ASR engines was substantially larger than variation introduced by recording devices, though device choice
  had a statistically detectable effect on WER.
- **quote:** Variation across ASR engines was substantially larger than variation introduced by recording devices, although device choice had a statistically
  detectable effect across WER, clinical concept recall, and sentence-level semantic similarity.
- **tier:** PRIMARY
- **contested:** False

### id: W8-C27#a623c0b176

- **cid:** W8-C27
- **claim:** In Tran et al.'s device study, the professional-quality desktop microphone consistently produced the lowest WER.
- **quote:** With our device selection and evaluation dataset, the professional quality desktop microphone consistently produced the lowest WER.
- **tier:** PRIMARY
- **contested:** False

### id: W8-C28#5de2c884a6

- **cid:** W8-C28
- **claim:** One encounter recorded through the laptop microphone had unusually high WER (56%) across all ASR engines.
- **quote:** Inspection of WER distributions identified one encounter with unusually high WER across all ASR engines with the he laptop microphone (WER 56%).
- **tier:** PRIMARY
- **contested:** False

### id: W8-C29#714246bf66

- **cid:** W8-C29
- **claim:** For a multi-channel acoustic model, Opus compression at 16 kbps degraded WER by 12.6% relative to uncompressed audio.
- **quote:** we present our study on multi-channel acoustic modeling using OPUS compression with different bitrates ... the WER degrades by 12.6% relative with
  16kpbs as compared to uncompressed audio.
- **tier:** PRIMARY
- **contested:** False

