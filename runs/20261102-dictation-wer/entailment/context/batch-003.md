# Entailment batch batch-003: context mode, rubric v4
This view has 846 lines and 25 items. The file reader shows at most 300 lines per call: read every line, paging with ranges such as `:301-600`, before writing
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
Write one JSON row per item to verdicts/<JUDGE>/batch-003.jsonl, with the label under the key "verdict": {"id": "<item id>", "verdict": "<label>", "reason":
"<one sentence>"} plus any fields the rubric adds.

## Items

### id: W5-C27#835cfe5090

- **cid:** W5-C27
- **claim:** With Apple Intelligence in macOS 27, Apple Dictation uses an on-device model to improve spelling, punctuation and capitalization, in English only,
  on M3-or-later Macs with at least 12GB of memory.
- **quote:** With Apple Intelligence* in macOS 27, dictation uses an on-device model to improve spelling, punctuation, and capitalization. Available in English
  on Mac models with M3 and later and at least 12GB of unified memory.
- **judges_said:** 'in English only' strengthens the quote's 'Available in English'.
- **window:** url: https://support.apple.com/en-ca/guide/mac-help/mh40584/mac content-type: text/html method: native --- --- canonical:
  https://support.apple.com/en-ca/guide/mac-help/mh40584/mac meta-description: with dictation on your mac, you can dictate text anywhere you can type it. title:
  dictate messages and documents on mac - apple support (ca) metaomitted: "ac-gn-search-field[locale], og:description, og:locale, og:sitename, og:title,
  og:type, og:url, viewport; read the url with :raw for their values" --- select version: macos 27 golden gate macos tahoe 26 macos sequoia 15 macos sonoma 14
  macos ventura 13 macos monterey 12 macos big sur 11.0 macos catalina 10.15 macos mojave 10.14 macos high sierra modifying this control will update this page
  automatically table of contents mac user guide dictate messages and documents on mac with dictation, you can speak to enter text anywhere you can type it.
  note: you can check keyboard settings to see whether your voice inputs and transcripts for general text dictation (for example, composing messages and notes,
  but not dictating in a search box) are processed on your device and not sent to siri servers. choose apple menu system settings, click keyboard in the sidebar
  (you may need to scroll down), then see the text below dictation (dictation must be enabled). for more information, click about ask siri, dictation & privacy.
  dictation is not available in all languages or regions, and features may vary. see the macos feature availability page to see which languages you can dictate
  in and which languages include support for additional dictation features. with apple intelligence in macos 27, dictation uses an on-device model to improve
  spelling, punctuation, and capitalization. available in english on mac models with m3 and later and at least 12gb of unified memory. if you want to enter text
  and control your mac by speaking commands, instead of using a keyboard, mouse, or trackpad, you can use voice control. when voice control is on, you use voice
  control to dictate text; standard macos dictation isn't available. turn dictation on or off 1. on your mac, choose apple menu system settings, then click
  keyboard in the sidebar. (you may need to scroll down.) open keyboard settings for me 2. go to dictation, then turn it on or off. 3. if you turned on
  dictation, click enable. if you're asked whether you want to improve siri and dictation, do one of the following: - share audio recordings: click share audio
  recordings to allow apple to store audio of your siri and dictation interactions from your mac. apple may review a sample of stored audio. - don't share audio
  recordings: click not now. if you change your mind later and want to share or stop sharing audio recordings, choose apple menu system settings, then click
  privacy & security in the sidebar. (you may need to scroll down.) go to analytics & improvements, then turn improve siri & dictation on or off. see change
  privacy & security settings. to learn more about how apple protects your information and lets you choose what you share, click about ask siri, dictation &
  privacy at the bottom of keyboard settings, or see the apple privacy website. dictate text 1. in an app on your mac, place the insertion point where you want
  to enter text. 2. press the microphone key if available in the row of function keys on your mac, use the dictation keyboard shortcut, or choose edit start
  dictation. note: press and release the microphone key to start dictation; press and hold the key to activate siri (siri must be enabled). 3. when the cursor
  is highlighted and pulsing, or you hear the tone that signals your mac is ready for dictation, dictate your text. on a mac with apple silicon, you can still
  use the keyboard while you speak; there's no need to stop dictation. the cursor stops highlighting an

### id: W5-C29#7873b4d546

- **cid:** W5-C29
- **claim:** Wispr states that LLMs used for personalized formatting have high recall but very low precision.
- **quote:** The key challenge with deploying this: LLMs are phenomenal at recall, but very low precision.
- **judges_said:** The quote does not say the LLMs are 'used for personalized formatting'.
- **window:**  devices - a habit forming, easy to learn interaction - software (for hardware) that allows users to use voice around other people an unordered
  list of short, concrete problems that we need to solve along the way: - optimizing latency. our users expect full transcription and llm
  formatting/interpretation of their speech within 700ms of when they stop speaking. any slower, and users get impatient. we are continuously deploying larger
  models within this same budget - because every edit after the fact adds more time than anything else. we need to optimize model inference so we can run e2e
  asr inference in <200ms, e2e llm inference in <200ms, and have a maximum networking budget of 200ms from anywhere around the world with spotty internet
  connections. - handling ambiguous audio. there's inherent ambiguity in audio. take some extreme examples: a single word audio clip. unless you know (a) the
  person's voice, (b) what kinds of topics they talk about, and (c) the surrounding context, it's impossible to figure out with confidence what they said. we're
  building context-conditioned asr models (conditioned on speaker qualities, surrounding context, and individual history). - learning from corrections. users
  often correct the output of flow dictations - we want to get these corrections down to zero. to do that, we have to figure out how to accurately capture edits
  on a user's device, determine whether edits should not be repeated (and in which contexts to apply the edits), learn a local rl policy to align with a user's
  particular style preference, and train a llm to precisely follow those edits. we're finally at a point where we can build a product that never makes the same
  mistake twice! - personalized llm formatting. every person types differently - and communication styles are key to how we convey our tone in writing. often,
  these differences in style are at the token level (rewrite in this way, prefer dashes or commas, skip capitalization but only in certain contexts etc). the
  key challenge with deploying this: llms are phenomenal at recall, but very low precision. - sub-audible speech (i.e. subvocalization). a lot of people use
  flow around others, and it's possible to speak so quietly into a microphone that nobody around you can hear you. flow already works reasonably well in these
  settings, but has a higher error rate than otherwise, because no asr systems have been trained to solve this problem. the data is also nearly impossible to
  label from expert labeling sources, since the audio is so quiet that without context, it's not possible to figure out what a user has said. - new habit
  formation. people are generally used to typing on their computers, not speaking, and flow is an invisible user interface. finding ways to teach wider and
  wider (and less technical audiences) how to build the habit of speaking to their computers instead of typing will require innovation in ux and design. design
  for new habit formation matters for the core voice dictation habit, but also for other features of the voice interface that we introduce over time. -
  leveraging context. given latency requirements (200ms llm inference) and privacy constraints (most personalization data must live on a user's device), we have
  to determine how to represent and store context information (i.e. a user's dictation history or current app context) in a way that can be informative to the
  asr model or to the llm. - communicating uncertainty. the magic of voice comes from when you don't have to look over your outputs and can use it immediately.
  however - that's not always the case - and we want users to know when (and what) to review. this requires innovation in both the ux and the modeling side (for
  calibrated uncertainty). - multilingual code-switching. around the world, most people speak in multiple languages - often using more than one language in the
  same utterance. almost no asr models to date are particularly effective at handling this, and most speech-llms might understand the gist of what a person has
  said, but struggle to transcribe multiple languages in the

### id: W6-C01#5f1a686de5

- **cid:** W6-C01
- **claim:** ROVER merges the 1-best outputs of several ASR systems into one minimal-cost word transition network by iterative dynamic-programming alignments,
  then votes per slot.
- **quote:** the outputs of multiple of ASR systems are combined into a single, minimal cost word transition network (WTN) via iterative applications of dynamic
  programming (DP) alignments.
- **judges_said:** The quote does not mention '1-best' outputs or the step 'then votes per slot'.
- **window:** url: https://people.csail.mit.edu/joe/sctk-1.2/doc/rover/rover.htm content-type: text/html method: native --- --- title: a post-processing system
  to yield reduced metaomitted: "generator; read the url with :raw for their values" --- a post-processing system to yield reduced word error rates: recognizer
  output voting error reduction (rover) jonathan g. fiscus national institute of standards and technology gaithersburg, md 20899 abstract - this paper describes
  a system developed at nist to produce a composite automatic speech recognition (asr) system output when the outputs of multiple asr systems are available, and
  for which, in many cases, the composite asr output has lower error rate than any of the individual systems. the system implements a "voting" or rescoring
  process to reconcile differences in asr system outputs. we refer to this system as the nist recognizer output voting error reduction (rover) system. as
  additional knowledge sources are added to an asr system, (e.g., acoustic and language models), error rates are typically decreased. this paper describes a
  post-recognition process which models the output generated by multiple asr systems as independent knowledge sources that can be combined and used to generate
  an output with reduced error rate. to accomplish this, the outputs of multiple of asr systems are combined into a single, minimal cost word transition network
  (wtn) via iterative applications of dynamic programming (dp) alignments. the resulting network is searched by an automatic rescoring or "voting" process that
  selects an output sequence with the lowest score. 1 introduction the rover system seeks to yield reduced error rates for automatic speech recognition (asr)
  technology, by exploiting differences in the nature of the errors made by multiple asr systems. from this work, there is some evidence that there are
  significant differences in the nature of the errors made even by systems for which the differences in the number of word errors is not significant. the two
  systems with lowest word error rate in the lvcsr 1997 hub 5-e benchmark test evaluation were bbn's and cmu-isl's with 44.9% and 45.1% respectively. the word
  error rate performance difference between the two systems is small, only 0.2%. as expected, both the matched pairs sentence segment word error (mapsswe) [1]
  and mcnemar[1] statistical comparisons between the two systems indicates there is no statistically significant difference between the performance of the two
  systems. when we compare the errorful segments identified by the mapsswe test, we find that out of 5919 errorful segments, bbn had 738 segments in which only
  bbn output an error, and cmu-isl had 755 segments in which only cmu-isl output an error. an interpretation of these statistics is that there are almost 1500
  errorful segments that could potentially be corrected. what is needed is a means to compare errors and implement a rescoring process to identify the correct
  words. in some cases, an implementation of a simple "voting" process can identify the correct word. 2 the "rover" system description the rover system is
  implemented in two modules. first, the system outputs from two or more asr systems are combined into a single word transition network. the network is created
  using a modification of the dynamic programming alignment protocol traditionally used by nist to evaluate asr technology. once the network is generated, the
  second module evaluates each branching po

### id: W6-C02#2ff60467bc

- **cid:** W6-C02
- **claim:** In Fiscus's ROVER evaluation, frequency-of-occurrence voting (Nist1) gave 39.7% WER, a 5.3-point (11.8% relative) word error reduction.
- **quote:** From Table 1, note that the word error rate for Nist1 is 39.7%. This represents an incremental word error (WE) rate reduction of 5.3%, or an 11.8%
  relative reduction in word error rate.
- **judges_said:** The quote does not identify Nist1 as 'frequency-of-occurrence voting'.
- **window:** trarily broken on the development test set. this alone is a significant improvement over the nist1 system. 2.2.3 maximum confidence scores. the
  third voting method uses confidence scores to find the maximum confidence score for each word type in the array c(w,i). both and conf(@) are trained a priori
  on the training data using grid-search algorithm described above. the minimum error rate on the training set was found at the parameter settings, 0.7 for ,
  and 0.6 for conf(@). these values imply that an average confidence value 0.6, somewhat less than for nist2, is applied to all occurrences of the null word and
  that in this case, the maximum confidence values are only 0.42 (0.3/0.7) times as important as the number of occurrences of a word type. the change in alpha
  values from 0.2 for the nist2 system to 0.7 for the nist3 system is somewhat surprising, although maximum confidence values are typically larger than average
  confidence values. on the development test set, the nist3 system yields a word error rate of 40.4%, which is a 4.1% absolute reduction, or 9.2% percent
  relative reduction. as in the nist2 system, no word score ties were arbitrarily broken 3.0 lvcsr 1997 hub-5e results the several versions of rover nist1,
  nist2 and nist3, were used to post-process the lvcsr '97 hub 5e benchmark test submissions from bbn, cmu, cu, dragon and sri with word error rates of 44.9%,
  45.1%, 48.7%, 48.9% and 50.2% respectively. all trainable parameters were set based on the development set. when word error rate improvement comparisons are
  made between rover and the input systems, the lowest word error rate of 44.9% is used. table 1 presents the error rate produced by various voting schemes
  implemented by rover voting scheme word error (we) incremental we reduction relative reduction ----------------- -----------------------
  ---------------------------- ---------------------- nist1 39.7 5.3 11.8 nist2 39.5 5.4 12.0 nist3 39.4 5.6 12.5 table 1 lvcsr hub-5e '97 wer rates for rover
  from table 1, note that the word error rate for nist1 is 39.7%. this represents an incremental word error (we) rate reduction of 5.3%, or an 11.8% relative
  reduction in word error rate. when the nist1 system is compared to each of the individual input systems, using the paired comparison statistical tests used by
  nist, (the mapsswe, sign, wilcoxon and mcnemar tests), all four of the tests show significant differences between the nist1 system and the input systems with
  probability of greater than 99.9%. the word error rate for nist2 is 39.5%. this represents an incremental reduction in word error rate of 5.4%, or a 12.0%
  relative reduction in word error rate, which was unexpectedly only slightly better than for nist1. this improvement over nist1 was judged to be insignificant
  by the mapsswe, wilcoxon, sign and mcnemar statistical comparison tests. a possible explanation for the unexpected performance difference is that the
  parameter settings for and conf(@) on the lvcsr '96 data did not generalize to the lvcsr '97 data. we have not optimized the parameters to the test data. the
  word error rate for nist3 is 39.4%, an incremental reduction in word error rate of 5.6%, or a 12.5% relative reduction in word error rate. the performance
  differences between nist1, nist2, and nist3, are slight, and may by due to non-optimal parameter settings. 2.4 further analysis figure 6 illustrates an output
  composite wtn from aligning five asr system outputs for one set of errorful segments from our test set. the table columns represent a correspondence set, each
  of which is independently considered during the voting process. figure 6 composite wtn the voting process selects the best scoring word from each of the
  correspondence sets. figure 7 shows an alignment of output transcript generated by rover, aligned and scored against the reference transcript. figure 7
  aligned and scored rover output transcript for this example, the rover-generated transcript has a single error. compared to the error rates from each for the
  asr system inputs, shown in figure 8, this is better than the lowest error rate of 3. figure 8 aligned and scores asr system outputs of course, it is not a

### id: W6-C03#c138950537

- **cid:** W6-C03
- **claim:** Frequency-only ROVER voting produces many ties that must be broken arbitrarily: 5320 ties among roughly 30000 development-set words.
- **quote:** The ties were arbitrarily broken. In fact, 5320 ties out of roughly 30000 words in the development test set were broken in this manner.
- **judges_said:** The quote does not attribute the ties to 'frequency-only' voting.
- **window:** o confidence), and 1 (in effect an indication of total confidence). the data was randomly divided into two subsets; 20% of it was designated as
  training data, and 80% was used for development test data. the word error rates for the three systems ranged from 44.5% to 52.0%. we investigate three voting
  schemes in this paper, voting by 1) frequency of occurrence, 2) frequency of occurrence and average word confidence, and 3) frequency of occurrence and
  maximum confidence. we designate results generated by the voting systems as nist1, nist2 and nist3 respectively. voting is performed by producing a set,
  w(csi), of unique word types within a correspondence set csi. we accumulate the number of occurrences of word type w in correspondence set i in the array
  n(w,i). we divide n(w,i) by ns, (the number of combined systems), to scale the frequency of occurrence to unity. similarly, depending on the voting scheme, we
  measure the confidence scores for word w in csi to make the array c(w,i). since null transition arcs do not have associated confidence scores , confidence
  scores for null arcs are set to the trained parameter conf(@). we train a parameter, , to be the trade off between using word frequency and confidence scores.
  the general scoring formula is: the optimal values for both conf(@) and are found by minimizing the word error rate on a training set. this is accomplished by
  quantizing the parameter space into a grid of possible values, and then exhaustively searching the grid for the lowest word error rate. we call this search
  method a "grid-based" search. 2.2.1 frequency of occurrence voting by frequency of occurrence is accomplished by setting to 1.0, thereby ignoring all
  confidence scoring information. on the development test set, the nist1 system yields a word error rate of 43.5%, which is a 1.0% absolute reduction in word
  error, or 2.2% percent relative reduction. this voting scheme has a major drawback - ties frequently occur in the word occurrence array, n(w,i). the ties were
  arbitrarily broken. in fact, 5320 ties out of roughly 30000 words in the development test set were broken in this manner. for this reason, alternative voting
  systems are attractive. 2.2.2 average confidence scores. the second voting method uses confidence scores to compute an average confidence score for each word
  type in the array c(w,i). both and conf(@) are trained a priori on the training data using the grid-search algorithm described above. the minimum error rate
  on the training set was found at the parameter settings, 0.2, for and 0.8 for conf(@). these values imply that an average confidence value 0.8 is applied to
  all occurrences of the null word and that the average confidence values are four times as important as the number of occurrences of a word type. on the
  development test set, the nist2 system had a word error rate of 40.7%, which is a 3.2% absolute reduction, or 8.5% relative reduction. no score ties were
  arbitrarily broken on the development test set. this alone is a significant improvement over the nist1 system. 2.2.3 maximum confidence scores. the third
  voting method uses confidence scores to find the maximum confidence score for each word type in the array c(w,i). both and conf(@) are trained a priori on the
  training data using grid-search algorithm described above. the minimum error rate on the training set was found at the parameter settings, 0.7 for , and 0.6
  for conf(@). these values imply that an average confidence value 0.6, somewhat less than for nist2, is applied to all occurrences of the null word and that in
  this case, the maximum confidence values are only 0.42 (0.3/0.7) times as important as the number of occurrences of a word type. the change in alpha values
  from 0.2 for the nist2 system to 0.7 for the nist3 system is somewhat surprising, although maximum confidence values are typically larger than average
  confidence values. on the development test set, the nist3 system yields a word error rate of 40.4%, which is a 4.1% absolute reduction, or 9.2% percent
  relative reduction. as in the nist2 system, no word score ties were arbitrarily broken 3.0 lvcsr

