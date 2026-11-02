Lowering dictatr's word error rate without changing the model

## Contents and pointers

Run `20261102-dictation-wer` ran in unattended mode per PROCEDURE.md §7. The brief is `brief.md`, the ledger is `threads/*/claims.jsonl` with the `repairs.jsonl` overlay, the gate output is in `verification.md`, and the red team is in `redteam/`. Every `[Tn-Cnn]` cites a ledger claim. PRIMARY claims carry verbatim quotes checked against the fetched source. T0 covers the local projects on this machine.

1. Summary · 2. Where dictatr's errors are, and what a fix outside the model can reach · 3. Your words: dictionaries, phonetic matching, G2P and decode-time biasing · 4. Homophones and real-word errors · 5. Language models: fusion, rescoring and the user's own text · 6. Correction passes, the two hypotheses and confidence · 7. Formatting, spoken commands, ITN and how WER is scored · 8. Audio capture, front-end processing, segmentation and stitching · 9. Speed and memory with the same model: CPU settings, quantization and other hardware · 10. Making the same model better: adaptation and personalization · 11. What dictation products do, learning from corrections, and measuring changes · 12. Ranked plan · 13. Method, verification and retractions


## 1. Summary

### 1.1 The answer

No technique in this report has a measured WER reduction on Parakeet Unified within dictatr's pipeline (inferred), apart from the level normalization dictatr already ships, which moved the 24-dictation production stream from 9.21% to 5.65% plain WER (+3.55 points, 95% interval +1.14 to +6.88) [L1-C09]. dictatr's benchmark dictations are read FLEURS sentences [L1-C44], so they likely do not reflect the user's own vocabulary (inferred). The first step is a personal test set (our recommendation) [L1-C44, W16-C21]. After that, the near-term options are runtime configuration, capture checks and post-decode vocabulary handling (our recommendation) [W9-C26, L1-C33, L1-C02]. Most of these change speed or memory rather than WER (inferred). Decode-time hotwords, neural denoisers and prompted LLM correction have counter-evidence today, some of it contested (inferred) [L1-C07, L1-C25, W8-C05, W5-C12]. Adapting the same weights (joint-layer personalization, text-only adaptation) is possible but unmeasured on Unified, and any gain must survive int8 export [W12-C34] (our recommendation).

### 1.2 Key findings

