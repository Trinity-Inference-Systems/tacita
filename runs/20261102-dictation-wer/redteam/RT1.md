# RT1 red team: sections 1 (Summary), 2 (errors), 3 (vocabulary), 4 (homophones)

Scope: `report.md` §1–§4, checked against `sections/12-plan.claims.jsonl`, `brief.md`, and the local evidence files the L1 claims cite (`_local/census.md`, `_local/census.py`, `_local/probes.md`, `_local/probe/main.go`). Some findings use repo facts the ledger does not hold yet. Each of those names the file and line, and the fix asks for a new L1 claim. Local checks were run with the census uv environment (`cmudict`, `wordfreq`, `whisper_normalizer`).

Severity counts: 6 high, 17 medium, 2 low.

---

1. **HIGH: the "24 read dictations" are stitched FLEURS clips, not dictatr's own dictations, and they overlap the FLEURS set**
   - Location: §1.1 "Few techniques are measured on dictatr's own dictations"; §2.1 "The same ordering holds on the two read sets"; §3.1 "FLEURS shows the same shape"; §1.2 #1 "34.9% of read-dictation errors"; §4.1.
   - Problem: The report treats the dictation set as dictatr's own dictation speech, and treats it as a second read set that confirms FLEURS. `data/dictation-bench/dict/manifest.json` shows that each of the 24 items is 4 FLEURS clips joined with inserted pauses (`"sources": ["fleurs-0043.wav", ...]`, `"pauses": [...]`). All 96 source clips are in the 647-clip FLEURS manifest that the FLEURS census uses (checked: 96/96). `experiments/README.md:69` says it directly: "These dictations are read FLEURS sentences". So the two census columns share audio and text, and the "same shape" is not independent confirmation. The 34.9% rare-word share also describes FLEURS (Wikipedia-style) text, not the user's own vocabulary. That matters most for the lexicon recommendations: Schengen and kundalini come from FLEURS, not from the user.
   - Evidence: L1-C01 to L1-C03 quote only counts. Their source (`census.md:7,29`) names `stream0-dict-…` and `oracle-fleurs-…`. Neither the census nor the report says the sets overlap.
   - Fix: Add an L1 claim: "The 24-item dictation set is 96 FLEURS clips (a subset of the 647-clip FLEURS set) joined with inserted pauses [data/dictation-bench/dict/manifest.json; experiments/README.md:69]." Rename "read dictations" to "stitched FLEURS dictations (24 items, 96 FLEURS clips)" in §1.2 #1, §2.1, §3.1 and §4.1. Replace "The same ordering holds on the two read sets" with "The dictation set reuses 96 of the 647 FLEURS clips, so the two columns are not independent". In §1.1, change "dictatr's own dictations" to "real user dictations (none exist yet)". This makes top action 1 (build a personal test set) a precondition for the rare-word share, not only a statistics upgrade.

2. **HIGH: the 34.9% "rare/OOV" share includes scoring artefacts, and "a user lexicon targets about a third of errors" overstates what a lexicon can reach**
   - Location: §1.2 #1; §2.3 "Rare words (about a third of read errors)"; §2.6 #2 "This targets the largest class, about a third of read errors"; §3.1 "A user lexicon therefore targets about a third of dictation errors (inferred)".
   - Problem: `census.py:11,56-57,79,88` defines rare/OOV as "reference word not in CMUdict or wordfreq Zipf < 3". It is a frequency label, not "a word the user's vocabulary would hold". `census.md:3` says "Compounds are not merged, so WERs run slightly above wer_normalized.py (dictation 4.37%)". Per the census rules, the class includes:
     - tunafish → tuna (compound split; rare, Zipf 1.11)
     - eee → epc ("Eee PC" split)
     - km → kilometers (5 errors on FLEURS; a formatting/ITN mismatch)

     The 4.93% vs 4.37% gap is about (4.93 − 4.37) × 2,152 / 100 ≈ 12 of the 106 errors from compound splitting alone [INFERENCE: the word counts differ slightly between scorers]. Also, a lexicon only fixes words the user has listed. The report gives the class share as the target with no listing-rate caveat.
   - Evidence: L1-C02 and L1-C03 give class counts only. The class definition is in `census.md:3`, not in the ledger.
   - Fix: Add an L1 claim with the class definition and the compound caveat from `census.md:3`. Replace "targets about a third" with "is bounded above by about a third (rare/OOV 37 of 106). Some of these are compound and number-format scoring artefacts (tunafish→tuna, km→kilometers), and a lexicon reaches only the words the user lists (inferred)". Recount the class after merging compounds before using it as the planning number in §1.2 and §2.6.