### id: W6-C12#a7faea7d71

- **cid:** W6-C12
- **claim:** Common confidence metrics give unreasonably high scores on modern ASR because correct words vastly outnumber incorrect ones.
- **quote:** produce unreasonably high scores induced by high accuracy of modern ASR with heavy imbalance between correctly and incorrectly recognized words.
- **judges_said:** The quote fragment lacks its subject, so it does not say 'common confidence metrics'.
- **window:** [7, 8] etc. the confidence measures for hybrid wfst-based asr uses word lattices, nn-best lists, and external trainable classifiers [9, 10, 11].
  this work is motivated by the need for fast, simple, robust, and adjustable confidence estimation for the end-to-end connectionist temporal classification
  (ctc) [12] and recurrent neural network transducer (rnn-t) [13] asr models. end-to-end neural asr systems predict the softmax probability for each unit of the
  output vocabulary. the probability of the most-likely unit (the maximum probability) is a natural way of estimating confidence [14, 15]. the effectiveness of
  this approach is limited by the so-called prediction overconfidence, when the probability distribution is skewed towards the best hypothesis [16]. we consider
  a model to be overconfident when its median probability of incorrect predictions is above 0.9. this situation is typical for overtrained ctc and rnn-t models.
  to mitigate the overconfidence issue, one can use temperature scaling, dropout, ensemble of asr models etc [17, 18, 19]. an alternative approach is based on
  dedicated neural confidence models [20, 21, 22, 23, 24, 25, 26]. another challenge in developing confidence estimation methods for end-to-end asr systems is
  the granularity of predictions. speech applications generally require word-level confidence, while end-to-end asr provides unit-level output. word-level
  confidence can either be computed directly as posteriors of a decoding lattice [27] or they can be aggregated from unit-level scores. the former requires
  significant computational resources [28], while the latter requires careful selection of aggregation methods [19]. the evaluation of confidence estimation
  methods for end-to-end asr systems is also not trivial. many widely used in the past confidence estimation metrics, like area under the curve of the receiver
  operating characteristic (aucrocmathrm{auc}{mathrm{roc}}) or area under the precision-recall curve (aucprmathrm{auc}{mathrm{pr}}), produce unreasonably high
  scores induced by high accuracy of modern asr with heavy imbalance between correctly and incorrectly recognized words. also, most of the metrics do not
  express the possibility of obtaining different results for different values of the confidence threshold of the confidence estimator (the adjustability). our
  main contributions are the following: 1. 1. we propose a fast non-trainable confidence measure based on an exponentially normalized entropy over per-frame
  probabilities for output tokens. 2. 2. we show how per-frame confidence measures can be aggregated to obtain confidence measure per unit and per word for
  greedy decoding for ctc and rnn-t-based models. 3. 3. we evaluate the proposed methods against the traditional method based on probability of the most likely
  prediction using state-of-the-art conformer model and demonstrate that proposed measures are more accurate both for clean and noisy acoustic conditions. the
  implementation of the proposed confidence estimation methods is available in the nemo toolkit11 1 <https://github.com/nvidia/nemo [29]. 2 entropy-based
  confidence measures consider an end-to-end asr model which predicts an output unit uu based on a probability distribution p⁡(v)p(v) over all possible tokens
  vv from a vocabulary vmathcal{v} of size vv. let's define a confidence estimator for recognized unit uu as mapping f:p(.)→[0,1]f:p(.)rightarrow[0,1]. for
  example, we can estimate confidence using the probability for the most-likely symbol: f⁡(p)=maxv∈v⁡pvf(p)=maxlimits{vinmathcal{v}}p{v}. the minimum of
  f⁡(p)f(p) over all possible distributions p(.)p(.) is (1v)(frac{1}{v}). the normalized maximum probability confidence is defined as follows:
  fmax(p)=f⁡(p)-1/v1-1/v=max⁡pv-1/v1-1/vf{max}(p)=frac{f(p)-1/v}{1-1/v}=frac{max p{v}-1/v}{1-1/v} (1) ---
  ------------------------------------------------------------------------------------------------------- --- --- recently oneaţă et al. [19] proposed to
  estimate confidence with the negative gibbs entropy: f⁡(p)=-hg(p)=∑pvln⁡(pv)f(p)=-h{g}(p)=sum p{v}ln(p{v}) ---
  ------------------------------------------------------------ --

### id: W6-C13#b2bfb62f6e

