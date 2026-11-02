# Fix log — 06-correction

## Sentence-gate fixlist
- fd6335811f73#0c2057e170 (ECLM "not read dictation") → rewritten: gains on CHiME-6/CallHome/Switchboard [W5-C14]; "no read-dictation result is in the evidence".
- f72092257a67#3aeff30924 (3.8 GB breaks 300 MB) → findings sentence reduced to "needs about 3.8 GB [W5-C23]"; budget comparison moved to §6.8 #6 as recommendation attributed to the brief.
- d15961f16f23#b9195e70c6 (ROVER votes) → alignment cited to W6-C01; voting (NIST1) cited to W6-C03.
- da53392d9a3d#42db436f25 (precision at fixed recall) → labelled (our recommendation), framed as alternative to AUC which imbalance inflates [W6-C12].
- 888ef00d3804#aa46412aa2 (prompted LLMs hurt strong ASR) → (contested) on W5-C12; W6-C29 narrowed to Large V3, noting tiny/medium improved.
- 82614080d60f#f9cc43e57a (ECLM only corrector near budget, 69M at 44 ms) → replaced with RT2 #2 wording; 44 ms size/hardware unstated; MB/CPU [NFD]; gated on 100 ms/300 MB.

## RT2 findings
- #1 → §6.8 #1: ITN rewrites text not tokens; re-check mapping with ITN on [W6-C16]. §7 part not mine.
- #2 → applied (§6.4 cell, §6.8 #6). Plan §12.4 "H100" belongs to plan fixer.
- #3 → rejected: §5 only.
- #4 → rejected: §5 only.
- #5 → §6.1 now states custom words run before filler removal and polish, longest key first, filler on by default [L1-C27–C30]. §1.3/§12.2 for their fixers.
- #6 → rejected: §7 only (filler default noted in §6.1 [L1-C30]).
- #7 → §6.8 #2/#4: polish external endpoint [L1-C31], 12 s timeout [L1-C32], outside 100 ms/300 MB and offline if remote; gating reduces call rate only; measure p50/p90 and memory; score against disfluency-marked references. W7-C17 not in my pack, so the scorer point is marked (inferred) without that cite.
- #8 → applied (§6.8 #4, §6.3).
- #9 → partially applied: 89 subst+ins target, deletions unscorable [L1-C01, W6-C11]; added L1-C46 confident-substitution miss. W16-C30 rejected: not in my claim pack. §5.7 part not mine.
- #10 → applied: §6.2 last sentences and §6.8 #5 trigger (N-best via Go API + beam parity); added §6.9 N-best item.
- #11 → applied in §6.6 (Portuguese counter-case from W6-C28 quote). §1.2/§12 for their fixers.
- #12–#19, #21–#23 → rejected: §5/§7 only.
- #20 → applied: §6.1 names census scoring for 4.93% and gives 4.37% / 5.65% with scorer.
- #24 → applied: W6-C07 dropped from #2; threshold re-tune note [W6-C17].
- #25 → applied: §6.7 "no log-prob field; json not examined"; §6.9 question reworded.

## Orchestrator corrections
- Added L1-C27–C32, C43, C44, C46 where relevant; no existing-feature recommended as new work.

## Round 2
- 6.1 census scoring sentence → added [L1-C47] for "Whisper normalization, compounds not merged".
- 6.1 4.37%/5.65% sentence → 4.37% now attributed to GPU benchmark "whisper" normalization [L1-C50, L1-C39] (no wer_normalized.py claim); 5.65% stated as plain WER after normalization scored with wer_normalized.py [L1-C09]. Also added L1-C01 to the "24 dictations" cite and marked the vocabulary sentence (inferred).
- 6.7 Shenzhen 0.634 → stated as utterance minimum; gate-pass conclusion made conditional and marked (inferred).
- 6.8 #1 "Expect misses… Shenzhen (0.634)" → rephrased as utterance-minimum fact plus conditional (inferred) consequence.
- 6.8 #5 "1-best correction gave nothing" → narrowed to T5 corrector trained on 1-best Transducer hypotheses [W5-C05].