3. **HIGH: §4.1's claim that the near-homophone share is mostly rare names contradicts the census definition and §2.3**
   - Location: §4.1 "Most of the 'near-homophone' share looks like rare names misheard as common words, which is a vocabulary problem (inferred) [L1-C05, L1-C23]."
   - Problem: `census.py:83-89` checks substitutions in this order: homophone, then near-homophone (both words in CMUdict, one phoneme apart), then rare/OOV. A name missing from CMUdict cannot be a near-homophone. schengen → shenzhen is classed rare/OOV (schengen is not in CMUdict). Re-running the classifier on the L1-C05 pairs gives:
     - near-homophone: the → a (2), rip → rib, pa → pay, year → years, and on FLEURS a → the and had → has
     - other substitution: purposefully → purposely, asus → asis

     The near-homophone class is mostly function-word and inflection swaps, which is what §2.3 says ("rip → rib and pa → pay; a language-model or context signal would be needed"). §4.1 contradicts §2.3, and its conclusion ("vocabulary problem") points the work at the wrong fix.
   - Evidence: L1-C05 lists the pairs. L1-C23 is about Schengen, which the census counts as rare/OOV.
   - Fix: Replace the sentence with: "The near-homophone class needs both words in CMUdict, one phoneme apart. Its top dictation examples are the → a (2), rip → rib, pa → pay and year → years: function-word and inflection swaps that need context, not vocabulary (inferred) [L1-C05]." Remove the matching §4.8 open question, or reword it to "share of near-homophones that are function-word swaps".

4. **HIGH: top action 3 asks for a pre-roll dictatr already has, and leaves out the release tail's latency cost that §8 and §12 flag**
   - Location: §1.3 #3 "Add a 400–500 ms pre-roll buffer and a release tail decoded during capture"; §1.2 #4 "Capture loses edge words."
   - Problem:
     - dictatr already keeps 0.6 s of audio before the trigger (`internal/daemon/daemon.go:288-296`). A key or click start puts the last 0.4 s into the turn (`internal/daemon/session.go:73-83`, "A key or click keeps a moment of pre-trigger audio so speech that began with the press is not clipped"). The L1 inventory missed this, so the summary recommends existing behaviour.
     - "Capture loses edge words" is stated as a fact about dictatr. The evidence is TypeWhisper (W13-C21) and Hex (W13-C11). Neither is dictatr, and both describe apps without a warm pre-roll.
     - The summary leaves out the cost of the release tail. W13-C12 (which this line cites) says the tail delays text "by up to 200 ms (300 ms on a stalled stream)". §8.5's table says "may exceed the 100 ms p90 budget" and §12.2 says "blocking tail breaks the bar". Collecting tail audio after the release cannot overlap with itself, so the tail length adds directly to release-to-text latency.
   - Fix: Add an L1 claim from session.go:73-83 and daemon.go:293. Rewrite §1.2 #4 as "Other apps lose edge words without pre-roll (TypeWhisper, Hex) [W13-C21, W13-C11]; dictatr already keeps 0.4 s of pre-trigger audio on key starts; its edge-word loss is unmeasured [NFD]". Rewrite §1.3 #3 as "Measure first- and last-word retention with a key-offset replay (−300 to +200 ms). Consider raising the pre-roll from 0.4 s to 0.45–0.5 s. Add a release tail only if it stays within the 100 ms p90 bar (our recommendation) [W13-C10, W13-C11, W13-C12]."

