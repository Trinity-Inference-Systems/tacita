# Entailment batch batch-007: sentences mode, rubric v4
This view has 984 lines and 50 items. The file reader shows at most 300 lines per call: read every line, paging with ranges such as `:301-600`, before writing
verdicts.


## Rubric

SENTENCE MODE. For each item, decide whether the CITED claims, each with its quote where one exists, jointly support the report SENTENCE as worded.
- supported: every assertion in the sentence is backed by at least one cited claim. Paraphrase is fine. A recommendation or inference is supported if it is
worded as one (e.g. "(our recommendation)", "(inferred)", "should", a harness-implications bullet) and the cited evidence motivates it.
- overstated: the direction is backed, but the sentence is stronger than its evidence. It drops a hedge, widens scope, adds a number or causal link, or states a
contested, secondary or hearsay claim as settled fact without a marker such as "(contested)" or "(secondary)".
- not_supported: at least one assertion has no backing in any cited claim, or a source is said to recommend something it does not.
- contradicted: a cited claim says the opposite.
Markers: each contested, secondary or hearsay clause needs its own inline marker; a section heading never counts as one.
Author positions: text labeled "(our design choice)", "(our recommendation)" or "(inferred)" is the authors' own position. Judge only whether its cited parts
are supported and whether the label is present.
Gaps: "[NFD]" declares that the evidence pack has no finding; never penalize the gap statement itself, judge the rest of the sentence.
Tables: a table item is the header row, a newline, then one data row; judge the cells against the header. Cited ids may appear bare in a ledger column.
Judge only from the cited claims and quotes. If unsure between two labels, choose the stricter one (later in the list).
reason: one sentence naming the unsupported or overstated part. It is required for every label except supported.
Source attribution: the sentence may name the source a cited claim comes from; the ledger records sources separately. A cited claim without a quote (SECONDARY
or HEARSAY tier) is judged on its claim text alone, and the sentence must mark it "(secondary)" or "(hearsay)".

Labels, least to most severe: supported, overstated, not_supported, contradicted
Write one JSON row per item to verdicts/<JUDGE>/batch-007.jsonl, with the label under the key "verdict": {"id": "<item id>", "verdict": "<label>", "reason":
"<one sentence>"} plus any fields the rubric adds.

## Items

### id: ecef9d097ee3#7418564259

- **section:** 6.7 Word-level confidence for transducers
- **sentence:** The online result struct lists tokens and timestamps but no log-probs [W6-C24].
- **cited:**
  - cid: W6-C24
    claim: The sherpa-onnx v1.13.8 Go binding's OnlineRecognizerResult (recognition result for an online stream) has a Timestamps []float32 field alongside
      Tokens []string.
    quote: // it contains the recognition result for a online stream. type onlinerecognizerresult struct { text string tokens []string timestamps []float32 json
      string }
    tier: PRIMARY
    contested: False
    source: sherpa-onnx-go-linux v1.13.8 sherpa_onnx.go (Go binding used by dictatr)

### id: d10f9ebd4cbb#ca11f83735

- **section:** 6.7 Word-level confidence for transducers
- **sentence:** Max-probability confidence is weak: overtrained RNN-T models are overconfident [W6-C09].
- **cited:**
  - cid: W6-C09
    claim: Laptev and Ginsburg call a model overconfident when the median probability of its incorrect predictions exceeds 0.9, and say this is typical of
      overtrained CTC and RNN-T models.
    quote: We consider a model to be overconfident when its median probability of incorrect predictions is above 0.9. This situation is typical for overtrained
      CTC and RNN-T models.
    tier: PRIMARY
    contested: False
    source: Fast Entropy-Based Methods of Word-Level Confidence Estimation for End-To-End Automatic Speech Recognition

### id: 3b012dde57fe#43a01faefb

- **section:** 6.7 Word-level confidence for transducers
- **sentence:** Entropy-based confidence detected wrong words up to 4× better on Conformer-RNN-T at similar cost [W6-C08, W6-C10].
- **cited:**
  - cid: W6-C08
    claim: Entropy-based confidence detected incorrect words up to 2 times (Conformer-CTC) and 4 times (Conformer-RNN-T) better than maximum per-frame
      probability on LibriSpeech.
    quote: We evaluate the proposed confidence measures on LibriSpeech test sets, and show that they are up to 2 and 4 times better than confidence estimation
      based on the maximum per-frame probability at detecting incorrect words for Conformer-CTC and Conformer-RNN-T models, respectively.
    tier: PRIMARY
    contested: False
    source: Fast Entropy-Based Methods of Word-Level Confidence Estimation for End-To-End Automatic Speech Recognition
  - cid: W6-C10
    claim: Entropy-based confidence costs about the same compute as max-probability confidence while separating correct and incorrect words better.
    quote: Entropy-based confidence measures have similar computational complexity to confidence measures based on maximum per-frame probability, but they
      better separate the confidence distributions of correct and incorrect words.
    tier: PRIMARY
    contested: False
    source: Fast Entropy-Based Methods of Word-Level Confidence Estimation for End-To-End Automatic Speech Recognition

### id: 7cd53ea67faa#2b9a750303

- **section:** 6.7 Word-level confidence for transducers
- **sentence:** It cannot flag deletions [W6-C11].
- **cited:**
  - cid: W6-C11
    claim: Token-level confidence of this kind cannot score deletions: the authors removed deletions because no confidence exists for units that were not
      emitted.
    quote: Then all deletions were removed because our methods cannot produce confidence for not-emitted units, and the words were classified as correct and
      incorrect (substitutions and insertions).
    tier: PRIMARY
    contested: False
    source: Fast Entropy-Based Methods of Word-Level Confidence Estimation for End-To-End Automatic Speech Recognition

### id: fe917002615d#42db436f25

- **section:** 6.7 Word-level confidence for transducers
- **sentence:** AUC-ROC/AUC-PR overstate quality under class imbalance [W6-C12].
- **cited:**
  - cid: W6-C12
    claim: Many confidence estimation metrics widely used in the past, such as AUC-ROC and AUC-PR, produce unreasonably high scores on modern ASR because of the
      heavy imbalance between correctly and incorrectly recognized words.
    quote: many widely used in the past confidence estimation metrics, like area under the curve of the receiver operating characteristic
      (aucrocmathrm{auc}{mathrm{roc}}) or area under the precision-recall curve (aucprmathrm{auc}{mathrm{pr}}), produce unreasonably high scores induced by high
      accuracy of modern asr with heavy imbalance between correctly and incorrectly recognized words.
    tier: PRIMARY
    contested: False
    source: Fast Entropy-Based Methods of Word-Level Confidence Estimation for End-To-End Automatic Speech Recognition

### id: de9294a20697#ff706d960e

- **section:** 6.7 Word-level confidence for transducers
- **sentence:** For gating Whisper output to an LLM, a lowest-word threshold of 0.7 balanced WER against traffic [W6-C17]; the Large model was insensitive to
  the sentence threshold [W6-C18].
