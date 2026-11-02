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