5. **HIGH: top action 5's fp32 encoder cannot ship under the ≤300 MB bar, and the summary does not say so**
   - Location: §1.3 #5 "Then measure phonetic vocabulary matching and an fp32-vs-int8 encoder A/B (our recommendation) [L1-C23, W3-C06, W11-C05]."
   - Problem: The int8 encoder of the 0.6B sibling is 622 MB (W9-C33). At 4 bytes per weight instead of 1, an fp32 encoder is about 2.4–2.5 GB [INFERENCE: arithmetic], several times the 300 MB bar. dictatr's own gpubench logs agree: `experiments/results/gpu/oracle-dict-sherpa-v2fp32.txt` shows RSS after load 2,155 MB and peak 3,394 MB, against 966 MB and 2,074 MB for int8 v2 in `oracle-dict-sherpa-v2.txt` (+1.2–1.3 GB). The A/B is useful only as a diagnostic. The deployable option is a re-quantized int8 encoder, and even WordFlow's re-quant is 881 MB (W11-C06), about +260 MB over the 622 MB int8, close to the bar. §12.3 marks memory "unmeasured" and §9.8 #4 says "watch encoder size". The summary carries neither caveat.
   - Fix: Change §1.3 #5 to "Run an fp32-vs-int8 encoder A/B as a diagnostic only (fp32 adds ~1.2 GB RSS on the v2 sibling and cannot ship). If int8 loses, test a per-channel MatMul-only int8 re-quant against the 300 MB bar (our recommendation) [W11-C05, W11-C06, W9-C33]", and add the gpubench RSS lines as an L1 claim.

6. **HIGH: "Confidence is free" and the YsLogProbs gate leave out ledger counter-evidence and the probe's own confidently wrong tokens**
   - Location: §2.5 "Confidence is free."; §2.6 #3 "Gate corrections with YsLogProbs. Only let a corrector touch low-confidence spans."; §4.7 #3 "Skip tokens with high ASR log-probability".
   - Problem: L1-C20 and L1-C21 show only that log-probs exist. They do not show that log-probs separate errors from correct tokens. The ledger has direct counter-evidence that §2 and §4 never cite:
     - W6-C09: overconfidence "is typical for overtrained CTC and RNN-T models", defined as a median probability above 0.9 on incorrect predictions.
     - W6-C11: token confidence "cannot produce confidence for not-emitted units", so deletions are invisible to the gate.

     The probe output that L1-C21 comes from shows the problem directly. `_local/probes.md:20` gives fleurs-0104 a greedy `min_token_prob=0.634` while it wrote "Shenzhen" wrongly twice. That is higher than the 0.538 minimum on fleurs-0000 (line 21), which has only a year → years error. A low-log-prob gate would skip both Shenzhen errors, the exact errors §2.6 #2 targets.
   - Fix: Replace "Confidence is free." with "Per-token log-probs are free to read [L1-C20, L1-C21], but RNN-T models are often overconfident [W6-C09] and give no signal for deletions [W6-C11]. In the probe, both Shenzhen errors carried token probabilities ≥ 0.634." Add an L1 claim for the probe minimums. In §2.6 #3 and §4.7 #3, make the gate conditional on measured separation (detection precision/recall of low log-prob tokens against census errors in evaldaemon) and cite W6-C09 and W6-C11.

7. **MEDIUM: the exact-homophone "ceiling" is measured after Whisper normalization, which expands contractions, yet §4.1 names its/it's as the target**
   - Location: §4.1 "So a classic homophone corrector (their/there, its/it's) can reach at most about 2–4% of errors on read speech (inferred)"; §2.3 "A perfect homophone disambiguator could remove at most this share"; §2.6 #6; §4.7 #1.
   - Problem: The census runs `EnglishTextNormalizer` before alignment (`census.md:3`, `census.py:67`). A local run shows it turns "It's … you're" into "it is … you are" and "They're" into "they are". So its/it's, your/you're and their/they're confusions turn into function-word substitutions plus insertions or deletions, and can never land in the "homophone" class. The ceiling therefore covers only non-contraction pairs and leaves out the user-visible errors §4.1 names. The FLEURS homophone class also includes name spelling variants: bennet → bennett (2) classifies as "homophone" under census rules. That is a vocabulary fix, not a disambiguation fix.
   - Fix: Add "(on Whisper-normalized text, which expands it's/you're/they're, so contraction homophones are not counted in this class)" to §2.3 and §4.1. Change "(their/there, its/it's)" to "(their/there, to/too)". Add to §4.8: "Share of user-visible contraction homophones (its/it's, your/you're) on unnormalized output [NFD]".

