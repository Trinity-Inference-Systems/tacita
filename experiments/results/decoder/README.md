# Greedy decoder: blank penalty and token confidence

Parakeet Unified English 0.6B int8 (the installed `sherpa-onnx-nemo-parakeet-unified-en-0.6b-int8-non-streaming`), sherpa-onnx 1.13.8, greedy search, 4 threads, the daemon's decode-window level normalization (`NORM=prod`). Accuracy only; timings in the `.txt` files were taken on a loaded machine (load 5–48) and mean nothing.

## Method

- **Blank penalty** (`speech.EngineOptions.BlankPenalty`, asrlab `-blank`): subtracted from the blank logit at every frame. 0 (today), 0.25, 0.5, 0.75 on
  - the 24 read dictations through the production `transcript.Stream`, each decode awaited (`SPEED=0`, deterministic),
  - the 647 FLEURS sentences, one pass each,
  - 1,000 AMI headset (IHM) utterances (`data/english-bench/compare/ami-sub.json`), one pass each; bootstrap resamples whole meetings (`--block`).
- Scored with `experiments/eval/wer_normalized.py`, each setting paired against 0. The table gives Whisper-normalized WER; `blank-scores.txt` also has plain.
- **Confidence**: sherpa-onnx reports each token's log-probability (`YsLogProbs`, now `speech.Token.LogProb`). `experiments/asrlab/confidence.py` groups tokens into words, scores each word by its minimum and mean token probability, aligns hypothesis words to the reference (plain normalization) and asks how well a low score flags a wrong (substituted or inserted) word. Sets: the 24 dictations decoded whole (`dict-oracle`) and the 647 FLEURS sentences (`blank0-fleurs-oracle`).

Reproduce (from the repository root; about 13 runs, each takes one `data/bench-run` slot):

```
go build -o /tmp/asrlab ./experiments/asrlab && experiments/asrlab/decoder.sh
```

## Blank penalty

| Set | 0 | 0.25 | 0.5 | 0.75 |
| --- | --- | --- | --- | --- |
| 24 dictations, stream | 4.37% (S/D/I 70/15/9) | 4.32% (68/15/10), +0.05 [−0.15, +0.24] | 5.07% (67/31/11), −0.70 [−2.18, +0.13] | 5.07% (68/29/12), −0.70 [−2.13, +0.18] |
| FLEURS, 647 sentences | 3.53% (371/88/55) | 3.52% (370/84/58), +0.01 [−0.03, +0.06] | 3.48% (369/78/60), +0.05 [−0.03, +0.13] | 3.52% (376/75/62), +0.01 [−0.08, +0.10] |
| AMI headset, 1,000 | 8.90% (232/311/96) | 8.65% (232/290/99), **+0.25 [+0.04, +0.47]** | 8.69% (239/273/112), +0.21 [−0.10, +0.47] | 8.79% (241/268/122), +0.11 [−0.22, +0.38] |

Differences are 0 minus the setting in points (positive = the penalty helps), with the paired 95% bootstrap interval.

- The penalty does what it should on one-pass decodes: deletions fall (FLEURS 88→75, AMI 311→268) while insertions rise (55→62, 96→122). Net, only AMI at 0.25 is better beyond noise, by 0.25 points.
- On the dictation stream 0.5 and 0.75 **double the deletions** (15→31, 15→29). At 0.5 most of them are one dictation (`dict-14`, 4→18 errors) whose last sentence and a half vanish, and another (`dict-03`) gains a word repeated at a seam ("considered considered"): a changed window changes where `transcript.Stream` cuts and stitches, as shortening the context does (see `../speed`). The interval does not exclude zero, but the direction is wrong for dictation.

## Confidence

| Set | Wrong hyp. words | Deleted ref. words (unflaggable) | AUC, min token prob. | AUC, mean |
| --- | --- | --- | --- | --- |
| 24 dictations, whole | 127 of 2,089 (6.1%) | 64 of 2,140 (3.0%) | 0.812 | 0.798 |
| FLEURS, 647 | 760 of 14,431 (5.3%) | 139 of 14,465 (1.0%) | 0.771 | 0.757 |

Flagging words whose minimum token probability is below a threshold (FLEURS / dictations):

| Threshold | Words flagged | Precision | Recall of wrong words |
| --- | --- | --- | --- |
| < 0.5 | 0.8% / 1.6% | 62% / 53% | 10% / 14% |
| < 0.7 | 8.4% / 10.8% | 19% / 28% | 31% / 49% |
| < 0.9 | 19.5% / 22.9% | 14% / 17% | 53% / 65% |

(`confidence.txt` has 0.8 and 0.95 and the mean score.) "Wrong" uses plain normalization against FLEURS's normalized transcript, so some flagged "errors" are spelling or number-format differences, which makes precision a lower bound.

- The score carries real signal (AUC 0.77–0.81), but not enough to gate on: at any threshold that catches a useful share of errors, four out of five flagged words are right. At < 0.5 about half the flagged words are wrong, but that catches only 10–14% of errors.
- A third of the dictation errors are deletions, which no word score can flag.
- **Conclusion: no-go for gating text** (dropping, rewriting or asking about low-confidence words automatically). Usable as a soft hint: marking the ~1–2% of words below 0.5 in a review UI, or telling an LLM polish step which words are uncertain, where a wrong flag costs little.

## Files

- `blank<p>-{dict-stream,fleurs-oracle,ami-oracle}.{txt,jsonl.gz}`: run logs and hypotheses (AMI and FLEURS references are included; GigaSpeech is not used).
- `dict-oracle.*`: whole-dictation decodes with token log-probabilities.
- `blank-scores.txt`, `confidence.txt`: scoring output.
