# Fix log: 07-formatting

## Entailment fixlist
- a1be57b55b68#d832f466dc (named entities, overstated): rewrote as "On Earnings-21, ASR accuracy was poor for certain named-entity categories… [W7-C21]".
- 2ba160ae4a3e#e18e811846 (WFST ITN bullet, overstated): W7-C08 now marked (secondary); offline support cited to primary L1-C15; W7-C07 described as the online example in §7.1.
- 932c9dfaed2f#196122c49f (p90 check cited to W7-C01, not_supported): dropped the W7-C01 cite; the gate is now "≤ 100 ms added p90 and ≤ ~300 MB added RSS in evaldaemon (our recommendation)".
- 9aaa6f0f70c4#aac34a37f9 (fillers bullet, overstated): W7-C28 marked contested; "cheap" removed; rewritten as "measure what ships" [L1-C27, L1-C30].

## RT2 findings (§7)
- RT2 #1 (ITN before vs after commands; tokens): fixed. Bullet renamed "Command layer on the decoder's text, ITN last" and moved ahead of ITN. ITN bullet now gives options (a) in-recognizer ITN, where commands see ITN output, and (b) Go formatting after commands. Partly applied: W6-C16 is not in this pack, so the claim that ITN runs inside the recognizer is marked (inferred) [L1-C15], and the token/log-prob divergence is a re-check plus an [NFD] item instead of a cited fact.
- RT2 #6 (filler rule already ships; contested marker): fixed. Cited L1-C27/L1-C30; repeat collapsing is gated on a set with legitimate repeats; added the caveat that annotated references are needed; noted that polish is an external call [L1-C31, L1-C32].
- RT2 #7 (polish scoring confound, mainly §6): the §7 part is applied in §7.5 (Whisper drops only listed fillers) and in the fillers bullet. The rest belongs to §6.
- RT2 #18 (WFST ITN sourcing): (a) added L1-C15; W6-C16 was not available in this pack. (b) W7-C07 is labelled online. (c) Added [NFD] for loading WeTextProcessing English ITN as a rule FST, in the bullet and in §7.7. (d) Replaced the W7-C01 latency cite with an uncited 100 ms / 300 MB gate. (e) Reconciled with plan §12.3 by listing both mechanisms; option (b) matches the plan's rule-based formatting.
- RT2 #19 (word2number "loses badly"): fixed to "78.65% exact match on DECIMAL, below NeMo ITN".
- RT2 #20 (three WERs): fixed. §7.5 has a paragraph on 4.93% (census), 4.37% (wer_normalized.py) and 5.65% (plain), plus the read-FLEURS caveat [L1-C44]; the "Report two scores" bullet requires naming the scorer.
- RT2 #21 (leaderboard vs Whisper normalization): fixed. W7-C22 is attributed to the leaderboard's references, and an (inferred) line notes that removed repetitions and repairs score as deletions.
- RT2 #22 (weak sources): fixed. The newline bullet and §7.3 now say "one user's issue report"; the capitalization sources are labelled "2022 community blog".

## Orchestrator corrections
- Filler removal and its order are stated as existing [L1-C27, L1-C30]; polish is placed outside the budget [L1-C31, L1-C32]; the paired bootstrap is noted as existing [L1-C43]; read FLEURS overlap is stated [L1-C44].

## Round 2
- §7.3 Talon blog sentence: dropped unbacked "2022"; restated W15-C15/W15-C16 with their conditions (state from last spoken commands).
- §7.5 scorer sentences: census 4.93% now cites L1-C47 + L1-C01; 4.37% attributed to GPU benchmark "whisper" normalization [L1-C50, L1-C39], not wer_normalized.py; 5.65% marked as wer_normalized.py plain [L1-C09].
- §7.5 "24 dictations" sentence: count cited to L1-C01; little formatting / not user's vocabulary marked (inferred).
- §7.6 "state which scorer": marked (our recommendation), each figure cited to its scorer (L1-C47/C01, L1-C50/C39, L1-C09).
- §7.6 "formatted set must be new": softened to "should", count cited L1-C01, "little to format" marked (inferred; our recommendation).
- §7.6 wer_normalized.py fillers: added L1-C49 (whisper mode uses Whisper normalizer) before W7-C17.
- §7.6 disfluency detector: narrowed to off-the-shelf detector on ASR output, restored "usually" hedge, marked (our recommendation).
- §7.6 LLM polish vs 100 ms: bar cited to L1-C48; judgment marked (our recommendation).
- §7.6 capitalization bullet: dropped unbacked "2022".
