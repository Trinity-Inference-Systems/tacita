# Capture edges: pre-roll and release tail

Question: does a longer pre-roll (`audio.pre_roll`) keep the first words of a late key press, and does a release tail (`audio.release_tail`) keep the last words of an early release? What does the tail cost in release-to-text latency?

## What changed in the daemon

- `audio.pre_roll` replaces the hard-coded 0.4 s kept from before a key or click start (`wake` in `internal/daemon/session.go`). The ring that holds it keeps max(0.6 s, pre-roll) (`prerollRing`), as does the onset buffer before the VAD confirms speech. At the default 0.4 nothing changes.
- `audio.release_tail`: a manual finish of a dictation (push-to-talk release, Stop, a second press of a toggle) keeps the session listening for the tail, then finishes as before (`release` / `listenTail`). The tail is counted from the start of the 100 ms block in which the release arrived:
  - With no tail, that block is dropped. It was recorded before the release was handled, so the daemon has always lost 0–100 ms (50 ms on average) of the audio just before the release.
  - A tail of up to 0.1 s keeps that block and adds no waiting.
  - A tail of 0.2 s waits one more block (100 ms).
  - Tail audio goes through the normal `listen`, so the recording, the test-set buffer and the transcript all get it. Cancel during the tail discards the session. A second release ends the tail at once. Meetings, the spoken end phrase, the session limit and microphone errors never wait.
- Tests: `internal/daemon/capture_test.go`. They cover:
  - which blocks are decoded at tails of 0, 0.1 and 0.25 s;
  - cancel during the tail;
  - a second release ending the tail;
  - meetings not waiting;
  - pre-roll lengths of 0, 0.2, 0.4 and 0.8 s.

## Method

`experiments/evaldaemon` has an edge mode. It is on when `-press-offset` or `-release-offset` is given. `-pre-roll` and `-release-tail` override the config.

- **Speech onset and end** are measured on each recording from 10 ms frames. A frame counts as speech when it is at least a quarter of the way, in dB, from the room floor (the 10th percentile) to the loud speech (the 99th percentile), and at least 6 dB above the floor. Only runs of 30 ms or more count. These are energy estimates, the same for every condition.
- **The track:** each item is 1.5 s of the recording's quietest 100 ms repeated (room tone), then the recording, then room tone. After the track comes a 15 s gap of digital silence (`-gap 15`) so Silero recovers.
- **Press:** the press comes `-press-offset` seconds before the onset. A negative value means a late press. A release comes `-release-offset` seconds after the speech end. A negative value means an early release.
- **Block timing:** each command is sent before the 100 ms block that contains its moment, as a real command arrives while that block is still being recorded. The phase inside the block varies by item (`i × 37 ms mod 100 ms`) but is the same in every condition.
- **Latency** runs from the release moment (scheduled block start plus phase) to the paste. "Added latency" pairs each item with the same item and release offset with no tail.
- **Scores:**
  - **First and last two words:** the share of the first two and the last two reference words that the paste contains exactly. They come from the edit-distance alignment, after lowercasing and dropping punctuation.
  - **WER:** evaldaemon's plain WER.
  - **Paired WER intervals:** `experiments/eval/wer_normalized.py`.
- **Data:** FLEURS `en_us` test utterances (`data/dictation-bench/utt`, the first 20 or 60 items), with the installed models and the default config otherwise.

There are two kinds of runs:

- **Real time** (`-speed 1`), 20 utterances. These give accuracy and latency. Each ran alone under `data/bench-run -x`. The 1-minute load average was 1.1–3.0 at the end of each run and 1.1–8.4 at its start, while the previous jobs' load decayed (each file's `TOTAL` line). Rerunning a condition moved each item's latency by at most 0.03 s.
- **Unpaced**, 60 utterances. These give accuracy only, because unpaced latency means nothing. Two unpaced runs of the same condition gave identical transcripts. The real-time accuracy also repeated exactly: the `repeat-*` runs match the `release-*` runs.

The real-time and unpaced numbers differ in level, because unpaced the transcript stream cuts its windows differently. Compare conditions within one kind of run.

Reproduce from the repository root (about 3.5 min per real-time condition and 2 min per unpaced one):

```sh
experiments/results/capture/run.sh unpaced   # fast-*: 60 items, accuracy only
experiments/results/capture/run.sh paced     # press-*, release-*: 20 items, real time, exclusive
experiments/results/capture/run.sh repeat    # repeat-*: second real-time pass, no tail against 0.1 s
python3 experiments/results/capture/summarize.py fast-press fast-release press release repeat
cd experiments/results/capture && uv run --script ../../eval/wer_normalized.py release-rt0-ro0.jsonl.gz release-rt0.1-ro0.jsonl.gz
```

