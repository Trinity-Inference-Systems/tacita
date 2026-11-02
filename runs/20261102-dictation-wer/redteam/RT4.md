# RT4 red team: §10 adaptation, §11 products/loops/measurement, §12 plan, Summary/Plan consistency

Scope: `sections/10-adaptation.md`, `11-loops.md`, `12-plan.md`, `01-summary.md`, checked against `12-plan.claims.jsonl`, `brief.md`, the other sections' "What this means" lists, and the run's own L1 source `_local/src/experiments-README-f813a3c.md` (cited below as README:line). Several high findings come from that README. It is the L1 thread's own source but never made it into the ledger. The fix for each of them is to add L1 claims quoted from the lines given and then cite them.

---

1. **HIGH: Vulkan on the 780M is called unmeasured, but dictatr already measured it.**
   - Location: §12.4, row "Vulkan engine on the 780M | … | NVIDIA only: ~200 MB vs 1.2–1.6 GB on CPU | ggml on CPU 12 s vs 1.7 s | AMD numbers exist". Also §12.7: "Parakeet on the Radeon 780M via Vulkan [NFD]". Also §9.8 #7: "treat Vulkan … as later experiments needing AMD-specific benchmarks".
   - Problem: The row's trigger ("AMD numbers exist") is already met, and the [NFD] is false. dictatr's own gpubench ran Parakeet Unified on this exact machine: "Ryzen 7 8845H (8 cores), Radeon 780M integrated GPU … Mesa 26.0.8 RADV" (README:186).
   - Evidence from the README:
     - Release-to-text in the production stream dropped from p50 0.33 s / p90 0.51 s to 0.15 s / 0.20 s (README:287, rows at README:240-241).
     - CPU per audio second dropped from 0.51 to 0.09 (README:289).
     - Total memory for Unified was 1.3–1.6 GB against 1.8–2.7 GB (README:292).
     - Accuracy tied with levelled input: 4.37% vs 4.18% (−0.54, +0.19) on the stream; 3.53% vs 3.57% on FLEURS (README:273-280).
     - The README's own recommendation: "Adopt transcribe.cpp only as an optional Vulkan decoder behind `transcript.Stream`" (README:302).
     - The listed risk "ggml on CPU 12 s vs 1.7 s" (W10-C28) is about TDT v2 on parakeet.cpp. Locally, transcribe.cpp on the CPU is "about 1.45× slower than sherpa-onnx" (README:288).
     - The ledger's only Vulkan evidence is NVIDIA-only (W10-C02, W10-C03).
   - Fix:
     - Add L1 claims for README:186, 273-280, 287-292 and 302.
     - Move the row to §12.3 "Measure next" (or "Do first, opt-in") with this wording: "Optional Vulkan decoder (transcribe.cpp Q8_0) on the 780M: release-to-text p90 0.51→0.20 s, CPU 0.51→0.09 s per audio s, total memory 1.3–1.6 vs 1.8–2.7 GB, WER tied when levelled [L1-new]. Risks: RSS grew 0.05→0.69 GB over 647 decodes (README:293); first decode is slower when Mesa's shader cache is cold (0.69 s, README:297); macOS/Windows not measured."
     - Delete the 780M bullet from §12.7. Change §9.8 #7 to match.

2. **HIGH: wer_normalized.py already does a paired comparison, so the "4× smaller gap" is not a new gain.**
   - Location:
     - §1.2 #5: "A paired test on the same audio detects a WER difference about four times smaller than separate test sets".
     - §1.3 #1: "add a paired, session-blocked A/B … to wer_normalized.py".
     - §12.1: "So measurement tooling comes first".
     - §12.2 row 1, Expected effect: "~4× smaller detectable gap".
   - Problem: Bisani & Ney's 4× (W16-C17) compares paired tests against tests on *independent* test sets. dictatr's harness already compares systems on identical audio with a paired bootstrap: "wer_normalized.py compares two hypothesis files item by item … The interval on the difference is a paired bootstrap over items" (README:39). L1-C09's "+3.55 (+1.14, +6.88)" is that paired interval.
     - The new parts are session blocking, degraded lists and a gate. Session/block bootstrap makes intervals *wider* and honest, not narrower. Sentence-level intervals are "too optimistic" (W16-C16); block resampling handles correlated same-speaker utterances (W16-C19).
     - So the expected effect points the wrong way, and the Summary credits new tooling with a gain the harness already has.
   - Fix:
     - Add an L1 claim for README:39.
     - §12.2 row 1 Expected effect: "Honest (wider) intervals for correlated same-session dictations [W16-C16, W16-C19]; a list of degraded utterances [W16-C18]; a regression gate. The existing harness is already paired [L1-new]."
     - §1.2 #5: replace with "dictatr already pairs comparisons on the same audio; item-level intervals are too optimistic for one speaker's correlated dictations (block or session bootstrap) [W16-C16, W16-C19]."
     - §12.1 last two sentences: "The existing paired item bootstrap gave a 5.7-point-wide interval on 24 dictations [L1-C09], so a larger personal set comes first (our recommendation)."