8. **MEDIUM: the beam-search regression is restated without the hedge that §2.7 gives it**
   - Location: §1.2 #2 "modified beam search, which scored 12.06% WER against 10.28% for greedy on dictatr's windows"; §3.7 #1 "Beam search alone loses 1.78 points"; §2.6 #5 "1.8 points worse on windows".
   - Problem: §2.7 says it is unknown "whether the beam-search regression … is a bug in windowing or inherent; untested on full utterances". The summary and §3.7 state the loss as a property of beam search. L1-C07 is one design-sweep run (`pv-beam` in `pc-3,20,0.6,1.0`). In `experiments/README.md:63-69` this sweep sits next to `pw-*` results (shipped 9.58%), which suggests it predates window levelling (9.21% → 5.65%, L1-C09) [INFERENCE]. The README also has a second, whole-recording comparison: 17.80% beam vs 16.40% greedy (README:49-50). It supports the direction but is not in the ledger.
   - Fix: In §1.2 #2 and §3.7 #1 write "in one pre-levelling window sweep (12.06% vs 10.28%) [L1-C07]; a whole-recording run also favoured greedy (17.80% vs 16.40%) [new L1 claim from README:49-50]; untested after levelling [NFD]".

9. **MEDIUM: the hotword probe is very small, and "plain words fail" comes from a probe setting, not a fixed limit**
   - Location: §1.2 #2 "hotword score 3 fixed one of four errors"; §2.5 "Hotwords need BPE input"; §2.6 #5 "They need BPE tokenization from tokens.txt"; §3.6.
   - Problem:
     - Sample size: the probe used 3 files and one hotword. Two of the files (fleurs-0073, fleurs-0104) are recordings of the same FLEURS sentence (`probes.md:48,50`), so "one of four errors" is 1 of 4 tokens across 2 utterances of one sentence. The summary does not give the sample size.
     - Tokenization: the plain-word failure has a likely configuration cause. The 1.13.8 Go offline config exposes `ModelingUnit // cjkchar, bpe, cjkchar+bpe` and `BpeVocab` (`_local/src/sherpa_onnx-go-v1.13.8.go.txt:607-608`). The probe sets neither (`_local/probe/main.go:30-37`). Whether the NeMo path honours `ModelingUnit=bpe` is untested [INFERENCE].
   - Fix: §1.2 #2: "In a 3-file, one-term probe (two files are the same sentence), score 3 fixed 1 of 4 misrecognized tokens …". §2.5 and §2.6 #5: "Plain-word hotwords failed with ModelingUnit/BpeVocab unset; pre-split BPE pieces worked [L1-C22]; the ModelingUnit=bpe route is untested [NFD]."

10. **MEDIUM: an oracle bias list is presented as a practical bias-list source**
    - Location: §3.6 "Bias-list sources: synthetic rare words plus 500 distractors halved rare-word WER [W1-C05]."
    - Problem: W1-C05's quote says the context is "all rare words in the reference transcription combined with 500 distractors for each utterance", with icefall shallow fusion. That is an oracle list built from the reference, not "synthetic rare words". The next sentence (W1-C26) shows that real-world contexts raised common-word WER, which is the realistic case.
    - Fix: "An oracle list holding every rare word from the reference, plus 500 distractors, halved rare-word WER with icefall shallow fusion [W1-C05]. Real-world context lists instead raised common-word WER [W1-C26]."

11. **MEDIUM: GPU-PB costs and gains are GPU measurements, presented without the hardware**
    - Location: §3.6 "Greedy-compatible GPU-PB boosting raised key-phrase F-score 8–10% absolute greedy … It cost 2–5% RTFx with lists up to 1,000 phrases [W1-C02]."; §3.7 #6.
    - Problem: W1-C01 and W1-C02 come from TurboBias, "GPU-accelerated Phrase-Boost", so the 2–5% RTFx slowdown is a GPU throughput figure. §12.7 lists "CPU cost of greedy boosting [NFD]", but §3.6 leaves this out. W1-C01's quote says "absolute" only for the beam figure ("8-10% in greedy and 17-23% absolute in beam search").
    - Fix: "GPU-PB (GPU-accelerated; NeMo) raised key-phrase F-score by 8–10% with greedy and 17–23% absolute with beam [W1-C01], at a 2–5% GPU RTFx cost [W1-C02]; CPU cost in sherpa-onnx is unmeasured and needs a patch [NFD]." Add "CPU cost" to §3.8.

