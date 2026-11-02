# Entailment batch batch-002: context mode, rubric v4
This view has 851 lines and 25 items. The file reader shows at most 300 lines per call: read every line, paging with ranges such as `:301-600`, before writing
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
Write one JSON row per item to verdicts/<JUDGE>/batch-002.jsonl, with the label under the key "verdict": {"id": "<item id>", "verdict": "<label>", "reason":
"<one sentence>"} plus any fields the rubric adds.

## Items

### id: W4-C10#7ff74a0d8a

- **cid:** W4-C10
- **claim:** In context-augmented BERT/RoBERTa rescoring, the authors conclude that local context of about 20 nearby words has the highest impact.
- **quote:** Therefore, we expect that local context (nearby 20 words) has the highest impact on LLM rescoring.
- **judges_said:** Quote says the authors 'expect' it; the claim strengthens this to 'conclude'.
- **window:**  5.1 8.4 +context 0.15 5.2 8.5 roberta-base 0 20 5.0 8.5 +finetune +context 0.15 5.0 8.4 +finetune 20 10 5.0 8.4 bert-large (uncased) 0.10 5.2 8.7
  80 40 5.0 8.4 +scratch 0.15 5.2 8.7 +finetune 0.20 5.1 8.4 +context 0.10 5.1 8.6 +finetune +context 0.15 5.1 8.3 roberta-large 0.10 5.1 8.6 +scratch 0.10 5.2
  8.6 +finetune 0.15 5.0 8.5 +context 0.15 5.1 8.4 +finetune +context 0.15 5.0 8.4 oracle (100-best)-1.7 2.8 for ch in the best case. with a larger budget of
  100-best hypotheses, additional wer reduction of 0.1 is achieved for both swb and ch. this is a promising result for llm-based rescoring with a very
  competitive asr baseline. we can also verify that rescoring with bidirectional llms work out-of-the-box using the pretrained parameters. while models trained
  from scratch are also generally effective (+scratch), we observed consistent improvement when the models are rather finetuned from the pretrained parameters
  (+finetune). therefore, both general-domain pretraining and in-domain finetuning can be essential for llm rescoring. when context augmentation is conducted
  (+context), we observed consistent improvement in both pretrained and finetuned llms; in fact, the latter achieves the best performance in all cases
  (+finetune +context). this result indicates that context augmentation has a complementary benefit with both pretraining and in-domain finetuning. to further
  investigate the effect of context augmentation, we've also conducted the experiments with different context sizes, i.e. using the past (left) context only,
  future (right) context only, shorter (× 1 / 2 ) context size and longer (×2) context size. the results are shown in table 3 (base-size models only). from this
  experiment, we could verify that both the left and right context contribute to wer reduction. while longer (×2) context size improved rescoring in the case of
  bert-base, we actually observed competitive performance with shorter (× 1 / 2 ) context size across all models and sizes (base and large). therefore, we
  expect that local context (nearby 20 words) has the highest impact on llm rescoring. in summary, bidirectional (but not unidirectional) llm rescoring can be
  effective even on our competitive conformer-t baseline, and llms benefit from all steps of general pretraining, in-domain finetuning and context augmentation.
  5. analysis and discussions 5.1. lexical analysis in this section, we conduct a further analysis on how llm rescoring improves asr on our competitive
  baseline. in prior work, it has been reported that bidirectional llm rescoring improves asr in short utterances or at the earlier position of the utterances
  [9]. it's also reported that bidirectional llms are better at judging the linguistic acceptability (e.g. grammatical- ity) across a wide range of english
  phenomena [10, 33]. in contrast to prior work, we conduct a simple lexical analysis based on the word frequency and error type. to be specific, we first
  classify each asr error into the following word frequency classes (high, medium and low) defined based on the transcribed text of 2000 hours switchboard
  corpus: high frequency: the set of words w whose unigram probability is larger than 0.1 (p uni (w) 0.1) on switchboard. this class includes common pronouns,
  fillers and function words: e.g. i, you, who, um, well, guess, could, to, not, when. medium frequency: the set of words w whose unigram probability is 0.0001
  < p uni (w) ≤ 0.1 on switchboard. this class mainly includes the content words: e.g. listen, east, women, summer, brother, normal, laugh, initially. low
  frequency: the set of low frequency words that do not belong to either high or medium frequency class. this class includes rare words and named entities: e.g.
  firestone, realtor, threshold, worldly, unprofitable, whatev, lehigh. the high frequency class contains 138 words and comprises 70.5% of the switchboard
  corpus, while the medium frequency class contains 12,049 words and comprises 28.7% of switchboard. the low frequency class is long-tailed (≥ 35,602 words) but
  only comprises 0.8% of the corpus. in addition, we classify ea

### id: W4-C13#6867e56c0a

- **cid:** W4-C13
- **claim:** In G-SPIN, selecting the correction with an LLM significantly outperformed selecting the highest masked-LM-probability candidate in WER.
- **quote:** the LLM-based method significantly outperforms MLM-based selection in terms of WER and achieves notable improvements in SeMA score, while both
  methods yield comparable BERTScore.
- **judges_said:** 'highest masked-LM-probability candidate' is not in the quote, which says only 'MLM-based selection'.
- **window:** t is less sensitive to fine-grained lexical corrections and provides limited discriminative insight for asr error correction performance. methods
  en es te hi ------------- ---- ---- ---- ---- ---- ---- ---- ---- ---- ---- ---- ---- wer b. s. wer b. s. wer b. s. wer b. s. asr baseline 0.60 0.88 0.64 0.47
  0.89 0.72 0.57 0.91 0.80 0.47 0.89 0.78 docia 0.54 0.88 0.71 0.45 0.90 0.75 0.54 0.92 0.82 0.43 0.91 0.80 rllm-cf 0.39 0.91 0.80 0.36 0.91 0.81 0.44 0.92 0.87
  0.34 0.92 0.85 kg 0.37 0.91 0.82 0.35 0.91 0.81 0.42 0.92 0.87 0.36 0.92 0.84 g-spin (ours) 0.32 0.91 0.84 0.34 0.91 0.83 0.39 0.93 0.89 0.31 0.92 0.86 table
  1: wer ↓downarrow, bertscore (b.) ↑uparrow and semascore (s.) ↑uparrow comparison across languages. all scores lie between [0,1] figure 2: comarison of
  different selection methods with the corresponding performance metrics. refer to caption figure 3: ablation plot of value of kk vs wer. 4.5 ablation
  experiments effect of top-kk candidate selection. in figure 3, we analyze the impact of varying the number of top-kk candidate tokens retrieved from the gnn
  during decoding. we observe that for smaller values such as k=5k=5 and k=10k=10, the wer remains largely unchanged, indicating that the highest-confidence
  candidates produced by the gnn are already highly relevant and sufficient for effective correction. increasing the candidate pool to k=20k=20 results in
  further improvement, suggesting that some optimal corrections may lie slightly beyond the top-ranked candidates and become accessible with a larger search
  space. however, when k=30k=30, performance begins to degrade, likely due to the introduction of lower-quality or noisy candidates, which increase ambiguity
  during decoding and negatively affect candidate selection. mlm vs llm based selection. to evaluate contextual candidate selection, we compare our llm-based
  selection against an mlm-based baseline, where the candidate with the highest masked language model probability is chosen. as shown in figure 2, the llm-based
  method significantly outperforms mlm-based selection in terms of wer and achieves notable improvements in sema score, while both methods yield comparable
  bertscore. these results indicate that llm-based selection enables more effective context-aware disambiguation, leading to more accurate correction of asr
  errors beyond token-level likelihood estimation. languages hits@10 ↑uparrow hits@20 ↑uparrow auc ↑uparrow --------- ----------------- -----------------
  --------------- en 97.21 ±pm 0.65 99.02 ±pm 0.34 98.40 ±pm 0.30 es 98.71 ±pm 0.90 99.46 ±pm 0.68 98.90 ±pm 0.65 hi 95.57 ±pm 1.17 98.04 ±pm 0.93 96.66 ±pm
  1.05 te 95.96 ±pm 1.00 99.39 ±pm 0.22 96.38 ±pm 0.48 table 2: gnn training evaluation across languages. higher is better for all metrics (↑uparrow). gnn link
  prediction performance. from table 2, we observe that the gnn achieves strong performance across all languages on the link prediction task, as reflected by
  high hits@10, hits@20, and auc scores. these results indicate that the model effectively captures phonetic similarity and reliably connects phonemes with
  acoustically and articulatorily similar counterparts. for hindi and telugu, the scores are slightly lower compared to other languages, which can be attributed
  to higher phonetic variability and increased ambiguity in phoneme-token mappings. this motivates the use of a larger candidate pool during retrieval. in
  particular, selecting top-20 candidates from the gnn improves recall of correct phonetic matches, ensuring optimal correction candidates are included during
  downstream decoding and contextual re-ranking. 4.6 error analysis and qualitative behavior we perform a detailed error analysis to better understand the
  strengths and limitations of our proposed method, g-spin, across different categories of asr noise. for this analysis, we curate 200 samples for each error
  type from english audio and compute word error rate (wer) across different noise categories (see table 3). 4.6.1 substitution and phonetically similar errors
  our method is particularly effective at correcting substitution errors, especially those arising from phonetic ambiguity. this aligns with the d

### id: W4-C14#690d2b0c47

- **cid:** W4-C14
- **claim:** G-SPIN's evaluation data were built by injecting environmental and ambient noise into clean audio.
- **quote:** To create parallel noisy–clean pairs, we systematically injected pure environmental and ambient noise samples into the clean audio.
- **judges_said:** Quote says the noise was injected to create parallel noisy-clean pairs, not that these were the 'evaluation data'.
- **window:** hrm{llm}} maps the noisy sentence, faulty token, and candidate set to the most contextually appropriate correction. this llm-based selection stage
  serves as a semantic correction layer on top of the phonetic graph and mlm-based decoding, enabling robust recovery of contextually appropriate lexical forms
  from noisy asr outputs. an complete overview of our pipeline can be inferred through figure 1. 4 experiments 4.1 experimental setup we evaluate our method and
  baselines on gemma-3-4b-it team et al. (2025), a strong and budget-friendly multilingual model. for faulty words detection (cad) in step 1 and step 3
  mlm-based decoding, we use xlm-roberta for the mlm process conneau et al. (2020). for training of gnn, we used graphsage hamilton et al. (2017), for link
  prediction, we use mlp layers connecting to the final layer of gnn. below is the architectural setting for gnn in appendix 4. 4.2 baselines we compare our
  approach, g-spin, against several strong baselines for asr error correction. first, we evaluate against docia lyu et al. (2025), a contextual llm-based asr
  refinement framework that leverages document-level context to improve transcription consistency and correctness. second, we include rllm-cf fang et al.
  (2025b), a three-stage llm-based correction pipeline designed to reduce hallucinations and improve factual and contextual reliability in asr refinement. in
  addition to llm-based baselines, we also evaluate a graph-based baseline using the seed knowledge graph (kg) directly, without gnn retrieval. the baseline is
  a simple asr noisy output. we evaluate g-spin and baselines on 3 metrics: wer (word error rate), semascore (s.)(s.) sasindran et al. (2024), and bertscore
  (b.)(b.) zhang et al. (2020). furthermore, we evaluate gnn training on hits@10hits@10 and hits@20hits@20 and the auc score. 4.3 dataset and languages for our
  experimental setup, we use loquacious-set parcollet et al. (2025), which contains noisy and clean output, making it perfect for our use case. to create
  parallel noisy-clean pairs, we systematically injected pure environmental and ambient noise samples into the clean audio. the noise types and mixing process
  were designed to approximate realistic deployment conditions encountered in real-world asr scenarios. to ensure that the injected noise meaningfully impacted
  asr performance without excessively degrading the linguistic content we designed a validation protocol across multiple noise levels. specifically, we
  constructed a validation set spanning varying signal-to-noise ratios (snrs) and evaluated transcription quality using both word error rate (wer) and
  sema-score. in addition to these quantitative metrics, we performed manual inspection to verify: the noise induced plausible asr errors rather than arbitrary
  corruption, and the underlying semantic content of the utterances remained largely recoverable. we transcribe and translate audio for clean and noisy, we use
  seamless-m4t-v2-largeteam (2023). the languages we compare models are hi, en, es, and te. 4.4 results: table 1 shows that g-spin outperforms all baselines in
  terms of wer, demonstrating the effectiveness of our gnn-based candidate generation combined with llm-based contextual selection. g-spin also achieves the
  best sema score (s.)(s.), although the margin over competing methods is relatively small, indicating comparable semantic preservation across approaches. in
  contrast, bertscore (b.)(b.) shows minimal variation among methods, suggesting that it is less sensitive to fine-grained lexical corrections and provides
  limited discriminative insight for asr error correction performance. methods en es te hi ------------- ---- ---- ---- ---- ---- ---- ---- ---- ---- ---- ----
  ---- wer b. s. wer b. s. wer b. s. wer b. s. asr baseline 0.60 0.88 0.64 0.47 0.89 0.72 0.57 0.91 0.80 0.47 0.89 0.78 docia 0.54 0.88 0.71 0.45 0.90 0.75 0.54
  0.92 0.82 0.43 0.91 0.80 rllm-cf 0.39 0.91 0.80 0.36 0.91 0.81 0.44 0.92 0.87 0.34 0.92 0.85 kg 0.37 0.91 0.82 0.35 0.91 0.81 0.42 0.92 0.87 0.36 0.92 0.84
  g-spin (ours) 0.32 0.91 0.84 0.34 0.91 0.83 0.39 0.93 0.89 0.31 0.92 0.86 table 1: wer ↓downarr