- **cited:**
  - cid: W6-C17
    claim: For confidence-gated LLM correction of Whisper output, a lowest-word confidence threshold of 0.7 balanced stable WER against the number of utterances
      sent to the LLM.
    quote: shows the effect of varying the lowest-word confidence thresholds. A value of 0.7 provides a good trade-off of stable ASR performance and reducing
      the number of utterances that needs to be corrected by the LLM.
    tier: PRIMARY
    contested: False
    source: Towards interfacing large language models with ASR systems using confidence measures and prompting
  - cid: W6-C18
    claim: The sentence-level confidence threshold mattered for Whisper Tiny and Medium (optimum 0.95) but the Large model was not sensitive to it.
    quote: The Figure shows that the optimal value for the threshold is 0.95 for Tiny and Medium models while the Large model is not sensitive to the threshold.
    tier: PRIMARY
    contested: False
    source: Towards interfacing large language models with ASR systems using confidence measures and prompting

### id: b76aaf8c3149#600fcfdd31

- **section:** 6.8 What this means for dictatr
- **sentence:** 1. **Probe confidence first.** Map `YsLogProbs` to words via BPE pieces and test whether low values mark the 106 dictation errors (our
  recommendation) [L1-C01, L1-C21, W6-C11].
- **cited:**
  - cid: L1-C01
    claim: On the 24 read dictations, the production stream makes 106 errors over 2,152 reference words (4.93% WER): 76 substitutions, 17 deletions and 13
      insertions.
    quote: dictation, production stream (24 read dictations, levelled) source: experiments/results/gpu/stream0-dict-sherpa-unified-norm.jsonl.gz. 24 items, 2152
      reference words, 106 errors, wer 4.93% (substitutions 76, deletions 17, insertions 13).
    tier: PRIMARY
    contested: False
    source: L1 error census of the shipped recognizer (_local/census.md, generated by _local/census.py)
  - cid: L1-C21
    claim: With the installed Parakeet model, sherpa-onnx 1.13.8 greedy decoding returned one log-probability per token on every probed file.
    quote: Greedy decoding returned one log-probability per token for every file (tokens=63/66/40, ys_log_probs=63/66/40).
    tier: PRIMARY
    contested: False
    source: L1 local probes: installed model files and shipped sherpa-onnx decoder classes (_local/probes.md)
  - cid: W6-C11
    claim: Token-level confidence of this kind cannot score deletions: the authors removed deletions because no confidence exists for units that were not
      emitted.
    quote: Then all deletions were removed because our methods cannot produce confidence for not-emitted units, and the words were classified as correct and
      incorrect (substitutions and insertions).
    tier: PRIMARY
    contested: False
    source: Fast Entropy-Based Methods of Word-Level Confidence Estimation for End-To-End Automatic Speech Recognition

### id: da53392d9a3d#42db436f25

- **section:** 6.8 What this means for dictatr
- **sentence:** Report precision at fixed recall, not AUC [W6-C12].
- **cited:**
  - cid: W6-C12
    claim: Many confidence estimation metrics widely used in the past, such as AUC-ROC and AUC-PR, produce unreasonably high scores on modern ASR because of the
      heavy imbalance between correctly and incorrectly recognized words.
    quote: many widely used in the past confidence estimation metrics, like area under the curve of the receiver operating characteristic
      (aucrocmathrm{auc}{mathrm{roc}}) or area under the precision-recall curve (aucprmathrm{auc}{mathrm{pr}}), produce unreasonably high scores induced by high
      accuracy of modern asr with heavy imbalance between correctly and incorrectly recognized words.
    tier: PRIMARY
    contested: False
    source: Fast Entropy-Based Methods of Word-Level Confidence Estimation for End-To-End Automatic Speech Recognition

### id: dc66bee419de#f109c90a46

- **section:** 6.8 What this means for dictatr
- **sentence:** Max-prob may be overconfident; entropy needs full logits, which the Go API does not return (inferred) [W6-C08, W6-C09, L1-C20].
- **cited:**
  - cid: W6-C08
    claim: Entropy-based confidence detected incorrect words up to 2 times (Conformer-CTC) and 4 times (Conformer-RNN-T) better than maximum per-frame
      probability on LibriSpeech.
    quote: We evaluate the proposed confidence measures on LibriSpeech test sets, and show that they are up to 2 and 4 times better than confidence estimation
      based on the maximum per-frame probability at detecting incorrect words for Conformer-CTC and Conformer-RNN-T models, respectively.
    tier: PRIMARY
    contested: False
    source: Fast Entropy-Based Methods of Word-Level Confidence Estimation for End-To-End Automatic Speech Recognition
  - cid: W6-C09
    claim: Laptev and Ginsburg call a model overconfident when the median probability of its incorrect predictions exceeds 0.9, and say this is typical of
      overtrained CTC and RNN-T models.
    quote: We consider a model to be overconfident when its median probability of incorrect predictions is above 0.9. This situation is typical for overtrained
      CTC and RNN-T models.
    tier: PRIMARY
    contested: False
    source: Fast Entropy-Based Methods of Word-Level Confidence Estimation for End-To-End Automatic Speech Recognition
  - cid: L1-C20
    claim: sherpa-onnx 1.13.8's Go offline result carries per-token log-probabilities alongside tokens, timestamps and durations.
    quote: Text string Tokens []string Timestamps []float32 Durations []float32 YsLogProbs []float32
    tier: PRIMARY
    contested: False
    source: sherpa-onnx Go bindings v1.13.8 (sherpa_onnx.go, Linux module)

### id: d7433f977d00#026aadf268

- **section:** 6.8 What this means for dictatr
- **sentence:** 2. **Gate correction on disagreement + low confidence.** Send to polish only spans where the live zipformer and Parakeet disagree or confidence
  is low (our recommendation) [L1-C14, W6-C17, W6-C07].
- **cited:**
  - cid: L1-C14
    claim: dictatr's polish prompt contains the primary transcript, an optional independent ASR hypothesis and the user's preferred spellings.
    quote: polishprompt returns messages containing the primary transcript, an optional // independent asr hypothesis and the user's preferred spellings.
    tier: PRIMARY
    contested: False
    source: dictatr internal/text/polish.go at f813a3c
  - cid: W6-C17
    claim: For confidence-gated LLM correction of Whisper output, a lowest-word confidence threshold of 0.7 balanced stable WER against the number of utterances
      sent to the LLM.
    quote: shows the effect of varying the lowest-word confidence thresholds. A value of 0.7 provides a good trade-off of stable ASR performance and reducing
      the number of utterances that needs to be corrected by the LLM.
    tier: PRIMARY
    contested: False
    source: Towards interfacing large language models with ASR systems using confidence measures and prompting
  - cid: W6-C07
    claim: With only two systems, lattice/confusion-network combinations that use multiple hypotheses per system beat 1-best ROVER; ROVER only wins with three
      or more systems.
    quote: CNC and and fWER combination only out-perform ROVER when just two systems are available for combination. With only two systems, combination
      approaches that include multiple hypotheses from each system can obtain better results.
    tier: PRIMARY
    contested: False
    source: Cross-site and intra-site ASR system combination: comparisons on lattice and 1-best methods

### id: cc1f29b49397#a75511953a

