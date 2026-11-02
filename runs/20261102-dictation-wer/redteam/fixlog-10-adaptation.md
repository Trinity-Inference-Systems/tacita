# Fix log: 10-adaptation

## Sentence-gate fixlist
- f43e176c81c7#27bd91d7b8 (decoder adapters / acoustic shift) → restored hedge: the authors offer it as "a reasonable explanation, not a proven cause" [W12-C06].
- 4813487dedc4#1abf691b4d (ILMA / graph shape) → now says only that ILMA updates the joint's last linear layer at no run-time cost [W12-C27]; the shape-preserving generalization is marked (inferred).
- 0e8f14e65416#9cd9086a8b (row 1, "~1 h") → removed ~1 h; risk now "degradation after ~11 min without gates [W12-C35]; overfit data ranged 28 min–7.5 h [W12-C03]".
- dc325a1dd84c#a7c357ff6b (row 2, secondary unmarked) → W12-C40 marked (secondary); row reworded as contested evidence; W12-C10 dropped (about layer subsets, not freezing).
- 9973ea92c121#e0d75fd729 (row 8, "small training slowdown") → replaced with "Training-time cost of clipping not measured [NFD]".

## RT4 findings
- #13 (export path is TDT, not Unified) → fixed: §10.5 says the export path is shown only for TDT v3, cites L1-C26 (Unified is RNN-T), Unified script [NFD], points to §9's int8 findings. W11-C01/C05/C06 are not in this pack, so I gave a cross-reference to §9 instead of citing them.
- #15 (freezing results measure different things) → fixed in §10.1 (target accuracy vs forgetting on the original domain, compatible results) and in row 2 (two-set A/B, contested/secondary markers).
- #16 (row 1: ~1 h, adapters first) → fixed: joint layers first [W12-C27, W12-C32]; encoder adapters only if merged or within the 100 ms p90 bench; risk text uses W12-C35/W12-C03.
- #24 (missing conditions) → fixed: names "on the named-entity personalization dataset" (purpose-built set) [W12-C30] (W16-C11 is not in the pack, so not cited); SLURP target named [W12-C15]; 45.5% marked as training from synthetic speech, not fine-tuning [W12-C19] (Conformer-M is not in the pack claim text, so not named).
- #6 (§11.3 vs §10; Summary sentence) → no change here: the §11 and Summary fixers own it; §10 is consistent with it.
- #14 and #20 (§12.4 joiner row; §12 omits §10 recs) → no change here: §12 owns them. §10.5/row 6 already state the int8-joiner erasure risk [W12-C34].
- Other RT4 findings (#1–5, 7–12, 17–19, 21–23, 25) → not §10; nothing to do.

## Orchestrator corrections applied
- L1-C42: fp32 +1.32 GB RSS, so it is a diagnostic only (§10.5, row 6). L1-C44: the benchmark is read FLEURS sentences, so train on the user's own dictations (row 1). L1-C43: wer_normalized.py already has a paired bootstrap; Whisper-normalization scoring named (row 1).

## Round 2
- 10.1 "do not contradict" → "need not contradict … (inferred)".
- 10.5 "export path shown only for TDT" → "only export script in the evidence is for the TDT sibling", merged with W12-C23 sentence.
- 10.5 §9 int8-loss link → removed unsupported link; kept "follow §9 quantization findings (our recommendation)".
- 10.5 fp32 → bar cited to L1-C48; "diagnostic only" marked (our recommendation).
- 10.6 joint-layer row → 100 ms bar cited L1-C48; 24 dictations + L1-C01; vocabulary point marked (inferred); Whisper normalization cited L1-C49. (Also fp32 row: L1-C48 + (our recommendation).)
