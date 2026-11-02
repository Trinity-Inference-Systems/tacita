# Fix log: 01-summary + 12-plan

## Sentence-gate fixlist: 01-summary
- 0da7982d148f#df55840cb0 (1.1 "Few techniques measured…"): rewritten as "No technique … has a measured WER reduction on Unified within dictatr's pipeline apart from levelling (inferred) [L1-C09]" plus "benchmark dictations are read FLEURS [L1-C44]"; test-set step cites W16-C21.
- 4eaad06163ef#2edb11e8fd (LLMs "given only the 1-best"): dropped "1-best"; now "Prompted generic LLMs made LibriSpeech WER worse (contested) [W5-C12]".
- c109f81ddf3a#8ad7ea67f6 ("Unweighted ensembles lost"): removed from summary; plan Don't row now says teacher ensembles lost in Spanish and French only, plus W6-C26.

## Sentence-gate fixlist: 12-plan
- e6874d98e92b#20e36dfe35 ("largest non-model gain"): removed ranking claim; states the L1-C09 numbers as dictatr's window level normalization result.
- 3aa8773745ba#87be1cec06 (t→tv "convention"): convention now cited to L1-C08 (AMI spells acronyms as letters); 84 t→tv cited to L1-C06 as an example.
- 3e471e18401e#a4fd004f04 (blank penalty "shifts confidence"): marked (inferred) and tied to W11-C20; row moved to 12.3.
- 6c3c29fb6dae#51e67ccc24 (fp32 row): split per-source numbers (Vesper W11-C01; WordFlow W11-C18/W11-C06); memory now 881 MB/1.45 GB [W11-C06] and +1.32 GB fp32 [L1-C42]; target changed from "quiet/long audio" to "residual int8 loss after levelling".
- Small corrector "44 ms on an H100": hardware removed; "size and hardware not stated [W5-C17]; CPU [NFD]; little room at low WER [W5-C04]".
- Don't "Unweighted zipformer vote": renamed "Two-system majority vote"; evidence scoped to distillation teacher ensembles (2 of 3 languages) plus W6-C26; tie argument marked (inferred).
- 12.6 consent/archive sentence: marked (our recommendation); W16-C07 and W16-C13 now support only Dragon archiving and on-device personalization.
- 12.6 "lists drawn from references overstate gains": now "oracle setting [W1-C05, W3-C05]; real-world lists raised common-word WER [W1-C26]; expect smaller gains (inferred)".
- 12.6 "Log each change as fixed, broke or neutral [W4-C11]": marked (our recommendation), re-cited to W16-C18.

## RT1
- #1 (FLEURS overlap): applied: L1-C44 cited in 1.1, 1.2 #1, 12.1, 12.6; test set made the first step.
- #2 (34.9% includes artefacts): partly applied: summary no longer says a lexicon "targets a third", and 12.6 says "largest class on read FLEURS dictations". Recount and definition claim rejected: no pack claim gives the class definition.
- #3: §4 only, not in Summary/Plan.
- #4 (pre-roll exists; tail cost): applied: 1.2 #4 and 1.3 #3 rewritten with L1-C45; tail limited to the 100 ms bar; 12.2 row rewritten.
- #5 (fp32 breaks bar): applied with L1-C42; diagnostic only in 1.2 #8, 1.3 #5, 12.3, and a 12.5 Don't row.
- #6 (confidence): applied in 12.3 confidence row (W6-C09, W6-C11, L1-C46).
- #8 (beam hedge): partly applied: "in one window sweep" in 1.2 #2. Whole-recording and pre-levelling details rejected: not in the pack.
- #9 (probe size): applied: "3-file, one-term probe" in 1.2 #2 and 12.5.
- #18 (ensembles cherry-picked): applied (see fixlist).
- #19 (spinning setup): applied in 1.2 #3 and 12.2 with W9-C28 and [NFD] for 4 threads.
- #20 (paired A/B exists; gate vs noise): applied: L1-C43, interval width, gate deferred.
- #21 (blank penalty): applied: 0–1.0 in 0.25 steps, Korean CER, mixed sign, 17/106 deletions; moved to 12.3.
- #22 (v3 int8 lead): applied: 1.2 #8 leads with [NFD], v2 int8 11.0% [W11-C05]. Local v2 11.21% claim rejected: not in the pack.
- #23 (no direct answer, markers, source grading): applied: 1.1 states no measured WER gain except levelling; counter-evidence sentence marked (inferred); "local LLM" changed to "prompted"; single-source tags added (one PR, experimental repo, vendor blog, one app's issue).
- #24 (three WERs): applied in 12.1 and 1.2 #1 (4.93 census, 4.37 wer_normalized [L1-C39], 5.65 plain).
- #7, #10–17, #25: §2–§4 only, not in Summary/Plan.

