# Fix log — 11-loops

## Sentence-gate fixlist
- 90ee8f5160a6#b08823cd3f (§11.3 "model adaptation … constraints exclude"): rewritten to "ran the whole personalization workflow on the device [W16-C13]; §10 covers adapting weights, in scope if size/speed unchanged". Exclusion claim deleted.
- 7354d8edae83#39275f3a3b (§11.6 #6 logged pairs): W16-C08 now marked (secondary); the test-set use is tied to L1-C44 and marked (our recommendation).
- fe08b74df7cb#fe5fc911dc (§11.6 #6 AX risk): narrowed to "as reported for one terminal" and marked (secondary).

## Red team
- RT4 #4 (release tail vs 100 ms bar): §11.6 #4 rewritten. Tail counts against the bar [W13-C12]; added T-ms arithmetic marked (inferred) with the −50/−100 ms cases [W13-C11]; sweep 50–200 ms; gate on added release-to-text p90. §11.2 now lists the full −50/−100 ms data. The 0.44 s baseline figure is not in the pack, so the gate says "over baseline".
- RT4 #5 (Hex finalize counter-evidence): added L1-C40/L1-C41 to §11.2; Hex's 34–40 ms is labelled as Hex's engine; §11.6 #4 says not to adopt Hex's buffered stream.
- RT4 #6 (§11.3 contradiction with §10): fixed as above (same fix as fixlist item 1). The Summary sentence belongs to the Summary fixer.
- RT4 #10 (noise floor/gate): §11.6 #8 rewritten with the fix text (real-time vs awaited mode, block-bootstrap gate, 24-dictation interval 5.7 pt [L1-C09]). "small slice" and "hosted" restored in §11.5; W16-C21..C24 marked vendor blog. README:205 reproducibility claim is not in the pack, so "expect identical output" is stated as part of the recommendation only.
- RT4 #22 (weak sources): W13-C04/C05/C06/C07 marked (blog); W13-C21 and W13-C23 marked (single report); W16-C21..C24 marked (vendor blog). The §12.2 parts belong to the §12 fixer.
- RT4 #25(c) (missing secondary markers in §11.6 #6): added.
- RT4 #25(d) (§11.1 W13-C05 hedge): restored "while preserving useful corrections" and the "ordinary sentences" scope.
- RT4 #2 (paired already exists; touches §11.5/§11.6 #7): §11.5 notes that wer_normalized.py is already paired [L1-C43] and that block bootstrap widens intervals; §11.6 #7 is now an extension with wider intervals expected.
- RT4 #12 / RT2 #5 (custom-word ordering already shipped): §11.1 adds the real order [L1-C27, L1-C28, L1-C29, L1-C12, L1-C30, L1-C14]; §11.6 #1 changed from "add" to "keep + extend with test cases". The polish is flagged as outside the 100 ms budget [L1-C31, L1-C32]. The "confirm order [NFD]" precondition is no longer needed because L1-C27 states the order.
- Orchestrator: pre-roll already shipped (0.4 s) [L1-C45]. §11.6 #3 now says tune it; the table row and an [NFD] on dictatr's own edge loss were added. Dictation set is read FLEURS [L1-C44], stated in §11.5 and §11.6 #6.
- RT4 #1, 3, 7–9, 11, 13–21, 23, 24, 25(a)(b): not in §11; rejected as out of scope for this section (they belong to the §1/§10/§12 fixers).
- RT2 #4 (§5 LM greedy claim): not in §11, rejected as out of scope. The custom-word ordering finding is RT2 #5, handled above.

## Round 2
- §11.2 table dictatr row: "edge loss not measured" now marked [NFD].
- §11.2 Hex tail: limited to the macOS coordinator [W13-C12] and the 400 ms silence to macOS Unified English [W13-C13].
- §11.2 Hex vs dictatr: "this 8845H / same Unified weights" replaced by the GPU benchmark machine [L1-C52] and "GGUF Q8_0 export of Parakeet Unified run by transcribe.cpp" [L1-C39].
- §11.3: removed the unbacked scope clause ("in scope if size and speed do not change").
- §11.5: added the 24-dictation count [L1-C01]; vocabulary sentence marked (inferred).
- §11.6 #3: "450–500 ms other apps use" now cites Hex 450 ms [W13-C10] and TypeWhisper 500 ms [W13-C19]; warm-up probe cites [W13-C14]; marked (our recommendation).
- §11.6 #4 tail sentence: scoped to Hex's macOS 200 ms tail; the T-ms generalization and the bar [L1-C48] marked (inferred).
- §11.6 #4 ≤100 ms sentence: now gives W13-C11 as pre-tail keep rates; recovery and budget hedged (inferred), bar cited [L1-C48].
- §11.6 #8 gate: block bootstrap cited [W16-C19]; "not run-to-run spread" marked (our recommendation).
- §11.6 #8 0.5-point gate: "needs a far larger set" hedged as likely and marked (inferred).
