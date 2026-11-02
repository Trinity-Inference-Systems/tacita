## 13. Method, verification and retractions

### 13.1 How this report was made

This report follows the research pipeline in `~/foundry/research_pipeline/PROCEDURE.md`, run unattended because the request pre-authorized it. The human review happens at the end, on this report and `digest.md`. Everything for the run lives in `runs/20261102-dictation-wer/`:
- **Inputs:** `brief.md` with two amendments and one correction, and `tasks.jsonl`.
- **Ledgers:** `threads/*/{sources,claims}.jsonl` and `repairs.jsonl`.
- **Gate outputs:** `verification.md`, `verify_report.json`, `entailment*.json*`.
- **Local evidence:** `_local/`.

- **Threads.** There were 17 web threads in three waves.
  - Wave 1 covered accuracy outside the model: W1–W8.
  - After the user widened the scope, wave 2 covered speed and same-model levers (W9–W13) and wave 3 the tooling around the model (W14–W17).
  - One local thread, L1, came from dictatr's committed results, its code, the installed model files, this machine's audio configuration and three probes.
  - Caps per web thread: 25 research calls, 12 page reads, 2 search phrasings per fact, and no subagents.
- **Sources.** 427 sources were considered: 252 kept, 173 rejected with a reason, 2 unreachable. The kept web sources by class are 66 preprints, 34 peer-reviewed papers, 60 documentation pages, 25 official repositories, 23 code sources, 20 forum threads, 11 vendor pages and 5 blogs. 15 local files were kept for L1.
- **Claims.** The ledgers hold 593 atomic claims: 555 PRIMARY (each with a verbatim quote from a page read in full, or from a snapshotted local file), 35 SECONDARY and 3 HEARSAY. One claim was dropped.
- **Local evidence (L1).**
  - `_local/census.py` classifies every error of the shipped recognizer in the committed hypothesis files using CMUdict and wordfreq. Its output is `_local/census.md`.
  - `_local/probe/main.go` is research scaffolding, not product code. It loads the installed Parakeet Unified model through sherpa-onnx 1.13.8 and records per-token log-probs and hotword behaviour in `_local/probes.md`.
  - `_local/src/` holds byte-identical snapshots of the dictatr files, the sherpa-onnx Go binding and this machine's PipeWire/WirePlumber microphone configuration that L1 quotes.
- **Infrastructure.** dev1 was down. Search went through `web_search`'s fallback provider and pages through the `read` tool, and sources were seeded through the same tool (`seed_srcs_omp.py`). The Hugging Face arXiv mirror was not needed. The vault commit (A7) waits for dev1 and for your review.

### 13.2 Verification

- **Substring gate (`verify_local.py`).** Every PRIMARY quote was checked against the seeded source text or the snapshotted local file. All quotes matched: directly, or as fuzzy matches that differ only in normalization. Gate status: green, with 0 errors. The 138 warnings are partial or missing source dates and one unreachable SECONDARY source.
- **Entailment gate (`entailment.py`), claims.** Two independent judges, J1 and J2, labelled every PRIMARY claim, and a third judge broke ties.
  - Agreement between J1 and J2 was 0.900 (Cohen's kappa 0.741) over 772 judgements, a count that includes re-judged repaired versions.
  - Claims judged partial went through at most two context-repair rounds: a wider verbatim quote from the source window, or a narrower claim. Each round was judged afresh.
  - Final state: 549 current PRIMARY claims supported and 5 partial. The 5 partial claims are not cited.
- **Entailment gate, report sentences.** Every citing sentence was judged against its cited claims and quotes. J1/J2 agreement was 0.928 (kappa 0.725) over 1,410 judgements.
  - After the red team, there were two section-fixer rounds and three orchestrator touch-up passes, each re-judged.
  - All 859 current citing sentences are supported.
  - Citation density on findings sections is 0.865: 833 of 963 sentences cite a claim.
  - The combined gate (`verify_local.py --require-entailment`) was green twice in a row.
- **Ledger repairs.** `repairs.jsonl` holds 222 rows: 153 re-quotes and 48 rewordings from the context rounds, 18 orchestrator re-quotes and rewordings (mostly of L1 claims, to match judges' readings), 2 corrected source paths and 1 drop.

### 13.3 Retractions and corrections

- **Model type (brief).** The brief and the thread prompts called Parakeet Unified a TDT model. The installed export is an RNN-T: its encoder metadata reads `EncDecRNNTBPEModel`, and its joiner outputs 1025 classes with no duration head. Evidence about TDT duration heads applies to the Parakeet TDT v2/v3 siblings, not directly to Unified.
- **W5-C15 dropped.** It claimed an error-correction LM gave 0% gain on Parakeet's low-WER sets. The source table shows VoxPopuli moving from 6.5 to 6.4, so the claim was contradicted and removed.
- **L1-C05 reworded.** It said the most frequent dictation-set substitutions were proper nouns. "the → a" ties for most frequent, so the claim now just lists the top substitutions.
- **Process faults, fixed and not affecting content:**
  - Two context-repair batches were first written from subagent eval kernels, and those writes did not persist. Both batches were re-run with the file-writing tool.
  - W14 and W15 claims lacked the `created` and `model` metadata keys, which were added. Claim text and quotes were untouched.
  - Two W6 claims cited a bare filesystem path and now cite the run's byte-identical snapshot.
  - The red team (§13.5) found that the first draft recommended work dictatr already does: custom words already run before the polish, longest key first; filler removal is on by default; a 0.4 s pre-roll exists; `wer_normalized.py` already uses a paired bootstrap. It also found that the draft called the Vulkan path unmeasured, although dictatr's own benchmark measured it on this machine. L1 grew from 26 to 54 claims, drawn from the code, both READMEs, the run brief and this machine's configuration, and every affected section was corrected.

### 13.4 Limitations

- **Little evidence on dictatr's own model.** Most external evidence comes from other models, datasets and hardware: Conformer and FastConformer variants, Parakeet TDT siblings, Whisper, GPUs. Any transfer to Parakeet Unified int8 on a Ryzen CPU has to be measured in dictatr's harness.
- **No measurement on your speech.** None of the numbers come from your own dictation. Read FLEURS sentences and AMI meetings stand in for it.
- **Unpublished vendor numbers.** Vendors publish almost no numbers for their non-model features, so those findings are qualitative.
- **Tiny probes.** The local probes cover three FLEURS files. They show feasibility and failure modes, not rates.

### 13.5 Red team

Four reviewers read the assembled report against the claims ledger and the brief. They filed 100 findings: 22 high, 52 medium and 26 low.
- **High-severity themes.** The draft:
  - recommended features that already ship;
  - missed dictatr's own Vulkan measurements;
  - treated the 24 dictations and FLEURS as independent, although the dictations are built from FLEURS sentences;
  - called near-homophones mostly rare names, when they are mostly function-word and inflection swaps;
  - offered an fp32 encoder as shippable;
  - mixed a corrector's size with another configuration's latency;
  - let a 200 ms release tail break the 100 ms budget.
- **Fixes.** Section fixers applied or partly applied the findings for their sections and logged each decision in `redteam/fixlog-*.md`. Rejections were findings that belonged to another section or needed evidence the ledger does not hold. Those points became [NFD] items instead.
- **Re-check.** Every rewritten sentence was judged again by the sentence gate before this report was called done.
