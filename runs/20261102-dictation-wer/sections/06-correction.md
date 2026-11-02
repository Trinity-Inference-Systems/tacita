## 6. Correction passes, the two hypotheses and confidence

### 6.1 What a correction pass would be fixing

Under the census's scoring (Whisper normalization, compounds not merged) [L1-C47], the shipped stream makes 106 errors over 2,152 words on the 24 read dictations (4.93% WER): 76 substitutions, 17 deletions and 13 insertions [L1-C01]. The GPU benchmark section, which uses "whisper" normalization, reports 4.37% for the 24 dictations through `transcript.Stream` with sherpa-onnx int8 [L1-C50, L1-C39]; the 24-dictation production stream scored 5.65% plain WER after normalization when scored with `wer_normalized.py` [L1-C09]. The 24 dictations are read FLEURS sentences [L1-C44, L1-C01], so they overlap FLEURS and do not reflect the user's own vocabulary (inferred). Rare/OOV words cause 34.9% of the dictation errors, near-homophones 17.0% and exact homophones 1.9% [L1-C02]. FLEURS has a similar mix: 31.5% rare/OOV, 16.2% near-homophone, 4.4% homophone [L1-C03]. Typical misses are kundalini → kadali and schengen → shenzhen [L1-C05]. A text-only corrector has to guess these words from context. Rare words with no acoustic evidence are where hallucination risk is highest (inferred) [L1-C02, W5-C13].

dictatr already has three text-side hooks: whole-word custom-word replacement [L1-C12], an optional LLM polish whose prompt carries the primary transcript, an optional independent ASR hypothesis and preferred spellings [L1-C14], and a guard that ships the polish only if it looks like a plausible copy-edit [L1-C13]. Custom words already run before filler removal and before the polish [L1-C27], longest key first [L1-C28, L1-C29], and filler removal is on by default [L1-C30]. The polish is an external endpoint call: it runs only when an LLM endpoint is configured [L1-C31] and allows 600 completion tokens with a 12 s timeout [L1-C32].

### 6.2 N-best generative correction: when it helps

| Setting | Result | cid |
| --- | --- | --- |
| HyPoradise H2T-LoRA, LLaMA-13B | −77.1% rel. WER on ATIS, −55.1% on WSJ (contested) | W5-C01, W5-C02 |
| HyPoradise H2T-ft | no gain on CORAAL or SwitchBoard | W5-C03 |
| HyPoradise, LibriSpeech at 1.8% WER | little room to correct | W5-C04 |
| T5 corrector on Transducer, 1-best | no gain | W5-C05 |
| T5 corrector on Transducer, 5-/10-best | 6.0% / 7.7% rel. on test-other | W5-C05 |
| Zero-shot GPT-4, Transducer vs Whisper N-best | 25.2% vs 2.6% avg. rel. | W5-C06 |

The N-best list is the lever. A 1-best input gave nothing for the Transducer corrector [W5-C05], and ChatGPT correction can lose accuracy with only the top hypothesis [W5-C09]. Whisper N-best lists often differ only in formatting, which starves the corrector of diversity [W5-C07]. Gains shrink as the base model gets stronger: zero-shot correction helped smaller Whisper models more, with 7.5–17.6% WERR on all but large-v2 [W5-C08]. dictatr's beam path is currently worse than greedy: modified beam search on windows scored 12.06% WER against 10.28% greedy [L1-C07]. The Go offline result carries only one hypothesis (tokens, log-probs, timestamps) [L1-C20], so no N-best list is available to dictatr today.

### 6.3 Counter-evidence on strong models and small LLMs

In Gu et al.'s LibriSpeech test, every prompted generic LLM made the ASR worse; the best was Llama-70B zero-shot at 8.8%/13.0% WER (contested) [W5-C12]. Those LLMs hallucinated 3–12% of words, while the specialized ECLM hallucinated none [W5-C13]. GPT-3.5 correction moved Whisper Large V3 on dev-clean from 3.11 to 3.34 WER, +7.4% relative, while lowering it for Whisper tiny and medium [W6-C29]. GPT-4 correction underperformed even the mean WER on Sawyer in Imai et al. [W6-C30]. Unconstrained GPT-3.5 also truncated some outputs, adding deletions [W5-C10]. Over-correction appears even in a fine-tuned streaming corrector, which slightly hurt accuracy at chunk 2 [W5-C25].

### 6.4 Small correctors: sizes and latency