### id: W4-C15#f8f32cf799

- **cid:** W4-C15
- **claim:** Phonetic search plus discriminative rescoring improved WER by 4.4% to 7.6% relative on popular-movie-title voice search benchmarks over competitive
  baselines.
- **quote:** We find that our approach improves word error rate between 4.4 and 7.6% relative on benchmarks of popular movie titles over a series of compet-
  itive baselines.
- **judges_said:** The method ('phonetic search plus discriminative rescoring') and 'voice search' are not named in the quote.
- **window:** url: https://www.isca-archive.org/interspeech2025/vangysel25interspeech.pdf content-type: application/pdf method: markit notes: converted with
  markit --- <!-- page 1 -- interspeech 2025 17-21 august 2025, rotterdam, the netherlands phonetically-augmented discriminative rescoring for voice search
  error correction 1 1 1 1 christophe van gysel, maggie wu, lyan verwimp, caglar tirkaz , 1 marco bertola, zhihong lei 2,∗ , youssef oualil1 1apple, usa; 2meta,
  usa {cvangysel, maggiewu, lverwimp, c tirkaz, marco bertola, youalil}@apple.com, leizh@meta.com abstract end-to-end (e2e) automatic speech recognition (asr)
  models are trained using paired audio-text samples that are expensive to obtain, since high-quality ground-truth data requires human annotators. voice search
  applications, such as digital media players, leverage asr to allow users to search by voice as opposed to an on-screen keyboard. however, recent or in-
  frequent movie titles may not be sufficiently represented in the e2e asr system's training data, and hence, may suffer poor recognition. in this paper, we
  propose a phonetic correction system that consists of (a) a phonetic search based on the asr model's output that generates phonetic alternatives that may not
  be considered by the e2e system, and (b) a rescorer component that combines the asr model recognition and the phonetic alternatives, and select a final system
  output. we find that our approach improves word error rate between 4.4 and 7.6% relative on benchmarks of popular movie titles over a series of compet- itive
  baselines. index terms: spoken entity correction, voice search, speech recognition, virtual assistants 1. introduction modern automatic speech recognition
  (asr) systems consist of an end-to-end (e2e) neural model that outputs transcribed text directly given audio as input. e2e asr models are trained using paired
  audio-text samples [1] that are expensive to obtain. digital media players allow users to playback digital con- tent (e.g., movies) on a television, and to
  search by voice through a virtual assistant (va) that uses asr to transcribe a spoken query into text [2, 3, 4]. movie catalogs offered by streaming services
  are extensive and grow significantly over time. in 2024, ∼18k new movies were added to the internet movie database (imdb) [5]. e2e asr systems can have dif-
  ficulty correctly recognizing entity names, such as movie titles, that are not well-represented in its paired training data- e.g., when a movie becomes
  popular after the training data cut-off date. take as an example the query "play pandorum", instructing the va to play the 2009 sci-fi/horror movie pandorum,
  ranked within the top-5k most popular movies on imdb in december 2024. since the phrase pandorum is not common in english, and the process of obtaining new
  data and retraining the model is expensive, the asr system misrecognizes the query as "play pandora"-instead instructing the va to launch the pandora music
  app. in addition to problems related to emerging entities, paired audio-text training data is often limited to the order of 100 mil- lion instances. while
  that may seem like an abundant amount work performed while at apple. of data, vas handle multiple query types (e.g., device control, web search). an analysis
  of the randomly sampled, representative and anonymized user interactions of a popular va deployed on digital media players in the u.s. shows that media
  catalog search makes up ∼12% of traffic. hence, under the assumption of 100m training samples, ∼12m of samples would contain media entity

### id: W4-C16#d44e44a565

- **cid:** W4-C16
- **claim:** On a manually tested subset of 500 English call-survey transcripts, a trigram plus word-embedding plus phonetic-encoding resolver fixed 60.3% of
  the targeted substitution errors.
- **quote:** We manually tested the app on a subset of 500 surveys for which we had verification data. Among these transcripts, the algorithm successfully
  resolved 60.3% of the errors of interest (95% CI [.469, .738]).
- **judges_said:** The quote does not mention 'English call-survey', the trigram/embedding/phonetic resolver, or 'substitution' errors.
- **window:** "and very consider it," where the selected candidate is considerate. the mis-transcribed word, as well as the concatenation of the mis-transcribed
  word and the following word, are compared against the phonetic encoding of every candidate. if there exits a highly probable exact homophone match, the match
  is suggested in place of the mis-transcribed word. token length is a parameter used to verify that the suggested replacement words are a reasonable length
  when compared to the mis-transcribed word. this parameter is important because some of the highest frequency words are function words and such words are high
  probability in many contexts. further, these words can have overlapping sounds with the mis-transcribed words. we want to ensure that short, function words
  are not suggested in place of content words. for this reason, we filter the candidate list for words that are at least .6x the length of the mis-transcribed
  word. we also filter for words that are probability.001 and vector similarity.001. these values can be thought of as hyper parameters and were approximated
  using a grid search. the resulting word list is a refined candidate list. we then sort the word suggestions based on three parameters: probability, vector
  similarity, and phonetic distance. an example of the structure of a candidate word list is displayed in table ii, for the test case "and very consider it."
  although the correct candidate, "considerate" does not have the highest probability or vector similarity, it has a phonetic distance of zero and is thus
  selected as the suggested replacement for the mis-transcribed word. v. evaluation results the algorithm is deployed in the form of a shiny web application1.
  in its current form, the app requires user interaction. the user inputs the previous two words, the candidate word, and the following word. it then generates
  word suggestion(s). as figure 2 demonstrates, the algorithm is successful when tested on the "consider it" vs. "considerate" example. we manually tested the
  app on a subset of 500 surveys for which we had verification data. among these transcripts, the algorithm successfully resolved 60.3% of the errors of
  interest (95% ci [.469, .738]). recall that we are not interested in resolving errors that involve the deletion of filler words or the dropping of grammatical
  endings. table iii shows examples of areas where the algorithm successfully recovered the correct utterance. the algorithm successfully suggests alternates
  beyond instances of homophone confusion. the algorithm not only 1 the shiny web app can be accessed here: https://jrhosier.shinyapps.io/transcript app/ <!--
  page 5 -- asrverifiedalgorithm's error resolution --------- she was very nice very polite very informal toshe was very nice very polite very
  informativeinformal to ! informative she was very healthyshe was very helpfulhealthy ! helpful i was really sad thank youi was really satisfied thank yousad !
  satisfied she was very lean in to work with meshe was very willing to work with melean in ! willing she was person to talk to and that's itshe was pleasant to
  talk to and that's itperson ! pleasant table iii: examples of the algorithm's error resolutions. fig. 2: preview of the interface of the web app. searches for
  probable homophones, but also suggests other probable words with overlapping phonemes. this flexibility allows the algorithm to catch instances such as
  "healthy" ! "helpful" as these two words, while not homophonous, do share sounds. there are many such instances where an algorithm that relied solely on
  homophony would fail. there are, however, instances of replacement errors that the algorithm cannot resolve. those errors largely fall in four categories: 1)
  low probability replacement words, 2) highly dissimilar replacement words, 3) incomplete sentences, and 4) extremely dissimilar words. examples of each of
  these errors are displayed in table iv. the algorithm at times fails to suggest words that are lower probability than the mis-transcribed word, particularly
  when the words are not exact homophones as in the case of "efficient"! "sufficient". the word "efficient" is high frequency across the dataset, and is highly
  probable

### id: W4-C17#0120aab9f3

- **cid:** W4-C17
- **claim:** The call-transcript resolver did not detect errors itself; the user had to enter the context words and the suspected word.
- **quote:** The user inputs the previous two words, the candidate word, and the following word.
- **judges_said:** The quote shows the user inputs words, but not that the resolver 'did not detect errors itself'.
- **window:**  of the data pipeline and algorithm components. candidateprobabilityvectorphonetic ------------ tokensimilaritydistance professional0.0530.003075
  very0.0530.00245 concise0.0013.00183 considerate0.00160.00280 table ii: candiate list for "and very consider it," where the selected candidate is considerate.
  the mis-transcribed word, as well as the concatenation of the mis-transcribed word and the following word, are compared against the phonetic encoding of every
  candidate. if there exits a highly probable exact homophone match, the match is suggested in place of the mis-transcribed word. token length is a parameter
  used to verify that the suggested replacement words are a reasonable length when compared to the mis-transcribed word. this parameter is important because
  some of the highest frequency words are function words and such words are high probability in many contexts. further, these words can have overlapping sounds
  with the mis-transcribed words. we want to ensure that short, function words are not suggested in place of content words. for this reason, we filter the
  candidate list for words that are at least .6x the length of the mis-transcribed word. we also filter for words that are probability.001 and vector
  similarity.001. these values can be thought of as hyper parameters and were approximated using a grid search. the resulting word list is a refined candidate
  list. we then sort the word suggestions based on three parameters: probability, vector similarity, and phonetic distance. an example of the structure of a
  candidate word list is displayed in table ii, for the test case "and very consider it." although the correct candidate, "considerate" does not have the
  highest probability or vector similarity, it has a phonetic distance of zero and is thus selected as the suggested replacement for the mis-transcribed word.
  v. evaluation results the algorithm is deployed in the form of a shiny web application1. in its current form, the app requires user interaction. the user
  inputs the previous two words, the candidate word, and the following word. it then generates word suggestion(s). as figure 2 demonstrates, the algorithm is
  successful when tested on the "consider it" vs. "considerate" example. we manually tested the app on a subset of 500 surveys for which we had verification
  data. among these transcripts, the algorithm successfully resolved 60.3% of the errors of interest (95% ci [.469, .738]). recall that we are not interested in
  resolving errors that involve the deletion of filler words or the dropping of grammatical endings. table iii shows examples of areas where the algorithm
  successfully recovered the correct utterance. the algorithm successfully suggests alternates beyond instances of homophone confusion. the algorithm not only 1
  the shiny web app can be accessed here: https://jrhosier.shinyapps.io/transcript app/ <!-- page 5 -- asrverifiedalgorithm's error resolution --------- she was
  very nice very polite very informal toshe was very nice very polite very informativeinformal to ! informative she was very healthyshe was very helpfulhealthy
  ! helpful i was really sad thank youi was really satisfied thank yousad ! satisfied she was very lean in to work with meshe was very willing to work with
  melean in ! willing she was person to talk to and that's itshe was pleasant to talk to and that's itperson ! pleasant table iii: examples of the algorithm's
  error resolutions. fig. 2: preview of the interface of the web app. searches for probable homophones, but also suggests other probable words with overlapping
  phonemes. this flexibility allows the algorithm to catch instances such as "healthy" ! "helpful" as these two words, while not homophonous, do share sounds.
  there are many such instances where an algorithm that relied solely on homophony would fail. there are, however, instances of replacement errors that the
  algorithm cannot resolve. those errors largely fall in four categories: 1) low probability replacement words, 2) highly dissimilar replacement words, 3)
  incomplete sentences, and 4) extremely dis

### id: W4-C20#806becee29

