# Fix log: §5 Language models

## Sentence-gate fixlist
- F1 §5.1 "LM's best target…" (not_supported) → rewritten: rare/OOV is the largest class on dictations (inferred) [L1-C02]; AMI acronym substitutions are scoring convention (inferred) [L1-C06, L1-C08].
- F2 §5.2 "All of these numbers come from beam search" (overstated) → icefall uses beam 4 [W2-C13]; ILME/LODR claims report no greedy results (inferred) [W2-C11, W2-C12].
- F3 §5.3 "All their speed numbers are GPU numbers" (overstated) → "built for GPU inference, memory figures are GPU memory; no CPU overhead figure in pack [NFD]".
- F4 §5.4 "no greedy-path LM option" (overstated) → marked (inferred), cites L1-C15 + W2-C18 "for rescoring".
- F5 §5.6 weight row (overstated) → "can cause".
- F6 §5.6 beam row "score ≥ 5" (overstated) → "scores 5 and 8".
- F7 §5.7 b1 "requires modified beam search" (not_supported) → "appears to apply only on the beam path (inferred) [L1-C15, W2-C18]"; added open question.
- F8 §5.7 b2 W2-C06/W2-C04 (overstated) → "no significant beam gain"; W2-C04 restricted to LM-score addition, not tested without LM.
- F9 §5.7 b3 "Risk is high…CPU full-vocabulary" (overstated) → "impractical with conventional CPU-bound LM queries (contested)"; risk stated as unmeasured (inferred).
- F10 §5.7 tuning bullet (overstated) → added (contested) on W2-C23.

## RT2 findings (§5 scope)
- RT2-3 personal LM ungated → applied: conditional on greedy-fusion gate, ≤100 ms/≤300 MB, [NFD] for CPU/Unified; route user text via existing custom words [L1-C27, L1-C28].
- RT2-4 beam-only LM uncited → applied (inferred) + W2-C18; new §5.8 open question.
- RT2-9 confidence counter-evidence → partly applied: 89 flaggable errors, deletions not flaggable (inferred) [L1-C01], Shenzhen 0.634 [L1-C46], new §5.6 row. Rejected adding W16-C30/W6-C09/W6-C11: not in §5 claim pack.
- RT2-12 beam-search overreach → applied (same as F2).
- RT2-13 W2-C04 misapplied → applied: S/D/I split first, blank-penalty sweep conditional.
- RT2-14 build cost / 1024 vocab → applied: C++ fork or Go RNN-T reimplementation (inferred), 1024-token vocabulary note in §5.3 and §5.7.
- RT2-15 ProGRes budget + rescoring row → budget note applied (GPT-3.5/4, Llama-3 from W2-C26 quote); rescoring counter-evidence row rejected: W4-C08/W4-C11 not in pack.
- RT2-16 Whisper-LM low-resource → applied in §5.6 row.
- RT2-17 hotwords ≤3 → applied: bullet rewritten "Leave stock hotwords off", score 3 reported on target files only.
- RT2-20 three WERs → applied in §5.1 (4.93% census scoring; 4.37% [L1-C39]; 5.65% [L1-C09]); §7.5 line belongs to §7 fixer.
- RT2-23 dropped hedges → applied ("can close", "can cause").
- RT2-1, 2, 5, 6, 7, 8, 10, 11, 18, 19, 21, 22, 24, 25 → not §5 (§6/§7/summary/plan); §5 references to polish budget (RT2-7) reflected via [L1-C31, L1-C32].
- Orchestrator corrections → applied: FLEURS overlap [L1-C44], custom-word order/longest-first [L1-C27–C29], polish external call [L1-C31, L1-C32], confidence miss [L1-C46].

## Round 2
- 5.1 "4.93% WER under census scoring" → scoring details moved to separate clause cited [L1-C47].
- 5.1 "24 dictations read FLEURS / not user vocabulary" → count cited [L1-C01]; vocabulary claim marked (inferred).
- 5.5 ProGRes "far outside local budget" → recast as inference against the bar [L1-C48] (inferred).
- 5.5 "Confidence will not catch…" → Shenzhen as substitution cited [L1-C05]; 0.634 stated as utterance minimum; gate effect marked unmeasured (inferred).
- 5.5 Polish "outside 100 ms budget" → latency unmeasured [NFD]; bar cited [L1-C48]; conclusion (inferred).
- 5.6 Confidence table row → cites L1-C05 + L1-C46; dropped "confident"; gate effect (inferred).
- 5.7 blank-penalty bullet "not tested without an LM" → rephrased as untested for dictatr's LM-free regression [NFD].
- 5.7 personal-LM acceptance bar → bar cited [L1-C48], 24 count cited [L1-C01] (also added [L1-C48] to greedy-fusion bar).
- 5.7 "Expect misses… (Shenzhen at 0.634)" → hedged "may be missed", utterance-minimum caveat, L1-C05 added (inferred).
- 5.7 "24 dictations overlap FLEURS" → [L1-C01] for count, overlap (inferred).
- 6.1 item: same sentence as 5.1 (flag mis-attributed to section 6.1); fixed in 5.1.