- **section:** 6.8 What this means for dictatr
- **sentence:** Score with wer_normalized.py and log changed words per item in asrlab, to catch over-correction [W5-C13, W5-C25].
- **cited:**
  - cid: W5-C13
    claim: Prompted LLM correctors had 3-12% hallucinated words, whereas the specialized ECLM had none.
    quote: More critically, all LLMs exhibit high hallucination rates (3–12%), whereas our ECLM produces zero hallucinations.
    tier: PRIMARY
    contested: False
    source: Revisiting ASR Error Correction with Specialized Models (Gu et al., Apple)
  - cid: W5-C25
    claim: Over the first 1.5 s of audio, StreamCorrect's corrector made only minor edits and slightly hurt accuracy at chunk 2 through over-correction.
    quote: Figure 4 shows that during the first three chunks (0–1.5s), the error corrector makes only minor ed- its, with a slight degradation in accuracy at
      chunk 2 due to over-correction.
    tier: PRIMARY
    contested: False
    source: StreamCorrect: Self-Supervised Error Correction for Real-Time ASR with Offline Recognizers

### id: a4ddedea158c#1892754d23

- **section:** 6.8 What this means for dictatr
- **sentence:** 3. **Avoid a ROVER of two systems.** Two voters tie on every disagreement (inferred) [W6-C03, W6-C07]; ensembles can lose to the best member
  [W6-C26, W6-C27].
- **cited:**
  - cid: W6-C03
    claim: In Fiscus's ROVER, the NIST1 voting scheme has a major drawback: ties frequently occur in the word occurrence array and were arbitrarily broken, 5320
      ties out of roughly 30000 development-set words.
    quote: the nist1 system yields a word error rate of 43.5%, which is a 1.0% absolute reduction in word error, or 2.2% percent relative reduction. this voting
      scheme has a major drawback - ties frequently occur in the word occurrence array, n(w,i). the ties were arbitrarily broken. in fact, 5320 ties out of
      roughly 30000 words in the development test set were broken in this manner.
    tier: PRIMARY
    contested: False
    source: A post-processing system to yield reduced word error rates: Recognizer Output Voting Error Reduction (ROVER)
  - cid: W6-C07
    claim: With only two systems, lattice/confusion-network combinations that use multiple hypotheses per system beat 1-best ROVER; ROVER only wins with three
      or more systems.
    quote: CNC and and fWER combination only out-perform ROVER when just two systems are available for combination. With only two systems, combination
      approaches that include multiple hypotheses from each system can obtain better results.
    tier: PRIMARY
    contested: False
    source: Cross-site and intra-site ASR system combination: comparisons on lattice and 1-best methods
  - cid: W6-C26
    claim: Audhkhasi et al. conclude that word-frequency-based ROVER may not always reduce the WER beyond that of the best component ASR system.
    quote: This leads us to conclude that the word frequency-based ROVER algorithm may not always reduce the WER beyond the WER of the best component ASR
      system.
    tier: PRIMARY
    contested: False
    source: Theoretical Analysis of Diversity in an Ensemble of Automatic Speech Recognition Systems
  - cid: W6-C27
    claim: In Doutre et al.'s Spanish results, the teacher ensemble had a teacher WER of 18.1, worse than the 16.4 of the single MD-RNNT teacher.
    quote: table 3: wers of a streaming conformer student model trained on yt-segments, distilled from non-streaming teacher models. teacher model teacher wer
      on yt-long student wer on yt-long ---------- ---------------- ---------------------- ---------------------- spanish md-rnnt 16.4 33.4 yt-rnnt 18.6 23.4
      yt-ctc 20.2 16.9 teacher ensemble 18.1 16.4
    tier: PRIMARY
    contested: False
    source: Bridging the gap between streaming and non-streaming ASR systems by distilling ensembles of CTC and RNN-T models

### id: 835cfc7771f6#df5bf525d8

- **section:** 6.8 What this means for dictatr
- **sentence:** Use Parakeet as default and let zipformer only nominate alternatives (our recommendation) [W6-C25].
- **cited:**
  - cid: W6-C25
    claim: ROVER sometimes outvotes the only system that had the correct hypothesis with more errorful systems.
    quote: In some cases, only one of the systems has the correct hypothesis, and its hypothesis is *out voted* by more errorful systems.
    tier: PRIMARY
    contested: False
    source: A post-processing system to yield reduced word error rates: Recognizer Output Voting Error Reduction (ROVER)

### id: ea4b785d5e57#cf5e53ba45

- **section:** 6.8 What this means for dictatr
- **sentence:** Align on the online timestamps [W6-C24] after normalizing acronyms [W6-C23, L1-C08].
- **cited:**
  - cid: W6-C24
    claim: The sherpa-onnx v1.13.8 Go binding's OnlineRecognizerResult (recognition result for an online stream) has a Timestamps []float32 field alongside
      Tokens []string.
    quote: // it contains the recognition result for a online stream. type onlinerecognizerresult struct { text string tokens []string timestamps []float32 json
      string }
    tier: PRIMARY
    contested: False
    source: sherpa-onnx-go-linux v1.13.8 sherpa_onnx.go (Go binding used by dictatr)
  - cid: W6-C23
    claim: Before combining systems, Hoffmeister et al. normalized compounds and abbreviations by splitting them into chunks, e.g. EU into E. U.
    quote: For compound words and abbreviations we split them into the largest possible sequence of chunks, e.g. “EU” to “E. U.”.
    tier: PRIMARY
    contested: False
    source: Cross-site and intra-site ASR system combination: comparisons on lattice and 1-best methods
  - cid: L1-C08
    claim: dictatr's experiments found that AMI writes acronyms as spelled letters while Parakeet Unified writes them as words, which counts as errors.
    quote: **Scoring conventions:** AMI spells acronyms as letters ("T. V.", "L. C. D."). Unified writes "TV" and "LCD", which counts as errors
    tier: PRIMARY
    contested: False
    source: dictatr experiments/README.md at f813a3c

### id: 888ef00d3804#aa46412aa2

- **section:** 6.8 What this means for dictatr
- **sentence:** 4. **Keep the polish guard strict.** Prompted LLMs hurt strong ASR [W5-C12, W6-C29]; measure the guard's reject rate and WER delta in evaldaemon
  (our recommendation) [L1-C13].
- **cited:**
  - cid: W5-C12
    claim: In Gu et al.'s LibriSpeech comparison, every prompted generic LLM made the baseline ASR worse; the best, Llama-70B zero-shot, reached 8.8%/13.0% WER.
    quote: All LLMs degrade the baseline ASR, even the best result—Llama-70B zero-shot (8.8%/13.0%)
    tier: PRIMARY
    contested: True
    source: Revisiting ASR Error Correction with Specialized Models (Gu et al., Apple)
  - cid: W6-C29
    claim: In Naderi et al.'s Table 3 (GPT-3.5-turbo correction of Whisper output), the Whisper Large V3 row on dev-clean shows WER 3.11 for the ASR output and
      3.34 after LLM correction, a +7.4% relative change.
    quote: wer and cer of the original asr output and llm corrections with gpt-3.5-turbo-1106 for different whisper models (relative change in parentheses).
      whisper wer cer --------- ----- --------------- ------- ---- --------------- ------- model asr +llm (rel. (%)) asr +llm (rel. (%)) dev-clean tiny 8.51
      6.65 (-21.9) 3.49 3.08 (-11.7) medium 4.12 3.50 (-15.0) 1.79 1.42 (-20.7) large v3 3.11 3.34 (+7.4)
    tier: PRIMARY
    contested: False
    source: Towards interfacing large language models with ASR systems using confidence measures and prompting
  - cid: L1-C13
    claim: dictatr's optional LLM polish output is shipped only when a guard judges it a plausible copy-edit.
    quote: PolishGuard ships polished only when it is a plausible copy-edit of
    tier: PRIMARY
    contested: False
    source: dictatr internal/text/polish.go at f813a3c