- **cid:** W4-C20
- **claim:** Dynamic INT8 quantization shrank TinyBERT-4L from 55 MB to 41 MB with negligible latency change.
- **quote:** TinyBERT-4L + INT8 achieves 86.9% F1 at 41 MB (25% size reduction from 55 MB) with negligible latency change.
- **judges_said:** Quote does not say the INT8 quantization was 'dynamic'.
- **window:** s across all three datasets. table i: benchmark results across three fault detection datasets. best result per dataset in bold. mobilebert failed
  to converge on all datasets (see section iv-c). model c-mapss secom uci-pm size cpu lat. params
  ------------------------------------------------------------------------------------------------------------ ------- ------ ------ ----- -------- ------ f1
  (%) f1 (%) f1 (%) (mb) (ms) (m) traditional ml rf-200 87.3 0.0 58.0 17.3 0.016 - xgboost 87.9 0.0 83.3 0.5 0.002 - svm 81.6 8.0 42.9 0.5 0.15 - lr 83.0 13.6
  24.2 0.001 0.0001 - lightweight transformers (fp32) distilbert 87.6 0.0 48.7 255 138 66.9 tinybert-6l 87.9 0.0 35.2 255 133 67.0 tinybert-4l 87.8 0.0 0.0 55
  18 14.3 mobilebert 0.0 0.0 0.0 94 108 24.6 transformers with weighted loss (fp32) distilbertw 86.4 12.7 50.0 255 145 66.9 tinybert-6lw 86.8 0.0 41.5 255 141
  67.0 tinybert-4lw 86.1 0.0 37.2 55 18 14.3 quantized (int8 dynamic) distilbert + int8 85.8 0.0 50.7 132 107 66.9 tinybert-4l + int8 86.9 0.0 15.4 41 17 14.3
  adaptive pipeline adaptive† 87.6 12.7 50.0 55∗ 19.5∗ - †tinybert-4l (int8) triage + distilbert expert. ∗effective size/latency; 97.9% handled by triage on
  c-mapss. iv-b key findings finding 1: on well-separated data, transformers match but do not exceed traditional ml. on c-mapss, the best transformer
  (tinybert-6l, 87.9% f1) exactly matches xgboost (87.9% f1). however, xgboost achieves this with a 0.5 mb model and 0.002 ms latency, compared to 255 mb and
  133 ms for tinybert-6l - a 510×times size difference and 66,500×times latency difference. for clean tabular sensor data, traditional ml remains the practical
  choice. finding 2: tinybert-4l offers the best transformer deployment profile. at 14.3m parameters, 55 mb, and 18 ms cpu latency, tinybert-4l achieves 87.8%
  f1 on c-mapss - within 0.1% of the best transformer while being 4.6×times smaller and 7.4×times faster than distilbert. finding 3: int8 quantization preserves
  accuracy with meaningful size reduction. tinybert-4l + int8 achieves 86.9% f1 at 41 mb (25% size reduction from 55 mb) with negligible latency change.
  distilbert + int8 reduces from 255 mb to 132 mb (48% reduction) with 1.8% f1 loss. finding 4: the adaptive pipeline optimizes latency without sacrificing
  accuracy. on c-mapss, the adaptive pipeline (tinybert-4l int8 triage + distilbert expert, τ=0.7tau=0.7) achieves 87.6% f1 while routing 97.9% of samples
  through the lightweight triage model. the resulting average latency of 19.5 ms is 7×times faster than standalone distilbert, with only 2.1% of samples
  requiring the more expensive expert. finding 5: extreme class imbalance defeats both paradigms. on secom (6.6% defective), the best f1 across all methods was
  13.6% (logistic regression with balanced class weights). transformers performed similarly poorly, with distilbert reaching 12.7% f1 only after adding weighted
  cross-entropy loss. on uci-pm (3.4% failure), xgboost significantly outperformed transformers (83.3% vs. 50.0% f1), suggesting gradient boosting handles
  moderate imbalance in low-dimensional tabular data more effectively. iv-c mobilebert failure analysis mobilebert scored 0% f1 across all datasets and training
  configurations (standard and weighted loss, learning rates 2e-5 to 5e-5, 5-8 epochs). the model consistently predicted the majority class for all samples. we
  attribute this to mobilebert's inverted bottleneck architecture, which was designed for natural language token sequences rather than serialized numerical
  data. the bottleneck layers may discard fine-grained numerical information critical for fault classification. this finding demonstrates that architectural
  innovations designed for nlp do not automatically transfer to non-nlp domains. iv-d compression-accuracy pareto analysis figure 1 illustrates the model size
  vs. f1-score tradeoff on c-mapss. the pareto-efficient configurations are: (1) lr at 0.001 mb / 83.0% f1 for minimal footprint, (2) xgboost at 0.5 mb / 87.9%
  f1 for best efficiency, and (3) tinybert-4l at 55 mb / 87.8% f1 for transformer-based deployment. notably, no transformer configur

### id: W4-C21#891f892bd5

- **cid:** W4-C21
- **claim:** Dynamic INT8 quantization reduced DistilBERT from 255 MB to 132 MB with a 1.8% F1 loss.
- **quote:** DistilBERT + INT8 reduces from 255 MB to 132 MB (48% reduction) with 1.8% F1 loss.
- **judges_said:** Quote does not say the INT8 quantization was 'dynamic'.
- **window:**  dataset in bold. mobilebert failed to converge on all datasets (see section iv-c). model c-mapss secom uci-pm size cpu lat. params
  ------------------------------------------------------------------------------------------------------------ ------- ------ ------ ----- -------- ------ f1
  (%) f1 (%) f1 (%) (mb) (ms) (m) traditional ml rf-200 87.3 0.0 58.0 17.3 0.016 - xgboost 87.9 0.0 83.3 0.5 0.002 - svm 81.6 8.0 42.9 0.5 0.15 - lr 83.0 13.6
  24.2 0.001 0.0001 - lightweight transformers (fp32) distilbert 87.6 0.0 48.7 255 138 66.9 tinybert-6l 87.9 0.0 35.2 255 133 67.0 tinybert-4l 87.8 0.0 0.0 55
  18 14.3 mobilebert 0.0 0.0 0.0 94 108 24.6 transformers with weighted loss (fp32) distilbertw 86.4 12.7 50.0 255 145 66.9 tinybert-6lw 86.8 0.0 41.5 255 141
  67.0 tinybert-4lw 86.1 0.0 37.2 55 18 14.3 quantized (int8 dynamic) distilbert + int8 85.8 0.0 50.7 132 107 66.9 tinybert-4l + int8 86.9 0.0 15.4 41 17 14.3
  adaptive pipeline adaptive† 87.6 12.7 50.0 55∗ 19.5∗ - †tinybert-4l (int8) triage + distilbert expert. ∗effective size/latency; 97.9% handled by triage on
  c-mapss. iv-b key findings finding 1: on well-separated data, transformers match but do not exceed traditional ml. on c-mapss, the best transformer
  (tinybert-6l, 87.9% f1) exactly matches xgboost (87.9% f1). however, xgboost achieves this with a 0.5 mb model and 0.002 ms latency, compared to 255 mb and
  133 ms for tinybert-6l - a 510×times size difference and 66,500×times latency difference. for clean tabular sensor data, traditional ml remains the practical
  choice. finding 2: tinybert-4l offers the best transformer deployment profile. at 14.3m parameters, 55 mb, and 18 ms cpu latency, tinybert-4l achieves 87.8%
  f1 on c-mapss - within 0.1% of the best transformer while being 4.6×times smaller and 7.4×times faster than distilbert. finding 3: int8 quantization preserves
  accuracy with meaningful size reduction. tinybert-4l + int8 achieves 86.9% f1 at 41 mb (25% size reduction from 55 mb) with negligible latency change.
  distilbert + int8 reduces from 255 mb to 132 mb (48% reduction) with 1.8% f1 loss. finding 4: the adaptive pipeline optimizes latency without sacrificing
  accuracy. on c-mapss, the adaptive pipeline (tinybert-4l int8 triage + distilbert expert, τ=0.7tau=0.7) achieves 87.6% f1 while routing 97.9% of samples
  through the lightweight triage model. the resulting average latency of 19.5 ms is 7×times faster than standalone distilbert, with only 2.1% of samples
  requiring the more expensive expert. finding 5: extreme class imbalance defeats both paradigms. on secom (6.6% defective), the best f1 across all methods was
  13.6% (logistic regression with balanced class weights). transformers performed similarly poorly, with distilbert reaching 12.7% f1 only after adding weighted
  cross-entropy loss. on uci-pm (3.4% failure), xgboost significantly outperformed transformers (83.3% vs. 50.0% f1), suggesting gradient boosting handles
  moderate imbalance in low-dimensional tabular data more effectively. iv-c mobilebert failure analysis mobilebert scored 0% f1 across all datasets and training
  configurations (standard and weighted loss, learning rates 2e-5 to 5e-5, 5-8 epochs). the model consistently predicted the majority class for all samples. we
  attribute this to mobilebert's inverted bottleneck architecture, which was designed for natural language token sequences rather than serialized numerical
  data. the bottleneck layers may discard fine-grained numerical information critical for fault classification. this finding demonstrates that architectural
  innovations designed for nlp do not automatically transfer to non-nlp domains. iv-d compression-accuracy pareto analysis figure 1 illustrates the model size
  vs. f1-score tradeoff on c-mapss. the pareto-efficient configurations are: (1) lr at 0.001 mb / 83.0% f1 for minimal footprint, (2) xgboost at 0.5 mb / 87.9%
  f1 for best efficiency, and (3) tinybert-4l at 55 mb / 87.8% f1 for transformer-based deployment. notably, no transformer configuration pareto-dominates
  xgboost on this dataset, as xgboost achieves equivalent accu

### id: W4-C22#4b17827927

- **cid:** W4-C22
- **claim:** The benchmark measured single-sample CPU latency averaged over 50-100 runs with warmup on a Colab CPU, not on dedicated hardware.
- **quote:** CPU inference latency (single-sample, averaged over 50–100 runs with warmup), measured on both T4 GPU and Colab CPU.
- **judges_said:** The quote says latency was measured on both a T4 GPU and a Colab CPU; 'not on dedicated hardware' is not stated.
- **window:** m seed 42). features were standardized using training set statistics. iii-b model configurations iii-b1 traditional baselines - • random forest
  (rf-200): 200 trees, max depth 20, balanced class weights. - • xgboost: 200 rounds, max depth 6, learning rate 0.1, scaleposweight=10. - • svm: rbf kernel,
  balanced class weights, max 10,000 iterations. - • logistic regression (lr): l2 regularization, balanced class weights, max 2,000 iterations. iii-b2
  lightweight transformers - • distilbert [8]: 66.9m parameters, 6 layers, 768 hidden size. - • tinybert-6l [9]: 67.0m parameters, 6 layers, 768 hidden size. -
  • tinybert-4l [9]: 14.3m parameters, 4 layers, 312 hidden size. - • mobilebert [10]: 24.6m parameters, bottleneck architecture. transformers were fine-tuned
  for 5 epochs (initial run) and 7-8 epochs with weighted cross-entropy loss (fix run), using learning rates of 2e-5 to 5e-5, batch size 32, and warmup of 100
  steps on an nvidia t4 gpu. iii-b3 quantized variants we apply dynamic int8 quantization (pytorch quantizedynamic) to fine-tuned distilbert and tinybert-4l,
  targeting all linear layers. iii-c input representation we convert tabular sensor data to text by serializing feature name-value pairs: featurename:value
  featurename:value ... (up to 20 features, truncated to 128 tokens). this leverages pretrained language representations without architecture modifications.
  iii-d adaptive inference pipeline we propose a two-stage inference approach: 1. 1. stage 1 (triage): quantized tinybert-4l (int8) processes all inputs. if max
  class probability ≥τgeqtau, the prediction is accepted. 2. 2. stage 2 (expert): inputs with confidence below τtau are forwarded to the full-precision
  distilbert model. we evaluate τ∈{0.6,0.65,0.7,0.75,0.8,0.85,0.9,0.95}tauin{0.6,0.65,0.7,0.75,0.8,0.85,0.9,0.95} and select the threshold maximizing f1 on the
  test set. iii-e evaluation protocol accuracy: precision, recall, f1-score (primary), and auc-roc. efficiency: model size in mb (parameter memory), cpu
  inference latency (single-sample, averaged over 50-100 runs with warmup), measured on both t4 gpu and colab cpu. iv experiments and results iv-a main results
  table i presents results across all three datasets. table i: benchmark results across three fault detection datasets. best result per dataset in bold.
  mobilebert failed to converge on all datasets (see section iv-c). model c-mapss secom uci-pm size cpu lat. params
  ------------------------------------------------------------------------------------------------------------ ------- ------ ------ ----- -------- ------ f1
  (%) f1 (%) f1 (%) (mb) (ms) (m) traditional ml rf-200 87.3 0.0 58.0 17.3 0.016 - xgboost 87.9 0.0 83.3 0.5 0.002 - svm 81.6 8.0 42.9 0.5 0.15 - lr 83.0 13.6
  24.2 0.001 0.0001 - lightweight transformers (fp32) distilbert 87.6 0.0 48.7 255 138 66.9 tinybert-6l 87.9 0.0 35.2 255 133 67.0 tinybert-4l 87.8 0.0 0.0 55
  18 14.3 mobilebert 0.0 0.0 0.0 94 108 24.6 transformers with weighted loss (fp32) distilbertw 86.4 12.7 50.0 255 145 66.9 tinybert-6lw 86.8 0.0 41.5 255 141
  67.0 tinybert-4lw 86.1 0.0 37.2 55 18 14.3 quantized (int8 dynamic) distilbert + int8 85.8 0.0 50.7 132 107 66.9 tinybert-4l + int8 86.9 0.0 15.4 41 17 14.3
  adaptive pipeline adaptive† 87.6 12.7 50.0 55∗ 19.5∗ - †tinybert-4l (int8) triage + distilbert expert. ∗effective size/latency; 97.9% handled by triage on
  c-mapss. iv-b key findings finding 1: on well-separated data, transformers match but do not exceed traditional ml. on c-mapss, the best transformer
  (tinybert-6l, 87.9% f1) exactly matches xgboost (87.9% f1). however, xgboost achieves this with a 0.5 mb model and 0.002 ms latency, compared to 255 mb and
  133 ms for tinybert-6l - a 510×times size difference and 66,500×times latency difference. for clean tabular sensor data, traditional ml remains the practical
  choice. finding 2: tinybert-4l offers the best transformer deployment profile. at 14.3m parameters, 55 mb, and 18 ms cpu latency, tinybert-4l achieves 87.8%
  f1 on c-mapss - within 0.1% of the best transformer while being 4.6×times smaller and 7.4×times faster than distilbert. finding 3:

