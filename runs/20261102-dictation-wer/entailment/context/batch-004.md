# Entailment batch batch-004: context mode, rubric v4
This view has 406 lines and 12 items. The file reader shows at most 300 lines per call: read every line, paging with ranges such as `:301-600`, before writing
verdicts.


## Rubric

CONTEXT MODE. Independent judges found that this CLAIM asserts more than its QUOTE. WINDOW is the source text around the quote, normalized (lowercased, markup
removed). Decide:
- in_window: every element of the claim is stated in WINDOW. Give new_quote: ONE contiguous span copied character for character from WINDOW, at most 400
characters, that supports the whole claim. If no single span of <= 400 characters covers everything, choose the span that covers the most important part and
ALSO give new_claim, restricted to what that span states.
- not_in_window: some element of the claim is absent from WINDOW. Give new_claim: the claim rewritten to assert only what the ORIGINAL quote states. Keep the
meaning otherwise; drop or soften the unsupported element.
- contradicted: WINDOW contradicts the claim. Give the reason.
new_quote must be an exact substring of WINDOW; never invent or stitch text. new_claim must be no stronger than the quote it rests on.
Write rows as {"id","verdict","new_quote"?,"new_claim"?,"reason"}. Keep source names in new_claim; they are attribution metadata.
Source attribution: the claim may name the source it comes from (paper, authors, organization, system, benchmark, dataset, version label) even if the quote does
not; the ledger records the source separately. Everything else the claim asserts must be in the quote.

Labels, least to most severe: in_window, not_in_window, contradicted
Write one JSON row per item to verdicts/<JUDGE>/batch-004.jsonl, with the label under the key "verdict": {"id": "<item id>", "verdict": "<label>", "reason":
"<one sentence>"} plus any fields the rubric adds.

## Items

### id: W7-C25#b48f2cfb7f

- **cid:** W7-C25
- **claim:** Applying an off-the-shelf disfluency detector to baseline ASR output significantly increased the error rate on fluent words (FER).
- **quote:** However, when we apply the “off-the-shelf” disfluency detection model on the output of the baseline ASR models, FER significantly increases
- **judges_said:** The quote does not expand FER as 'error rate on fluent words'.
- **window:** n "-") and punctuation from the swbd and fisher data. we use the standard data splits for training our models as well as the language models
  (charniak and johnson, 2001): training data consists of the sw[23].text files11 and fe 03.txt, dev data consists of the sw4[5-9].text files and test data
  consists of the sw4[0-1].text files. we consider a pipeline approach as our baseline and apply the "off-the-shelf" disfluency detection model to the output of
  the baseline asr models. as our evaluation metrics, we report wer, fer and der for the end-to-end and the pipeline models. since the goal of an integrated
  system is to find only the fluent words, we evaluate wer only on fluent words. for calculating fer and der, we align the output of the integrated models and
  the output of the pipeline asr and disfluency detector to the 11the "off-the-shelf" disfluency detection model has been trained on the standard swbd training
  split. reference transcripts with gold disfluency labels. we report der results for detecting edited disfluencies, interjections and partial words. in order
  to have a fair comparison, we report all the results of the paper on the subset of the switchboard dev and test sets with gold disfluency labels. 6 results we
  compare the performance of our integrated asr and disfluency models (trained on fluent transcripts) to the baseline pipeline models consisting of the asr
  models (trained on disfluent transcripts) combined with the "off-the-shelf" disfluency detection model. as shown in table 3, the wer of end-to-end models is
  higher than that of the pipeline models, indicating that word recognition is gener- ally more difficult when the asr model is trained on disfluent speech and
  fluent transcripts. fer measures the (fluent) word recognition performance of the model while der reflects how well the model performs in terms of disfluency
  detection and removal. the baseline asr models (without disfluency detection) have the lowest error rate on fluent areas (i.e. fer). however, when we apply
  the "off-the-shelf" disfluency detection model on the output of the baseline asr models, fer significantly increases, indicating that errors made by the
  "off-the-self" disfluency detection model harm <!-- page 8 -- model wer fer der ctc (base) 12.5 11.8 94.7 ctc (pipe) 12.5 13.1 23.3 ctc (e2e) 14.3 12.4 26.2
  seq2seq (base) 11.2 10.4 95.2 seq2seq (pipe) 11.2 11.6 22.6 seq2seq (e2e) 12.2 10.1 25.6 transformer (base) 11.2 10.5 95.2 transformer (pipe) 11.2 12.1 22.2
  transformer (e2e) 13.8 11.6 24.0 gold transcripts + df-2.7 17.7 table 4: word error rate (wer) with respect to the fluent transcripts, fluent error rate (fer)
  and disfluent error rate (der) on the swbd test set. "gold transcripts + df" = the gold transcripts followed by the "off-the-shelf" disfluency detector (df),
  "base" = the baseline asr (trained on disfluent transcripts), "pipe" = the baseline asr + df, "e2e" = end-to-end asr and disfluency removal (trained on fluent
  transcripts). the detection of fluent words. the fluent error rate of the end-to-end models is lower than the pipeline models. comparing the disfluent error
  rate of the end-to-end and baseline models, we realize that simply training an asr model on disfluent speech and fluent transcripts significantly decreases
  the number of disfluencies in the output12. however, this is not sufficient for outperforming the baseline pipeline models on detecting and removing
  disfluencies, indicating that more complex architectures or mechanisms are required for effective end-to- end asr and disfluency detection. the pipeline
  models have access to more information (i.e. the annotated disfluencies) than the end-to-end models; however, it is not clear if or how it would improve
  system performance. of the three end-to-end models, the transformer has the best performance on disfluency removal which we speculate is due to the
  self-attention mechanism which has been previously shown effective in detecting disfluencies in speech transcripts (tran et al., 2019; jamshid lou et al.,
  2019; dong et al., 2019; wang et al., 2019a). we also compare the end-to-end asr and disfluency remova