### id: f73575559a11#bd82524d1c

- **section:** 6.8 What this means for dictatr
- **sentence:** 5. **Defer N-best LLM correction.** Beams are worse than greedy today [L1-C07]; 1-best correction gave nothing [W5-C05].
- **cited:**
  - cid: L1-C07
    claim: In dictatr's experiments, modified beam search on decode windows scored 12.06% WER against 10.28% for greedy decoding with the same window options.
    quote: `pv-beam`: modified beam search on windows, 12.06% against 10.28% greedy in `pc-3,20,0.6,1.0`.
    tier: PRIMARY
    contested: False
    source: dictatr experiments/README.md at f813a3c
  - cid: W5-C05
    claim: For the Transducer ASR, a T5 error-correction model trained on 1-best hypotheses did not improve performance, while 5-best and 10-best inputs gave
      6.0% and 7.7% relative gains on the test-other set.
    quote: training an ec model using the 1-best hypotheses from the transducer asr, as described in section ii, did not improve performance, highlighting the
      challenge of surpassing a strong baseline with limited input information. however, using 5-best and 10-best lists as model input, the t5 ec model can
      achieve relative performance gains of 6.0% and 7.7% on the test other set, respectively.
    tier: PRIMARY
    contested: False
    source: ASR Error Correction using Large Language Models (full text v2)

### id: 82614080d60f#f9cc43e57a

- **section:** 6.8 What this means for dictatr
- **sentence:** 6. **Small ECLM is the only trained corrector near budget.** 69M-class at 44 ms [W5-C16, W5-C17]; train on dictatr-style errors [W5-C18].
- **cited:**
  - cid: W5-C16
    claim: ECLM WER fell steadily as model size grew from 69M to 1B parameters, under both greedy and correction-first decoding.
    quote: WER decreases consistently as model size increases from 69M to 1B for both greedy and correction-first decoding
    tier: PRIMARY
    contested: False
    source: Revisiting ASR Error Correction with Specialized Models (Gu et al., Apple)
  - cid: W5-C17
    claim: Gu et al. report their ECLM's latency as 44 ms.
    quote: Our ECLM runs at 44 ms
    tier: PRIMARY
    contested: False
    source: Revisiting ASR Error Correction with Specialized Models (Gu et al., Apple)
  - cid: W5-C18
    claim: Matching the diversity and structure of real ASR errors mattered more for training ECLMs than the perceptual quality of the synthetic speech.
    quote: Through systematic ablations, we find that the effectiveness of ECLMs depends less on the perceptual quality of synthetic speech and more on matching
      the diversity and structure of realistic ASR error distributions.
    tier: PRIMARY
    contested: False
    source: Revisiting ASR Error Correction with Specialized Models (Gu et al., Apple)

### id: 39932797164d#0c2057e170

- **section:** 6.8 What this means for dictatr
- **sentence:** Risk: proven on conversational English, not dictation [W5-C14] (our recommendation).
- **cited:**
  - cid: W5-C14
    claim: An ECLM correcting Parakeet outputs cut relative WER by 24% on CHiME-6, 13% on CallHome and 7% on Switchboard.
    quote: On conversational and noisy datasets (CHiME-6, CallHome, Switchboard), where Parakeet produces frequent errors due to overlapping speech,
      disfluencies, and background noise, the ECLM provides substantial improvements: 24% relative reduction on CHiME-6, 13% on CallHome, and 7% on Switchboard.
    tier: PRIMARY
    contested: False
    source: Revisiting ASR Error Correction with Specialized Models (Gu et al., Apple)

### id: 33a7ef8bb172#196122c49f

- **section:** 7.1 Inverse text normalization (ITN): rules, not neural
- **sentence:** Many state-of-the-art ITN systems use hand-written WFST grammars, because ITN tolerates almost no unrecoverable errors [W7-C01].
- **cited:**
  - cid: W7-C01
    claim: Many state-of-the-art ITN systems use hand-written WFST grammars because ITN has extremely low tolerance for unrecoverable errors.
    quote: Many state-of-the-art ITN systems use hand-written weighted finite-state transducer(WFST) grammars since this task has extremely low tolerance to
      unrecoverable errors.
    tier: PRIMARY
    contested: False
    source: NeMo Inverse Text Normalization: From Development To Production

### id: cb6025036de3#f00da838c2

- **section:** 7.1 Inverse text normalization (ITN): rules, not neural
- **sentence:** The risk is real: an ITN error can change meaning, e.g. "one hundred and twenty three dollars" becoming $23 [W7-C27].
- **cited:**
  - cid: W7-C27
    claim: ITN errors can be catastrophic when they change meaning, e.g. 'one hundred and twenty three dollars' becoming $23.
    quote: itn is heavily used in mobile spoken assistants and demands very low error rates [5]. further, some errors can be catastrophic if they alter the
      semantics of the input, e.g. "one hundred and twenty three dollars" ! $23, see [5].
    tier: PRIMARY
    contested: False
    source: NeMo Inverse Text Normalization: From Development To Production

### id: f8048b37f617#4dfe1f872e

- **section:** 7.1 Inverse text normalization (ITN): rules, not neural
- **sentence:** Most NeMo ITN failures come from context (is "two pounds" weight or money?) or from the long tail of special cases [W7-C03].
- **cited:**
  - cid: W7-C03
    claim: Most NeMo ITN failures come from contextual disambiguation (e.g. 'two pounds' as weight or money) or from the long tail of special cases.
    quote: most failing cases come from contextual disambiguation or the long tail of special cases. for example, "two pounds" can be ei- ther 2 lb or £2,
    tier: PRIMARY
    contested: False
    source: NeMo Inverse Text Normalization: From Development To Production

### id: a37d04ad80ab#ef41dc3107

- **section:** 7.1 Inverse text normalization (ITN): rules, not neural
- **sentence:** On full sentences of the Google text normalization test data, NeMo ITN scores 12.7% WER against 0.9% for a neural model with covering grammars;
  the authors say the two numbers are not comparable [W7-C02].
- **cited:**
  - cid: W7-C02
    claim: NeMo ITN achieves 12.7% WER on full sentences of the Google text normalization test data, versus 0.9% for Sunkara et al.'s neural model with text
      covering grammars, which the authors call not comparable.
    quote: the other work that reported itn results on the google dataset is sunkara et al [1], which uses a neural model with text covering grammars. their
      best results of 0.9% wer on full sentences on the test data is not comparable to the 12.7% that we achieve with our tool, see table 1.
    tier: PRIMARY
    contested: False
    source: NeMo Inverse Text Normalization: From Development To Production