| Corrector | Size / cost | Result | cid |
| --- | --- | --- | --- |
| ECLM (Gu et al.) on Parakeet output | 69M–1B params, WER falls with size; 44 ms (size/hardware not stated) | −24% CHiME-6, −13% CallHome, −7% Switchboard (rel.) | W5-C14, W5-C16, W5-C17 |
| FastCorrect (non-autoregressive) | 6–9× faster than AR at equal accuracy | 8–14% WER reduction, AISHELL-1 + internal | W5-C19 |
| FastCorrect 2 (multi-candidate) | — | further 3.2% / 2.6% over single-candidate | W5-C20 |
| SoftCorrect | parallel generation | −26.1% / −9.4% CER, Mandarin sets | W5-C21 |
| StreamCorrect, Ultravox-1B | 1.92B params, ~3.8 GB; +96 ms avg last-token latency | — | W5-C22, W5-C23, W5-C24 |

The reported ECLM gains were on conversational and noisy sets (CHiME-6, CallHome, Switchboard) [W5-C14]; no read-dictation result is in the evidence. Training data must match the structure of real ASR errors more than it needs realistic synthetic speech [W5-C18]. A strong Transducer's own decodes can be too clean to train on; Ma et al. had to synthesize errors by augmentation [W5-C11]. StreamCorrect caps edits at 8 new tokens per 500 ms chunk to prevent aberrant output [W5-C26]. The Ultravox-1B corrector needs about 3.8 GB [W5-C23].

### 6.5 What vendors document

Apple Dictation in macOS 27 uses an on-device model for spelling, punctuation and capitalization, in English, on M3+ Macs with ≥12 GB memory [W5-C27]. Wispr Flow budgets under 200 ms each for ASR and LLM inference [W5-C28]. Wispr says LLMs for personalized formatting have high recall but very low precision [W5-C29]. Dragon adapts to words, phrasing and word order from the user's own documents [W5-C30].

### 6.6 Combining two unequal systems

ROVER combines system outputs into one minimal-cost word transition network by iterative dynamic-programming alignment [W6-C01], then picks words by a voting scheme (NIST1) [W6-C03]. Its gain in Fiscus's evaluation was 11.8% relative (contested) [W6-C02]. Voting ties were frequent: 5,320 in about 30,000 words [W6-C03]. A correct lone system can be outvoted [W6-C25]. Iterative alignment is order-dependent and not guaranteed optimal [W6-C22]. ROVER needs diverse errors [W6-C04]; its approximate WER is the members' average minus their diversity [W6-C05]. Frequency-based ROVER may not beat the best single system [W6-C26]. In Doutre et al., the teacher ensemble was worse than the best single teacher for Spanish (18.1 vs 16.4) and French (20.2 vs 18.8) but better for Portuguese (21.9 vs 22.8) [W6-C27, W6-C28]. With only two systems, combining multiple hypotheses per system beats 1-best ROVER [W6-C07]. Confidence weighting beat unweighted ROVER in 40 of 48 cases by 0.1–1.5 points [W6-C06].

Deliberation, a second pass over acoustics plus first-pass hypotheses, gave 12% relative over LAS rescoring and 23% on proper nouns [W6-C19], at extra compute [W6-C20]. Two-pass RNN-T + LAS rescoring cut WER 17–22% (secondary) [W6-C21].

### 6.7 Word-level confidence for transducers

The Go offline result has `YsLogProbs` beside tokens, timestamps and durations [L1-C20, W6-C14]. Values are log-probabilities ≤ 0 [W6-C15]. Locally, greedy decoding with the installed Parakeet returned one log-prob per token on every probed file (63/66/40) [L1-C21]. The installed model is RNN-T, not TDT [L1-C26]; the TDT greedy code path keeps the selected token's LogSoftmax value [W6-C13], and NeMo's duration confidence is TDT-only [W6-C31]. Results pass through ITN and homophone replacement after decoding [W6-C16], so text and tokens may diverge (inferred) [W6-C16]. The online result struct has no log-prob field beside tokens and timestamps; its `json` field was not examined [W6-C24].