### id: W7-C27#1705215303

- **cid:** W7-C27
- **claim:** ITN errors can be catastrophic when they change meaning, e.g. 'one hundred and twenty three dollars' becoming $23.
- **quote:** Further, some errors can be catastrophic if they alter the semantics of the input, e.g. *“one hundred and twenty three dollars” ! $23*, see [5].
- **judges_said:** The quote says 'some errors', not 'ITN errors'.
- **window:** te the nemo itn library using a modified version of the google text normalization dataset. --- full paper <!-- page 1 -- nemo inverse text
  normalization: from development to production yang zhang1, evelina bakhturina1 , kyle gorman2, boris ginsburg1 1nvidia 2google and the graduate center, city
  university of new york 1fyangzhang, ebakhturina, bginsburg abstract inverse text normalization (itn) converts spoken-domain automatic speech recognition (asr)
  output into written-domain text to improve the readability of the asr output. many state- of-the-art itn systems use hand-written weighted finite-state
  transducer (wfst) grammars since this task has extremely low tolerance to unrecoverable errors. we introduce an open-source python wfst-based library for itn
  which enables a seamless path from development to production. we describe the speci- fication of itn grammar rules for english, but the library can be adapted
  for other languages. it can also be used for written- to-spoken text normalization. we evaluate the nemo itn library using a modified version of the google
  text normalization dataset. 1. introduction inverse text normalization (itn) is the process of converting spoken text to its written form. itn is commonly
  used to convert the output of an automatic speech recognition (asr) system to increase the readability for users and automatic down- stream processes [1],
  such as extraction of time-related information. a sentence can be tokenized into plain tokens and non- standard words [2], also known as semiotic classes,
  e.g. car-dinals, ordinals, date, see figure 1. itn is one of the most challenging natural language processing tasks: 1) it is highly language-dependent and
  especially tricky in inflected languages, 2) writing a complete set of grammars for itn requires a lot of linguistic knowledge, and 3) data in its spoken form
  is scarce since it is rarely found on the web [3, 4]. itn is heavily used in mobile spoken assistants and demands very low error rates [5]. further, some
  errors can be catastrophic if they alter the semantics of the input, e.g. "one hundred and twenty three dollars" ! $23, see [5]. low tolerance towards
  unrecoverable errors is the main reason why most itn systems in production are still largely rule-based, using weighted finite-state transducers (wfst) [6,
  4]. recently, some hybrid systems have appeared which combine neural net- arxiv:2104.05055v2 [cs.cl] 17 may 2021 works (nn) with lightweight grammars,
  so-called text covering grammars [7]. this can limit but not avoid unrecoverable errors, in cases where a nn's output is taken when no appropriate grammar is
  found [5]. in this paper we introduce the nemo itn tool, a python package for itn using wfst grammars. the framework is a python extension of sparrowhawk - an
  open source version of kestrel [8]. to write and compile grammars into wfsts, the package uses pynini [9], a python toolkit built on top of openfst. its
  performance is much better than using fst classes im- plemented in python. while the python framework offers great flexibility and ease of use for research,
  all created grammars preprint. submitted to interspeech-21 g@nvidia.com 2kbg@google.com can be exported and seamlessly integrated into sparrowhawk for
  production, see figure 2. currently, the package supports english only, but the toolkit is easily extendable due to its mod- ular design and it can be adapted
  to other languages and tasks like text normalization. the python environment enables easy combination of text covering grammars with nns. since a public
  dataset for itn is not available, we adapted the google text normalization dataset [7] for itn. 2. related work itn is closely related to text normalization
  (tn), where the goal is to convert text from written form to spoken form. the itn and tn systems can be classified into three types: 1. rule-based systems,
  e.g. based on wfst grammars [4]. 2. nn-based models, typically using seq2seq models [10, 11, 12]. 3. hybrid systems that employ a weak covering grammar to
  filter and correct misreadings [13, 14, 1, 5, 7]. most production asr/tts systems use text normalization systems

### id: W8-C02#f2408659ce

- **cid:** W8-C02
- **claim:** In Iwamoto et al.'s error decomposition, the artifact component of enhancement error (not residual noise) is the main cause of ASR degradation, and
  mitigating it can greatly improve ASR.
- **quote:** We experimentally identify the artifact component as the main cause of performance degradation, and we find that mitigating the artifact can
  greatly improve ASR performance.