### id: ec20abbf5343#136afe521d

- **section:** 7.1 Inverse text normalization (ITN): rules, not neural
- **sentence:** A naive word2number converter scored lower exact match than NeMo ITN on the cleaned data: 98.5% on CARDINAL and 78.65% on DECIMAL [W7-C04].
- **cited:**
  - cid: W7-C04
    claim: The naive word2number converter scored lower exact match than NeMo ITN on the cleaned dataset: 98.5% on CARDINAL and 78.65% on DECIMAL.
    quote: In general, the exact match scores of *word2number* are lower than those of NeMo ITN, with a exact match of 98.5% for CARDINAL, and 78.65% for
      DECIMAL on the cleaned dataset.
    tier: PRIMARY
    contested: False
    source: NeMo Inverse Text Normalization: From Development To Production

### id: c901662d6225#4f00823a5d

- **section:** 7.1 Inverse text normalization (ITN): rules, not neural
- **sentence:** Pynini writes WFST grammars on OpenFst and exports them as FAR files [W7-C05].
- **cited:**
  - cid: W7-C05
    claim: Pynini is a popular Python package for writing WFST-based grammars with OpenFst as a backend, and it can export compiled grammars into OpenFst
      finite-state archive (FAR) files.
    quote: pynini [9] is a popular python package for writing wfst-based grammars with openfst as a backend and can export compiled grammars into openfst
      finite-state archive (far) files.
    tier: PRIMARY
    contested: False
    source: NeMo Inverse Text Normalization: From Development To Production

### id: b14d245e00c9#bdba5b3ba3

- **section:** 7.1 Inverse text normalization (ITN): rules, not neural
- **sentence:** WeTextProcessing (Pynini/OpenFst) ships English TN and ITN in its published package [W7-C06]. sherpa-onnx's streaming ITN example passes
  `rule_fsts` when building the online transducer recognizer [W7-C07].
- **cited:**
  - cid: W7-C06
    claim: WeTextProcessing (Pynini/OpenFst WFST TN and ITN) ships English in its published package, alongside Chinese and Japanese.
    quote: The published package includes Chinese, English, and Japanese.
    tier: PRIMARY
    contested: False
    source: WeTextProcessing: rule-based TN and ITN
  - cid: W7-C07
    claim: sherpa-onnx's streaming ITN example passes rule_fsts to sherpa_onnx.OnlineRecognizer.from_transducer when creating the recognizer.
    quote: return sherpaonnx.onlinerecognizer.fromtransducer( encoder=encoder, decoder=decoder, joiner=joiner, tokens=tokens, debug=true, rulefsts=rulefsts, )
    tier: PRIMARY
    contested: False
    source: sherpa-onnx inverse-text-normalization-online-asr.py example

### id: 97d402125f59#48ac3b1e02

- **section:** 7.1 Inverse text normalization (ITN): rules, not neural
- **sentence:** In sherpa-onnx v1.13.8 the offline recognizer takes several comma-separated FSTs in `rule_fsts` and archives in `rule_fars` (secondary)
  [W7-C08].
- **cited:**
  - cid: W7-C08
    claim: In sherpa-onnx v1.13.8 the offline recognizer's rule_fsts takes several comma-separated ITN FSTs and rule_fars takes FST archives.
    quote:
    tier: SECONDARY
    contested: False
    source: sherpa-onnx v1.13.8 offline_recognizer.py (rule_fsts/rule_fars docstring)

### id: 4d2ef996b702#4e3b05f61f

- **section:** 7.1 Inverse text normalization (ITN): rules, not neural
- **sentence:** In the tamka benchmark, FluidAudio's formatter fixed money and dates but also wrote "1 of the things" and "1.17 1000000000", and dropped an
  "and" [W7-C30].
- **cited:**
  - cid: W7-C30
    claim: FluidAudio's number formatter fixed money and dates but also produced wrong output such as '1 of the things', '1.17 1000000000', and dropped an
      'and'.
    quote: It fixed money and dates ("$1,250.", "January 5, 2025") but also wrote "1 of the things", turned "1.17 billion" into "1.17 1000000000", and dropped
      the "and" from "one question and two ideas".
    tier: PRIMARY
    contested: False
    source: Tamka speech model benchmark (docs/benchmark.md)

### id: 6a5684ddeada#17d318f047

- **section:** 7.1 Inverse text normalization (ITN): rules, not neural
- **sentence:** Parakeet itself is verbatim: it keeps "uh", "um" and repeats, sometimes spells numbers out, and once invented a currency sign [W7-C29].
- **cited:**
  - cid: W7-C29
    claim: Parakeet transcribes verbatim: it keeps 'uh', 'um' and repeats, sometimes spells numbers out, and once invented a currency sign.
    quote: Parakeet writes verbatim. It keeps "uh", "um" and repeats ("at the at the"), sometimes spells numbers out ("seventy percent to one point one seven"),
      and once invented a currency sign.
    tier: PRIMARY
    contested: False
    source: Tamka speech model benchmark (docs/benchmark.md)

### id: 403009bee4d2#c24aac9b9a

- **section:** 7.2 Punctuation and capitalization
- **sentence:** A post-hoc punctuation and case model adds size and inference time, and it has no acoustic cues [W7-C10].
- **cited:**
  - cid: W7-C10
    claim: Post-processing ASR output with a punctuation and case restoration model increases model size and inference time and lacks acoustic cues for
      punctuation.
    quote: the conventional punctuated asr approach post-processes normalized asr output using a punctuation and case restoration model [4, 5, 6], such as a
      modified recurrent neural network-transducer (rnn-t) asr [7] with a fine-tuned language model (lm) [8]. while this avoids punctuated transcripts in asr
      training, it increases model size, inference time, and lacks acoustic cues for punctuation.
    tier: PRIMARY
    contested: False
    source: End-to-end Joint Punctuated and Normalized ASR with a Limited Amount of Punctuated Training Data

### id: 0b17403b7dd2#a2de9a2a22

- **section:** 7.2 Punctuation and capitalization
- **sentence:** Cui et al. found an end-to-end punctuated transducer (2-Decoder) cut punctuation-case-aware WER by up to 24% relative, 11.70% to 8.85%, against
  a cascade [W7-C09].
- **cited:**
  - cid: W7-C09
    claim: Comparing a cascade (normalized ASR plus punctuation/case restoration LM) with E2E punctuated transducers, the 2-Decoder E2E model cut
      punctuation-case-aware WER by up to 24% relative (11.70% to 8.85%).
    quote: Comparison of error rates of the cascaded system and E2E models trained using punctuated data shows that the latter can lead to significant
      reductions in PC-WER. For instance, when using the 2-Decoder ASR model (P + N) we obtain a relative PC-WER reduction of up to 24% (from 11.70% to 8.85%).
    tier: PRIMARY
    contested: False
    source: End-to-end Joint Punctuated and Normalized ASR with a Limited Amount of Punctuated Training Data

### id: 87136a6cfd73#ca3af012e1