### id: W4-C23#83de801fd3

- **cid:** W4-C23
- **claim:** ELECTRA's discriminator is pretrained to predict, for every input token, whether it was replaced by a plausible generator sample.
- **quote:** we train a discriminative model that predicts whether each token in the corrupted input was replaced by a generator sample or not.
- **judges_said:** 'plausible' generator samples and 'for every input token' pretraining framing are added.
- **window:** url: https://arxiv.org/abs/2003.10555 content-type: text/markdown method: arxiv notes: fetched via arxiv api --- electra: pre-training text
  encoders as discriminators rather than generators authors: kevin clark, minh-thang luong, quoc v. le, christopher d. manning published: 2020-03-23 categories:
  cs.cl arxiv: 2003.10555 --- abstract masked language modeling (mlm) pre-training methods such as bert corrupt the input by replacing some tokens with [mask]
  and then train a model to reconstruct the original tokens. while they produce good results when transferred to downstream nlp tasks, they generally require
  large amounts of compute to be effective. as an alternative, we propose a more sample-efficient pre-training task called replaced token detection. instead of
  masking the input, our approach corrupts it by replacing some tokens with plausible alternatives sampled from a small generator network. then, instead of
  training a model that predicts the original identities of the corrupted tokens, we train a discriminative model that predicts whether each token in the
  corrupted input was replaced by a generator sample or not. thorough experiments demonstrate this new pre-training task is more efficient than mlm because the
  task is defined over all input tokens rather than just the small subset that was masked out. as a result, the contextual representations learned by our
  approach substantially outperform the ones learned by bert given the same model size, data, and compute. the gains are particularly strong for small models;
  for example, we train a model on one gpu for 4 days that outperforms gpt (trained using 30x more compute) on the glue natural language understanding
  benchmark. our approach also works well at scale, where it performs comparably to roberta and xlnet while using less than 1/4 of their compute and outperforms
  them when using the same amount of compute.

### id: W4-C25#e4516c480a

- **cid:** W4-C25
- **claim:** Phone confusion probabilities for the phonetic search were learned by aligning ASR phonetic hypotheses with ground-truth transcriptions and
  counting confusions.
