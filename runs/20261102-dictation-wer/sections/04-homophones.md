## 4. Homophones and real-word errors

### 4.1 How big the problem is in dictatr's census

Exact homophones are a small slice of dictatr's errors. Near-homophones are a larger one. The 24 benchmark dictations are read FLEURS sentences [L1-C44, L1-C01], so they overlap the FLEURS set and likely do not reflect the user's own vocabulary (inferred). On them, the production stream makes 106 errors over 2,152 reference words (4.93% WER) [L1-C01]; the census scores with Whisper's English normalizer and does not merge compounds [L1-C47]. Of those, near-homophone substitutions are 17.0% and exact homophones 1.9%, while rare/OOV words are 34.9% [L1-C02]. FLEURS read sentences look similar: near-homophones 16.2%, exact homophones 4.4%, rare/OOV 31.5% [L1-C03]; because the dictations are built from FLEURS sentences, this is not independent confirmation (inferred) [L1-C44]. On AMI headset meetings, function words and fillers dominate at 51.5%, and exact homophones are 0.5% [L1-C04].

The top dictation substitutions are mostly not classic homophone pairs. They include the → a (2), kundalini → kadali (2), schengen → shenzhen (1) and asus → asis (1) [L1-C05]. The top AMI substitutions include t → tv (84) and l → lcd (39) [L1-C06]. dictatr's experiments found that AMI spells acronyms as letters while Parakeet Unified writes them as words, which counts as errors [L1-C08], so these AMI pairs are likely scoring artefacts rather than misrecognitions (inferred) [L1-C06, L1-C08]. A classic homophone corrector (their/there, to/too) can therefore reach at most about 2–4% of errors on read speech, as the census classifies them (inferred) [L1-C02, L1-C03, L1-C47]. Other top dictation substitutions, such as the → a, year → years, rip → rib and pa → pay, look like swaps that need context rather than vocabulary; the census list does not say which of them it counts as near-homophones (inferred) [L1-C05].

### 4.2 Methods: confusion sets vs masked-LM scoring

| Method | Reported result | Conditions | Cids |
|---|---|---|---|
| Per-set classifiers (Carlson et al. 2001) | .981 accuracy on 19 sets, .973 on 265 sets | synthetic data (hearsay) | W4-C02 |
| Masked LM fill-mask plus confusion sets (Zesch et al.) | .965 accuracy | NEWS, 52 sets, threshold μ = 10; not directly comparable to the above (contested) | W4-C01 |
| Winnow (WinSpell) vs Bayesian (BaySpell) | WinSpell significantly more accurate | full, unpruned feature set | W4-C04 |
| RoBERTa pseudo-log-likelihood rescoring | 30% relative WER reduction (contested) | rescoring hypotheses of an end-to-end LibriSpeech model; needs a hypothesis list dictatr does not produce [L1-C11]; one pass per word [W4-C09] | W4-C05 |