Files: `<run>.txt` holds the command and evaldaemon's per-item lines and totals. `<run>.jsonl.gz` holds every item: hypothesis, errors, edge hits, latency, onset, end, press and release.

## Results

### Pre-roll against a late press

Real time, 20 utterances, release 0.5 s after the speech:

| Pre-roll | Press | WER | First two words | Last two words | Latency p50 / p90 |
| --- | --- | --- | --- | --- | --- |
| 0.4 s (default) | 0.1 s late | 5.69% | 97.5% (39/40) | 95.0% | 0.29 / 0.51 s |
| 0.5 s | 0.1 s late | 5.69% | 95.0% (38/40) | 95.0% | 0.29 / 0.51 s |
| 0.4 s (default) | 0.3 s late | 4.56% | 95.0% (38/40) | 95.0% | 0.29 / 0.51 s |
| 0.5 s | 0.3 s late | 5.47% | 97.5% (39/40) | 95.0% | 0.29 / 0.53 s |

Unpaced, 60 utterances, first two words (of 120) and WER:

| Press | Pre-roll 0.4 | 0.5 | 0.6 |
| --- | --- | --- | --- |
| on time | 111, 6.16% | 112, 5.93% | 113, 5.32% |
| 0.1 s late | 112, 5.62% | 111, 6.16% | 112, 5.70% |
| 0.3 s late | 112, 5.78% | 112, 5.70% | 112, 5.62% |
| 0.5 s late | 110, 4.33% | 111, 4.33% | 113, 4.18% |

- **Late presses:** the default 0.4 s already covers a press up to 0.3 s late. A longer pre-roll moves first-word recall by at most one word in 40 or 120, in either direction.
- **0.5 s late:** at 0.4 s pre-roll the first speech is clipped. The longer pre-rolls recover 1 word (0.5 s) and 3 words (0.6 s) of 120, which is within the run-to-run spread of the on-time row.
- **Whole-utterance WER** moves by up to ±1 point between conditions that differ only at the first word. It comes from how the transcript stream cuts its windows, not from the edge, so the edge-word counts are the measure here.
- The first-word misses that remain (about 7% even on time) are recognition errors on names and numbers, not capture.

### Release tail against an early release

Real time, 20 utterances, press 0.5 s before the speech. Both passes gave identical transcripts.

| Tail | Release | WER | Last two words | Latency p50 / p90 | Added latency p50 / p90 (paired, both passes) |
| --- | --- | --- | --- | --- | --- |
| 0 (default) | at speech end | 5.69% (25/439) | 87.5% (35/40) | 0.34 / 0.49 s | |
| 0.1 s | at speech end | 5.01% (22/439) | 95.0% (38/40) | 0.36 / 0.51 s | +0.02 / +0.03 s; +0.01 / +0.03 s |
| 0.2 s | at speech end | 5.47% (24/439) | 95.0% (38/40) | 0.43 / 0.61 s | +0.11 / +0.14 s |
| 0 (default) | 0.1 s early | 6.61% (29/439) | 82.5% (33/40) | 0.36 / 0.52 s | |
| 0.1 s | 0.1 s early | 5.69% (25/439) | 87.5% (35/40) | 0.40 / 0.54 s | +0.00 / +0.12 s; +0.00 / +0.12 s |
| 0.2 s | 0.1 s early | 5.01% (22/439) | 95.0% (38/40) | 0.46 / 0.59 s | +0.10 / +0.14 s |
| 0 (default) | 0.2 s early | 6.38% (28/439) | 85.0% (34/40) | 0.36 / 0.52 s | |
| 0.1 s | 0.2 s early | 6.61% (29/439) | 82.5% (33/40) | 0.35 / 0.53 s | +0.01 / +0.02 s; +0.00 / +0.02 s |
| 0.2 s | 0.2 s early | 5.69% (25/439) | 87.5% (35/40) | 0.49 / 0.63 s | +0.11 / +0.13 s |

Pooled over the three release offsets (60 pairs), the added latency is +0.01 / +0.02 s (p50 / p90) for a 0.1 s tail in both passes, and +0.11 / +0.13 s for 0.2 s.

Unpaced, 60 utterances:

| Tail | At speech end | 0.1 s early | 0.2 s early |
| --- | --- | --- | --- |
| 0 (default) | 7.29%, last two 109/120 | 9.35%, 97/120 | 9.19%, 96/120 |
| 0.1 s | 7.37%, 110/120 | 7.29%, 109/120 | 9.35%, 97/120 |
| 0.2 s | 6.08%, 114/120 | 7.37%, 110/120 | 7.29%, 109/120 |