- **quote:** are learned by aligning phonetic hypothesis and ground-truth transcriptions and estimating the confusion probabilities directly from the alignment
- **judges_said:** The quote fragment does not name 'phone confusion probabilities' or 'counting' confusions.
- **window:** tic transcription o. take as an example the query "sherlock holmes" with ipa pronunciation ""s 3 :r l 6 k "h o✡ m z", and the asr system's
  recognized pronunciation ""s 3 :r h a m z" corresponding to the transcription "sherhams". in this case there would have been 3 deletions ("l 6 k") and 2
  substitutions ("h → h, o✡ → a). 2.1.1. hidden markov model fig. 1 depicts a single step in our hmm. the phonetic lm that makes up part of the hidden states of
  the hmm is obtained through the dynamic composition [23, 24] of (a) a unigram lexicon finite state transducer (fst) [25], l, that maps with phonetic units as
  input and words as output, and (b) a word-based finite state acceptor (fsa) [25], g, that assigns a probability to a word sequence. the transition
  probabilities between states in lg corre- spond to the lm probabilities, with the word-level probability mass in l distributed across phonetic states through
  weight pushing [25]. after exploring an arc in the phonetic lm label with phonetic unit p ∈ p, we reach an emitting state with emission probability
  distribution p (o ∣ p) (§2.1.2) where o ∈ p ̄ with p ̄ = p ∪ {ε}. we allow to emit ε to support deletions, i.e., the observation is missing phone p that
  occurs in the phonetic lm. when o ∈ p, the emission probability represents the similarity between the observed phone o and the phone p that occurs within the
  lm, and models identity or substitution operations. to support insertions, i.e., phones that occur in the observation and are unlikely under the phonetic lm,
  we prefix ev- ery state in lg with a sub-graph i that leads to an emitting state with probability p ins and with probability 1 -p ins to its corresponding
  state in lg. the emitting state in i has emission probability distribution p (o ∣ ε), allowing the hmm to accept observations without traversing arcs in the
  phonetic lm (lg). 2.1.2. phonetic confusion, deletion and insertion the emission probabilities p (o ∣ o ' ) with o,o ' ∈ p ̄ and insertion probability p ins
  are learned by aligning phonetic hypothesis and ground-truth transcriptions and estimating the confusion probabilities directly from the alignment [22]. for a
  set of development utterances u ∈ u, we obtain phonetic transcription o u from our asr system (§3.1) ' and align them to ground-truth phonetic transcription o
  u using needleman-wunsch (nw) [26], resulting in the multiset of alignment pairs a (u) = {(o i ,o ' i )} i between the two sequences with mini- mal edit
  distance. symbols in o u that cannot be matched to any symbol in o ' u , or vice versa, are aligned with ε (i.e., the gap symbol in the nw algorithm). we
  subsequently count the occurrence of alignment pairs across all utterances of u. let count (o,o ' ) denote the occurrence of pair (o,o ' ) in multiset a (u)=⋃
  u ∈ua (u), then we have: ' ' count (o,o) ∑ p ∈p ̄count (p,ε) p (o ∣ o) = ' , p ins = ∑ p ∈p ̄count (p,o) ∣a (u)∣ where ∣a (u)∣ is the number of alignment
  pairs across all utterances of u. 2.1.3. alternative generation we generate an m-best list of phonetic alternatives after the primary asr recognition process
  ends, by selecting the phonetic transcription from the asr n-best with the largest likelihood under the monophone am, and subsequently running viterbi
  decoding [27] on the hmm described above. the benefit of <!-- page 3 -- table 1: overview of mathematical notation and features used during rescoring. (a)
  legend of notation. notation description k combined number of top-hypotheses from the primary asr process (top-n) and ptt (top-m) h ∗top-1 hypothesis of the
  asr process ✶ (⋅) indicator function, evaluates to 1 if expression is true and 0 otherwise z (⋅) z-score normalization function applied over the hypotheses in
  the combined k-best list cphon(h ∣ h∗) phonetic distance (§2.1.2) of hypothesis h w.r.t. h∗ ∣phone (h)∣ phone length of hypothesis h provided by
  force-alignment with monophone am cac(h) acoustic cost of hypothesis h through force-alignment with monophone am p (h ∣ ck) lm probability of hypothesis h
  under component ck pinterp(h) interpolated lm probability of hyp. h using dynamic weights that maximize the prob. of the k hypot

### id: W4-C26#0b9d1fadb8

- **cid:** W4-C26
- **claim:** The CMU AI Repository hosts a list of General American English homophones based on Townsend's 1975 Handbook of Homophones.
- **quote:** This list is based on the book "Handbook of Homophones" by William Cameron Townsend, 1975.
- **judges_said:** The quote states only the Townsend basis; 'General American English homophones' is absent.
- **window:** url: https://www.cs.cmu.edu/afs/cs/project/ai-repository/ai/areas/speech/database/homofonz/0.html content-type: text/html method: native --- ---
  title: "package: areas/speech/database/homofonz/" --- --- cmu artificial intelligence repository home info search faqs repository root --- homophones: list of
  homophones in general american english areas/speech/database/homofonz/ this directory contains a list of homophones in "general american english". homophones
  are words that "sound the same" but are spelled differently. for example, "bear" and "bare" are homophones, but "bear" (noun) and "bear" (verb) are not. this
  list is based on the book "handbook of homophones" by william cameron townsend, 1975. origin: svr-ftp.eng.cam.ac.uk:/comp.speech/data/ [129.169.24.20] ---
  version: 1.01 (17-may-94) copying: use, copying, modification, and redistribution permitted. additions welcome. cd-rom: prime time freeware for ai, issue 1-1
  contact: evan antworth summer institute of linguistics 7500 w. camp wisdom road dallas, tx 75236 usa tel: 214-709-3346, -2418 fax: 214-709-2433 keywords:
  authors!antworth, homophones, speech recognition!databases, speech synthesis!databases references: ? --- last web update on mon feb 13 10:28:14 1995
  ai.repository@cs.cmu.edu

### id: W4-C30#3f67d3b378

- **cid:** W4-C30
- **claim:** Raising the magnitude threshold to 100 almost entirely eliminated false alarms while missing about 8% of real-word errors.
- **quote:** The chart also shows that e.g. with a value of 100, we could almost entirely eliminate false alarms and only miss about 8% of RWSEs.
- **judges_said:** The quote's hypothetical 'we could almost entirely eliminate' and unnamed 'value of 100' become an actual result for a 'magnitude threshold'.
- **window:** ysis above, it is likely that confusion sets like {county,country} are rather difficult, while we might be able to give near perfect feedback for
  others. note that when going from unbalanced to the balanced dataset, the false-alarm rate increased an order of magnitude from .001 to .011 indicating that
  the less common confusion sets are more difficult on average. in figure 2, we show false-alarm rate and miss rate for all confusion sets. results for specific
  confusion sets may deviate from the average quite a bit. for example, there are confusion sets with no false alarms like {begin, being}, but also {word, <!--
  page 6 -- figure 2: comparison between false-alarm rate and miss rate on news-balanced for all confusion sets. addi- tional vertical lines show the averages
  over all confusion sets. grey bars show values below the average, blue/red bars show above average values. <!-- page 7 -- figure 3: trade-off between
  false-alarm rate (lower curve) vs. miss rate (upper curve) based on the threshold parameter μ on the news-balanced dataset. the intersections of the plot
  lines with the vertical, gray line indicate the results of the rwse detection on the news-balanced dataset as presented in table 2. world} with a rate
  three-times the average. we see a similar picture for miss rates: {weed, wheat} stands out with over 20% missed instances. 5.3 threshold factor when designing
  our detection method, we have somewhat arbitrarily selected a factor of 10 (one order of magnitude) for the μ threshold. remember that it controls how much
  more likely a word from the confusion set must be to be considered as a replacement for the original word. we now analyze this choice by computing false-alarm
  rate and miss rate for different values of μ on all instances of the news-balanced dataset. figure 3 shows the resulting trade-off. interestingly, our
  intuitive choice of 10 is already a sensible one striking a good balance between missing out on detection and producing too many false alarms. the chart also
  shows that e.g. with a value of 100, we could almost entirely eliminate false alarms and only miss about 8% of rwses. 5.4 results on educational data the
  18,984 sentences extracted from the clc-fce dataset triggered 364 alarms, which we manually annotate. we discard 31 ambiguous instances, where we either would
  need more context (especially {county,country} cases), the learner language allows for multiple interpretations, or another word outside of the confusion set
  is more likely. the latter category includes several cases of "your [yours] sincerely", as well as "than [thank] you " and "witch [with] np". here, it is
  important to remember that our confusion sets are dynamically configurable, which means that a teacher can, when seeing a mistake like this, augment the
  {which, witch} confusion set into {which, witch, with} depending on whether they consider this confusion to be pedagogically relevant at this point. of the
  remaining 323 instances, 34 are wrong which results in a false-alarm rate of .105. look- ing into specific confusion sets, we find that all 14 {quiet,quite}
  instances are correctly identified which is in line with the rates determined on the news-balanced dataset (cf. figure 2). the same is true for {than,then},
  {things,thinks}, {whether,weather}, and {weak,week}. so even if the news dataset underestimate the absolute error rates, it seems to be a good estimate of
  relative confusion set difficulty. however they are also counter-examples.10 {their,there,they} is an easy confusion set in the news datasets, but in the
  educational instances it is quite hard. 6 conclusion in this paper, we tackle the problem of detecting real-word spelling errors in learner text. for that
  purpose, we present a modern transformer-based implementation with dynamically configurable confusion sets. we show that our implementation is at least as
  accurate as earlier approaches when evaluated on news data and when applied on synthetic error data. our experiments also reveal that learner data is more
  challenging, but that with our configu- ration 89% of alarms correctly identify an rwse. our an

### id: W4-C32#deeab35ac3

- **cid:** W4-C32
- **claim:** On naturally occurring real-word errors mined from Wikipedia, both false alarms and misses were an order of magnitude higher than on the news data.
- **quote:** False alarms and misses increase by one order of magnitude on the datasets of documented RWSEs from WIKIpedia.
- **judges_said:** The comparison baseline 'than on the news data' and 'naturally occurring ... mined' are not in the quote.
- **window:** ory. the dataset is quite small and some of their confusion sets do not match our rwse definition (e.g. containing sin- gular/plural of the same
  noun). we decided to also use the german version of the dataset in addition to the english one. we manually cleaned both versions and arrive at 49 english
  sentences (wiki-en) and 30 german sentences (wiki-de).8 finally, we are using as educational texts the 1,244 exam scripts from the clc-fce corpus
  (yannakoudakis et al., 2011) from which we extract 18,984 sentences. 4.3 evaluation metrics model performance was evaluated based on two different
  classification metrics: false-alarm rate (or false positive rate) and miss rate (or false negative rate). false-alarm rate is computed as the ratio of
  false-alarms to all ground truth negatives which are equal to all detection instances assuming that the dataset is error-free. in the news datasets, we just
  take the original sentences, which we consider to be almost rwse-free. in the wiki datasets, we know all rwse instances and create the corrected versions. in
  the educational dataset, we have no way of knowing a-priori where to find rwses, so we manually evaluate all triggered detection instances 8for german
  language texts, we used the multilingual vari- ant google/bert-base-multilingual-cased and the confusion sets defined by zesch (2012). to determine real false
  alarms. regarding missed rwse detections, we take the synthetic part of the news dataset, i.e. the news sentences where we introduced mistakes, and compute
  the miss rate as the number of instances where the original word is not selected divided by the to- tal number of all synthetic instances. in the wiki
  dataset, we do the same with the naturally occurring errors. in the educational dataset, we cannot easily compute miss rate as this would require a full
  normalization. 5 results & discussion table 2 provides an overview of the high-level re- sults. we generally see very low false-alarm and miss rates on the
  news datasets. false alarms and misses increase by one order of magnitude on the datasets of documented rwses from wikipedia. also on the educational dataset,
  the false-alarm rate increases about 100-fold compared to the news dataset (from .001 to .107). however, we still consider such false alarm rates acceptable
  as about 90% of rwses are correctly identified, for which we then can provide feedback. it is hard to compare our results with previous results, as the
  originally used synthetic datasets are not available, different confusion sets were used, and results depend much on parameter choice (especially our
  magnitude parameter μ). carlson et al. (2001) report results on synthetic data for different prediction thresholds that serve a similar purpose as our
  parameter μ. they report a 'performance' (which we interpret as accuracy) of .981 for 19 highly frequent confusion sets, and .973 for a larger set of 265
  confusion sets. converting our metrics into accuracy, we obtain on the news dataset an accuracy of .965 (for our 52 confusion sets and μ = 10), which is in
  the same ballpark but as dis- cussed above not directly comparable. <!-- page 5 -- false seems appropriate, so we do not count this as a no alarm actual miss
  noalarmactualmiss ------------------ datasetrwseraterwsesratemany open from 8 or 9am but you can refer to [their] to news15,960.00160,632.005
  news-balanced15,454.01140,400.044confirm if your local restaurant is open during the christmas wiki49.08249.163period and what times they are trading.
  wiki-de30.00030.100 educational-.105-- clear error. table 2: overall rwse detection results with μ = 10. 5.1 qualitative analysis on news the 10,000 sentences
  trigger 15,960 confusion sets (see table 1 for the distribution) in the news dataset. our rwse detection method produces only 13 false alarms which we further
  analyze here. out of the 13 false alarms, we only consider three to be clear-cut mistakes. six false alarms can be attributed to contextual ambiguity that
  allows for both, the original and suggested token, to be ap- plicable. the remaining mistakes can be blamed on incomplete

### id: W5-C01#64574f4f29

- **cid:** W5-C01
- **claim:** In HyPoradise's fine-tuning setting, H2T-LoRA reduced relative WER by 77.1% on ATIS and 55.1% on WSJ.
- **quote:** we observe that 1) correction techniques achieve significant performance gain in specific scenarios, where H2T-*LoRA* respectively reduces 77.1%
  and 55.1% relative WER on ATIS and WSJ.
- **judges_said:** The condition 'fine-tuning setting' is not stated in the quote.
- **window:** v93 dataset. type utterance wer ---------------- ------------------------------------------------------------- ---- 1st1^{st} hypo. bankers in
  hong kong expect xinnepec to return for more loans 16.7 by am as it develops china's petro chemical industry. 2nd2^{nd} hypo. bankers in hong kong expect
  xinepec to return for more loans 8.3 by am as it develops china's petrochemical industry. correction bankers in hong kong expect sinopec to return for more
  loans 0 by llm as it develops china's petrochemical industry. ground-truth bankers in hong kong expect sinopec to return for more loans - transcription as it
  develops china's petrochemical industry. 5.2 training and evaluation for few-shot settings, the specific task prompts, along with the llm's responses from
  task-activated icl prompting [100], are provided in the appendix (page 20). for fine-tuning setting, the detailed configuration of h2t-ft and h2t-lora are
  also explained in appendix. furthermore, we release some of the pre-trained correction models to allow interested readers to reproduce our results. we report
  wer results as the evaluation metric for all methods. additionally, we report the two oracle wer for comparison, which are 1) the n-best oracle onbo{nb}: wer
  of the "best candidate" in n-best hypotheses list, and 2) the compositional oracle method ocpo{cp}: achievable wer using "all tokens" in n-best hypotheses
  list. the onbo{nb} can be viewed as upper bound performance of the re-rank based method, while ocpo{cp} denotes the upper bound of correction using occurred
  elements in the list. 5.3 results of h2t-ft and h2t-lora we first report the wer results for h2t-ft and h2t-lora in the fine-tuning setting, where the
  training set of hp is available to learn h2t mapping. whisper is employed as acoustic model for hypotheses generation, and a vanilla language model
  lmranklm{rank} is trained using in-domain transcription of the training set, and then it re-ranks the hypotheses according to perplexity. from table 2, we
  observe that 1) correction techniques achieve significant performance gain in specific scenarios, where h2t-lora respectively reduces 77.1% and 55.1% relative
  wer on atis and wsj. 2) wer performances on chime-4 and cv-accent demonstrate proposed correction methods improves the robustness of on background noise and
  speaker accent. additionally, h2t-lora on these two datasets both surpass the upper-bound of re-ranking based method referring to onbo{nb}. 3) in general,
  h2t-lora usually generate better wer results than h2t-ft, as the low-rank adapter allows llms to keep pre-trained knowledge and avoid over-fitting problem.
  limitation and failure studies. we notice that an over-fitting phenomenon existing in our correction techniques, especially in h2t-ft where all parameters are
  tunable. furthermore, the mean and variance of the utterance length can potentially influence the wer result, since h2t-ft results on coraal (long-form
  speech) and switchboard (large variance in length) both fail to enhance asr performance. on librispeech, when the wer is low (1.8% by wavlm), there is less
  room to correct recognition errors with proposed framework. the experimental results and list the representative failure cases can be found in appendix table
  6 and table 7. given the evidence of ample room for further performance improvement, our proposal thus serves as an appropriate benchmark to assess the
  contribution of current and future llms to asr. 5.4 in-context learning results we conduct in-context learning experiments in the practical scenario when a
  well-trained asr system encounters domain mismatch. to this end, the wavlm is selected as the in-domain acoustic model, and gpt-3.5 serves as the llm for
  correction. we mainly consider common domain shifts of application: specific scenario, common background noise, and speaker accent, where 5-best hypotheses
  are selected as context input. from table 3, we can observe that: (1) without any in-domain data, llm can benefit from asr results based on the hypotheses
  list. this performance gain mainly relies on the linguistic knowledge of llm and task-activating [100] descriptions (e.g., chains of task hints) in pipeli

### id: W5-C02#2d1986a8ab

- **cid:** W5-C02
- **claim:** HyPoradise's best LoRA-tuned corrector was LLaMA-13B.
- **quote:** We select LLaMA-13B for LoRA adaptation in H2T-*LoRA* method as one best setup under ablations.
- **judges_said:** The quote says 'one best setup', not that it was the single best corrector.
- **window:** tuning the whole set of parameters of a pre-trained model by inserting a neural module with a small number of extra trainable parameters to
  approximate the full parameter updates, allowing for efficient learning of the h2t mapping without affecting the pre-trained parameters of the llm. h2t-lora
  introduces trainable low-rank decomposition matrices into llms' existing layers, enabling the model to adapt to new data while keeping the original llms fixed
  to retain the previous knowledge. specifically, lora performs a reparameterization of each model layer expressed as a matrix multiplication by injecting
  low-rank decomposition matrices (fig.3 (b)). as a result, the representations generated by the llm are not distorted due to task-specific tuning, while the
  adapter module acquires the capability to predict the true transcription from the n-best hypotheses. benefiting from efficient training, we can employ a
  large-scale language model in the h2t-lora method, which is expected to understand the task description and capture correlation in the n-best list. meanwhile,
  instead of adding an extra training objective in h2t-ft, we constrain the decoding space of h2t-lora by adding requirement in task description. 5 experimental
  results 5.1 language models configurations t5 (0.75b∼sim3b): t5 family [72] is a set of encoder-decoder models pre-trained on a multi-task mixture of
  unsupervised and supervised tasks and for which each task is converted into a text-to-text format. t5 works well on a variety of tasks out-of-the-box by
  prepending a different prefix to the input corresponding to each task, e.g., for machine translation or text summarization. in this paper, we select t5-large
  (0.75b) as the correction model in h2t-ft method. llama (7b∼sim65b): proposed by meta ai, llama [84] is a collection of foundation language models ranging
  from 7b, 13b, 30b, and 65b parameters. it is trained on publicly available datasets exclusively, and shows remarkable efficiency on nlp benchmarks. we select
  llama-13b for lora adaptation in h2t-lora method as one best setup under ablations. gpt-3.5 (175b): proposed by openai, gpt-3.5-turbo is one of the most
  advanced large language models, which powers the popular chatgpt. it has been optimized from the gpt-3 [5] for chat purposes but works well for traditional
  completions tasks as well. we utilize gpt-3.5-turbo in task-activated in-context learning [100], which conduct zero-shot and few-shot learning experiments
  with designed task prompt. table 2: wer (%) results of h2t-ft and h2t-lora in fine-tuning setting. "onbo{nb}" and "ocpo{cp}" respectively denote n-best oracle
  and compositional oracle that are defined in 5.2. test set baseline lmrank h2t-ft h2t-lora oracle ----------- -------- ------ -------- --------
  -------------------------------------------------------- ---------------------------------------------------------- ---------- ---------- t5 llama t5 llama
  onbo{nb} ocpo{cp} wsj 4.5 4.3 4.04.0 3.83.8 2.7-40.0%2.7{{color[rgb]{0,0.5,0.5}-40.0%}} 2.2-51.1%textbf{2.2}{{color[rgb]{0,0.5,0.5}-51.1%}} 4.1 1.2 atis 8.3
  6.9 2.72.7 3.43.4 1.7-79.5%textbf{1.7}{{color[rgb]{0,0.5,0.5}-79.5%}} 1.9-77.1%1.9{{color[rgb]{0,0.5,0.5}-77.1%}} 5.2 1.1 chime-4 11.1 11.0 7.97.9 8.28.2
  7.0-36.9%7.0{{color[rgb]{0,0.5,0.5}-36.9%}} 6.6-40.5%textbf{6.6}{{color[rgb]{0,0.5,0.5}-40.5%}} 9.1 2.8 tedlium-3 8.5 8.0 6.66.6 5.25.2
  7.4-12.9%7.4{{color[rgb]{0,0.5,0.5}-12.9%}} 4.6-45.9%textbf{4.6}{{color[rgb]{0,0.5,0.5}-45.9%}} 3.0 0.7 cv-accent 14.8 16.0 12.912.9 15.515.5
  11.0-25.7%11.0{{color[rgb]{0,0.5,0.5}-25.7%}} 11.0-25.7%textbf{11.0}{{color[rgb]{0,0.5,0.5}-25.7%}} 11.4 7.9 switchboard 15.7 15.4 15.915.9 18.418.4
  14.9-5.1%14.9{{color[rgb]{0,0.5,0.5}-5.1%}} 14.1-10.2%textbf{14.1}{{color[rgb]{0,0.5,0.5}-10.2%}} 12.6 4.2 lrs2 10.1 9.6 9.59.5 10.210.2
  6.6-34.7%textbf{6.6}{{color[rgb]{0,0.5,0.5}-34.7%}} 8.8-12.9%8.8{{color[rgb]{0,0.5,0.5}-12.9%}} 6.9 2.6 coraal 21.4 21.4 23.123.1 22.922.9
  20.9-2.3%20.9{{color[rgb]{0,0.5,0.5}-2.3%}} 19.2-10.3%textbf{19.2}{{color[rgb]{0,0.5,0.5}-10.3%}} 21.8 10.7 table 3: cross-domain wer results by t

