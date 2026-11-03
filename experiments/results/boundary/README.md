# Window boundaries in transcript.Stream: padding, cut placement, seam dedupe

Plan row (runs/20261102-dictation-wer, 12.3): "Boundary code: compare the current
merge to timestamp dedupe; lowest-VAD cut; silence-pad short clips".

**Decision: ship nothing.** No variant is better than the shipped code on any set;
fixed padding (0.2 s or 0.5 s on each side) is worse on dictations and AMI, and
padding short clips to 1.5 s is neutral. `internal/transcript` in the main tree
is unchanged; the variants are kept reproducible in `boundary.patch`.

## Question

Do any of these boundary changes lower WER of dictatr's final text without costing
accuracy elsewhere?

- (a) pad decoded audio: 0.2 s or 0.5 s of digital silence on each side, pad windows
  shorter than 1.5 s to 1.5 s, and the same with noise at the window's own floor
  instead of digital silence;
- (b) place the cut differently inside the pause: the quietest 20 ms that the VAD
  called silence ("lowest VAD", `cut1`), or the centre of the longest run of frames
  below voice level (`cut2`); and start each window's left context at a quiet point
  instead of exactly 4 s back (`snap`);
- (c) reconcile the words both decodes heard near a cut by time and text
  (`dedupe03`), instead of assigning each token by its emission time alone.

## How boundaries work today (`internal/transcript`, unchanged)

- **Windows.** The capture loop appends 100 ms blocks with the VAD's speech flag. A
  VAD endpoint (`Pause`), a long pause (1.5 s of VAD silence and 1 s below voice
  level) or a window reaching `MaxWindow` (15 s) queues a decode of
  `[base − Context, now)`: everything not yet final plus 4 s of already final audio.
  The left edge is exactly 4 s before `base` (clamped to retained audio), so it can
  fall inside a word; the right edge is the newest sample, which for a VAD endpoint
  lies about 0.5 s into silence and for a 15 s window can be inside a word.
- **Where a window is cut** (`boundary`). Only between two recognized words: the
  last word that starts at least `StableTail` (1 s) before the window end and
  follows a sentence end with at least `MinGap` (0.6 s) between token emission
  times, or any gap of at least `PauseCut` (1 s). The cut sample is the quietest
  20 ms (RMS, 10 ms hop) inside `[previous token + 0.3 s, next word − 0.15 s]`; the
  margins allow for emission times trailing onsets and preceding word ends. A window
  that reaches 15 s without such a pause is cut at its widest gap (sentence ends
  preferred; margins 0.12/0.08 s), or finalized whole. A long pause finalizes
  everything decoded; `Finish` keeps the newest decode up to a 0.5 s pause at least
  0.5 s before its end and decodes only the rest. So the cut is already an energy
  minimum inside a pause, never a fixed time.
- **Merge** (`joinBoundary`). Every token whose emission time is before `base` is
  context and dropped; the rest is new. Word pieces without a leading space right
  after the cut continue a final word and are dropped; punctuation the new window
  puts at the seam replaces the final text's (it saw what followed). This already is
  a timestamp dedupe without overlap: the two decodes never both contribute a word.
- **Drop guard** (`dropped`). If a VAD speech run of at least 1 s after `base` gets no
  token, the window is decoded again without context.
- **Padding.** None: windows go to the recognizer as cut (then `audio.Normalized` in
  the daemon). Dictations start with the 0.4 s pre-roll and end at the key release.

## Method

The variants are `transcript.Options` fields in a worktree (`boundary.patch`), switched
by asrlab flags `-pad S`, `-padto S`, `-padnoise`, `-cut 1|2`, `-snapctx`,
`-dedupe S`. Padding is applied inside `Stream` to every decoded window (before
`audio.Normalized`, token times shifted back) and by `-mode oracle` to every clip.
Noise padding is Gaussian at the RMS of the window's quietest 20 ms, fixed seed. The
patched asrlab also writes each stream item's word start times and finalizing cuts,
which `experiments/boundary/seams.py` uses to count errors within ±1 s of a cut.

Sets, all levelled like the daemon (`NORM=prod`), stream runs awaited (`SPEED=0`,
deterministic: a repeat of the shipped stream gave identical text on all 24):

- `dict`: the 24 read dictations (FLEURS sentences with pauses inserted, 2,140
  words), stream; bootstrap blocked by dictation;
- `fleurs`: the first 200 of the 647 FLEURS utterances (4,238 words), stream; the
  full set did not fit the shared machine's time budget;