## RT2
- #2 (H100/ECLM): applied in 12.4.
- #3 (personal LM unrankable): applied: 12.4 row conditional on the fusion prototype passing the bar.
- #5 (ordering already ships): applied: custom-words row is now extensions only (validation, term survival); 1.3 no longer recommends ordering.
- #6 (fillers ship): applied: listed as already shipped in 12.1 [L1-C30].
- #7 (polish outside bar): applied: 12.1 states polish is an external endpoint outside the 100 ms budget [L1-C31, L1-C32].
- #9 (deletions unflaggable): applied: confidence evaluation on 89 substitutions and insertions. W16-C30 not cited: entailment partial.
- #11 (Portuguese): applied in 12.5.
- #14 (fusion cost wording): plan row already says C++ fork; CPU cost [NFD] added.
- #17 (hotwords stance): consistent: plan keeps stock hotwords in Don't.
- #18e (ITN mechanism): applied: 12.3 formatting row lists rule_fsts ITN and rule-based formatting as alternatives with the text/tokens divergence risk.
- #20 (WER reconciliation): applied in 12.1.
- #1, #4, #8, #10, #12, #13, #15, #16, #19, #21–25: §5–§7 only.

## RT3
- #1 (PipeWire unsupported): now supported by L1-C33/C34; A/B row added to 12.2 with "evidence on neural enhancers, not WebRTC [NFD]" and other OSes [NFD].
- #2 (200 ms tail): applied: 50–100 ms tail, gated on added release-to-text p90.
- #3 (per-session threads): plan never proposed per-session threads; no change.
- #4 (left context): applied: 12.3 row is now re-decode reduction within dictatr's windowing with L1-C35 baseline and L1-C40/C41 counter-evidence.
- #5 (levelling exists): applied in 12.1 and 1.1.
- #8 (881 MB): applied in 12.3.
- #9 (v2 int8 counter-evidence): applied in 12.3 and 1.2 #8.
- #10 (spinning context): applied, incl. W9-C02 cost.
- #11 (CoreML/DirectML hardware): applied in 12.5 row.
- #14 (graph cache): ranked in 12.4 with "cold load time is material" trigger.
- #15 (pre-roll Bluetooth): applied in 12.2 cost column [W13-C19].
- #16 (pause cap): ranked in 12.4, conditional, contested/replay-only markers.
- #18 (range 0–0.75 everywhere): rejected: RT1 #21 and RT4 #9 ask to align with §9.8's 0–1.0, and W11-C24 shows 1.0's insertion cost; plan and summary use 0–1.0 in 0.25 steps.
- #25 (mem pattern scales): applied in 12.2 [W9-C36].
- #6, #7, #12, #13, #17, #19–24: §8–§9 only.