- **cid:** W6-C13
- **claim:** In sherpa-onnx v1.13.8, the NeMo TDT greedy decoder applies LogSoftmax to the token logits and keeps the log-probability of the selected token.
- **quote:** // Apply LogSoftmax to token logits and get log probability
- **judges_said:** The quote says 'get log probability' but not that the log-probability 'of the selected token' is kept.
- **window:** absize); float logprob = plogit[y]; if (y != blankid) { ans.tokens.pushback(y); ans.timestamps.pushback(t); ans.yslogprobs.pushback(logprob);
  decoderinputpair = builddecoderinput(y, model-allocator()); decoderoutputpair = model-rundecoder(std::move(decoderinputpair.first),
  std::move(decoderinputpair.second), std::move(decoderoutputpair.second)); } else { break; } // if (y != blankid) } } // for (int32t i = 0; i != numrows; ++i)
  return ans; } static offlinetransducerdecoderresult decodeonetdt( const float p, int32t numrows, int32t numcols, offlinetransducernemomodel model, float
  blankpenalty) { auto memoryinfo = ort::memoryinfo::createcpu(ortdeviceallocator, ortmemtypedefault); offlinetransducerdecoderresult ans; int32t vocabsize =
  model-vocabsize(); int32t blankid = vocabsize - 1; auto decoderinputpair = builddecoderinput(blankid, model-allocator()); std::pair<ort::value, std::vector
  decoderoutputpair = model-rundecoder(std::move(decoderinputpair.first), std::move(decoderinputpair.second), model-getdecoderinitstates(1)); std::array<int64t,
  3 encodershape{1, numcols, 1}; int32t maxtokensperframe = 5; int32t tokensthisframe = 0; int32t skip = 0; std::vector tokenlogitscopy( vocabsize); // reusable
  buffer for logsoftmax for (int32t t = 0; t < numrows; t += skip) { ort::value curencoderout = ort::value::createtensor( memoryinfo, constcast<float (p) + t
  numcols, numcols, encodershape.data(), encodershape.size()); ort::value logit = model-runjoiner(view(&curencoderout), view(&decoderoutputpair.first)); auto
  shape = logit.gettensortypeandshapeinfo().getshape(); float plogit = logit.gettensormutabledata (); if (blankpenalty 0) { plogit[blankid] -= blankpenalty; }
  int32t outputsize = shape.back(); int32t numdurations = outputsize - vocabsize; // split logits into token and duration logits const float tokenlogits =
  plogit; const float durationlogits = plogit + vocabsize; auto y = staticcast (std::distance( tokenlogits, std::maxelement(tokenlogits, tokenlogits +
  vocabsize))); // apply logsoftmax to token logits and get log probability std::copy(tokenlogits, tokenlogits + vocabsize, tokenlogitscopy.begin());
  logsoftmax(tokenlogitscopy.data(), vocabsize); float logprob = tokenlogitscopy[y]; // note that skip can be 0 skip = staticcast (std::distance(
  durationlogits, std::maxelement(durationlogits, durationlogits + numdurations))); if (y != blankid) { ans.tokens.pushback(y); ans.timestamps.pushback(t);
  ans.durations.pushback(skip); ans.yslogprobs.pushback(logprob); decoderinputpair = builddecoderinput(y, model-allocator()); decoderoutputpair =
  model-rundecoder(std::move(decoderinputpair.first), std::move(decoderinputpair.second), std::move(decoderoutputpair.second)); tokensthisframe += 1; } if (skip
  0) { tokensthisframe = 0; } if (tokensthisframe = maxtokensperframe) { tokensthisframe = 0; skip = 1; } if (y == blankid && skip == 0) { tokensthisframe = 0;
  skip = 1; } } // for (int32t t = 0; t < numrows; t += skip) return ans; } std::vector offlinetransducergreedysearchnemodecoder::decode( ort::value encoderout,
  ort::value encoderoutlength, offlinestream /ss = nullptr/, int32t /n= 0/) { auto shape = encoderout.gettensortypeandshapeinfo().getshape(); int32t batchsize =
  staticcast (shape[0]); int32t dim1 = staticcast (shape[1]); int32t dim2 = staticcast (shape[2]); auto lengthtype =
  encoderoutlength.gettensortypeandshapeinfo().getelementtype(); if ((lengthtype != onnxtensorelementdatatypeint32) && (lengthtype !=
  onnxtensorelementdatatypeint64)) { sherpaonnxloge("unsupported encoderoutlength data type: %d", staticcast (lengthtype)); sherpaonnxexit(-1); } const float p
  = encoderout.gettensordata (); std::vector ans(batchsize); for (int32t i = 0; i != batchsize; ++i) { const float thisp = p + dim1 dim2 i; int32t thislen =
  lengthtype == onnxtensorelementdatatypeint32 ? encoderoutlength.gettensordata ()[i] : encoderoutlength.gettensordata ()[i]; if (istdt) { ans[i] =
  decodeonetdt(thisp, thislen, dim2, model, blankpenalty); } else { ans[i] = decodeone(thisp, thislen, dim2, model, blankpenalty); } } return an

### id: W6-C14#a3cff1d98f

- **cid:** W6-C14
- **claim:** dictatr's Go binding (sherpa-onnx-go v1.13.8) exposes per-token log-probabilities in OfflineRecognizerResult as YsLogProbs []float32.
- **quote:** YsLogProbs []float32
- **judges_said:** The bare field 'YsLogProbs []float32' does not show that it is per-token or that it belongs to OfflineRecognizerResult.
- **window:** r lm score } type offlinemodelconfig struct { transducer offlinetransducermodelconfig paraformer offlineparaformermodelconfig nemoctc
  offlinenemoencdecctcmodelconfig whisper offlinewhispermodelconfig tdnn offlinetdnnmodelconfig sensevoice offlinesensevoicemodelconfig moonshine
  offlinemoonshinemodelconfig fireredasr offlinefireredasrmodelconfig funasrnano offlinefunasrnanomodelconfig dolphin offlinedolphinmodelconfig zipformerctc
  offlinezipformerctcmodelconfig canary offlinecanarymodelconfig wenetctc offlinewenetctcmodelconfig omnilingual offlineomnilingualasrctcmodelconfig medasr
  offlinemedasrctcmodelconfig fireredasrctc offlinefireredasrctcmodelconfig qwen3asr offlineqwen3asrmodelconfig coheretranscribe
  offlinecoheretranscribemodelconfig tokens string // path to tokens.txt // number of threads to use for neural network computation numthreads int // 1 to print
  model meta information while loading debug int // optional. valid values: cpu, cuda, coreml provider string // optional. specify it for faster model
  initialization. modeltype string modelingunit string // optional. cjkchar, bpe, cjkchar+bpe bpevocab string // optional. telespeechctc string // optional. }
  // configuration for the offline/non-streaming recognizer. type offlinerecognizerconfig struct { featconfig featureconfig modelconfig offlinemodelconfig
  lmconfig offlinelmconfig // valid decoding method: greedysearch, modifiedbeamsearch decodingmethod string // used only when decodingmethod is
  modifiedbeamsearch. maxactivepaths int hotwordsfile string hotwordsscore float32 blankpenalty float32 rulefsts string rulefars string hr
  homophonereplacerconfig } // it wraps a pointer from c type offlinerecognizer struct { impl c.structsherpaonnxofflinerecognizer } // it wraps a pointer from c
  type offlinestream struct { impl c.structsherpaonnxofflinestream } // it contains recognition result of an offline stream. type offlinerecognizerresult struct
  { text string tokens []string timestamps []float32 durations []float32 yslogprobs []float32 lang string emotion string event string } func
  newcofflinerecognizerconfig(config offlinerecognizerconfig) c.structsherpaonnxofflinerecognizerconfig { c := c.structsherpaonnxofflinerecognizerconfig{}
  c.featconfig.samplerate = c.int(config.featconfig.samplerate) c.featconfig.featuredim = c.int(config.featconfig.featuredim) c.modelconfig.transducer.encoder =
  c.cstring(config.modelconfig.transducer.encoder) c.modelconfig.transducer.decoder = c.cstring(config.modelconfig.transducer.decoder)
  c.modelconfig.transducer.joiner = c.cstring(config.modelconfig.transducer.joiner) c.modelconfig.paraformer.model =
  c.cstring(config.modelconfig.paraformer.model) c.modelconfig.nemoctc.model = c.cstring(config.modelconfig.nemoctc.model) c.modelconfig.whisper.encoder =
  c.cstring(config.modelconfig.whisper.encoder) c.modelconfig.whisper.decoder = c.cstring(config.modelconfig.whisper.decoder) c.modelconfig.whisper.language =
  c.cstring(config.modelconfig.whisper.language) c.modelconfig.whisper.task = c.cstring(config.modelconfig.whisper.task) c.modelconfig.whisper.tailpaddings =
  c.int(config.modelconfig.whisper.tailpaddings) c.modelconfig.whisper.enabletokentimestamps = c.int(config.modelconfig.whisper.enabletokentimestamps)
  c.modelconfig.whisper.enablesegmenttimestamps = c.int(config.modelconfig.whisper.enablesegmenttimestamps) c.modelconfig.tdnn.model =
  c.cstring(config.modelconfig.tdnn.model) c.modelconfig.sensevoice.model = c.cstring(config.modelconfig.sensevoice.model) c.modelconfig.sensevoice.language =
  c.cstring(config.modelconfig.sensevoice.language) c.modelconfig.sensevoice.useitn = c.int(config.modelconfig.sensevoice.useinversetextnormalization)
  c.modelconfig.moonshine.preprocessor = c.cstring(config.modelconfig.moonshine.preprocessor) c.modelconfig.moonshine.encoder =
  c.cstring(config.modelconfig.moonshine.encoder) c.modelconfig.moonshine.uncacheddecoder = c.cstring(config.modelconfig.moonshine.uncacheddecoder)
  c.modelconfig.moonshine.cacheddecoder = c.cstring(config.modelconf

### id: W6-C16#d23dd06fc7

- **cid:** W6-C16
- **claim:** The sherpa-onnx v1.13.8 NeMo transducer recognizer builds its final result by passing decoder output through the shared Convert function.
- **quote:** auto r = Convert(results[i], symbol_table_, frame_shift_ms,
- **judges_said:** The code fragment does not show that this call builds the 'final result' of the NeMo transducer recognizer.
- **window:** scores.insert(currentscores.end(), numdefaulthws, config.hotwordsscore); } else if (currentscores.empty() && !boostscores.empty()) {
  currentscores.insert(currentscores.end(), numhws, config.hotwordsscore); currentscores.insert(currentscores.end(), boostscores.begin(), boostscores.end()); }
  else { // do nothing. } auto contextgraph = std::makeshared ( current, config.hotwordsscore, currentscores); return std::makeunique (config.featconfig,
  contextgraph); } std::uniqueptr createstream() const override { return std::makeunique (config.featconfig, hotwordsgraph); } void decodestreams(offlinestream
  ss, int32t n) const override { auto memoryinfo = ort::memoryinfo::createcpu(ortdeviceallocator, ortmemtypedefault); int32t featdim = ss[0]-featuredim();
  std::vector features; features.reserve(n); std::vector<std::vector featuresvec(n); std::vector featureslengthvec(n); for (int32t i = 0; i != n; ++i) { auto f
  = ss[i]-getframes(); int32t numframes = f.size() / featdim; featureslengthvec[i] = numframes; featuresvec[i] = std::move(f); std::array<int64t, 2 shape =
  {numframes, featdim}; ort::value x = ort::value::createtensor( memoryinfo, featuresvec[i].data(), featuresvec[i].size(), shape.data(), shape.size());
  features.pushback(std::move(x)); } std::vector<const ort::value featurespointer(n); for (int32t i = 0; i != n; ++i) { featurespointer[i] = &features[i]; }
  std::array<int64t, 1 featureslengthshape = {n}; ort::value xlength = ort::value::createtensor( memoryinfo, featureslengthvec.data(), n,
  featureslengthshape.data(), featureslengthshape.size()); ort::value x = padsequence(model-allocator(), featurespointer, 0); auto t =
  model-runencoder(std::move(x), std::move(xlength)); // t[0] encoderout, float tensor, (batchsize, dim, t) // t[1] encoderoutlength, int64 tensor, (batchsize,)
  ort::value encoderout = transpose12(model-allocator(), &t[0]); auto results = decoder-decode(std::move(encoderout), std::move(t[1]), ss, n); int32t
  frameshiftms = 10; for (int32t i = 0; i != n; ++i) { auto r = convert(results[i], symboltable, frameshiftms, model-subsamplingfactor()); // remove leading
  space from bpe tokenization if (!r.text.empty() && r.text.front() == ' ') { r.text.erase(0, 1); } r.text = applyinversetextnormalization(std::move(r.text));
  r.text = applyhomophonereplacer(std::move(r.text)); ss[i]-setresult(r); } } offlinerecognizerconfig getconfig() const override { return config; } private:
  void postinit() { int32t featdim = model-featuredim(); if (featdim 0) { config.featconfig.featuredim = featdim; } config.featconfig.nemonormalizetype =
  model-featurenormalizationmethod(); if (model-isgigaam()) { config.featconfig.lowfreq = 0; config.featconfig.highfreq = 8000; config.featconfig.removedcoffset
  = false; config.featconfig.preemphcoeff = 0; config.featconfig.windowtype = "hann"; config.featconfig.featuredim = 64; // see //
  https://github.com/salute-developers/gigaam/blob/main/gigaam/preprocess.pyl68 // // gigaam uses nfft 400 config.featconfig.roundtopoweroftwo = false; } else {
  config.featconfig.lowfreq = 0; // config.featconfig.highfreq = 8000; config.featconfig.islibrosa = true; config.featconfig.removedcoffset = false; //
  config.featconfig.windowtype = "hann"; } int32t vocabsize = model-vocabsize(); // check the blank id if (!symboltable.contains(" ")) {
  sherpaonnxloge("tokens.txt does not include the blank token "); sherpaonnxexit(-1); } if (symboltable[" "] != vocabsize - 1) { sherpaonnxloge(" is not the
  last token!"); sherpaonnxexit(-1); } if (symboltable.numsymbols() != vocabsize) { sherpaonnxloge("number of lines in tokens.txt %d != %d (vocabsize)",
  symboltable.numsymbols(), vocabsize); sherpaonnxexit(-1); } } void inithotwords() { // each line in hotwordsfile contains space-separated words auto is =
  openinputfile(config.hotwordsfile); if (!is) { sherpaonnxloge("open hotwords file failed: '%s'", config.hotwordsfile.cstr()); sherpaonnxexit(-1); } if
  (!encodehotwords(is, config.modelconfig.modelingunit, symboltable, bpeencoder.get(), &hotwords, &boostscores)) { sherpaonnxloge( "some hotwords fa

### id: W6-C19#d8965dac7f

- **cid:** W6-C19
- **claim:** A deliberation second pass that attends to acoustics and first-pass hypotheses gave 12% relative WER reduction over LAS rescoring on Google Voice
  Search and 23% on a proper-noun set.
- **quote:** The proposed deliberation model achieves 12% relative WER reduction compared to LAS rescoring in Google Voice Search (VS) tasks, and 23% reduction
  on a proper noun test set.
- **judges_said:** The quote does not mention the second pass 'attends to acoustics and first-pass hypotheses'.
- **window:** url: https://arxiv.org/abs/2003.07962 content-type: text/markdown method: arxiv notes: fetched via arxiv api --- deliberation model based two-pass
  end-to-end speech recognition authors: ke hu, tara n. sainath, ruoming pang, rohit prabhavalkar published: 2020-03-17 categories: eess.as, cs.cl, cs.sd arxiv:
  2003.07962 --- abstract end-to-end (e2e) models have made rapid progress in automatic speech recognition (asr) and perform competitively relative to
  conventional models. to further improve the quality, a two-pass model has been proposed to rescore streamed hypotheses using the non-streaming listen, attend
  and spell (las) model while maintaining a reasonable latency. the model attends to acoustics to rescore hypotheses, as opposed to a class of neural correction
  models that use only first-pass text hypotheses. in this work, we propose to attend to both acoustics and first-pass hypotheses using a deliberation network.
  a bidirectional encoder is used to extract context information from first-pass hypotheses. the proposed deliberation model achieves 12% relative wer reduction
  compared to las rescoring in google voice search (vs) tasks, and 23% reduction on a proper noun test set. compared to a large conventional model, our best
  model performs 21% relatively better for vs. in terms of computational complexity, the deliberation decoder has a larger size than the las decoder, and hence
  requires more computations in second-pass decoding.

### id: W6-C24#c62f7134da

- **cid:** W6-C24
- **claim:** The sherpa-onnx v1.13.8 Go binding returns per-token timestamps as Timestamps []float32 in recognizer results.
- **quote:** Timestamps []float32
- **judges_said:** The bare field does not show the timestamps are 'per-token' or are 'in recognizer results'.
- **window:** lconfig tonectc onlinetonectcmodelconfig tokens string // path to tokens.txt numthreads int // number of threads to use for neural network
  computation provider string // optional. valid values are: cpu, cuda, coreml debug int // 1 to show model meta information while loading it. modeltype string
  // optional. you can specify it for faster model initialization modelingunit string // optional. cjkchar, bpe, cjkchar+bpe bpevocab string // optional.
  tokensbuf string // optional. tokensbufsize int // optional. } // configuration for the feature extractor type featureconfig struct { // sample rate expected
  by the model. it is 16000 for all // pre-trained models provided by us samplerate int // feature dimension expected by the model. it is 80 for all //
  pre-trained models provided by us featuredim int } type onlinectcfstdecoderconfig struct { graph string maxactive int } type homophonereplacerconfig struct {
  dictdir string // unused lexicon string rulefsts string } // configuration for the online/streaming recognizer. type onlinerecognizerconfig struct {
  featconfig featureconfig modelconfig onlinemodelconfig // valid decoding methods: greedysearch, modifiedbeamsearch decodingmethod string // used only when
  decodingmethod is modifiedbeamsearch. it specifies // the maximum number of paths to keep during the search maxactivepaths int enableendpoint int // 1 to
  enable endpoint detection. // please see // https://k2-fsa.github.io/sherpa/ncnn/endpoint.html // for the meaning of rule1mintrailingsilence,
  rule2mintrailingsilence // and rule3minutterancelength. rule1mintrailingsilence float32 rule2mintrailingsilence float32 rule3minutterancelength float32
  hotwordsfile string hotwordsscore float32 blankpenalty float32 ctcfstdecoderconfig onlinectcfstdecoderconfig rulefsts string rulefars string hotwordsbuf
  string hotwordsbufsize int hr homophonereplacerconfig } // it contains the recognition result for a online stream. type onlinerecognizerresult struct { text
  string tokens []string timestamps []float32 json string } // the online recognizer class. it wraps a pointer from c. type onlinerecognizer struct { impl
  c.structsherpaonnxonlinerecognizer } // the online stream class. it wraps a pointer from c. type onlinestream struct { impl c.structsherpaonnxonlinestream }
  // free the internal pointer inside the recognizer to avoid memory leak. func deleteonlinerecognizer(recognizer onlinerecognizer) {
  c.sherpaonnxdestroyonlinerecognizer(recognizer.impl) recognizer.impl = nil } // the user is responsible to invoke deleteonlinerecognizer to free // the
  returned recognizer to avoid memory leak func newonlinerecognizer(config onlinerecognizerconfig) onlinerecognizer { c :=
  c.structsherpaonnxonlinerecognizerconfig{} c.featconfig.samplerate = c.int(config.featconfig.samplerate) c.featconfig.featuredim =
  c.int(config.featconfig.featuredim) c.modelconfig.transducer.encoder = c.cstring(config.modelconfig.transducer.encoder) defer
  c.free(unsafe.pointer(c.modelconfig.transducer.encoder)) c.modelconfig.transducer.decoder = c.cstring(config.modelconfig.transducer.decoder) defer
  c.free(unsafe.pointer(c.modelconfig.transducer.decoder)) c.modelconfig.transducer.joiner = c.cstring(config.modelconfig.transducer.joiner) defer
  c.free(unsafe.pointer(c.modelconfig.transducer.joiner)) c.modelconfig.paraformer.encoder = c.cstring(config.modelconfig.paraformer.encoder) defer
  c.free(unsafe.pointer(c.modelconfig.paraformer.encoder)) c.modelconfig.paraformer.decoder = c.cstring(config.modelconfig.paraformer.decoder) defer
  c.free(unsafe.pointer(c.modelconfig.paraformer.decoder)) c.modelconfig.zipformer2ctc.model = c.cstring(config.modelconfig.zipformer2ctc.model) defer
  c.free(unsafe.pointer(c.modelconfig.zipformer2ctc.model)) c.modelconfig.nemoctc.model = c.cstring(config.modelconfig.nemoctc.model) defer
  c.free(unsafe.pointer(c.modelconfig.nemoctc.model)) c.modelconfig.tonectc.model = c.cstring(config.modelconfig.tonectc.model) defer
  c.free(unsafe.pointer(c.modelconfig.tonectc.model)) c.modelconfig.t

### id: W6-C26#f9e947a0c1

- **cid:** W6-C26
- **claim:** Audhkhasi et al. conclude that word-frequency ROVER may not reduce WER below that of the best component system.
- **quote:** This leads us to conclude that the word frequency-based ROVER algorithm may not always reduce the WER beyond the WER of the best component ASR
  system.
- **judges_said:** The claim drops 'always' from 'may not always reduce the WER'.
- **window:** where (25) is the total number of word hypotheses, is the number of correct words, and is the label of the-th word (1 for correct and 0 for
  incorrect). a small value of indicates that the pdfs of the true error labels and estimated confidence scores are close. division by normalizes for the chance
  case when all the word confidence scores equal the prior probability of the word being correct. nce thus increases with better confidence score estimates.
  table iv shows the nce values and table v shows the eer values for the various asr systems and test set speakers. we obtain an average nce of 0.41 and an
  average eer of 0.17 over all the test cases. we next evaluate the utility of the estimated asr confidence scores by using them in n-best rover. b. rover wer
  we used the rover algorithm to perform fusion of 10-best lists obtained from different asr systems described in section iv-a. we adopted three strategies for
  this fusion which allowed us to test the diversity-rover wer link across different variants of the fusion rule. 1) word frequency-based rover: the traditional
  word fre- quency-based rover was the first fusion scheme. it results by giving all the weight to the average word frequency vector for each cohort set in (4)
  by setting. thefirst block of rows in table vi shows the wers obtained after 10-best fusion for different systems. we observe a reduction in wer with respect
  to the 1-best wer in table iii for 19 out of the 27 cases for 10-best fusion within each model (m1, m2, and m3) and within each training set (hub4, wsj, and
  icsi). we next compare the wers for the m1+m2+m3 row with the wers of the individual systems and observe that the rover wer is lower than the best component
  system's wer in 5 out of 9 cases. we observe that 10-best rover out-performs the wer of the best component system in 2 out of 9 cases when fusing across
  training sets in the last column block under wsj+hub4+icsi. the wers for fusion across models and training sets shows a similar trend. this leads us to
  conclude that the word frequency-based rover algorithm may not always reduce the wer beyond the wer of the best component asr system. our (24) <!-- page 8 --
  table vi summarizes the testing set wers forvarious asr systems after 10-best rover under various conditions. '+'denotes fusion of n-best list across training
  data sets and/or systems. e.g. the m1 + m2 + m3 row for the wsj data set indicates that we fused the top-3 hypotheses from the m1, m2, and m3 models before
  performing rover. oracle confidence-based rover performs appreciably better than unweighted rover while the crf confidence-based rover gives a minor
  improvement experiments in section v-c give a possible reason for this observation by showing that this variant of rover is unable to effectively utilize the
  inherent diversity in the n-best list. 2) oracle confidence-based rover: we next evaluated the wer of the oracle confidence-weighted rover algorithm to find
  out the lower bound on the wer after n-best fusion. each hypothesis word in the n-best list is assigned a confidence score of 1 if it is correct with respect
  to the human-generated transcriptions and 0 otherwise. we used this oracle confidence score in (4) and tuned the trade-off parameter using cross-validation.
  the second block of rows in table vi shows the wer after oracle confidence-weighted rover for various cases. we observe a significant reduction in wer with
  respect to the unweighted rover wer for all cases. the best performance is obtained when the 10-best list is composed of decoded sentences from all three
  models and asr systems trained on all three training data sets.7 this is intuitive because such a 10-best list is very diverse and each sentence hypothesis
  makes complementary errors. the oracle confidence-weighted rover fusion rule is expected to utilize this diversity much better than simple word
  frequency-based rover. we illustrate this point through further experiments using the ambiguity decomposition in section v-c. 3) crf confidence-based rover:
  our final fusion rule uses the confidence scores generated by the crf-based system described in section iv-b for r

