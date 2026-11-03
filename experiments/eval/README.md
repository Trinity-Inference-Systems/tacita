# Evaluation scripts

All scripts are self-contained [uv](https://docs.astral.sh/uv/) scripts: run them with
`uv run --script experiments/eval/<name>.py ...`. Hypothesis files are asrlab `-hyp`
JSON lines (`{"wav", "ref", "hyp"}`), optionally gzipped; items without `ref` take it
from `--refs MANIFEST.json`.

## wer_normalized.py — compare two systems

```sh
uv run --script experiments/eval/wer_normalized.py A.jsonl.gz B.jsonl.gz
```

Plain and Whisper-normalized WER of A and B on shared items, A−B with a 95% paired
bootstrap interval, items each side wins, sub/del/ins. Options (before the files):

- `--block REGEX` cluster bootstrap: resample groups keyed by the first capture group
  of REGEX on the wav path (speaker, meeting, session, date). Use it whenever items
  are not independent; the interval gets honestly wider.
- `--list-degraded N` print up to N items where B has more errors than A, worst first,
  with normalized ref, A and B.
- `--gate ABS,REL` exit 1 if B's WER exceeds A's by more than ABS points **and** more
  than REL relative (fraction), printing PASS/FAIL. `--norm plain|whisper` picks the
  normalization for the gate and the degraded list (default whisper).

Examples on committed results:

```sh
# streaming (A) vs offline (B) Parakeet Unified on the 24 read dictations
uv run --script experiments/eval/wer_normalized.py --block 'dict-(\d+)' --list-degraded 2 --gate 0.5,0.1 \
  experiments/results/gpu/stream0-dict-sherpa-unified-norm.jsonl.gz experiments/results/models/dictation-unified.jsonl.gz
#   whisper A 4.37% B 8.09% ... gate (whisper): B-A +3.72 points, +85.1% relative ... -> FAIL (exit 1)

# AMI: per-utterance vs per-meeting bootstrap (16 meetings)
uv run --script experiments/eval/wer_normalized.py --block 'AMI_(\w+?)_' \
  experiments/results/models/ami-ihm-v2.jsonl.gz experiments/results/models/ami-ihm-unified.jsonl.gz
#   whisper A-B +1.56: [+1.30, +1.84] per utterance, [+1.10, +2.00] per meeting
```

## metrics.py — error breakdown for one system

```sh
uv run --script experiments/eval/metrics.py [--refs M.json] [--terms terms.txt] HYP.jsonl.gz ...
```

Plain, Whisper and PC-WER (case and punctuation kept, each punctuation mark a token;
only meaningful when references are cased and punctuated, which the read dictations
are not), sub/del/ins, words inserted on empty references and runs of ≥3 inserted
words (hallucination proxy). `--terms` (one term per line, may be multi-word) adds
term recall/precision and B-WER/U-WER (errors on term words vs the rest).

## personal_set.py — the user's own test set

Items saved by dictatr with `dictation.save_audio = true` (`<dir>/audio/<id>.wav`,
`<dir>/testset.jsonl`). `--dir` defaults to `~/.local/share/dictatr/testset`.

```sh
P="uv run --script experiments/eval/personal_set.py"
$P stats                 # counts, hours, reviewed, pasted != final
$P review                # writes <dir>/review.tsv, reference prefilled with pasted text
# edit the reference column; "-" drops an item
$P apply                 # back into testset.jsonl (old index kept as .bak), marks reviewed
$P manifest my.json      # asrlab manifest: absolute wav + reference of reviewed items
go run ./experiments/asrlab -mode oracle -count 0 -hyp my-hyp.jsonl my.json
```

## Others

`compare_models.sh`, `compare_sets.py`, `meeting_wer.py`, `vad_bench.py`, the `export_*`,
`extract_fleurs.py`, `ami_refs.py` and `excerpts.py` build the benchmark sets and
reports described in `experiments/README.md`.