12. **MEDIUM: the structured-lexicon recommendation cites a vendor that dropped the cited fields**
    - Location: §3.7 #2 "Extend ApplyCustomWords into a structured lexicon: written form, spoken/sounds-like variants, optional pronunciation (our recommendation) [L1-C12, W14-C01, W14-C24]."
    - Problem: W14-C01 lists Amazon's SoundsLike and IPA columns, but W14-C02 (in the §3.2 table) says "IPA and SoundsLike are no longer supported … values … will be ignored". Azure's pronunciation file needs a custom-trained model (W14-C28, secondary). In every vendor cited, the pronunciation field feeds the recognizer. In dictatr it could only feed post-hoc phonetic matching, which the recommendation does not say.
    - Fix: "… optional pronunciation used only by post-decode phonetic matching (dictatr cannot feed it to the decoder). Amazon has dropped its SoundsLike/IPA fields [W14-C02]; Dragon keeps a spoken form [W14-C24]."

13. **MEDIUM: phonetic matching is evaluated on an oracle vocabulary, and the Go/G2P cost is missing**
    - Location: §2.6 #2 "Evaluate on a FLEURS/dictation subset rich in rare words (Schengen, kundalini)"; §3.7 #3 "then a BSD/Apache G2P for unknown words … [W3-C17, W3-C14]".
    - Problem:
      - Oracle vocabulary: picking the vocabulary from the test references' rare words is the setting W3-C05 calls out as SpellMapper's ("rare words from their reference texts"), which inflates recall. §2.6 #2 leaves out that caveat.
      - Go cost: the cited G2Ps are Python (g2p_en, W3-C13 and the §3.4 table) or C++ on OpenFst (Phonetisaurus, W3-C16). Neither runs in Go without cgo or a port on three OSes, and §3.8 lists licences and CPU cost only for other tools.
      - Inconsistency: §12.3's table says "G2P at save time", which avoids runtime G2P. §3.7 #3 does not say so.
    - Fix: §2.6 #2: build the test vocabulary independently of the references (for example from the user's TTS dictionary or custom words), and report false fires on a no-vocabulary control. §3.7 #3: "Look up CMUdict (unrestricted licence) [W4-C27] and run G2P only when an entry is saved, offline, so the Go runtime only compares stored phone strings (our recommendation)". Add "Go integration path for G2P [NFD]" to §3.8.

14. **MEDIUM: the encoder cost in §4.7 #2 is borrowed from a sensor-data benchmark, and accuracy and per-dictation latency are unaddressed**
    - Location: §4.7 #2 "score each candidate with an INT8 4-layer encoder … Cost: about 41–55 MB and tens of ms per triggered slot on the cited hardware [W4-C19, W4-C20]."
    - Problem:
      - Wrong task: W4-C19 and W4-C20 measure TinyBERT-4L on C-MAPSS fault detection ("87.8% F1 on C-MAPSS") on a Colab CPU (W4-C22). That is not text and not fill-mask.
      - No accuracy evidence: the ledger has nothing on how well a 4-layer encoder resolves confusion sets. W4-C01's .965 is Zesch et al.'s system, not a 4-layer model.
      - Latency: the cost is per slot. If confusion sets include frequent words (the census near-homophones include the → a), slots per dictation × ~18 ms can exceed the 100 ms p90 bar unless batched or capped.
      - Go: the plan needs a WordPiece tokenizer and a second ORT session in Go, and neither is costed.
    - Fix: Add to §4.4 and §4.8: "Accuracy of ≤ 4-layer encoders on confusion sets [NFD]". In §4.7 #2: "batch all triggered slots into one pass or cap slots per dictation; measure p90 on the 8845H against the 100 ms bar", and state the benchmark task: "(C-MAPSS sensor data, Colab CPU)".