- **section:** 7.2 Punctuation and capitalization
- **sentence:** Their conditioned-predictor model ran at RTF 0.44 versus 0.79 for the cascade [W7-C11].
- **cited:**
  - cid: W7-C11
    claim: In Cui et al.'s measurements the conditioned-predictor E2E model had RTF 0.44, 0.35 lower than the traditional cascaded system (0.79).
    quote: Notably, the proposed Conditioned Predictor ASR model has the lowest RTF, which is 0.35 lower (from 0.79 to 0.44) than the traditional cascaded
      system and 0.15 lower (from 0.59 to 0.44) than the 2-Decoder model, while maintaining similar performance.
    tier: PRIMARY
    contested: False
    source: End-to-end Joint Punctuated and Normalized ASR with a Limited Amount of Punctuated Training Data

### id: 51d3d975b8df#0ad43f9060

- **section:** 7.2 Punctuation and capitalization
- **sentence:** E2E punctuated models are reported to recognize words less accurately than equal-sized normalized models (hearsay) [W7-C12].
- **cited:**
  - cid: W7-C12
    claim: E2E punctuated ASR models are reported to be less accurate in word recognition than equal-sized normalized ASR models.
    quote: E2E punctuated ASR models are less accurate in word recognition than equal-sized normalized ASR models, leading to poorer normalized ASR performance
    tier: HEARSAY
    contested: False
    source: End-to-end Joint Punctuated and Normalized ASR with a Limited Amount of Punctuated Training Data

### id: ae31ecf655fe#a2de9a2a22

- **section:** 7.2 Punctuation and capitalization
- **sentence:** These results concern models we cannot swap; dictatr's model is fixed (inferred) [W7-C09].
- **cited:**
  - cid: W7-C09
    claim: Comparing a cascade (normalized ASR plus punctuation/case restoration LM) with E2E punctuated transducers, the 2-Decoder E2E model cut
      punctuation-case-aware WER by up to 24% relative (11.70% to 8.85%).
    quote: Comparison of error rates of the cascaded system and E2E models trained using punctuated data shows that the latter can lead to significant
      reductions in PC-WER. For instance, when using the 2-Decoder ASR model (P + N) we obtain a relative PC-WER reduction of up to 24% (from 11.70% to 8.85%).
    tier: PRIMARY
    contested: False
    source: End-to-end Joint Punctuated and Normalized ASR with a Limited Amount of Punctuated Training Data

### id: 2324928bf97f#40e68b8a57

- **section:** 7.2 Punctuation and capitalization
- **sentence:** Metrics exist to score this separately: PuncER, CaseER and PC-WER [W7-C13].
- **cited:**
  - cid: W7-C13
    claim: Cui et al. define Punctuation-only Error Rate (PuncER), Case-only Error Rate (CaseER) and Punctuation-Case-aware WER (PC-WER) to score punctuation
      and casing alongside WER.
    quote: To better assess punctuation and casing performance and standardize error comparisons, we introduce Punctuation-only Error Rate (PuncER), Case-only
      Error Rate (CaseER) and Punctuation-Case-aware WER (PC-WER) alongside the WER.
    tier: PRIMARY
    contested: False
    source: End-to-end Joint Punctuated and Normalized ASR with a Limited Amount of Punctuated Training Data

### id: 15ac7842f2bf#a8fc1ca47e

- **section:** 7.2 Punctuation and capitalization
- **sentence:** Tamka's "formatting errors" metric is WER including punctuation and capitals, run only on FLEURS and Earnings-22, whose references are
  punctuated [W7-C15].
- **cited:**
  - cid: W7-C15
    claim: Tamka's 'formatting errors' metric is WER counting punctuation and capitals, scored only on FLEURS and Earnings-22 because their references are
      punctuated.
    quote: Formatting errors is the same measure counting punctuation and capitals. It is scored only on FLEURS and Earnings-22, whose references are
      punctuated.
    tier: PRIMARY
    contested: False
    source: Tamka speech model benchmark (docs/benchmark.md)

### id: 840469476480#4adc4c6863

- **section:** 7.2 Punctuation and capitalization
- **sentence:** In that benchmark, Granite Speech 2B with keywords often dropped punctuation and capitals entirely [W7-C14].
- **cited:**
  - cid: W7-C14
    claim: In the tamka benchmark, Granite Speech 2B with keywords often dropped punctuation and capitals entirely.
    quote: Granite is the most accurate but impractical at 4.8 GB (13 GB at peak on long clips). With keywords, it often drops punctuation and capitals
      entirely.
    tier: PRIMARY
    contested: False
    source: Tamka speech model benchmark (docs/benchmark.md)

### id: 2d23b1b4a12f#67ae0e1530

- **section:** 7.3 Spoken commands vs literal words
- **sentence:** | Product | Mechanism | Claims |
- | Apple Mac Dictation | Format, punctuation, capital and symbol commands always live; adds some punctuation automatically; "new line", "numeral" | W15-C01,
  W15-C02, W15-C03 |
- **cited:**
  - cid: W15-C01
    claim: On Apple's Mac Dictation, the commands to format text and enter punctuation, capital letters and symbols are always available while dictating text.
    quote: When you dictate text, you can use commands to format text and enter punctuation, capital letters, and symbols (including symbols for math, currency,
      and more). The commands listed below are always available while you’re dictating text.
    tier: PRIMARY
    contested: False
    source: Commands for dictating text on Mac - Apple Support
  - cid: W15-C02
    claim: Apple's Mac Dictation adds certain punctuation automatically as the user dictates, in addition to the spoken punctuation commands.
    quote: Dictation also adds certain punctuation automatically as you dictate.
    tier: PRIMARY
    contested: False
    source: Commands for dictating text on Mac - Apple Support
  - cid: W15-C03
    claim: Apple's Mac Dictation has a 'new line' command and a 'numeral' command that formats the next phrase as a number.
    quote: | **Command** | **Result** | | ------------- | ------------------------------------------- | | new line | Starts a new line. | | numeral | Formats
      the next phrase as a number. |
    tier: PRIMARY
    contested: False
    source: Commands for dictating text on Mac - Apple Support

### id: a068b4d6e899#c53d53f205

- **section:** 7.3 Spoken commands vs literal words
- **sentence:** | Product | Mechanism | Claims |
- | Apple Voice Control | When on, replaces standard Dictation | W15-C04 |
- **cited:**
  - cid: W15-C04
    claim: On macOS, when Voice Control (full voice command-and-control) is on, the user dictates through Voice Control and standard macOS Dictation is
      unavailable.
    quote: When Voice Control is on, you use Voice Control to dictate text; standard macOS Dictation isn’t available.
    tier: PRIMARY
    contested: False
    source: Commands for dictating text on Mac - Apple Support

### id: ecfb5ed031fa#474098ee15

- **section:** 7.3 Spoken commands vs literal words
- **sentence:** | Product | Mechanism | Claims |
- | Windows voice typing | User-set wait before running a command; "start spelling" mode for letters, symbols, ICAO words; Fluid dictation uses on-device small
  LMs for grammar, punctuation, fillers (Copilot+ PCs) | W15-C05, W15-C06, W15-C07 |