### id: W6-C27#c4d30b78f9

- **cid:** W6-C27
- **claim:** In Doutre et al.'s Spanish results, the teacher ensemble had a teacher WER of 18.1, worse than the 16.4 of the single MD-RNNT teacher.
- **quote:** | Spanish    | MD-RNNT          | 16.4                   | 33.4                   | |            | YT-RNNT          | 18.6                   | 23.4
  | |            | YT-CTC           | 20.2                   | 16.9                   | |            | Teacher ensemble | 18.1                   | 16.4
  |
- **judges_said:** The table columns are unlabeled, so it is not stated that 18.1 and 16.4 are 'teacher WER'.
- **window:**  lstm multi-domain yt-rnnt 16 blocks 1 lstm youtube yt-ctc 16 blocks 1 layer youtube 3 experiments on youtube data we confirm our method on
  youtube data in three different languages: spanish, portuguese, and french. for each language, we are given three non-streaming teacher models, later combined
  with rover. to ensure a fair comparison, we use the same streaming rnn-t student model in all experiments. 3.1 evaluation set we evaluate our models on
  yt-long, a set of utterances generated by sampling and hand-transcribing popular youtube videos based on their view counts. the length of utterances varies
  between 40 seconds and 30 minutes. when decoding an utterance, no segmentation is applied: the whole utterance is being processed at once. 3.2 training data
  as in [1], we train our teacher models on confisland data [25]. the data is semi-supervised and has been acquired from a set of videos with transcripts
  uploaded by youtube video owners. then, as described in [25], only part of the audio where the transcript matches the audio with a certain confidence is being
  kept for training. approximately 30% to 50% of the audio is kept, depending on the language. as for our unsupervised set yt-segments, we randomly segment the
  audio of the original set of confisland into utterances of lengths varying uniformly between 5 and 15 seconds. since yt-segments are unlabeled, we can use all
  the data, even if the user uploaded transcripts are missing or incorrect. the size of each data set is described in table 2. table 2: number of hours of the
  confisland and yt-segments data sets for different languages. confisland yt-segments --------- ---------- ----------- spanish 13,000 41,000 french 10,000
  29,000 portugese 2,500 5,000 3.3 results table 3: wers of a streaming conformer student model trained on yt-segments, distilled from non-streaming teacher
  models. teacher model teacher wer on yt-long student wer on yt-long ---------- ---------------- ---------------------- ---------------------- spanish md-rnnt
  16.4 33.4 yt-rnnt 18.6 23.4 yt-ctc 20.2 16.9 teacher ensemble 18.1 16.4 portuguese md-rnnt 29.1 31.9 yt-rnnt 22.8 26.7 yt-ctc 24.8 23.0 teacher ensemble 21.9
  20.5 french md-rnnt 31.9 42.8 yt-rnnt 18.8 23.6 yt-ctc 21.0 16.6 teacher ensemble 20.2 16.7 table 4: relative change of streaming students wers, compared to
  their respective non-streaming teachers. the lower the increase the better. when multiple teachers are involved, the wer of the best teacher is used. baseline
  [1] our streaming student --------- ------------------------- --------------------- spanish +50% +0% portugese +24% -6% french +34% -11% in table 3 we compare
  how well the same streaming rnn-t model performs when trained from different teachers and from the ensemble of teachers. we note that, despite the higher wer
  of ctc models, they are better teachers than their non-streaming rnn-t counterparts. in particular, rnn-t students trained from ctc teachers surpass their
  teachers on yt-long. when using the model ensemble, teacher performance not only improves, but also its corresponding student. the gap between the best
  streaming student and the best non-streaming teacher is significantly reduced. specifically, table 4 and table 5 show the improvement over the results in [1]:
  by using an ensemble of teachers and a rnn-t student model, we outperform baselines trained from single non-streaming rnn-t teachers on similar data. the
  relative improvement in wer varies between 27% for portuguese and 42% for spanish. table 5: comparison of the wer of streaming models in this paper compared
  with streaming baselines [1] trained on similar data. spanish portuguese french --------------------------------------------------------------- -------
  ---------- ------ streaming rnn-t on confisland [1] 35.9 30.8 34.5 baseline streaming student [1] 28.0 28.3 25.0 our streaming student 16.4 20.5 16.7 relative
  improvement relative to the baseline streaming student 41% 27% 13% 3.4 ctc vs rnn-t teachers includegraphics [width=7.5cm]figures/ctcrnnt.png figure 4:
  comparing a rnn-t streaming student mode