### id: W5-C05#4c78b3eaa7

- **cid:** W5-C05
- **claim:** For a Conformer-Transducer, a T5 corrector fed only the 1-best hypothesis did not improve WER, while 5-best and 10-best inputs gave 6.0% and 7.7%
  relative gains on the test-other set.
- **quote:** Training an EC model using the 1-best hypotheses from the Transducer ASR, as described in Section II, did not improve performance, highlighting the
  challenge of surpassing a strong baseline with limited input information. However, using 5-best and 10-best lists as model input, the T5 EC model can achieve
  relative performance gains of 6.0% and 7.7% on the test other set, respectively.
- **judges_said:** The quote says 'Transducer ASR' and does not specify 'Conformer'.
- **window:** hat some sentences are truncated in the chatgpt output, displaying only the initial few words instead of complete sentences. constrained
  generation methods limit the output to the n-best list, effectively reducing deletions. the closest method, which identifies the closest hypothesis in the
  n-best list with the generated corrected one, outperforms methods that require chatgpt to directly select the best option from the n-best list. compared to
  gpt-3.5, gpt-4 shows improved performance on all test sets. the results indicate that for a powerful llm like gpt-4, unconstrained decoding, giving the model
  more freedom, yields better results than constrained decoding approaches. when comparing the zero-shot method with the fine-tuned n-best t5 model, we notice
  that gpt-3.5 matches the performance of the 10-best t5 for the transducer asr, while gpt-4 exceeds it across all three test sets. however, this success does
  not extend to outputs from the whisper asr, where llms in the zero-shot setting struggle more with error detection and correction. using the closest match
  decoding approach, gpt-3.5 outperforms the baseline for the lb test set and artie but does not reach the 10-best t5's performance. notably, even gpt-4 falls
  short of surpassing the baseline on the ted test set. the ineffectiveness of zero-shot methods on ted-lium3 decoded by whisper will be discussed in section
  vi-c). specifically, gpt-4 achieves an average werr of 25.2% on the three test sets for transducer outputs, while only an average of 2.6% werr is achieved on
  the three sets for whisper outputs. this is likely due to the nature of the n-best lists, section vi-c will discuss this in detail. vi. discussion a. ablation
  on n-best inputs this section presents the ablation experiments with diverse n-best inputs for fine-tuning and zero-shot ec methods. fine-tuned ec approach:
  table v presents results with baseline and n-best t5 models for the two asr models on the librispeech test clean and test other datasets. training an ec model
  using the 1-best hypotheses from the transducer asr, as described in section ii, did not improve performance, highlighting the challenge of surpassing a
  strong baseline with limited input information. however, using 5-best and 10-best lists as model input, the t5 ec model can achieve relative performance gains
  of 6.0% and 7.7% on the test other set, respectively. for the whisper small.en model, the supervised error correction method showed performance gains even
  with the 1-best hypothesis, with improvements of 10.2% on the test clean set and 4.6% on the test other sets. using the 5- best and 10-best lists yielded even
  better results, with the 10-best lists achieving a reduction of 17.6% and 13.3% on the test clean and test other sets, respectively. these findings indicate
  that while a larger n provides more diverse input and can improve error detection and correction, increasing n does not always guarantee proportional
  benefits. zero-shot ec approach: table vi demonstrates the impact of varying n for the zero-shot error correction method, with <!-- page 8 -- table vii
  ablation of zero-shot error correction results on different sizes of whisper. oracle baseline +gpt-4 system werr wer all sub del ins all sub del ins base.en
  6.75 9.50 7.1 1.0 1.4 7.91 5.6 1.0 1.3 17.6% small.en 5.24 7.37 4.9 1.7 0.8 6.67 4.3 1.6 0.8 9.5% medium.en 3.82 5.60 4.1 0.8 0.7 5.18 3.6 0.9 0.7 7.5%
  large-v2 3.57 4.93 3.5 0.8 0.7 4.86 3.3 0.8 0.7 1.4% table viii ablation analysis with disturbed 10-best list for n-best t5 models. librispeech other sets
  10-best clean other ted artie mgb sorted 2.90 6.39 3.64 8.14 12.71 randomized 3.31 6.82 3.74 8.50 13.01 reversed 3.50 7.18 3.75 8.57 12.99 table v results for
  asr baseline and n-best t5 models with different model inputs on librispeech test clean and test other sets. model clean transducer other clean whisper other
  baseline 2.79 6.90 3.52 7.37 1-best t5 2.94 7.00 3.16 7.03 5-best t5 2.63 6.49 2.86 6.59 10-best t5 2.54 6.37 2.90 6.39 table vi ablation of n-best list sizes
  utilizing gpt-3.5 for error correction on conformer-transducer outputs across three test sets with unconstrained decoding (%wer). method input lb ted artie
  baseline-6.90 13.53 23.67 1-best 8.25 11.95 21.19 gpt-3.5 3-best 5-best 7.01 6.64 11.31 11.35 18.84 18.73 10-best 6.69 11.29 18.72 the details of the method
  introduced in section ii-c.

### id: W5-C06#236a0a06f5

- **cid:** W5-C06
- **claim:** Zero-shot GPT-4 N-best correction averaged 25.2% relative WER reduction on Transducer outputs but only 2.6% on Whisper outputs across the same
  three test sets.
- **quote:** Specifically, GPT-4 achieves an average WERR of 25.2% on the three test sets for Transducer outputs, while only an average of 2.6% WERR is achieved
  on the three sets for Whisper outputs.
- **judges_said:** Quote does not state the GPT-4 correction was zero-shot or N-best.
- **window:**  the proposed ec method in addressing different asr system outputs. c. experiments on zero-shot approach this section will introduce zero-shot
  experiments and results using llms. table iv presents the performance of chatgpt (gpt-3.5 and gpt-4) for asr error correction using either a transducer-based
  asr model or a whisper model on the test other data set. we compare zero-shot error correction results under different decoding constraints. gpt-3.5 with
  unconstrained decoding shows improvement, however, further analysis reveals an increase in deletion errors on the test sets. this is due to the fact that some
  sentences are truncated in the chatgpt output, displaying only the initial few words instead of complete sentences. constrained generation methods limit the
  output to the n-best list, effectively reducing deletions. the closest method, which identifies the closest hypothesis in the n-best list with the generated
  corrected one, outperforms methods that require chatgpt to directly select the best option from the n-best list. compared to gpt-3.5, gpt-4 shows improved
  performance on all test sets. the results indicate that for a powerful llm like gpt-4, unconstrained decoding, giving the model more freedom, yields better
  results than constrained decoding approaches. when comparing the zero-shot method with the fine-tuned n-best t5 model, we notice that gpt-3.5 matches the
  performance of the 10-best t5 for the transducer asr, while gpt-4 exceeds it across all three test sets. however, this success does not extend to outputs from
  the whisper asr, where llms in the zero-shot setting struggle more with error detection and correction. using the closest match decoding approach, gpt-3.5
  outperforms the baseline for the lb test set and artie but does not reach the 10-best t5's performance. notably, even gpt-4 falls short of surpassing the
  baseline on the ted test set. the ineffectiveness of zero-shot methods on ted-lium3 decoded by whisper will be discussed in section vi-c). specifically, gpt-4
  achieves an average werr of 25.2% on the three test sets for transducer outputs, while only an average of 2.6% werr is achieved on the three sets for whisper
  outputs. this is likely due to the nature of the n-best lists, section vi-c will discuss this in detail. vi. discussion a. ablation on n-best inputs this
  section presents the ablation experiments with diverse n-best inputs for fine-tuning and zero-shot ec methods. fine-tuned ec approach: table v presents
  results with baseline and n-best t5 models for the two asr models on the librispeech test clean and test other datasets. training an ec model using the 1-best
  hypotheses from the transducer asr, as described in section ii, did not improve performance, highlighting the challenge of surpassing a strong baseline with
  limited input information. however, using 5-best and 10-best lists as model input, the t5 ec model can achieve relative performance gains of 6.0% and 7.7% on
  the test other set, respectively. for the whisper small.en model, the supervised error correction method showed performance gains even with the 1-best
  hypothesis, with improvements of 10.2% on the test clean set and 4.6% on the test other sets. using the 5- best and 10-best lists yielded even better results,
  with the 10-best lists achieving a reduction of 17.6% and 13.3% on the test clean and test other sets, respectively. these findings indicate that while a
  larger n provides more diverse input and can improve error detection and correction, increasing n does not always guarantee proportional benefits. zero-shot
  ec approach: table vi demonstrates the impact of varying n for the zero-shot error correction method, with <!-- page 8 -- table vii ablation of zero-shot
  error correction results on different sizes of whisper. oracle baseline +gpt-4 system werr wer all sub del ins all sub del ins base.en 6.75 9.50 7.1 1.0 1.4
  7.91 5.6 1.0 1.3 17.6% small.en 5.24 7.37 4.9 1.7 0.8 6.67 4.3 1.6 0.8 9.5% medium.en 3.82 5.60 4.1 0.8 0.7 5.18 3.6 0.9 0.7 7.5% large-v2 3.57 4.93 3.5 0.8
  0.7 4.86 3.3 0.8 0.7 1.4% table viii ablation analysis with disturbed 10-best list for n-best t5 models. librispeech other sets 10-best cle

### id: W5-C07#5a4d27559f

- **cid:** W5-C07
- **claim:** Whisper N-best lists often differ only in formatting, which limits the diversity that N-best correction needs.
- **quote:** As a result, multiple hypotheses in an N-best list often differ only in format rather than content. This limits the diversity of the N-best list
  which is crucial for our proposed methods to work well.