- **cited:**
  - cid: W15-C05
    claim: Windows voice typing has a user setting for how long it waits before carrying out a voice command.
    quote: Wait time before acting setting allows users to choose how long Voice typing waits before carrying out a voice command.
    tier: PRIMARY
    contested: False
    source: Use voice typing to talk instead of type on your PC
  - cid: W15-C06
    claim: In Windows dictation, letters and symbols are entered through an explicit spelling mode started with 'start spelling', where the user can say the
      symbol, the letter, or an ICAO phonetic-alphabet word.
    quote: You can dictate most numbers and punctuation by saying the number or punctuation character. To dictate letters and symbols, say "start spelling."
      Then say the symbol or letter, or use the ICAO phonetic alphabet.
    tier: PRIMARY
    contested: False
    source: Use voice typing to talk instead of type on your PC
  - cid: W15-C07
    claim: Windows 'Fluid dictation' on Copilot+ PCs uses on-device small language models to correct grammar, punctuation and filler words during voice typing.
    quote: It automatically corrects grammar, punctuation, and filler words as you speak, reducing the need for manual editing. This experience is powered by
      on-device small language models (SLMs) to ensure fast and private processing.
    tier: PRIMARY
    contested: False
    source: Use voice typing to talk instead of type on your PC

### id: 3b5593db84fd#22977eddd0

- **section:** 7.3 Spoken commands vs literal words
- **sentence:** | Product | Mechanism | Claims |
- | Gboard | Spoken punctuation, not in every language | W15-C08 |
- **cited:**
  - cid: W15-C08
    claim: Gboard voice typing turns spoken phrases into punctuation, and this is not available in every language.
    quote: You can use different phrases to add punctuation to your text. Punctuation might not be available in all languages.
    tier: PRIMARY
    contested: False
    source: Type with your voice - Android phone & tablet - Gboard Help

### id: 8349af5cde7a#e45b5fe209

- **section:** 7.3 Spoken commands vs literal words
- **sentence:** | Product | Mechanism | Claims |
- | Dragon | Auto commas/periods off by default, pause-based; number threshold; Numbers Mode; prompts when user edits formatted text | W15-C20, W15-C17,
  W15-C23, W15-C22 |
- **cited:**
  - cid: W15-C20
    claim: Dragon's automatic commas and periods option is off by default and relies on the speaker's conversational pauses.
    quote: If selected, Dragon adds commas and periods automatically where appropriate without requiring you to say the punctuation. Using this option depends
      on pauses in speech where you would normally pause during conversational speech. If deselected, Dragon you must dictate periods and commas by saying
      "Period" and "Comma". **Default value:** Deselected
    tier: PRIMARY
    contested: False
    source: Auto-Formatting dialog box (Dragon for PC help)
  - cid: W15-C17
    claim: Dragon's number auto-formatting writes numbers as numerals when they are at or above a user-selected threshold and as words when at or below it.
    quote: If selected, Dragon formats numbers: **As numerals** when they are greater than or equal to the value in the drop-down list. For example, "5" when
      you say "five". **As words** when they are less than or equal to the value.
    tier: PRIMARY
    contested: False
    source: Auto-Formatting dialog box (Dragon for PC help)
  - cid: W15-C23
    claim: Dragon offers a Numbers Mode that users switch into before or during dictation to force numbers to come out as numerals rather than words.
    quote: If you frequently dictate numbers that must be in numeral form ("4") rather than text form ("four"), you can switch to Numbers Mode before or during
      your dictation.
    tier: PRIMARY
    contested: False
    source: Dictating numbers (Dragon Professional Group help)
  - cid: W15-C22
    claim: When auto-formatting is enabled and the user edits text that Dragon formatted, Dragon prompts the user.
    quote: If you enable auto-formatting and you edit text to which formatting rules are applied, Dragon prompts you.
    tier: PRIMARY
    contested: False
    source: Auto-Formatting dialog box (Dragon for PC help)

### id: a49ebb754ad5#fd541d8e73

- **section:** 7.3 Spoken commands vs literal words
- **sentence:** | Product | Mechanism | Claims |
- | Talon | Commands win in dictation mode; "escape" prefix types the words literally; formatters ("snake hello world" → hello_world); app/window-specific
  command sets | W15-C12, W15-C13, W15-C09, W15-C11 |
- **cited:**
  - cid: W15-C12
    claim: In Talon's dictation mode, commands still take precedence: only speech that is not a command is typed as text.
    quote: Enables dictation mode. In dictation mode, anything you say that is not a command is interpreted as text to type.
    tier: PRIMARY
    contested: False
    source: Default commands · Talon
  - cid: W15-C13
    claim: Talon handles the clash between commands and literal words with an 'escape' prefix: words after 'escape' are typed as text even if they would
      otherwise be a dictation-mode command.
    quote: To dictate words that would otherwise get interpreted as dictation mode commands, you can say `escape` followed by the words you want transcribed,
      such as saying `escape press air` to dictate the text "press air".
    tier: PRIMARY
    contested: False
    source: Basic Usage | Talon Community Wiki
  - cid: W15-C09
    claim: In the Talon community command set, saying 'snake hello world' inserts 'hello_world'.
    quote: Try using a formatter by saying `snake hello world`. This inserts "hello_world".
    tier: PRIMARY
    contested: False
    source: talonhub/community: Voice command set for Talon, community-supported
  - cid: W15-C11
    claim: In Talon, the set of available voice commands can change with the active application or even the window title.
    quote: Available commands can change by application, or even the window title.
    tier: PRIMARY
    contested: False
    source: talonhub/community: Voice command set for Talon, community-supported

### id: 90432bfffe03#65c15d2287