15. **MEDIUM: "Test the built-in homophone replacer first, since it is free" ignores ledger evidence that it targets Chinese setups**
    - Location: §4.7 #4; §4.5 "sherpa-onnx 1.13.8 also ships a homophone replacer".
    - Problem:
      - Purpose: W3-C30 (secondary) says the replacer's resources are "used by some Chinese ASR setups". W6-C16 shows it runs after ITN on every NeMo transducer result.
      - Not free: it needs a pronunciation lexicon plus a rule FST built offline, and it applies a fixed rewrite with no LM scoring, so their/there would need hand-written context rules [INFERENCE from L1-C17/W3-C30 config fields].
      - Inconsistency: §2.7 and §4.8 both say it is unknown whether it works for English. "First" also contradicts the order of §4.7 #2.
    - Fix: "Treat the built-in homophone replacer as unproven for English: it needs a lexicon and a hand-built rule FST and applies fixed rewrites without context (secondary) [L1-C17, W3-C30, W6-C16]. Test it only with a ≤ 10-pair rule set and count broken words (our recommendation)."

16. **MEDIUM: the call-transcript "app" was a manual, human-in-the-loop tool on a weak source**
    - Location: §4.3 "A call-transcript correction app resolved 60.3% of targeted errors (95% CI .469–.738) on 500 surveys [W4-C16]. It needed the two previous words, the candidate and the next word as input [W4-C17]."
    - Problem: The source says the app "requires user interaction. The user inputs the previous two words, the candidate word, and the following word" and was "manually tested" as a Shiny web app (`_srcs/0ec55a36e2fdfc03.txt:135`). The report reads as automatic correction. The source is a 2019 paper hosted on HubSpot, with a CI spanning 27 points, and nothing marks it as weak.
    - Fix: "A manually operated web tool, where a person typed the two previous words, the candidate and the next word, resolved 60.3% of targeted errors (95% CI .469–.738) in a manual test on 500 surveys [W4-C16, W4-C17]; it is not an automatic corrector." Or drop it.

17. **MEDIUM: the 30% RoBERTa figure is N-best rescoring, which dictatr cannot do, and sits in a table of 1-best checkers**
    - Location: §4.2 table row "RoBERTa pseudo-log-likelihood rescoring | 30% relative WER reduction (contested) | end-to-end LibriSpeech model".
    - Problem: W4-C05 is about "rescoring ASR … hypotheses", meaning an N-best list from a 2019 LibriSpeech model. §4.3 says dictatr has no N-best list and beam search is worse (L1-C07). W4-C09 adds that full PLL needs |W| passes. The table's "Conditions" column leaves out both points.
    - Fix: Conditions column: "N-best rescoring of a 2019 LibriSpeech E2E model; needs a hypothesis list dictatr does not produce; |W| forward passes [W4-C09]".

18. **MEDIUM: "Unweighted ensembles lost to the best single system" cherry-picks a table whose third language says the opposite**
    - Location: §1.2 #6 "Unweighted ensembles lost to the best single system [W6-C27, W6-C28]."
    - Problem: W6-C27 and W6-C28 are teacher ensembles for distillation, not ROVER of a streaming plus an offline hypothesis. The W6-C28 quote itself has Portuguese with teacher ensemble 21.9 against best single 22.8, so the ensemble won. The ensemble students were also best or near-best in all three languages. "Unweighted" appears in neither quote.
    - Fix: "Word-frequency ROVER may not beat its best member [W6-C26], while confidence-weighted ROVER beat unweighted ROVER in 40 of 48 cases [W6-C06]." Drop W6-C27/C28 from the summary, or say "teacher ensembles were worse than the best single teacher in 2 of 3 languages".

19. **MEDIUM: the 662 → 107 ms spinning result drops its oversubscribed setup**
    - Location: §1.2 #3 "On one Linux host, turning off ONNX Runtime thread spinning cut a 5 s decode from 662 ms to 107 ms [W9-C26]."
    - Problem: W9-C26's control ran "all three pools at seven threads", 21 spinning threads, and W9-C28 places the repo on an Intel i9-13900KF (a hybrid CPU). dictatr runs 4 threads on a non-hybrid 8845H. The 6× gap comes from oversubscription and may be much smaller there. §12.2 keeps "3 pools × 7 threads"; the summary drops it.
    - Fix: "On one i9-13900KF Linux host with three 7-thread session pools, turning off spinning cut a 5 s decode from 662 ms to 107 ms [W9-C26, W9-C28]; dictatr's 4-thread setting on the 8845H is unmeasured [NFD]."