- `ami`: 1,000 short AMI headset clips (`data/english-bench/compare/ami-sub.json`,
  median 1.47 s, 7,213 words), oracle (one decode per clip, padding matters most
  there) and stream; bootstrap blocked by meeting (16). The stream harness was built
  for dictations: on these tight segments its 0.3 s stop tail repeats the clip's
  last 0.3 s (speech) and the VAD commits no turn for 238 clips, which then score
  empty, so only its paired differences mean anything.

`experiments/boundary/run.sh` runs everything, one job at a time through
`data/bench-run`, and scores with `experiments/eval/wer_normalized.py` (A = shipped,
B = variant; `scores.txt`), `experiments/eval/metrics.py` (`metrics.txt`) and
`seams.py` (`seams.txt`). Per-run asrlab output is in `<run>.txt`, hypotheses in
`<run>.jsonl.gz`. Finish latencies in the `.txt` files were taken on a loaded
machine (load 6–48) and are not timing results.

```sh
git worktree add data/worktrees/boundary HEAD     # a commit containing this directory
(cd data/worktrees/boundary && git apply experiments/results/boundary/boundary.patch &&
    go build -o bin/asrlab ./experiments/asrlab)
ASRLAB=$PWD/data/worktrees/boundary/bin/asrlab experiments/boundary/run.sh
uv run --script experiments/boundary/seams.py experiments/results/boundary/stream-dict-base.jsonl.gz
```

`boundary.patch` applies to `internal/transcript` and `experiments/asrlab` as of the
working tree of 2026-11-03 (on b2c87c0); it also fixes asrlab stream mode for clips
shorter than 0.3 s (it sliced out of range).

## Results

WER from `wer_normalized.py`; Δ = shipped − variant in points with the 95% paired
bootstrap interval (negative: variant worse). S/D/I under the whisper normalizer.
"Changed" counts items whose text differs from the shipped run.

### dict, stream (shipped: plain 5.65%, whisper 4.37%, S/D/I 70/15/9, decoded/audio 2.89)

| variant | plain Δ [95%] | whisper Δ [95%] | whisper S/D/I | changed | decoded/audio |
|---|---|---|---|---|---|
| repeat (control) | +0.00 [+0.00, +0.00] | +0.00 [+0.00, +0.00] | 70/15/9 | 0 | 2.89 |
| dedupe03 | +0.00 [+0.00, +0.00] | +0.00 [+0.00, +0.00] | 70/15/9 | 0 | 2.89 |
| cut1 (lowest VAD) | +0.19 [−0.15, +0.67] | −0.05 [−0.28, +0.22] | 70/16/9 | 6 | 2.86 |
| cut2 (centre of pause) | +0.00 [−0.59, +0.67] | −0.28 [−0.52, −0.05] | 71/20/9 | 23 | 2.90 |
| snap (context start) | −0.19 [−0.69, +0.39] | −0.23 [−0.53, +0.05] | 71/19/9 | 20 | 2.85 |
| pad02 | −2.34 [−7.06, +0.47] | −2.46 [−7.21, +0.14] | 67/70/10 | 24 | 2.94 |
| pad02n (noise) | −2.71 [−7.48, +0.05] | −2.65 [−7.32, −0.15] | 73/68/10 | 23 | 2.94 |
| padto15 | +0.00 [+0.00, +0.00] | +0.00 [+0.00, +0.00] | 70/15/9 | 0 | 2.89 |

### fleurs (first 200), stream (shipped: plain 4.62%, whisper 3.52%, S/D/I 101/31/18, decoded/audio 1.37)

| variant | plain Δ [95%] | whisper Δ [95%] | whisper S/D/I | changed | decoded/audio |
|---|---|---|---|---|---|
| cut1 | +0.00 [+0.00, +0.00] | +0.00 [+0.00, +0.00] | 101/31/18 | 2 (punctuation) | 1.37 |
| pad02n | −0.87 [−1.80, −0.16] | +0.00 [−0.26, +0.27] | 107/29/14 | 95 | 1.44 |

### ami (1,000 short clips), oracle (shipped: plain 10.58%, whisper 8.90%, S/D/I 232/311/96)

| variant | plain Δ [95%] | whisper Δ [95%] | whisper S/D/I | changed |
|---|---|---|---|---|
| pad02 | −1.55 [−2.25, −0.93] | −1.02 [−1.67, −0.42] | 254/326/132 | 503 |
| pad05 | −2.70 [−3.60, −1.93] | −1.17 [−1.79, −0.55] | 240/361/122 | 685 |
| pad02n (noise) | −1.28 [−2.11, −0.46] | −0.91 [−1.51, −0.25] | 262/305/137 | 492 |
| padto15 | −0.29 [−0.96, +0.28] | −0.24 [−0.78, +0.23] | 247/284/125 | 265 |
| padto15n (noise) | +0.14 [−0.38, +0.60] | +0.06 [−0.40, +0.48] | 260/255/120 | 264 |