- **section:** 7.3 Spoken commands vs literal words
- **sentence:** | Product | Mechanism | Claims |
- | Serenade | "escape" for literal "dash"; Command Mode default; identifiers formatted from names in scope | W15-C24, W15-C26, W15-C25 |
- **cited:**
  - cid: W15-C24
    claim: Serenade maps spoken words such as 'dash' to symbols; to get the literal word instead of the symbol, the user can escape it by saying 'escape'.
    quote: If you want to use the literal text representation of a symbol (e.g., the word `dash` rather than the `-` character, you can escape it by saying
      escape.
    tier: PRIMARY
    contested: False
    source: Serenade | Code with voice (docs)
  - cid: W15-C26
    claim: Serenade defaults to Command Mode, where an utterance that is not a valid command shows an x and does nothing; for cases like dictating a longer
      block of text, users may want Serenade to simply type out everything they say.
    quote: serenade's default mode is command mode. in this mode, if you say something that isn't a valid serenade command, serenade will show an x next to the
      command and won't do anything. to enable command mode, just say command mode. sometimes, like when dictating a longer block of text, you want serenade to
      simply type out everything you're saying, rather than listen for other commands.
    tier: PRIMARY
    contested: False
    source: Serenade | Code with voice (docs)
  - cid: W15-C25
    claim: Serenade formats identifiers using names already in scope: if foo_bar exists and the user says 'insert foo bar', it writes foo_bar without the user
      specifying the underscore.
    quote: For instance, if you have a variable `foo_bar` in scope and you say insert foo bar, Serenade will automatically format your code as `foo_bar`, so you
      don't have to specify the underscore.
    tier: PRIMARY
    contested: False
    source: Serenade | Code with voice (docs)

### id: d9cf7ce3ffcd#a9ac2ce1bb

- **section:** 7.3 Spoken commands vs literal words
- **sentence:** The common pattern for literal words is an explicit escape word [W15-C13, W15-C24] or a separate mode [W15-C06, W15-C23, W15-C26].
- **cited:**
  - cid: W15-C13
    claim: Talon handles the clash between commands and literal words with an 'escape' prefix: words after 'escape' are typed as text even if they would
      otherwise be a dictation-mode command.
    quote: To dictate words that would otherwise get interpreted as dictation mode commands, you can say `escape` followed by the words you want transcribed,
      such as saying `escape press air` to dictate the text "press air".
    tier: PRIMARY
    contested: False
    source: Basic Usage | Talon Community Wiki
  - cid: W15-C24
    claim: Serenade maps spoken words such as 'dash' to symbols; to get the literal word instead of the symbol, the user can escape it by saying 'escape'.
    quote: If you want to use the literal text representation of a symbol (e.g., the word `dash` rather than the `-` character, you can escape it by saying
      escape.
    tier: PRIMARY
    contested: False
    source: Serenade | Code with voice (docs)
  - cid: W15-C06
    claim: In Windows dictation, letters and symbols are entered through an explicit spelling mode started with 'start spelling', where the user can say the
      symbol, the letter, or an ICAO phonetic-alphabet word.
    quote: You can dictate most numbers and punctuation by saying the number or punctuation character. To dictate letters and symbols, say "start spelling."
      Then say the symbol or letter, or use the ICAO phonetic alphabet.
    tier: PRIMARY
    contested: False
    source: Use voice typing to talk instead of type on your PC
  - cid: W15-C23
    claim: Dragon offers a Numbers Mode that users switch into before or during dictation to force numbers to come out as numerals rather than words.
    quote: If you frequently dictate numbers that must be in numeral form ("4") rather than text form ("four"), you can switch to Numbers Mode before or during
      your dictation.
    tier: PRIMARY
    contested: False
    source: Dictating numbers (Dragon Professional Group help)
  - cid: W15-C26
    claim: Serenade defaults to Command Mode, where an utterance that is not a valid command shows an x and does nothing; for cases like dictating a longer
      block of text, users may want Serenade to simply type out everything they say.
    quote: serenade's default mode is command mode. in this mode, if you say something that isn't a valid serenade command, serenade will show an x next to the
      command and won't do anything. to enable command mode, just say command mode. sometimes, like when dictating a longer block of text, you want serenade to
      simply type out everything you're saying, rather than listen for other commands.
    tier: PRIMARY
    contested: False
    source: Serenade | Code with voice (docs)

### id: f2a1e73dcdd3#13ec89c611

- **section:** 7.3 Spoken commands vs literal words
- **sentence:** Windows exposes a command delay setting [W15-C05].
- **cited:**
  - cid: W15-C05
    claim: Windows voice typing has a user setting for how long it waits before carrying out a voice command.
    quote: Wait time before acting setting allows users to choose how long Voice typing waits before carrying out a voice command.
    tier: PRIMARY
    contested: False
    source: Use voice typing to talk instead of type on your PC

### id: 30af741a9bd3#c09eaa16f2

- **section:** 7.3 Spoken commands vs literal words
- **sentence:** An Apple user reports that pausing too long before "period" yields the word, not the mark (secondary, contested) [W15-C29].
- **cited:**
  - cid: W15-C29
    claim: An Apple Community user reports that Apple Dictation's handling of spoken 'period' depends on timing: pausing slightly too long before 'period'
      produces the word rather than the mark.
    quote:
    tier: SECONDARY
    contested: True
    source: When ending a sentence while dictating, I... - Apple Community

### id: 29a6646a4de1#fef705fb0c

- **section:** 7.3 Spoken commands vs literal words
- **sentence:** Dragon has an option so formatting survives a mid-phrase pause [W15-C21].
- **cited:**
  - cid: W15-C21
    claim: Dragon has an option controlling whether automatic number and phrase formatting still applies when the speaker pauses mid-phrase; without it,
      formatting may not take effect across a pause.
    quote: If selected, enables automatic number and phrase formatting when you pause while saying them. If deselected, automatic number and phrase formatting
      may not take effect if you pause.
    tier: PRIMARY
    contested: False
    source: Auto-Formatting dialog box (Dragon for PC help)

### id: 09a5503a78b0#5624a3c8dd

- **section:** 7.3 Spoken commands vs literal words
- **sentence:** Talon's prose formatters keep hyphens and apostrophes; code formatters strip punctuation to make a valid identifier [W15-C10].
- **cited:**
  - cid: W15-C10
    claim: Talon community's prose formatters keep hyphens and apostrophes, while its code formatters strip punctuation so the result is a valid identifier.
    quote: Prose formatters (marked with * in the help window) preserve hyphens and apostrophes. Non-prose (code) formatters strip punctuation instead, for
      example to generate a valid variable name.
    tier: PRIMARY
    contested: False
    source: talonhub/community: Voice command set for Talon, community-supported

### id: abc873b7a33d#757e2d01c7

- **section:** 7.3 Spoken commands vs literal words
- **sentence:** Talon capitalizes after a sentence-ending mark it heard [W15-C15], but that state goes stale when the cursor moves [W15-C16].
- **cited:**
  - cid: W15-C15
    claim: Talon's dictation mode tracks whether the last spoken mark ended a sentence (period, exclamation point, question mark) and then automatically spaces
      and capitalizes the next phrase.
    quote: When in dictation mode, it keeps track of when you have said a sentence-terminating character like a period, an exclamation point, or a question
      mark. When it hears those characters, it will automatically space and capitalize the next phrase.
    tier: PRIMARY
    contested: False
    source: Getting Started With Dictation Mode – Ataraxy
  - cid: W15-C16
    claim: Talon's dictation auto-capitalization decides from the commands the user last spoke, so after the cursor is moved elsewhere it keeps capitalizing (or
      not) based on stale state.
    quote: whether the dictation.py file thinks a word should be auto-capitalized depends entirely on the last commands you said- so if you say a command, then
      move the cursor to a different place in the document, the dictation.py command will have no idea that you moved elsewhere in the document and will still
      be capitalizing (or not capitalizing) things based on the things you said
    tier: PRIMARY
    contested: False
    source: Getting Started With Dictation Mode – Ataraxy

### id: 8be78e15d397#fb1eb08a4a

- **section:** 7.3 Spoken commands vs literal words
- **sentence:** Its context-sensitive option reads text near the cursor by select-and-copy; it may be slow and fail in some apps [W15-C14].
- **cited:**
  - cid: W15-C14
    claim: Talon's context-sensitive dictation setting can be enabled to improve automatic spacing and capitalization in dictation mode, but it may be slow and
      may not work in some applications because it relies on selecting and copying the text near the cursor.
    quote: to improve automatic spacing and capitalization in dictation mode, you can enable the user.contextsensitivedictation setting. you can enable this
      globally in the settings.talon file, which you can open by saying customize settings. context sensitive dictation may be slow and may not work in some
      applications because it relies on selecting and copying the text near the cursor
    tier: PRIMARY
    contested: False
    source: Basic Usage | Talon Community Wiki