Paired WER difference, no tail minus 0.1 s tail (plain normalization, 95% bootstrap interval; positive favours the tail):

| Run | At speech end | 0.1 s early | 0.2 s early |
| --- | --- | --- | --- |
| Real time, 20 items | +0.68 (+0.00, +1.48) | +0.46 (−0.68, +1.57) | −0.23 (−1.29, +0.74) |
| Unpaced, 60 items | −0.08 (−0.54, +0.37) | +1.90 (+0.46, +4.46) | −0.15 (−0.71, +0.40) |

- **The tail shifts the end of the audio by its length,** as designed. The transcripts are identical between "tail T, released T early" and "no tail, released at the same block". So a 0.1 s tail undoes a release up to about 0.1 s early, and 0.2 s undoes one up to about 0.2 s early.
- **Releasing at the speech end still loses words with no tail.** The block the release arrives in is dropped: 35/40 of the last two words against 38/40 with a 0.1 s tail in real time. Releasing early makes it worse: 33/40 at 0.1 s early.
- **Latency:**
  - A 0.1 s tail does not wait. Its added p90 is +0.02–0.03 s at two release offsets and +0.12 s at the third, the same in both passes.
  - The +0.12 s comes from 2 of 20 items, fleurs-0005 and fleurs-0008, whose speech runs to the end of the clip. With no tail, the transcript stream decodes the last block during the next 100 ms read. With the tail, `Finish` is called right after that block and decodes it first. The transcripts are identical.
  - A 0.2 s tail waits one block and adds +0.10–0.11 s p50 and +0.13–0.14 s p90.
- **Nothing pasted:** two unpaced items lose the whole dictation whenever the release comes at or before the speech end (fleurs-0028 and fleurs-0047, peaks of −44 and −51 dBFS). Silero never confirms speech in them, so no turn is committed and the session ends as "nothing heard". With the release 0.5 s later the VAD fires late and they paste. This is a VAD gating limit on very quiet speech, the same in every tail condition, and not something the tail causes. See the open items.

## Recommendation

- **`audio.pre_roll`:** keep 0.4 s. A longer pre-roll did not improve first-word recall for presses up to 0.3 s late. At 0.5 s late the gain (1–3 of 120 words) is within noise. The setting is there for slower hands.
- **`audio.release_tail`: 0.1 s as the default.**
  - Recall: it raised last-two-word recall in real time at the speech end (35→38 of 40) and 0.1 s early (33→35). Unpaced 0.1 s early it went from 97 to 109 of 120, with WER −1.90 points (interval +0.46, +4.46).
  - WER did not get significantly worse anywhere. Every interval of the tail's difference includes zero or favours the tail.
  - Latency: it adds +0.02 s p90 pooled over the offsets. At one offset two items take about 0.1–0.3 s longer, which puts that offset's p90 at +0.12 s, just over the 100 ms bar. Within one offset, the bar holds at two of three.
  - The default lives in `internal/config/config.go`, which the orchestrator owns. It is unchanged here.
- **Keep 0.2 s optional.** It costs a full block (+0.13–0.14 s p90) and only helps releases more than 0.1 s early.

## Open

- **Quiet speech lost on prompt release:** a dictation whose speech Silero never flags (peaks below about −44 dBFS) pastes nothing when released promptly, although the transcript stream holds its audio. The count of committed turns gates the session (`finishSession` → "nothing heard").
- **Device latency:** the press and release are modelled without the audio device's latency (the microphone delivers 20 ms periods). A real block holds slightly older audio than its wall time, which makes the dropped release block slightly more costly than measured.

## mic-ab

`scripts/mic-ab` records the same speech from two PipeWire sources at once. By default these are the default source (here `voiceio_source`, with WebRTC processing) and the first raw `alsa_input.*` microphone. It then decodes both with asrlab (`-mode stream`, `NORM=prod`, as the daemon does) and scores them against the text read aloud. Takes accumulate in `~/.cache/dictatr-mic-ab` (it refuses a directory inside the repository), and each run reports WER per source over all takes plus the paired bootstrap from `wer_normalized.py`.

```sh
scripts/mic-ab --list
scripts/mic-ab --ref paragraph.txt            # read the text, press Enter when done
scripts/mic-ab --ref paragraph.txt --seconds 20 --a voiceio_source --b alsa_input.pci-0000_63_00.6.analog-stereo
```

Tested here with 2–4 s of room audio and no speech:

- Both sources recorded, and the script ran end to end (record, level report, decode, score, paired comparison).
- Room tone measured −58.6 dBFS RMS on the processed source and −35.7 dBFS on the raw microphone.
- The recordings were deleted.

No speech A/B was recorded: that needs the user to read a text.