3. **HIGH: The fp32 encoder A/B says memory is unmeasured, but fp32 breaks the ≤300 MB bar.**
   - Location:
     - §12.3 row "fp32 vs int8 encoder A/B …", Cost/risk: "Memory unmeasured".
     - §1.3 #5: "an fp32-vs-int8 encoder A/B".
   - Problem: Shipping an fp32 encoder cannot meet the brief's ≤ ~300 MB bar, and the report has numbers that show it.
     - Locally, the TDT v2 fp32 control peaked at RSS 3.11 GB against 1.78 GB for int8 on FLEURS (+1.33 GB), and 3.39 against 2.07 GB on whole dictations (README:233-234, 261-262). Latency was +25% (0.46/0.68 s vs 0.36/0.53 s).
     - In the ledger, W11-C06's re-quantized encoder is "881 MB and 1.45 GB of memory". W11-C13 puts the shipped int8 encoder at 652 MB.
     - §9.8 #4 itself says "Watch encoder size against the 300 MB budget".
   - Fix: Cost/risk: "fp32 adds ~1.3 GB RSS on the TDT v2 control [L1-new: README:261-262]; diagnostic only. Only a per-channel MatMul-only int8 encoder [W11-C06] could ship, and its RSS must be checked against the ≤300 MB bar." In §1.3 #5, mark fp32 as a diagnostic control, not a candidate.

4. **HIGH: The release tail is not checked against the 100 ms latency bar.**
   - Location:
     - §1.3 #3: "Add a 400–500 ms pre-roll buffer and a release tail decoded during capture".
     - §11.6 #4: "Add a ~200 ms release tail … Gate on last-word retention and finalize p90 ≤ 100 ms".
   - Problem: Tail audio arrives *after* release, so decoding it "during capture" cannot hide the wait.
     - Hex's coordinator "blocks on the tail … submission follow[s] the release by up to 200 ms (300 ms on a stalled stream)" (W13-C12). The bar is ≤ 100 ms *added* p90.
     - §8.5 says the tail "may exceed the 100 ms p90 budget" and §12.2 says "blocking tail breaks the bar". The Summary drops that risk.
     - §11.6 #4 gates on "finalize p90", which leaves out the tail wait itself.
   - Fix:
     - §11.6 #4: "Sweep tail length 50/100/150/200 ms. Gate on last-word recall and on *added release-to-text p90* versus the 0.44 s baseline (≤ +100 ms) in evaldaemon (our recommendation)."
     - Add the arithmetic, marked (inferred): a T-ms tail makes a release T ms early behave like an on-time release. W13-C11 shows 9/10 at −50 ms and 7/10 at −100 ms, so a ≤100 ms tail would cover those cases within budget, while 200 ms needs overlap with the existing finalize work.
     - §1.3 #3: append "; tail length capped by the 100 ms p90 bar".

