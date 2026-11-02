# RT2: red team of §5 (language models), §6 (correction/confidence), §7 (formatting/ITN/scoring)

Scope: sections 5–7 of `report.md`. I also checked the summary and plan wherever they restate these sections. Evidence comes from `sections/12-plan.claims.jsonl` (quotes), `brief.md`, `_local/census.md` and the dictatr source at the working tree (`internal/text/cleanup.go`, `internal/daemon/workers.go`, `internal/config/config.go`). Repo facts that are not in the ledger are marked as such.

Severity counts: high 5, medium 10, low 10.

---

1. **HIGH: §7.6 contradicts itself, and it breaks §6.8 #1.**
   - Location: §7.6, "**Try WFST ITN via sherpa-onnx `rule_fsts`/`rule_fars`.**" and "**Command layer before ITN.** Match commands on case- and punctuation-normalized tokens…".
   - Problem: with `RuleFsts` set, ITN runs inside the sherpa-onnx recognizer, before Go receives any text. A Go command layer therefore cannot run "before ITN", so the two bullets cannot both be followed. ITN also rewrites `Text` but not `Tokens`/`YsLogProbs`. That breaks the token→word confidence mapping that §6.8 #1 and §5.7 bullet 5 depend on. §6.7 already raises this ("text and tokens may diverge (inferred)"), but §7.6 never connects it to its own advice.
   - Evidence: W6-C16 quote: `r.text = applyinversetextnormalization(std::move(r.text)); r.text = applyhomophonereplacer(...); ss[i]-setresult(r);`. The rewrite runs on `r.text` only, inside `offline-recognizer-transducer-nemo-impl.h`.
   - Fix: add to the ITN bullet: "sherpa-onnx applies rule FSTs inside the recognizer, before dictatr sees the text, and rewrites only `Text`, not `Tokens` or `YsLogProbs` [W6-C16]. So either (a) run commands and confidence on the pre-ITN result and apply ITN in Go afterwards, or (b) accept that commands see ITN output. Re-check the confidence mapping (§6.8 #1) with ITN on (inferred) [W6-C16]." Rename the command bullet to "Command layer on the decoder's text, ITN last" so the ordering can actually be built.