### id: W6-C28#11a012d927

- **cid:** W6-C28
- **claim:** In Doutre et al.'s French results, the teacher ensemble's WER of 20.2 was worse than the 18.8 of the single YT-RNNT teacher.
- **quote:** | French     | MD-RNNT          | 31.9                   | 42.8                   | |            | YT-RNNT          | 18.8                   | 23.6
  | |            | YT-CTC           | 21.0                   | 16.6                   | |            | Teacher ensemble | 20.2                   | 16.7
  |
- **judges_said:** The table columns are unlabeled, so it is not stated that 20.2 and 18.8 are teacher WER.
- **window:** es: spanish, portuguese, and french. for each language, we are given three non-streaming teacher models, later combined with rover. to ensure a
  fair comparison, we use the same streaming rnn-t student model in all experiments. 3.1 evaluation set we evaluate our models on yt-long, a set of utterances
  generated by sampling and hand-transcribing popular youtube videos based on their view counts. the length of utterances varies between 40 seconds and 30
  minutes. when decoding an utterance, no segmentation is applied: the whole utterance is being processed at once. 3.2 training data as in [1], we train our
  teacher models on confisland data [25]. the data is semi-supervised and has been acquired from a set of videos with transcripts uploaded by youtube video
  owners. then, as described in [25], only part of the audio where the transcript matches the audio with a certain confidence is being kept for training.
  approximately 30% to 50% of the audio is kept, depending on the language. as for our unsupervised set yt-segments, we randomly segment the audio of the
  original set of confisland into utterances of lengths varying uniformly between 5 and 15 seconds. since yt-segments are unlabeled, we can use all the data,
  even if the user uploaded transcripts are missing or incorrect. the size of each data set is described in table 2. table 2: number of hours of the confisland
  and yt-segments data sets for different languages. confisland yt-segments --------- ---------- ----------- spanish 13,000 41,000 french 10,000 29,000
  portugese 2,500 5,000 3.3 results table 3: wers of a streaming conformer student model trained on yt-segments, distilled from non-streaming teacher models.
  teacher model teacher wer on yt-long student wer on yt-long ---------- ---------------- ---------------------- ---------------------- spanish md-rnnt 16.4
  33.4 yt-rnnt 18.6 23.4 yt-ctc 20.2 16.9 teacher ensemble 18.1 16.4 portuguese md-rnnt 29.1 31.9 yt-rnnt 22.8 26.7 yt-ctc 24.8 23.0 teacher ensemble 21.9 20.5
  french md-rnnt 31.9 42.8 yt-rnnt 18.8 23.6 yt-ctc 21.0 16.6 teacher ensemble 20.2 16.7 table 4: relative change of streaming students wers, compared to their
  respective non-streaming teachers. the lower the increase the better. when multiple teachers are involved, the wer of the best teacher is used. baseline [1]
  our streaming student --------- ------------------------- --------------------- spanish +50% +0% portugese +24% -6% french +34% -11% in table 3 we compare how
  well the same streaming rnn-t model performs when trained from different teachers and from the ensemble of teachers. we note that, despite the higher wer of
  ctc models, they are better teachers than their non-streaming rnn-t counterparts. in particular, rnn-t students trained from ctc teachers surpass their
  teachers on yt-long. when using the model ensemble, teacher performance not only improves, but also its corresponding student. the gap between the best
  streaming student and the best non-streaming teacher is significantly reduced. specifically, table 4 and table 5 show the improvement over the results in [1]:
  by using an ensemble of teachers and a rnn-t student model, we outperform baselines trained from single non-streaming rnn-t teachers on similar data. the
  relative improvement in wer varies between 27% for portuguese and 42% for spanish. table 5: comparison of the wer of streaming models in this paper compared
  with streaming baselines [1] trained on similar data. spanish portuguese french --------------------------------------------------------------- -------
  ---------- ------ streaming rnn-t on confisland [1] 35.9 30.8 34.5 baseline streaming student [1] 28.0 28.3 25.0 our streaming student 16.4 20.5 16.7 relative
  improvement relative to the baseline streaming student 41% 27% 13% 3.4 ctc vs rnn-t teachers includegraphics [width=7.5cm]figures/ctcrnnt.png figure 4:
  comparing a rnn-t streaming student model trained from ctc and rnn-t non-streaming teachers. the ctc model is a better teacher, despite having a higher wer.
  figure 4 and table 3 show that student models trained from ct

### id: W6-C29#7258ec9946

- **cid:** W6-C29
- **claim:** In Naderi et al.'s Table 3 (LLM correction of Whisper output), the Whisper Large V3 row shows WER 3.11 before and 3.34 after correction, a +7.4%
  relative change.
- **quote:** | Large V3  | 3.11  | 3.34            | (+7.4)  | 1.16 | 1.21            | (+4.3)  |
- **judges_said:** The row lacks column labels, so 'WER', 'before' and 'after correction' for 3.11 and 3.34 are not stated.
- **window:** ption of the task in table 1. in other prompts, we explicitly instruct the llm to make grammar corrections and to make changes that closely match
  the input transcription acoustically or phonetically. results for these different prompts in table 2 show that in particular providing more than one example
  and instructing to make phonetically plausible corrections improve the asr performance. for all following experiments, we therefore use prompt 4. table 2: wer
  (%, lower is better) on librispeech dev-clean of the original whisper tiny output and corrections with gpt-3.5-turbo-1106 for different prompts. prompt wer
  -------------------------------------------------- ---- original asr output 8.51 1: base prompt (with one example) 7.49 2: base prompt (with two examples)
  6.76 3: 2 + do correct grammar mistakes 6.90 4: 2 + ensure corrections are phonetically similar 6.65 5: 2 + 3 + 4 6.79 4.2 influence of asr performance we
  study the influence of asr performance on the llm corrections by comparing whisper models of different strength. as shown previously [10], less competitive
  asr models - whisper tiny and medium in our case - leave more room for improvement. we summarize the results in terms of wer and cer for the original asr and
  the llm-corrected transcripts (relative change in parentheses) on both development sets in table 3. while we observe improvements in wer with llm correction
  in most cases, the relative improvements in dev-other are smaller compared to the ones in dev-clean. this suggests that correcting errors in more difficult
  speech data also presents a greater challenge for the llm model. table 3: wer and cer of the original asr output and llm corrections with gpt-3.5-turbo-1106
  for different whisper models (relative change in parentheses). whisper wer cer --------- ----- --------------- ------- ---- --------------- ------- model asr
  +llm (rel. (%)) asr +llm (rel. (%)) dev-clean tiny 8.51 6.65 (-21.9) 3.49 3.08 (-11.7) medium 4.12 3.50 (-15.0) 1.79 1.42 (-20.7) large v3 3.11 3.34 (+7.4)
  1.16 1.21 (+4.3) dev-other tiny 17.03 14.87 (-12.7) 8.16 7.71 (-5.5) medium 6.54 6.19 (-5.4) 2.96 2.90 (-2.0) large v3 4.62 4.59 (-0.6) 1.83 1.89 (+3.3) 4.3
  confidence-based filtering in figure 2 (left) we show the wers for various sentence-level confidence thresholds for all whisper models on the librispeech
  dev-clean subset. transcriptions with a confidence score higher than the threshold are not passed to the llm for correction. the figure shows that the optimal
  value for the threshold is 0.95 for tiny and medium models while the large model is not sensitive to the threshold. figure 2 (right) shows the effect of
  varying the lowest-word confidence thresholds. a value of 0.7 provides a good trade-off of stable asr performance and reducing the number of utterances that
  needs to be corrected by the llm. we observed similar patterns for both methods on dev-other. figure 2: wer for various sentence-level (left) and lowest-word
  (right) confidence thresholds for tiny, medium, and large v3 whisper models applied on dev-clean dataset with gpt-3.5-turbo-1106. 4.3.1 correction of specific
  words in this experiment, we pass both the asr transcriptions and a list of words with confidence scores below a predefined threshold to the llm. 11 1
  replacing sentences 2-3 in prompt 4 from table 2 with "you will be presented with an asr transcription in json format with keys: text and lowconfidencewords,
  where the text is the asr transcription and lowconfidencewords contains the list of words in the transcription with low confidence scores. your task is to
  correct any errors in the transcription. if you come across errors in asr transcription, make sure that you correct only words from within the
  lowconfidencewords list and your corrections should closely match the original transcription acoustically or phonetically." figure 3 presents the wer results
  for various confidence thresholds. refer to caption figure 3: wer for various thresholds for specific low-confidence words with tiny whisper model applied

### id: W6-C30#468410c41a

- **cid:** W6-C30
- **claim:** In Imai et al., GPT-4 correction over the ensemble's hypotheses had higher WER on complex datasets, underperforming even the mean system WER on the
  Sawyer child-speech set.
- **quote:** Conversely, GPT-4 exhibits a higher WER, particularly for more complex datasets like Sawyer, where it even underper- forms compared to the mean
  WER.