- **judges_said:** The quote does not mention an error decomposition or contrast with 'residual noise'.
- **window:** url: https://arxiv.org/html/2201.06685v2 content-type: text/html method: native --- --- title: how bad are artifacts?:analyzing the impact of
  speech enhancement errors on asr metaomitted: "viewport; read the url with :raw for their values" --- skip to main content license: arxiv.org perpetual
  non-exclusive license arxiv:2201.06685v2 [eess.as] 30 mar 2022 how bad are artifacts?: analyzing the impact of speech enhancement errors on asrthanks: ⋆
  corresponding author. email: tsubasa.ochiai.ah@hco.ntt.co.jp kazuma iwamoto tsubasa ochiai marc delcroix rintaro ikeshita hiroshi sato shoko araki shigeru
  katagiri abstract it is challenging to improve automatic speech recognition (asr) performance in noisy conditions with single-channel speech enhancement (se).
  in this paper, we investigate the causes of asr performance degradation by decomposing the se errors using orthogonal projection-based decomposition (opd).
  opd decomposes the se errors into noise and artifact components. the artifact component is defined as the se error signal that cannot be represented as a
  linear combination of speech and noise sources. we propose manually scaling the error components to analyze their impact on asr. we experimentally identify
  the artifact component as the main cause of performance degradation, and we find that mitigating the artifact can greatly improve asr performance.
  furthermore, we demonstrate that the simple observation adding (oa) technique (i.e., adding a scaled version of the observed signal to the enhanced speech)
  can monotonically increase the signal-to-artifact ratio under a mild condition. accordingly, we experimentally confirm that oa improves asr performance for
  both simulated and real recordings. the findings of this paper provide a better understanding of the influence of se errors on asr and open the door to future
  research on novel approaches for designing effective single-channel se front-ends for asr. ††address: 1doshisha university, 2ntt corporation index terms:
  single-channel speech enhancement, noise-robust speech recognition, estimate error decomposition 1 introduction building automatic speech recognition (asr)
  systems that are robust to acoustic interference such as background noise and reverberation remains a challenging problem in speech processing. many studies
  have shown that multichannel speech enhancement (se) front-ends, e.g., mask-based neural beamformers [1, 2, 3], can greatly improve asr robustness [4, 5].
  however, in many practical situations, it is not always possible to use a microphone array. therefore, developing single-channel se approaches for robust asr
  is still an important research topic. most single-channel se approaches tend to only slightly improve or even degrade asr performance [6, 7, 8, 9]. retraining
  the asr back-end on enhanced speech [7] and joint training of the se front-end and asr back-end [8] have been investigated to improve the asr performance of
  single-channel se. however, it is not always possible to modify the asr back-end. moreover, the performance improvements are limited and much smaller than
  when using a microphone array. how to design single-channel se front-ends that can significantly improve asr performance remains an open research question. in
  general, it is often assumed that processing distortions induced by the single-channel se are the cause of poor asr pe

### id: W8-C04#e85f0ba94c

- **cid:** W8-C04
- **claim:** Adding a scaled copy of the unprocessed observation back to the enhanced signal (observation adding) gave about 20% relative WER improvement on
  CHiME-3 real recordings for mixing weights 0.3 to 0.8.
- **quote:** it could provide about 20 % relative WER improvement for scaling ... in the range of [0.3, 0.8] on the popular CHiME-3 real-recording test set.
- **judges_said:** Quote does not describe the method as adding a scaled copy of the observation to the enhanced signal ('observation adding').
- **window:** mance of single-channel se front-ends. 4.4 experiment 3: comparison of dsa and oa both dsa and oa methods described in section 3.1 and 3.2 altered
  the snr and sar of the evaluated signals by modifying the original enhanced signals. figure 4 plots the wer as a function of the snr and sar for both
  experiments. the red curve corresponds to the result with the dsa method (ωnoise=1.0omega{text{noise}}=1.0), while the green curve corresponds to that with
  the oa method. from the figure, we can again confirm that both methods improve the sar scores and accordingly improve the wer scores. the result of the oa
  method (i.e., green curve) shows a smaller wer improvement compared to that of the dsa method (i.e., red curve). this is probably because the oa method
  successfully increased the sar of the evaluated utterances while it decreased the snr in return for the sar improvement, as seen in figures 3-(a) and 4-(a).
  we confirm that the oa method is a practical and simple method that can reduce the negative impact of artifacts on asr performance. however, to further
  improve the asr performance for the single-channel se front-ends, it would be worth while to investigate alternative training schemes and objectives, which
  focus on improving the sar without degrading the snr. 4.5 experiment 4: evaluation with real recordings refer to caption figure 5: result of oa approach for
  real recordings (wer [%]). finally, we evaluated the effectiveness of the oa method for real recordings. figure 5 shows the wer scores for the enhanced
  signals modified with the oa method. we observed that the oa method, which was shown to improve sar in section 4.3, is also effective at reducing wer when
  applied to real recordings. this suggests that the findings of the error analysis performed on simulated data, i.e., the importance of mitigating artifact
  errors, would hold for real recordings. in addition, we can observe that the oa method was not overly sensitive to the value of ωobsomega{text{obs}}, since it
  could provide about 20 % relative wer improvement for scaling ωobsomega{text{obs}} in the range of [0.3, 0.8] on the popular chime-3 real-recording test set.
  this would attest the effectiveness of the oa method in real context. 5 conclusion in this paper, we analyzed the causes of the limited improvement in asr
  performance induced by single-channel se. we performed orthogonal projection-based decomposition of se errors and experimentally found that the impact of
  noise errors is relatively limited, while the impact of artifact errors is particularly detrimental to asr. we investigated the oa method as a simple approach
  to mitigating the influence of artifact errors on asr. we demonstrated that oa can monotonically increase the sar value under a mild condition. furthermore,
  we experimentally confirmed our interpretation of the oa method and its effectiveness in improving the asr performance, even for real recordings. we believe
  that the theoretical interpretations and experimental findings of this paper will give a novel insight into the issues of a single-channel se front-end for
  asr and open novel research directions for single-channel robust asr. in our future work, we plan to investigate alternative se training schemes that consider
  the importance of minimizing artifacts. furthermore, we will extend our experiments to other se front-ends and asr back-ends trained on enhanced data.
  references - [1] j. heymann, l. drude, and r. haeb-umbach, "neural network based spectral mask estimation for acoustic beamforming," in ieee international
  conference on acoustics, speech and signal processing (icassp), 2016, pp. 196-200. - [2] h. erdogan, j. hershey, s. watanabe, m. mandel, and j. le roux,
  "improved mvdr beamforming using single-channel mask prediction networks," in interspeech, 2016, pp. 1981-1985. - [3] c. boeddeker, h. erdogan, t. yoshioka,
  and r. haeb-umbach, "exploring practical aspects of neural mask-based beamforming for far-field speech recognition," in ieee international conference on
  acoustics, speech and signal processing (icassp), 2018, pp. 6697-6701. - [4] j. barker, r. marxer, e. vincent, and s