2. **HIGH: the ECLM gets the smallest model's size, a latency of unknown origin and the best model's gains at once (§6.4 table, §6.8 #6, plan §12.4).**
   - Location: §6.8 #6, "**Small ECLM is the only trained corrector near budget.** 69M-class at 44 ms [W5-C16, W5-C17]". §6.4 row: "69M–1B params; WER falls with size; 44 ms | −24% CHiME-6…". Plan §12.4: "44 ms on an H100".
   - Problem: no claim ties 44 ms to the 69M model or to any CPU. W5-C16 says WER *falls* as size grows from 69M to 1B, so the −24/−13/−7% gains (W5-C14) are not shown for the 69M model. The plan's "H100" appears in no ledger claim. If it is true, it contradicts "near budget" on a Ryzen CPU. No size in MB is given anywhere (§6.9 itself lists it as [NFD]). "The only trained corrector near budget" is also false within this report: §3.3 cites SpellMapper's 67M BERT corrector [W3-C04].
   - Evidence: W5-C17 quote "Our ECLM runs at 44 ms" (no size, no hardware). W5-C16 quote "WER decreases consistently as model size increases from 69M to 1B". W3-C04 quote "pre-trained BERT model with 67M parameters".
   - Fix (§6.8 #6): "**A small specialized corrector is the only trained option worth a trial.** Gu et al.'s ECLM ranges from 69M to 1B parameters, and WER falls with size [W5-C16]. They report 44 ms, but the ledger states neither the model size nor the hardware for that figure [W5-C17]. CPU latency and MB are [NFD]. Gains were on conversational sets [W5-C14]. Gate on evaldaemon ≤ 100 ms p90 and ≤ ~300 MB (our recommendation)." Change the §6.4 cell to "69M–1B params; 44 ms (size/hardware not stated)". Plan §12.4: drop "on an H100" unless a claim with that quote is added.

3. **HIGH: §5.7 recommends a personal LM with no way to run it in dictatr.**
   - Location: §5.7, "**Build a personal LM from user text, start with a keyword list.** A 200-keyword LM worked for boosting [W2-C09]… Evaluate on the 24 dictations plus a held-out personal set".
   - Problem: the same section rules out both routes such an LM could take. Bullet 1 says not to ship `LmConfig`, because it is beam-only and takes an ONNX RNN LM, not an n-gram or keyword list [W2-C15, W2-C17]. Bullet 3 treats greedy fusion as a high-risk prototype. W2-C09's 200-keyword result came from NGPU-LM GPU greedy fusion. W2-C21's per-user gains came from UserLibri's own text-only method, not anything dictatr can load. The evaluation plan has no latency or memory gate, and the plan (§12) never schedules this item.
   - Fix: make it conditional and gated: "**Only if the greedy-fusion prototype (bullet 3) passes its gate:** build a per-user n-gram from custom words and accepted corrections. NGPU-LM's 200-keyword LM worked on GPU greedy fusion [W2-C09]. UserLibri's text-only personalization lowered per-user WER [W2-C21]. Neither has been run on CPU or on Parakeet Unified [NFD]. Accept only with ≤ 100 ms added p90 and ≤ ~300 MB, scored on rare/OOV errors on the 24 dictations and on a held-out personal set (our recommendation) [L1-C02]." Until then, route user text into the custom-word and phonetic-matching path (§3).

4. **MEDIUM: "requires modified beam search" and "no greedy-path LM option" have no citation that states them.**
   - Location: §5.7 bullet 1, "It requires modified beam search, which already raised WER… [L1-C07]". §5.4, "There is no greedy-path LM option in the config [L1-C15]".
   - Problem: L1-C15 lists the decoding methods. L1-C16 gives `Model`/`Scale`. Neither quote says the LM is ignored under `greedy_search`. The nearest support is W2-C17/W2-C18, which describe `--lm-scale` as "lm model scale for rescoring". This claim is load-bearing for a "Do not ship" decision.
   - Fix: "The ledger has no source stating that sherpa-onnx's offline LM is used only with `modified_beam_search`. The example describes the scale as 'for rescoring' [W2-C17, W2-C18], which suggests beam-only use (inferred)." Either add a primary claim from `offline-recognizer-transducer-impl.h` or the NeMo impl showing LM use only in the beam decoder, or keep the "(inferred)" marker.

5. **HIGH: summary top action #4 and plan §12.2 recommend an ordering dictatr already ships, and §6 never states the real order.**
   - Location: §1.3 #4, "Run custom words as one longest-match pass before LLM polish". Plan §12.2 row: "Custom words: one longest-match-first pass on tokens, before LLM polish". §6.1 lists the three hooks without their order.
   - Problem: in the repo, custom words already run before polish and already match longest key first. The TypeWhisper evidence (W13-C22/C23/C25) describes another product's bug. Spending a top-5 action on it misdirects effort.
   - Evidence (repo, not in the ledger): `internal/text/cleanup.go:4-5`, "Order: joined turn transcripts -> custom words -> filler removal -> joined-word respacing -> spoken emoji -> optional LLM polish -> guard". `SortedKeys` (cleanup.go:81-91) sorts by length, descending. `workers.go:131-142` runs `text.Cleanup` before `polishText`. Polish also receives the vocabulary as PREFERRED_VOCABULARY (L1-C14), which addresses W13-C24.
   - Fix: add an L1 claim quoting cleanup.go:4-5 and add one sentence to §6.1: "Custom words already run before polish, longest key first, and polish sees the vocabulary [L1-C14]." Replace §1.3 #4 and the §12.2 row with what is still open, e.g. "token-boundary matching, validation at load, and a term-survival test through polish". Keep the blank-penalty half of #4.

6. **MEDIUM: §7.6 proposes a filler rule that already ships, and drops a contested marker.**
   - Location: §7.6, "**Fillers: optional, measured.** A rule that drops um/uh and collapses immediate repeats is cheap… [W7-C28, W7-C29, W7-C25, W7-C26]".
   - Problem: dictatr already removes `um|uh|mm|hmm|erm` by regex, on by default. The polish prompt also removes fillers and resolves false starts. The brief lists filler removal as existing post-processing. The only new piece is repeat collapsing, which has no evidence and can delete real repeats ("had had", "that that"). W7-C28 is contested but is cited here without "(contested)" (§7.3 marks it). Measuring "fluent-word error" (W7-C25) needs disfluency-annotated references, which dictatr's sets are not shown to have.
   - Evidence: brief "Existing post-processing… filler removal". Repo: `cleanup.go:22` fillerRe, `config.go:167` `Filler: true`, `polish.go:9-10` "remove filler words, resolve false starts".
   - Fix: "**Fillers: measure what ships.** dictatr already drops um/uh/mm/hmm/erm and the polish prompt removes false starts (brief). Score raw vs cleaned output with fillers in and out of the reference. Add repeat collapsing only if it wins on a set with legitimate repeats (our recommendation) [W7-C28 (contested), W7-C25]."

7. **HIGH: the polish recommendations (§6.8 #2, #4) skip the latency, memory and offline bar.**
   - Location: §6.8 #2, "Send to polish only spans where the live zipformer and Parakeet disagree or confidence is low". §6.8 #4, "measure the guard's reject rate and WER delta in evaldaemon".
   - Problem: polish calls an OpenAI-compatible endpoint (local Ollama or remote) with a 12 s timeout. The brief calls it "optional remote-LLM polish" and requires "Fully offline… ≤ 100 ms added p90… ≤ ~300 MB". Neither bullet measures polish latency or memory, or notes that a remote endpoint breaks the offline requirement. Wispr's own budget is < 200 ms for the LLM alone [W5-C28], twice the bar. The WER delta is also confounded: the prompt removes fillers and false starts, but Whisper-style `wer_normalized.py` removes only fillers [W7-C17]. Removed repetitions will be scored as deletions against verbatim references.
   - Evidence (repo): `workers.go:157-158` `client.Complete(... Timeout: 12 * time.Second)`. `app.js:675` "A remote endpoint receives your text".
   - Fix: add to #2 and #4: "Polish is an external LLM call outside the ≤ 100 ms / ≤ 300 MB bar and, if remote, outside the offline requirement (brief). Report its p50/p90 and RSS in evaldaemon next to the reject rate. Score its WER delta against references with disfluencies marked, since `wer_normalized.py` drops only fillers [W7-C17]." In #2, state that gating aims to cut how often polish is called, not to make it fit the bar.

8. **MEDIUM: "Prompted LLMs hurt strong ASR" is missing the contested marker and is over-generalized.**
   - Location: §6.8 #4, "Prompted LLMs hurt strong ASR [W5-C12, W6-C29]".
   - Problem: W5-C12 is contested but has no "(contested)" here (§6.3 marks it). W6-C29 is one LLM (GPT-3.5) on one set, and the same table shows GPT-3.5 *cut* WER for Whisper tiny (−21.9%) and medium (−15.0%). "Strong" is not defined for Parakeet Unified.
   - Fix: "Prompted LLMs made LibriSpeech WER worse in Gu et al. (contested) [W5-C12], and GPT-3.5 raised Whisper Large V3 dev-clean WER 3.11→3.34 while lowering it for tiny and medium [W6-C29]."

9. **MEDIUM: the confidence-gate recommendations omit counter-evidence that is in the ledger, and count deletions as flaggable.**
   - Location: §5.7, "**Use log-probabilities as a cheap confidence gate.** … Measure precision of flagged tokens against census errors". §6.8 #1, "test whether low values mark the 106 dictation errors".
   - Problem: W16-C30 (contested) is absent from both §5 and §6. It reports that confidence classifiers "frequently miss errors or generate many false positives" and that confidence-based error detection "neither improved correction efficiency nor was perceived as helpful". §5.7 also omits overconfidence [W6-C09] and the deletion blind spot [W6-C11]. Of the 106 errors, 17 are deletions [L1-C01], which token confidence cannot mark [W6-C11]. The achievable target is 89 (76 substitutions + 13 insertions).
   - Fix: §6.8 #1: "test whether low values mark the 89 substitution and insertion errors; the 17 deletions have no token to score [L1-C01, W6-C11]." Add to §6.7 and §5.7: "In a 36-person study, confidence-based error detection missed errors or raised many false positives and did not speed correction (contested) [W16-C30]." Add [W6-C09, W6-C11] to the §5.7 bullet.

10. **MEDIUM: §6.8 #5 sets a trigger that would not unlock N-best correction (inconsistent with §5.8).**
    - Location: §6.8 #5, "Defer N-best LLM correction. Beams are worse than greedy today [L1-C07]… Revisit only if beam WER is fixed". §6.2, "So the beams needed for an N-best are themselves currently worse than greedy".
    - Problem: §5.8 says "sherpa-onnx offline N-best output not evidenced [NFD]". The Go result struct has one `Text`/`Tokens`/`YsLogProbs` [L1-C20, W6-C14], with no N-best list. Fixing beam WER alone would not provide an N-best. The §6.2 inference also conflates top-1 quality with list diversity.
    - Fix: "Revisit only if (a) sherpa-onnx exposes an N-best list through the Go API (not evidenced, §5.8) and (b) a beam configuration matches greedy on asrlab [L1-C07, L1-C20]." In §6.2 replace the last sentence with "dictatr's beam path is currently worse than greedy [L1-C07], and the Go result carries only one hypothesis [L1-C20]."

11. **MEDIUM: the ensemble counter-evidence is cherry-picked (§6.6, also §1.2 #6 and plan §12.5).**
    - Location: §6.6, "Ensembles were worse than a single teacher in Doutre et al.'s Spanish (18.1 vs 16.4) and French (20.2 vs 18.8) results [W6-C27, W6-C28]". §1.2 #6, "Unweighted ensembles lost to the best single system".
    - Problem: the W6-C28 quote contains the full table. For Portuguese the teacher ensemble (21.9) *beat* the best single teacher (22.8, YT-RNNT). Students distilled from the ensemble were best or near-best in every language (16.4, 20.5, 16.7). These are non-streaming teachers built for distillation, which is a different setup from merging a live streaming hypothesis. "Lost" is 2 of 3 languages.
    - Fix: "In Doutre et al., the teacher ensemble was worse than the best single teacher for Spanish (18.1 vs 16.4) and French (20.2 vs 18.8) but better for Portuguese (21.9 vs 22.8) [W6-C27, W6-C28]." Apply the same change to §1.2 #6 ("lost in 2 of 3 languages") and to the plan's Don't row.

12. **LOW: §5.2 "All of these numbers come from beam search" overreaches its citation.**
    - Location: §5.2, "All of these numbers come from beam search, not greedy decoding [W2-C13]."
    - Problem: W2-C13 covers only icefall's beam-size-4 numbers. The quotes for W2-C11 (LODR study) and W2-C12 (ILME) do not state the decoding method.
    - Fix: "The icefall numbers use beam size 4 [W2-C13]; the ILME and LODR studies' quotes do not state greedy results (inferred) [W2-C11, W2-C12]."

13. **MEDIUM: §5.7 bullet 2 applies an LM-fusion mechanism to a beam regression that used no LM.**
    - Location: §5.7, "**Diagnose the beam regression before any fusion.** … NGPU-LM saw no beam gain without LM [W2-C06]; blank dominance drives deletions [W2-C04]."
    - Problem: W2-C04 is about "directly combining transducer and language model scores". dictatr's 12.06% vs 10.28% regression had no LM [L1-C07], and nothing shows it is deletion-driven. Citing W2-C04 suggests a cause that has not been observed.
    - Fix: "First break the regression into S/D/I. If deletions dominate, sweep blank penalty; blank dominance raised deletions when LM scores were added in NGPU-LM's tests [W2-C04], but that was not tested without an LM (our recommendation)."

14. **MEDIUM: §5.7 bullet 3 hides a large build cost and contradicts the plan's mechanism.**
    - Location: §5.7, "Implement two-stage blank/non-blank greedy fusion [W2-C05] in a custom decode loop with a small token n-gram." Plan §12.4: "Greedy boosting tree or n-gram fusion in a patched decoder… C++ fork".
    - Problem: the Go API exposes only config and final results (L1-C15, L1-C20) and no per-step joiner logits. A "custom decode loop" therefore means re-implementing RNN-T greedy decoding over raw ONNX Runtime in Go, or forking sherpa-onnx C++ (as the plan says). The brief asks whether each technique "can be built in dictatr's Go + sherpa-onnx 1.13.8 stack", and §5 does not answer. Missing context: Unified's vocabulary is only 1024 tokens + blank [L1-C26]. That makes per-step full-vocabulary n-gram scoring far smaller than the authors' general framing in W2-C08 (inferred). Worth stating, because it moves the CPU-cost risk.
    - Fix: "This needs either a sherpa-onnx C++ fork or a Go reimplementation of greedy RNN-T over ONNX Runtime; the Go API exposes no per-step logits [L1-C15, L1-C20]. With 1024 tokens [L1-C26], full-vocabulary scoring per step is small relative to the authors' setting (inferred) [W2-C08 (contested)]." Align the wording with plan §12.4.

15. **LOW: N-best rescoring is presented without cost or the counter-evidence in the ledger.**
    - Location: §5.5, "ProGRes… reported 5% to 25% relative WER gains across recognizers [W2-C26]". The §5.6 counter-evidence table has no rescoring row.
    - Problem: the W2-C26 quote names GPT-3.5 Turbo, GPT-4 Turbo and Llama-3 as generators and scorer, far outside ~300 MB and offline. Counter-evidence present in the ledger is missing: W4-C08 (GPT-2 rescoring gained < 0.1 WER on Switchboard/CallHome under every setting) and W4-C11 (rescoring trades deletions for insertions).
    - Fix: append "(using GPT-3.5/4 Turbo and Llama-3, far outside dictatr's budget) [W2-C26]". Add a §5.6 row: "Rescoring | GPT-2 rescoring did not improve SWB/CH WER by ≥ 0.1; deletion gains bring insertions | W4-C08, W4-C11".

16. **LOW: the Whisper-LM row omits that the gains are for low-resource languages.**
    - Location: §5.6, "Whisper-LM: up to 51% in-distribution and 34% OOD gains (contested)".
    - Problem: the source title is "Improving ASR Models with Language Models for Low-Resource Languages", and the negative results are Spanish. English transfer is untested.
    - Fix: "Whisper-LM, low-resource languages: up to 51% in-distribution and 34% OOD gains (contested)…".

17. **MEDIUM: "Keep hotword scores ≤ 3" is unsupported and contradicts the plan's Don't list.**
    - Location: §5.7, "**Keep hotword scores ≤ 3 and BPE-encoded if tried at all**, with a no-hotword file in the test set [L1-C22, L1-C25]".
    - Problem: L1-C24 reports score 3 only on the two target files. Its quote does not say whether score 3 also ran away on fleurs-0000 (the file without the word). The sample is 3 files, and score 3 fixed 1 of 4 errors. Plan §12.5 lists "Stock beam-search hotwords" as **Don't**, and §5.7 bullet 1 says not to ship the beam path. The bullet half-endorses what two other places reject.
    - Fix: drop the bullet, or rewrite: "Stock hotwords stay off (plan §12.5). If ever re-probed, use BPE pieces [L1-C22] and include a file without the term; scores 5 and 8 ran away on it [L1-C25], and score 3 was not reported on it [L1-C24]."

18. **MEDIUM: the WFST ITN recommendation rests on a secondary source and an unverified English FST.**
    - Location: §7.1, "In sherpa-onnx v1.13.8 the offline recognizer takes several comma-separated FSTs in `rule_fsts`… (secondary) [W7-C08]". §7.6, "Use WeTextProcessing's English FST first… Check p90 latency added stays ≤ 100 ms in evaldaemon (our recommendation) [W7-C01]".
    - Problem:
      - (a) Primary claims are available but unused: L1-C15 (Go `RuleFsts`/`RuleFars` fields) and W6-C16 (offline NeMo path applies ITN).
      - (b) W7-C07 is the *online* example, while the recommendation is offline.
      - (c) No claim shows that WeTextProcessing ships an English ITN FST loadable as a single sherpa-onnx rule FST. W7-C06 says only that English is in the package. [INFERENCE] WeTextProcessing builds separate tagger and verbalizer FSTs, so compatibility is a real risk.
      - (d) W7-C01 says nothing about latency, and there is no ≤ 300 MB check.
      - (e) Plan §12.3 recommends "rule-based formatting on normalized tokens" instead. The two sections disagree on the mechanism.
    - Fix: cite [L1-C15, W6-C16] for offline support and keep W7-C08 as secondary. Add "Whether WeTextProcessing's English ITN loads as a sherpa-onnx rule FST is unverified [NFD]". Gate on "≤ 100 ms added p90 and ≤ ~300 MB RSS in evaldaemon (our recommendation)" with no W7-C01 cite. Reconcile with plan §12.3 by picking one mechanism or listing both as alternatives.

19. **LOW: "loses badly on decimals" is overstated.**
    - Location: §7.6, "**Avoid naive word2number.** It loses badly on decimals [W7-C04]".
    - Problem: W7-C04 gives only word2number's own scores (98.5% CARDINAL, 78.65% DECIMAL) and says they are lower than NeMo ITN's. NeMo's score is not in the ledger, so the size of the gap is unknown.
    - Fix: "It scored 78.65% exact match on DECIMAL, below NeMo ITN [W7-C04]."

20. **LOW: three WERs for the same 24 dictations are never reconciled, despite §7.5 on scoring.**
    - Location: §5.1/§6.1, "106 errors over 2,152 reference words… (4.93% WER) [L1-C01]". The plan and §2.3 use 5.65% [L1-C09]. The brief gives 4.37% (Whisper-normalized).
    - Problem: `_local/census.md:3` says the census uses its own Whisper normalization without merging compounds, "so WERs run slightly above experiments/eval/wer_normalized.py (dictation 4.37%…)". The report never says 4.93% is a census-specific score, so readers may compare it against wer_normalized.py outputs. The census source is also `experiments/results/gpu/…`, which may not be the CPU int8 production path.
    - Fix: at first use, "4.93% under the census's scoring (Whisper normalization, compounds not merged); `wer_normalized.py` gives 4.37% on the same run [L1-C01]". In §7.5 add one line listing the three numbers and which scorer produced each.

21. **LOW: §7.5 blurs the Open ASR Leaderboard's normalization with what dictatr's scorer actually removes.**
    - Location: §7.5, "Punctuation, casing and disfluencies (fillers, repetitions, repairs) are removed [W7-C22]". §7.6, "Keep `wer_normalized.py` (Whisper-style)".
    - Problem: W7-C22 describes the leaderboard's *normalized reference transcriptions*. Whisper's normalizer drops only listed fillers [W7-C17], not repetitions or repairs. Repeat collapsing (§7.6) and polish false-start removal (§6) will therefore show as deletions under dictatr's scorer. §7 never states this.
    - Fix: add to §7.5: "Whisper's normalizer drops only hmm/mm/mhm/mmm/uh/um [W7-C17]; repetitions and repairs stay in the reference, so removing them scores as deletions unless the references are disfluency-cleaned (inferred) [W7-C22]."

22. **LOW: weak sources carry two §7.6 recommendations without a flag.**
    - Location: §7.6, "**Inject newlines as key events, not typed text.** … [W15-C28]" and "**Do not track capitalization state across cursor moves** … [W15-C16, W15-C14]".
    - Problem: W15-C28 is a single GitHub issue report (Vocalinux #955, 2026-10-15). W15-C15/C16 come from a 2022 personal blog (Ataraxy). Both are PRIMARY by quote, but they are single anecdotal reports.
    - Fix: append "(one user's issue report)" to the newline bullet and "(community blog, 2022)" to the capitalization source mention.

23. **LOW: hedges dropped in §5.**
    - Location: §5.3, "It closed more than 50% of the greedy-to-beam gap out of domain"; §5.6 table, "NeMo: higher LM weights on non-blank only cause excess blanks and deletions".
    - Problem: the quotes say "can eliminate more than 50%" (W2-C02) and "this can lead to excessive blank predictions" (W2-C19).
    - Fix: "It can close more than 50%…" and "…can cause excess blanks and deletions".

24. **LOW: a wrong cite and a non-transferable threshold in §6.8 #2.**
    - Location: §6.8 #2, "Gate correction on disagreement + low confidence… [L1-C14, W6-C17, W6-C07]".
    - Problem: W6-C07 is about two-system combination with multiple hypotheses per system beating 1-best ROVER. It does not support disagreement gating. W6-C17's 0.7 is a Whisper word *probability* threshold, and Parakeet log-prob scale and calibration are unknown (§6.9).
    - Fix: drop W6-C07 here. Add "thresholds must be re-tuned on Parakeet log-probs; Whisper's 0.7 does not transfer (inferred) [W6-C17]".

25. **LOW: §6.7 and §6.9 disagree about online log-probs.**
    - Location: §6.7, "The online result struct lists tokens and timestamps but no log-probs [W6-C24]"; §6.9, "Does the online zipformer expose per-token confidence via the Go API? [NFD]".
    - Problem: §6.7 answers the question that §6.9 lists as open. The W6-C24 quote also shows a `json` field whose contents are unexamined, so "no log-probs" is not fully established.
    - Fix: §6.7: "The online result struct has no log-prob field; its `json` field was not examined [W6-C24]." Change §6.9 to "Does the online result's `json` carry per-token scores? [NFD]".