- **judges_said:** The quote does not name Whisper as the source of the N-best lists.
- **window:** ranscription significantly improves error correction performance. for the n-best t5 model, hypotheses are concatenated sequentially without
  explicitly encoding the ranking information. this raises an important question: can the correction model infer and utilize this ranking knowledge from the
  input to enhance its performance? to investigate this, we conducted experiments with n-best lists that were either randomly shuffled or sorted in reverse
  order of asr scores. as shown in table viii, applying unconstrained decoding to the librispeech test sets and n-best constrained decoding to other datasets,
  we found that randomizing the n-best list led to performance degradation, while reversing the order of input hypotheses resulted in the worst performance.
  this indicates that the ranking information is implicitly learned and crucial for the n-best t5 model to perform well. however, when applying similar
  randomization or reversal strategies to the gpt-3.5 and gpt-4 models in zero-shot experiments, there was no significant difference in performance. this
  suggests that, unlike the n-best t5 model, the gpts might not rely on or benefit from the ranking information in the same way. experiments in section v-c
  reveal that our proposed methods are less effective on whisper outputs in some cases. to examine this, we calculate uniq and cross wer metrics in table ix.
  when calculating statistics, we remove punctuation and special symbols from the asr hypotheses, leaving only english characters and numbers to focus on the
  meaningful content. the uniq metric represents the average number of unique hypotheses within an n-best list in the test set. for transducer outputs, this
  number is close to 5, matching the size of the given n-best list. however, whisper outputs show more repeated entries. this occurs because whisper learns to
  generate sentences with inverse text normalisation (itn) to enhance readability, i.e. adding capitalisation, including punctuation, and removing disfluencies.
  as a result, multiple hypotheses in an n-best list often differ only in format rather than content. this limits the diversity of the n-best list which is
  crucial for our proposed methods to work well. another notable observation is that for whisper, even when the n-best list contains diverse hypotheses, the
  differences often come from the omission or insertion of irrelevant words. this is demonstrated by the cross wer metric in table ix. in this evaluation, we
  retain all unique hypotheses in an n-best <!-- page 9 -- table ix statistics of the asr 5-best lists generated by the conformer-transducer and the whisper
  model on librispeech (lb), ted-lium3 (ted) and artie bias test sets. datamodeluniqall% cross wer subdelins --------------------- lbtransducer4.99.17.11.01.0
  whisper3.012.97.52.72.7 tedtransducer5.07.45.41.01.0 whisper2.69.93.93.03.0 artietransducer4.819.915.32.32.3 whisper2.921.114.53.33.3 list and then calculate
  the wer between each pair of hypotheses, summing the results for the entire set. this metric helps measure the difference between hypotheses within the same
  n-best list. the results indicate that whisper has significantly higher deletion and insertion rates on cross wer compared to the transducer model,
  particularly on ted-lium3. this suggests that whisper may struggle to consistently transcribe utterances accurately across all n-best hypotheses, resulting in
  sentences of varying lengths. chatgpt tends to select the more coherent hypotheses in the zero-shot setting, leading to a higher rate of deletion errors in
  the output. in table x we demonstrate the outputs from different models on a specific example. here, the unconstrained decoding is employed when 5-best lists
  are used as the model input for error correction. compared to the desired reference, we highlight the errors in the generated asr hypotheses and the error
  correction outputs from llms. the word ligatures, a medical term related to surgery, is wrongly transcribed in the top-1 asr hypothesis. however, it appears
  in the correct format in the second-best hypothesis. with the t5 model, asr errors are not recovered in the output. meanwhile, as gpt models are pre-trained
  on more data, they

### id: W5-C08#23aaa9d00a

- **cid:** W5-C08
- **claim:** Zero-shot GPT-4 correction gains shrink as the Whisper model gets stronger: 7.5% to 17.6% relative WER reduction for models below large-v2, with
  large-v2 as the exception.
- **quote:** Specifically, error correction yields higher WERR with smaller Whisper models. Except for Whisper large-v2, our method achieves a WERR ranging from
  7.5% to 17.6%, demonstrating the effectiveness of zero-shot error correction.
- **judges_said:** 'GPT-4' and 'models below large-v2' are not stated; the quote only excludes large-v2.
- **window:** 1 randomized 3.31 6.82 3.74 8.50 13.01 reversed 3.50 7.18 3.75 8.57 12.99 table v results for asr baseline and n-best t5 models with different
  model inputs on librispeech test clean and test other sets. model clean transducer other clean whisper other baseline 2.79 6.90 3.52 7.37 1-best t5 2.94 7.00
  3.16 7.03 5-best t5 2.63 6.49 2.86 6.59 10-best t5 2.54 6.37 2.90 6.39 table vi ablation of n-best list sizes utilizing gpt-3.5 for error correction on
  conformer-transducer outputs across three test sets with unconstrained decoding (%wer). method input lb ted artie baseline-6.90 13.53 23.67 1-best 8.25 11.95
  21.19 gpt-3.5 3-best 5-best 7.01 6.64 11.31 11.35 18.84 18.73 10-best 6.69 11.29 18.72 the details of the method introduced in section ii-c. specifically, we
  tested the gpt-3.5 model on the transducer outputs across three datasets: librispeech test other, ted-lium, and artie, using the unconstrained decoding setup
  where the model generates sequences based on the input context. the model faces challenges in enhancing performance when using only the top one asr hypothesis
  as input. notably, while performance improved on ted and artie datasets, it declined on librispeech. increasing the number of input contexts generally helps
  the model detect and correct errors more effectively. however, our findings indicate that increasing n does not consistently improve results; for example,
  performance with the 10-best context was comparable to that with the 5-best. this finding is consistent with the observation on the fine-tuning ec method. b.
  ablation on asr model sizes previous experiments on whisper are based on the small.en model, which yields good performance with relatively low decoding
  latency. in table vii we test whisper models with different sizes as the underlying asr model and apply gpt-4 as the correction approach. the results indicate
  that increasing the asr model size generally improves baseline asr performance, but also makes the correction task more challenging. specifically, error
  correction yields higher werr with smaller whisper models. except for whisper large-v2, our method achieves a werr ranging from 7.5% to 17.6%, demonstrating
  the effectiveness of zero-shot error correction. c. n-best analysis in section vi-a, we observed that using an n-best list instead of the 1-best transcription
  significantly improves error correction performance. for the n-best t5 model, hypotheses are concatenated sequentially without explicitly encoding the ranking
  information. this raises an important question: can the correction model infer and utilize this ranking knowledge from the input to enhance its performance?
  to investigate this, we conducted experiments with n-best lists that were either randomly shuffled or sorted in reverse order of asr scores. as shown in table
  viii, applying unconstrained decoding to the librispeech test sets and n-best constrained decoding to other datasets, we found that randomizing the n-best
  list led to performance degradation, while reversing the order of input hypotheses resulted in the worst performance. this indicates that the ranking
  information is implicitly learned and crucial for the n-best t5 model to perform well. however, when applying similar randomization or reversal strategies to
  the gpt-3.5 and gpt-4 models in zero-shot experiments, there was no significant difference in performance. this suggests that, unlike the n-best t5 model, the
  gpts might not rely on or benefit from the ranking information in the same way. experiments in section v-c reveal that our proposed methods are less effective
  on whisper outputs in some cases. to examine this, we calculate uniq and cross wer metrics in table ix. when calculating statistics, we remove punctuation and
  special symbols from the asr hypotheses, leaving only english characters and numbers to focus on the meaningful content. the uniq metric represents the
  average number of unique hypotheses within an n-best list in the test set. for transducer outputs, this number is close to 5, matching the size of the given
  n-best list. however, whisper outputs show more repeated entries. this occurs because whisper learns to generate sentences with inverse text normalisation
  (itn) to e

### id: W5-C15#508a407c09

- **cid:** W5-C15
- **claim:** On prepared, low-WER speech (LibriSpeech, TED-LIUM, VoxPopuli) the ECLM left Parakeet's WER unchanged.
- **quote:** On prepared speech datasets (LibriSpeech, TED-LIUM, VoxPopuli), where Parakeet already performs well, the ECLM preserves performance without
  degradation.
- **judges_said:** Quote says 'without degradation', not that WER was unchanged.
- **window:** eneralize across architectures. 5.3.2 generalization across domains and datasets to evaluate whether the proposed error correction approach
  generalizes beyond librispeech, we train an eclm (0.5b) on parakeet-tdt-v2 nvidia nemo (2024) transcriptions of the english subset of the granary dataset
  koluguri et al. (2025). both parakeet hypotheses and granary labels are lowercased and stripped of punctuation (except hyphens) before training and
  evaluation, to prevent the eclm from spending capacity on trivial casing and punctuation differences rather than learning meaningful error corrections. we
  then apply this eclm to correct parakeet outputs across eight diverse datasets spanning two categories: conversational and noisy speech (chime-6 watanabe et
  al. (2020), callhome cieri et al. (2004), switchboard cieri et al. (2004), commonvoice ardila et al. (2019)), and read or prepared speech with already-low
  baseline wer (librispeech panayotov et al. (2015), voxpopuli wang et al. (2021), ted-lium 3 hernandez et al. (2018)). this setting reflects real-world
  deployment, where a single correction model must generalize across domains, acoustic conditions, and speaker populations without per-dataset adaptation. table
  4: wer (%) for parakeet-tdt-v2 corrected by our eclm (0.5b) across diverse datasets. dataset parakeet + eclm (greedy) rel. ↓downarrow ----------------------
  -------- --------------- ---------------- conversational / noisy chime-6 34.0 25.8 24% callhome 15.5 13.5 13% switchboard 11.1 10.3 7% commonvoice (en) 10.1
  10.0 2% prepared / low-wer voxpopuli (en) 6.5 6.4 1% ls-clean 2.1 2.1 0% ls-other 4.0 4.0 0% ted-lium 3 3.9 3.9 0% average 10.9 9.5 13% table 4 reflects
  several key results. on conversational and noisy datasets (chime-6, callhome, switchboard), where parakeet produces frequent errors due to overlapping speech,
  disfluencies, and background noise, the eclm provides substantial improvements: 24% relative reduction on chime-6, 13% on callhome, and 7% on switchboard. on
  prepared speech datasets (librispeech, ted-lium, voxpopuli), where parakeet already performs well, the eclm preserves performance without degradation. the
  variation in gains across datasets is driven by multiple factors beyond asr accuracy alone. first, the granary training labels are pseudo-labeled by whisper,
  so the eclm's correction ceiling is bounded by the quality of these labels-on domains where whisper itself is less accurate, the eclm has less room to
  improve. second, the domain distribution matters: conversational datasets are acoustically closer to the diverse conditions in granary, while prepared speech
  domains like librispeech and ted-lium are underrepresented. third, when the input hypothesis is already correct, the eclm learns to pass it through unchanged,
  avoiding the overcorrection problem that plagues llms. on average, the eclm reduces wer from 10.9% to 9.5% (13% relative), demonstrating that a single eclm
  can serve as a universal post-processor across asr architectures, domains, and acoustic conditions. 5.4 ablations as argued in section 3, the effectiveness of
  eclms depends critically on matching the training error distribution to real asr errors. we systematically ablate three axes: the composition of training
  noise (section 5.4.1), the role of tts system choice and synthetic vs. real data (section 5.4.2), and scaling behavior along model size, data size, and
  speaker diversity (section 5.4.3). all ablations are evaluated on the librispeech dev sets. 5.4.1 noise distribution in training data table 5 traces the data
  construction path to our best results, showing the incremental effect of each strategy. starting from 40m {(y^,y)}{(hat{y},y)} pairs generated by yourtts, the
  baseline eclm improves dev-other but slightly degrades dev-clean (row 2), suggesting the synthetic errors are too clean for the model to learn meaningful
  corrections. we progressively diversify the error distribution through three strategies, each carefully chosen to avoid shifting the training distribution too
  far from real asr errors: (1) random character substitution at rate s=10%s{=}10% (row 4); (2) frequency masking of the

### id: W5-C20#41f1b4d4ee

- **cid:** W5-C20
- **claim:** FastCorrect 2, which takes multiple ASR candidates, lowered WER by a further 3.2% (in-house) and 2.6% (AISHELL-1) relative to the single-candidate
  corrector.
- **quote:** Experiments on our inhouse dataset and AISHELL-1 show that FastCorrect 2 can further reduce the WER over the previous correction model with single
  candidate by 3.2% and 2.6%, demonstrating the effectiveness of leveraging multiple candidates in ASR error correction.
- **judges_said:** The quote does not say the 3.2% and 2.6% reductions are 'relative'.
- **window:** url: https://arxiv.org/abs/2109.14420 content-type: text/markdown method: arxiv notes: fetched via arxiv api --- fastcorrect 2: fast error
  correction on multiple candidates for automatic speech recognition authors: yichong leng, xu tan, rui wang, linchen zhu, jin xu, wenjie liu, linquan liu, tao
  qin, xiang-yang li, edward lin, tie-yan liu published: 2021-09-29 categories: cs.cl, cs.lg, cs.sd, eess.as arxiv: 2109.14420 --- abstract error correction is
  widely used in automatic speech recognition (asr) to post-process the generated sentence, and can further reduce the word error rate (wer). although multiple
  candidates are generated by an asr system through beam search, current error correction approaches can only correct one sentence at a time, failing to
  leverage the voting effect from multiple candidates to better detect and correct error tokens. in this work, we propose fastcorrect 2, an error correction
  model that takes multiple asr candidates as input for better correction accuracy. fastcorrect 2 adopts non-autoregressive generation for fast inference, which
  consists of an encoder that processes multiple source sentences and a decoder that generates the target sentence in parallel from the adjusted source
  sentence, where the adjustment is based on the predicted duration of each source token. however, there are some issues when handling multiple source
  sentences. first, it is non-trivial to leverage the voting effect from multiple source sentences since they usually vary in length. thus, we propose a novel
  alignment algorithm to maximize the degree of token alignment among multiple sentences in terms of token and pronunciation similarity. second, the decoder can
  only take one adjusted source sentence as input, while there are multiple source sentences. thus, we develop a candidate predictor to detect the most suitable
  candidate for the decoder. experiments on our inhouse dataset and aishell-1 show that fastcorrect 2 can further reduce the wer over the previous correction
  model with single candidate by 3.2% and 2.6%, demonstrating the effectiveness of leveraging multiple candidates in asr error correction. fastcorrect 2
  achieves better performance than the cascaded re-scoring and correction pipeline and can serve as a unified post-processing module for asr.

