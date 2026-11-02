# Fix log: 03-vocabulary

## Sentence-gate fixlist
- 6b0efb4fa04d#04dac2e61c (W14-C11) → "fail" replaced by "Microsoft says … unlikely to work".
- 882edbec4c37#d5bb279dfa (W3-C05) → states the vocabulary source; "optimistic" moved to a separate sentence marked (inferred).
- 52c5793164d6#ce755073e4 (W3-C08) → restored hedge "may have low recall".
- ce3ec51777cf#578b0790e8 (W3-C15) → DeepPhonemizer note changed to "Dictionary-first lookup"; TTS-dictionary comparison removed.
- ae53944c8b93#f460131672 (W1-C07) → "needs" changed to "a hybrid model is what lets CTC-WS run on a transducer".

## RT1 findings touching §3
- RT1 #1 → §3.1 now says the dictations are read FLEURS sentences [L1-C44], so the FLEURS match is not independent; added §3.7 #7 (personal test set).
- RT1 #2 → "targets about a third" changed to "at most about a third"; added the compound/number-artefact and user-listing caveats (inferred), plus an open question on the recount. The class definition is not in the pack, so it is not quoted.
- RT1 #3 → §4 only; no §3 change needed (§3 makes no near-homophone = names claim).
- RT1 #4, #5, #7, #14–#23 → outside §3; no change.
- RT1 #6 → §3.7 #3 warns against confidence span selection, citing [L1-C46].
- RT1 #8 → §3.6 and §3.7 #1 now say "one (pre-levelling) window sweep", with post-levelling untested [NFD]. The README whole-recording figure is not in the pack, so it was not added.
- RT1 #9 → "small probe with one hotword" hedge added; ModelingUnit/BpeVocab moved to §3.8 as [NFD] (the config fact is not in the pack).
- RT1 #10 → W1-C05 restated as reference rare words + 500 distractors with icefall shallow fusion, marked an oracle setting (inferred).
- RT1 #11 → CPU cost marked unmeasured [NFD] in §3.6, §3.7 #6 and §3.8. "GPU RTFx" was not asserted because W1-C02 does not name the hardware. "Absolute" was kept for greedy because W1-C01's claim text says it.
- RT1 #12 → §3.7 #2: pronunciation is used only by post-decode matching; Amazon's dropped fields [W14-C02] and Dragon's spoken form [W14-C24] are cited, and W14-C01 is removed.
- RT1 #13 → §3.7 #3: G2P runs at save time; the vocabulary is built independently of the references; Go G2P path added to §3.8. W4-C27 (CMUdict licence) is not in the pack, so the licence stays [NFD].
- RT1 #24 → asus → asis dropped as a rare-word example; the 4.93/4.37/5.65 scorings are reconciled in §3.1.
- RT1 #25 → Microsoft's 2,000 limit is now described as advice, not a cap [W14-C07]; W1-C19 is stated as relative to keyword biasing alone.

## Orchestrator corrections applied
- Added that custom words already run longest first, before filler removal and polish, and that filler removal is on by default [L1-C27–C30]. Polish is marked outside the 100 ms budget [L1-C31, L1-C32]. Recommendations cite the existing paired bootstrap [L1-C43] and the FLEURS overlap [L1-C44].

## Round 2
- 3.1 "24 dictations … user's vocabulary": count now cited to L1-C01; vocabulary claim marked (inferred).
- 3.1 census/4.37%/5.65% scorers: census scoring cited to L1-C47; 4.37% attributed to GPU benchmark "whisper" normalization [L1-C50, L1-C39], not wer_normalized.py; 5.65% as plain wer_normalized.py [L1-C09].
- 3.1 "lexicon at most a third": compound-merging fact moved to its own sentence cited to L1-C47; hedge "likely" added, cites L1-C02, L1-C47.
- 3.4 Phonetisaurus row: dropped unsupported "(C++)".
- 3.6 hotword probe: "one hotword" → two plain words (Schengen, Shenzhen); "worked" → "encoded without error" per L1-C22.
- 3.7 item 2: greedy-decoder limitation split into own (inferred) sentence cited W1-C11, L1-C11; 300 MB bar cited to L1-C48 (inferred). Also item 1 100 ms bar cited to L1-C48.