## RT4
- #1 (Vulkan measured): applied: opt-in row in 12.2 with L1-C36..C39; 780M bullet removed from 12.7 (replaced by long-session/other-OS [NFD]); summary 1.2 #7 and 1.3 #4. README risk lines (RSS growth, shader cache) not cited: not in pack.
- #2 (paired already): applied.
- #3 (fp32 bar): applied.
- #4 (tail vs bar): applied (summary and plan); §11.6 wording belongs to §11.
- #5 (Hex stream counter-evidence): applied.
- #6 (adaptation omitted from Summary): applied: sentence added to 1.1.
- #7 (mixed sources; target): applied.
- #8 (spinning setup): applied.
- #9 (blank penalty in Do first): applied: moved to 12.3, "ship only if the paired gate passes" in 12.6.
- #10 (vendor noise floor): applied: real-time vs awaited (inferred), vendor blog markers, gate deferred.
- #11 (phonetic evidence): applied.
- #12 (custom-words anecdote): applied; ordering confirmed by L1-C27/C28, so no [NFD] precondition needed.
- #14 (joiner row): applied.
- #17 (edge-word loss): applied.
- #18 (zipformer merge vs §6.8): applied: "nominates alternatives (no vote)", two-system effect [NFD].
- #19 (H100): applied.
- #20 (missing ranks): applied: PipeWire A/B (12.2), clipping/levelling noted as shipped (no separate row; levelling exists [L1-C09]), ITN rule_fsts and newline key events (12.3), homophone replacer (12.3), graph cache (12.4), personal LM and beam diagnosis (12.4), text-only/TTS adaptation, name personalization and gated updates (12.4), pause cap (12.4), Vulkan (12.2). Encoder adapters not ranked separately: joiner-first row covers shape-preserving updates.
- #21 (reference lists): applied (see fixlist).
- #22 (weak sources): applied: header changed; single-report/vendor/blog tags added in 12.2 and summary.
- #23 (baseline WER): applied.
- #25a (1B corrector): applied: "1.92B SpeechLM corrector needs ~3.8 GB". #25b (frame slack): marked (inferred). #25c/d: §11 only.
- #13, #15, #16, #24: §10 only.

## Round 2

- 01 §1.1 db6140b2b37d (overstated): dropped "window level" and "only"; normalization figure tied to the 24-dictation production stream [L1-C09]; vocabulary clause now "likely … (inferred)".
- 01 §1.2 5290760ebb07 (overstated): "24 dictations" now cites L1-C01 with L1-C44; 4.93% scorer cited L1-C47; 4.37% re-attributed to the GPU benchmark's "whisper" normalization [L1-C39, L1-C50], no longer to wer_normalized.py.
- 01 §1.2 187a248497e0 (overstated): "fixes that" / "session-level" → "speaker-level or blockwise resampling is proposed instead".
- 01 §1.2 63fd5f715e86 (overstated): "so it is a diagnostic only" → "so we treat it as a diagnostic only (our recommendation)".
- 01 extra (consistency): item 7 "same Unified weights" → GGUF Q8_0 export run by transcribe.cpp [L1-C39], machine cited L1-C52; action 3 bar cites L1-C48.
- 12 §12.1 287d4b1fe274 (not_supported): scoring details moved to their own clause cited L1-C47.
- 12 §12.1 e4b3d2171e45 (not_supported): 4.37% attributed to GPU benchmark "whisper" normalization [L1-C39, L1-C50]; 5.65% described as a separate before/after run scored with wer_normalized.py [L1-C09]; "same stream" claim removed.
- 12 §12.1 6cab6995f85e (not_supported): 5.7-point width now cites L1-C09.
- 12 §12.3 eb462e5622d9 (overstated): "TDT v3 only" → "The large reported losses are on TDT v3 (inferred)"; "never shippable" → "well above the brief's ~300 MB bar [L1-C48], so not for production (our recommendation)"; row label marked (our recommendation).
- 12 §12.3 5d46607b8a4b (overstated): "RNN-T models are often overconfident" → "Overconfidence is typical of overtrained CTC and RNN-T models" [W6-C09].
- 12 §12.5 2743237291c1 (not_supported): removed "Parakeet TDT sibling"; W8-C06 now stated as its own fact (Gaussian noise raised Parakeet's semWER 15.58%→27.48%).
- 12 §12.6 214b054a7d8e (overstated): vendor's slice examples (phone calls, meetings, accented speech) given; dictatr slices marked (our recommendation).
- 12 extra (consistency): 24-count cites L1-C01; bar sentences (§12.1, §12.2 intro) cite L1-C48; Vulkan row uses GGUF Q8_0 wording, L1-C52 machine, "replaces the CPU engine … adds none (inferred)" [L1-C38]; re-decode row cites L1-C51 + L1-C35 (decoded/audio=2.89).