20. **MEDIUM: top action 1 asks for a paired A/B the harness already has, and the 0.5-point gate is far below the noise of the current set**
    - Location: §1.3 #1 "add a paired, session-blocked A/B and regression gate to wer_normalized.py … [W16-C19, W16-C21, W16-C22]"; §1.1 "build a test set that detects small gains".
    - Problem:
      - Already exists: L1-C09's quote shows wer_normalized.py already reports a same-set before/after difference with a 95% interval ("+3.55 (+1.14, +6.88)"). The new parts are blocking and the gate.
      - Noise: the only interval in the ledger has a half-width of about (6.88 − 1.14)/2 ≈ 2.9 points on the 24-item set, and W16-C22's gate is 0.5 points and 5% relative. With 24 items (really 96 FLEURS clips, finding 1), a 0.5-point gate would fire on noise. W16-C21's 100–300 files per slice is the scale needed, and the summary does not say so.
    - Fix: "Build a personal set of 100–300 real dictations [W16-C21]; extend wer_normalized.py's existing paired interval [L1-C09] to speaker/session block bootstrap [W16-C19]; gate on the interval excluding zero, and adopt a 0.5-point / 5% rule only once the set is large enough for intervals of that width (our recommendation) [W16-C22]."

21. **MEDIUM: the blank-penalty sweep rests on Korean meeting CER, conflicts with §2.3, and its range disagrees with §9**
    - Location: §1.3 #4 "sweep blank penalty 0–0.75 (our recommendation) [W11-C23, W11-C24]".
    - Problem:
      - Evidence: W11-C23 and W11-C24 are CER on two Korean meetings from one GitHub PR. §9.9 says so ("not English dictation"); the summary does not.
      - Mixed results: in that sweep, meeting 2 got worse at 0.5 and 0.75 (5.6% → 5.7% / 5.8%).
      - Little room: blank penalty trades deletions for insertions, and §2.3 says "Deletion fixes have little room on read dictation" (17 of 106 errors; "other deletion" 5.7%).
      - Inconsistent range: §9.8 #5 sweeps 0–1.0 in 0.25 steps; the summary says 0–0.75.
    - Fix: "Sweep blank penalty 0–1.0 in steps of 0.25 and report S/D/I per set; the only evidence is CER on two Korean meetings, mixed in sign [W11-C23, W11-C24], and deletions are 17 of 106 dictation errors [L1-C01] (our recommendation)."

22. **MEDIUM: §1.2 #7 leads with a v3-only int8 loss; ledger and local data suggest it does not transfer to Unified**
    - Location: §1.2 #7 "On the TDT v3 sibling, int8 scored 18.26% against 8.28% for fp32 [W11-C01]."
    - Problem: W11-C01 is a third-party app's GitHub issue (Vesper, 72 clips, run "through the Vesper engine"), and the summary does not flag it as such. The W11-C05 quote cited in §1.3 #5 also lists "v2 int8 11.0%" next to "v3 fp32 10.3%", so the collapse looks specific to v3. Locally, `experiments/results/gpu/oracle-dict-sherpa-v2.txt` and `oracle-dict-sherpa-v2fp32.txt` both score 11.21% (240/2140): sherpa int8 cost nothing on v2 on dictatr's set. Unified int8 scored 5.45% on 94 clips (W11-C14). The sentence order invites the reader to apply v3's 2× penalty to Unified.
    - Fix: "Unified's int8 cost is unmeasured [NFD]; v2 int8 and fp32 scored the same on dictatr's set (11.21%) [new L1 claim]; the large int8 losses reported for the v3 sibling (18.26% vs 8.28% in one app's issue) [W11-C01] do not appear on v2 [W11-C05]."

