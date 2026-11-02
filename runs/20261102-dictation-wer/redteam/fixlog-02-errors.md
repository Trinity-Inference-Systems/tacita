# Fix log: 02-errors

## Fixlist
- 797c386dfcbd#f63ada6066 (phonetically close / real word) → rewritten with "(inferred)", hedged ("several", "sometimes"), Shenzhen as the one real-word example; asus dropped.
- f9993b3a4341#20e36dfe35 ("largest measured non-model gain") → "largest" claim removed; sentence states the measured result only, renamed "audio level normalization of each decode window", added L1-C43 for the paired bootstrap.
- f2374f8c3a44#18b8179145 (Parakeet Unified, greedy) → row now "English Parakeet transducer, decoded greedily; installed model is Parakeet Unified (inferred)" citing L1-C11 + L1-C18.
- 2a9055279209#f1d4e7d251 ("Hotwords ride on that decoder") → deleted; replaced by "In the local probe, hotwords were run with modified beam search [L1-C24]".
- 0c98ff6fb855#8370cc74e0 ("help little and break easily") → lead changed to "Hotwords helped little in a tiny probe"; probe size stated [L1-C25].

## RT1 findings
- 1 (stitched FLEURS dictations) → fixed in §2.1, §2.3, §2.6 #2, §2.7 with L1-C44; "same ordering" replaced by overlap caveat. Manifest 96/647 count not in pack, so not stated.
- 2 (rare/OOV includes artefacts) → fixed: "upper bound" wording, tunafish/eee from L1-C05, listing-rate caveat (inferred); recount after compound merge in §2.6 #2. Class definition not in pack, not quoted.
- 3 (§4.1 near-homophone) → no change needed in §2; §2.3 already gives function-word/context reading (§4 owner).
- 4, 5 (pre-roll, fp32) → not in §2; rejected for this section.
- 6 (confidence gating) → fixed §2.5 and §2.6 #4 with L1-C46; gate made conditional on measured precision/recall. W6-C09/C11 not in my pack, not cited.
- 7 (homophone ceiling after Whisper normalization) → partly: "of census errors" added, NFD open question on contraction expansion; normalizer behaviour not in pack, so no factual claim.
- 8 (beam regression hedge) → fixed §2.4, §2.6 #6, §2.7 ("one window sweep", post-levelling untested [NFD]). README:49-50 whole-recording figure not in pack, not added.
- 9 (hotword probe small / ModelingUnit) → fixed: probe size in §2.5, "1 of 4 tokens across two recordings of one sentence" in §2.6 #6, plain-word setting untested [NFD]. ModelingUnit field not in pack, so named generically.
- 10–12, 14–20, 22, 23 → not §2; rejected for this section.
- 13 (oracle vocabulary) → fixed §2.6 #3: vocabulary built independently of references, no-vocabulary control. G2P parts belong to §3.
- 21 (blank penalty) → §1 fix; §2.3 deletion statement unchanged and consistent.
- 24 (census slips) → fixed: "similar ordering (insertions and deletions swap)", three-WER reconciliation sentence (4.93/4.37/5.65), "audio level normalization of each decode window", asus removed from rare examples.
- 25 (L1-C15 hotword citation) → fixed by deleting the sentence; W1-C11 not in pack.

Counts: fixlist 5 fixed / 0 rejected; red-team 11 addressed (1,2,6,7,8,9,13,24,25 fixed; 3,21 no change needed) / 14 rejected as out of section.

## Round 2
- 2.1 "24 dictations read FLEURS" → added L1-C01 for the count.
- 2.1 three WER figures → census scorer cited to L1-C47+L1-C01; 4.37% attributed to GPU benchmark "whisper" normalization (L1-C39+L1-C50), not wer_normalized.py; 5.65% kept as plain WER via wer_normalized.py (L1-C09).
- 2.3 normalization 9.21%→5.65% → dropped unsupported "of each decode window".
- 2.4 LLM polish row → deleted "outside the 100 ms local budget".
- 2.5 confidence heading → "whether it finds errors is untested [NFD]".
- 2.5 Shenzhen 0.634 → gate conclusion made conditional on threshold and marked (inferred).
- 2.5 hotwords heading → "fixed little and looped at higher scores" (matches L1-C24/C25).
- 2.7 census 106 errors → cited L1-C01 for the count; vocabulary point marked (inferred).