1. On the 24 read FLEURS dictations [L1-C01, L1-C44], rare or out-of-vocabulary words cause 34.9% of errors and exact homophones 1.9% [L1-C02]. Substitutions are 76 of 106 errors (4.93% under the census's Whisper normalization without compound merging) [L1-C01, L1-C47]; the GPU benchmark, which uses "whisper" normalization, scores the same 24 dictations at 4.37% through sherpa-onnx int8 [L1-C39, L1-C50].
2. Stock sherpa-onnx hotwords need modified beam search [W1-C11], which scored 12.06% WER against 10.28% for greedy in one window sweep [L1-C07]. In a 3-file, one-term probe, hotword score 3 fixed one of four errors; scores 5 and 8 emitted hundreds of repeated hotword tokens [L1-C24, L1-C25].
3. On one Linux host with all three session pools at seven threads, turning off ONNX Runtime spinning cut a 5 s decode from 662 ms to 107 ms (experimental repo) [W9-C26]. The repo's named host is an i9-13900KF [W9-C28]; dictatr runs 4 threads on the 8845H, so the gain may be far smaller [NFD]. Turning off the memory pattern removed a doubling of retained memory with no measurable slowdown [W9-C34].
4. dictatr already keeps 0.4 s of pre-trigger audio on key or click starts [L1-C45]. In other apps, capture lost edge words: TypeWhisper's word overlap was 67–92% without pre-roll for onsets up to +100 ms and 100% with it (one PR) [W13-C21]; Hex kept the final word on 2 of 10 clips released 200 ms early [W13-C11]. dictatr's edge loss is unmeasured [NFD].
5. wer_normalized.py already pairs comparisons on the same audio [L1-C43]. Item-level intervals are too optimistic for one speaker's correlated dictations, and speaker-level or blockwise resampling is proposed instead [W16-C16, W16-C19]. The current paired interval is 5.7 points wide on 24 dictations [L1-C09].
6. This machine's default mic source runs WebRTC gain control, noise suppression and transient suppression [L1-C33, L1-C34]. Raw audio beat neural-enhanced audio in all 40 tested medical-ASR configurations (contested) [W8-C05]. Prompted generic LLMs made LibriSpeech WER worse (contested) [W5-C12].
7. A GGUF Q8_0 export of Parakeet Unified [L1-C54] run by transcribe.cpp on Vulkan is measured on this Ryzen 7 8845H / Radeon 780M (Mesa RADV) [L1-C39, L1-C52]: release-to-text p90 0.51→0.20 s [L1-C36], 0.51→0.09 CPU-s per audio-s [L1-C37], 1.3–1.6 vs 1.8–2.7 GB total memory [L1-C38], WER tied on levelled input [L1-C39]. Hex's buffered stream lost accuracy (7.16% vs 4.18%, 73 vs 14 deletions) [L1-C40].
8. Unified int8 vs fp32 is unmeasured [NFD]. Large int8 losses were reported for the TDT v3 sibling (18.26% vs 8.28% in one app's issue) [W11-C01], while v2 int8 scored 11.0% in another comparison [W11-C05]. fp32 added 1.32 GB RSS on the v2 control [L1-C42], so we treat it as a diagnostic only (our recommendation).

### 1.3 Top actions

1. Build a personal set of 100–300 real dictations per slice (vendor blog) [W16-C21]; extend wer_normalized.py's existing paired bootstrap [L1-C43] to session-blocked resampling [W16-C19]; adopt a 0.5-point gate only once intervals are that narrow (our recommendation) [W16-C22].
2. Ship an ORT provider config with spinning and the memory pattern off; check p90, CPU and RSS in evaldaemon (our recommendation) [W9-C26, W9-C34, W9-C39].
3. A/B the PipeWire-processed source against the raw mic, and run a key-offset replay of first- and last-word recall; raise the 0.4 s pre-roll or add a release tail only within the run brief's 100 ms p90 bar (our recommendation) [L1-C33, L1-C45, L1-C48, W13-C11, W13-C12].
4. Offer the measured Vulkan decoder as an opt-in on the 780M; it lowers latency and memory, not WER (our recommendation) [L1-C36, L1-C38, L1-C39].
5. Then measure phonetic matching over custom words (custom-word order and longest-first already ship) [L1-C27, L1-C28, L1-C23], a blank penalty sweep 0–0.75 [W11-C23, W11-C24], and an fp32-vs-int8 encoder A/B as a diagnostic only [L1-C42, W11-C06] (our recommendation).

## 2. Where dictatr's errors are, and what a fix outside the model can reach

### 2.1 The error census

The 24 benchmark dictations are read FLEURS sentences [L1-C44, L1-C01]. They are not the user's own dictations: they share material with the FLEURS set, so the two read columns below are not independent samples, and neither reflects the user's vocabulary (inferred) [L1-C44].

On these 24 dictations, the production stream makes 106 errors over 2,152 reference words, a 4.93% WER as scored by the census [L1-C01]. Of these, 76 are substitutions, 17 deletions and 13 insertions [L1-C01]. Substitutions are the bulk of what is left (inferred) [L1-C01].

Three WER figures exist for this same 24-item stream, depending on scoring. The census gives 4.93%, scored with Whisper's English normalizer and no compound merging [L1-C01, L1-C47]. The GPU benchmark section, which uses "whisper" normalization, gives 4.37% for sherpa-onnx int8 [L1-C39, L1-C50], and the plain-WER result scored with wer_normalized.py is 5.65% [L1-C09]. Each number below says which one it uses.

The census sorts each error into a class. The two read sets show a similar ordering (rare words first, exact homophones last; insertions and deletions swap places), but they overlap, so this is not independent confirmation [L1-C02, L1-C03, L1-C44]. AMI looks very different [L1-C04]:

| Class | Dictation (106 errors) | FLEURS (591 errors) | AMI headset (9,570 errors) | Claims |
| --- | --- | --- | --- | --- |
| Rare / OOV word | 34.9% | 31.5% | 5.1% | L1-C02, L1-C03, L1-C04 |
| Function word / filler | 17.9% | 20.3% | 51.5% | L1-C02, L1-C03, L1-C04 |
| Near-homophone | 17.0% | 16.2% | 6.9% | L1-C02, L1-C03, L1-C04 |
| Other substitution | 13.2% | 13.7% | 11.3% | L1-C02, L1-C03, L1-C04 |
| Other insertion | 9.4% | 6.4% | 5.3% | L1-C02, L1-C03, L1-C04 |
| Other deletion | 5.7% | 7.4% | 19.5% | L1-C02, L1-C03, L1-C04 |
| Exact homophone | 1.9% | 4.4% | 0.5% | L1-C02, L1-C03, L1-C04 |

On read speech, rare or out-of-dictionary words are the largest class, about a third of errors [L1-C02, L1-C03]. Exact homophones are the smallest class on all three sets [L1-C02, L1-C03, L1-C04].

The top dictation substitutions include kundalini → kadali (2) and schengen → shenzhen (1), next to the → a (2) [L1-C05]. Several of them look like rare words replaced by a similar-sounding form, sometimes another real word such as Shenzhen (inferred) [L1-C05]. The same list also holds tunafish → tuna and eee → epc, which look like compound-splitting artefacts of the scoring rather than misrecognitions, so the rare/OOV share is an upper bound on what vocabulary work can reach (inferred) [L1-C05].

### 2.2 What the AMI figure is made of

On AMI headset clips, function words and fillers cause 51.5% of errors and "other deletion" another 19.5% [L1-C04]. Rare words are only 5.1% [L1-C04]. The top AMI substitutions include yep → yeah (30), yeah → no (25), kay → okay (25) and yeah → yep (21) [L1-C06]. These are backchannels, not dictation content (inferred) [L1-C04, L1-C06].

Part of the AMI score is a scoring convention. AMI writes acronyms as spelled letters, while Parakeet Unified writes them as words, and this counts as errors [L1-C08]. The census shows it directly: t → tv (84), l → lcd (39) and x → xml (21) [L1-C06]. So AMI is a poor target for vocabulary or homophone work, and some of its errors are not recognition errors at all (inferred) [L1-C04, L1-C06, L1-C08].

### 2.3 What each class implies for the kind of fix

- **Rare words (about a third of read errors).** These are the target for vocabulary, biasing and phonetic matching. The share is an upper bound: some entries are scoring artefacts (tunafish → tuna), the words come from FLEURS text rather than the user's vocabulary, and a lexicon reaches only the words the user lists (inferred) [L1-C02, L1-C03, L1-C05, L1-C44].
- **Near-homophones (about 16–17%).** These are close-sounding substitutions such as rip → rib and pa → pay; a language-model or context signal would be needed to choose between real words (inferred) [L1-C02, L1-C03, L1-C05].
- **Exact homophones (1.9% on dictation, 4.4% on FLEURS).** A perfect homophone disambiguator could remove at most this share of the census errors (inferred) [L1-C02, L1-C03].
- **Deletions (17 of 106 on dictation).** Deletion fixes have little room on read dictation (inferred) [L1-C01].

Normalization moved the 24-dictation production stream from 9.21% to 5.65% plain WER, a +3.55-point difference (95% interval +1.14 to +6.88) [L1-C09]. This interval comes from the paired bootstrap that wer_normalized.py already computes [L1-C43].

### 2.4 What the current pipeline uses, and what it leaves on the table

| Component | Today | Claims |
| --- | --- | --- |
| Final recognizer | English Parakeet transducer, decoded greedily; the installed model is Parakeet Unified (inferred) | L1-C11, L1-C18 |
| Model type | RNN-T (EncDecRNNTBPEModel), joiner of 1,025 classes (1,024 tokens + blank), no duration outputs; not TDT | L1-C26 |
| Model files | decoder, encoder, joiner (int8 ONNX) and tokens.txt only | L1-C18 |
| Custom words | Whole-word, case-insensitive replacement of listed mishearings, longest key first, before filler removal and the LLM polish | L1-C12, L1-C27, L1-C28 |
| Filler removal | On by default | L1-C30 |
| LLM polish | External endpoint call (600 tokens, 12 s timeout), shipped only if a guard judges it a plausible copy-edit | L1-C13, L1-C31, L1-C32 |
| Polish prompt | Primary transcript, optional independent ASR hypothesis, user's preferred spellings | L1-C14 |

sherpa-onnx 1.13.8's Go offline config offers greedy_search or modified_beam_search, a hotwords file and score, blank penalty, rule FSTs/FARs and a homophone replacer [L1-C15]. Its LM config takes a model path and a score scale [L1-C16]. The homophone replacer takes a lexicon and rule FSTs; its dictionary-directory field is unused [L1-C17]. The shipped library contains a modified-beam-search decoder for NeMo transducers [L1-C19]. dictatr uses none of these options today beyond greedy decoding (inferred) [L1-C11, L1-C15].

Beam search is not free. In one dictatr window sweep, modified beam search scored 12.06% WER against 10.28% for greedy with the same window options [L1-C07]. That sweep is not shown to be after window levelling, so the gap may differ on today's stream [NFD]. In the local probe, hotwords were run with modified beam search [L1-C24].

There is no CTC head in the installed export, so CTC-based word spotting cannot run on it (inferred) [L1-C18]. Qwen3-ASR through sherpa-onnx returns no token times, which the incremental transcript and speaker labels need [L1-C10].

### 2.5 Local probes

- **Confidence is cheap to read; whether it finds errors is untested [NFD].** The Go result carries per-token log-probabilities next to tokens, timestamps and durations [L1-C20]. Greedy decoding with the installed model returned one log-probability per token on every probed file (63/66/40 tokens) [L1-C21]. Yet the greedy output that wrote "Shenzhen visa" had a minimum token probability of 0.634 [L1-C46], so a low-confidence gate with a threshold below that would not catch this real-word substitution (inferred).
- **One rare word, several wrong forms.** Greedy decoding wrote Schengen as Shigen and Schingen in one FLEURS recording and as Shenzhen twice in another [L1-C23]. An exact misheard→correct map would need every variant (inferred) [L1-C12, L1-C23].
- **Hotwords needed BPE input in the probe.** Hotwords written as plain words failed to encode and were skipped; the same word as BPE pieces encoded without error [L1-C22]. Whether another config setting would accept plain words is untested [NFD].
- **Hotword probe on three files.** Hotwords encoded only as BPE pieces [L1-C22]; with Schengen boosted that way, modified beam search ran on three files [L1-C24, L1-C25]. At score 3 it fixed one of two Schengen errors in one recording and none of the Shenzhen errors in the other [L1-C24]. At scores 5 and 8 it emitted hundreds of repeated hotword tokens on all probed files, including one whose reference lacks the word (511 and 1,197 tokens against 41) [L1-C25].

### 2.6 What this means for dictatr

1. **Score AMI separately, with acronym and filler normalization.** Add letter-sequence ↔ acronym equivalence (t v ↔ tv) and a filler/backchannel report to `wer_normalized.py`, and stop using raw AMI WER as the target for vocabulary work. Cost: a small scoring change, no runtime cost; risk: hiding real errors, so print both scores (our recommendation) [L1-C04, L1-C06, L1-C08].
2. **Build a personal test set before sizing vocabulary work.** The 34.9% rare-word share comes from read FLEURS text, so record real dictations with the user's own vocabulary and recount the classes there, with compounds merged. Cost: recording time; no runtime cost (our recommendation) [L1-C02, L1-C05, L1-C44].
3. **Extend the custom-word file with phonetic matching.** Custom words already run longest key first, before filler removal and the polish [L1-C27, L1-C28]; the extension is to match recognized spans against the correct form of each entry, not only listed mishearings [L1-C12, L1-C23]. Build the test vocabulary independently of the test references (for example from the user's custom words), evaluate with asrlab on the personal set and on FLEURS/dictation items with Schengen and kundalini, and report false replacements on the full dictation set and on a no-vocabulary control. Cost: a string-level pass in Go after decoding; latency and memory against the 100 ms p90 / 300 MB bar are unmeasured [NFD] (our recommendation) [L1-C05, L1-C12, L1-C23].
4. **Use YsLogProbs as a gate only if it separates errors.** It needs no new bindings and no extra decode [L1-C20, L1-C21]. First measure, in evaldaemon, the precision and recall of low log-prob tokens against census errors; the probe already shows a confident Shenzhen substitution at min token probability 0.634 that a gate would skip [L1-C46]. Do not gate the phonetic matcher on confidence unless this check passes (our recommendation).
5. **Reuse the polish guard for any local corrector.** It already rejects outputs that are not plausible copy-edits (our recommendation) [L1-C13].
6. **Treat sherpa-onnx hotwords as a low-priority experiment.** In the probe they needed BPE pieces, ran with beam search (which lost 1.8 points in one window sweep), fixed 1 of 4 misrecognized tokens across two recordings of one sentence, and looped at scores ≥ 5. If tested: cap score at ≤ 3, guard output length, measure latency against the 100 ms p90 bar, and compare against greedy plus phonetic matching on the same set (our recommendation) [L1-C07, L1-C22, L1-C23, L1-C24, L1-C25].
7. **Do not spend first on exact-homophone disambiguation.** Its ceiling is 1.9–4.4% of read-speech census errors (our recommendation) [L1-C02, L1-C03].
8. **Keep Parakeet's token times in any combination step**, and treat TDT-specific methods as not directly applicable to this RNN-T export (our recommendation) [L1-C10, L1-C26].

### 2.7 Open questions / [NFD]

- Whether the beam-search regression (12.06% vs 10.28%, one window sweep) is a bug in windowing or inherent, and whether it holds after window levelling; untested on full utterances [NFD] [L1-C07].
- Whether plain-word hotwords work with a different tokenizer setting in the Go config [NFD].
- Whether the built-in homophone replacer works for English at all [NFD] [L1-C17].
- Which LM formats and decoding methods the LM config accepts with this model [NFD] [L1-C16].
- How well per-token log-probs predict the census errors, given confident substitutions such as Shenzhen [NFD] [L1-C46].
- How text normalization (contraction expansion) and unmerged compounds shift the homophone and rare/OOV class counts [NFD].
- Latency and memory cost of beam search plus hotwords, and of phonetic matching, against the 100 ms p90 / 300 MB bar [NFD].
- The census is 106 dictation errors [L1-C01] on read FLEURS material [L1-C44]; class shares on the dictation set are small-sample and not the user's vocabulary (inferred) [NFD].

## 3. Your words: dictionaries, phonetic matching, G2P and decode-time biasing

### 3.1 Why vocabulary matters for dictatr
dictatr's benchmark dictations are read FLEURS sentences [L1-C44]; there are 24 of them, with 2,152 reference words [L1-C01]. They therefore overlap the FLEURS set and likely do not reflect the user's own vocabulary (inferred) [L1-C44]. On them the shipped stream makes 106 errors over 2,152 words, 4.93% WER [L1-C01], under the census scoring, which uses Whisper's English normalizer and does not merge compounds [L1-C47]. The GPU benchmark section, which uses "whisper" normalization, reports 4.37% for the same 24 dictations through transcript.Stream with sherpa-onnx int8 [L1-C50, L1-C39]; scored plain with wer_normalized.py, the normalized production stream is 5.65% [L1-C09]. Under the census labels, rare or out-of-vocabulary words cause 34.9% of errors, near-homophones 17.0% and exact homophones 1.9% [L1-C02]. FLEURS shows a similar shape: 31.5% rare or out-of-CMUdict words, 16.2% near-homophones [L1-C03]; because the dictations reuse FLEURS sentences, this is not independent confirmation (inferred) [L1-C44]. Meetings differ: on AMI, function words and fillers cause 51.5% of errors and rare words only 5.1% [L1-C04]. Dictation-set substitutions include kundalini → kadali (2) and schengen → shenzhen [L1-C05]. The census does not merge compounds, so its WERs run slightly above wer_normalized.py's [L1-C47]. A user lexicon can reach at most about a third of these errors; the real share is likely lower, since some of the class may be compound-splitting scoring artefacts and a lexicon only fixes words the user lists (inferred) [L1-C02, L1-C47].

### 3.2 How vendors structure a user lexicon
| Vendor | Fields / mechanism | Where it acts | cids |
|---|---|---|---|
| Amazon Transcribe | Phrase, SoundsLike, IPA, DisplayAs; SoundsLike and IPA now ignored; 50 Kb file cap | Recognition + display | W14-C01, W14-C02, W14-C05 |
| Azure | Phrase list with one weight for the whole list; advised ≤ 2,000 phrases | Recognition | W14-C06, W14-C07 |
| Azure | Lexical text → display text; rewrite rules match case-insensitively, output case-sensitively | Post-recognition | W14-C08, W14-C09 |
| Google | CustomClass; boost > 0, practical max 20; phrase boost applies only to the whole phrase | Recognition | W14-C18, W14-C19, W14-C21 |
| Deepgram | Keyterms: plain terms, no weights; find-and-replace splits timing across output words | Recognition; post | W14-C12, W14-C16 |
| AssemblyAI | Custom Spelling (from → one-word to); keyterms ≤ 1,000 phrases of ≤ 6 words | Post; recognition | W14-C22, W14-C23 |
| Dragon | Spoken form, e.g. "shoo tsee" for Hsueh-tze | Recognition | W14-C24 |

Azure pronunciation files map display form to a spoken form such as "IEEE" → "i triple e", but need a custom-trained model (secondary) [W14-C28]. Amazon wants spoken-letter acronyms written A.B.C. and numbers spelled out in Phrase, with digits only in DisplayAs [W14-C03, W14-C04]. Microsoft says a written-form pattern is unlikely to work when users say an acronym colloquially, e.g. "zippy twenty two" [W14-C11]. Deepgram's malformed keyterms return no error and boost nothing [W14-C13]. Its output may not match the keyterm's formatting [W14-C15]. dictatr already has the post-recognition layer: ApplyCustomWords replaces whole-word, case-insensitive mishearings [L1-C12], longest key first so longer phrases win over their prefixes [L1-C28, L1-C29]. It runs before filler removal and before the optional LLM polish [L1-C27]; filler removal is on by default [L1-C30]. The polish prompt also carries the user's preferred spellings [L1-C14], but polish needs a configured LLM endpoint [L1-C31] and allows a 12-second timeout [L1-C32], so it lies outside the 100 ms local budget (inferred).

### 3.3 Phonetic-similarity correction and its precision limit
SpellMapper retrieves candidates from misspelled n-gram mappings, with up to 90% recall in the top 10 on Spoken Wikipedia [W3-C01]. It cuts WER by 6.4–21.4% relative on three public datasets (contested) [W3-C02]. On a transducer not used in its data preparation, the gain is similar, with recall 1.8–7.2% lower and precision 0.2–4.7% lower [W3-C03]. Its corrector is a 67M-parameter BERT [W3-C04]. Precision of 77–87% means many false positives [W3-C06]. These are vocabulary phrases hallucinated into unrelated text, e.g. corrupting "an artist's right to fail" [W3-C07]. Its test vocabularies are capitalized phrases and rare words taken from each user's own reference texts [W3-C05]; that likely flatters recall compared with a vocabulary chosen without the references (inferred). Its authors say edit-distance retrieval is slow, non-trainable and may have low recall [W3-C08].

Apple's phonetic search plus rescoring improves WER 4.4–7.6% relative on movie-title benchmarks [W3-C09]. It learns phone confusion probabilities by aligning phonetic hypotheses with ground truth [W3-C10]. Yet removing its phonetic features improved quality slightly in an ablation (contested) [W3-C12]. The same authors warn that TTS-generated training data can bias a corrector toward synthetic-audio errors (contested) [W3-C11]. For name matching, Double Metaphone had the best average recall (0.221), ahead of Metaphone (0.209) and Soundex (0.208) (secondary) [W3-C27]. Recall that low suggests plain phonetic codes are weak alone (inferred) [W3-C27]. Phonetic-similarity entity correction has reported drawbacks when the output differs in word form (secondary, contested) [W3-C29].

### 3.4 G2P options
| Option | Method | Licence | Notes | cids |
|---|---|---|---|---|
| CMUdict 0.7b | ~138k manual ARPAbet entries | [NFD] | Base lexicon | W3-C18 |
| Sequitur | Joint-sequence n-gram | [NFD] | 6.12% PER, 25.71% word error on CMUdict (secondary) | W3-C19, W3-C20 |
| Phonetisaurus | OpenFst-based | BSD-3 | Built for ASR | W3-C16, W3-C17 |
| g2p_en | Neural OOV prediction | Apache 2.0 | Python | W3-C13, W3-C14 |
| DeepPhonemizer | Dictionary first, Transformer for OOV | [NFD] | Dictionary-first lookup | W3-C15 |
| OpenPhonemizer | espeak-compatible IPA | Permissive, non-GPL use | Dictionary adds ~100 MB but is much faster | W3-C21, W3-C22 |

Traditional n-gram G2P was still largely favoured over seq2seq models [W3-C19]. A combined n-best system reached 5.76% PER (secondary) [W3-C20]. Even the best system gets about a quarter of words wrong at word level, so a hand-checked dictionary should take priority over G2P (inferred) [W3-C20, W3-C15].

### 3.5 Spelled letters and acronyms
dictatr found AMI writes acronyms as spelled letters while Parakeet Unified writes words, which scores as errors [L1-C08]. AMI's top substitutions are t → tv (84), l → lcd (39) and x → xml (21) [L1-C06]. Dragon assumes dictated letters are initials or acronyms, uppercase by default [W3-C24]. It formats acronyms said as words (NATO) or as letters (HTML) [W3-C25]. Its spelling mode accepts only letters and numbers, reducing misinterpretation [W3-C23]. A lightweight seq2seq spelling generator beat an LM-driven rule baseline for spoken name capture [W3-C26].

### 3.6 Decode-time biasing
sherpa-onnx hotwords need modified_beam_search; greedy does not support them [W1-C11]. dictatr's Parakeet decodes greedily [L1-C11]. The 1.13.8 Go config offers both methods, hotwords file and score [L1-C15]. The shipped library contains a NeMo-transducer beam decoder [L1-C19, W1-C13]. In one dictatr window sweep, beam search scored 12.06% WER against 10.28% greedy with the same window options [L1-C07]; whether that holds after window levelling is untested [NFD]. In a local probe, hotwords written as plain words (Schengen, Shenzhen) failed to encode for the installed model and were skipped, while the same word written as BPE pieces encoded without error [L1-C22]. Greedy wrote Schengen as Shigen, Schingen and Shenzhen [L1-C23]. At score 3, beam search fixed one of two Schengen errors in one recording and none of the Shenzhen ones in another [L1-C24]. At scores 5 and 8 it emitted hundreds of repeated hotword tokens on every probed file, including one without the word [L1-C25]. The PR author also found hotwords either raised hallucination and WER or rarely fired (contested) [W1-C16]. A user saw digit strings corrupted under beam search while greedy was almost always correct (contested) [W1-C17]. The Aho-Corasick graph boosts partial matches and cancels the boost if no hotword completes [W1-C12]. NeMo says key phrases must match the model's capitalization [W1-C15].

GPU-PB phrase boosting raised key-phrase F-score 8–10% absolute with greedy and 17–23% with beam, and improved overall WER [W1-C01]. It slowed decoding 2–5% in RTFx with lists up to 1,000 phrases [W1-C02]; its CPU cost inside sherpa-onnx is unmeasured [NFD]. Gains were largest where key phrases were dense [W1-C03]. Greedy boosting can degrade words outside the list [W1-C22]. CTC-WS gave the best greedy accuracy but needs full audio [W1-C08]. It replaces greedy spans with context-graph matches [W1-C06]. A hybrid Transducer-CTC model is what lets CTC-WS run on a transducer [W1-C07]. The installed export is RNN-T only, with no CTC head among its files [L1-C26, L1-C18]. A CTC "unified" variant appears in NVIDIA's catalog (secondary) [W1-C10].

Over-biasing is real. Keyword biasing improved named entities 14.6–22% relative but not overall WER (contested) [W1-C18]. Adding an n-gram LM improved WER by 1–21.6% relative to keyword biasing alone [W1-C19]. Growing lists shrink gains [W1-C20]. In TurboBias, more distractors moved F-score 81.1% → 78.4% and WER 9.86% → 11.42%, still beating no boosting (12.83%) [W1-C23]. Vendors warn that stronger boosts insert unspoken words [W14-C17, W14-C20]. AssemblyAI advises starting with no keyterms (secondary) [W14-C27]. Deepgram advises 20–50 terms [W14-C14]. Microsoft advises at most 2,000 phrases and warns longer lists cost quality and latency [W14-C07]. Unbiased-word WER barely moved in Le et al. [W1-C04].

Bias-list sources: a list holding every rare word from the reference plus 500 distractors per utterance halved rare-word WER with icefall shallow fusion, an oracle setting (inferred) [W1-C05]. Real-world context lists instead raised common-word WER [W1-C26]. Participant names gave the best entity coverage [W1-C27]. Wispr Flow uses on-screen names [W1-C28]. It auto-learns from user edits, skipping common words and famous names [W1-C29, W1-C30]. Dragon promotes temporary words once used [W14-C25].

### 3.7 What this means for dictatr
1. Do not ship sherpa-onnx hotwords on Parakeet now (our recommendation) [L1-C07, L1-C24, L1-C25, W1-C16]. In one pre-levelling window sweep beam search was 1.78 points worse, and scores ≥ 5 ran away in a small probe. If retested, use BPE-piece hotwords, scores ≤ 3 and a repetition guard; gate in asrlab on the 24 dictations plus FLEURS with the existing paired bootstrap in wer_normalized.py (our recommendation) [L1-C22, L1-C25, L1-C43]. Measure beam search's added p90 against the run brief's 100 ms bar, since its time cost on dictatr is unmeasured [NFD] (our recommendation) [L1-C48].
2. Extend the existing ApplyCustomWords table (already longest-first, before filler removal and polish) into a structured lexicon: written form, spoken/sounds-like variants, and an optional pronunciation used only by post-decode phonetic matching (our recommendation) [L1-C12, L1-C27, L1-C28, W14-C24]. sherpa-onnx hotwords do not work with greedy search and dictatr decodes greedily, so a pronunciation cannot reach the current decoder (inferred) [W1-C11, L1-C11]. Amazon has dropped its SoundsLike/IPA fields [W14-C02]; Dragon keeps a spoken form [W14-C24]. Its memory cost is unmeasured [NFD]; check it against the run brief's ~300 MB bar [L1-C48], and expect false replacements as the main risk (inferred) [W3-C06]. Score with wer_normalized.py and a per-entry hit/false-hit count in evaldaemon (our recommendation) [L1-C43, W3-C06].
3. Add phonetic fallback matching in Go: look up the user's dictionary and CMUdict first, run G2P (e.g. BSD Phonetisaurus or Apache g2p_en) only offline when an entry is saved, so the Go runtime compares stored phone strings with a confusion-weighted phone distance (our recommendation) [W3-C15, W3-C17, W3-C14, W3-C10, W3-C18]. Require a high threshold and fire only on rare-word spans. Do not rely on ASR confidence to choose spans: the probe's wrong "Shenzhen visa" output had minimum token probability 0.634 [L1-C46]. Build the test vocabulary independently of the references and measure false fires on a no-vocabulary control set (our recommendation) [W3-C05, W3-C07, W1-C26].
4. Keep lists short and user-sourced: corrections after paste, with common-word filters (our recommendation) [W1-C29, W1-C30, W1-C20, W14-C14].
5. Normalize acronyms in scoring and add letter-sequence handling (our recommendation) [L1-C08, L1-C06, W3-C24].
6. Track greedy boosting (GPU-PB style) as a sherpa-onnx change; it fits greedy but risks out-of-list words, and its CPU cost is unmeasured (our recommendation) [W1-C01, W1-C22].
7. Collect a personal test set of real dictations before treating the rare-word share as the planning number; the current set is read FLEURS text (our recommendation) [L1-C44].

### 3.8 Open questions / [NFD]
- Licences and CPU latency/memory of Sequitur, CMUdict and DeepPhonemizer [NFD].
- Go integration path for G2P (cgo, port, or save-time only) [NFD].
- G2P accuracy on names, brands and the user's TTS dictionary [NFD].
- Precision of phonetic correction on dictatr's own data [NFD].
- Share of the rare/OOV class left after merging compounds and number formats [NFD].
- Whether greedy boosting can run in sherpa-onnx 1.13.8 without patching, and its CPU cost [NFD].
- Hotword behaviour at scores 1–2, with longer lists, with ModelingUnit/BpeVocab set, and after window levelling [NFD].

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

## 5. Language models: fusion, rescoring and the user's own text

### 5.1 Where an LM could help on dictatr's errors

On the 24 read dictations, the shipped stream makes 106 errors over 2,152 reference words, 4.93% WER: 76 substitutions, 17 deletions, 13 insertions [L1-C01]; the census scores with Whisper's English normalizer and does not merge compounds [L1-C47]. The same levelled production stream scored 4.37% on sherpa-onnx in dictatr's GPU benchmark [L1-C39], and another dictatr experiment reports 5.65% [L1-C09], so each number below names its scoring. The 24 dictations [L1-C01] are read FLEURS sentences [L1-C44], so they overlap FLEURS and do not reflect the user's own vocabulary (inferred). Rare or out-of-vocabulary words cause 34.9% of those errors, near-homophones 17.0% and exact homophones 1.9% [L1-C02]. FLEURS shows a similar mix: 31.5% rare/OOV, 16.2% near-homophone, 4.4% homophone [L1-C03]. Typical misses are kundalini → kadali and schengen → shenzhen [L1-C05]. AMI headset clips differ: function words and fillers cause 51.5% of errors and rare words only 5.1% [L1-C04]. Many AMI substitutions are acronym convention (t → tv, l → lcd, x → xml) [L1-C06], because AMI spells acronyms as letters and Parakeet Unified writes them as words [L1-C08]. So on the read dictations the largest single error class an LM could address is rare/OOV words (inferred) [L1-C02]; on AMI the acronym substitutions are a scoring convention that an LM would not fix (inferred) [L1-C06, L1-C08].

### 5.2 Shallow fusion, ILM estimation and LODR

Plain shallow fusion is the baseline that the better methods beat. With 30K-hour RNN-T and AED models, internal LM estimation (ILME) gave up to 15.5% relative WER reduction over shallow fusion on out-of-domain LibriSpeech and 6.8% on in-domain Microsoft production sets [W2-C12]. In an empirical study for transducers, LODR beat shallow fusion in every task, ran close to ILME, and beat density ratio in most tests [W2-C11]. In icefall's tutorial, the best shallow-fusion WER at beam size 4 was 2.77/7.08, and LODR improved on it [W2-C13]. LODR needs an extra bigram LM estimated on the source domain, for example the ASR training corpus [W2-C14]. The icefall numbers use beam size 4 [W2-C13]; the ILME and LODR study claims do not report greedy-decoding results (inferred) [W2-C11, W2-C12]. Beam search by itself is no shortcut: in the NGPU-LM paper, beam search without an LM gave no significant gain over greedy and was about 11x slower [W2-C06].

### 5.3 Greedy-compatible fusion (NGPU-LM) and its CPU caveat

NGPU-LM re-structures n-gram LMs for GPU inference and adds customizable greedy decoding for transducers, AED and CTC with under 7% compute overhead [W2-C01]. Greedy decoding with it cut WER by 8.4% relative (both transducers, SPGI) to 9.7% relative (TDT, SLURP) [W2-C03]. It can close more than 50% of the greedy-to-beam gap out of domain without beam search's slowdown [W2-C02]. NeMo calls greedy NGPU-LM fusion less accurate than full beam search but a good speed/accuracy balance [W2-C20]. NeMo also documents that applying the LM only to non-blank tokens can produce excessive blank predictions at higher LM weights [W2-C19]. LMs used under 100 MB of GPU memory, except the SPGI LM at 1.5 GB [W2-C07]. A greedy-path method matters for dictatr because its offline recognizer decodes greedily [L1-C11] and its beam path scored 12.06% against 10.28% greedy [L1-C07].

The CPU caveat: greedy LM fusion needs full-vocabulary scoring at every step. The authors say this would be impractically slow with conventional LM implementations because of CPU-bound sequential queries (contested) [W2-C08]. The method is built for GPU inference and its memory figures are GPU memory [W2-C01, W2-C07]; no CPU overhead figure is in the pack, so the <7% overhead cannot be assumed on dictatr's CPU path [NFD]. The installed Parakeet Unified is RNN-T, not TDT, with a 1025-class joiner (1024 tokens plus blank) and no duration outputs [L1-C26], so the TDT result does not transfer directly; its small vocabulary makes per-step full-vocabulary scoring smaller than the general case the authors describe (inferred) [L1-C26, W2-C08].

### 5.4 What sherpa-onnx 1.13.8 offline actually supports

The Go offline config offers `greedy_search` or `modified_beam_search`, plus hotwords file and score, blank penalty, rule FSTs/FARs and a homophone replacer [L1-C15]. The Go LM config takes only a model path and a scale [L1-C16]. In C++, that model is a path to an ONNX model [W2-C15], and the offline example documents `--lm` as an RNN LM [W2-C17]. The C++ `OfflineLMConfig` has a LODR FST field [W2-C16], but the example uses it only when an RNN LM is also given [W2-C18]. The Go config exposes no LODR field (inferred) [L1-C16]. The config lists no LM option tied to greedy search, and the example describes the LM scale as "for rescoring", which suggests the LM is used only on the beam path (inferred) [L1-C15, W2-C18]. The shipped library contains a modified-beam-search decoder for NeMo transducers [L1-C19]. dictatr's offline recognizer decodes greedily [L1-C11]. In dictatr's own test, modified beam search on windows scored 12.06% WER against 10.28% greedy [L1-C07].

Local hotword probes show the beam path's fragility. Plain-word hotwords failed to encode and were skipped; BPE-piece hotwords encoded [L1-C22]. At score 3, beam search fixed one of two Schengen errors in one file and neither Shenzhen error in another [L1-C24]. At scores 5 and 8 it emitted hundreds of repeated hotword tokens on every file, including one whose reference lacks the word [L1-C25].

### 5.5 N-best rescoring and personal LMs

ProGRes, combining confidence scores, LLM sequence scoring and prompt-generated hypotheses, reported 5% to 25% relative WER gains across recognizers, using GPT-3.5 Turbo, GPT-4 Turbo and Llama-3 as generators and Llama-3 as scorer [W2-C26]; models of that size are likely beyond dictatr's ≤ 100 ms p90 / ~300 MB bar for added components [L1-C48] (inferred). A Transformer second-pass rescorer for streaming on-device ASR cut latency by over 50% versus an LSTM rescorer while improving quality (secondary) [W2-C27]. sherpa-onnx's Go result carries per-token log-probabilities [L1-C20], and greedy decoding returned one per token on every probed file [L1-C21]. That is a confidence signal, not an N-best list [NFD]. Schengen → Shenzhen is a census substitution error [L1-C05], and the greedy output that wrote "Shenzhen visa" had a minimum token probability of 0.634 over the whole utterance [L1-C46]; whether a token-confidence gate would flag such real-word substitutions is unmeasured (inferred). Deletions leave no token to score, so 17 of the 106 dictation errors are outside any token-confidence gate (inferred) [L1-C01].

On UserLibri (55 test-clean and 52 test-other users), text-only personalization lowered average per-user WER in streaming and non-streaming models, including 2.5 for test-other users when streaming [W2-C21]. In the NGPU-LM paper, an LM built from a list of 200 target keywords worked for keyword boosting [W2-C09]. Google's embedded personalized recognizer was evaluated on dictation and commands and used LM interpolation to share one model and limit disk (secondary) [W2-C28]. dictatr already has a user text channel: exact whole-word mishearing replacement [L1-C12], applied before filler removal and before polish [L1-C27], longest key first [L1-C28, L1-C29], and an LLM polish prompt with both hypotheses and preferred spellings [L1-C14], shipped only past a copy-edit guard [L1-C13]. Polish is an external endpoint call: it runs only when an LLM endpoint is configured [L1-C31] and allows 600 tokens with a 12 s timeout [L1-C32]; its actual latency is unmeasured [NFD], so it cannot be assumed to fit the 100 ms p90 bar [L1-C48] (inferred).

### 5.6 Counter-evidence

| Failure | Evidence | cids |
|---|---|---|
| Deletions | Adding LM scores to transducer scores raised deletions because the unscored blank dominates; NGPU-LM needed two-stage blank/non-blank selection | W2-C04, W2-C05 |
| Weight sensitivity | NeMo: higher LM weights on non-blank only can cause excess blanks and deletions | W2-C19 |
| Strong model / OOD | Whisper-LM, low-resource languages: up to 51% in-distribution and 34% OOD gains (contested), but Large models often saw minimal to negative gains on Spanish FLEURS and MLS (contested) | W2-C22, W2-C23 |
| Tuning transfer | Whisper-LM suspects Tiny-tuned LM parameters may not scale; too many tuning trials may overfit | W2-C24, W2-C25 |
| Beam path | Beam search worse than greedy in dictatr; hotword runaway at scores 5 and 8 | L1-C07, L1-C25 |
| Confidence | Schengen → Shenzhen substitution; the utterance containing it had min token prob 0.634, so whether a gate flags it is unknown (inferred) | L1-C05, L1-C46 |

### 5.7 What this means for dictatr

- **Do not ship LM fusion via `LmConfig` now.** It appears to apply only on the beam path (inferred) [L1-C15, W2-C18], which already raised WER 10.28% → 12.06% [L1-C07], and it wants an RNN LM in ONNX [W2-C15, W2-C17]. Revisit only if a beam config first matches greedy on asrlab (our recommendation) [L1-C07, L1-C16].
- **Diagnose the beam regression before any fusion.** Run asrlab with modified beam search and `MaxActivePaths` 4–8, and first break the 12.06% vs 10.28% gap into S/D/I via wer_normalized.py [L1-C07]. If deletions dominate, sweep blank penalty [L1-C15]; in NGPU-LM's tests, blank dominance raised deletions when LM scores were added [W2-C04], and whether it also drives dictatr's beam-search regression [L1-C07] is untested [NFD]. NGPU-LM saw no significant beam gain without an LM [W2-C06]. Cost: a day of runs; low risk (our recommendation).
- **Prototype CPU greedy fusion only behind a latency gate.** Implement two-stage blank/non-blank greedy fusion [W2-C05] with a small token n-gram. This needs either a sherpa-onnx C++ fork or a Go reimplementation of greedy RNN-T over ONNX Runtime, since the Go API exposes config and final results only, with no per-step logits (inferred) [L1-C15, L1-C20]. Accept only if evaldaemon shows ≤ 100 ms added p90 and ≤ ~300 MB [L1-C48]. The authors call full-vocabulary scoring impractical with conventional CPU-bound LM queries (contested) [W2-C08]; Unified's 1024-token vocabulary [L1-C26] makes that cost smaller than their general case, so the risk is real but unmeasured (inferred). Unified is RNN-T, not TDT [L1-C26] (our recommendation).
- **Personal LM only if the greedy-fusion prototype passes its gate.** Then build a per-user n-gram from custom words and polish-accepted edits [L1-C12, L1-C13]. NGPU-LM's 200-keyword LM worked with GPU greedy fusion [W2-C09]; UserLibri's text-only personalization lowered per-user WER [W2-C21]; neither has been run on CPU or on Parakeet Unified [NFD]. Accept only with ≤ 100 ms added p90 and ≤ ~300 MB [L1-C48], scored on rare/OOV errors [L1-C02] on the 24 dictations [L1-C01] and on a held-out personal set, since the dictations are read FLEURS sentences [L1-C44] (our recommendation). Until then, user text goes through the existing custom-word path, which already runs longest key first before polish [L1-C27, L1-C28]; only tuning or extensions of it are new work.
- **Use log-probabilities as a cheap confidence gate.** Flag low-probability tokens to decide when to invoke polish or a lexicon match [L1-C20, L1-C21]. Measure precision and recall against the 89 substitution and insertion errors of the census; the 17 deletions have no token to flag (inferred) [L1-C01]. Real-word substitutions such as Schengen → Shenzhen [L1-C05] may be missed: that utterance's minimum token probability was 0.634 [L1-C46], and the Shenzhen token's own probability is not in the pack (inferred). Gating cuts how often polish is called; polish itself is an external call [L1-C31, L1-C32] whose latency against the 100 ms bar [L1-C48] is unmeasured (our recommendation).
- **Tune any LM weight on one set and test on another.** Report FLEURS and AMI separately, since gains can turn negative out of domain (contested) [W2-C23] and over-tuned parameters may not transfer [W2-C25] (our recommendation). Note the 24 dictations [L1-C01] are read FLEURS sentences [L1-C44], so they overlap FLEURS (inferred).
- **Leave stock hotwords off.** If ever re-probed, use BPE pieces [L1-C22] and include a file without the term: scores 5 and 8 ran away on it [L1-C25], and score 3 was reported only on the two target files, fixing one of the Schengen/Shenzhen errors [L1-C24] (our recommendation).

### 5.8 Open questions / [NFD]

- CPU cost of greedy n-gram fusion on a Ryzen 7 8845H with 4 threads: no measurement [NFD].
- Any LM fusion WER on Parakeet Unified or other strong 0.6B transducers: none in pack [NFD].
- Whether Go 1.13.8 can reach the C++ LODR field: not shown [NFD].
- Whether sherpa-onnx's offline LM is ignored under `greedy_search`: inferred only, no source code claim [NFD].
- Size and latency of an ONNX RNN LM within 300 MB: [NFD].
- Why dictatr's beam search loses to greedy, and its S/D/I split: undiagnosed [NFD].
- N-best rescoring on dictatr: sherpa-onnx offline N-best output not evidenced [NFD].
- Precision of a log-prob gate on the 89 flaggable dictation errors: unmeasured [NFD].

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

## 7. Formatting, spoken commands, ITN and how WER is scored

### 7.1 Inverse text normalization (ITN): rules, not neural

Many state-of-the-art ITN systems use hand-written WFST grammars, because ITN tolerates almost no unrecoverable errors [W7-C01]. The risk is real: an ITN error can change meaning, e.g. "one hundred and twenty three dollars" becoming $23 [W7-C27]. Most NeMo ITN failures come from context (is "two pounds" weight or money?) or from the long tail of special cases [W7-C03]. On full sentences of the Google text normalization test data, NeMo ITN scores 12.7% WER against 0.9% for a neural model with covering grammars; the authors say the two numbers are not comparable [W7-C02]. A naive word2number converter scored lower exact match than NeMo ITN on the cleaned data: 98.5% on CARDINAL and 78.65% on DECIMAL [W7-C04].

Tooling exists. Pynini writes WFST grammars on OpenFst and exports them as FAR files [W7-C05]. WeTextProcessing (Pynini/OpenFst) ships English TN and ITN in its published package [W7-C06]. sherpa-onnx 1.13.8's Go offline recognizer config has rule FST/FAR fields [L1-C15]. sherpa-onnx's streaming (online) ITN example passes `rule_fsts` when building the online transducer recognizer [W7-C07]. In sherpa-onnx v1.13.8 the offline recognizer takes several comma-separated FSTs in `rule_fsts` and archives in `rule_fars` (secondary) [W7-C08]. Because these are recognizer config fields, ITN would run inside sherpa-onnx, before dictatr's Go code sees the text (inferred) [L1-C15].

Number formatters fail in visible ways. In the tamka benchmark, FluidAudio's formatter fixed money and dates but also wrote "1 of the things" and "1.17 1000000000", and dropped an "and" [W7-C30]. Parakeet itself is verbatim: it keeps "uh", "um" and repeats, sometimes spells numbers out, and once invented a currency sign [W7-C29].

### 7.2 Punctuation and capitalization

A post-hoc punctuation and case model adds size and inference time, and it has no acoustic cues [W7-C10]. Cui et al. found an end-to-end punctuated transducer (2-Decoder) cut punctuation-case-aware WER by up to 24% relative, 11.70% to 8.85%, against a cascade [W7-C09]. Their conditioned-predictor model ran at RTF 0.44 versus 0.79 for the cascade [W7-C11]. E2E punctuated models are reported to recognize words less accurately than equal-sized normalized models (hearsay) [W7-C12]. These results concern models we cannot swap; dictatr's model is fixed (inferred) [W7-C09].

Metrics exist to score this separately: PuncER, CaseER and PC-WER [W7-C13]. Tamka's "formatting errors" metric is WER including punctuation and capitals, run only on FLEURS and Earnings-22, whose references are punctuated [W7-C15]. In that benchmark, Granite Speech 2B with keywords often dropped punctuation and capitals entirely [W7-C14].

### 7.3 Spoken commands vs literal words

| Product | Mechanism | Claims |
|---|---|---|
| Apple Mac Dictation | Format, punctuation, capital and symbol commands always live; adds some punctuation automatically; "new line", "numeral" | W15-C01, W15-C02, W15-C03 |
| Apple Voice Control | When on, replaces standard Dictation | W15-C04 |
| Windows voice typing | User-set wait before running a command; "start spelling" mode for letters, symbols, ICAO words; Fluid dictation uses on-device small LMs for grammar, punctuation, fillers (Copilot+ PCs) | W15-C05, W15-C06, W15-C07 |
| Gboard | Spoken punctuation, not in every language | W15-C08 |
| Dragon | Auto commas/periods off by default, pause-based; number threshold; Numbers Mode; prompts when user edits formatted text | W15-C20, W15-C17, W15-C23, W15-C22 |
| Talon | Commands win in dictation mode; "escape" prefix types the words literally; formatters ("snake hello world" → hello_world); app/window-specific command sets | W15-C12, W15-C13, W15-C09, W15-C11 |
| Serenade | "escape" for literal "dash"; Command Mode default; identifiers formatted from names in scope | W15-C24, W15-C26, W15-C25 |

The common pattern for literal words is an explicit escape word [W15-C13, W15-C24] or a separate mode [W15-C06, W15-C23, W15-C26]. Timing matters too. Windows exposes a command delay setting [W15-C05]. An Apple user reports that pausing too long before "period" yields the word, not the mark (secondary, contested) [W15-C29]. Dragon has an option so formatting survives a mid-phrase pause [W15-C21].

Talon's prose formatters keep hyphens and apostrophes; code formatters strip punctuation to make a valid identifier [W15-C10]. A community blog reports that Talon's dictation mode tracks a spoken sentence-ending mark and then spaces and capitalizes the next phrase [W15-C15], but that this state comes from the last spoken commands, so it goes stale when the cursor moves [W15-C16]. Talon's context-sensitive option reads text near the cursor by select-and-copy; it may be slow and fail in some apps [W15-C14]. Wispr Flow applies styles per app category, and its Email style adds greetings, sign-offs and line breaks (secondary) [W15-C30].

Failure modes in a Linux tool: Vocalinux matched commands with exact lowercase strings, but whisper.cpp emitted "New line." and nothing matched [W15-C27]. In one user's issue report, newlines sent by `xdotool type` were dropped by GTK apps on X11 [W15-C28]. Tamka runs filler removal and repeat collapsing after Parakeet, then command rules (contested) [W7-C28].

### 7.4 Numbers and contractions are ambiguous

Dragon writes numbers as numerals at or above a user threshold, else as words [W15-C17]. Its docs admit "Two Hundred Forty Fifth Street" could be 245th Street, 200 45th Street or 240 5th Street [W15-C18]. Dragon always expands "It's always", since it may mean "It is" or "It has" [W15-C19]. Apple offers a "numeral" command for the next phrase [W15-C03].

### 7.5 How WER is scored

The Open ASR Leaderboard normalizes text before WER, including numbers ("zero" to "0"), spelling, and filler removal [W7-C16]. In its normalized reference transcriptions, punctuation, casing and disfluencies (fillers, repetitions, repairs) are removed [W7-C22]. Whisper's EnglishTextNormalizer drops hmm, mm, mhm, mmm, uh and um [W7-C17] and converts spelled numbers to numerals [W7-C18]. It does not remove repetitions or repairs, so output that removes them is scored as deletions against verbatim references unless those references are disfluency-cleaned (inferred) [W7-C17, W7-C22]. Whisper normalization lowered English WER by 5.1 points absolute [W7-C19]. Multi-reference scoring suggests reported WER over-estimates contentful errors [W7-C20]. On Earnings-21, ASR accuracy was poor for certain named-entity categories, which the authors call a significant impediment to transcript comprehension [W7-C21]. The leaderboard authors suggest splitting tasks by whether disfluencies are modeled or verbatim output is required [W7-C23].

dictatr's own baseline has three figures, depending on the scorer. The L1 error census, which uses Whisper's English normalizer without merging compounds [L1-C47], gives 4.93% (106 errors over 2,152 words on the 24 read dictations) [L1-C01]. dictatr's GPU benchmark, whose WER figures use "whisper" normalization [L1-C50], gives 4.37% on the levelled production stream with sherpa-onnx int8 [L1-C39]. Plain WER after audio normalization, scored with `wer_normalized.py`, is 5.65% [L1-C09]. `wer_normalized.py` already computes a paired bootstrap interval on WER differences [L1-C43]. The 24 dictations [L1-C01] are read FLEURS sentences [L1-C44], so they overlap FLEURS; that they contain little formatting (numbers, commands) and do not reflect the user's own vocabulary or spontaneous speech is our inference (inferred).

Disfluency removal has a cost. An off-the-shelf detector on ASR output significantly raised error on fluent words [W7-C25]. In the pipeline, ASR errors usually caused detection errors [W7-C26]. Still, E2E fluent-output ASR did slightly worse than ASR plus a specialized detector [W7-C24].

### 7.6 What this means for dictatr

- **Report two scores.** Keep `wer_normalized.py` (Whisper-style, with its existing paired bootstrap) for model comparisons [L1-C43, L1-C49], and add a formatted score (PC-WER, PuncER, CaseER) on punctuated references only, in asrlab and evaldaemon (our recommendation) [W7-C13, W7-C15, W7-C16, W7-C19]. Always state which scorer a WER came from (our recommendation): 4.93% census with Whisper normalization and no compound merging [L1-C47, L1-C01], 4.37% from the GPU benchmark's "whisper" normalization [L1-C50, L1-C39], 5.65% plain WER scored with `wer_normalized.py` [L1-C09]. Cost: low; scoring is offline and adds no runtime latency. Risk: normalized WER hides every formatting win or loss below (our recommendation) [W7-C17, W7-C18, W7-C22]. A formatted set should be new: the 24 dictations [L1-C01] are read FLEURS sentences [L1-C44], which likely have little to format (inferred; our recommendation).
- **Command layer on the decoder's text, ITN last.** Match commands on case- and punctuation-normalized tokens, not exact strings; add an "escape" word for literals (our recommendation) [W15-C27, W15-C13, W15-C24]. Test with a list of utterances that must be commands and ones that must be literal words; count both error types (our recommendation) [W15-C12]. Cost: low, pure Go string work, far below 100 ms (inferred).
- **Try WFST ITN, as one of two mechanisms.** Option (a): sherpa-onnx `rule_fsts`/`rule_fars` [L1-C15] (secondary) [W7-C08], starting from WeTextProcessing's English ITN [W7-C06] (our recommendation). With this option, ITN runs inside the recognizer before Go sees the text, so commands would see ITN output; the offline path's handling of tokens and log-probs under ITN is not in this pack, so re-check any token→word confidence mapping with ITN on (inferred) [L1-C15, L1-C20]. Option (b): apply rule-based formatting in Go after the command layer, which keeps commands and confidence on raw decoder output (our recommendation). Whether WeTextProcessing's English ITN loads as a sherpa-onnx rule FST is unverified [NFD]. Test either option on a number/money/date/address set, scored by exact match and by meaning-changing errors such as $23-type swaps (our recommendation) [W7-C27, W15-C18, W7-C30]. Accept only with ≤ 100 ms added p90 and ≤ ~300 MB added RSS in evaldaemon (our recommendation).
- **Avoid naive word2number.** It scored 78.65% exact match on DECIMAL, below NeMo ITN (our recommendation) [W7-C04].
- **Inject newlines as key events, not typed text.** The evidence is one user's issue report on GTK/X11; verify on GTK/X11 and Wayland targets (our recommendation) [W15-C28].
- **Fillers: measure what ships.** dictatr already removes fillers by default [L1-C30], after custom words and before the optional LLM polish [L1-C27]; this is not new work. Score raw vs cleaned output with fillers in and out of the reference, and remember that `wer_normalized.py`'s "whisper" mode uses Whisper's English normalizer [L1-C49], which drops only listed fillers (hmm, mm, mhm, mmm, uh, um) [W7-C17]. Add repeat collapsing (as tamka does, contested [W7-C28]) only if it wins on a set that contains legitimate repeats such as "had had" (our recommendation). Be cautious with an off-the-shelf disfluency detector on ASR output (our recommendation): in one study it significantly raised fluent-word error [W7-C25], and in the pipeline ASR errors usually led to detection errors [W7-C26]. Measuring fluent-word error needs disfluency-annotated references, which dictatr's sets are not shown to have (inferred). The LLM polish is an external endpoint call [L1-C31] whose request allows up to a 12 s timeout [L1-C32]; its actual latency is unmeasured [NFD], so do not count it as the filler mechanism inside the run brief's 100 ms added-p90 bar [L1-C48] (our recommendation).
- **Number mode.** Offer a numeral threshold or "numeral" command rather than guessing everywhere (our recommendation) [W15-C17, W15-C23, W15-C03].
- **Do not track capitalization state across cursor moves** without reading context; reset after focus changes (our recommendation). The source for stale state is a community blog [W15-C16]; context reading by select-and-copy may be slow or fail in some apps [W15-C14].

### 7.7 Open questions / [NFD]

- Latency and memory of WeTextProcessing English FSTs inside sherpa-onnx on dictatr hardware: [NFD].
- Whether WeTextProcessing's English ITN loads as a single sherpa-onnx rule FST, and whether ITN changes the offline result's tokens/log-probs: [NFD].
- Accuracy of any punctuation/case restoration model compatible with Parakeet Unified output under the 100 ms / 300 MB budget: [NFD].
- Whether Parakeet Unified (RNN-T) emits punctuation and casing at useful quality; tamka's notes cover verbatim behavior, not PC-WER [W7-C29].
- Command false-trigger rates for pause-based vs escape-based designs: [NFD].
- Per-app formatting benefit (e.g. email vs code): only vendor docs, no measurements [W15-C30].

## 8. Audio capture, front-end processing, segmentation and stitching

### 8.1 Speech enhancement and noise suppression

Most single-channel speech enhancement only slightly improves ASR, or degrades it [W8-C01]. Enhancement artifacts, not leftover noise, are identified as the main cause of the degradation [W8-C02]. In that experiment the unmodified enhanced signal did not beat the raw noisy signal [W8-C03]. Mixing some of the observed signal back in (the OA method, ω_obs 0.3–0.8) gave about 20% relative WER improvement on CHiME-3 real recordings [W8-C04]. Distortion and artifacts from enhancement often significantly degrade ASR rates [W8-C09], and small enhancement models often cannot reach sufficient quality [W8-C10].

The closest evidence for Parakeet is "When De-noising Hurts", a study of medical ASR systems that included a model the paper calls Parakeet. The claim does not say it is Unified. The study scored semWER rather than WER [W8-C05, W8-C06]. In that study, unenhanced noisy audio had lower semWER than enhanced audio in all 40 model-by-condition configurations it tested. The increases ranged from 1.1 to 46.6 points (contested) [W8-C05]. Under Gaussian noise at amplitude 0.017, Parakeet went from 15.58% to 27.48% semWER, and Whisper from 16.19% to 51.11% [W8-C06]. For short noise bursts at 10 dB SNR, Parakeet went from 10.05% to 13.29%, and the paper found no benefit from enhancement at any SNR for short noise [W8-C07]. The authors note that the OS-managed capture pipelines in their deployments often apply noise suppression or echo cancellation by default [W8-C08].

On this Linux machine, dictatr's capture is processed in this way. PipeWire's echo-cancel module runs WebRTC gain control, noise suppression, transient suppression and a high-pass filter on the built-in mic, and exposes the result as voiceio_source [L1-C33]. voiceio_source is the configured default source [L1-C34]. Whether macOS and Windows capture is processed is not established here [NFD]. No claim in this pack measures WebRTC processing on ASR [NFD].

Enhancement helps weaker models more. Denoising tended to help wav2vec2 under noise but was neutral to slightly adverse for faster-whisper [W8-C11]. Its benefit was mainly for wav2vec2 at low SNR (contested) [W8-C13]. With FRCRN on VoiceBank+DEMAND, Whisper did best under weak correction (6.44 to 5.57 WER at alpha 0.25) and went back to 6.46 at full correction. wav2vec2 improved from 17.13 to 10.20 (contested) [W8-C14]. For faster-whisper, DeepFilterNet and VAD gave no consistent WER gain and may add runtime [W8-C12].

Large models are robust without help. Fast-Conformer, Conformer-Transducer and Whisper-Large-v3 stay below 25% WER down to 10 dB SNR. They reach about 30–35% at 0 dB, with a sharp cliff only below −10 dB [W8-C15]. In extreme noise, Conformer models fail by producing empty or near-empty output [W8-C16].

### 8.2 Level, AGC, clipping, device and codec

dictatr already raises each decode window's level so its loudest speech sits near −3 dBFS, with at most 30 dB of gain and loud audio left alone [L1-C53]. On the 24 read dictations [L1-C01], which are read FLEURS sentences [L1-C44] and so likely not the user's own vocabulary (inferred), normalization cut plain WER (wer_normalized.py) from 9.21% to 5.65%, a +3.55-point difference with a 95% interval of +1.14 to +6.88 [L1-C09]. Clipping cannot be fully restored, so avoiding it at capture is better than repairing it [W8-C18]. Restoration gave over 4% relative WER reduction on utterances with more than 0.5% clipped samples [W8-C17]. In a forum thread about a different model (granite-speech), one user found that quiet far-field audio (about ±0.05 amplitude) gave poor ASR, and peak normalisation seemed to fix it [W8-C19].

The ASR engine mattered much more than the recording device, though device choice had a statistically detectable effect on WER [W8-C26]. A professional desktop microphone consistently gave the lowest WER in that study [W8-C27]. One laptop-microphone encounter reached 56% WER across all engines [W8-C28]. Handy's README warns that a Bluetooth headset mic on macOS may reduce playback quality or volume while recording, because Bluetooth switches to bidirectional audio. The warning is about playback, not recognition accuracy [W13-C01]. One guide author found that Silero VAD in Handy discarded most speech from a DJI Mic 3 Bluetooth input, and that disabling VAD restored it. This is a single anecdote [W13-C06].

### 8.3 Pre-roll, tail and pauses

dictatr already keeps the last 0.4 s of pre-trigger audio when a session starts from a key or click [L1-C45]. TypeWhisper measured about 130 ms from recording request to first audio buffer, and lost the first word when speech started earlier [W13-C20]. Without pre-roll, word overlap was 67–92% for onsets up to +100 ms. With a 500 ms ring-buffer pre-roll, kept only on non-Bluetooth inputs, it was 100% at every offset [W13-C19, W13-C21]. In Hex's replay, a warm 450 ms pre-roll kept the first word even when speech began 300 ms before the key press. Cold capture lost initial syllables when speech came 150–300 ms before the mic was ready [W13-C10]. Keeping the recorder primed removed about 500 ms of latency for later recordings [W13-C08]. None of this pre-roll evidence was measured in dictatr's own capture path [NFD].

End-of-dictation loss is also measured. Before Hex added a release tail, Unified English kept the final word on 10/10 clips for release at 0 to +200 ms. That fell to 9/10 at −50 ms, 7/10 at −100 ms, 4/10 at −150 ms and 2/10 at −200 ms [W13-C11]. A tail of X ms can therefore only rescue releases made up to X ms early (inferred) [W13-C11]. Hex's coordinator blocks on its 200 ms tail, so text follows the release by up to 200 ms (300 ms if the stream stalls) [W13-C12]. Hex feeds 400 ms of silence when finishing a stream [W13-C13], and it pads clips under 1.5 s for its runtime [W13-C09]. Hex's live stream dropped words resuming after 6 s and 13 s pauses. Because a stream that already has text is never retranscribed, the loss reached the pasted text (contested) [W13-C16]. Its PauseCap fix feeds the stream only the first 2.5 s and last 0.3 s of each pause [W13-C17]. One contributor's replays went from 18/36 to 0/36 lost words, but this was not re-measured on a real model [W13-C18].

VAD padding matters at the edges. Silero pads chunks by 30 ms by default [W17-C20] and waits 100 ms of silence before ending a chunk [W17-C30]. One project clipped soft first words with 0.1 s padding and moved to 0.2 s (secondary) [W17-C21]. That change moved WER by −0.11 to +0.07 points, and 0.3–0.5 s padding cost AMI accuracy (secondary, contested) [W17-C28]. Stripping silences with VAD had no accuracy effect in AssemblyAI's ablation [W17-C27]. VAD choice had minor WER influence in another study [W8-C25].

### 8.4 Segmentation and merging windows

dictatr already re-decodes overlapping audio: each pause re-decodes the unfinished part together with a few seconds of what came before [L1-C51]. Its production stream logged decoded/audio=2.89 [L1-C35], so it already stitches (inferred).

NeMo uses buffered inference for audio longer than 20–30 s, with 5–10 s chunks plus context [W8-C21, W8-C22]. Its default merge is "middle" for RNN-T and "tdt" for TDT [W17-C01, W8-C23]. Unified is RNN-T, so "middle" is the NeMo default that applies (inferred) [L1-C26, W17-C01]. NeMo's tutorial says middle-token merging often makes fewer mistakes than LCS, but it needs future context, which may add a small amount of latency [W17-C04]. LCS merge has to cope with different subword splits [W17-C03]. It needed a leftmost-LCS fix to avoid over-large merges and deletions [W17-C23], and overall its WER is slightly above baseline (contested) [W17-C22].

Chiu et al. align overlapping windows with an edit-distance program, prefer words further from the boundary, and double compute [W17-C05, W17-C06, W17-C07]. For RNN-T, word position is taken as the emission time step [W17-C15]. 50% overlap is best ignoring compute; less overlap is faster [W17-C08]. AssemblyAI observed that its own RNN-T models do poorly near utterance edges [W17-C10]. Fixed cuts can split a word unrecoverably [W17-C11]. WhisperX cuts long segments at minimum voice activity [W17-C12]. Silero splits at a silence over 100 ms when one exists, and otherwise cuts just before the maximum duration [W17-C13]. Cutting at such points should reduce mid-word cuts, but neither source measures this (inferred) [W17-C12, W17-C13]. Batched sliding windows without VAD significantly degraded Whisper's WER (contested) [W17-C24]. Resetting decoder state and re-priming it with recent tokens reduced boundary errors in one chunked model [W17-C14, W17-C26].

sherpa-onnx offline results can carry per-token timestamps and durations, but they may be NULL [W17-C16, W17-C17, L1-C20]. Qwen3-ASR via sherpa-onnx returns none [L1-C10]. TDT models may give inaccurate word timestamps (contested) [W17-C18].

### 8.5 What this means for dictatr

The ≤ 100 ms added-p90 and ≤ ~300 MB per-component limits come from the brief.

| Action | Cost / risk | Evaluation | Claims |
|---|---|---|---|
| On Linux, A/B capture from voiceio_source (WebRTC AGC/NS/transient suppression) against the raw built-in mic; default to raw if it does not win. Check per OS whether capture is raw or processed (our recommendation) | Free; risk of worse WER in real noise. The evidence is on other enhancers, not WebRTC [NFD], and the 40/40 result is contested | Record the same dictations through both paths at once; score with asrlab + wer_normalized.py (paired bootstrap already computed [L1-C43]) | L1-C33, L1-C34, W8-C05 (contested), W8-C06, W8-C07, W8-C08, W8-C11 |
| Do not add a neural denoiser; if one is tried, mix back raw signal (our recommendation) | May add runtime; artifact risk. The ~20% gain is on CHiME-3 real recordings; for Whisper only weak correction helped (contested) | Sweep the mix ratio in asrlab on noisy clips | W8-C02, W8-C04, W8-C14 (contested), W8-C12 |
| Keep the existing window levelling; log peak level and clipped-sample fraction per dictation before and after levelling, and check that levelling limits rather than clips (our recommendation) | Negligible | evaldaemon per-dictation fields vs WER | L1-C09, W8-C17, W8-C18 |
| Tune the existing 0.4 s pre-roll toward 450–500 ms (our recommendation) | Slightly larger buffer; mic stays open (inferred). TypeWhisper kept pre-roll on non-Bluetooth inputs only | Replay with speech onset −300 to +100 ms; check first-word recall | L1-C45, W13-C10, W13-C19, W13-C21 |
| Release tail of at most ~100 ms, or one kept only while speech is still active at release. A fixed 200 ms blocking tail breaks the 100 ms p90 bar (our recommendation) | Up to the tail length added on release, plus decode cost of finalize silence padding (unmeasured) | Last-word recall at release offsets −200…0 ms and added p90 release-to-text in evaldaemon, including finalize padding | W13-C11, W13-C12, W13-C13 |
| Only if dictatr's final text comes from a continuously fed stream that is not retranscribed: cap pauses fed to it (our recommendation) | Low. Hex's word loss is contested; the fix was measured only on contributor replays, not a real model | First replay 6–14 s pauses through dictatr's own path to confirm the failure exists; then count lost words | W13-C16 (contested), W13-C17, W13-C18 |
| Compare dictatr's current window merge against a token-time merge that prefers words away from boundaries (our recommendation) | dictatr's stream run already logged decoded/audio=2.89; extra overlap would add compute (inferred) and must stay within the run brief's 100 ms p90 bar | asrlab on long clips; count boundary insertions and deletions; check p90 | L1-C35, L1-C48, L1-C51, W17-C05, W17-C06, W17-C07, W17-C15 |
| Log input device and compare WER by device class (our recommendation) | Low | Device field in evaldaemon logs | W8-C26, W13-C06 |

### 8.6 Open questions / [NFD]

- No measurement of the PipeWire WebRTC suppressor or AGC (voiceio_source) on Parakeet Unified [NFD].
- Whether macOS and Windows capture paths apply OS processing [NFD].
- No dictatr numbers for first- and last-word loss with the current 0.4 s pre-roll; Hex's numbers come from its own capture stack.
- Hex's tail data is for Unified English on macOS; Linux PipeWire start-up latency is unmeasured [NFD].
- Whether Unified's sherpa-onnx token timestamps are accurate enough for dedupe at window seams is unmeasured [NFD].
- No evidence on how AGC pumping or WebRTC AGC level targets affect transducer WER [NFD].
- Measure from evaldaemon logs how many dictations span more than one window, and how dictatr's current merge errs at seams.
- The 24 benchmark dictations [L1-C01] are read FLEURS sentences [L1-C44], so capture effects on the user's own speech and vocabulary are unmeasured (inferred).

## 9. Speed and memory with the same model: CPU settings, quantization and other hardware

### 9.1 What dictatr runs today

dictatr ships Parakeet Unified as four files: int8 encoder, decoder and joiner, plus tokens.txt [L1-C18]. The export is an RNN-T model with 1025 joiner outputs and no duration outputs, so it is not TDT [L1-C26]. NVIDIA describes it as a 24-layer FastConformer encoder with an RNNT decoder [W9-C23]. The offline recognizer decodes greedily [L1-C11]; while the user speaks, each pause re-decodes the unfinished part of the transcript together with a few seconds of what came before [L1-C51], and the stream benchmark logged decoded/audio=2.89 [L1-C35]. In dictatr's production-stream benchmark on the 24 dictations, the recognizer used 0.519 CPU-s per audio-s and decoded 2.89 s of audio per second of input [L1-C35]. Those 24 dictations are read FLEURS sentences [L1-C44, L1-C01], so they overlap FLEURS and do not reflect the user's own vocabulary (inferred). In dictatr's own runs, modified beam search scored 12.06% WER against 10.28% for greedy with the same window options [L1-C07]. So, on that test, beam search cost accuracy; its time cost on dictatr was not measured here [L1-C07].

dictatr has already measured a GGUF Q8_0 export of Parakeet Unified [L1-C54] run by transcribe.cpp on this machine's Radeon 780M (Ryzen 7 8845H, Mesa RADV Vulkan) [L1-C39, L1-C52]. Production-stream release-to-text fell from p50 0.33 s / p90 0.51 s to 0.15 s / 0.20 s [L1-C36]. CPU fell from 0.51 to 0.09 CPU-s per audio-s [L1-C37]. Total memory was 1.3–1.6 GB against 1.8–2.7 GB on sherpa-onnx [L1-C38]. With levelled input, WER tied: 4.37% on sherpa-onnx int8 against 4.18% on transcribe.cpp Q8_0, scored with "whisper" normalization [L1-C39, L1-C50]. On the same file, Hex's buffered stream scored 7.16% against 4.18%, with 73 deletions against 14 [L1-C40], and it held 1.4 cores for the whole dictation [L1-C41].

### 9.2 ONNX Runtime threads, spinning and memory

Thread-pool spinning is on by default. Idle threads spin while they wait for work, which buys speed at the cost of CPU cycles and power [W9-C02]. Exponential spin backoff lowers that cost, particularly on hybrid and mobile CPUs [W9-C03]. Parallel execution mode can hurt models that have few branches [W9-C04].

The stock sherpa-onnx NeMo transducer loader gives the encoder, decoder and joiner sessions the same thread count, and their waiting pools can compete for the same cores [W9-C25]. In an experimental tuning repo on one Linux host, with all three pools at seven threads (21 threads in total), 5 s of audio took 662.35 ms with spinning and 107.17 ms without [W9-C26]. That project's chosen setup is official sherpa-onnx 1.13.8 with seven threads and spinning off, on an Intel i9-13900KF host [W9-C28]; whether that is the same host as the 662→107 ms test is not stated [NFD]. With 4 threads on a non-hybrid Zen 4 the gain may be much smaller, since spin costs matter most on hybrid CPUs and spinning normally trades CPU for speed (inferred) [W9-C02, W9-C03]. Another user reports that the Parakeet TDT v3 int8 backends keep all CPU threads busy after a transcript, and that one thread roughly doubles STT time (secondary) [W9-C30]. On a Cortex A76, sherpa-onnx reports RTF 0.220, 0.142, 0.118 and 0.088 at 1–4 threads for parakeet-tdt-0.6b-v2-int8 [W9-C29]. With explicit intra-op thread counts, ONNX Runtime sets no thread affinity [W9-C01].

sherpa-onnx exposes advanced session options through a `cpu:<config-file>` provider string [W9-C39]. That file accepts GraphOptimizationLevel, LogSeverityLevel, ProfilingFilePrefix, SessionConfig.* entries and provider options [W9-C05]. Per-session encoder/decoder/joiner thread counts are not among those keys; the repo above exposed them with a patch [W9-C25].

Memory: with default options, the second offline decode in sherpa-onnx 1.13.8 doubled retained memory and the third reused it; this is retention, not a leak [W9-C35]. Disabling the memory pattern removed the doubling with no measurable slowdown. Disabling the CPU arena returned memory to the OS but cost about 23% more time per decode [W9-C34]. The test used the prebuilt Linux x64 libraries with onnxruntime 1.28.2 [W9-C40]. The effect was much smaller with a smaller SenseVoice model, suggesting it scales with the encoder's working set [W9-C36]; dictatr's short windows may show less (inferred). One reporter found the arena made little difference for a model loaded once and used continuously (contested) [W9-C37]. Another says that with infrequent inference the arena and pattern buffer keep about 200 MB alive between requests (contested) [W9-C38]. Dictation sits between those two cases (inferred) [W9-C37, W9-C38].

Load time: ONNX Runtime can save the graph-optimized model to disk and load it later with optimizations off, which shortens startup [W9-C31]. Models saved with layout optimizations are tied to the CPU features of the machine that saved them [W9-C32]. The TDT v2 int8 encoder is 622 MB [W9-C33]; dictatr's Unified encoder size should be read from its install.

### 9.3 Int8 kernels and Zen 4

On AVX2 and AVX512 machines, ONNX Runtime's U8S8 path uses VPMADDUBSW and can saturate [W9-C06]. This does not occur on CPUs with VNNI or on Arm [W9-C07]. reduce-range (7-bit weights) mitigates it and is not needed with VNNI [W11-C09]. S8S8 in QOperator format is slow on x86-64 [W9-C08]. Quantize/dequantize overhead can make int8 slower on old devices [W9-C10]. Several ONNX Runtime issues report int8 slower than fp32 on CPU (secondary) [W9-C13]. In one int8 kernel (rnnoise-rs), the AVX-512 VNNI path was slower than AVX2 on Zen 4 (contested) [W9-C11]. The stated reason: Zen 4 double-pumps 512-bit µops, and VNNI needs an extra bias step, so the MAC rate per cycle matches AVX2 with more work [W9-C12]. Whether ONNX Runtime's kernels behave the same way is not shown [NFD].

### 9.4 Overlapping windows: the re-decode cost

Buffered streaming with large overlapping context narrows the streaming–offline gap but adds a lot of redundant computation [W9-C15]. NVIDIA's Parakeet Unified pipeline supports only buffered streaming, recomputing left context for each chunk [W9-C20]. Its default left context is 5.6 s, the training value, and NVIDIA suggests tuning it for accuracy versus speed [W9-C21]. NVIDIA reports Unified beats its earlier transducers in streaming down to 240 ms latency and degrades at 160 ms for lack of right context [W9-C22]; this concerns streaming chunk latency, not dictatr's offline windows. A sherpa-onnx PR changes left-context handling to fix buffered streaming for this model (secondary) [W9-C24]. Cache-aware models avoid overlap, are much faster than buffered ones, and the gap grows with bigger buffers or smaller chunks [W9-C16, W9-C17]. In NVIDIA's experiments, buffered RNNT was not robust to buffer and chunk settings [W9-C18]. For the cache-aware model, offline and streaming accuracy match because training and evaluation use the same limited contexts [W9-C19]. dictatr's own path is different (inferred): its offline recognizer decodes greedily [L1-C11], each pause re-decodes the unfinished part with a few seconds of what came before [L1-C51], and the stream run logged decoded/audio=2.89 [L1-C35]. Its reachable lever is therefore its own window length and overlap, the counterpart of NeMo's left context (inferred) [W9-C21, L1-C07].

### 9.5 Quantization recipes and their accuracy cost

| Recipe | Model / data | Result | cids |
|---|---|---|---|
| Dynamic int8, QUInt8 encoder, dynamic activations (sherpa upstream) | TDT v3, 72 FLEURS clips | 18.26% vs 8.28% fp32 WER | W11-C01 |
| Per-channel int8 | same | 20.23% (contested) | W11-C02 |
| Per-channel int8, MatMul only, Conv fp32 | TDT v3, author's test | 7.0% at 5.3x RT vs per-tensor 23.2% at 5.8x, fp32 6.5% at 2.6x (contested) | W11-C03, W11-C04 |
| Per-channel MatMul-only re-quant | TDT v3, WordFlow | 11.1%, no truncations, 881 MB encoder, 1.45 GB memory, faster than shipped int8 | W11-C06 |
| Weight-only int4 (MatMulNBits, block 32) | TDT v3 | 8.72%, 680 MB vs 652 MB int8 encoder, 421 vs 261 ms/clip | W11-C13 |
| Weight-only int4 | v2 / Unified, 94 clips | 4.95→5.05%, 5.45→5.75%, within noise, slower | W11-C14 |
| fp16 on CPU | TDT v3, WordFlow | matches fp32 at 10.3%, 3x slower | W11-C18 |

The v3 int8 loss comes from the encoder, not the decoder [W11-C05]. The v3 int8 export drops whole sentences, especially quiet speech [W11-C26], and +2 dB brought one back [W11-C27]. In the same WordFlow comparison, v2 int8 scored 11.0% with no truncations, so the sentence drops may be specific to the v3 export (inferred) [W11-C05]. Unified int8 scored 5.45% on Vesper's 94 clips, and int4 weight-only gave no gain over it [W11-C14]. A third party says the upstream files use per-tensor uint8 activations and puts the int8 cost at about 1.1 WER points (secondary) (contested) [W9-C14]. dictatr's own fp32 control (TDT v2) peaked at 3.39 GB RSS against 2.07 GB for int8 [L1-C42]. CPU fp16 MatMul is gated on hardware support and falls back to fp32 otherwise [W11-C17]. ONNX Runtime recommends dynamic quantization for transformer-type models [W11-C07]; on Whisper-small, static was slower and less accurate [W11-C10]. Per-channel generally needs reduce-range on AVX2/AVX512 [W11-C08]. Across nearly all configurations tested, quantized Whisper lost more on LibriSpeech test-other than test-clean [W11-C28]. In a Conformer study, int8 matched fp32 while int4 PTQ roughly doubled to tripled WER [W11-C11, W11-C16].

### 9.6 Greedy decoder settings

sherpa-onnx's NeMo greedy decoder hard-codes max_tokens_per_frame = 5 [W11-C19]. Blank penalty is subtracted from the blank logit [W11-C20], and Go exposes it [L1-C15]. In one project's sweep (Korean meetings, CER, model not identified), 0.5 cut deletions 89→47 and 43→23, with CER 20.7→19.8% and 5.6→5.7% [W11-C23]; 1.0 raised CER to 20.9% and 6.5% as insertions rose 14→49 and 29→56 [W11-C24]. The TDT runaway-token bug (3032–3068 duration-0 tokens on near-silent clips) concerns TDT [W11-C22], which Unified is not [L1-C26].

### 9.7 Other hardware: claims and counter-evidence

| Option | For | Against | cids |
|---|---|---|---|
| Vulkan on the 780M (transcribe.cpp, dictatr's own benchmark) | GGUF Q8_0 export of Parakeet Unified: p90 release-to-text 0.51→0.20 s; 0.51→0.09 CPU-s/audio-s; 1.3–1.6 vs 1.8–2.7 GB total memory; WER tie when levelled (4.37% vs 4.18%) | Other-OS GPUs unmeasured [NFD] | L1-C36, L1-C37, L1-C38, L1-C39, L1-C52, L1-C54 |
| Vulkan / ggml elsewhere (parakeet.cpp, sayso) | Distilled Parakeet-derived model on NVIDIA: ~200 MB, 392 ms for 58 s; separately, whisper.cpp 3–4x RTF on a Radeon 680M | NVIDIA-only test; 14 s first-start shader compile; parakeet.cpp CPU path 12 s vs sherpa 1.7 s; 17 of 72 transcripts differ | W10-C02, W10-C03, W10-C01, W10-C05, W10-C28, W10-C04 |
| Ryzen AI NPU | Whisper Base RTF 0.35 vs 0.7 on a Ryzen AI 9 HX 370 (Strix, not the 8845H) (contested); 2.08x at 0.25 core (contested); lower power | Linux starts at Strix Point; compile can take minutes; static shapes preferred; int8 drift 21/27 identical; silent CPU fallback; DPU timeouts | W10-C11, W10-C12, W10-C15, W10-C17, W10-C10, W10-C09, W10-C13, W10-C30, W10-C16, W10-C31 |
| ROCm on 780M | — | no gfx1103 MIOpen DBs; overrides hang; gfx1103 absent from MIGraphX targets (secondary); ROCm EP removed (hearsay) | W10-C18, W10-C19, W10-C20, W10-C21 |
| CoreML (macOS) | — | parakeet-rs: slower than CPU for dynamic-shape Parakeet; FireRedASR on M2: RTF 0.457 vs 0.372 CPU | W10-C22, W10-C26 |
| DirectML (Windows) | — | sustained engineering only; one Run at a time; speaker diarization on Intel Iris Xe: RTF 10+ vs 0.2 CPU | W10-C23, W10-C24, W10-C27 |

### 9.8 What this means for dictatr

1. Turn thread-pool spinning off through a `SessionConfig.*` entry in the `cpu:` config file; confirm the key name against ORT 1.28.2 (our recommendation) [W9-C05, W9-C39, W9-C28]. Per-session encoder/decoder/joiner thread counts need a patched loader [W9-C25]; try them only if spinning-off leaves contention. Expect less than the third-party 6x, which was measured with 21 threads in total [W9-C26] (inferred). Measure p50/p90 decode latency and idle CPU on the evaldaemon stream; transcripts must be identical in asrlab (our recommendation).
2. Disable the memory pattern; keep the arena unless idle RSS matters more than ~23% decode time (our recommendation) [W9-C34, W9-C38 (contested)]. The effect appears to scale with the encoder's working set [W9-C36], so dictatr's short windows may gain less (inferred). Log RSS after 1, 2, 3 decodes.
3. Sweep dictatr's own window length and overlap (the counterpart of NeMo's left context [W9-C21]) and plot WER vs CPU-s per audio-s against today's 2.89 s decoded per audio-s and 0.519 CPU-s per audio-s (our recommendation) [L1-C35, L1-C51, W9-C15]. Buffered RNNT accuracy was not robust to buffer and chunk settings in NVIDIA's experiments [W9-C18], so score with wer_normalized.py and its existing paired bootstrap [L1-C43]. Check that release-to-text p90 stays within the 100 ms added-latency bar [L1-C48].
4. Only if dictatr's data shows truncations or empty outputs, build a per-channel MatMul-only int8 encoder and compare it with the shipped int8 (our recommendation) [W11-C05, W11-C06, W11-C04 (contested)]. Risk: Unified int8 already scored 5.45% on Vesper's 94 clips and int4 gave no gain [W11-C14]; v2 int8 showed no truncations [W11-C05]. Cost: for v3 the recipe's encoder was 881 MB and the process used 1.45 GB of memory [W11-C06], which may break the ~300 MB added-memory bar [L1-C48]. An fp32 control should serve as a diagnostic only (our recommendation): it cost +1.32 GB RSS on the v2 control [L1-C42]. Evaluate RSS and WER in asrlab with wer_normalized.py and bootstrap intervals [L1-C43].
5. Sweep blank penalty 0–0.75 in steps of 0.25 and count deletions vs insertions (our recommendation) [W11-C23, L1-C15]; 1.0 is dropped because it raised CER and insertions in the only sweep [W11-C24]. Ship only if the paired gate passes.
6. Measure cold model-load time in evaldaemon first (our recommendation); if material, test ORT offline optimization [W9-C31]. The documented `cpu:` keys do not list an optimized-model output path [W9-C05], so this likely needs a code path in sherpa-onnx (inferred). Cost: a second ~600 MB+ file per machine [W9-C33], keyed on CPU features (our recommendation) [W9-C31, W9-C32].
7. On Linux, evaluate the already-measured Vulkan path (transcribe.cpp) as an optional decoder: it cut p90 release-to-text 0.51→0.20 s and CPU 0.51→0.09 CPU-s/audio-s with a WER tie [L1-C36, L1-C37, L1-C39] (our recommendation). It replaces the CPU engine, and total memory was 1.3–1.6 GB against 1.8–2.7 GB for sherpa-onnx [L1-C38], so it lowers total memory and adds none (inferred). Avoid ROCm on the 780M [W10-C19]; deprioritize CoreML (macOS) and DirectML (Windows) given the evidence above [W10-C22, W10-C27]; treat the NPU as a later experiment, since Linux NPU support starts at Strix Point [W10-C10] (our recommendation). Do not adopt Hex-style buffered streaming: it lost accuracy and held 1.4 cores [L1-C40, L1-C41].

### 9.9 Open questions / [NFD]

- No measurement of Parakeet Unified fp32 vs int8 WER on dictatr's data.
- No evidence that ONNX Runtime's int8 kernels hit the Zen 4 VNNI slowdown.
- Window-length/overlap sweep numbers for dictatr's Unified path on CPU: none.
- Blank-penalty evidence is CER on Korean meetings, not English dictation.
- Vulkan on macOS/Windows GPUs: unmeasured.
- Phoenix/Hawk Point NPU on Linux: only an unofficial Whisper encoder port.

## 10. Making the same model better: adaptation and personalization

The model must keep its size and speed. That rules out larger models but not changes to the weights. This section covers updating a few parameters with small data, adapting from text or TTS, learning from user corrections, and getting the result through the sherpa-onnx export. None of the evidence below was measured on Parakeet Unified, which is RNN-T. The closest evidence is on the Parakeet TDT siblings or on older transducers.

### 10.1 Small-data adaptation and forgetting

Small updates can match full fine-tuning. Residual adapters in the encoder layers matched full fine-tuning on atypical and accented speech while updating under 0.5% of parameters [W12-C08]. In personalization for ALS and accented speech, personalized models cut WER by 62% and 35% relative [W12-C09]. In that work, fine-tuning a subset of layers often beat fine-tuning the whole model (contested) [W12-C10].

Small data overfits fast. In Majumdar et al., the UK and Ireland dialect groups had 28 minutes to 7.5 hours of audio each. The authors note that this little data lets any adaptation overfit quickly and damage accuracy on the original domain [W12-C03]. Unconstrained adaptation gave the best new-domain results but raised original-domain WER significantly [W12-C04]. Keeping adapters to about 0.25–0.5% of the original parameter count slowed adaptation enough to protect the original domain [W12-C02]. With those constraints, they got strong target-domain results with limited original-domain loss [W12-C01].

Where the adapter sits matters. Encoder adapters adapt acoustics. Decoder (prediction network) adapters adapt vocabulary. Joint adapters adapt both [W12-C05]. Decoder adapters helped little on dialect transfer; the authors offer the acoustic nature of that shift as a reasonable explanation, not a proven cause [W12-C06]. Very short utterances are hard. Models trained on 15–20 s segments lack context on single words of 1 s or less [W12-C07]. One report says updating only the encoder prevented catastrophic forgetting when adapting from LibriSpeech to AMI (secondary, contested) [W12-C40]. Another says on-device encoder fine-tuning helped speech-impaired users with about 1.5 h of data per user (secondary) [W12-C39].

Parakeet-TDT evidence on freezing measures a different thing. On dysarthric speech, freezing the TDT decoder and joint network lowered target-domain accuracy on Test1 compared with freezing nothing (contested) [W12-C12]. The encoder-only report above concerns forgetting on the original domain (secondary, contested) [W12-C40], so the two results need not contradict each other (inferred). That TDT system reached 5.97 WER on Test1 with beam width 40 and temperature 1.2 [W12-C11]. Fine-tuning only on audio with repetitions lowered Dev accuracy [W12-C13]. NVIDIA's v3 report says weight-scheduled fine-tuning beat fine-tuning on high-quality data alone by 1.5% absolute WER on CoVoST2, and credits less forgetting (secondary) [W12-C41].

### 10.2 Text-only and TTS-based adaptation

Text-only adaptation works on transducers. In a TTS-based system, text-only fine-tuning brought a NeMo Conformer-L transducer, pretrained on 24K hours that excluded the SLURP target domain, to 15.0% WER on that target, a 36.2% relative gain [W12-C15, W12-C16]. On WSJ eval-92 it gave 47% relative improvement from text alone [W12-C17]. It still trailed adaptation on real audio-text pairs, but the authors call the gap small [W12-C18].

Text mostly reaches the model's language side. In a transducer, decoder (prediction network) adapters adapt vocabulary [W12-C05], and they mainly affect the transducer's internal language modeling [W12-C06]. That is why text-only routes suit new words and phrasing rather than new voices or rooms (inferred) [W12-C05, W12-C06].

Internal LM adaptation (ILMA) is a second text-only route. On 30K-hour transformer transducers it cut WER by up to 34.9% relative [W12-C26]. It works best when only the joint network's last linear layer is updated, and it adds no run-time cost [W12-C27]. It needs a model trained with an internal-LM loss as well as the usual loss (contested) [W12-C28]. Whether Parakeet Unified was trained that way is [NFD].

### 10.3 Pitfalls of synthetic audio

Synthetic audio alone is weak. An ASR model trained on TTS-synthesized LibriSpeech text (training from synthetic speech, not fine-tuning) gave 45.5% WER on test-other, against 6.3% with real audio [W12-C19]. BatchNorm layers cause extra trouble when fine-tuning on synthetic audio, because their stored statistics do not match it [W12-C20].

### 10.4 Personalization from corrections and names

Names start out very poor on a purpose-built set. On the named-entity personalization dataset, baseline proper-name recall was 2.4% [W12-C30]. Data synthesis with no user speech raised recall to 48.6%. With user speech, correcting only the names gave 64.4%. Correcting all errors gave 73.5% [W12-C29].

Continuous personalization needs gates. Google fine-tunes while the device is idle and charging. A validation split decides whether to accept the new model [W12-C31]. Their simulations tuned only the joint layers, about 3.4M parameters [W12-C32]. If every model was accepted, 16.3% of 110 speaker models got worse after supervised learning, and all got worse after semi-supervised learning [W12-C36]. After about 11 minutes of data, more rounds raised WER sharply unless acceptance criteria rejected bad models [W12-C35]. Without gates, forgetting on voice search grew with longer training. Gates based on loss, WER and a regression eval suppressed it substantially [W12-C37].

Memorization is a real risk. ASR models were shown to memorize sped-up training examples [W12-C38]. Per-example gradient clipping reduced memorization of examples repeated up to 16 times [W12-C42].

### 10.5 Deployment through sherpa-onnx and int8

Adapters can sit in the graph as small residual blocks. A NeMo adapter is LayerNorm, a linear down-projection, Swish and a linear up-projection [W12-C21]. It is added to its input by residual addition [W12-C22]. That adds compute per layer (inferred) [W12-C21, W12-C22]. Whether a merged adapter would keep speed identical is [NFD]. ILMA updates only the joint network's last linear layer and adds no run-time cost [W12-C27]; by extension, updating existing joint or encoder weights should leave the graph's shape unchanged (inferred). TTS-based text-only adaptation runs only the standard speech front-end at inference [W12-C25], so it adds no inference parts (inferred) [W12-C25].

The only export script in the evidence is for the TDT sibling: sherpa-onnx's Parakeet-TDT v3 script loads a local `.nemo` checkpoint if one is present [W12-C23]. When quantizing, it uses QUInt8 for the encoder and QInt8 for the decoder and joiner [W12-C24]. The installed model is an RNN-T Unified export, not TDT [L1-C26]; whether its export uses the same script and handles an RNN-T joiner is [NFD]. Any re-export should follow §9's quantization findings (our recommendation). The risk is quantization erasing the gain. With weights re-quantized between training rounds, personalization gave no gain. The average relative weight change was 0.2%, against 5.6% and 30.9%→25.2% WER without re-quantization [W12-C34, W12-C33]. Keeping the full model in fp32 is not an escape: an fp32 control cost +1.32 GB RSS over int8 (3.39 vs 2.07 GB, TDT v2) [L1-C42], far over the run brief's ~300 MB added-memory bar [L1-C48], so we treat fp32 as a diagnostic only (our recommendation).

### 10.6 What this means for dictatr

| Action (our recommendation) | Cost / risk | Evaluate | Claims |
|---|---|---|---|
| Fine-tune the joint layers first (shape-preserving; the continuous-personalization simulations tuned only the joint layers, ~3.4M params). Use encoder adapters ≤0.5% of params only if they can be merged or pass the brief's 100 ms added-p90 bar. Do not do unconstrained full fine-tuning. Train on the user's own corrected dictations: the 24-dictation benchmark (2,152 reference words) is read FLEURS sentences, so it likely does not reflect the user's own vocabulary (inferred). | GPU training offline. Degradation was seen after ~11 min of data without acceptance gates; dialect data that overfit ranged 28 min–7.5 h. | asrlab: WER through wer_normalized.py (state which mode; "whisper" mode uses Whisper's English normalizer) on the user set **and** on a fixed general regression set; its paired bootstrap already gives the interval. | W12-C02, W12-C03, W12-C04, W12-C08, W12-C27, W12-C32, W12-C35, L1-C01, L1-C43, L1-C44, L1-C48, L1-C49 |
| A/B freeze vs unfreeze of the decoder/joint, scoring both the user set and the regression set (contested evidence: freezing hurt target accuracy on TDT; encoder-only updates limited forgetting (secondary)). | Extra training runs. | Same two-set WER. | W12-C12, W12-C40 (secondary) |
| Run text-only adaptation for vocabulary (TTS fine-tuning) from the user's documents. Freeze or recalibrate BatchNorm. | Needs a TTS pipeline offline. Synthetic audio alone performs poorly. | WER plus rare-word recall on held-out real audio. | W12-C15, W12-C16, W12-C18, W12-C19, W12-C20, W12-C25 |
| Add name personalization: synthesize data for contact names, then fold in corrected real utterances. | Privacy of names and audio. | Name recall on held-out dictations. | W12-C29, W12-C30 |
| Gate every update in evaldaemon: accept a model only if loss, user-set WER and regression WER do not get worse. Keep the previous model to fall back to. | Low. Needs a stored validation split. | Acceptance log; count of rejected models. | W12-C31, W12-C35, W12-C36, W12-C37 |
| Measure WER after the int8 export, not on float weights. Train in float and quantize once. fp32 runtime is not shippable (+1.32 GB RSS vs the brief's ~300 MB bar) (our recommendation). | Gains may vanish at int8; Unified export script [NFD]. | Compare float vs exported int8 WER in asrlab. | W12-C24, W12-C33, W12-C34, L1-C26, L1-C42, L1-C48 |
| Prefer changes that keep the graph's shape (inferred), such as joint or encoder weight updates. Benchmark any added adapter against the brief's 100 ms added-p90 bar. | Adapters add per-layer ops. | evaldaemon latency p90. | W12-C21, W12-C22, W12-C27, L1-C48 |
| Clip per-example gradients, and do not repeat user clips many times (clipping held up to 16 repetitions). | Training-time cost of clipping not measured [NFD]. | Memorization test on sped-up clips. | W12-C38, W12-C42 |

### 10.7 Open questions / [NFD]

- No result measures adaptation on Parakeet Unified (RNN-T) itself, or on English dictation.
- [NFD] whether Parakeet Unified was trained with an internal-LM loss, which ILMA needs (W12-C28).
- [NFD] whether adapters can be merged into base weights before ONNX export with no speed cost.
- [NFD] how much of a float-model gain survives sherpa-onnx QUInt8/QInt8 export. Only the re-quantization-between-rounds result exists (W12-C34).
- [NFD] the minimum user data for a net gain on dictation. The evidence spans about 11 min to 7.5 h, on other tasks.
- How the internal LM cleans up repetitions in Parakeet-TDT remains unresolved (W12-C14 is only partially supported, so it is not used above).

## 11. What dictation products do, learning from corrections, and measuring changes

### 11.1 Custom words and replacements

A Handy setup guide (blog) says Handy's fuzzy Custom Words match similar spellings and sounds, so similar ordinary words can become names [W13-C04] (contested). A contributor reports they never reliably fixed names the model kept mishearing, and a lower threshold that caught one term broke other words [W13-C02] (contested). In the guide author's checks (blog), setting the Word Correction Threshold to 0.06 instead of 0.18 stopped unwanted substitutions in ordinary sentences while preserving useful corrections, but the conservative setting also left more mistakes unchanged [W13-C05].

The proposed fix is exact, case-insensitive, whole-word replacements, run after fuzzy matching and before filler filtering [W13-C03]. Wispr Flow's replacements are also literal; the longer phrase wins on overlap [W13-C27, W16-C04].

Rule order causes bugs in other products. TypeWhisper applied corrections alphabetically, so a shorter prefix entry blocked a longer one [W13-C25]. It also ran corrections after LLM post-processing, which rewrote misrecognitions beyond exact match [W13-C22]. One user reports this missed 3 of about 40 dictations that should have been corrected (single report) [W13-C23]. The LLM also pushed real names toward common words [W13-C24].

dictatr already avoids both bugs. Its cleanup applies custom words before filler removal and before the optional LLM polish [L1-C27], in longest-key-first order [L1-C28, L1-C29], as whole-word, case-insensitive replacements [L1-C12]. Filler removal is on by default [L1-C30], and the polish prompt already carries the user's preferred spellings [L1-C14].

### 11.2 Context, warm-up, pre-roll and finalize latency

Wispr Flow uses names visible on screen, such as email recipients, to recognize proper nouns [W13-C28]. It skips context when reading it cannot finish quickly [W13-C29]. It also skips formatting for command mode and AI apps, and returns the raw transcript if formatting fails [W13-C30]. Superwhisper uses app, selected-text and clipboard context [W13-C34] (secondary). Dragon can adapt to the user's Sent email [W13-C31].

| Product | Mechanism | Reported result | cids |
|---|---|---|---|
| Hex | Primed AVAudioRecorder | ~500 ms less latency on successive recordings | W13-C08 |
| Hex | 1 s silent probe on model load | Prewarms stream graph | W13-C14 |
| Hex replay | 450 ms warm pre-roll vs 0 ms cold | Pre-roll kept the first word with speech 300 ms before key press; cold capture lost syllables at 150–300 ms | W13-C10 |
| TypeWhisper | 500 ms ring buffer, non-Bluetooth only | ~130 ms to first buffer without it; word overlap 67–92% without vs 100% with (single report) | W13-C19, W13-C20, W13-C21 |
| Hex | Pads Parakeet clips < 1.5 s | Needed by FluidAudio runtime | W13-C09 |
| dictatr | Keeps 0.4 s of pre-trigger audio on key/click starts | Already shipped; edge loss not measured [NFD] | L1-C45 |

Before Hex added a release tail, the final word survived 10/10 real clips at 0 to +200 ms release, 9/10 at −50 ms, 7/10 at −100 ms, 4/10 at −150 ms and 2/10 at −200 ms (Unified English) [W13-C11]. Hex's macOS coordinator now blocks on a 200 ms tail (300 ms if stalled), so submission follows release by up to that long [W13-C12], and for macOS Unified English it feeds 400 ms of silence at finalize [W13-C13]. In a 1x FLEURS replay, Hex's stream finished 34–40 ms after the tail (163 ms cold); whole-clip transcription of 10.6–54.6 s clips took 168–889 ms [W13-C15]. These are Hex's engine and hardware. In dictatr's GPU benchmark on a Ryzen 7 8845H with a Radeon 780M (Mesa RADV Vulkan) [L1-C52], Hex's buffered stream scored 7.16% WER against 4.18% for dictatr's levelled windowing (transcribe.cpp running a GGUF Q8_0 export of Parakeet Unified on Vulkan [L1-C39, L1-C54]), with 73 deletions against 14 [L1-C40], and held 1.4 cores for the whole dictation [L1-C41].

Failure reports:
- Hex's stream can drop words after 6–13 s pauses, and the loss reaches the pasted text [W13-C16] (contested). Feeding only the first 2.5 s and last 0.3 s of each pause [W13-C17] cut lost words from 18/36 to 0/36 in replays, not re-measured on a real model [W13-C18].
- In Handy, Silero VAD discarded most speech from a Bluetooth mic (blog) [W13-C06].
- An INT8 encoder dropped passages from a ~70 s recording; an FP32 encoder restored them (blog) [W13-C07] (contested).

### 11.3 Learning from corrections

Wispr Flow auto-learns only when the user edits dictated text, and not every edit becomes an entry [W16-C01]. It skips paths, URLs, code, IDs, numbers, dates, everyday words and common names [W16-C02], and never re-adds deleted words [W16-C03]. VoiceInk suggests replacements from corrections offline [W13-C33] (secondary). Dragon reuses corrected words [W16-C05].

A proposed, unshipped macOS design captures edits after paste [W16-C08] (secondary). It reads AXValue at paste time and re-reads it later or after 60 s. It diffs the words and keeps 1–3-word similar substitutions. A pair is promoted after two sightings, and secure fields are skipped. One terminal app that does not expose AXTextArea breaks such tools [W16-C09] (secondary).

On hard names, Sim et al. raised recall from 2.4% to 48.6% with synthesized data. Recall reached 64.4% with names-only corrections and 73.5% with all errors corrected [W16-C11, W16-C12]. They ran the whole personalization workflow on the device [W16-C13]; §10 covers adapting dictatr's weights. They score with keyword precision and recall [W16-C25].

### 11.4 Disagreement between recognizers

Agreement among recognizers trained on different dialects strongly signals a correct transcript [W16-C26], but 3-of-3 agreement covered only about 20% of English data [W16-C27]. Errors are correlated [W16-C28], and words known to one system are never selected [W16-C29].

### 11.5 Measuring changes

- Paired tests on one test set detect differences about 4× smaller than tests across independent sets [W16-C17, W16-C20]. dictatr's wer_normalized.py already computes a paired bootstrap over items [L1-C43], so this gain is already in hand.
- Sentence-level bootstrap is too optimistic; use block or speaker bootstrap [W16-C16, W16-C19]. This widens intervals for one speaker's correlated dictations rather than narrowing them.
- If 50% of sentences improve and 45% degrade, the gain may be random [W16-C18].
- The existing paired interval on the 24 dictations was +1.14 to +6.88 points, 5.7 points wide [L1-C09]. These 24 dictations [L1-C01] are read FLEURS sentences [L1-C44], so they overlap FLEURS and do not reflect the user's own vocabulary (inferred).
- AssemblyAI (vendor blog) suggests 100–300 files per slice [W16-C21]. Fail a slice only above +0.5 points **and** +5% relative [W16-C22]. Run three unchanged runs first, since one pinned hosted model swung 1.6 points on a small slice [W16-C23]. Faulty references can penalize a better model [W16-C24].

### 11.6 What this means for dictatr

1. Keep the existing custom-word order (before fillers and polish, longest key first) [L1-C27, L1-C28]. Extend only: add asrlab cases for prefix overlap and for a term surviving the polish, which is an external endpoint call outside the 100 ms local budget [L1-C31, L1-C32] (our recommendation) [W13-C25, W13-C22, W13-C24]. Cost: low.
2. Keep fuzzy words opt-in. Sweep the threshold, reporting false substitutions apart from keyword recall (our recommendation) [W13-C02, W13-C05, W16-C25].
3. Tune the existing 0.4 s pre-trigger buffer [L1-C45] toward the 450 ms warm pre-roll Hex replayed [W13-C10] and TypeWhisper's 500 ms ring buffer [W13-C19], and add a warm-up probe like Hex's 1 s silent probe [W13-C14] (our recommendation). Score first-word retention in evaldaemon at onsets from −300 to +100 ms before changing it (our recommendation) [W13-C10, W13-C21, W13-C14]. Risk: the mic stays open; skip Bluetooth [W13-C01, W13-C19].
4. Release tail: Hex's macOS 200 ms tail delays submission by up to 200 ms [W13-C12]; a tail of T ms likely adds up to T ms of wait, counting fully against the 100 ms p90 bar [L1-C48] (inferred). Before the tail, early releases lost the final word on −50 ms (9/10 kept) and −100 ms (7/10 kept) clips [W13-C11]; a tail of ≤100 ms might recover these within the bar, while 200 ms would need overlap with existing finalize work (inferred). Sweep 50/100/150/200 ms and gate on last-word recall and on *added release-to-text p90* (≤ +100 ms over baseline) in evaldaemon (our recommendation). Do not adopt Hex's buffered stream: it lost accuracy and CPU here [L1-C40, L1-C41].
5. Add 6–14 s pause clips to asrlab and test pause trimming (our recommendation) [W13-C16, W13-C17, W13-C18].
6. Capture corrections through accessibility read-back, with Wispr-style exclusions and promotion after two sightings [W16-C08] (secondary) [W16-C02, W16-C03]. Use the logged pairs as a personal test set, which the read-FLEURS dictations cannot replace [L1-C44] (our recommendation). Risk: some apps do not expose their text, as reported for one terminal [W16-C09] (secondary).
7. Extend wer_normalized.py's existing paired item bootstrap [L1-C43] with session/block resampling and improved/degraded counts; expect wider, honest intervals, not a smaller detectable gap (our recommendation) [W16-C16, W16-C18, W16-C19].
8. Run the baseline 3× unchanged in real-time mode to measure timing-induced spread; in awaited mode expect identical output. Set the gate from the paired block-bootstrap interval [W16-C19], not from run-to-run spread (our recommendation). A 0.5-point gate [W16-C22] (vendor blog) likely needs a set far larger than 24 dictations, given the 5.7-point interval width on them [L1-C09] (inferred). Audit references [W16-C24] (vendor blog) (our recommendation).
9. Use recognizer disagreement only to pick utterances for review (our recommendation) [W16-C26, W16-C28, W16-C29].

### 11.7 Open questions / [NFD]

- There is no measured WER effect for replacements or auto-learned dictionaries [NFD].
- Screen-context biasing has no accuracy or latency numbers [NFD].
- The pause-trimming result is unverified on a real model [W13-C18].
- Is INT8 passage omission reproducible on dictatr's models? [W13-C07]
- How reliable is correction capture on Linux and Windows? [NFD]
- dictatr's own edge-word loss with its 0.4 s pre-trigger buffer is unmeasured [NFD].

## 12. Ranked plan

### 12.1 Basis for the ranking

The benchmark dictations are read FLEURS sentences [L1-C44]; there are 24 of them [L1-C01]. They likely do not reflect the user's own vocabulary (inferred). On them the production stream makes 106 errors over 2,152 words (4.93%), with 76 substitutions, 17 deletions and 13 insertions [L1-C01]; the census scores with Whisper's English normalizer and does not merge compounds [L1-C47]. The GPU benchmark, which uses "whisper" normalization, scores the 24 dictations through `transcript.Stream` at 4.37% with sherpa-onnx int8 [L1-C39, L1-C50]; a separate before/after run scored with wer_normalized.py gives 5.65% plain after normalization [L1-C09]. Rare or out-of-vocabulary words cause 34.9% of the census errors, near-homophones 17.0% and exact homophones 1.9% [L1-C02]. dictatr's level normalization moved plain WER from 9.21% to 5.65% (+3.55 points, 95% interval +1.14 to +6.88) [L1-C09]. That interval is 5.7 points wide on 24 items [L1-C09], and wer_normalized.py already computes it with a paired bootstrap over items [L1-C43]. So a larger personal test set comes first (our recommendation) [L1-C09, L1-C43].

Already shipped, so not ranked as new work: custom words before filler removal and before the LLM polish [L1-C27], longest key first [L1-C28, L1-C29]; filler removal on by default [L1-C30]; 0.4 s of pre-trigger audio on key or click starts [L1-C45]; the paired bootstrap [L1-C43]. The LLM polish calls an external endpoint [L1-C31] whose request allows 600 tokens and a 12 s timeout [L1-C32]; its latency is unmeasured [NFD], so it is likely outside the run brief's 100 ms added-latency bar [L1-C48] (inferred).

Most external evidence below is a single GitHub issue or PR, an experimental repo, or a vendor blog; it is marked where it carries an expected effect.

### 12.2 Do first

Cheap to test; evidence from local measurements, local probes or single external reports (our recommendation). Each row must be checked against the run brief's ≤ 100 ms p90 / ≤ ~300 MB bar [L1-C48]; the Cost/risk column notes where a row may not meet it (our recommendation).

| Change | Targets | Evidence | Expected effect | Cost/risk | Evaluate |
|---|---|---|---|---|---|
| Personal test set (100–300 real dictations per slice); extend wer_normalized.py's existing paired item bootstrap to session-blocked resampling; list degraded utterances; add a regression gate once intervals are narrow enough | Decision noise | L1-C43, L1-C44, L1-C09, W16-C16, W16-C18, W16-C19, W16-C21, W16-C22 | Honest, wider intervals for one speaker's correlated dictations [W16-C16, W16-C19]; harness is already paired [L1-C43]. A 0.5-pt / 5% gate (vendor blog) [W16-C22] cannot be resolved on a 5.7-pt-wide interval [L1-C09] | Python and user consent; collection effort | Interval width per slice; 3 unchanged real-time runs to see timing spread (awaited replay should be identical, inferred) [W16-C23, vendor blog] |
| Add metrics: B-WER/U-WER, custom-word precision/recall, PC-WER, hallucinated words, plain beside normalized WER | Biasing, formatting, scoring | W1-C04, W16-C25, W7-C13, W5-C13, W7-C19, L1-C06, L1-C08 | Whisper normalization alone moved English WER 5.1 pt [W7-C19]; AMI writes acronyms as letters where Parakeet writes words [L1-C08], giving e.g. 84 t→tv substitutions [L1-C06] | Small | Every asrlab set |
| ORT config via `cpu:<file>`: spinning off, memory pattern off; then threads 4/6/7 | Latency, CPU, RSS | W9-C02, W9-C05, W9-C26, W9-C28, W9-C34, W9-C36, W9-C39, W9-C40 | One Linux host with three 7-thread session pools: 662→107 ms for 5 s audio (experimental repo; its named host is an i9-13900KF) [W9-C26, W9-C28]; dictatr runs 4 threads on the 8845H, so the gain may be much smaller [NFD]. Memory pattern off removed doubled retained memory without slowdown [W9-C34]; the effect scales with encoder working set [W9-C36] | Config only; spinning normally buys speed for CPU [W9-C02]; check keys in ORT 1.28.2 [W9-C40] | evaldaemon p90, CPU-s/audio-s, RSS after 1, 2, 3 decodes |
| Capture: A/B PipeWire's processed `voiceio_source` against the raw mic | Noise-processing damage | L1-C33, L1-C34, W8-C05, W8-C08 | This machine's default source runs WebRTC gain control, noise suppression and transient suppression [L1-C33, L1-C34]; raw beat neural-enhanced audio in 40/40 medical-ASR configurations (semWER, contested) [W8-C05]; OS pipelines often process by default [W8-C08]. Evidence is on neural enhancers, not WebRTC [NFD] | Free on Linux; macOS/Windows paths [NFD] | WER on the same dictations recorded both ways |
| Capture edges: key-offset replay first; consider raising dictatr's 0.4 s pre-roll to 0.45–0.5 s; release tail of 50–100 ms only | First/last-word deletions | L1-C45, W13-C10, W13-C11, W13-C12, W13-C19, W13-C21 | dictatr already keeps 0.4 s of pre-trigger audio [L1-C45]; Hex's 450 ms warm pre-roll kept words started 300 ms before the press [W13-C10]. Hex kept the final word on 2/10 clips released 200 ms early [W13-C11]; a T-ms tail rescues releases up to T ms early (inferred) | A tail adds its length to release-to-text; Hex's 200 ms blocking tail [W13-C12] breaks the bar. Pre-roll on non-Bluetooth inputs only (TypeWhisper) [W13-C19] | First/last-word recall at offsets −300…+200 ms; added release-to-text p90 ≤ +100 ms in evaldaemon |
| Custom words, extensions only: validate entries at load; test that terms survive polish | Lost corrections | L1-C12, L1-C14, L1-C27, L1-C28, W14-C13, W13-C23, W13-C24 | Ordering and longest-first already ship [L1-C27, L1-C28]; polish already sees preferred spellings [L1-C14]. Deepgram silently ignores malformed terms [W14-C13], so load-time validation catches dead entries (inferred). TypeWhisper's lost corrections came from an LLM without the vocabulary (one user's report) [W13-C23, W13-C24] | Small | Unit tests; term survival through polish |
| Optional Vulkan decoder: a GGUF Q8_0 export of Parakeet Unified run by transcribe.cpp on the 780M | Latency, CPU, memory | L1-C36, L1-C37, L1-C38, L1-C39, L1-C52, L1-C54 | Measured on this Ryzen 7 8845H / Radeon 780M with Mesa RADV Vulkan [L1-C52] for a GGUF Q8_0 export of Parakeet Unified [L1-C54]: release-to-text p90 0.51→0.20 s [L1-C36], 0.51→0.09 CPU-s per audio-s [L1-C37], 1.3–1.6 vs 1.8–2.7 GB total [L1-C38]; WER tied on levelled input [L1-C39] | Replaces the CPU engine and lowered total memory, so it adds none (inferred) [L1-C38]; not a WER change [L1-C39]; long-run memory and other OSes [NFD] | evaldaemon p90, RSS, WER per release |

### 12.3 Measure next

Promising; needs dictatr numbers first (our recommendation).

| Change | Targets | Evidence | Expected effect | Cost/risk | Evaluate |
|---|---|---|---|---|---|
| Blank penalty sweep 0–0.75 in steps of 0.25 (1.0 dropped: it raised insertions and CER in the only sweep [W11-C24]); ship only if the paired gate passes | Deletions | W11-C20, W11-C23, W11-C24, L1-C01 | Unknown sign. One Korean meeting PR (CER): 0.5 cut deletions 89→47 and 43→23 but CER moved 20.7→19.8% and 5.6→5.7% [W11-C23]; 1.0 raised insertions and CER [W11-C24]. Deletions are 17 of 106 dictation errors [L1-C01] | Config only; the penalty is subtracted from the blank logit [W11-C20], so token log-probs used for confidence may shift (inferred) | S/D/I per set |
| fp32 vs int8 encoder A/B as a diagnostic only (our recommendation); if int8 loses, per-channel MatMul-only int8 | Residual int8 loss after levelling | W11-C01, W11-C05, W11-C06, W11-C14, W11-C18, L1-C39, L1-C42 | The large reported losses are on TDT v3 (inferred): Vesper int8 18.26% vs fp32 8.28% (one app's issue) [W11-C01]; WordFlow int8 19.3% vs fp32 10.3% [W11-C18] vs per-channel re-quant 11.1% [W11-C06]; v2 int8 scored 11.0% in the same comparison [W11-C05]. Unified int8 already ties transcribe.cpp's export on levelled input [L1-C39]; Unified 4-bit 5.75% vs int8 5.45%, within noise [W11-C14] | fp32 added 1.32 GB RSS on the v2 control [L1-C42], well above the brief's ~300 MB bar [L1-C48], so not for production (our recommendation). Re-quant was 881 MB / 1.45 GB on v3 [W11-C06]; check against the 300 MB bar | All sets; empty outputs |
| Word confidence (min YsLogProbs) to flag spans, only if it separates errors | Over-correction | L1-C21, L1-C46, W6-C09, W6-C11, W6-C17 | Whisper: 0.7 threshold kept WER stable with fewer LLM calls [W6-C17], not transferable to Parakeet log-probs (inferred). Overconfidence is typical of overtrained CTC and RNN-T models [W6-C09]; deletions get no score [W6-C11]; the probe's Shenzhen error had min token prob 0.634 [L1-C46] | Free to read [L1-C21]; misses confident substitutions | Detection precision/recall on the 89 substitutions and insertions [L1-C01] |
| Phonetic matching over custom words (CMUdict, G2P at save time) plus common-word deny-list | Rare-word substitutions | L1-C23, W3-C02, W3-C05, W3-C06, W3-C08, W4-C27 | Unmeasured for rule-based phonetic matching. A neural spellchecker gained 6.4–21.4% relative (contested) [W3-C02] with vocabularies drawn from references [W3-C05], at 77–87% precision [W3-C06]; edit-distance retrieval can have low recall [W3-C08] | False fires on common words; Go G2P path [NFD] | Fixed vs introduced per threshold; vocabulary built independently of references; no-vocabulary control |
| Fewer re-decodes inside dictatr's own windowing | CPU, release latency | L1-C35, L1-C40, L1-C41, L1-C51, W9-C15, W9-C18, W13-C15 | Each pause re-decodes the unfinished part with a few seconds of what came before [L1-C51]; the stream run logged decoded/audio=2.89 [L1-C35]. Counter-evidence: Hex's buffered stream scored 7.16% vs 4.18%, 73 vs 14 deletions [L1-C40], and held 1.4 cores [L1-C41]; Hex's 34–40 ms finalize is Hex's engine [W13-C15] | Buffered RNNT was not robust to buffer and chunk settings [W9-C18] | WER vs CPU-s per audio-s, bootstrap intervals |
| Boundary code: compare the current merge to timestamp dedupe; lowest-VAD cut; silence-pad short clips | Duplicated/dropped words | W17-C05, W17-C09, W17-C12, W17-C19, W17-C22, W17-C28 | Unmeasured; LCS merge slightly worse overall (contested) [W17-C22]; 0.2 s padding −0.11 to +0.07 pt (secondary, contested) [W17-C28]; 1–3 frames of slack (inferred from 80 ms frames) [W17-C19] | Swallowed repeats | Boundary census |
| Formatting: sherpa-onnx `rule_fsts` ITN (WeTextProcessing English) or rule-based formatting on normalized tokens; spoken punctuation with escape word; newlines as key events | Formatting, acronyms | L1-C15, W6-C16, W7-C03, W7-C06, W7-C08, W7-C27, W15-C13, W15-C28 | Unmeasured. Offline recognizer applies ITN [L1-C15, W6-C16]; WeTextProcessing ships English [W7-C06]; rule_fsts takes several FSTs (secondary) [W7-C08]; xdotool-typed newlines vanished in GTK (one issue report) [W15-C28] | ITN rewrites text inside the recognizer, so tokens and confidence may diverge (inferred) [W6-C16]; whether the English FST loads [NFD]; meaning-changing numbers [W7-C27] | PC-WER; number slice; p90 and RSS |
| Built-in homophone replacer with ≤ 10 English rules | Homophones | L1-C02, L1-C17, W3-C30, W6-C16 | Ceiling 1.9% of dictation errors [L1-C02]; needs a lexicon and rule FSTs [L1-C17]; resources described for Chinese setups (secondary) [W3-C30] | Fixed rewrites without context (inferred) | Words broken vs fixed |

### 12.4 Later or only if

Each waits on the trigger in the last column (our recommendation).

| Change | Targets | Evidence | Expected effect | Cost/risk | Only if |
|---|---|---|---|---|---|
| Greedy boosting tree or n-gram fusion in a patched decoder | Rare words | W1-C01, W1-C02, W1-C22, W2-C03, W2-C05 | Key-phrase F-score +8–10% greedy with GPU-PB [W1-C01] at a 2–5% GPU RTFx cost [W1-C02]; 8.4–9.7% relative with NGPU-LM greedy fusion [W2-C03, W2-C05] | sherpa-onnx C++ fork; CPU cost [NFD]; unbiased words can degrade [W1-C22] | Phonetic matching falls short |
| Personal n-gram from custom words and accepted corrections | Rare words | W2-C09, W2-C21 | 200-keyword LM worked for boosting [W2-C09]; per-user text lowered WER on UserLibri [W2-C21]; neither on CPU or Unified [NFD] | Needs the fusion fork above | The fusion prototype passes ≤ 100 ms / ≤ 300 MB |
| Diagnose the beam regression (S/D/I) | Beam path | L1-C07 | 12.06% beam vs 10.28% greedy on windows [L1-C07] | Time only | A beam-only feature is ever needed |
| Zipformer nominates alternatives (no vote) | Substitutions | W6-C04, W6-C05, W6-C06 | Two-system effect unmeasured [NFD]; weighted beat unweighted ROVER in 40/48 multi-system cases [W6-C06] | Weak member adds errors | Oracle shows complementary errors [W6-C04] |
| Joiner-only personalization from the fp32 `.nemo`, gated updates | Names | W12-C27, W12-C29, W12-C30, W12-C32, W12-C33, W12-C34, W12-C35 | Names: recall 2.4%→64.4–73.5% with user corrections on a hard-names set [W12-C29, W12-C30]; overall WER 30.9→25.2% without re-quantization in a simulation [W12-C33] | int8 joiner may erase the update [W12-C34]; degradation after ~11 min of data without acceptance gates [W12-C35] | Personal test set exists |
| Text-only / TTS adaptation | Domain words | W12-C15, W12-C19 | Text-only adaptation helped a pretrained Conformer-L [W12-C15]; synthetic-only training left a large gap (45.5% vs 6.3%) [W12-C19] | NeMo tooling; drift | Personal text corpus exists |
| Small specialized corrector | Conversational errors | W5-C04, W5-C14, W5-C17 | −24% relative CHiME-6, −13% CallHome on Parakeet output [W5-C14] | 44 ms, size and hardware not stated [W5-C17]; CPU latency and MB [NFD]; little room at low baseline WER [W5-C04] | Meeting-style use matters |
| Confusion-set homophone checker | Homophones | L1-C02, W4-C31 | Ceiling 1.9% of errors [L1-C02] | False alarms out of domain [W4-C31] | Census grows |
| Pause cap on a continuously fed stream | Words after long pauses | W13-C16, W13-C17, W13-C18 | Hex word loss (contested) [W13-C16]; fix measured on contributor replays, not a real model [W13-C18] | Low [W13-C17] | Replay shows dictatr's path loses words after 6–14 s pauses |
| Saved optimized graph per machine | Load time | W9-C05, W9-C31 | Faster startup [W9-C31]; not a documented `cpu:` key [W9-C05] | Second large model file per machine (inferred) | Cold load time is material |

### 12.5 Don't

Evidence argues against these (our recommendation).

| Change | Evidence | Why not |
|---|---|---|
| Stock beam-search hotwords | L1-C07, L1-C24, L1-C25, W1-C11, W1-C16 | Hotwords need beam [W1-C11]; beam 12.06% vs greedy 10.28% [L1-C07]; in a 3-file probe score 3 fixed 1 of 4 errors [L1-C24]; scores 5 and 8 looped insertions [L1-C25]; tuning failed (contested) [W1-C16] |
| Neural denoiser | W8-C05, W8-C06 | Raw beat enhanced audio in 40/40 medical-ASR configurations (semWER, contested) [W8-C05]; in the same study Gaussian noise raised Parakeet's semWER from 15.58% to 27.48% [W8-C06] |
| Two-system majority vote | W6-C26, W6-C27, W6-C28 | Word-frequency ROVER may not beat its best member [W6-C26]; distillation teacher ensembles lost to the best single teacher in Spanish and French (18.1 vs 16.4, 20.2 vs 18.8) [W6-C27, W6-C28]; two voters tie on every disagreement (inferred) |
| Local prompted generic LLM corrector | W5-C12, W5-C13, W5-C23 | Prompted LLMs made LibriSpeech WER worse (contested) [W5-C12]; 3–12% hallucinated words [W5-C13]; a 1.92B SpeechLM corrector needs ~3.8 GB [W5-C23] |
| CoreML, DirectML, ROCm | W10-C19, W10-C26, W10-C27 | CoreML slower than CPU in one sherpa-onnx issue (RTF 0.457 vs 0.372) [W10-C26]; DirectML RTF 10+ vs 0.2 for diarization on Intel Iris Xe [W10-C27]; 780M ROCm override hangs systems [W10-C19] |
| fp32 encoder in production | L1-C42 | +1.32 GB RSS on the v2 control [L1-C42] |
| fp16, int4, static QDQ on CPU | W11-C10, W11-C13, W11-C18 | Slower on CPU or less accurate [W11-C10, W11-C18, W11-C13] |
| CTC word spotting | L1-C18 | No CTC head in the installed model |

### 12.6 What this means for dictatr: sequencing

Build the personal test set first (our recommendation) [W16-C21, L1-C44]. With the user's consent, keep audio, live text, final text and corrected text locally only (our recommendation); Dragon tunes from archived audio and text [W16-C07], and Sim et al. kept personalization on-device [W16-C13]. Aim for 100–300 dictations per slice, as a vendor blog recommends for its own slice examples (phone calls, meetings, accented speech) [W16-C21]; for dictatr we suggest slices of short commands, prose, jargon and noisy speech (our recommendation). Bootstrap by session, because one speaker's utterances are correlated [W16-C19]. Filter edited text before using it as reference; references can be wrong [W16-C24]. Build vocabulary slices from earlier dictations plus distractors (our recommendation). Lists drawn from references are an oracle setting [W1-C05, W3-C05], and real-world lists raised common-word WER on ConEC [W1-C26], so expect smaller gains from user lists (inferred).

Then ship the config-only speed changes: spinning off, memory pattern off (our recommendation) [W9-C26, W9-C34]. Speed settings should not change text (inferred), so a short WER check suffices before judging latency. Run the PipeWire raw-vs-processed A/B [L1-C33] and the key-offset replay [L1-C45, W13-C11]. Offer the Vulkan decoder as an opt-in where the 780M is present [L1-C36, L1-C39]. Sweep blank penalty and keep it only if the paired gate passes [W11-C23].

Next, rare words, the largest error class on read FLEURS dictations [L1-C02, L1-C44]. Try phonetic post-matching before any decoder fork, since stock hotwords failed locally (our recommendation) [L1-C24, L1-C25]. An opt-in loop that suggests entries from user edits, with a deny-list and tombstones, can feed both the vocabulary and the test set (our recommendation) [W16-C01, W16-C02, W16-C03].

Test every vocabulary change on audio without the terms, because boosting causes false insertions [W14-C17, W14-C20]. For each change, list utterances as fixed, broke or neutral (our recommendation); a net gain can hide many degraded sentences [W16-C18].

### 12.7 Open questions / [NFD]

- Unified encoder WER, int8 vs fp32, on dictatr's sets [NFD].
- Spinning and thread effects on the 8845H at 4 threads; CPU cost of greedy boosting or n-gram fusion [NFD].
- Vulkan decoder memory over long sessions, and on macOS/Windows [NFD].
- Edge-word loss in dictatr's own capture [NFD].
- Whether WeTextProcessing's English ITN loads as a sherpa-onnx rule FST [NFD].
- Whether the sherpa-onnx homophone replacer works for English (secondary) [W3-C30].
- YsLogProbs calibration; how often the zipformer is right where Parakeet is wrong [NFD].

## 13. Method, verification and retractions

### 13.1 How this report was made

This report follows the research pipeline in `~/foundry/research_pipeline/PROCEDURE.md`, run unattended because the request pre-authorized it. The human review happens at the end, on this report and `digest.md`. Everything for the run lives in `runs/20261102-dictation-wer/`:
- **Inputs:** `brief.md` with two amendments and one correction, and `tasks.jsonl`.
- **Ledgers:** `threads/*/{sources,claims}.jsonl` and `repairs.jsonl`.
- **Gate outputs:** `verification.md`, `verify_report.json`, `entailment*.json*`.
- **Local evidence:** `_local/`.

- **Threads.** There were 17 web threads in three waves.
  - Wave 1 covered accuracy outside the model: W1–W8.
  - After the user widened the scope, wave 2 covered speed and same-model levers (W9–W13) and wave 3 the tooling around the model (W14–W17).
  - One local thread, L1, came from dictatr's committed results, its code, the installed model files, this machine's audio configuration and three probes.
  - Caps per web thread: 25 research calls, 12 page reads, 2 search phrasings per fact, and no subagents.
- **Sources.** 427 sources were considered: 252 kept, 173 rejected with a reason, 2 unreachable. The kept web sources by class are 66 preprints, 34 peer-reviewed papers, 60 documentation pages, 25 official repositories, 23 code sources, 20 forum threads, 11 vendor pages and 5 blogs. 15 local files were kept for L1.
- **Claims.** The ledgers hold 593 atomic claims: 555 PRIMARY (each with a verbatim quote from a page read in full, or from a snapshotted local file), 35 SECONDARY and 3 HEARSAY. One claim was dropped.
- **Local evidence (L1).**
  - `_local/census.py` classifies every error of the shipped recognizer in the committed hypothesis files using CMUdict and wordfreq. Its output is `_local/census.md`.
  - `_local/probe/main.go` is research scaffolding, not product code. It loads the installed Parakeet Unified model through sherpa-onnx 1.13.8 and records per-token log-probs and hotword behaviour in `_local/probes.md`.
  - `_local/src/` holds byte-identical snapshots of the dictatr files, the sherpa-onnx Go binding and this machine's PipeWire/WirePlumber microphone configuration that L1 quotes.
- **Infrastructure.** dev1 was down. Search went through `web_search`'s fallback provider and pages through the `read` tool, and sources were seeded through the same tool (`seed_srcs_omp.py`). The Hugging Face arXiv mirror was not needed. The vault commit (A7) waits for dev1 and for your review.

### 13.2 Verification

- **Substring gate (`verify_local.py`).** Every PRIMARY quote was checked against the seeded source text or the snapshotted local file. All quotes matched: directly, or as fuzzy matches that differ only in normalization. Gate status: green, with 0 errors. The 138 warnings are partial or missing source dates and one unreachable SECONDARY source.
- **Entailment gate (`entailment.py`), claims.** Two independent judges, J1 and J2, labelled every PRIMARY claim, and a third judge broke ties.
  - Agreement between J1 and J2 was 0.900 (Cohen's kappa 0.741) over 772 judgements, a count that includes re-judged repaired versions.
  - Claims judged partial went through at most two context-repair rounds: a wider verbatim quote from the source window, or a narrower claim. Each round was judged afresh.
  - Final state: 549 current PRIMARY claims supported and 5 partial. The 5 partial claims are not cited.
- **Entailment gate, report sentences.** Every citing sentence was judged against its cited claims and quotes. J1/J2 agreement was 0.928 (kappa 0.725) over 1,410 judgements.
  - After the red team, there were two section-fixer rounds and three orchestrator touch-up passes, each re-judged.
  - All 859 current citing sentences are supported.
  - Citation density on findings sections is 0.865: 833 of 963 sentences cite a claim.
  - The combined gate (`verify_local.py --require-entailment`) was green twice in a row.
- **Ledger repairs.** `repairs.jsonl` holds 222 rows: 153 re-quotes and 48 rewordings from the context rounds, 18 orchestrator re-quotes and rewordings (mostly of L1 claims, to match judges' readings), 2 corrected source paths and 1 drop.

### 13.3 Retractions and corrections

- **Model type (brief).** The brief and the thread prompts called Parakeet Unified a TDT model. The installed export is an RNN-T: its encoder metadata reads `EncDecRNNTBPEModel`, and its joiner outputs 1025 classes with no duration head. Evidence about TDT duration heads applies to the Parakeet TDT v2/v3 siblings, not directly to Unified.
- **W5-C15 dropped.** It claimed an error-correction LM gave 0% gain on Parakeet's low-WER sets. The source table shows VoxPopuli moving from 6.5 to 6.4, so the claim was contradicted and removed.
- **L1-C05 reworded.** It said the most frequent dictation-set substitutions were proper nouns. "the → a" ties for most frequent, so the claim now just lists the top substitutions.
- **Process faults, fixed and not affecting content:**
  - Two context-repair batches were first written from subagent eval kernels, and those writes did not persist. Both batches were re-run with the file-writing tool.
  - W14 and W15 claims lacked the `created` and `model` metadata keys, which were added. Claim text and quotes were untouched.
  - Two W6 claims cited a bare filesystem path and now cite the run's byte-identical snapshot.
  - The red team (§13.5) found that the first draft recommended work dictatr already does: custom words already run before the polish, longest key first; filler removal is on by default; a 0.4 s pre-roll exists; `wer_normalized.py` already uses a paired bootstrap. It also found that the draft called the Vulkan path unmeasured, although dictatr's own benchmark measured it on this machine. L1 grew from 26 to 54 claims, drawn from the code, both READMEs, the run brief and this machine's configuration, and every affected section was corrected.

### 13.4 Limitations

- **Little evidence on dictatr's own model.** Most external evidence comes from other models, datasets and hardware: Conformer and FastConformer variants, Parakeet TDT siblings, Whisper, GPUs. Any transfer to Parakeet Unified int8 on a Ryzen CPU has to be measured in dictatr's harness.
- **No measurement on your speech.** None of the numbers come from your own dictation. Read FLEURS sentences and AMI meetings stand in for it.
- **Unpublished vendor numbers.** Vendors publish almost no numbers for their non-model features, so those findings are qualitative.
- **Tiny probes.** The local probes cover three FLEURS files. They show feasibility and failure modes, not rates.

### 13.5 Red team

Four reviewers read the assembled report against the claims ledger and the brief. They filed 100 findings: 22 high, 52 medium and 26 low.
- **High-severity themes.** The draft:
  - recommended features that already ship;
  - missed dictatr's own Vulkan measurements;
  - treated the 24 dictations and FLEURS as independent, although the dictations are built from FLEURS sentences;
  - called near-homophones mostly rare names, when they are mostly function-word and inflection swaps;
  - offered an fp32 encoder as shippable;
  - mixed a corrector's size with another configuration's latency;
  - let a 200 ms release tail break the 100 ms budget.
- **Fixes.** Section fixers applied or partly applied the findings for their sections and logged each decision in `redteam/fixlog-*.md`. Rejections were findings that belonged to another section or needed evidence the ledger does not hold. Those points became [NFD] items instead.
- **Re-check.** Every rewritten sentence was judged again by the sentence gate before this report was called done.

## Sources

224 sources carry the 551 cited claims. Citations resolve to `threads/<T>/claims.jsonl`; quote verification is in `verification.md`.

- **L1-S01** L1 error census of the shipped recognizer (_local/census.md, generated by _local/census.py) (docs, 2026-11-02). local:/home/waffle/foundry/dictatr/runs/20261102-dictation-wer/_local/census.md  Cited as: L1-C02, L1-C01, L1-C47, L1-C03, L1-C04, L1-C05, L1-C06
- **W1-S01** TurboBias: Universal ASR Context-Biasing powered by GPU-accelerated Phrase-Boosting Tree (preprint, 2025-08-12). https://arxiv.org/html/2508.07014v2  Cited as: W1-C01, W1-C02, W1-C03, W1-C22, W1-C08, W1-C23
- **L1-S02** dictatr experiments/README.md at f813a3c (docs, 2026-11-02). local:/home/waffle/foundry/dictatr/runs/20261102-dictation-wer/_local/src/experiments-README-f813a3c.md  Cited as: L1-C09, L1-C44, L1-C07, L1-C39, L1-C50, L1-C43, L1-C54, L1-C52, L1-C36, L1-C37, L1-C38, L1-C40, L1-C42, L1-C08, L1-C10, L1-C49, L1-C41
- **W1-S02** Hotwords (Contextual biasing) — sherpa 1.3 documentation (docs, undated). https://k2-fsa.github.io/sherpa/onnx/hotwords/index.html  Cited as: W1-C11, W1-C12
- **L1-S03** dictatr internal/speech/engines.go at f813a3c (docs, 2026-11-02). local:/home/waffle/foundry/dictatr/runs/20261102-dictation-wer/_local/src/engines-f813a3c.go.txt  Cited as: L1-C11
- **W1-S03** Add modified beam search and hotwords support for NeMo transducer models (#3077) (code, 2026-01-23). https://github.com/k2-fsa/sherpa-onnx/pull/3077  Cited as: W1-C13
- **L1-S04** dictatr internal/text/cleanup.go at f813a3c (docs, 2026-11-02). local:/home/waffle/foundry/dictatr/runs/20261102-dictation-wer/_local/src/cleanup-f813a3c.go.txt  Cited as: L1-C27, L1-C28, L1-C12, L1-C29
- **W1-S04** Fast Context-Biasing for CTC and Transducer ASR models with CTC-based Word Spotter (preprint, 2024-06-11). https://arxiv.org/abs/2406.07096  Cited as: W1-C06, W1-C07
- **L1-S05** dictatr internal/text/polish.go at f813a3c (docs, 2026-11-02). local:/home/waffle/foundry/dictatr/runs/20261102-dictation-wer/_local/src/polish-f813a3c.go.txt  Cited as: L1-C13, L1-C14
- **W1-S05** LM-assisted keyword biasing with Aho-Corasick algorithm for Transducer-based ASR (preprint, 2024-09-20). https://arxiv.org/html/2409.13514v1  Cited as: W1-C18, W1-C19
- **L1-S06** sherpa-onnx Go bindings v1.13.8 (sherpa_onnx.go, Linux module) (docs, 2026-11-02). local:/home/waffle/foundry/dictatr/runs/20261102-dictation-wer/_local/src/sherpa_onnx-go-v1.13.8.go.txt  Cited as: L1-C15, L1-C16, L1-C17, L1-C20
- **W1-S06** Context Awareness | Wispr Flow Help Center (vendor, undated). https://docs.wisprflow.ai/articles/4678293671-feature-context-awareness  Cited as: W1-C28
- **L1-S07** L1 local probes: installed model files and shipped sherpa-onnx decoder classes (_local/probes.md) (docs, 2026-11-02). local:/home/waffle/foundry/dictatr/runs/20261102-dictation-wer/_local/probes.md  Cited as: L1-C25, L1-C24, L1-C23, L1-C18, L1-C26, L1-C19, L1-C21, L1-C46, L1-C22
- **W1-S07** Teach Flow your words with the dictionary | Wispr Flow Help Center (vendor, undated). https://docs.wisprflow.ai/articles/4052411709-teach-flow-your-words-with-the-dictionary  Cited as: W1-C29, W1-C30
- **L1-S08** dictatr internal/daemon/workers.go at f813a3c (docs, 2026-11-02). local:/home/waffle/foundry/dictatr/runs/20261102-dictation-wer/_local/src/workers-f813a3c.go.txt  Cited as: L1-C31, L1-C32
- **W1-S08** Why parakeet (transducer model) can't support hotwords? (#2541) (forum, 2025-08-29). https://github.com/k2-fsa/sherpa-onnx/issues/2541  Cited as: W1-C16, W1-C17
- **L1-S09** dictatr internal/config/config.go at f813a3c (docs, 2026-11-02). local:/home/waffle/foundry/dictatr/runs/20261102-dictation-wer/_local/src/config-f813a3c.go.txt  Cited as: L1-C30
- **W1-S09** Contextualized Streaming End-to-End Speech Recognition with Trie-Based Deep Biasing and Shallow Fusion (preprint, 2021-06-11). https://arxiv.org/html/2104.02194  Cited as: W1-C20, W1-C04
- **L1-S10** This machine's PipeWire echo-cancel/WebRTC microphone config (~/.config/pipewire/pipewire.conf.d/60-webrtc-mic.conf) (docs, 2026-11-02). local:/home/waffle/foundry/dictatr/runs/20261102-dictation-wer/_local/src/pipewire-60-webrtc-mic.conf.txt  Cited as: L1-C33
- **W1-S10** Word Boosting — NeMo-Speech (docs, undated). https://docs.nvidia.com/nemo/speech/latest/asr/asr_customization/word_boosting.html  Cited as: W1-C15
- **L1-S11** This machine's WirePlumber default nodes (~/.local/state/wireplumber/default-nodes) (docs, 2026-11-02). local:/home/waffle/foundry/dictatr/runs/20261102-dictation-wer/_local/src/wireplumber-default-nodes.txt  Cited as: L1-C34
- **W1-S11** ConEC: Earnings Call Dataset with Real-world Contexts for Benchmarking Contextual Speech Recognition (peer_reviewed, 2024-05). https://aclanthology.org/2024.lrec-main.328.pdf  Cited as: W1-C05, W1-C26, W1-C27
- **L1-S12** dictatr experiments/results/gpu/stream0-dict-sherpa-unified-norm.txt (production-stream benchmark log) (docs, 2026-11-02). local:/home/waffle/foundry/dictatr/runs/20261102-dictation-wer/_local/src/gpubench-stream0-dict-sherpa-unified-norm.txt  Cited as: L1-C35
- **L1-S13** dictatr internal/daemon/session.go at f813a3c (docs, 2026-11-02). local:/home/waffle/foundry/dictatr/runs/20261102-dictation-wer/_local/src/session-f813a3c.go.txt  Cited as: L1-C45
- **L1-S14** dictatr README.md at f813a3c (docs, 2026-11-02). local:/home/waffle/foundry/dictatr/runs/20261102-dictation-wer/_local/src/README-f813a3c.md  Cited as: L1-C53, L1-C51
- **L1-S15** Run brief for 20261102-dictation-wer (constraints set for this research) (docs, 2026-11-02). local:/home/waffle/foundry/dictatr/runs/20261102-dictation-wer/brief.md  Cited as: L1-C48
- **W1-S19** NGC Catalog: parakeet-ctc-riva-0-6b-unified-en-us (vendor, undated). https://catalog.ngc.nvidia.com/orgs/nvidia/teams/riva/models/parakeet-ctc-riva-0-6b-unified-en-us  Cited as: W1-C10
- **W2-S01** NGPU-LM: GPU-Accelerated N-Gram Language Model for Context-Biasing in Greedy ASR Decoding (preprint, 2025-05-28). https://arxiv.org/abs/2505.22857  Cited as: W2-C06, W2-C01, W2-C03, W2-C02, W2-C07, W2-C08, W2-C09, W2-C04, W2-C05
- **W2-S02** An Empirical Study of Language Model Integration for Transducer based Speech Recognition (LODR) (preprint, 2022-03-31). https://arxiv.org/abs/2203.16776  Cited as: W2-C11
- **W2-S03** Internal Language Model Estimation for Domain-Adaptive End-to-End Speech Recognition (preprint, 2020-11-03). https://arxiv.org/abs/2011.01991  Cited as: W2-C12
- **W2-S04** sherpa-onnx v1.13.8 offline-lm-config.h (official_repo, undated). https://raw.githubusercontent.com/k2-fsa/sherpa-onnx/v1.13.8/sherpa-onnx/csrc/offline-lm-config.h  Cited as: W2-C15, W2-C16
- **W2-S05** sherpa-onnx v1.13.8 python-api-examples/offline-decode-files.py (official_repo, undated). https://raw.githubusercontent.com/k2-fsa/sherpa-onnx/v1.13.8/python-api-examples/offline-decode-files.py  Cited as: W2-C17, W2-C18
- **W2-S06** NGPU-LM (GPU-based N-gram Language Model) Language Model Fusion - NeMo-Speech docs (docs, undated). https://docs.nvidia.com/nemo/speech/latest/asr/asr_customization/ngpulm_language_modeling_and_customization.html  Cited as: W2-C20, W2-C19
- **W2-S07** LODR for RNN Transducer - icefall documentation (docs, undated). https://k2-fsa.github.io/icefall/decoding-with-langugage-models/LODR.html  Cited as: W2-C13, W2-C14
- **W2-S08** UserLibri: A Dataset for ASR Personalization Using Only Text (preprint, 2022-07-02). https://arxiv.org/abs/2207.00706  Cited as: W2-C21
- **W2-S09** Whisper-LM: Improving ASR Models with Language Models for Low-Resource Languages (preprint, 2025-03-30). https://arxiv.org/abs/2503.23542  Cited as: W2-C22, W2-C23, W2-C24, W2-C25
- **W2-S10** ProGRes: Prompted Generative Rescoring on ASR n-Best (preprint, 2024-08-30). https://arxiv.org/abs/2409.00217  Cited as: W2-C26
- **W2-S11** Parallel Rescoring with Transformer for Streaming On-Device Speech Recognition (peer_reviewed, 2020). https://www.isca-archive.org/interspeech_2020/li20t_interspeech.pdf  Cited as: W2-C27
- **W2-S12** Personalized Speech Recognition on Mobile Devices (preprint, 2016-03-10). https://arxiv.org/abs/1603.03185  Cited as: W2-C28
- **W3-S01** SpellMapper: A non-autoregressive neural spellchecker for ASR customization with candidate retrieval based on n-gram mappings (preprint, 2023-06-04). https://arxiv.org/abs/2306.02317  Cited as: W3-C01, W3-C08
- **W3-S02** SpellMapper (full text, HTML v1) (preprint, 2023-06-04). https://arxiv.org/html/2306.02317  Cited as: W3-C02, W3-C03, W3-C04, W3-C06, W3-C07, W3-C05
- **W3-S03** g2pE: A Simple Python Module for English Grapheme To Phoneme Conversion (code, 2019). https://github.com/Kyubyong/g2p  Cited as: W3-C13, W3-C14
- **W3-S04** DeepPhonemizer: grapheme to phoneme conversion with deep learning (code, undated). https://github.com/as-ideas/DeepPhonemizer  Cited as: W3-C15
- **W3-S05** Phonetisaurus G2P (code, undated). https://github.com/AdolfVonKleist/Phonetisaurus  Cited as: W3-C16, W3-C17
- **W3-S08** Dictating letters (Dragon for Mac 6 help) (docs, undated). https://www.nuance.com/products/help/dragon/dragon-for-mac6/enx/Content/Dictating/Dictating_letters.html  Cited as: W3-C24, W3-C25, W3-C23
- **W3-S09** Seq-2-Seq based Refinement of ASR Output for Spoken Name Capture (preprint, 2022-03-29). https://arxiv.org/abs/2203.15833  Cited as: W3-C26
- **W3-S10** Phonetically-Augmented Discriminative Rescoring for Voice Search Error Correction (peer_reviewed, 2025-08). https://www.isca-archive.org/interspeech_2025/vangysel25_interspeech.pdf  Cited as: W3-C09, W3-C10, W3-C12, W3-C11
- **W3-S11** Multitask Sequence-to-Sequence Models for Grapheme-to-Phoneme Conversion (peer_reviewed, 2017-08). https://www.isca-archive.org/interspeech_2017/milde17_interspeech.pdf  Cited as: W3-C18, W3-C19, W3-C20
- **W3-S12** OpenPhonemizer: espeak-compatible, permissively-licensed IPA phonemizer (code, undated). https://github.com/NeuralVox/OpenPhonemizer  Cited as: W3-C21, W3-C22
- **W3-S13** Generative Annotation for ASR Named Entity Correction (peer_reviewed, 2025-08). https://arxiv.org/html/2508.20700v2  Cited as: W3-C29
- **W3-S14** How Does That Sound? Multi-Language SpokenName2Vec Algorithm Using Speech Generation and Deep Learning (preprint, 2020-05). https://arxiv.org/pdf/2005.11838  Cited as: W3-C27
- **W3-S16** sherpa-onnx C API: SherpaOnnxHomophoneReplacerConfig (docs, undated). https://k2-fsa.github.io/sherpa/onnx/c-api/html/structSherpaOnnxHomophoneReplacerConfig.html  Cited as: W3-C30
- **W4-S01** Transformer-Based Real-Word Spelling Error Feedback with Configurable Confusion Sets (peer_reviewed, 2025-07). https://aclanthology.org/2025.bea-1.29.pdf  Cited as: W4-C02, W4-C01, W4-C03, W4-C28, W4-C29, W4-C30, W4-C31, W4-C32
- **W4-S02** A Winnow-Based Approach to Context-Sensitive Spelling Correction (preprint, 1998-10-31). https://arxiv.org/abs/cs/9811003  Cited as: W4-C04
- **W4-S03** Masked Language Model Scoring (preprint, 2019-10-31). https://arxiv.org/abs/1910.14659  Cited as: W4-C05, W4-C06
- **W4-S04** Graph-Based Phonetic Error Correction of Noisy ASR (preprint, 2026-04-29). https://arxiv.org/html/2606.24889v1  Cited as: W4-C13, W4-C14
- **W4-S05** MobileBERT: a Compact Task-Agnostic BERT for Resource-Limited Devices (preprint, 2020-04-06). https://arxiv.org/abs/2004.02984  Cited as: W4-C18
- **W4-S06** Lightweight Transformer Models for On-Device Fault Detection: A Benchmark Study on Resource-Constrained Deployment (preprint, 2026-06-23). https://arxiv.org/html/2606.24173v1  Cited as: W4-C19, W4-C22, W4-C20, W4-C21
- **W4-S07** Phonetically-Augmented Discriminative Rescoring for Voice Search Error Correction (peer_reviewed, 2025-08). https://www.isca-archive.org/interspeech_2025/vangysel25_interspeech.pdf  Cited as: W4-C15, W4-C25
- **W4-S08** Effect and Analysis of Large-scale Language Model Rescoring on Competitive ASR Systems (peer_reviewed, 2022-09). https://www.isca-archive.org/interspeech_2022/udagawa22b_interspeech.pdf  Cited as: W4-C09, W4-C10, W4-C08, W4-C07, W4-C11, W4-C12
- **W4-S09** HOMOPHONES: List of homophones in General American English (official_repo, 1994-05-17). https://www.cs.cmu.edu/afs/cs/project/ai-repository/ai/areas/speech/database/homofonz/0.html  Cited as: W4-C26
- **W4-S10** cmusphinx/cmudict: CMU US English Dictionary (official_repo, undated). https://github.com/cmusphinx/cmudict  Cited as: W4-C27
- **W4-S11** ELECTRA: Pre-training Text Encoders as Discriminators Rather Than Generators (preprint, 2020-03-23). https://arxiv.org/abs/2003.10555  Cited as: W4-C23
- **W4-S12** Disambiguation and Error Resolution in Call Transcripts (vendor, 2019). https://24096785.fs1.hubspotusercontent-na1.net/hubfs/24096785/Research%20Content/Disambiguation%20and%20Error%20Resolution%20in%20Call%20Transcripts.pdf  Cited as: W4-C16, W4-C17
- **W4-S13** ELECTRA - Hugging Face Transformers docs (docs, undated). https://huggingface.co/docs/transformers/main/model_doc/electra  Cited as: W4-C24
- **W5-S02** HyPoradise: An Open Baseline for Generative Speech Recognition with Large Language Models (full text v2) (peer_reviewed, 2023-10-16). https://arxiv.org/html/2309.15701  Cited as: W5-C01, W5-C02, W5-C03, W5-C04
- **W5-S03** Revisiting ASR Error Correction with Specialized Models (Gu et al., Apple) (preprint, 2026-03-16). https://arxiv.org/html/2405.15216  Cited as: W5-C12, W5-C13, W5-C14, W5-C16, W5-C17, W5-C18
- **W5-S04** FastCorrect: Fast Error Correction with Edit Alignment for Automatic Speech Recognition (preprint, 2021-05-09). https://arxiv.org/abs/2105.03842  Cited as: W5-C19
- **W5-S05** SoftCorrect: Error Correction with Soft Detection for Automatic Speech Recognition (peer_reviewed, 2022-12-02). https://arxiv.org/abs/2212.01039  Cited as: W5-C21
- **W5-S07** ASR Error Correction using Large Language Models (full text v2) (preprint, 2025-01-18). https://arxiv.org/pdf/2409.09554v2  Cited as: W5-C05, W5-C06, W5-C09, W5-C07, W5-C08, W5-C10, W5-C11
- **W5-S08** FastCorrect 2: Fast Error Correction on Multiple Candidates for Automatic Speech Recognition (peer_reviewed, 2021-09-29). https://arxiv.org/abs/2109.14420  Cited as: W5-C20
- **W5-S09** Dictate messages and documents on Mac - Apple Support (macOS 27) (docs, undated). https://support.apple.com/en-ca/guide/mac-help/mh40584/mac  Cited as: W5-C27
- **W5-S10** Technical challenges and breakthroughs behind Flow (Wispr Flow engineering blog) (vendor, 2025-09-11). https://wisprflow.ai/post/technical-challenges  Cited as: W5-C28, W5-C29
- **W5-S11** StreamCorrect: Self-Supervised Error Correction for Real-Time ASR with Offline Recognizers (peer_reviewed, 2026-10). https://aclanthology.org/2026.emnlp-industry.142.pdf  Cited as: W5-C25, W5-C22, W5-C23, W5-C24, W5-C26
- **W5-S12** Learn from specific documents (Dragon 15 Professional Individual help) (docs, 2018-06-18). https://www.nuance.com/products/help/dragon15/dragon-for-pc/enx/professionalindividual/Content/DialogBoxes/addwords/add_words_from_docs_dlg.htm  Cited as: W5-C30
- **W6-S01** A post-processing system to yield reduced word error rates: Recognizer Output Voting Error Reduction (ROVER) (peer_reviewed, 1997). https://people.csail.mit.edu/joe/sctk-1.2/doc/rover/rover.htm  Cited as: W6-C01, W6-C03, W6-C02, W6-C25, W6-C22
- **W6-S02** Fast Entropy-Based Methods of Word-Level Confidence Estimation for End-To-End Automatic Speech Recognition (preprint, 2022-12-16). https://arxiv.org/html/2212.08703v1  Cited as: W6-C09, W6-C08, W6-C10, W6-C11, W6-C12
- **W6-S03** Add token-level confidence scores (ys_probs) for offline transducer models (sherpa-onnx PR #2843) (official_repo, 2025-12-01). https://github.com/k2-fsa/sherpa-onnx/pull/2843  Cited as: W6-C15
- **W6-S04** sherpa-onnx v1.13.8 offline-transducer-greedy-search-nemo-decoder.cc (code, undated). https://raw.githubusercontent.com/k2-fsa/sherpa-onnx/v1.13.8/sherpa-onnx/csrc/offline-transducer-greedy-search-nemo-decoder.cc  Cited as: W6-C13
- **W6-S05** sherpa-onnx v1.13.8 offline-recognizer-transducer-nemo-impl.h (code, undated). https://raw.githubusercontent.com/k2-fsa/sherpa-onnx/v1.13.8/sherpa-onnx/csrc/offline-recognizer-transducer-nemo-impl.h  Cited as: W6-C16
- **W6-S06** sherpa-onnx-go-linux v1.13.8 sherpa_onnx.go (Go binding used by dictatr) (code, undated). /home/waffle/go/pkg/mod/github.com/k2-fsa/sherpa-onnx-go-linux@v1.13.8/sherpa_onnx.go  Cited as: W6-C14, W6-C24
- **W6-S07** Cross-site and intra-site ASR system combination: comparisons on lattice and 1-best methods (peer_reviewed, 2007). https://www-i6.informatik.rwth-aachen.de/publications/download/371/HoffmeisterBj%7Bo%7DrnHillardDustinHahnStefanSchl%7Bu%7DterRalfOstendorfMariNeyHermann--CROSS-SITEANDINTRA-SITEASRSYSTEMCOMBINATIONCOMPARISONSONLATTICEAND1-BESTMETHODS--2007.pdf  Cited as: W6-C07, W6-C23
- **W6-S08** Deliberation Model Based Two-Pass End-to-End Speech Recognition (preprint, 2020-03-17). https://arxiv.org/abs/2003.07962  Cited as: W6-C19, W6-C20
- **W6-S09** Towards interfacing large language models with ASR systems using confidence measures and prompting (preprint, 2024-07-31). https://arxiv.org/html/2407.21414v1  Cited as: W6-C29, W6-C17, W6-C18
- **W6-S10** Evaluating Open-Source ASR Systems: Performance Across Diverse Audio Conditions and Error Correction Methods (peer_reviewed, 2025-01). https://aclanthology.org/2025.coling-main.336.pdf  Cited as: W6-C30
- **W6-S11** Bridging the gap between streaming and non-streaming ASR systems by distilling ensembles of CTC and RNN-T models (preprint, 2021-04-25). https://arxiv.org/html/2104.14346  Cited as: W6-C04, W6-C27, W6-C28
- **W6-S12** ASR Language Modeling and Customization (NeMo-Speech docs, Confidence Estimation section) (docs, undated). https://docs.nvidia.com/nemo/speech/latest/asr/asr_language_modeling_and_customization.html  Cited as: W6-C31
- **W6-S13** Theoretical Analysis of Diversity in an Ensemble of Automatic Speech Recognition Systems (peer_reviewed, 2014-03). https://sail.usc.edu/publications/files/diverse_asr_ensemble_taslp2014.pdf  Cited as: W6-C05, W6-C26, W6-C06
- **W6-S14** Two-Pass End-to-End Speech Recognition (peer_reviewed, 2019). https://www.isca-archive.org/interspeech_2019/sainath19_interspeech.html  Cited as: W6-C21
- **W7-S01** NeMo Inverse Text Normalization: From Development To Production (preprint, 2021-04-11). https://arxiv.org/pdf/2104.05055  Cited as: W7-C01, W7-C27, W7-C03, W7-C02, W7-C04, W7-C05
- **W7-S02** Tamka speech model benchmark (docs/benchmark.md) (code, 2026-10-24). https://github.com/piedol/tamka/blob/main/docs/benchmark.md  Cited as: W7-C30, W7-C29, W7-C15, W7-C14, W7-C28
- **W7-S03** (Open) ASR Leaderboard: Towards Reproducible and Transparent Multilingual and Long-Form Speech Recognition Evaluation (preprint, 2026-03-30). https://arxiv.org/html/2510.06961  Cited as: W7-C16, W7-C22, W7-C23
- **W7-S04** sherpa-onnx inverse-text-normalization-online-asr.py example (official_repo, 2024). https://github.com/k2-fsa/sherpa-onnx/blob/master/python-api-examples/inverse-text-normalization-online-asr.py  Cited as: W7-C07
- **W7-S05** What is lost in Normalization? Exploring Pitfalls in Multilingual ASR Model Evaluations (peer_reviewed, 2024-11-09). https://arxiv.org/html/2409.02449v4  Cited as: W7-C19
- **W7-S06** End-to-End Speech Recognition and Disfluency Removal (peer_reviewed, 2020-11). https://aclanthology.org/2020.findings-emnlp.186.pdf  Cited as: W7-C25, W7-C26, W7-C24
- **W7-S07** Style-agnostic evaluation of ASR using multiple reference transcripts (preprint, 2024-12-10). https://arxiv.org/abs/2412.07937  Cited as: W7-C20
- **W7-S08** WeTextProcessing: rule-based TN and ITN (official_repo, undated). https://github.com/wenet-e2e/WeTextProcessing  Cited as: W7-C06
- **W7-S09** End-to-end Joint Punctuated and Normalized ASR with a Limited Amount of Punctuated Training Data (preprint, 2025-07-21). https://arxiv.org/html/2311.17741v3  Cited as: W7-C10, W7-C09, W7-C11, W7-C12, W7-C13
- **W7-S10** Earnings-21: A Practical Benchmark for ASR in the Wild (preprint, 2021-04-22). https://arxiv.org/abs/2104.11348  Cited as: W7-C21
- **W7-S11** Whisper EnglishTextNormalizer source (whisper/normalizers/english.py) (official_repo, undated). https://github.com/openai/whisper/blob/main/whisper/normalizers/english.py  Cited as: W7-C17, W7-C18
- **W7-S13** sherpa-onnx v1.13.8 offline_recognizer.py (rule_fsts/rule_fars docstring) (official_repo, undated). https://github.com/k2-fsa/sherpa-onnx/blob/v1.13.8/sherpa-onnx/python/sherpa_onnx/offline_recognizer.py  Cited as: W7-C08
- **W8-S01** How bad are artifacts?: Analyzing the impact of speech enhancement errors on ASR (peer_reviewed, 2022-03-30). https://arxiv.org/html/2201.06685v2  Cited as: W8-C01, W8-C02, W8-C03, W8-C04
- **W8-S02** When De-noising Hurts: A Systematic Study of Speech Enhancement Effects on Modern Medical ASR Systems (preprint, 2025-12-19). https://arxiv.org/html/2512.17562  Cited as: W8-C05, W8-C06, W8-C07, W8-C08
- **W8-S03** A Comparative Study of Noise Effects, VAD, and ASR Methods in Speech Recognition (peer_reviewed, 2026-04). https://icaiit.org/proceedings/14th_ICAIIT_2/3-4-ICAIIT_2026_14%282%29.pdf  Cited as: W8-C11, W8-C13, W8-C12, W8-C25
- **W8-S04** Restoration of Clipped Signals with Application to Speech Recognition (peer_reviewed, 2013-08). https://www.isca-archive.org/interspeech_2013/maymon13b_interspeech.pdf  Cited as: W8-C18, W8-C17
- **W8-S05** Effect of noise suppression losses on speech distortion and ASR performance (peer_reviewed, 2021-11-23). https://arxiv.org/abs/2111.11606  Cited as: W8-C09, W8-C10
- **W8-S06** Speech recognition in adverse conditions: synthetic transformations and real environmental noise (peer_reviewed, 2026-04-10). https://link.springer.com/article/10.1186/s13636-026-00458-1  Cited as: W8-C15, W8-C16
- **W8-S07** NeMo speech_to_text_buffered_infer_rnnt.py (buffered RNNT/TDT inference) (official_repo, undated). https://github.com/NVIDIA-NeMo/Speech/blob/main/examples/asr/asr_chunked_inference/rnnt/speech_to_text_buffered_infer_rnnt.py  Cited as: W8-C21, W8-C22, W8-C23
- **W8-S09** Does Recording Hardware Matter for Clinical Speech Recognition? Evaluating ASR Performance Across Consumer Devices (preprint, 2026-05-22). https://www.medrxiv.org/content/10.64898/2026.05.19.26353590v1.full.pdf  Cited as: W8-C26, W8-C27, W8-C28
- **W8-S10** Where Speech Enhancement Hurts Recognition: An Inference Time Polar Projection Diagnosis (preprint, 2026-09-28). https://arxiv.org/abs/2607.11157  Cited as: W8-C14
- **W8-S12** ibm-granite/granite-speech-4.1-2b discussion #9: Is peak/loudness normalisation needed for quiet audio segments? (forum, undated). https://huggingface.co/ibm-granite/granite-speech-4.1-2b/discussions/9  Cited as: W8-C19
- **W9-S01** Thread management | onnxruntime (docs, undated). https://onnxruntime.ai/docs/performance/tune-performance/threading.html  Cited as: W9-C02, W9-C03, W9-C04, W9-C01
- **W9-S02** Quantize ONNX models | onnxruntime (docs, undated). https://onnxruntime.ai/docs/performance/model-optimizations/quantization.html  Cited as: W9-C06, W9-C07, W9-C08, W9-C10
- **W9-S03** Graph optimizations | onnxruntime (docs, undated). https://onnxruntime.ai/docs/performance/model-optimizations/graph-optimizations.html  Cited as: W9-C31, W9-C32
- **W9-S05** KoljaB/sherpa-onnx-cpu-tuning: Experimental sherpa-ONNX CPU session tuning (code, 2026-09-18). https://github.com/KoljaB/sherpa-onnx-cpu-tuning  Cited as: W9-C26, W9-C28, W9-C25
- **W9-S06** sherpa-onnx-nemo-parakeet-tdt-0.6b-v2-int8 (English) — sherpa documentation (docs, undated). https://k2-fsa.github.io/sherpa/onnx/pretrained_models/offline-transducer/nemo/parakeet-tdt-0.6b-v2.html  Cited as: W9-C29, W9-C33
- **W9-S07** nvidia/parakeet-unified-en-0.6b model card (official_repo, 2026-04-07). https://huggingface.co/nvidia/parakeet-unified-en-0.6b  Cited as: W9-C23, W9-C20, W9-C21, W9-C22
- **W9-S08** [Feature Request] Add option to configure ONNX Runtime CPU Memory Arena · Issue #3032 · k2-fsa/sherpa-onnx (forum, 2026-01-12). https://github.com/k2-fsa/sherpa-onnx/issues/3032  Cited as: W9-C37, W9-C38
- **W9-S09** Stateful Conformer with Cache-based Inference for Streaming Automatic Speech Recognition (preprint, 2024-01-11). https://arxiv.org/html/2312.17279v2  Cited as: W9-C15, W9-C16, W9-C17, W9-C18, W9-C19
- **W9-S10** Add FAQ: reduce memory usage after decoding long audio files · Pull Request #853 · k2-fsa/sherpa (official_repo, 2026-10-30). https://github.com/k2-fsa/sherpa/pull/853  Cited as: W9-C39, W9-C05
- **W9-S11** x86-64: tier v4 (VNNI) measures slower than tier v3 (AVX2) on Zen 4 · Issue #16 · Mumcord/rnnoise-rs (forum, 2026-11-01). https://github.com/Mumcord/rnnoise-rs/issues/16  Cited as: W9-C11, W9-C12
- **W9-S12** [BUG] Offline recognizer retains ~2x its decode working set after repeated decode (CPU memory arena / memory pattern) · Issue #4138 (forum, 2026-10-29). https://github.com/k2-fsa/sherpa-onnx/issues/4138  Cited as: W9-C34, W9-C35, W9-C40, W9-C36
- **W9-S13** onnxruntime backends keep all --cpu-threads busy for seconds after a transcript (thread spinning) · Issue #135 (forum, 2026-10). https://github.com/OHF-Voice/wyoming-faster-whisper/issues/135  Cited as: W9-C30
- **W9-S14** Release Parakeet TDT 0.6B v3 weight-only int8 (sherpa-onnx) · oldcai/LazyTyper-releases (code, undated). https://github.com/oldcai/LazyTyper-releases/releases/tag/parakeet-tdt-0.6b-v3-q8w-v1  Cited as: W9-C14
- **W9-S15** [Performance] INT8 quantized model run slower than FP32 model · Issue #20052 · microsoft/onnxruntime (forum, undated). https://github.com/microsoft/onnxruntime/issues/20052  Cited as: W9-C13
- **W9-S16** Fix buffered streaming for NeMo Parakeet Unified · Pull Request #4133 · k2-fsa/sherpa-onnx (official_repo, 2026-10). https://github.com/k2-fsa/sherpa-onnx/pull/4133  Cited as: W9-C24
- **W10-S01** Whisper.cpp 1.8.3 Delivers A "12x Performance Boost" With Integrated Graphics (blog, 2026-01-15). https://www.phoronix.com/news/Whisper-cpp-1.8.3-12x-Perf  Cited as: W10-C01
- **W10-S02** Vitis AI Execution Provider | onnxruntime (docs, undated). https://onnxruntime.ai/docs/execution-providers/Vitis-AI-ExecutionProvider.html  Cited as: W10-C09
- **W10-S03** Is this expected that CoreML is slower than CPU by using FireRedASR in MacOS 26.0.1 (m2) ? (forum, 2025-12-18). https://github.com/k2-fsa/sherpa-onnx/issues/2910  Cited as: W10-C26
- **W10-S04** inference is low with directml (forum, 2025-07-07). https://github.com/k2-fsa/sherpa-onnx/issues/2355  Cited as: W10-C27
- **W10-S05** parakeet-rs 0.4.3 src/execution.rs (code, undated). https://docs.rs/crate/parakeet-rs/0.4.3/source/src/execution.rs  Cited as: W10-C22
- **W10-S06** Linux: run Parakeet on the GPU through parakeet.cpp and Vulkan (forum, 2026-10-16). https://github.com/watzon/sayso/issues/25  Cited as: W10-C02, W10-C03, W10-C05, W10-C28, W10-C04
- **W10-S07** [Feature]: Add gfx1103 (Phoenix/HawkPoint APU) support (forum, 2026-04-09). https://github.com/ROCm/MIOpen/issues/3954  Cited as: W10-C18, W10-C19
- **W10-S08** Unlocking On-Device ASR with Whisper on Ryzen AI NPUs (vendor, 2025-09-29). https://www.amd.com/en/developer/resources/technical-articles/2025/unlocking-on-device-asr-with-whisper-on-ryzen-ai-npus.html  Cited as: W10-C11, W10-C12, W10-C17, W10-C13
- **W10-S09** whisper-xdna: Whisper encoder on the AMD XDNA1 NPU (Ryzen AI, Phoenix) under Linux (code, undated). https://github.com/felipe-NR/whisper-xdna  Cited as: W10-C15, W10-C30
- **W10-S10** Ryzen AI 1.7.0 clean install on Phoenix/Hawk Point still fails in quicktest, OGA, and Stable Diffusion with Vitis AI / runtime errors (forum, 2026-03-18). https://github.com/amd/RyzenAI-SW/issues/350  Cited as: W10-C16, W10-C31
- **W10-S11** Linux Installation Instructions — Ryzen AI Software 1.9.0 documentation (docs, undated). https://ryzenai.docs.amd.com/en/main/linux.html  Cited as: W10-C10
- **W10-S12** Windows - DirectML | onnxruntime (docs, undated). https://onnxruntime.ai/docs/execution-providers/DirectML-ExecutionProvider.html  Cited as: W10-C23, W10-C24
- **W10-S14** Install MIGraphX — AMD ROCm AI Ecosystem (docs, undated). https://rocm.docs.amd.com/projects/ai-ecosystem/en/latest/inference/migraphx.html  Cited as: W10-C20
- **W10-S15** AMD GPU NPU Setup · microsoft/onnxruntime Discussion #25139 (forum, 2026-09-30). https://github.com/microsoft/onnxruntime/discussions/25139  Cited as: W10-C21
- **W11-S01** Quantizing Whisper: How Design Choices Affect ASR Performance (preprint, 2026-05-20). https://arxiv.org/html/2511.08093v2  Cited as: W11-C10, W11-C28
- **W11-S02** Quantize ONNX Models (ONNX Runtime docs) (docs, undated). https://onnxruntime.ai/docs/performance/model-optimizations/quantization.html  Cited as: W11-C09, W11-C07, W11-C08
- **W11-S03** blank penalty 기본 0.5, 마이크 장치 확인·입력 이상 경고 (nineouting-stt PR #6) (code, 2026-10-14). https://github.com/nineOuting/nineouting-stt/pull/6  Cited as: W11-C23, W11-C24
- **W11-S04** sherpa-onnx offline-transducer-greedy-search-nemo-decoder.cc (master) (official_repo, undated). https://raw.githubusercontent.com/k2-fsa/sherpa-onnx/master/sherpa-onnx/csrc/offline-transducer-greedy-search-nemo-decoder.cc  Cited as: W11-C19, W11-C20
- **W11-S05** ONNX Runtime v1.30.0 release notes (official_repo, undated). https://github.com/microsoft/onnxruntime/releases/tag/v1.30.0  Cited as: W11-C17
- **W11-S07** Run Parakeet v3 in full precision: its int8 encoder drops sentences (WordFlow PR #88) (code, 2026-10-28). https://github.com/Duke242/wordflow/pull/88  Cited as: W11-C05, W11-C06, W11-C18, W11-C26, W11-C27
- **W11-S08** zelenye/parakeet-tdt-0.6b-v3-cpu-int8 (model card) (code, undated). https://huggingface.co/zelenye/parakeet-tdt-0.6b-v3-cpu-int8  Cited as: W11-C03, W11-C04
- **W11-S09** Replace dynamic INT8 Parakeet CPU artifacts with 4-bit weight-only quantization (Vesper issue #251) (forum, 2026-10-21). https://github.com/rahulsharmavishwakarma/vesper/issues/251  Cited as: W11-C01, W11-C02, W11-C13, W11-C14
- **W11-S10** Parakeet TDT greedy decoding ignores max_symbols_per_step: unbounded token repeats on one encoder frame (transformers #49388) (forum, 2026-10-07). https://github.com/huggingface/transformers/issues/49388  Cited as: W11-C22
- **W11-S12** 4-bit Conformer with Native Quantization Aware Training for Speech Recognition (peer_reviewed, 2022-03). https://arxiv.org/pdf/2203.15952  Cited as: W11-C11, W11-C16
- **W12-S01** Damage Control During Domain Adaptation for Transducer Based Automatic Speech Recognition (peer_reviewed, 2022-10-06). https://arxiv.org/pdf/2210.03255  Cited as: W12-C03, W12-C04, W12-C02, W12-C01, W12-C05, W12-C06, W12-C07, W12-C21
- **W12-S02** Text-only domain adaptation for end-to-end ASR using integrated text-to-mel-spectrogram generator (preprint, 2023-02-27). https://arxiv.org/html/2302.14036  Cited as: W12-C15, W12-C16, W12-C17, W12-C18, W12-C19, W12-C20, W12-C25
- **W12-S03** Internal Language Model Adaptation with Text-Only Data for End-to-End Speech Recognition (preprint, 2021-10-06). https://arxiv.org/abs/2110.05354  Cited as: W12-C26, W12-C27, W12-C28
- **W12-S04** Personalizing ASR for Dysarthric and Accented Speech with Limited Data (preprint, 2019-07-31). https://arxiv.org/abs/1907.13511  Cited as: W12-C09, W12-C10
- **W12-S05** Personalization of End-to-end Speech Recognition On Mobile Devices For Named Entities (preprint, 2019-12-14). https://arxiv.org/abs/1912.09251  Cited as: W12-C30, W12-C29
- **W12-S06** Robust Continuous On-device Personalization for Automatic Speech Recognition (peer_reviewed, 2021-08). https://www.isca-archive.org/interspeech_2021/sim21_interspeech.pdf  Cited as: W12-C34, W12-C31, W12-C32, W12-C36, W12-C35, W12-C37, W12-C33
- **W12-S07** sherpa-onnx scripts/nemo/parakeet-tdt-0.6b-v3/export_onnx.py (official_repo, 2025). https://raw.githubusercontent.com/k2-fsa/sherpa-onnx/master/scripts/nemo/parakeet-tdt-0.6b-v3/export_onnx.py  Cited as: W12-C23, W12-C24
- **W12-S08** Adapter Components — NVIDIA NeMo Framework User Guide (docs, undated). https://docs.nvidia.com/nemo-framework/user-guide/latest/nemotoolkit/core/adapters/components.html  Cited as: W12-C22
- **W12-S09** Unintended Memorization in Large ASR Models, and How to Mitigate It (preprint, 2023-10-18). https://arxiv.org/abs/2310.11739  Cited as: W12-C38, W12-C42
- **W12-S10** Residual Adapters for Parameter-Efficient ASR Adaptation to Atypical and Accented Speech (preprint, 2021-09-14). https://arxiv.org/abs/2109.06952  Cited as: W12-C08
- **W12-S11** Fine-tuning Parakeet-TDT for Dysarthric Speech Recognition in the Speech Accessibility Project Challenge (peer_reviewed, 2025-08). https://www.isca-archive.org/interspeech_2025/takahashi25_interspeech.pdf  Cited as: W12-C12, W12-C11, W12-C13
- **W12-S12** An Investigation Into On-device Personalization of End-to-end Automatic Speech Recognition Models (preprint, 2019-09). https://arxiv.org/abs/1909.06678  Cited as: W12-C39
- **W12-S13** Updating Only Encoders Prevents Catastrophic Forgetting of End-to-End ASR Models (preprint, 2022-07). https://arxiv.org/abs/2207.00216  Cited as: W12-C40
- **W12-S14** Canary-1B-v2 & Parakeet-TDT-0.6B-v3: Efficient and High-Performance Models for Multilingual ASR and AST (preprint, 2025-09). https://arxiv.org/html/2509.14128v1  Cited as: W12-C41
- **W13-S01** Teach Flow your words with the dictionary | Wispr Flow Help Center (docs, 2026-10). https://docs.wisprflow.ai/articles/4052411709-teach-flow-your-words-with-the-dictionary  Cited as: W13-C27
- **W13-S02** Context Awareness | Wispr Flow Help Center (docs, 2026-11). https://docs.wisprflow.ai/articles/4678293671-feature-context-awareness  Cited as: W13-C28, W13-C29
- **W13-S03** Auto Cleanup: control how much Flow edits your dictation | Wispr Flow Help Center (docs, 2026-10). https://docs.wisprflow.ai/articles/4283510616-auto-cleanup-control-how-much-flow-edits-your-dictation-beta  Cited as: W13-C30
- **W13-S04** cjpais/Handy README (official_repo, undated). https://github.com/cjpais/Handy  Cited as: W13-C01
- **W13-S05** feat: add deterministic Word Replacements (exact find & replace) for transcripts #1533 (code, 2026-06-21). https://github.com/cjpais/Handy/pull/1533  Cited as: W13-C02, W13-C03
- **W13-S06** Global Dictation with Speech-to-Text (blog, 2026-10-25). https://hedwards.dev/global-dictation-stt/  Cited as: W13-C06, W13-C04, W13-C05, W13-C07
- **W13-S07** Add opt-in microphone pre-roll so the first words after the hotkey are not lost #1497 (code, 2026-10-05). https://github.com/TypeWhisper/typewhisper-mac/pull/1497  Cited as: W13-C21, W13-C20, W13-C19
- **W13-S08** Hex (Rust) docs/features/dictation.md (official_repo, 2026-11). https://github.com/anomalyco/hex/blob/dev/docs/features/dictation.md  Cited as: W13-C11, W13-C12, W13-C10, W13-C13, W13-C16, W13-C17, W13-C18, W13-C14, W13-C15
- **W13-S09** kitlangton/Hex CHANGELOG.md (official_repo, undated). https://github.com/kitlangton/Hex/blob/main/CHANGELOG.md  Cited as: W13-C08, W13-C09
- **W13-S10** Dictionary corrections run after LLM post-processing, so the LLM rewrites misrecognitions before corrections can match #1418 (forum, 2026-09-28). https://github.com/TypeWhisper/typewhisper-mac/issues/1418  Cited as: W13-C25, W13-C22, W13-C23, W13-C24
- **W13-S11** Learn from sent e-mails (Dragon Professional Individual help) (docs, undated). https://www.nuance.com/products/help/dragon/dragon-for-pc/enx/professionalindividual/main/Content/DialogBoxes/addcontacts/acw_start.htm  Cited as: W13-C31
- **W13-S13** Dictionary Auto Learn - VoiceInk Docs (docs, undated). https://tryvoiceink.com/docs/auto-learn-dictionary  Cited as: W13-C33
- **W13-S14** Super - Superwhisper (docs, undated). https://superwhisper.com/docs/modes/super  Cited as: W13-C34
- **W14-S01** Creating a custom vocabulary using a table - Amazon Transcribe (docs, undated). https://docs.aws.amazon.com/transcribe/latest/dg/custom-vocabulary-create-table.html  Cited as: W14-C01, W14-C02, W14-C03, W14-C04
- **W14-S02** Custom vocabularies - Amazon Transcribe (docs, undated). https://docs.aws.amazon.com/transcribe/latest/dg/custom-vocabulary.html  Cited as: W14-C05
- **W14-S03** Improve recognition accuracy with phrase list (docs, 2026-10-28). https://learn.microsoft.com/en-us/azure/ai-services/speech-service/improve-accuracy-phrase-list  Cited as: W14-C06, W14-C07
- **W14-S04** Display text format training data - Speech service (docs, 2026-01-30). https://learn.microsoft.com/en-us/azure/ai-services/speech-service/how-to-custom-speech-display-text-format  Cited as: W14-C08, W14-C09, W14-C11
- **W14-S05** Keyterm Prompting - Deepgram Docs (docs, undated). https://developers.deepgram.com/docs/keyterm  Cited as: W14-C12, W14-C13, W14-C15, W14-C14
- **W14-S06** Find and Replace - Deepgram Docs (docs, undated). https://developers.deepgram.com/docs/find-and-replace  Cited as: W14-C16
- **W14-S07** Keywords - Deepgram Docs (docs, undated). https://developers.deepgram.com/docs/keywords  Cited as: W14-C17
- **W14-S08** Model adaptation - Cloud Speech-to-Text (docs, undated). https://cloud.google.com/speech-to-text/docs/adaptation-model  Cited as: W14-C18, W14-C19, W14-C21, W14-C20
- **W14-S09** Custom Spelling - AssemblyAI Docs (docs, undated). https://www.assemblyai.com/docs/pre-recorded-audio/correct-spelling-of-terms.md  Cited as: W14-C22
- **W14-S10** Prompting and Keyterms - AssemblyAI Docs (docs, undated). https://www.assemblyai.com/docs/pre-recorded-audio/keyterms-prompting  Cited as: W14-C23, W14-C27
- **W14-S11** Vocabulary Editor dialog box - Dragon Professional Group help (docs, undated). https://www.nuance.com/products/help/dragon/dragon-for-pc/enx/professionalgroup/main/Content/DialogBoxes/vocs/voc_editor_dlg.htm  Cited as: W14-C24, W14-C25
- **W14-S13** Training and testing datasets - Speech service (docs, undated). https://learn.microsoft.com/en-us/azure/ai-services/speech-service/how-to-custom-speech-test-and-train  Cited as: W14-C28
- **W15-S01** Commands for dictating text on Mac - Apple Support (docs, undated). https://support.apple.com/guide/mac-help/commands-for-dictating-text-on-mac-mh40695/mac  Cited as: W15-C01, W15-C02, W15-C03, W15-C04
- **W15-S02** Use voice typing to talk instead of type on your PC (docs, undated). https://support.microsoft.com/en-us/accessibility/windows/use-voice-typing-to-talk-instead-of-type-on-your-pc  Cited as: W15-C05, W15-C06, W15-C07
- **W15-S03** talonhub/community: Voice command set for Talon, community-supported (official_repo, undated). https://github.com/talonhub/community  Cited as: W15-C09, W15-C11, W15-C10
- **W15-S04** Auto-Formatting dialog box (Dragon for PC help) (docs, undated). https://www.nuance.com/products/help/dragon/dragon-for-pc/enx/dps/main/Content/DialogBoxes/options/options_dialog_formatting_tab.htm  Cited as: W15-C20, W15-C17, W15-C22, W15-C21, W15-C18, W15-C19
- **W15-S05** Dictating numbers (Dragon Professional Group help) (docs, undated). https://www.nuance.com/products/help/dragon/dragon-for-pc/enx/professionalgroup/main/Content/Dictation/dictating_numbers.htm  Cited as: W15-C23
- **W15-S06** Default commands · Talon (docs, undated). https://talonvoice.com/docs/reference/voice-control.html  Cited as: W15-C12
- **W15-S07** When ending a sentence while dictating, I... - Apple Community (forum, undated). https://discussions.apple.com/thread/250881138  Cited as: W15-C29
- **W15-S08** Type with your voice - Android phone & tablet - Gboard Help (docs, undated). https://support.google.com/gboard/answer/2781851?hl=en&co=GENIE.Platform%3DAndroid  Cited as: W15-C08
- **W15-S09** Serenade | Code with voice (docs) (docs, undated). https://serenade.ai/docs/  Cited as: W15-C24, W15-C26, W15-C25
- **W15-S10** Voice commands "new line" / "new paragraph" inject a stray "." or nothing instead of a line break · Issue #955 · VocaHQ/vocalinux (forum, 2026-10-15). https://github.com/VocaHQ/vocalinux/issues/955  Cited as: W15-C27, W15-C28
- **W15-S11** Getting Started With Dictation Mode – Ataraxy (blog, 2022-05-03). https://tararoys.github.io/Getting-Started-With-Dictation-Mode.html  Cited as: W15-C15, W15-C16
- **W15-S12** Basic Usage | Talon Community Wiki (docs, undated). https://talon.wiki/Basic%20Usage/basic_usage/  Cited as: W15-C13, W15-C14
- **W15-S14** How to setup Flow Styles (vendor, undated). https://docs.wisprflow.ai/articles/2368263928-how-to-setup-flow-styles  Cited as: W15-C30
- **W16-S01** Teach Flow your words with the dictionary (Wispr Flow Help Center) (docs, 2026-10). https://docs.wisprflow.ai/articles/4052411709-teach-flow-your-words-with-the-dictionary  Cited as: W16-C04, W16-C01, W16-C02, W16-C03
- **W16-S04** About improving accuracy (Dragon Professional Group help) (docs, undated). https://www.nuance.com/products/help/dragon/dragon-for-pc/enx/professionalgroup/main/Content/Accuracy/about_improving_accuracy.htm  Cited as: W16-C05, W16-C07
- **W16-S06** Personalization of End-to-end Speech Recognition On Mobile Devices For Named Entities (preprint, 2019-12-14). https://arxiv.org/abs/1912.09251  Cited as: W16-C11, W16-C12, W16-C13, W16-C25
- **W16-S07** Statistical Testing on ASR Performance via Blockwise Bootstrap (preprint, 2019-12-19). https://arxiv.org/abs/1912.09508  Cited as: W16-C19
- **W16-S09** High Quality Agreement-Based Semi-Supervised Training Data for Acoustic Modeling (peer_reviewed, 2016). https://static.googleusercontent.com/media/research.google.com/en//pubs/archive/45770.pdf  Cited as: W16-C26, W16-C27, W16-C28, W16-C29
- **W16-S10** sc_stats - SCLITE's Statistical System Comparison Program (NIST SCTK docs) (official_repo, undated). https://github.com/usnistgov/SCTK/blob/master/doc/sc_stats.htm  Cited as: W16-C20
- **W16-S12** How to measure transcription accuracy and evaluate speech recognition models (vendor, 2026-10-13). https://www.assemblyai.com/blog/how-to-evaluate-speech-recognition-models  Cited as: W16-C21, W16-C22, W16-C23, W16-C24
- **W16-S13** Bootstrap Estimates for Confidence Intervals in ASR Performance Evaluation (peer_reviewed, 2004). http://www-i6.informatik.rwth-aachen.de/PostScript/InterneArbeiten/Bisani_BootstrapEstimatesForConfidenceIntervalsInASRPerformanceEvaluation_ICASSP_2004.pdf  Cited as: W16-C16, W16-C17, W16-C18
- **W16-S14** Dictation: hold or double tap to talk, pasted where you type (PR #16, scrawl-macos15) (code, undated). https://github.com/vardelabs/scrawl-macos15/pull/16  Cited as: W16-C08
- **W16-S15** Terminal view doesn't expose AXTextArea - breaks accessibility-based dictation tools (Willow Voice) (forum, undated). https://github.com/manaflow-ai/cmux/issues/4953  Cited as: W16-C09
- **W17-S01** NeMo speech_to_text_buffered_infer_rnnt.py (buffered RNNT/TDT inference, merge_algo middle|lcs|tdt) (official_repo, undated). https://raw.githubusercontent.com/NVIDIA-NeMo/Speech/main/examples/asr/asr_chunked_inference/rnnt/speech_to_text_buffered_infer_rnnt.py  Cited as: W17-C01
- **W17-S02** VADOI: Voice-Activity-Detection Overlapping Inference For End-to-end Long-form Speech Recognition (preprint, 2022-02-22). https://arxiv.org/abs/2202.10593  Cited as: W17-C08
- **W17-S03** Making automatic speech recognition work on large files with Wav2Vec2 in Transformers (blog, 2022-02-01). https://huggingface.co/blog/asr-chunking  Cited as: W17-C09
- **W17-S04** A Comparison of End-to-End Models for Long-Form Speech Recognition (preprint, 2019-11-06). https://arxiv.org/html/1911.02242  Cited as: W17-C05, W17-C06, W17-C07, W17-C15, W17-C11
- **W17-S06** WhisperX: Time-Accurate Speech Transcription of Long-Form Audio (v2 HTML) (preprint, 2023-07-11). https://arxiv.org/html/2303.00747  Cited as: W17-C12, W17-C24
- **W17-S07** silero-vad utils_vad.py (get_speech_timestamps, VADIterator) (code, undated). https://raw.githubusercontent.com/snakers4/silero-vad/master/src/silero_vad/utils_vad.py  Cited as: W17-C20, W17-C30, W17-C13
- **W17-S08** Conformer-1: Robust ASR via Large-Scale Semisupervised Bootstrapping (preprint, 2024-04-12). https://arxiv.org/html/2404.07341  Cited as: W17-C27, W17-C10
- **W17-S09** Aligner-Encoders: Self-Attention Transformers Can Be Self-Transducers (preprint, 2025-02-06). https://arxiv.org/html/2502.05232  Cited as: W17-C14, W17-C26
- **W17-S10** NeMo tutorial: Buffered Transducer evaluation with Longest Common Subsequence Merge (official_repo, undated). https://raw.githubusercontent.com/NVIDIA/NeMo/main/tutorials/asr/Buffered_Transducer_Inference_with_LCS_Merge.ipynb  Cited as: W17-C04, W17-C03, W17-C23, W17-C22
- **W17-S11** sherpa-onnx C API: SherpaOnnxOfflineRecognizerResult Struct Reference (docs, undated). https://k2-fsa.github.io/sherpa/onnx/c-api/html/structSherpaOnnxOfflineRecognizerResult.html  Cited as: W17-C16, W17-C17
- **W17-S12** Word Level Timestamp Generation for Automatic Speech Recognition and Translation (preprint, 2025-05-21). https://arxiv.org/html/2505.15646  Cited as: W17-C18, W17-C19
- **W17-S15** Pad VAD regions by 0.2 s to keep soft first words (scriptrs PR #27) (code, undated). https://github.com/avencera/scriptrs/pull/27  Cited as: W17-C21, W17-C28