- **judges_said:** The quote does not mention 'the ensemble's hypotheses' or that Sawyer is a 'child-speech' set.
- **window:**  by (ma et al., 2023c), we used gpt-4 zero-shot to perform asr error correction over transcripts from an ensemble of asr models. following limited
  experimentation, we used the prompt shown in figure 5. the capitalization in the prompt is important for best results. 7.4 error correction results the
  results of the three transcription error correction methods are shown in tables 8 and 9. we present the results in two separate tables because subsets of the
  datasets were used during the finetuning process for the t5 model, as described in section 7.2. table 8 compares wer across different datasets, illustrating
  the effectiveness of each method per dataset. table 9 provides an aggregated view of wer across all methods, highlighting the overall performance trends.
  these results include: (1) oracle performance: the lowest possible wer achievable using all tokens from transcripts output by the six asrs; (2) baseline
  performance: the wer of the top-performing asr for each audio file; and (3) mean: the average wer of the six asr systems. the baseline and mean values are
  equivalent to the minimum and mean values in ta- <!-- page 8 -- oraclebaselinemeanrovergpt-4 ---------------------------------
  datasetwerswf-werwerswf-werwerswf-werwerswf-werwerswf-wer sawyer0.490.530.650.641.981.830.990.976.604.79 cameron0.480.530.590.611.101.150.810.810.971.01
  chime-50.240.280.390.391.060.960.660.640.970.80 ami0.130.190.160.210.550.570.330.340.480.48 covid0.220.270.310.350.610.660.400.410.810.55
  spgi0.010.050.020.050.170.210.050.070.040.07 table 8: comparison of wer across error correction methods by dataset metricoraclebaselinemeanrovergpt-4ft-t5
  --------------------- wer0.260.360.910.541.647.21 swf-wer0.310.370.900.541.287.22 table 9: comparison of wer across error correction methods ble 2. rover
  outperforms. table 8 shows that rover outperforms the mean wer across different datasets. this indicates rover's effectiveness in leveraging multiple asr
  outputs to improve transcription accuracy. conversely, gpt-4 exhibits a higher wer, particularly for more complex datasets like sawyer, where it even
  underper- forms compared to the mean wer. this suggests that while gpt-4 shows promise for transcription error correction of clean speech (as the literature
  suggests with clean speech such as librispeech), it struggles with more complex audio scenarios. hallucinations in fine-tuned t5. despite its potential, the
  performance of ft-t5 is significantly worse than that of the other methods. also, we observed hallucinations in the output from the ft-t5 model, where the
  same word was repeated multiple times. this issue may be due to the limited amount of data available for fine-tuning. 8 conclusions and future work in this
  study, we have provided a comprehensive evaluation of the accuracy of state of the art open-source asr systems on naturally occurring human conversations
  covering a range of acoustic and speaker characteristics. in contrast to its bench- mark performances on various datasets, whisper's performance on
  challenging audio conditions was ineffective and exhibited hallucination issues. our analysis indicates a gender bias in asr performance for most systems,
  with male speakers ex- periencing higher wer compared to female speakers. additionally, speaker age significantly impacts asr performance, with younger adult
  speakers generally achieving lower wer. these findings emphasize the need for asr systems to account for demographic factors to improve accuracy. among the
  error correction methods evaluated, rover consistently outperformed others, demon- strating its effectiveness in leveraging ensembles of asr systems to
  enhance transcription accuracy. another advantage of rover is that the graph it generates can be used to identify regions of speech that likely need human
  editing, and potentially even to prioritize which regions to focus on when one has a limited budget or time for human editing. we leave this idea for future
  work. furthermore, while our study focused on the computational efficiency of a 1-best approach, we acknowledge that an n-best approach could provide richer
  context. future work cou

### id: W7-C01#4694595b84

- **cid:** W7-C01
- **claim:** Production ITN systems mostly use hand-written WFST grammars because ITN has extremely low tolerance for unrecoverable errors.
- **quote:** Many state-of-the-art ITN systems use hand-written weighted finite-state transducer(WFST) grammars since this task has extremely low tolerance to
  unrecoverable errors.
- **judges_said:** The quote says 'Many state-of-the-art' systems, not that 'production' systems 'mostly' use WFST grammars.
- **window:** url: https://arxiv.org/pdf/2104.05055 content-type: text/markdown method: arxiv notes: fetching pdf for full content...; pdf converted via markit
  --- nemo inverse text normalization: from development to production authors: yang zhang, evelina bakhturina, kyle gorman, boris ginsburg published: 2021-04-11
  categories: cs.cl, cs.sd, eess.as arxiv: 2104.05055 --- abstract inverse text normalization (itn) converts spoken-domain automatic speech recognition (asr)
  output into written-domain text to improve the readability of the asr output. many state-of-the-art itn systems use hand-written weighted finite-state
  transducer(wfst) grammars since this task has extremely low tolerance to unrecoverable errors. we introduce an open-source python wfst-based library for itn
  which enables a seamless path from development to production. we describe the specification of itn grammar rules for english, but the library can be adapted
  for other languages. it can also be used for written-to-spoken text normalization. we evaluate the nemo itn library using a modified version of the google
  text normalization dataset. --- full paper <!-- page 1 -- nemo inverse text normalization: from development to production yang zhang1, evelina bakhturina1 ,
  kyle gorman2, boris ginsburg1 1nvidia 2google and the graduate center, city university of new york 1fyangzhang, ebakhturina, bginsburg abstract inverse text
  normalization (itn) converts spoken-domain automatic speech recognition (asr) output into written-domain text to improve the readability of the asr output.
  many state- of-the-art itn systems use hand-written weighted finite-state transducer (wfst) grammars since this task has extremely low tolerance to
  unrecoverable errors. we introduce an open-source python wfst-based library for itn which enables a seamless path from development to production. we describe
  the speci- fication of itn grammar rules for english, but the library can be adapted for other languages. it can also be used for written- to-spoken text
  normalization. we evaluate the nemo itn library using a modified version of the google text normalization dataset. 1. introduction inverse text normalization
  (itn) is the process of converting spoken text to its written form. itn is commonly used to convert the output of an automatic speech recognition (asr) system
  to increase the readability for users and automatic down- stream processes [1], such as extraction of time-related information. a sentence can be tokenized
  into plain tokens and non- standard words [2], also known as semiotic classes, e.g. car-dinals, ordinals, date, see figure 1. itn is one of the most
  challenging natural language processing tasks: 1) it is highly language-d

### id: W7-C02#6b7364f048

- **cid:** W7-C02
- **claim:** NeMo's English WFST ITN grammars score 12.7% WER on full sentences of the Google Text Normalization test data, against 0.9% for Sunkara et al.'s
  neural model with covering grammars, which the authors call not comparable.