### id: W5-C22#4f6c332371

- **cid:** W5-C22
- **claim:** StreamCorrect used Ultravox-v0.5-Llama-3.2-1B, a roughly 1B-class speech LLM, as its fine-tuned error corrector.
- **quote:** For the error corrector, Ultravox-v0.5-Llama-3.2-1B (Fixie AI, 2024) is adopted as the primary SpeechLM and fine-tuned accordingly.
- **judges_said:** The quote does not state the corrector's size ('roughly 1B-class'); only the model name is given.
- **window:** f-generated streaming error correction data, the error corrector is integrated immediately after the offline asr model during inference. in each
  streaming iteration, the offline model receives an additional audio chunk and pro- duces top-k hypotheses for the newly generated transcript segment. the
  error corrector then takes the current audio chunk, the top-k hypotheses, and the previously confirmed prefix as input, and outputs a finalized transcript
  segment for the current step. this finalized segment is appended to the confirmed prefix and retained as context for processing subsequent audio chunks. 4
  experiments 4.1 benchmark and experimental setup benchmark. streamcorrect is evaluated on aishell-1 (bu et al., 2017) (178 hours), a widely used mandarin asr
  benchmark, and an inter- nal industrial mandarin benchmark consisting of banking-domain conversations with realistic in- house noise. the industrial benchmark
  contains 30 minutes of audio but represents challenging real-world scenarios with short context-poor utterances, financial entities (e.g., amounts, rates, and
  phone numbers) and disfluent speech patterns. to assess generalization across languages, we additionally evaluate on wsyue (li et al., 2025a), a 9.5- hour
  cantonese asr dataset covering 2,861 speakers and a wide range of usage scenarios, including cantonese-english code-switching and multi-domain conditions.
  metrics. character error rate (cer) is the primary accuracy metric. latency is measured by first token latency (ftl), the time from audio reception to the
  first emitted token, and last token latency (ltl), the time from the end of the audio stream to transcript finalization. all latency measurements are obtained
  on nvidia h20 gpu. base models. belle-whisper-large-v2-zh (group, 2023) is adopted as the base offline asr model for mandarin in the streaming system, and is
  referred to as belle whisper for brevity. for cantonese, we use whisper medium yue (li et al., 2025a) as the base offline asr model. for the error corrector,
  ultravox-v0.5-llama-3.2-1b (fixie ai, 2024) is adopted as the primary speechlm and fine-tuned accordingly. table 1: substitution, insertion, and deletion
  error statis- tics (% cer) in the self-generated aishell-1 training data. details on error corrector fine-tuning. the error corrector is fine-tuned from the
  ultravox-v0.5- llama-3.2-1b backbone via instruction tuning with lora. adapters are injected into the attention projections (q, k, v, o) and feed-forward
  layers. training uses cross-entropy loss and is optimized with adamw at a learning rate of 1 × 10 -4 and a cosine scheduler with a 0.01 warmup ratio. 4.2
  statistics of self-generated training data following the streamcorrect pipeline, simulstreaming is applied to the aishell-1 training set under diverse
  streaming configurations, including chunk sizes of 100ms, 500ms, 1000ms, and 1500ms, and beam sizes of 1, 2, 4, and 8. this process yields approximately 1
  million self-generated training samples for mandarin. table 1 shows that the generated training data expose the error corrector to a wide range of error
  scales, with cer ranging from 12.8% at a 1500ms chunk size to 21.6% at a 100ms chunk size. substitution errors dominate, increasing from 6.2% at 1500ms to
  13.1% at 100ms. this indicates that streaming systems largely maintain token count but struggle with lexical selection. using the homophone dictionary from
  softcorrect (leng et al., 2023), we find that about 22% of substitutions arise from homophone confusion. for instance, the top-1 hypothesis may predict 在
  ("at") while the ground truth is 再 ("again"), which share identical pronun- ciation but differ semantically. 4.3 results and analysis table 2 compares
  streamcorrect with offline-based streaming systems, including whisperstreaming and simulstreaming, together with their corresponding offline backbones (belle
  whisper for mandarin and whisper medium yue for cantonese). on aishell-1, streamcorrect consistently improves over existing streaming baselines across all
  chunk sizes. at 100ms, it reduces cer from 27.3% to 11.7% compared with simulstreaming, with only 4

### id: W5-C24#7fc510605d

- **cid:** W5-C24
- **claim:** Adding the StreamCorrect corrector increased last-token latency by 96 ms on average across chunk sizes.
- **quote:** Across chunk sizes, the LTL increases by an average of 96ms and remains below 300ms for chunk sizes up to 500ms.
- **judges_said:** The quote does not attribute the 96ms LTL increase to 'adding the StreamCorrect corrector'.
- **window:** tion under low-latency settings, reaching 38.4% cer at 100ms and 15.5% at 1000ms. we further evaluate streamcorrect on our industrial mandarin
  benchmark and wsyue cantonese to assess cross-domain and cross-lingual generalization. on the industrial dataset, where distorted speech and domain shift make
  the offline upper bound weaker (16.2% cer), streamcorrect achieves 20.7% cer at 500ms and substantially narrows the gap compared with simulstreaming (27.8%).
  on wsyue, streamcorrect also improves consistently, reducing cer from 21.2% to 13.9% at 100ms and from 14.1% to 8.2% at 1000ms over simulstreaming. these
  results show that streamcorrect improves streaming asr quality across languages and domains while introducing only modest latency overhead. we additionally
  analyze streamcorrect under varying beam sizes and base asr models to exam- ine its robustness and adaptability. as shown in table 3, streamcorrect achieves
  its lowest cer at figure 3: cer vs. ltl trade-off between simulstream- ing and streamcorrect (ours) on the aishell-1 test set. a beam size of 4, which
  corresponds to our primary streaming configuration. the fine-tuned error corrector consistently improves performance across all beam sizes. at beam size 1,
  error correction yields the largest absolute gain, reducing cer by 11.4%. even at beam size 2, where the baseline al- ready performs relatively well,
  streamcorrect still achieves a 4.4% absolute reduction, demonstrating its robustness under varying decoding settings. the latency-accuracy trade-off with and
  without error correction is shown in figure 3. streamcorrect at a 100ms chunk size achieves lower cer than simulstreaming at 2000ms (11.7% vs. 12.3%),
  indicating greater robustness under low-latency settings. when reducing the chunk size from 500ms to beam sizesimulstreamingstreamcorrect ---------
  cer(%)↓cer(%)↓ 123.411.9 214.410.0 416.39.8 817.210.6 100ms, streamcorrect incurs only a 1.9% cer increase, whereas simulstreaming exhibits an 11.0% increase.
  across chunk sizes, the ltl increases by an average of 96ms and remains below 300ms for chunk sizes up to 500ms. even at comparable latency (312ms) and up to
  3s chunk size, simulstreaming still yields higher cer than streamcorrect. table 3: cer comparison of simulstreaming and streamcorrect (ours) at 500ms chunk
  size across beam sizes on the aishell-1 test set. <!-- page 7 -- figure 4: chunk-wise asr performance on the aishell- 1 test set (utterances shorter than 4s
  excluded). the primary axis (blue line) shows the cer difference, where positive values indicate improvement from error correction. the secondary axis (dashed
  line) tracks the average cer with error correction. exact values are shown in the bottom table. 4.4 error propagation effect figure 4 shows that during the
  first three chunks (0-1.5s), the error corrector makes only minor ed- its, with a slight degradation in accuracy at chunk 2 due to over-correction. from chunk
  4 onward, it begins to improve performance, yielding a 2.4% absolute cer reduction over the no-correction baseline. the gains continue to grow over time as
  streamcorrect progressively mitigates accumulated errors: cer is reduced by 4.6% at chunk 8 (3.5-4.0s) and 5.3% at chunk 11 (5.0-5.5s), eventually peaking at
  7.2% at chunk 14. a qualitative example illustrat- ing this error propagation and correction process is provided in appendix b. 4.5 industrial integration we
  report an industrial integration of streamcorrect into an existing chinese banking transcription pipeline, using the top-4 hypotheses from the offline asr for
  correction. the existing asr system remains unchanged, while the error corrector is added as an independent, plug-and-play module, facilitating independent
  development and mainte- nance of the two components. for large-scale batch transcription, the integrated asr-corrector pipeline is deployed across multiple
  nvidia h20 gpus using process-level data parallelism. each worker is assigned to a gpu and maintains a complete copy of both the whisper large-v2 backbone and
  the ultravox-1b error corrector. input calls are partitioned acro

### id: W5-C26#67c4472c23

- **cid:** W5-C26
- **claim:** StreamCorrect caps correction at 8 newly generated tokens per 500 ms chunk to bound work and prevent aberrant corrections.
- **quote:** The correction stage is constrained to at most 8 newly generated tokens per 500ms streaming chunk.
- **judges_said:** The purpose 'to bound work and prevent aberrant corrections' is not stated in the quote.
- **window:** ins continue to grow over time as streamcorrect progressively mitigates accumulated errors: cer is reduced by 4.6% at chunk 8 (3.5-4.0s) and 5.3%
  at chunk 11 (5.0-5.5s), eventually peaking at 7.2% at chunk 14. a qualitative example illustrat- ing this error propagation and correction process is provided
  in appendix b. 4.5 industrial integration we report an industrial integration of streamcorrect into an existing chinese banking transcription pipeline, using
  the top-4 hypotheses from the offline asr for correction. the existing asr system remains unchanged, while the error corrector is added as an independent,
  plug-and-play module, facilitating independent development and mainte- nance of the two components. for large-scale batch transcription, the integrated
  asr-corrector pipeline is deployed across multiple nvidia h20 gpus using process-level data parallelism. each worker is assigned to a gpu and maintains a
  complete copy of both the whisper large-v2 backbone and the ultravox-1b error corrector. input calls are partitioned across workers, allowing multiple calls
  to be processed concurrently across gpus. in our current deployment, workers can process multiple calls sequentially, while additional workers can be
  allocated to the same gpu when higher device utilization is beneficial and sufficient memory remains available. under fp16/bf16 inference, whisper large- v2
  (1.55b parameters) requires approximately 3.1 gb for model weights, while the ultravox-1b speechlm corrector (1.92b parameters) requires approximately 3.8 gb.
  thus, the two models oc- cupy approximately 6.9 gb of model weights per replica, leaving substantial memory headroom on an nvidia h20 for runtime states and
  additional inference workers. the practical number of concur- rent workers per gpu depends on runtime memory usage and workload characteristics. across
  multiple gpus, this process-level parallelism provides a straightforward way to increase batch transcription throughput without model sharding. the correction
  stage is constrained to at most 8 newly generated tokens per 500ms streaming chunk. this bounds the decoding workload at each step and prevents aberrant
  corrections, such as repetitive or overly destructive outputs from con- suming excessive computation and accumulating into subsequent chunks. by constraining
  the correction workload for individual streaming steps, the design is better suited to maintaining stable processing as the audio stream grows longer. 5
  conclusion in this work, we propose streamcorrect, a streaming asr error correction framework that mitigates error propagation in offline-based streaming asr
  without modifying or retraining the underlying backbone. by formulating correction as a modular component and introducing a self-supervised data generation
  strategy with prefix-to-reference alignment, streamcorrect can be integrated into existing streaming asr systems without additional human annotation. the
  decoupled design also allows the corrector to be independently improved or reused across different asr backbones, which is especially useful for industry
  settings where updat- ing large recognizers is costly. experiments across mandarin and cantonese benchmarks, including an industrial benchmark, demonstrate
  consistent cer reductions with approximately 100ms additional latency. these results show that streamcorrect provides a practical and maintainable solution
  for industry-grade streaming asr. <!-- page 8 -- in high-stakes applications, domain-specific val- idation and appropriate human oversight remain essential,
  and the system should not be treated as a substitute for professional judgment. acknowledgment this work is supported in part by grant web24eg01 and the
  research travel grant. we express sincere gratitude to the anonymous reviewers for their in- sightful comments and constructive suggestions. limitations a
  limitation of this work is that, although we evaluate streamcorrect on mandarin and cantonese, both are tonal sinitic languages with similar mor- phological
  characteristics. its effectiveness on mor- phologically rich la