Unconstrained fill-mask correction can introduce new errors such as false alarms. Zesch et al. therefore restrict it to confusion sets [W4-C03]. The method has limits. Fill-mask cannot score words outside the model vocabulary, so sets with any OOV member were dropped [W4-C28]. It covers only single-word errors, which excludes sets like {a life, alive} and {its, it's} [W4-C29].

Full pseudo-log-likelihood scoring runs the model once per word, with that word masked. This can be slow [W4-C09]. MLMs can be fine-tuned to score without masking, in one pass [W4-C06]. A confusion-set checker only needs to mask the few positions that hold a set member (inferred) [W4-C03, W4-C09]. Local context matters most: rescoring stayed competitive with half the context, and the authors expect the nearby ~20 words to carry most of the effect [W4-C10]. ELECTRA's discriminator is pretrained to flag, per token, whether a plausible substitute replaced it [W4-C23]. That matches "is this word a mishearing?" (inferred) [W4-C23].

### 4.3 Results on ASR output: strong vs weak baselines

Gains shrink when the baseline is strong or the domain is conversational. GPT-2 rescoring on Hub5 2000 Switchboard and CallHome did not improve WER by 0.1 or more for any λ or configuration [W4-C08]. LLM rescoring of 16-best lists gave 0.3 absolute on SWB [W4-C07]. Rescoring also trades error types: when deletions drop, insertions tend to rise [W4-C11]. The LM helps most on content words and on removing wrong rare words, with smaller gains on high-frequency words [W4-C12].

Phonetic methods target the near-homophone case more directly. Van Gysel et al. combined ASR output with phonetic alternatives in a rescorer and gained 4.4–7.6% relative WER on popular movie-title benchmarks [W4-C15]. In G-SPIN, an LLM choosing among phonetic candidates beat picking the top masked-LM candidate [W4-C13]. Its noisy test data was made by mixing noise into clean audio (contested) [W4-C14]. A transcript-correction tool, into which the user typed the two previous words, the candidate and the next word, resolved 60.3% of targeted errors (95% CI .469–.738) when manually tested on 500 surveys [W4-C16, W4-C17]; it is not an automatic corrector.

dictatr has no N-best list today. Its offline recognizer decodes greedily [L1-C11]. In one window sweep, modified beam search scored 12.06% WER against 10.28% greedy with the same window options [L1-C07]; whether that holds after window levelling is untested. Any disambiguator should therefore work on the 1-best text (inferred) [L1-C07, L1-C11].

### 4.4 Small on-device encoders

| Model | Size | Latency | Conditions | Cids |
|---|---|---|---|---|
| MobileBERT | [NFD] | 62 ms | Pixel 4; GLUE 77.7, 0.6 below BERT-base | W4-C18 |
| TinyBERT-4L | 14.3M params, 55 MB | 18 ms CPU | fault-detection benchmark; single sample, 50–100 runs, Colab CPU | W4-C19, W4-C22 |
| TinyBERT-4L INT8 | 41 MB | negligible change | 86.9% F1 on the same fault-detection task | W4-C20 |
| DistilBERT INT8 | 255 MB → 132 MB | [NFD] | 1.8% F1 loss | W4-C21 |
| ELECTRA-small | ~14M params (secondary) | [NFD] | — | W4-C24 |

These figures come from non-ASR tasks and other hardware [W4-C18, W4-C22]. They suggest a 4-layer encoder fits the ≤ 300 MB budget. Latency on the Ryzen 8845H is unmeasured, and no cited source measures how accurately a ≤ 4-layer encoder resolves confusion sets (inferred) [W4-C19, W4-C20].

### 4.5 Building confusion sets

CMU hosts a General American English homophone list based on Townsend's 1975 handbook [W4-C26]; its licence is not in the pack. CMUdict may be used for any purpose without restriction [W4-C27], so sets can be built from CMUdict pronunciation collisions (inferred) [W4-C27]. Van Gysel et al. learned phonetic confusion and insertion probabilities by aligning phonetic hypotheses to ground-truth transcripts [W4-C25]. dictatr could mine pairs the same way from its own census substitutions (inferred) [W4-C25, L1-C05]. sherpa-onnx 1.13.8 also exposes a homophone replacer that takes a lexicon and rule FSTs [L1-C15, L1-C17].

### 4.6 False alarms and over-correction

False alarms are the main risk. The threshold trades misses against false alarms. A value of 100 nearly eliminated false alarms while missing about 8% of errors; the chosen 10 balanced the two [W4-C30]. On learner text, the false-alarm rate rose about 100-fold over news, from .001 to .107 [W4-C31]. On documented Wikipedia errors, false alarms and misses rose by an order of magnitude [W4-C32]. Proper nouns are a specific hazard. Names like Schengen were written as Shigen, Schingen and Shenzhen by greedy Parakeet decoding [L1-C23]. A checker with Shenzhen in a set could "fix" a correct Shenzhen, or the reverse (inferred) [L1-C05, L1-C23]. In the probe, the greedy output that wrote "Shenzhen visa" had a minimum token probability of 0.634 [L1-C46]; whether a confidence threshold would flag it depends on a threshold nobody has measured, so confidence may not catch this case (inferred). Biasing in the decoder is fragile too. Hotword score 3 fixed one of four errors [L1-C24], and scores 5 and 8 emitted hundreds of repeated tokens [L1-C25].

### 4.7 What this means for dictatr

1. **Do not build a broad homophone corrector first** (our recommendation). Exact homophones are 1.9% of dictation errors and 4.4% on FLEURS [L1-C02, L1-C03]. Rare words are larger and belong to the vocabulary work in §3 [L1-C02]. dictatr already applies custom words, longest key first, before filler removal and the LLM polish [L1-C27, L1-C28]; extend that list rather than duplicating it.
2. **Build a narrow, gated disambiguator as an experiment** (our recommendation; the design below is ours, not a published system). (a) Build confusion sets from CMUdict pronunciation collisions [W4-C27] plus pairs mined from census substitutions [L1-C05, W4-C25]. (b) Trigger only when the 1-best text holds a set member. (c) Score each candidate with an INT8 4-layer encoder over about ±10 words of context [W4-C10, W4-C20]. (d) Replace only when the score ratio clears a threshold, and sweep it: in the masked-LM study a value of 100 almost eliminated false alarms at about 8% missed errors, while the chosen 10 balanced the two [W4-C30]. Cost: about 41–55 MB, and 18 ms per inference on a Colab CPU in a fault-detection benchmark [W4-C19, W4-C20, W4-C22]; per-slot cost on the 8845H is unmeasured. Measure added p90 against the run brief's 100 ms bar [L1-C48], and if many slots trigger, batch them into one pass or cap them per dictation (our recommendation). Risk: false alarms [W4-C31, W4-C32] and unknown accuracy for a small encoder.
3. **Protect names; gate on confidence only if it is shown to separate errors** (our recommendation). sherpa-onnx 1.13.8 returns one log-probability per token [L1-C20, L1-C21]. The probe output that wrote "Shenzhen visa" had a minimum token probability of 0.634 [L1-C46], so a low-confidence gate might miss such a name (inferred). Measure detection precision/recall of low log-prob tokens against census errors before using the gate. Never touch words in the user's custom words or preferred spellings [L1-C12, L1-C14]. Exclude capitalised tokens (inferred) [L1-C23].
4. **Treat the built-in homophone replacer as unproven for English** (our recommendation). It needs a lexicon and rule FSTs [L1-C17]; test it only with a small rule set and count broken words, after step 2's sets exist [L1-C15, L1-C17].
5. **Evaluate** (our recommendation): score before/after on the 24 dictations with wer_normalized.py [L1-C09], whose paired bootstrap already gives the interval on the difference [L1-C43]; repeat on FLEURS and AMI. Report the number of edits that fixed errors and that broke correct words, separately per set, and sweep the threshold [W4-C30]. Measure added p90 latency on the 8845H with 4 threads. Accept only zero net harm on AMI, given the domain sensitivity [W4-C31]. The 24 dictations are read FLEURS sentences [L1-C44, L1-C01], so a real user set is needed before trusting gains (our recommendation).
6. **Consider routing ambiguous slots to the existing guarded LLM polish** rather than a new model (our recommendation) [L1-C13, W4-C13]. This likely falls outside the 100 ms added-p90 bar [L1-C48] (inferred): the polish needs a configured endpoint [L1-C31] and allows 600 tokens with a 12 s timeout [L1-C32]; its actual latency is not measured in the pack [NFD].

### 4.8 Open questions / [NFD]

- No measured result for a confusion-set or masked-LM checker on Parakeet-class 1-best output. [NFD]
- Accuracy of ≤ 4-layer encoders on confusion sets. [NFD]
- Encoder latency on the Ryzen 7 8845H, and in Go via ONNX Runtime. [NFD]
- Share of near-homophone census errors that are function-word or inflection swaps. [NFD]
- Share of user-visible contraction homophones (its/it's, your/you're) on unnormalized output. [NFD]
- Licence of the CMU homophone list. [NFD]
- Whether the beam-search regression holds after window levelling. [NFD]
- Whether sherpa-onnx's homophone replacer helps English at all; the pack has only its config. [L1-C17]
- How {its, it's} and multi-word sets would be handled [W4-C29].