Max-probability confidence is weak: overtrained RNN-T models are overconfident [W6-C09]. Locally, the greedy output that wrote "Shenzhen visa" had a minimum token probability of 0.634 over the whole utterance [L1-C46]; if that minimum sits above a chosen threshold, the Shenzhen substitution would pass a confidence gate (inferred). Entropy-based confidence detected wrong words up to 4× better on Conformer-RNN-T at similar cost [W6-C08, W6-C10]. It cannot flag deletions [W6-C11]. AUC-ROC/AUC-PR overstate quality under class imbalance [W6-C12]. For gating Whisper output to an LLM, a lowest-word threshold of 0.7 balanced WER against traffic [W6-C17]; the Large model was insensitive to the sentence threshold [W6-C18].

### 6.8 What this means for dictatr

1. **Probe confidence first.** Map `YsLogProbs` to words via BPE pieces and test whether low values mark the 89 substitution and insertion errors; the 17 deletions have no token to score (our recommendation) [L1-C01, L1-C21, W6-C11]. Cost: Go code only, no added model. Report a threshold-based metric such as precision at fixed recall rather than AUC, which imbalance inflates (our recommendation) [W6-C12]. Some confident substitutions may be missed: the "Shenzhen visa" utterance's lowest token probability was 0.634 [L1-C46], so a gate below that would not flag it (inferred). Max-prob may be overconfident; entropy needs full logits, which the Go API does not return (inferred) [W6-C08, W6-C09, L1-C20]. If rule-FST ITN is enabled, it rewrites text but not tokens, so re-check the mapping with ITN on (inferred) [W6-C16].
2. **Gate polish on disagreement + low confidence.** Send to polish only spans where the live zipformer and Parakeet disagree or confidence is low (our recommendation) [L1-C14]. Re-tune thresholds on Parakeet log-probs; Whisper's 0.7 does not transfer (inferred) [W6-C17]. The gate cuts how often polish is called; it does not bring polish within the bar. Polish is an external endpoint call [L1-C31] with a 12 s timeout [L1-C32], outside the ≤ 100 ms / ≤ ~300 MB local budget and, if the endpoint is remote, outside the offline requirement (brief). Evaluate with `wer_normalized.py` (paired bootstrap already built in [L1-C43]) and log changed words per item in asrlab, to catch over-correction [W5-C13, W5-C25].
3. **Avoid a ROVER of two systems.** Two voters tie on every disagreement (inferred) [W6-C03, W6-C07]; ensembles can lose to the best member [W6-C26, W6-C27]. Use Parakeet as default and let zipformer only nominate alternatives (our recommendation) [W6-C25]. Align on the online timestamps [W6-C24] after normalizing acronyms [W6-C23, L1-C08].
4. **Keep the polish guard strict.** Prompted LLMs made LibriSpeech WER worse in Gu et al. (contested) [W5-C12], and GPT-3.5 raised Whisper Large V3 dev-clean WER 3.11→3.34 while lowering it for tiny and medium [W6-C29]. Measure the guard's reject rate, polish p50/p90 and endpoint memory in evaldaemon (our recommendation) [L1-C13, L1-C32]. Score the WER delta against references with disfluencies marked, since removed false starts would otherwise count as deletions (inferred). Outside the local budget, as in #2.
5. **Defer N-best LLM correction.** Revisit only if (a) sherpa-onnx exposes an N-best list through the Go API (not evidenced) and (b) a beam configuration matches greedy on asrlab (our recommendation) [L1-C07, L1-C20]; a T5 corrector trained on 1-best Transducer hypotheses gave no gain, while 5-/10-best inputs did [W5-C05].
6. **A small specialized corrector is the only trained option worth a trial.** Gu et al.'s ECLM ranges from 69M to 1B parameters, and WER falls with size [W5-C16]. They report 44 ms, but neither model size nor hardware is stated for that figure [W5-C17]; CPU latency and MB are [NFD]. Gains were on conversational sets [W5-C14]; train on dictatr-style errors [W5-C18]. Accept only at ≤ 100 ms added p90 and ≤ ~300 MB in evaldaemon (our recommendation). A 1B-class SpeechLM at ~3.8 GB [W5-C23] is far over that ~300 MB bar (brief).

### 6.9 Open questions / [NFD]

- Does Parakeet RNN-T greedy log-prob separate right from wrong words on dictatr? [NFD]
- ECLM size in MB, CPU latency and gain on read dictation. [NFD]
- Does the online result's `json` carry per-token scores? [NFD]
- Does sherpa-onnx expose an offline N-best list through the Go API? [NFD]
- Measured gain of any two-system combination with one streaming and one offline transducer. [NFD]
- Over-correction rate and latency of dictatr's current polish + guard. [NFD]
