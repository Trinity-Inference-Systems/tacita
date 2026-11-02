# program.md — 20261102-dictation-wer (unattended, PROCEDURE.md §7)

1. **A1:** `brief.md`.
2. **A2:** `tasks.jsonl` holds one dispatch record per thread (W1-W8, L1), with sub-questions, caps and the return schema.
3. **A3:** each web thread writes `threads/<ID>/{sources,claims}.jsonl` and `summary.md`. Output that fails
   `verify_local.py --schema-only` is re-dispatched once. L1 is computed by the orchestrator from committed
   results and code into `_local/` and cited as `local:` sources.
4. **A4:** seed `_srcs/` through the session `read` tool (`seed_srcs_omp.py`).
5. **A5a:** substring gate (`verify_local.py`). Failures go to the ledger-repair pass (`repairs.jsonl`).
6. **A5b:** entailment gate (`entailment.py`): J1 and J2 judge every claim, J3 breaks ties, partial claims
   get at most two repair rounds.
7. **A6:** sections written in fresh context from claim packs (`claim_packs.py`), assembled
   (`assemble_report.py`), sentences judged and fixed, red team of at least four reviewers, findings back
   through A5, retractions visible.
8. **A7:** deferred until dev1 is back and the human has reviewed `digest.md` (≤ 40 lines).

Tools live in `~/foundry/rl-eval-harness/tools/` and take this run dir as an argument.
**Budgets:** 8 web threads at once, ≤ 25 research calls per thread, ≤ 12 page reads, ≤ 2 phrasings per fact,
no grandchildren. **Stop:** gate (including entailment) green twice and no new load-bearing claims.