- **quote:** Their best results of 0.9% WER on full sentences on the test data is not comparable to the 12.7% that we achieve with our tool, see Table 1.
- **judges_said:** The quote does not name 'English WFST' grammars, the 'Google Text Normalization' data, or a 'neural model with covering grammars'.
- **window:** ation across a variety of languages. to do this, we can replace the grammars for all classes. the classification grammars will be mostly
  language-specific, whereas the verbalization grammars should need fewer changes. 4. evaluation 4.1. dataset the google text normalization dataset [7] consists
  of 1.1 billion words of english text from wikipedia, divided across 100 files. the normalized text is obtained with the kestrel text normalization system [7].
  although a large fraction of this dataset can be reused for itn by swapping input with output, the dataset is not bijective. for example,1,000 ! "one
  thousand", 1000! "one thousand", 3:00pm! "three p m", 3 pm! "three p m" are valid data samples for normalization but the inverse does not hold for itn. as a
  consequence, we expect the accuracy of itn to be lower on the dataset ("orignal"), see table 1. therefore, we used regex rules to disambiguate samples where
  possible ("cleaned"). 4.2. results we evaluated the itn system on the original and cleaned dataset using the exact match score, the metric most commonly
  reported for tn [7, 5]. the test results for semiotic tokens and full sentences are shown in table 1. note that we only re- port results for semiotic classes
  for which we provided grammars. for some classes like date the samples are too het- erogeneous so the accuracy is low. for comparison, we used the
  word2number1 python package that converts spoken numbers into written numbers. however, the word2number only supports cardinal and ordinal and it cannot be
  applied to full utterances. it makes detrimental mistakes, for example "thirty million one hundred ninety thousand" is falsely con- verted to "30191190". in
  general, the exact match scores of word2number are lower than those of nemo itn, with a exact match of 98.5% for cardinal, and 78.65% for decimal on the
  cleaned dataset. the other work that reported itn results on the google dataset is sunkara et al [1], which uses a neural model with text covering grammars.
  their best results of 0.9% wer on full sentences on the test data is not comparable to the 12.7% that we achieve with our tool, see table 1. however, they
  reported that their baseline fst model reaches 14.4% wer which is similar to that of our tool. this shows that our tool provides a good baseline for text
  covering grammars with a neural network. 1 https://pypi.org/project/word2number/ <!-- page 4 -- class decimalfst(graphfst): def init(self):
  super().init(name="decimal", kind="classify") fractional = pynini.stringfile(getabspath("data/numbers/digit.tsv")) fractional =
  pynini.stringfile(getabspath("data/numbers/zero.tsv")) fractional = pynini.cross("o", "0") deletespace) fractional = pynini.closure(fractional + + fractional
  deletepoint = pynutil.delete("point") taggedfractional = pynutil.insert("fractionalpart: "") + fractional + pynutil.insert(""") taggedinteger =
  pynutil.insert("integerpart: "") + cardinal + pynutil.insert(""") decimal = taggedinteger + deletepoint + deleteextraspace + taggedfractional self.fst =
  self.addtokens(decimal).optimize() decimal grammar for classification figure 3: class decimalfst(graphfst): def init(self): super().init(name="decimal",
  kind="verbalize") integer = pynutil.delete("integerpart:") + deletespace + pynutil.delete(""") + pynini.closure(nemonotquote, 1) + pynutil.delete(""")
  fractional = pynutil.insert(".") + pynutil.delete("fractionalpart:") + deletespace + pynutil.delete(""") + pynini.closure(nemonotquote, 1) +
  pynutil.delete(""") graph = integer + fractional self.fst = self.deletetokens(graph).optimize() decimal grammar for verbalization figure 4: figure 5: in case
  of ambiguity the path with the smallest sum of weights will be chosen. here "twenty three" is transduced to "23" instead of "20 3". table 1: results on google
  text normalization test dataset. we used 92k tokens of the final file. class original tokens cleaned original accuracy % cleaned original wer % cleaned
  sentence 6955 6955 65.56 73.73 12.7 10.14 plain 62414 66284 99.1 99.1 1.1 1.1 cardinal 966 932 88.8 99.6 11.1 0.4 ordinal 95 86 90.5 100.0 19.0 0.0 decimal 89
  89 92.1 100.0 7.9 0.0 measure 127 1

### id: W7-C03#9589461058

- **cid:** W7-C03
- **claim:** Most NeMo ITN failures come from contextual disambiguation (e.g. 'two pounds' as weight or money) or from the long tail of special cases.
- **quote:** Most failing cases come from contextual disambiguation or the long tail of special cases.
- **judges_said:** The example 'two pounds' as weight or money is not in the quote.
- **window:** xt normalization test dataset. we used 92k tokens of the final file. class original tokens cleaned original accuracy % cleaned original wer %
  cleaned sentence 6955 6955 65.56 73.73 12.7 10.14 plain 62414 66284 99.1 99.1 1.1 1.1 cardinal 966 932 88.8 99.6 11.1 0.4 ordinal 95 86 90.5 100.0 19.0 0.0
  decimal 89 89 92.1 100.0 7.9 0.0 measure 127 127 26.0 96.1 151.4 3.0 money 29 29 37.9 93.1 67.8 5.7 date 2607 2607 76.8 94.9 16.8 10.6 5. conclusions we
  introduce the nemo itn toolkit - an open source python package for inverse text normalization based on wfsts. nemo itn is a python extension for sparrowhawk,
  google's open source c++ text normalization system. the framework provides a seamless route to sparrowhawk for deployment. we define and evaluate a set of
  grammars for english using pynini, a toolkit built on top of openfst. the toolkit is flexible and it can easily be adapted to other tasks such as text
  normalization and for text covering grammars in combination with neural models. we cleaned the google text normalization dataset and provided a baseline set
  of english grammars for inverse text normalization. the itn package and the grammars are open- sourced in the nemo toolkit [16]. 2 6. acknowledgements we
  would like to thank richard sproat for uploading the full google text normalization dataset and for his help with sparrowhawk. we would also like to thank
  vitaly lavrukhin, chris parisien, elena rastorgueva and our colleagues at nvidia for feedback. 7. references [1] m. sunkara, c. shivade, s. bodapati, and k.
  kirchhoff, "neural inverse text normalization," arxiv 2102.06380, 2021. [2] p. taylor, "text-to-speech synthesis," 2009. [3] r. sproat, "lightly supervised
  learning of text normalization: russian number names," in ieee spoken language technology workshop, 2010. [4] p. ebden and r. sproat, "the kestrel tts text
  normalization system," natural language engineering, vol. 21, 2015. 2 https://github.com/nvidia/nemo/tree/main/ nemotextprocessing 4.3. failing cases most
  failing cases come from contextual disambiguation or the long tail of special cases. for example, "two pounds" can be ei- ther 2 lb or £2, "second" can be 2nd
  or s. a larger input context may distinguish between different classes, for example to detect "£2" as money if it is preceded by the word "cost". this does
  not work for all cases, e.g. "i paid two pounds". for this reason, when designing a complete system of grammars like kestrel, the number of grammars goes up
  exponentially. other common failing cases are due to incomplete definitions. for example, if a measure acronym such as "volt"!v is not predefined, the system
  will fail to transduce "two volt"!2 v. these are relatively easy to add, but nonetheless need to be added explicitly. <!-- page 5 -- [5] h. zhang, r. sproat,
  a. h. ng, f. stahlberg, x. peng, k. gorman, and b. roark, "neural models of text normalization for speech applications," computational linguistics, vol. 45,
  2019. [6] m. mohri, weighted automata algorithms. berlin, heidelberg: springer berlin heidelberg, 2009, pp. 213-254. [online]. available:
  https://doi.org/10.1007/978-3-642-01492-5 6 [7] r. sproat and n. jaitly, "an rnn model of text normalization," in interspeech, 2017. [8] a. gutkin, l. ha, m.
  jansche, k. pipatsrisawat, and r. sproat, "tts for low resource languages: a bangla synthesizer," in 10th language resources and evaluation conference, 2016.
  [9] k. gorman, "pynini: a python library for weighted finite-state grammar compilation," in proceedings of the sigfsm workshop on statistical nlp and weighted
  automata, 2016. [10] m. ihori, a. takashima, and r. masumura, "large-context pointer-generator networks for spoken-to-written style conver- sion," in icassp,
  2020. [11] c. mansfield, m. sun, y. liu, a. gandhe, and b. hoffmeister, "neural text normalization with subword units," in proceedings of the 2019 conference
  of the north american chapter of the association for computational linguistics: human language technologies, volume 2 (industry papers), 2019. [12] s.
  pramanik and a. hussain, "text normalization using memory a

### id: W7-C05#9609e23814

- **cid:** W7-C05
- **claim:** Pynini, which NeMo ITN uses, compiles WFST grammars and exports them as OpenFst finite-state archive (FAR) files.
- **quote:** *Pynini* [9] is a popular Python package for writing WFST-based grammars with *OpenFst* as a backend and can export compiled grammars into
  *OpenFst* finite-state archive (FAR) files.
- **judges_said:** 'which NeMo ITN uses' is not stated in the quote.
- **window:**  systems use text normalization systems based on wfst grammars such as kestrel [4]. these systems consist of a huge set of language specific
  grammars. they are highly accurate. for example, kestrel has an accuracy of 99.9% on the google tn test dataset [5], whereas apple's rule-based itn has an
  estimated accuracy of 99% on internal data from an english virtual assistant application [15]. but it is hard to scale such a system across languages and the
  development takes significant effort and time, even for experienced linguists [5]. the second type of tn systems are nn-based models, typically seq2seq [10,
  11, 12]. training such models requires large datasets. collecting them manually shifts the challenge towards data labeling which also requires linguistic
  knowledge. thus, datasets are usually generated using wfst-based systems [7, 5, 1, 15]. adding a new rule or new semiotic class to an nn-based model requires
  both new data and model re- training. but the biggest weakness is that these systems can not information-preserving. make unrecoverable errors that are
  linguistically coherent but the third type are hybrid systems that employ a weak covering grammar to filter and correct the misreading [13, 14, 1, 5, 7].
  these grammars are much smaller than those in a fully fledged rule-based system. however, in case of a missing grammar these systems fall back to using the
  neural model which is why these systems' unrecoverable errors are still very much decided by the coverage of existing grammars. there are not many public tn
  datasets. the only relatively large public tn dataset is the google text normalization dataset [7], which was semi-automatically generated with kestrel [4].
  google has also released the c++ framework sparrowhawk [8], a pared-down open source version of kestrel with- <!-- page 2 -- pipeline of nemo inverse text
  normalization figure 1: out its grammars. the most popular library for wfst is openfst, which is highly optimized for large graphs and inference. pynini [9]
  is a popular python package for writing wfst-based grammars with openfst as a backend and can export compiled grammars into openfst finite-state archive (far)
  files. 3. nemo itn framework our goal was to build a python extension of sparrowhawk [8]. following sparrowhawk design we use a two stage normalization
  pipeline that first detects semiotic tokens (classification) and then converts these to written form (verbalization). both stages consume a single wfst
  grammar. nemo itn allows exporting these grammars as far files, which can then be di- rectly plugged into sparrowhawk for production, see figure 2. 3.1. api
  design the framework defines the following apis that are called in sequence, see figure 1: classify: str- str parse: str- list[dict] generatereorderings:
  list[dict]- list[str] verbalize: str- str classify() creates a linear automaton from the input string and composes it with the final classification wfst,
  which trans- duces numbers and inserts semantic tags. parse() parses the tagged string into a list of key-value items representing the different semiotic
  tokens. generate reorderings() is a generator function which takes the parsed tokens and generates string serializations with different reorderings of the
  key-value items. this is important since wfsts can only process input linearly, but the word order can change from spoken to written form (e.g., "three
  dollars" ! $3). to align with sparrowhawk, we also have the option of fix- ing the order in case the verbalization should depend on the input, using the field
  preserve order: true. this is used for date, where "may third"! "may 3" and "the third of may"! "3 may". verbalize() takes the intermediate string
  representation and composes it with the final verbalization wfst, which removes the tags and returns the written form. 3.2. pynini grammars we use the python
  package pynini [9] to write and compile grammars that transduce a string into another string. for all wfst, we use tropical semi-rings - the default wfst type
  in openfst and pynini. this type is recommended for operations such as shortestpath on the lattice for transduction, where the path weight is simply the

### id: W7-C07#2a7a3ffec8

- **cid:** W7-C07
- **claim:** sherpa-onnx's ITN example passes a Chinese number rule FST (itn_zh_number.fst) to the recognizer as rule_fsts.
- **quote:** rule_fsts = "./itn_zh_number.fst"
- **judges_said:** The bare assignment does not show the FST being passed 'to the recognizer' or that it is a Chinese number rule.
- **window:** url: https://raw.githubusercontent.com/k2-fsa/sherpa-onnx/master/python-api-examples/inverse-text-normalization-online-asr.py content-type:
  text/plain method: github-raw notes: fetched raw:
  https://raw.githubusercontent.com/k2-fsa/sherpa-onnx/master/python-api-examples/inverse-text-normalization-online-asr.py --- !/usr/bin/env python3 copyright
  (c) 2024 xiaomi corporation """ this script shows how to use inverse text normalization with streaming asr. usage: (1) download the test model wget
  https://github.com/k2-fsa/sherpa-onnx/releases/download/asr-models/sherpa-onnx-streaming-zipformer-bilingual-zh-en-2023-02-20.tar.bz2 (2) download rule fst
  wget https://github.com/k2-fsa/sherpa-onnx/releases/download/asr-models/itnzhnumber.fst please refer to
  https://github.com/k2-fsa/colab/blob/master/sherpa-onnx/itnzhnumber.ipynb for how itnzhnumber.fst is generated. (3) download test wave wget
  https://github.com/k2-fsa/sherpa-onnx/releases/download/asr-models/itn-zh-number.wav (4) run this script python3
  ./python-api-examples/inverse-text-normalization-online-asr.py """ from pathlib import path import sherpaonnx import soundfile as sf def createrecognizer():
  encoder = "./sherpa-onnx-streaming-zipformer-bilingual-zh-en-2023-02-20/encoder-epoch-99-avg-1.int8.onnx" decoder =
  "./sherpa-onnx-streaming-zipformer-bilingual-zh-en-2023-02-20/decoder-epoch-99-avg-1.onnx" joiner =
  "./sherpa-onnx-streaming-zipformer-bilingual-zh-en-2023-02-20/joiner-epoch-99-avg-1.int8.onnx" tokens =
  "./sherpa-onnx-streaming-zipformer-bilingual-zh-en-2023-02-20/tokens.txt" rulefsts = "./itnzhnumber.fst" if ( not path(encoder).isfile() or not
  path(decoder).isfile() or not path(joiner).isfile() or not path(tokens).isfile() or not path(rulefsts).isfile() ): raise valueerror( """please download model
  files from https://github.com/k2-fsa/sherpa-onnx/releases/tag/asr-models """ ) return sherpaonnx.onlinerecognizer.fromtransducer( encoder=encoder,
  decoder=decoder, joiner=joiner, tokens=tokens, debug=true, rulefsts=rulefsts, ) def main(): recognizer = createrecognizer() wavefilename =
  "./itn-zh-number.wav" if not path(wavefilename).isfile(): raise valueerror( """please download model files from
  https://github.com/k2-fsa/sherpa-onnx/releases/tag/asr-models """ ) audio, samplerate = sf.read(wavefilename, dtype="float32", always2d=true) audio = audio[:,
  0] only use the first channel stream = recognizer.createstream() stream.acceptwaveform(samplerate, audio) tailpadding = [0] int(0.3 samplerate)
  stream.acceptwaveform(samplerate, tailpadding) while recognizer.isready(stream): recognizer.decodestream(stream) print(wavefilename)
  print(recognizer.getresultall(stream)) if name == "main": main()

### id: W7-C10#c95f46a492

- **cid:** W7-C10
- **claim:** Post-processing ASR output with a punctuation and case restoration model increases model size and inference time and lacks acoustic cues for
  punctuation.
- **quote:** While this avoids punctuated transcripts in ASR training, it increases model size, inference time, and lacks acoustic cues for punctuation.
- **judges_said:** The quote's subject is 'this', so 'a punctuation and case restoration model' is not stated.
- **window:** ed speech and punctuated text data in most asr corpora. we propose two approaches to train an end-to-end joint punctuated and normalized asr
  system using limited punctuated data. the first approach uses a language model to convert normalized training transcripts into punctuated transcripts. this
  achieves a better performance on out-of-domain test data, with up to 17% relative punctuation-case-aware word error rate (pc-wer) reduction. the second
  approach uses a single decoder conditioned on the type of output. this yields a 42% relative pc-wer reduction compared to whisper-base and a 4% relative
  (normalized) wer reduction compared to the normalized output of a punctuated-only model. additionally, our proposed model demonstrates the feasibility of a
  joint asr system using as little as 5% punctuated training data with a moderate (2.42% absolute) pc-wer increase. index terms: asr, punctuated transcripts,
  rnn-t, limited data, streaming ready i introduction transcribing speech into text with punctuation and casing has been an active area of research in automatic
  speech recognition (asr) [1, 2, 3]. according to some definitions,11 1 https://dictionary.cambridge.org/grammar/british-grammar/punctuation casing is
  considered as part of punctuation. for notational simplicity, we therefore refer to punctuated-cased asr/transcripts as punctuated asr/transcripts in the rest
  of this paper. joint punctuated and normalized asr, which produces transcripts both with and without punctuation and casing, is highly desirable because (a)
  it improves human readability (b) it extends compatibility with natural language processing models that either exploit or discard punctuation information, and
  (c) it simplifies model deployment and maintenance. the conventional punctuated asr approach post-processes normalized asr output using a punctuation and case
  restoration model [4, 5, 6], such as a modified recurrent neural network-transducer (rnn-t) asr [7] with a fine-tuned language model (lm) [8]. while this
  avoids punctuated transcripts in asr training, it increases model size, inference time, and lacks acoustic cues for punctuation. an alternative is end-to-end
  (e2e) asr, which directly generates punctuated transcripts [9, 10]. a notable example is whisper [11], trained on large-scale data. e2e punctuated asr models
  are less accurate in word recognition than equal-sized normalized asr models, leading to poorer normalized asr performance [12, 13] and increased computation
  time for output normalization. to address this, [12] introduced an auxiliary connectionist temporal classification loss for transcribing normalized text at an
  intermediate layer, while [13] proposed three decoders for spoken, written, and joint transcripts. these methods enable joint punctuated and normalized asr
  without increasing model size but require a fully punctuated asr corpus for training. beyond punctuation and casing, [14] introduced a transducer-based asr
  with inverse text normalization (itn), requiring a large training set and longer inference context [14, 15], leading to higher latency and rtf. in contrast,
  we aim to develop a low-latency, low-rtf e2e joint punctuated and normalized asr system. refer to caption fig. 1: (a) stateless transducer-based punctuated
  asr [12], (b) the proposed 2-decoder (joiner + predictor) joint normalized-punctuated asr, (c) the proposed conditioned predictor asr, (d) input layers in the
  original and conditioned predictors. traditionally, asr training corpora contain only normalized transcripts, making them unsuitable for punctuated asr
  models. for example, the 900h cgn corpus [16], a major dutch asr resource, lacks punctuated data. the 100h dutch commonvoice corpus [17] includes punctuated
  transcripts but consists of isolated sentences, limiting generalization to long utterances. audiobooks provide punctuated long-form speech, but creating asr
  corpora from them is challenging. the multilingual librispeech corpus [18] has 1,500h of dutch data but only 40 speakers, and its transcripts are normalized.
  this imbalance between punctuated and normalized asr training data poses a challenge fo

### id: W7-C16#d953e885bc

- **cid:** W7-C16
- **claim:** The Open ASR Leaderboard's normalization pipeline converts number words to digits, standardizes spelling and removes filler words before computing
  WER.
- **quote:** The pipeline includes number normalization (*e.g.*, “zero” to “0”), spelling standardization, and the removal of filler words.
- **judges_said:** Quote lists the pipeline steps but does not state they occur before computing WER, and gives only one number example.
- **window:** ed transcriptions (as indicated in the last column of table 1). while it is not possible to fully guarantee the absence of test-set contamination,
  namely that a given model has not been trained on a specific evaluation set [23], the use of multiple evaluation datasets per track enables us to identify
  anomalous performance on any single dataset relative to the others. in addition, each track includes at least one evaluation dataset released under a
  non-commercial license, which helps mitigate the risk of test-set contamination for commercial apis and open-source models with commercial-friendly licenses:
  ted-lium v3 for leaderboard, covost-2 for multilingual, and ted-lium v3 and coraal for long-form. dataset retrieval and usage is enabled through the datasets
  library [24]. the datasets themselves are hosted on the hugging face hub,33 3 leaderboard: link omitted for anonymity; multilingual: link omitted for
  anonymity; long-form: link omitted for anonymity. which enables interactive exploration directly in the browser, including listening to individual audio,
  inspecting metadata, and running sql queries, all without downloading the datasets. the datasets can be conveniently downloaded and used in python as such:
  listing 1: example of loading dataset. ⬇ from datasets import loaddataset ds = loaddataset("hf-audio/esb-datasets-test-only-sorted", "ami", split="test")
  audiosample = ds[0] 2.3 metrics we report results on two metrics: word error rate (wer) for comparing transcription quality, and inverse real-time factor
  (rtfx) for comparing inference speed. not all models produce transcripts with punctuation, casing, or disfluencies; in particular, some models explicitly
  remove the latter. to account for discrepancies between model outputs and dataset transcriptions (last column of table 1), we normalize all text prior to
  computing wer. this normalization removes punctuation and casing, and applies an english text normalization pipeline closely following that of whisper [3].
  the pipeline includes number normalization (e.g., "zero" to "0"), spelling standardization, and the removal of filler words. on the leaderboard, models are
  sorted according to average wer across all datasets of a corresponding task. we define rtfx as: rtfx=total duration of audiotranscription
  time.displaystyletext{rtfx}=frac{text{total duration of audio}}{text{transcription time}}. (1) ---
  ----------------------------------------------------------------------------------------------------------------------------------------- --- --- higher
  values indicate faster inference (i.e., lower latency). we report the inverse real-time factor, rather than real-time factor (), so that "higher is better"
  and relative speedups are easy to interpret (e.g., 10×times or 100×times faster). rtfx can be computed for a single utterance or over a batch of audio. rtfx
  (and related variants) is commonly used to quantify a model's efficiency on long-form audio [25]. from the leaderboard page, models can be dynamically sorted
  by wer-performance on a particular dataset, or by rtfx. 2.4 current models table 2: distribution of encoder and decoder architectures for the open-source
  models in the asr leaderboard. some models use hybrid architectures for the encoder or decoder, and are counted twice. see section 2.4 for the distinction
  between the encoder and decoder architectures. enc ↓downarrow / dec →rightarrow transformer ctc rnn-t/tdt llm total ----------------------------------
  ----------- --- --------- --- ----- conformer-based 6 9 8 5 28 whisper 18 3 0 4 25 self-supervised 1 14 0 0 15 custom 7 0 0 3 10 total 32 26 8 12 78 table 3:
  subset of asr leaderboard results on short-form english. wer is averaged over datasets corresponding to the leaderboard in table 1. whisper-ft stands for
  whisper-finetuned. the top 10 are displayed along with additional models to comments on various architectures. the full and latest table can be found on
  hugging face. model open avg. wer ↓downarrow rtfx ↑uparrow encoder decoder lang. ----------------------------------- ---- -------------------- --------------
  ------------------------

### id: W7-C17#1ff0f6441b

- **cid:** W7-C17
- **claim:** Whisper's EnglishTextNormalizer deletes the tokens hmm, mm, mhm, mmm, uh and um before scoring.
- **quote:** self.ignore_patterns = r"\b(hmm|mm|mhm|mmm|uh|um)\b"
- **judges_said:** The quote is only an ignore-pattern regex; it does not state the tokens are deleted 'before scoring'.
- **window:** e is not none: yield output(value) def preprocess(self, s: str): replace " and a half" with " point five" results = [] segments =
  re.split(r"bands+as+halfb", s) for i, segment in enumerate(segments): if len(segment.strip()) == 0: continue if i == len(segments) - 1:
  results.append(segment) else: results.append(segment) lastword = segment.rsplit(maxsplit=2)[-1] if lastword in self.decimals or lastword in self.multipliers:
  results.append("point five") else: results.append("and a half") s = " ".join(results) put a space at number/letter boundary s = re.sub(r"([a-z])([0-9])", r"1
  2", s) s = re.sub(r"([0-9])([a-z])", r"1 2", s) but remove spaces which could be a suffix s = re.sub(r"([0-9])s+(stndrdths)b", r"12", s) return s def
  postprocess(self, s: str): def combinecents(m: match): try: currency = m.group(1) integer = m.group(2) cents = int(m.group(3)) return
  f"{currency}{integer}.{cents:02d}" except valueerror: return m.string def extractcents(m: match): try: return f"¢{int(m.group(1))}" except valueerror: return
  m.string apply currency postprocessing; "$2 and ¢7" - "$2.07" s = re.sub(r"([€£$])([0-9]+) (?:and )?¢([0-9]{1,2})b", combinecents, s) s =
  re.sub(r"[€£$]0.([0-9]{1,2})b", extractcents, s) write "one(s)" instead of "1(s)", just for the readability; only when it stands alone, since b would also
  match inside numbers like "$1", "1%", "1.5" and "3.1" s = re.sub(r"(?<!s)1(s?)(?!s)", r"one1", s) return s def call(self, s: str): s = self.preprocess(s) s =
  " ".join(word for word in self.processwords(s.split()) if word is not none) s = self.postprocess(s) return s class englishspellingnormalizer: """ applies
  british-american spelling mappings as listed in [1]. [1] https://www.tysto.com/uk-us-spelling-list.html """ def init(self): mappingpath =
  os.path.join(os.path.dirname(file), "english.json") self.mapping = json.load(open(mappingpath)) def call(self, s: str): return " ".join(self.mapping.get(word,
  word) for word in s.split()) class englishtextnormalizer: def init(self): self.ignorepatterns = r"b(hmmmmmhmmmmuhum)b" self.replacers = { common contractions
  r"bwon'tb": "will not", r"bcan'tb": "can not", r"blet'sb": "let us", r"bain'tb": "aint", r"by'allb": "you all", r"bwannab": "want to", r"bgottab": "got to",
  r"bgonnab": "going to", r"bi'mab": "i am going to", r"bimmab": "i am going to", r"bwouldab": "would have", r"bcouldab": "could have", r"bshouldab": "should
  have", r"bma'amb": "madam", contractions in titles/prefixes r"bmrb": "mister ", r"bmrsb": "missus ", r"bstb": "saint ", r"bdrb": "doctor ", r"bprofb":
  "professor ", r"bcaptb": "captain ", r"bgovb": "governor ", r"baldb": "alderman ", r"bgenb": "general ", r"bsenb": "senator ", r"brepb": "representative ",
  r"bpresb": "president ", r"brevb": "reverend ", r"bhonb": "honorable ", r"basstb": "assistant ", r"bassocb": "associate ", r"bltb": "lieutenant ", r"bcolb":
  "colonel ", r"bjrb": "junior ", r"bsrb": "senior ", r"besqb": "esquire ", prefect tenses, ideally it should be any past participles, but it's harder.. r"'d
  beenb": " had been", r"'s beenb": " has been", r"'d goneb": " had gone", r"'s goneb": " has gone", r"'d doneb": " had done", "'s done" is ambiguous r"'s
  gotb": " has got", general contractions r"n'tb": " not", r"'reb": " are", r"'sb": " is", r"'db": " would", r"'llb": " will", r"'tb": " not", r"'veb": " have",
  r"'mb": " am", } self.standardizenumbers = englishnumbernormalizer() self.standardizespellings = englishspellingnormalizer() def call(self, s: str): s =
  s.lower() s = re.sub(r"[<[][^]][]]", "", s) remove words between brackets s = re.sub(r"(([^)]+?))", "", s) remove words between parenthesis s =
  re.sub(self.ignorepatterns, "", s) s = re.sub(r"s+'", "'", s) when there's a space before an apostrophe for pattern, replacement in self.replacers.items(): s
  = re.sub(pattern, replacement, s) s = re.sub(r"(d),(d)", r"12", s) remove commas between digits s = re.sub(r".([^0-9]$)", r" 1", s) remove periods not
  followed by numbers s = removesymbolsanddiacritics(s, keep=".%$¢€£") keep numeric symbols s = self.standardiz

### id: W7-C20#e60a7bae2b

- **cid:** W7-C20
- **claim:** Scoring against multiple references transcribed in opposing styles suggests existing WER reports significantly over-estimate contentful errors of
  state-of-the-art ASR.
- **quote:** As a result, we find that existing WER reports are likely significantly over-estimating the number of contentful errors made by state-of-the-art
  ASR systems.
- **judges_said:** The method 'scoring against multiple references transcribed in opposing styles' is not stated in the quote.
- **window:** url: https://arxiv.org/abs/2412.07937 content-type: text/markdown method: arxiv notes: fetched via arxiv api --- style-agnostic evaluation of asr
  using multiple reference transcripts authors: quinten mcnamara, miguel ángel del río fernández, nishchal bhandari, martin ratajczak, danny chen, corey miller,
  migüel jetté published: 2024-12-10 categories: cs.cl arxiv: 2412.07937 --- abstract word error rate (wer) as a metric has a variety of limitations that have
  plagued the field of speech recognition. evaluation datasets suffer from varying style, formality, and inherent ambiguity of the transcription task. in this
  work, we attempt to mitigate some of these differences by performing style-agnostic evaluation of asr systems using multiple references transcribed under
  opposing style parameters. as a result, we find that existing wer reports are likely significantly over-estimating the number of contentful errors made by
  state-of-the-art asr systems. in addition, we have found our multireference method to be a useful mechanism for comparing the quality of asr models that
  differ in the stylistic makeup of their training data and target task.