23. **MEDIUM: the summary does not answer the WER question directly, misapplies markers, and does not grade its sources**
    - Location: §1.1 sentences 1–2; §1.2 #3, #4, #5, #7; §1.3 #3, #4.
    - Problem:
      - No direct answer: the brief asks what lowers WER. None of the five top actions has a measured WER reduction on dictatr or on Parakeet Unified, and top action 2 (ORT config) affects speed and memory only. The summary never says so.
      - Wrong marker: §1.1 sentence 2 ("Decode-time biasing, neural denoisers and local LLM correction have counter-evidence today") is a finding but carries "(our recommendation)".
      - Overstated "local": its LLM evidence (W5-C12) is about Llama-70B and other prompted generic LLMs, not local-sized models.
      - Ungraded sources: the summary's load-bearing figures come from single GitHub issues or PRs and one experimental repo, none flagged: W11-C01 (Vesper issue), W13-C23 (one user's 3 of ~40), W11-C23/C24 (Korean PR), W9-C26 (experimental tuning repo), W13-C21 (one PR, 4 runs per offset).
      - Vendor variance: W16-C23's 1.6-point drift is a cloud API on "a small slice". dictatr's offline greedy replay is deterministic [INFERENCE], so the figure applies only to real-time daemon runs.
    - Fix: Add to §1.1: "No technique in this report has a measured WER reduction on Parakeet Unified with dictatr's pipeline; the only measured non-model gain is audio levelling (−3.55 points) [L1-C09]." Change the marker on sentence 2 to "(inferred)", and change "local LLM correction" to "prompted LLM correction". Tag each summary bullet that rests on a single issue, PR or repo with "(one GitHub issue)", "(one PR)" and so on. Qualify W16-C23 as "a cloud API on a small slice".

24. **LOW: census table and WER reconciliation slips in §2**
    - Location: §2.1 "The same ordering holds on the two read sets"; §2.1 "4.93% WER" vs §2.3 "9.21% to 5.65%"; §2.3 "normalization"; §2.1 and §3.1 "asus → asis" as a rare-word example.
    - Problem:
      - Ordering: it is not identical. Dictation has insertions (9.4%) above deletions (5.7%); FLEURS has deletions (7.4%) above insertions (6.4%).
      - Three WERs: the same 24-item stream appears as 4.93% (census, compounds unmerged), 5.65% (plain) and 4.37% (whisper, brief), and the report never reconciles them.
      - Ambiguous term: §2.3 says "normalization" for what the brief calls window *level* normalization. That reads as text normalization, since wer_normalized.py appears in the same section.
      - Wrong example: under census rules, asus → asis is "other substitution" (asus is in CMUdict, Zipf 3.23), not rare/OOV.
    - Fix: Use "a similar ordering (insertions and deletions swap)". Add one sentence: "The census scores 4.93% because it does not merge compounds; wer_normalized.py gives 4.37% (whisper) / 5.65% (plain) [census.md:3]." Write "audio level normalization of each decode window". Swap asus → asis for kundalini → kadali alone, or label it "brand name".

25. **LOW: citation wording and attribution nits in §2–§4**
    - Location: §2.4 "Hotwords ride on that decoder [L1-C15]"; §3.6 "Microsoft caps lists at 2,000 [W14-C07]"; §3.6 "Adding an n-gram LM recovered 1–21.6% [W1-C19]"; §4.7 #2 "confusion sets from the CMU homophone list … [W4-C26, W4-C27]"; §4.7 #1 "(§ on lexicons)".
    - Problem:
      - L1-C15's "Used only when … modified_beam_search" comment applies to MaxActivePaths. The hotword requirement comes from W1-C11.
      - W14-C07 says a list "shouldn't have more than 2,000 phrases", which is guidance, not a cap.
      - W1-C19 measures improvement over keyword biasing alone, not a "recovery".
      - W4-C27's unrestricted licence covers CMUdict, not the 1994 homophone list based on Townsend's 1975 book (W4-C26), whose licence is not in the ledger. CMUdict can generate homophone sets directly, as census.py does.
      - The cross-reference "(§ on lexicons)" dangles.
    - Fix: Cite W1-C11 in §2.4. "Microsoft advises at most 2,000 phrases and warns that longer lists cost quality and latency [W14-C07]". "Adding an n-gram LM improved WER by 1–21.6% relative to keyword biasing alone [W1-C19]". "Build confusion sets from CMUdict pronunciation collisions (licence unrestricted) [W4-C27]; the CMU homophone list's licence is unknown [NFD]". "(§3)".