### ami, stream (shipped: plain 18.00%, whisper 15.50%, S/D/I 240/477/396, decoded/audio 1.22)

| variant | plain Δ [95%] | whisper Δ [95%] | whisper S/D/I | decoded/audio |
|---|---|---|---|---|
| pad02 | −1.39 [−2.04, −0.88] | −1.18 [−1.74, −0.68] | 258/503/437 | 1.39 |
| pad02n | −1.01 [−1.52, −0.50] | −1.03 [−1.66, −0.34] | 266/471/450 | 1.39 |

### Boundary census (`seams.txt`, errors placed at hypothesis word times)

| run | words within ±1 s of a cut | errors there | rate there | rate elsewhere |
|---|---|---|---|---|
| dict, shipped | 405 | 26 (S/D/I 15/6/5) | 6.42% | 6.09% |
| dict, shipped, ±0.5 s | 96 | 6 (1/2/3) | 6.25% | 6.12% |
| fleurs-200, shipped | 339 | 23 (13/8/2) | 6.78% | 4.83% |

Cuts on dict: 143 pause, 3 forced, 7 at Finish, 13 long-pause. Within ±0.6 s of a
cut the shipped dict run has 8 errors; reading them, at most 2–3 come from the
boundary (an inserted "vendor" from a context-free retry window that starts at the
cut; "like" deleted 0.6 s before a cut). The rest are number formatting, compounds,
rare words and one word ("involving") that the benchmark builder split with an
inserted pause. On FLEURS the excess at seams is about 7 of 212 errors.

## Conclusions

- **Merge (c).** The shipped merge already is timestamp-based and has no overlap to
  dedupe. Matching seam words by time and text within 0.3 s never fired on dict
  (identical output): the cut margins (0.3 s after the previous token, 0.15 s before
  the next word) already exceed the emission-time jitter between the two decodes.
  The census bounds what any merge change can win: a few errors per set.
  Not shipped (no change).
- **Cut placement (b).** `cut1` moved 6 dictations, fixed 4 errors on plain and
  lost 1 on whisper; both intervals contain 0, and on FLEURS it changed only
  punctuation. `cut2` and `snap` lean worse (`cut2` whisper interval excludes 0).
  The Go binding exposes only the VAD's on/off state (with its 0.5 s hangover), not
  per-frame probabilities, so "lowest VAD" here means "quietest frame the VAD called
  silence"; inside 0.6–1 s token gaps that mostly coincides with the shipped
  energy minimum. Not shipped (not better on any set).
- **Padding (a).** Never better. On AMI oracle, 0.2 s and 0.5 s of
  silence cost 1.0–1.2 whisper points (more insertions and substitutions, and with
  0.5 s more deletions), in line with the cited 0.3–0.5 s AMI loss; noise at the
  room floor (0.9 points) is no better. Padding only
  clips under 1.5 s up to 1.5 s is neutral (fewer deletions, more substitutions and
  insertions). In the stream, padding every window made one 19 s window of dict-05
  decode to nothing (both pad kinds), 49 more errors on that item; without it pad02 is
  still 5 errors worse and pad02n 13. `padto15` cannot act on dictations (no window
  is that short) and is neutral on AMI, so it cannot pass "better on at least one
  set". Not shipped. Padding also adds decode volume (dict 2.89 → 2.94, AMI stream
  1.22 → 1.39 decoded seconds per second).
- **Re-decoding.** None of the variants changes how often audio is re-decoded
  (2.85–2.90 on dict). Seams stay clean because every window re-decodes 4 s of
  context; work on fewer re-decodes (experiments/results/speed) should check that
  the seam rate in `seams.py` stays near the rest.

## Open

- **Drop-guard gap (shipped code, not fixed here).** In the padded dict-05 run the
  VAD reported no speech from 29.7 s to 44.5 s while the speaker kept talking, the
  15 s window decoded to nothing, `dropped` (which checks VAD runs only) did not
  retry, and the forced cut finalized the empty window: 15 s of speech lost. The
  shipped runs never produced an empty window on these sets, so a fix (for example,
  also treating a second of voice-level energy without tokens as dropped) cannot
  be shown better here; it needs a test set with such failures. Reproduce:
  `jq '[.[] | select(.wav|test("dict-05"))]' data/dictation-bench/dict/manifest.json > d05.json`,
  then `DEBUG=1 NORM=prod SPEED=0 asrlab -mode stream -pad 0.2 d05.json 0,0,0,0,0`
  with the patched asrlab.
- The full 647 FLEURS utterances were not run through the variants; with cut1
  changing 2 of the first 200 only in punctuation, more items are unlikely to move
  the decision.
