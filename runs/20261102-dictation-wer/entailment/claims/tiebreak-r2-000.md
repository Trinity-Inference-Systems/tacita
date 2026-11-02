# Entailment batch tiebreak-r2-000: claims mode, rubric v4
This view has 36 lines and 1 items. The file reader shows at most 300 lines per call: read every line, paging with ranges such as `:301-600`, before writing
verdicts.


## Rubric

CLAIM MODE. For each item, decide whether the QUOTE, read on its own, supports the CLAIM exactly as worded.
- supported: everything the claim asserts (subject, direction, numbers, scope, conditions, hedges) is stated in or directly entailed by the quote.
- partial: the quote supports the core, but the claim adds or strengthens something the quote does not state. Examples: a number; wider scope (all models vs the
one studied); causality; certainty (a dropped "may" or "suggests"); a condition.
- not_supported: the quote does not establish the claim (different topic, or the claim's key point is absent).
- contradicted: the quote says the opposite of the claim.
Judge only from the quote; never use outside knowledge. If unsure between two labels, choose the stricter one (later in the list).
reason: one sentence naming the exact word, number or scope at issue. It is required for every label except supported.
Source attribution: the claim may name the source it comes from (paper, authors, organization, system, benchmark, dataset, version label) even if the quote does
not; the ledger records the source separately. Everything else the claim asserts must be in the quote.

Labels, least to most severe: supported, partial, not_supported, contradicted
Write one JSON row per item to verdicts/<JUDGE>/tiebreak-r2-000.jsonl, with the label under the key "verdict": {"id": "<item id>", "verdict": "<label>",
"reason": "<one sentence>"} plus any fields the rubric adds.

## Items

### id: W1-C24#8e4c518afb

- **cid:** W1-C24
- **claim:** The GPU-PB authors say the possible accuracy degradation of words not in the context list is probably linked to the score difference between the
  unknown token and the boosting tree's first transition, and recommend an unknown score close to that first-transition score.
- **quote:** this is probably linked with the distortion of such words from the boosting tree due to the difference in scores between the unknown token and the
  first transition in the boosting tree, limited by the absence of several parallel recognition hypotheses. in this case, we recommend using an unknown score
  value close to the score of the first transition along the tree
- **tier:** PRIMARY
- **contested:** False
- **_rubric_version:** 4

