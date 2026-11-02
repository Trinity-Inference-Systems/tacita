# Fix log — 04-homophones

## Sentence-gate fixlist
- 601d75a33555#7b74f828d1 (AMI artefacts) → split: counts cited to L1-C06; "likely scoring artefacts" now (inferred) from L1-C06 + L1-C08.
- 3bfa427ab29e#245c9d2225 ("mostly rare names") → replaced with function-word/inflection-swap examples from L1-C05, marked (inferred); "most" dropped (also RT1 #3).
- bcc7d5d8b088#1af8675d09 (design) → labelled as our design, not a published system; split into steps; census pairs cite L1-C05; "masking only that slot" removed; sets from CMUdict [W4-C27].
- afa399cc8936#ec62334512 (cost) → "18 ms per inference on a Colab CPU in a fault-detection benchmark" [W4-C19, W4-C20, W4-C22]; per-slot cost on 8845H stated unmeasured.
- e6afdb6490da#20e36dfe35 (evaluate) → only the 24 dictations cited to L1-C09 (+ L1-C43 bootstrap); asrlab/evaldaemon dropped; FLEURS/AMI kept as recommendation without a cite.

## RT1 findings
- #1 → §4.1 states dictations are read FLEURS sentences [L1-C44] and FLEURS match is not independent; §4.7 #5 adds the caveat. Did not add "96 clips" (not in pack).
- #2 → rejected for §4 (locations are §1–§3); §4 does not claim a lexicon target share.
- #3 → applied (see fixlist item 2); §4.8 question reworded to function-word swap share.
- #6 → §4.7 #3 gate made conditional on measured separation; cites L1-C46; §4.6 adds the 0.634 fact. W6-C09/W6-C11 not in my pack, so not cited.
- #7 → contraction caveat added to §4.1; its/it's → to/too; §4.8 contraction question added. bennet → bennett point not in pack; not added.
- #8 → applied to §4.3 (hedged "one window sweep", untested after levelling; §4.8 item). README 17.80/16.40 not in pack; not added.
- #14 → task/hardware stated in §4.4 and §4.7 #2; batch/cap + p90 measurement added; accuracy [NFD] added to §4.4 and §4.8.
- #15 → §4.7 #4 rewritten as unproven for English, after step 2, small rule set; "free"/"first" removed; "ships" → "exposes" in §4.5. W3-C30/W6-C16 not in my pack; Chinese-setup claim not added.
- #16 → §4.3 rewritten as a manually operated tool, not an automatic corrector.
- #17 → table Conditions column now says it rescores hypotheses dictatr does not produce [L1-C11] and needs one pass per word [W4-C09].
- #25 (§4 parts) → CMU homophone list licence marked unknown (§4.5, §4.8); sets built from CMUdict [W4-C27]; "(§ on lexicons)" → "§3".
- Orchestrator corrections → custom words already applied longest-first before filler/polish noted as existing [L1-C27, L1-C28]; LLM polish flagged outside the 100 ms budget [L1-C31, L1-C32]; WER 4.93% labelled as census scoring.

Counts: fixlist 5 fixed / 0 rejected; RT1 10 addressed (fully or partly) / 1 rejected (#2).

## Round 2
- 4.1 "24 dictations… user's vocabulary": added L1-C01 for the count; vocabulary claim hedged and marked (inferred).
- 4.1 4.93% scoring: scorer details moved to own clause cited to L1-C47.
- 4.1 2–4% ceiling: removed unsupported contraction-expansion claim; now "as the census classifies them (inferred)" [L1-C02, L1-C03, L1-C47].
- 4.1 near-homophone examples: no longer labelled near-homophones/function-word swaps; hedged, notes census does not classify them (inferred).
- 4.6 confidence "does not flag": restated as probe fact + (inferred) hedge on unmeasured threshold.
- 4.7 (d) "as Zesch et al. did": replaced with accurate description of W4-C30 (10 chosen, 100 shown on chart); 100 ms bar cited L1-C48.
- 4.7 item 3 "confident wrong name": rewritten as probe fact; gate miss marked (inferred).
- 4.7 item 5 "24 dictations": added L1-C01; conclusion marked (our recommendation).
- 4.7 item 6 100 ms budget: cited L1-C48, marked (inferred), latency [NFD].