5. **HIGH: "Finalize from live state" leaves out local counter-evidence against Hex's stream.**
   - Location: §12.3 row "Left context capped at 5.6 s; fewer re-decodes; finalize from live state with whole-clip fallback", Expected effect: "34–40 ms after tail vs 168–889 ms whole-clip (Hex)".
   - Problem: The Hex finalize number (W13-C15, Hex's own engine and hardware) is shown as the expected effect. dictatr measured Hex's buffered stream for the same Unified model (Hex's default 5.6 s left context, README:206) on the 8845H and it lost:
     - "Hex's buffered stream is less accurate than dictatr's windowing: 7.16% against 4.18% … (interval +1.08, +5.41), with 73 deletions against 14" (README:284).
     - On the CPU, Finish was 0.43/0.45 s against 0.24/0.44 s for sherpa `transcript.Stream`, and it "occupies 1.4 cores for as long as the dictation lasts" (README:244, 250, 284).
     - W9-C18 also says buffered RNN-T streaming is "not robust to the buffer and chunk size".
   - Fix:
     - Add an L1 claim for README:284 and put it in the row: "Counter-evidence: Hex-style buffered stream with 5.6 s left context measured 7.16% vs 4.18% WER, 73 vs 14 deletions, 1.4 cores on this CPU [L1-new]. Hex's 34–40 ms is Hex's engine, not dictatr's [W13-C15]."
     - Restrict the change to re-decode reduction inside dictatr's own windowing, scored by WER vs CPU-s per audio-s.

6. **HIGH: §11.3 says the constraints exclude model adaptation, which contradicts §10 and §12.4.**
   - Location: §11.3: "This used model adaptation, which dictatr's constraints exclude (inferred) [W16-C13]".
   - Problem:
     - §10 recommends eight weight-update actions (10.6), and §12.4 ranks "Joiner-only personalization from fp32 `.nemo`".
     - The brief's Amendment 1 puts W12, "Adapting the same 0.6B model without changing size or speed", in scope.
     - W16-C13 only says Sim et al. ran personalization on-device; it says nothing about dictatr's constraints.
     - The Summary (§1.1 "Without touching the model …") never mentions §10.
   - Fix:
     - §11.3: "This used on-device model adaptation [W16-C13]; §10 covers it for dictatr, where weights may change if size and speed do not (brief, Amendment 1)."
     - Add one Summary sentence: "Adapting the same weights (joint-layer personalization, text-only adaptation) is possible but unmeasured on Unified; any gain must survive int8 export [W12-C34] (our recommendation)."

7. **MEDIUM: The fp32/int8 row mixes two sources' numbers, and its target is mostly already handled.**
   - Location:
     - §12.3 row: "TDT v3, not Unified: int8 18.26% vs fp32 8.28%; re-quantized 11.1%, faster than shipped int8"; Targets: "Drops on quiet/long audio".
     - §1.2 #7: "Unified's int8 cost is unmeasured [NFD]".
   - Problem:
     - 18.26/8.28 is Vesper's 72-clip set (W11-C01). 11.1% is WordFlow's set, where fp32 = 10.3% and int8 = 19.3% (W11-C05, W11-C06, W11-C18). Placed side by side, they suggest re-quantization costs 2.8 points against fp32; on its own set it costs 0.8.
     - Both targets are already addressed locally:
       - "sherpa-onnx's int8 export loses quiet FLEURS speech, and normalization gains it 3.72 points" (README:279).
       - Long-recording deletions (52 vs 19) "do not reach a dictation" because production windows are ≤15 s (README:281).
       - Unified sherpa int8 ties another 8-bit export (Q8_0) once input is levelled (README:273-275).
   - Fix:
     - Expected effect: "TDT v3 only: Vesper int8 18.26% vs fp32 8.28% [W11-C01]; WordFlow int8 19.3% vs fp32 10.3% vs per-channel re-quant 11.1% [W11-C18, W11-C06]."
     - Targets: "Residual int8 loss after levelling; Unified sherpa int8 already ties Q8_0 in the stream [L1-new]."
     - §1.2 #7: "Unified int8 vs fp32 is unmeasured [NFD]; int8 vs Q8_0 ties once levelled [L1-new]."

8. **MEDIUM: The Summary drops the thread setup behind the 662→107 ms spinning result.**
   - Location: §1.2 #3: "On one Linux host, turning off ONNX Runtime thread spinning cut a 5 s decode from 662 ms to 107 ms [W9-C26]".
   - Problem: The quote's condition is "a control holding all three pools at seven threads" (21 spinning threads). The host in the same repo is an i9-13900KF (W9-C28). dictatr uses 4 threads (brief; README:188), so the oversubscription behind a 6× slowdown may not occur. §12.2 keeps "3 pools × 7 threads", but the Summary drops it.
   - Fix: "On one Linux host (i9-13900KF in the same repo, inferred) with all three session pools at seven threads, turning off spinning cut a 5 s decode from 662 ms to 107 ms [W9-C26, W9-C28]; dictatr runs 4 threads, so the gain may be far smaller [NFD]."

9. **MEDIUM: The blank-penalty sweep is in "Do first", but its evidence is one mixed Korean result.**
   - Location:
     - §12.2 header: "Cheap, with strong evidence or a local probe".
     - §12.2 row "Blank penalty sweep 0–0.75".
     - §12.6: "Then ship the config-only changes: spinning, memory pattern, blank penalty".
   - Problem:
     - The only measurement is one GitHub PR on two Korean meetings, scored by CER, on an unnamed model (W11-C23, W11-C24). It is mixed: meeting 2 CER got worse (5.6→5.7%), and substitutions and insertions rose (94→111, 14→30).
     - dictatr's deletions are 17 of 106 errors (L1-C01), so the targeted class is small.
     - "Ship" contradicts the row's own "Evaluate: S/D/I per set".
     - The range is 0–0.75 here but 0–1.0 in §9.8 #5.
   - Fix:
     - Move the row to §12.3, or keep it in §12.2 with this Expected effect: "Unknown sign: one Korean meeting PR saw −0.9 and +0.1 CER points at 0.5 with more substitutions and insertions [W11-C23]; deletions are 17/106 of dictatr's errors [L1-C01]."
     - §12.6: "sweep blank penalty and ship only if the paired gate passes".
     - Align the range with §9.8, or state why 1.0 is dropped (W11-C24).

10. **MEDIUM: The run-to-run noise floor and the 0.5-point gate are borrowed from a cloud vendor and do not fit dictatr's set.**
    - Location:
      - §1.2 #5: "One vendor saw unchanged runs move 1.6 points [W16-C23]".
      - §12.2 row 1 Evaluate: "Run the baseline 3× unchanged"; gate ">0.5 pt and >5% relative".
      - §11.6 #8.
    - Problem:
      - W16-C23 is AssemblyAI's hosted API "on a small slice". The Summary drops "on a small slice".
      - dictatr's awaited stream is reproducible ("Its sherpa Unified run reproduces asrlab's 9.58% plain and 8.09% normalized WER", README:205), so three unchanged runs will mostly show zero spread. Any spread can only come from real-time pacing (`stream1`).
      - A 0.5-point gate cannot be resolved on the current 24 dictations: the paired 95% interval was 5.7 points wide (+1.14 to +6.88, L1-C09).
      - The thresholds and the 100–300 files per slice all come from one vendor blog (W16-C21..C24), and this is not flagged.
    - Fix:
      - "Run 3× unchanged in real-time mode to measure timing-induced spread; in awaited mode expect identical output. Set the gate from the paired block-bootstrap interval, not run-to-run spread [W16-C19]. A 0.5-point gate needs a set far larger than 24 dictations (L1-C09 interval width 5.7 pt) (our recommendation)."
      - Mark W16-C21..C24 as "vendor blog".

11. **MEDIUM: The phonetic-matching gain is borrowed from a neural spellchecker tested on reference-drawn vocabularies.**
    - Location: §12.3 row "Phonetic matching over custom words (CMUdict, G2P at save time …)", Expected effect: "SpellMapper 6.4–21.4% relative (contested), precision 77–87%".
    - Problem:
      - SpellMapper is a non-autoregressive *neural* spellchecker with candidate retrieval (W3-C08 title). It is not CMUdict/G2P distance matching.
      - Its custom vocabulary was "capitalized multi-word phrases and rare words taken from that user's reference texts" (W3-C05). §12.6 itself warns such lists "overstate gains".
      - W3-C08 is cited as support, but it is counter-evidence for the proposed method: edit-distance retrieval "is slow, non-trainable, and may have low recall".
    - Fix: Expected effect: "Unmeasured for rule-based phonetic matching. A neural spellchecker gained 6.4–21.4% relative (contested) with vocabularies drawn from references [W3-C02, W3-C05]; edit-distance retrieval has low recall [W3-C08]."

12. **MEDIUM: The custom-words ordering fix rests on an anecdote that does not transfer to dictatr's polish.**
    - Location:
      - §12.2 row "Custom words: one longest-match-first pass …", Expected effect: "One user lost 3 of ~40 corrections to LLM-first ordering".
      - §1.3 #4.
    - Problem:
      - TypeWhisper's failure arose because "workflow prompts carry no information about the user's terms" (W13-C24). dictatr's polish prompt already contains "the user's preferred spellings" (L1-C14) and is guarded (L1-C13).
      - The ledger does not establish whether dictatr already runs custom words before polish, or in which order. L1-C12 only says whole-word, case-insensitive.
      - The expected effect comes from one user's issue and may not apply.
    - Fix:
      - Expected effect: "Unmeasured. One TypeWhisper user lost 3 of ~40 corrections when an LLM without the vocabulary ran first [W13-C23, W13-C24]; dictatr's polish already sees preferred spellings [L1-C14]."
      - Add a precondition: "first confirm the current order in internal/text [NFD]".

13. **MEDIUM: §10.5 "The export path fits" rests on the TDT v3 script, not Unified.**
    - Location: §10.5: "The export path fits. sherpa-onnx's Parakeet-TDT v3 script loads a local `.nemo` checkpoint …".
    - Problem:
      - W12-C23 and W12-C24 are the *TDT v3* export script. The installed model is an RNN-T Unified export (L1-C26; README:196 names `…parakeet-unified-en-0.6b-int8-non-streaming`). No claim shows the Unified export script or that the TDT script handles an RNN-T joiner.
      - The QUInt8-encoder recipe it describes is the one implicated in the int8 losses (W11-C01 "QUInt8 encoder"; W11-C05 "the cause is the int8 encoder"). §10 does not link this to §9's int8 findings.
      - This is TDT-sibling evidence presented as if it applied to Unified.
    - Fix: "The TDT v3 export script loads a local `.nemo` [W12-C23] and quantizes the encoder to QUInt8 [W12-C24]. Whether the Unified (RNN-T) export uses the same script is [NFD]. The same QUInt8 encoder recipe lost accuracy on TDT v3 [W11-C01, W11-C05], so re-export with the per-channel recipe [W11-C06] (our recommendation)."

14. **MEDIUM: The §12.4 joiner personalization row takes its number from a different experiment and ignores the int8 joiner.**
    - Location: §12.4 row "Joiner-only personalization from fp32 `.nemo` | Names | … | 30.9%→25.2% after 5 rounds; no gain if re-quantized between rounds".
    - Problem:
      - The 30.9→25.2% WER (W12-C33) is Google's continuous-personalization simulation (Sim 2021). It is not a names result. The names evidence is a different paper (W12-C29/W12-C30, Sim 2019).
      - The sherpa export quantizes the joiner to QInt8 (W12-C24). Small joiner deltas are exactly what quantization erased (0.2% vs 5.6% weight change, W12-C34), and the row does not address this.
    - Fix:
      - Expected effect: "Names: recall 2.4%→64.4–73.5% with user corrections on a hard-names set [W12-C29, W12-C30]. Overall WER 30.9→25.2% in Google's simulation without re-quantization [W12-C33]."
      - Cost/risk: "the int8 joiner may erase the update [W12-C34]; ship the adapted joiner in fp32 (small, inferred) and gate on exported WER".

15. **MEDIUM: "Points the other way on freezing" compares results that measure different things.**
    - Location:
      - §10.1: "Parakeet-TDT evidence points the other way on freezing."
      - §10.6 row 2: "TDT evidence and older work disagree."
    - Problem:
      - W12-C12 measures *target-domain* accuracy (Test1, dysarthric) when the decoder and joint are frozen.
      - W12-C40 (secondary, contested) measures *forgetting on the original domain* when only the encoder is updated.
      - W12-C10 is about subsets of layers, not decoder/joint freezing.
      - The two results are compatible, so presenting them as a disagreement is over-association. The table row also cites contested and secondary claims without markers.
    - Fix:
      - §10.1: "On dysarthric speech, freezing the TDT decoder and joint lowered target-domain accuracy (contested) [W12-C12]. A secondary report says encoder-only updates limit forgetting on the original domain (secondary, contested) [W12-C40]. The two measure different things."
      - Row 2: "A/B freeze vs unfreeze, scoring both the user set and the regression set (contested evidence)".

16. **MEDIUM: Adaptation row 1 invents a ~1 h threshold and leads with adapters that add compute.**
    - Location: §10.6 row 1: "Fine-tune a small part of the model (encoder adapters ≤0.5% of params, or the joint layers) … overfitting with under ~1 h of data".
    - Problem:
      - "~1 h" is not in the ledger. W12-C03 spans 28 min–7.5 h. W12-C35 sees degradation after ~11 min unless gates reject bad models.
      - Encoder adapters add per-layer compute (§10.5, inferred), and merging them is [NFD]. That conflicts with "keep its size and speed" (§10 intro) and the 100 ms bar. §10.6 row 7 says to prefer shape-preserving updates.
    - Fix: "Fine-tune the joint layers first (shape-preserving [W12-C27, W12-C32]); use encoder adapters ≤0.5% only if they can be merged or pass the 100 ms p90 bench. Risk: degradation seen after ~11 min of data without acceptance gates [W12-C35]; adaptation data ranged 28 min–7.5 h [W12-C03]."

17. **MEDIUM: The Summary states edge-word loss as a dictatr fact, but it was measured in other apps.**
    - Location: §1.2 #4: "Capture loses edge words. Word overlap was 67–92% without pre-roll …".
    - Problem:
      - W13-C21 is TypeWhisper on macOS, where the engine starts only after the press (~130 ms, W13-C20). W13-C11 is Hex.
      - dictatr's own capture has not been measured for edge loss.
      - Read-dictation deletions are 17/106 (L1-C01).
    - Fix: "In other dictation apps, capture lost edge words: TypeWhisper's word overlap was 67–92% without pre-roll … [W13-C21]; Hex kept the final word on 2/10 clips released 200 ms early [W13-C11]. dictatr's edge loss is unmeasured [NFD]."

18. **MEDIUM: §12.4 and §6.8 disagree on combining with the zipformer, and the "Don't" row leaves out a counterexample.**
    - Location:
      - §12.4 row "Confidence-weighted merge with the zipformer", Expected effect: "Weighted beat unweighted voting in 40/48 cases by 0.1–1.5 pt".
      - §12.5 row "Unweighted zipformer vote … (18.1 vs 16.4)".
      - §1.2 #6.
    - Problem:
      - §6.8 #3 says "Avoid a ROVER of two systems. Two voters tie on every disagreement". The plan instead keeps a two-system merge and uses W6-C06's multi-system CRF ROVER result as the expected effect.
      - The W6-C28 quote itself shows Portuguese, where the ensemble (21.9) *beat* the best single teacher (22.8). The Summary's "Unweighted ensembles lost to the best single system" leaves this out. The ensembles are distillation teachers, not dictation.
    - Fix:
      - §12.4: "Zipformer nominates alternatives only (no vote); expected effect unmeasured for two systems [NFD; W6-C06 is multi-system]".
      - §1.2 #6 / §12.5: "teacher ensembles lost to the best single model in Spanish and French and won in Portuguese [W6-C27, W6-C28]".

19. **MEDIUM: "44 ms on an H100" adds hardware the ledger does not state.**
    - Location: §12.4 row "Small specialized corrector", Cost/risk: "44 ms on an H100".
    - Problem:
      - W5-C17's claim and quote say only "Our ECLM runs at 44 ms". No hardware is given, and the CPU cost is [NFD] (§6.9).
      - §6.8 #6 calls the ECLM "near budget" while §12.4 defers it, and neither mentions W5-C04 (little room at low baseline WER). dictatr's read WER is ~4–5%.
    - Fix: Cost/risk: "44 ms, hardware not stated [W5-C17]; CPU latency and size [NFD]; little room when baseline WER is low [W5-C04]". Reconcile §6.8 #6 with the deferral.

20. **MEDIUM: The plan neither ranks nor rejects several section recommendations.**
    - Location: §12.2–12.5 as a whole.
    - Problem: Recommendations that appear nowhere in §12, not even under "Don't":
      - §7.6: WFST ITN via `rule_fsts`, and newline injection as key events.
      - §8.5: the PipeWire noise-suppression/AGC A/B against raw capture, and clipping/peak logging.
      - §9.8 #6: per-machine optimized-graph cache.
      - §4.7 #4: "Test the built-in homophone replacer first, since it is free". §12 only lists it as an open question.
      - §5.7: personal LM and beam-regression diagnosis.
      - §10.6: text-only/TTS adaptation, name personalization, gated updates.
      
      The brief's decision is "A ranked list"; silent omissions make the ranking incomplete.
    - Fix: Add each of these to a tier or to "Don't" with a one-line reason and cids. For example, PipeWire A/B under §12.2 (free, W8-C05..C08); ITN `rule_fsts` under §12.3 (W7-C06..C08); homophone replacer under §12.3 (L1-C15, L1-C17).

21. **LOW: "Lists drawn from references overstate gains" is not stated by the cited claims.**
    - Location: §12.6: "Build vocabulary slices from earlier dictations plus distractors; lists drawn from references overstate gains [W3-C05, W1-C05]".
    - Problem: W3-C05 only describes how SpellMapper built its lists. W1-C05 reports a 50% rare-word WER cut using reference words plus 500 distractors. Neither says the gain is overstated.
    - Fix: Add "(inferred)", or cite a claim that measures real-world contexts against synthesized ones, if the ledger has one.

22. **LOW: Weak sources carry Do-first effects without being flagged.**
    - Location: §11.1–11.2, §12.2.
    - Problem:
      - Several sources are a personal blog guide (hedwards.dev): W13-C04, C05, C06, C07.
      - The Do-first expected effects each rest on a single GitHub PR or issue: W9-C26 (an experimental repo), W13-C21 (one PR author), W13-C23 (one user's history), W11-C23 (one PR).
      - Gate thresholds come from a vendor blog (W16-C21..C24).
      - None of these is marked as blog, single report or vendor.
    - Fix: Add "(single report)", "(blog)" or "(vendor blog)" after these cids in §11 and in the §12.2 Expected-effect cells. Change the §12.2 header from "strong evidence" to "cheap to test; evidence from single external reports or local probes".

23. **LOW: The baseline WER differs between the plan, the brief and §12.1's own comparison.**
    - Location: §12.1: "the production stream makes 106 errors over 2,152 words (4.93% WER)".
    - Problem:
      - The brief and README give the same stream as 4.37% (whisper normalization) and 5.65% (plain).
      - L1-C09 (cited in the same paragraph) says 5.65% plain.
      - 4.93% is the census's own normalization (L1-C01 "levelled"), and this is not stated.
    - Fix: "4.93% WER under the census's normalization (4.37% whisper-normalized, 5.65% plain in the README) [L1-C01, L1-C09]".

24. **LOW: §10 leaves out the conditions behind several numbers.**
    - Location:
      - §10.4: "Names start out very poor. Baseline proper-name recall was 2.4%".
      - §10.2: "to 15.0% WER, a 36.2% relative gain".
      - §10.3: "Training on TTS-synthesized LibriSpeech text gave 45.5% WER".
    - Problem:
      - 2.4% is on "a dataset that we designed to contain names … difficult to recognize" (W16-C11). §11.3 says "hard names" but §10.4 generalizes.
      - The 15.0% target domain is SLURP (W12-C15 excludes SLURP from pretraining), and that is not named.
      - The 45.5% comes from training a Conformer-M on synthetic audio alone (W12-C19 "to train a conformer-m"), not from fine-tuning, which is what §10.6 proposes.
    - Fix: "On a set built from hard-to-recognize names, baseline recall was 2.4% [W16-C11, W12-C30]"; "on SLURP"; "A Conformer-M trained only on synthetic speech gave 45.5% vs 6.3% with real audio on test-other [W12-C19]".

25. **LOW: Mismatched evidence and missing markers in §12.3, §12.5 and §11.**
    - (a) §12.5 "Local prompted LLM on 1-best … 1B corrector needs 3.8 GB" [W5-C23]: Ultravox-1B is a 1.92B-parameter *SpeechLM* corrector, not a prompted text LLM on 1-best. Fix: "a 1.92B SpeechLM corrector needs ~3.8 GB [W5-C23]".
    - (b) §12.3 "timestamp dedupe with 1–3 frames slack" [W17-C19]: W17-C19 is NVIDIA's 240 ms *evaluation* tolerance for an 80 ms frame rate, not a dedupe rule. Fix: mark "(inferred from W17-C19's 80 ms frames)".
    - (c) §11.6 #6 cites W16-C08 and W16-C09 without "(secondary)", although §11.3 marks them.
    - (d) §11.1 "stopped unwanted substitutions but left more mistakes uncorrected" drops W13-C05's "while preserving useful corrections" and its "starting point to test" hedge.