### id: W8-C05#41503c9fda

- **cid:** W8-C05
- **claim:** Chondhekar et al. found unenhanced noisy audio had lower semWER than enhanced audio in all 40 tested model-by-condition configurations, with
  absolute semWER increases from 1.1% to 46.6%.
- **quote:** Original noisy audio achieves lower semWER than enhanced audio in all 40 tested configurations ... with degradations ranging from 1.1% to 46.6%
  absolute semWER increase.
- **judges_said:** The quote says '40 tested configurations' and does not say they are 'model-by-condition'.
- **window:** url: https://arxiv.org/html/2512.17562 content-type: text/html method: native --- --- title: "when de-noising hurts: a systematic study of speech
  enhancement effects on modern medical asr systems" metaomitted: "viewport; read the url with :raw for their values" --- skip to main content license: cc by-sa
  4.0 arxiv:2512.17562v1 [cs.sd] 19 dec 2025 [ path=./, extension=.ttf, uprightfont=-regular ] fontspeciflanguage:ntfengaddfontfeaturelanguage=english when
  de-noising hurts: a systematic study of speech enhancement effects on modern medical asr systems sujal chondhekar vasanth murukuri rushabh vasani sanika goyal
  rajshree badami anushree rana sanjana sn karthik pandia sulabh katiyar neha jagadeesh sankalp gulati ekacare (orbi health private limited), bengaluru, india
  (sankalp@eka.care) abstract speech enhancement methods are commonly believed to improve the performance of automatic speech recognition (asr) in noisy
  environments. however, the effectiveness of these techniques cannot be taken for granted in the case of modern large-scale asr models trained on diverse,
  noisy data. we present a systematic evaluation of metricgan-plus-voicebank denoising on four state-of-the-art asr systems-openai whisper, nvidia parakeet,
  google gemini flash 2.0, parrotlet-a using 500 medical speech recordings under nine noise conditions. asr performance is measured using semantic wer (semwer),
  a normalized word error rate (wer) metric accounting for domain-specific normalizations. our results reveal a counterintuitive finding: speech enhancement
  preprocessing degrades asr performance across all noise conditions and models. original noisy audio achieves lower semwer than enhanced audio in all 40 tested
  configurations (4 models ×times 10 conditions), with degradations ranging from 1.1% to 46.6% absolute semwer increase. these findings suggest that modern asr
  models possess sufficient internal noise robustness and that traditional speech enhancement may remove acoustic features critical for asr. for practitioners
  deploying medical scribe systems in noisy clinical environments, our results indicate that preprocessing audio with noise reduction techniques might not just
  be computationally wasteful but also be potentially harmful to the transcription accuracy. technical report keywords medical asr ⋅cdot speech enhancement
  ⋅cdot denoising ⋅cdot noise robustness ⋅cdot clinical documentation fontspeciflanguage:ntfengaddfontfeaturelanguage=english1 introduction the deployment of
  automatic speech recognition (asr) for clinical documentation in india presents significant challenges due to high ambient noise levels. hospitals often
  experience high noise levels from medical equipment, conversations, and infrastructure (joseph et al., 2020), far exceeding the who-recommended 40 db limit
  for healthcare facilities fontspeciflanguage:ntfengaddfontfeaturelanguage=english1fontspeciflanguage:ntfengaddfontfeaturelanguage=english1
  fontspeciflanguage:ntfengaddfontfeaturelanguage=english1 https://cpcb.nic.in/who-guidelines-for-noise-quality/. conventional wisdom suggests that speech
  enhancement preprocessing should improve asr accuracy by removing noise and improving signal quality (zhu and o'shaughnessy, 2003). however, this assumption
  originates from an era when asr systems used gaussian mixture models (gmms) and hidden markov models (hmms) trained on clean speech (hinton et al., 2012).
  modern end-to-end neural asr models like whisper (radford et al., 2022), trained on hundreds of thousands of hours of diverse, real-world audio including
  noisy recordings, may possess fundamentally different noise robustness characteristics. if these models have learned robust internal representations that
  handle noise, external preprocessing could potentially remove useful acoustic informa

### id: W8-C08#55bba78455

- **cid:** W8-C08
- **claim:** Chondhekar et al. note that desktop audio is captured through an OS-managed pipeline that often applies noise suppression or echo cancellation by
  default.
- **quote:** The audio is captured through an operating system (OS) managed audio pipeline, which often applies signal processing such as noise suppression or
  echo cancellation by default.
- **judges_said:** The quote says 'The audio', not 'desktop audio'.
- **window:**  just be computationally wasteful but also be potentially harmful to the transcription accuracy. technical report keywords medical asr ⋅cdot
  speech enhancement ⋅cdot denoising ⋅cdot noise robustness ⋅cdot clinical documentation fontspeciflanguage:ntfengaddfontfeaturelanguage=english1 introduction
  the deployment of automatic speech recognition (asr) for clinical documentation in india presents significant challenges due to high ambient noise levels.
  hospitals often experience high noise levels from medical equipment, conversations, and infrastructure (joseph et al., 2020), far exceeding the
  who-recommended 40 db limit for healthcare facilities
  fontspeciflanguage:ntfengaddfontfeaturelanguage=english1fontspeciflanguage:ntfengaddfontfeaturelanguage=english1
  fontspeciflanguage:ntfengaddfontfeaturelanguage=english1 https://cpcb.nic.in/who-guidelines-for-noise-quality/. conventional wisdom suggests that speech
  enhancement preprocessing should improve asr accuracy by removing noise and improving signal quality (zhu and o'shaughnessy, 2003). however, this assumption
  originates from an era when asr systems used gaussian mixture models (gmms) and hidden markov models (hmms) trained on clean speech (hinton et al., 2012).
  modern end-to-end neural asr models like whisper (radford et al., 2022), trained on hundreds of thousands of hours of diverse, real-world audio including
  noisy recordings, may possess fundamentally different noise robustness characteristics. if these models have learned robust internal representations that
  handle noise, external preprocessing could potentially remove useful acoustic information. this study is motivated by practical observations from real-world
  deployments of ekascribefontspeciflanguage:ntfengaddfontfeaturelanguage=english2fontspeciflanguage:ntfengaddfontfeaturelanguage=english2
  fontspeciflanguage:ntfengaddfontfeaturelanguage=english2 https://ekascribe.ai/, with the majority being done on non-mobile devices having typically a single
  microphone. the audio is captured through an operating system (os) managed audio pipeline, which often applies signal processing such as noise suppression or
  echo cancellation by default. these speech enhancement mechanisms are designed to improve human listening quality, but whether they always improve asr
  performance is not guaranteed. this raises an important practical concern: if modern asr models are already robust to noise, such preprocessing may be
  unnecessary or even counterproductive. understanding how explicit denoising interacts with modern asr therefore becomes critical for deployment scenarios. we
  address this gap through a systematic evaluation of metricgan-plus-voicebank denoising (fu et al., 2021) a state-of-the-art speech enhancement model on four
  leading asr systems: openai whisper, nvidia parakeet, google gemini flash 2.0, and parrotlet-a, a model specifically trained for english speech recognition in
  indian healthcare. we tested 500 medical recordings under nine noise conditions representing typical indian clinical environments. we release our evaluation
  code, dataset and detailed results to enable reproduction and extension of this work. these resources are publicly available on
  githubfontspeciflanguage:ntfengaddfontfeaturelanguage=english3fontspeciflanguage:ntfengaddfontfeaturelanguage=english3
  fontspeciflanguage:ntfengaddfontfeaturelanguage=english3 https://github.com/eka-care/when-denoising-hurts.
  fontspeciflanguage:ntfengaddfontfeaturelanguage=english2 related work fontspeciflanguage:ntfengaddfontfeaturelanguage=english2.1 modern asr systems recent asr
  advances stem from self or weakly-supervised learning on massive datasets. whisper (radford et al., 2022) was trained on 680,000 hours of multilingual web
  audio, explicitly including diverse recording conditions and background noise. this exposure to real-world acoustic variability may confer inherent noise
  robustness. similarly, nvidia's parakeet models (rekesh et al., 2023; xu et al., 2023) leverage large-scale training with data augmentation including noise
  injection. google's gemini 2.0 (gemini team, 2024) processes audio through multimodal encoders pre-trained on millions

### id: W8-C09#db670ed3da

- **cid:** W8-C09
- **claim:** Braun and Gamper state that speech distortion and artifacts introduced by deep-learning noise suppression often significantly degrade ASR rates.
- **quote:** Furthermore, the introduced speech distortion and artifacts greatly harm speech quality and intelligibility, and often significantly degrade
  automatic speech recognition (ASR) rates.
- **judges_said:** The quote does not say the distortion comes from 'deep-learning noise suppression'.
- **window:** url: https://arxiv.org/abs/2111.11606 content-type: text/markdown method: arxiv notes: fetched via arxiv api --- effect of noise suppression
  losses on speech distortion and asr performance authors: sebastian braun, hannes gamper published: 2021-11-23 categories: eess.as, cs.sd arxiv: 2111.11606 ---
  abstract deep learning based speech enhancement has made rapid development towards improving quality, while models are becoming more compact and usable for
  real-time on-the-edge inference. however, the speech quality scales directly with the model size, and small models are often still unable to achieve
  sufficient quality. furthermore, the introduced speech distortion and artifacts greatly harm speech quality and intelligibility, and often significantly
  degrade automatic speech recognition (asr) rates. in this work, we shed light on the success of the spectral complex compressed mean squared error (mse) loss,
  and how its magnitude and phase-aware terms are related to the speech distortion vs. noise reduction trade off. we further investigate integrating pre-trained
  reference-less predictors for mean opinion score (mos) and word error rate (wer), and pre-trained embeddings on asr and sound event detection. our analyses
  reveal that none of the pre-trained networks added significant performance over the strong spectral loss.

### id: W8-C17#5747fc18d5

- **cid:** W8-C17
- **claim:** Clipped-signal restoration yielded over 4% relative WER reduction on utterances with more than 0.5% clipped samples.
- **quote:** The effects of these methods on the accuracy of speech recognition are studied, and it is shown that over 4% relative word error rate reduction can
  be achieved on speech utterances with more than 0.5% clipped samples.
- **judges_said:** Quote says 'these methods' without identifying them as clipped-signal restoration, and says 'can be achieved' rather than 'yielded'.
- **window:** url: https://www.isca-archive.org/interspeech2013/maymon13binterspeech.pdf content-type: application/pdf method: markit notes: converted with
  markit --- <!-- page 1 -- interspeech 2013 restoration of clipped signals with application to speech recognition shay maymon, etienne marcheret, vaibhava goel
  ibm t. j. watson research center, yorktown heights, ny, usa {maymon, etiennem, vgoel}@us.ibm.com abstract this paper considers the problem of signal clipping
  and stud- ies the performance of speech recognition in the presence of clipping. we present two novel algorithms for restoring the corrupted samples. our
  first approach assumes that the original undistorted signal is band-limited and exploits this to iteratively reconstruct the original signal. we show that
  this approach has a monotonically non-increasing mean square error. in the second procedure we model the signal as an auto-regressive process and develop an
  estimation-maximization (em) algorithm for estimating the model parameters. as a by product of the em procedure the signal is recovered. the effects of these
  methods on the accuracy of speech recognition are studied, and it is shown that over 4% relative word error rate reduction can be achieved on speech
  utterances with more than 0.5% clipped samples. index terms: clipping, signal restoration, speech recognition 1. introduction clipping is a form of non-linear
  distortion that produces a flat cut-off once the signal exceeds a threshold. in the frequency domain, it produces strong harmonics in the high frequency
  range. there are several causes of clipping. when an amplifier is pushed to create a signal with more power than its power supply can produce, it will amplify
  the signal only up to its maximum capacity, simply cutting off the extra signal beyond the capability of the amplifier. in digital signal processing, clipping
  occurs when the signal is restricted by the range of a chosen representation. 10.21437/interspeech.2013-729 clipping distorts the signal in a way that cannot
  be perfectly restored. the mapping is many to one and the information con- tained in the peaks that are clipped is completely eliminated, providing only a
  range of possible values that the signal may have taken. it is therefore preferable to avoid clipping in the first place. lightly clipped bandwidth-limited
  signals that are highly oversampled have a high likelihood of perfect repair. an algorithm for the restoration of a clipped speech signal is proposed in [1],
  where the clipped speech is assumed to be linearly predicted with high accuracy. the prediction coef- ficients are computed either by solving a least-squares
  problem or by using a recursive algorithm based on the kalman filtering. in their least squares approach, the authors consider only undistorted samples by
  eliminating all rows containing clipped samples. also, for the prediction of the distorted samples, it is proposed to form either forward prediction or
  backward prediction. in contrast, to form the minimum mean-squared error estimate of the distorted sample, our proposed method utilizes both samples that
  precede and samples that follow the distorted sample, where we also incorporate in the estimation procedure the fact that the sample was clipped. a different
  approach is t

### id: W8-C19#66ffbae566

- **cid:** W8-C19
- **claim:** A forum user reports that quiet far-field audio (about ±0.05 amplitude) gave subpar ASR and that peak normalisation before the model's processor
  fixed it.
- **quote:** when the audio is quiet (+-0.05 amplitude), I find the ASR performance subpar. ... Doing the peak normalisation before the processor seems to fix
  the ASR issue, and I get numbers that I'd expect from the dataset.
- **judges_said:** Quote says quiet audio but does not say 'far-field'.
- **window:** url: https://huggingface.co/ibm-granite/granite-speech-4.1-2b/discussions/9 content-type: text/html method: native --- --- canonical:
  https://huggingface.co/ibm-granite/granite-speech-4.1-2b/discussions/9 meta-description: hey! title: ibm-granite/granite-speech-4.1-2b · is peak/loudness
  normalisation needed for quiet audio segments? metaomitted: "fb:appid, og:description, og:image, og:title, og:type, og:url, twitter:card, twitter:image,
  twitter:site, viewport; read the url with :raw for their values" --- /ibm-granite ibm-granite / granite-speech-4.1-2b like 168 follow ibm granite 5.78k
  automatic speech recognition transformers safetensors 7 languages granitespeech eval results arxiv: 7 papers license: apache-2.0 model card files files and
  versions xet community 8 deploy copy to bucket use this model is peak/loudness normalisation needed for quiet audio segments? 9 by gokseninyuksel - opened may
  27 discussion gokseninyuksel may 27 hey! thank you very much for a great open source model. i am currently working on far-field asr, and when the audio is
  quiet (+-0.05 amplitude), i find the asr performance subpar. does the model not perform loudness/peak normalisation in the processor? doing the peak
  normalisation before the processor seems to fix the asr issue, and i get numbers that i'd expect from the dataset. i am following the code from:
  <https://github.com/huggingface/openasrleaderboard/blob/main/granite/runeval.py kind regards, goksenin yuksel gokseninyuksel changed discussion title from is
  peak normalisation needed for quite audio segments? to is peak/loudness normalisation needed for quiet audio segments? may 27 gsaon ibm granite org may 28 •
  edited may 28 hi. thanks for the interest in our model. the only normalization that we perform is ensuring that the wav samples are in [-1, 1] which is done
  by torchaudio.load with the normalize flag set to true which may be insufficient in your case. we are using agc for our watson stt models but not for this
  particular model which is something we may revisit in the future. edit preview upload images, audio, and videos by dragging in the text input, pasting, or
  clicking here. tap or paste here to upload images comment · sign up or log in to comment

### id: W8-C23#d83c7d4b8b

- **cid:** W8-C23
- **claim:** NeMo's buffered RNNT script defaults to the 'tdt' merge algorithm for TDT models and 'middle' for RNNT models.
- **quote:** if None, we use 'middle' for rnnt and 'tdt' for tdt.
- **judges_said:** The quote does not say the default being set is the 'merge algorithm'.
- **window:** tetranscription, ) from nemo.core.config import hydrarunner from nemo.utils import logging @dataclass class transcriptionconfig: """ transcription
  configuration for buffered inference. """ required configs modelpath: optional[str] = none path to a .nemo file pretrainedname: optional[str] = none name of a
  pretrained model audiodir: optional[str] = none path to a directory which contains audio files datasetmanifest: optional[str] = none path to dataset's json
  manifest general configs outputfilename: optional[str] = none batchsize: int = 32 numworkers: int = 0 appendpred: bool = false sets mode of work, if true it
  will add new field transcriptions. prednamepostfix: optional[str] = none if you need to use another model name, rather than standard one. randomseed:
  optional[int] = none seed number going to be used in seedeverything() set to true to output greedy timestamp information (only supported models)
  computetimestamps: bool = false set to true to output language id information computelangs: bool = false chunked configs chunkleninsecs: float = 1.6 chunk
  length in seconds totalbufferinsecs: float = 4.0 length of buffer (chunk + left and right padding) in seconds set cuda to int to define cuda device. if
  'none', will look for cuda device anyway, and do inference on cpu only if cuda device is not found. if cuda is a negative number, inference will be on cpu
  only. cuda: optional[int] = none matmulprecision: str = "high" literal["highest", "high", "medium"] audiotype: str = "wav" recompute model transcription, even
  if the output folder exists with scores. overwritetranscripts: bool = true decoding strategy for rnnt models decoding: rnntdecodingconfig =
  field(defaultfactory=rnntdecodingconfig) decoding configs maxstepspertimestep: int = 5 'maximum number of tokens decoded per acoustic timestep'
  statefuldecoding: bool = false whether to perform stateful decoding merge algorithm for transducers choices=['middle', 'lcs', 'tdt'], choice of algorithm to
  apply during inference. if none, we use 'middle' for rnnt and 'tdt' for tdt. mergealgo: optional[str] = none lcsalignmentdir: optional[str] = none path to a
  directory to store lcs algo alignments config for word / character error rate calculation calculatewer: bool = true cleangroundtruthtext: bool = false langid:
  str = "en" specify this for convertnumtowords step in groundtruth cleaning usecer: bool = false @hydrarunner(configname="transcriptionconfig",
  schema=transcriptionconfig) def main(cfg: transcriptionconfig) - transcriptionconfig: """ transcribes the input audio and can be used to infer long audio
  files by chunking them into smaller segments. currently, greedybatched inferece for tdt is not supported. decoding strategy will be set to greedy for tdt
  automatically. """ logging.warning( "this script is deprecated. consider using the new buffered inference script "
  "examples/asr/asrchunkedinference/rnnt/speechtotextstreaminginferrnnt.py" ) logging.info(f'hydra config: {omegaconf.toyaml(cfg)}') torch.setgradenabled(false)
  torch.setfloat32matmulprecision(cfg.matmulprecision) cfg = omegaconf.structured(cfg) if cfg.randomseed: pl.seedeverything(cfg.randomseed) if cfg.modelpath is
  none and cfg.pretrainedname is none: raise valueerror("both cfg.modelpath and cfg.pretrainedname cannot be none!") if cfg.audiodir is none and
  cfg.datasetmanifest is none: raise valueerror("both cfg.audiodir and cfg.datasetmanifest cannot be none!") filepaths = none manifest = cfg.datasetmanifest if
  cfg.audiodir is not none: filepaths = list(glob.glob(os.path.join(cfg.audiodir, f"/.{cfg.audiotype}"), recursive=true)) manifest = none ignore datasetmanifest
  if audiodir and datasetmanifest both presents setup gpu if cfg.cuda is none: if torch.cuda.isavailable(): device = [0] use 0th cuda device accelerator = 'gpu'
  else: device = 1 accelerator = 'cpu' else: device = [cfg.cuda] accelerator = 'gpu' maplocation = torch.device('cuda:{}'.format(device[0]) if accelerator ==
  'gpu' else 'cpu') logging.info(f"inference will be done on device : {device}") asrmodel, modelname = s

### id: W8-C24#43b0cf6514

- **cid:** W8-C24
- **claim:** WhisperX reports that pre-segmenting audio with VAD Cut & Merge improves long-form transcription quality and enables a twelve-fold speedup via
  batched inference.
- **quote:** Additionally, we show that pre-segmenting audio with our proposed VAD Cut & Merge strategy improves transcription quality and enables a twelve-fold
  transcription speedup via batched inference.
- **judges_said:** The quote says 'transcription quality' without the 'long-form' scope.
- **window:** ical: https://arxiv.org/abs/2303.00747 meta-description: "abstract page for arxiv paper 2303.00747: whisperx: time-accurate speech transcription
  of long-form audio" title: "[2303.00747] whisperx: time-accurate speech transcription of long-form audio" metaomitted: "citationabstract, citationarxivid,
  citationauthor, citationdate, citationonlinedate, citationpdfurl, citationtitle, msapplication-tilecolor, og:description, og:image, og:image:alt,
  og:image:height, og:image:secureurl, og:image:width, og:sitename, og:title, og:type, og:url, theme-color, twitter:card, twitter:description, twitter:image,
  twitter:image:alt, twitter:site, twitter:title (+1 more); read the url with :raw for their values" --- skip to main content press enter to search · advanced
  search computer science sound arxiv:2303.00747 (cs) submitted on 1 mar 2023 ([v1), last revised 11 jul 2023 (this version, v2)] title:whisperx: time-accurate
  speech transcription of long-form audio authors:max bain, jaesung huh, tengda han, andrew zisserman view a pdf of the paper titled whisperx: time-accurate
  speech transcription of long-form audio, by max bain and 3 other authors view pdf html (experimental) abstract:large-scale, weakly-supervised speech
  recognition models, such as whisper, have demonstrated impressive results on speech recognition across domains and languages. however, their application to
  long audio transcription via buffered or sliding window approaches is prone to drifting, hallucination & repetition; and prohibits batched transcription due
  to their sequential nature. further, timestamps corresponding each utterance are prone to inaccuracies and word-level timestamps are not available
  out-of-the-box. to overcome these challenges, we present whisperx, a time-accurate speech recognition system with word-level timestamps utilising voice
  activity detection and forced phoneme alignment. in doing so, we demonstrate state-of-the-art performance on long-form transcription and word segmentation
  benchmarks. additionally, we show that pre-segmenting audio with our proposed vad cut & merge strategy improves transcription quality and enables a
  twelve-fold transcription speedup via batched inference. comments: accepted to interspeech 2023 ---------
  --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------
  subjects: sound (cs.sd); audio and speech processing (eess.as) cite as: arxiv:2303.00747 [cs.sd] (or arxiv:2303.00747v2 [cs.sd] for this version)
  <https://doi.org/10.48550/arxiv.2303.00747 focus to learn more arxiv-issued doi via datacite submission history from: max bain [view email]
  [[v1]](/abs/2303.00747v1) wed, 1 mar 2023 18:59:13 utc (165 kb) [v2] tue, 11 jul 2023 17:07:19 utc (161 kb) full-text links: access paper: view a pdf of the
  paper titled whisperx: time-accurate speech transcription of long-form audio, by max bain and 3 other authors - view pdf - html (experimental) - tex source
  ![license icon view license](http://creativecommons.org/licenses/by/4.0/ "rights to this article") current browse context: cs.sd < prev") next ") new recent
  2023-03 change to browse by: cs eess eess.as references & citations - nasa ads - google scholar - semantic scholar export bibtex citation loading... bibtex
  formatted citation × loading... data provided by: bookmark
  ![bibsonomy](<http://www.bibsonomy.org/bibtexhandler?requtask=upload&url=https://arxiv.org/abs/2303.00747&description=whisperx: time-accurate speech
  transcription of long-form audio "bookmark on bibsonomy") ![reddit](<https://reddit.com/submit?url=https://arxiv.org/abs/2303.00747&title=whisperx:
  time-accurate speech transcription of long-form audio "bookmark on reddit") which authors of this paper are endorsers? disable mathjax) (what is mathjax?)

### id: W8-C27#a623c0b176

- **cid:** W8-C27
- **claim:** In Tran et al.'s device study, the professional-quality desktop microphone consistently produced the lowest WER.
- **quote:** With our device selection and evaluation dataset, the professional quality desktop microphone consistently produced the lowest WER.
- **judges_said:** Quote hedges 'with our device selection and evaluation dataset', a condition the claim drops.
- **window:** r as compared to initial engine selection. for aws models, azure, and whisper, device effects were small (w 0.10-0.15). in contrast, both google
  models showed larger device sensitivity (w 0.46-0.48), indicating moderate variab ≈ ility in wer based on recording modality. inspection of device-level
  distributions suggested that this effect was associated with the clip-on microphone configuration, which produced ≈ notably higher error rates relative to
  other recording devices for the google models. these findings indicate the magnitude of device effect can vary across asr engines. table 3. effect of
  recording device on transcription on word error rate (wer) for each asr engine. wer distributions were compared using friedman test, with effect size shown as
  kendall's w. wer values represent median wer (iqr) computed across 35 encounters with devices recording each encounter simultaneously. p-value <0.001 , <0.01
  , <0.05 . <!-- page 5 -- word error rate (%) cross-device difference desktoprecordercellphonelaptopclip-on2kendall's l's --------------------------- enginen
  medianmedianmedian (iqr)medianmedian(df=4) χp-valuew (iqr)(iqr)(iqr)(iqr) general aws35 16.7 (3.3)16.7 (3.3)16.8 (3.4)16.7 (3.6)16.8 (3.7)21.51<0.0010.154
  medical aws35 16.8 (3.2)16.8 (3.1)16.9 (3.2)16.8 (3.5)16.9 (3.6)21.18<0.0010.151 whisper azure35 17.6 (2.5)17.9 (2.7)17.7 (3.1)17.6 (2.8)17.9
  (2.8)14.130.0070.101 general azure35 18.4 (2.6)18.3 (2.5)18.3 (2.8)18.3 (2.8)18.5 (3.0)13.490.0090.096 general google35 19.7 (2.6)19.4 (2.5)19.6 (2.1)19.7
  (2.9)22.0 (4.3)64.05<0.0010.458 medical google35 20.6 (2.9)19.8 (2.9)20.0 (3.1)20.0 (3.3)25.0 (4.6)67.20<0.0010.480 we further characterize the impact of
  recording modalities by ranking wer by device (figure 2a), and computing the range of within-encounter wer across recording devices for each engine (figure
  2b), which we denote as "device robustness." engines with smaller ranges could be interpreted as exhibiting greater stability across hardware re
  configurations. with our device selection and evaluation dataset, the professional quality desktop microphone consistently produced the lowest wer. for device
  robustness, both google models demonstrated larger variability in wer across devices with median device-range values were approximately 4%-5%, whereas the
  ranges were <3% % for aws and azure models. figure 2. impact of recording device on transcription accuracy across asr engines: (a) distribution of wer
  acrossss 5 recording devices aggregated by 6 asr engines. each point represents the wer for a single encounter and engine ne combination. boxplots show median
  and iqr. (b) within-encounter range of wer across recording devices for each asr engine. larger ranges demonstrate greater sensitivity of an engine to
  variation in recording devices. inspection of wer distributions identified one encounter with unusually high wer across all asr engines with the he laptop
  microphone (wer 56%). recordings of the same encounter obtained from the other devices produced substantially lower error (wer< ≈ 30%), suggesting a
  device-specific recording anomaly. to ensure that this outlier did not bias our findings, we performed a sensitivity analysis excluding this encounter and
  modality. the statistical ≈ significance of the device effect independently remained unchanged across engines. <!-- page 6 -- table 4. effect of recording
  device on recall and precision of clinical terminology aggregated across devices for each asr engine. clinical concepts were extracted using scispacy ner and
  compared with reference transcripts. a recording device effect was evaluated using friedman tests for repeated measures, with effect sizes shown as kendall's
  w. p-value <0.001 , <0.01 , <0.05 . recall recall p-precision 2 precision p-precision engine 2 recall w value (df=4) χ value w (df=4) χ aws general 10.30
  0.036 0.074 2.77 0.597 0.020 aws medical 9.82 0.043 0.070 3.06 0.548 0.022 azure general 4.08 0.395 0.029 5.92 0.205 0.042 azure whisper 4.51 0.342 0.032 4.71
  0.318 0.034 google general 34.65 <0.001 0.248 4.95 0.292 0.035 google medical 55.86 <0.001 0.399 13.52 0.009 0.097 next, we exami

