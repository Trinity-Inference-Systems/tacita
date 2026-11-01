# Evaluation harness

Experiment code and results behind the dictation and meeting changes on `team-main` (commits `31fd9f5` to `e1dc926`) and the recognizer comparison below, kept for review. None of it is part of the product build. The programs load the installed models from `~/.local/share/dictatr/models` and read benchmark audio from `data/`, which is not committed (FLEURS and AMI are CC BY 4.0; GigaSpeech has its own terms); the scripts below rebuild it. Everything ran on a Ryzen 7 8845H with other work running, so latencies are indicative.

## Data

| Path | Built by | Contents |
| --- | --- | --- |
| `data/dictation-bench/utt` | `uv run --script experiments/eval/extract_fleurs.py` from the FLEURS `en_us` test parquet in `data/english-bench/source/parquet-data/en_us/` | FLEURS utterances and manifest |
| `data/dictation-bench/dict` | `go run ./experiments/asrlab -mode mkdict` | 24 dictations of 31–68 s, 46.5 s on average (2140 words): four utterances each, with one 0.6–1.4 s room-tone pause inserted mid-sentence per utterance (seed 11) |
| `data/dictation-bench/single` | `go run ./experiments/asrlab -mode mkdict -per 1 -count 96 -out data/dictation-bench/single` | the same 96 utterances alone, one inserted pause each; `single-src.json` lists them without pauses |
| `data/meeting-bench/meetings` | `uvx --from huggingface_hub hf download diarizers-community/ami --repo-type dataset --include sdm/test-00000-of-00003.parquet --local-dir data/meeting-bench/ami`, then `uv run --script experiments/eval/export_ami.py` | six AMI single-distant-microphone test meetings (14–39 min, four speakers each) with reference speaker turns. `subset.json` is EN2002b, TS3003a and IS1009a; `long-a.json` EN2002b and ES2004c; `long-b.json` ES2004b and TS3003b |
| `data/meeting-bench/excerpts` | `uv run --script experiments/eval/excerpts.py` | ten 2-minute excerpts with at least two speakers, standing in for collaborative drafts |
| `data/meeting-bench/meetings/*.ref.json` | `uvx --from huggingface_hub hf download edinburghcstr/ami --repo-type dataset --include sdm/test-00000-of-00004.parquet --local-dir data/meeting-bench/ami-text`, then `uv run --script experiments/eval/ami_refs.py EN2002b` | word references for meeting WER |
| `data/meeting-bench/emb` | `uvx --from huggingface_hub hf download csukuangfj/speaker-embedding-models <name>.onnx --local-dir data/meeting-bench/emb` | alternative speaker embedding models |
| `data/english-bench/open-asr/ami-wav` | `uvx --from huggingface_hub hf download hf-audio/open-asr-leaderboard --repo-type dataset --include "ami/*.parquet" --local-dir data/english-bench/open-asr`, then `uv run --script experiments/eval/export_open_asr.py ami` | the Open ASR Leaderboard's AMI close-talk (headset) test set: 12,643 utterances, 8.7 h |
| `data/english-bench/open-asr/gigaspeech_cleaned-wav` | the same download with `--include "gigaspeech_cleaned/*.parquet"`, then `export_open_asr.py gigaspeech_cleaned 1500` | a seeded 1,500-utterance sample (2.9 h) of the leaderboard's cleaned GigaSpeech test set: podcasts and YouTube |
| `data/english-bench/models/sherpa-onnx-qwen3-asr-1.7B-int8` | `uvx --from huggingface_hub hf download thieunv-asilla/sherpa-onnx-qwen3-asr-1.7B-int8 --revision 69eb686fd94a4a865bb5340a3d6ac0d7f1fec0d5 --local-dir data/english-bench/models/sherpa-onnx-qwen3-asr-1.7B-int8` | a third-party int8 sherpa-onnx export of Qwen3-ASR 1.7B, the leaderboard's best open model |
| `data/english-bench/leaderboard/english_short_latest.csv` | `uvx --from huggingface_hub hf download hf-audio/open-asr-leaderboard-results english_short_latest.csv --repo-type dataset --revision 648e48575f9e691b8f7e54dbdb0b7b0144d3b23e --local-dir data/english-bench/leaderboard` | Open ASR Leaderboard results as of 2026-10-21 |

## Programs

- **asrlab** (`go build -o /tmp/asrlab ./experiments/asrlab`)
  - `-mode mkdict` builds the dictation sets above.
  - `-mode oracle MANIFEST` decodes each WAV in one pass (`-method modified_beam_search` for beam search, `-model DIR` for another Parakeet or a Qwen3-ASR export, `-count 0` for every item).
  - `-mode simulate MANIFEST minGap,longPause,maxWindow,stableTail,minSilence,ctx,gapAny,minWindow` is the offline prototype of the window and cut policy.
  - `-mode stream MANIFEST Context,MaxWindow,MinGap,PauseCut,StableTail` drives `internal/transcript.Stream` the way the daemon does and reports WER, audio decoded per second of input and `Finish` latency. Zero fields take the production defaults. `SPEED` paces the audio; `SPEED=0` waits for each decode, as a decoder that keeps up with real time would.
  - `-mode probe|speed WAV...` prints recognizer output and speed.
  - `-hyp FILE` (oracle and stream) writes each item's reference and hypothesis as JSON lines.
- **evaldaemon** (`go build -o /tmp/evaldaemon ./experiments/evaldaemon && /tmp/evaldaemon -speed 1 -n 8 -out e2e.jsonl -log e2e.log`) replays dictations through the real daemon and engines. It starts with the push command, stops 0.3 s after the audio and captures the paste, then reports WER and the time from Stop to paste. The previous pipeline was measured with the same program built in a worktree at `e1daa14` (`/tmp/dictatr-old`).
- **evalmeeting** (`go build -o /tmp/evalmeeting ./experiments/evalmeeting && /tmp/evalmeeting -manifest data/meeting-bench/meetings/manifest.json -n 6`) transcribes each meeting with `transcript.Stream` (cached as `*.tokens.json`; `-speed` paces it) and diarizes it. It reports:
  - DER: 10 ms frames, 0.25 s collar, overlap scored, greedy one-to-one speaker mapping.
  - Word speaker accuracy: words inside a single reference speaker turn whose label maps to that speaker.
  - Cluster count (`speakers`) and labels left in the transcript (`labelled`).

  `-thresholds` sweeps the clustering threshold (0 runs the production diarizer), `-embedding` swaps the embedding model, and `-old` also scores the previous per-region pipeline and writes both transcripts for `eval/meeting_wer.py`.
- **eval/meeting_wer.py** computes speaker-agnostic WER of meeting transcripts in time order. It is for comparing pipelines, not an absolute score.
- **eval/compare_models.sh** runs every recognizer comparison below; **eval/compare_sets.py** builds its subset manifests.
- **eval/wer_normalized.py** compares two hypothesis files item by item. "whisper" scores the way NVIDIA's model cards and the leaderboard do (Whisper's English normalizer, split compounds not counted); "plain" only drops case and punctuation. The interval on the difference is a paired bootstrap over items.

## Results

### Dictation (`results/dictation`)

| Pipeline | Set | WER | Stop to text |
| --- | --- | --- | --- |
| Previous daemon, one decode per VAD turn, unpaced | 24 dictations | 14.95% (320/2140) | p50 0.29 s, p90 0.43 s |
| One decode of the whole recording | 24 dictations | 16.40% (351/2140) | |
| Same, modified beam search | 24 dictations | 17.80% (381/2140) | |
| `transcript.Stream`, shipped options, `SPEED=0` | 24 dictations | 9.58% (205/2140) | `Finish` p50 0.24 s, p90 0.44 s, max 0.73 s |
| Each utterance decoded alone (floor) | 96 utterances | 6.82% (146/2140) | |
| Each utterance alone with one inserted pause | 96 utterances | 7.43% (159/2140) | |
| Previous daemon, real time | 8 dictations | 9.96% (75/753) | p50 0.00 s, p90 0.32 s |
| New daemon, real time | 8 dictations | 6.51% (49/753) | p50 0.05 s, p90 0.46 s |

Files:

- `eval-baseline.*` and `e2e-old.*`: previous daemon.
- `e2e-new.*`: new daemon before `Finish` reused the words before the last clear pause (p90 0.52 s).
- `e2e-final.*`, `stream-final.txt` and `oracle-final.txt`: the shipped code.

Design sweeps:

- `strm-*`: the first `Stream`, without pause cuts (22.7–24.7%).
- `sim*`: the simulated policies (10.2–11.8%).
- `pc-*` and `pv-*`: pause cuts, context, stable tail and window length (9.8–10.9%).
- `pv-beam`: modified beam search on windows, 12.06% against 10.28% greedy in `pc-3,20,0.6,1.0`.
- `pw-*`: the final round. Context 4 with 15 s windows (9.58%) shipped. `pw-v2` runs Parakeet TDT 0.6B v2 with the options of `pv-4,20,0.6,1.0,1`: 7.80% against 9.77% for Unified. These dictations are read FLEURS sentences, where v2 is stronger; see the recognizer comparison below.
- `v0.txt` and `v2.txt`: per-dictation transcripts for simulated context 0 and 2.

### Meetings (`results/meeting`)

Clustering threshold for TitaNet-small embeddings (sherpa-onnx complete linkage), DER per meeting:

| Meeting | Length | 0.5 (before) | 0.9 | 1.0 (shipped) | 1.1 | 1.2 |
| --- | --- | --- | --- | --- | --- | --- |
| EN2002b | 30 min | 84.0% | 42.9% | 42.9% | 36.2% | 32.6% |
| TS3003a | 25 min | 71.0% | 30.8% | 29.5% | 27.3% | |
| IS1009a | 14 min | 73.6% | 28.3% | 21.9% | 20.5% | 23.9% |
| ES2004c | 39 min | | | 31.9% | 21.1% | 51.1% |
| ES2004b | 39 min | | | 13.7% | 58.2% | 58.2% |
| TS3003b | 37 min | | | 15.6% | 15.2% | 46.7% |
| 2-minute excerpts (mean of 10) | 2 min | 28.8% | 20.3% | 20.8% | 23.1% | 25.9% |

- **Word speaker accuracy:** 32.4% at 0.5 on the first three meetings and 83.7% at 1.0. The mean over all six meetings at 1.0 is 85.1% (`final-meetings.txt`).
- **Fragment speakers:** joining them to the nearest real voice adds 0.5 points on those three meetings (`nomerge-*`) and leaves the 6–18 labels per meeting that `final-meetings.txt` reports, against 15–30 clusters.
- **Embedding models on IS1009a, best DER over the thresholds tried (`emb-*`):**
  - TitaNet-small: 20.5%.
  - TitaNet-large: 31.9%, and 2–3× slower.
  - 3D-Speaker CAM++: 68.1%.
  - WeSpeaker ResNet34-LM: 65.0%.
- **Meeting WER on EN2002b** (`console.txt`): 41.3% for the transcript made while recording, against 42.3% for the previous per-region decoding. The previous pipeline also spent 1 min 25 s on ASR after Stop.

### Recognizers: Parakeet Unified against TDT v2 (`results/models`)

Both models are the int8 sherpa-onnx exports dictatr installs, greedy decoding, scored with `eval/wer_normalized.py` ("whisper" normalization). A negative difference favours Unified. `scores.txt` has every pair, both normalizations and the error types; `*.jsonl.gz` hold every hypothesis. The GigaSpeech files leave out the reference transcripts, which GigaSpeech's terms do not allow republishing: score them with `--refs data/english-bench/open-asr/gigaspeech_cleaned-wav/manifest.json` after rebuilding that export.

| Speech | Set | Unified | v2 | Unified − v2 (95% interval) |
| --- | --- | --- | --- | --- |
| Meetings, headset microphones | AMI test, 12,643 utterances, 90k words | 9.62% | 11.18% | −1.56 (−1.84, −1.30) |
| Podcasts and YouTube | GigaSpeech sample, 1,500 utterances, 33k words | 8.72% | 8.64% | +0.09 (−0.09, +0.27) |
| Read sentences | FLEURS test, 647 utterances, 14.6k words | 5.13% | 4.58% | +0.55 (+0.21, +0.91) |
| Read sentences, production stream | 24 synthetic dictations, 2.2k words | 8.09% | 6.37% | +1.72 (−0.05, +4.06) |
| Meetings, one microphone for the room, production stream | 6 AMI meetings, 29k words | 24.32% | 23.02% | +1.29 (+0.45, +2.44) |

- **Close or far:** Unified leaves out quiet and distant voices. On a headset that is right, because the reference holds only the wearer's words, and v2's extra words there are crosstalk (insertions 2,162 against 1,303). With one microphone for the room everyone is in the reference: Unified's deficit is deletions (5,775 against 4,781), and v2 wins five of the six meetings.
- **Scoring conventions:** AMI spells acronyms as letters ("T. V.", "L. C. D."). Unified writes "TV" and "LCD", which counts as errors, so its headset-meeting advantage is if anything understated.
- **The earlier choices:** the earlier benchmark (`docs/HANDOFF.md`, 40 FLEURS clips) found v2 better on read speech (6.80% against 7.37%), as here. The switch to Unified (`e1daa14`) cited NVIDIA's model cards, whose 5.91% against 6.04% average rests mostly on headset AMI (10.14% against 11.16%). That claim reproduces, but neither source measured far-field meetings.
- **Qwen3-ASR 1.7B**, the leaderboard's best open model (4.94% against v2's 5.45% over its nine public sets): on a FLEURS subset 3.96% against v2's 4.46% (interval −1.40, +0.38) and Unified's 5.12%; on an AMI headset subset 10.70% against Unified's 9.19% and v2's 11.36%. Through sherpa-onnx it decodes 0.43–0.87 s per second of audio, against 0.06–0.08 for either Parakeet, and returns no token times, which the incremental transcript and speaker labels need.

### VAD threshold, silent captures and recognizer level (`results/vad`)

The question was whether a Silero threshold of 0.4 (Hex's setting) catches more quiet speech than 0.5, and whether a capture with no speech can paste text.

Data: `uv run --script experiments/eval/vad_bench.py` builds `data/vad-bench` after ESC-50 is unpacked there (`curl -L -o esc50.zip https://github.com/karolpiczak/ESC-50/archive/master.zip`, then unzip into `data/vad-bench/source`; CC BY-NC 3.0, never committed). It contains:

- `att20` and `att30`: the 24 dictations 20 and 30 dB down, over a −80 dBFS pink floor. FLEURS levels vary widely, so peaks run from −20 to −66 dBFS.
- `whisper` and `whisper20`: the same dictations whispered (the voice replaced by noise under the same LPC envelope), at the recorded level and 20 dB down.
- `nonspeech`: 18 synthetic captures. Digital silence, FLEURS room tone at 0 and +30 dB, pink noise from −70 to −40 dBFS, typing with clicks peaking at −30 to −6 dBFS, breaths at −40 to −20 dBFS, mains hum and fan rumble.
- `esc50`: 48 recorded ESC-50 clips, four from each of breathing, coughing, sneezing, laughing, snoring, typing, mouse clicks, sipping, knocking, a ticking clock, footsteps and clapping.
- `single-att20`, `single-att30` and `single-click`: the 96 single utterances 20 and 30 dB down, and 20 dB down with one full-scale 2 ms click.

Programs:

- `THRESHOLD=t SPEED=0 asrlab -mode stream` uses a fresh detector per dictation and reports as `no-turn` the dictations in which the VAD commits no turn; the daemon cancels those, so they score as empty.
- `asrlab -mode vad MANIFEST 0.5,0.4,...` lists what Silero flags at each threshold.
- `GAIN=dB` and `NORM=prod|MODE:TARGET:CAP` on oracle and stream change the level of each decode window (`NORM=prod` is the daemon's `audio.Normalized`).
- `evaldaemon -threshold t -gap 15` replays a manifest through the daemon with 15 s of quiet between items. Without that gap Silero is still adapted to the previous loud clip and hears almost nothing. For items with an empty reference it reports committed turns and anything pasted.
- `evalmeeting -tag NAME -normalize` caches the meeting transcript under its own name, with its text for `eval/meeting_wer.py`.

Threshold, `transcript.Stream` with `SPEED=0` (deterministic), WER over 2,140 words:

| Set | 0.5 | 0.4 | 0.3 |
| --- | --- | --- | --- |
| 24 dictations | 9.58% | 9.86% | 9.77% |
| −20 dB | 74.25% (8 without a turn) | 74.25% (8) | 74.21% (8) |
| −30 dB | 75.00% (8) | 75.09% (8) | 75.09% (8) |
| Whispered | 22.29% | 21.82% | 21.82% |
| Whispered, −20 dB | 76.31% (8) | 76.36% (8) | 76.21% (8) |

- **The threshold changes nothing that matters.** With a fresh state Silero flags about the same share of a −55 dBFS dictation's windows at 0.5, 0.4 and 0.3 (65%, 66%, 68%). It misses the eight quietest dictations of the −20 dB set (peaks −50 to −62 dBFS) at every threshold. What it does depend on is its recent past: right after 20 s of loud speech it flags 2% of the same dictation, and it needs 5–15 s of quiet to recover. The default stays 0.5.
- **The recognizer was the limit.** One-pass Parakeet Unified loses most of the words of speech 20 dB down: 7.43% on the 96 singles becomes 71.7% at −20 dB, 75.2% at −30 dB and 79.3% at −40 dB.
- **Daemon, real time** (`normal-*`, three thresholds in parallel under load 16–40, so latency is not comparable): 9.91%, 10.23% and 9.39% WER at 0.5, 0.4 and 0.3, and every dictation pasted.
- **Silent captures through the daemon** (`nonspeech-*`, `esc50-*`, thresholds 0.5 to 0.2): the synthetic set commits no turn at any threshold. One recorded laugh pasted "嘿嘿" at every threshold: Parakeet heard nothing, and the live zh-en recognizer's text stood in. A second laugh pasted "Yeah." at 0.4 and 0.2. The daemon now uses the live text only when the final decode fails. With that change no capture pastes anything (`norm/daemon-*-prod`): the laugh ends in "Didn't catch that". On the quiet sets the old fallback never fired (`daemon-pregate-*`), so nothing was lost.

Level normalization of each decode window (`norm/`): the window's 99.9th-percentile magnitude is raised to −3 dBFS, with at most +30 dB of gain and never any attenuation. Variants on the singles (`variants.txt`):

- Peak normalization is pinned by a click (72.6% on `single-click`); the 99.9th percentile and the 95th percentile of 20 ms RMS are not (15.7% and 16.1%).
- Caps of 30, 40 and 50 dB score within a point of each other. What still fails at −30 dB is below the room floor, so it is noise, not gain.
- No setting produced a word on `nonspeech` or `esc50`.

Before and after, scored with `eval/wer_normalized.py` (`scores.txt`; a positive difference favours normalization):

| Speech | Set | Before | After | Difference, plain (95% interval) |
| --- | --- | --- | --- | --- |
| Dictation, production stream | 24 dictations | 9.21% | 5.65% | +3.55 (+1.14, +6.88) |
| Whispered dictation, stream | 24 | 21.59% | 10.70% | +10.89 (+6.61, +15.51) |
| Dictation 20 dB down, stream | 24 | 74.16% | 58.64% | +15.51 (+8.03, +24.00) |
| Read sentences, one pass | 96 singles | 7.06% | 4.81% | +2.24 (+0.79, +3.93) |
| Same, 20 dB down | 96 | 70.65% | 14.21% | +56.45 (+47.70, +64.76) |
| Same, 20 dB down with a click | 96 | 72.48% | 15.28% | +57.20 (+48.34, +65.75) |
| Meetings, headset microphones | AMI subset, 1,000 utterances | 10.45% | 10.58% | −0.12 (−0.66, +0.43); whisper normalization +0.29 (−0.23, +0.83) |
| Podcasts and YouTube | GigaSpeech sample, 1,500 | 11.36% | 11.36% | +0.00 (−0.05, +0.06) |

- **Meetings, one microphone for the room** (`evalmeeting -speed 0`, `meetings-*.txt`, `meeting_wer.py`): normalization lowers WER on all three meetings, from 41.3% to 40.7% on EN2002b, 34.8% to 33.0% on TS3003a and 32.3% to 31.9% on IS1009a. DER is unchanged (42.9%, 29.5%, 21.9%), as it should be: diarization reads the raw audio. Word speaker accuracy moves from 83.7% to 83.5% on average, falling on TS3003a and rising on IS1009a.
- **Shipped:** `audio.Normalized` in the daemon's decode closure.

Reproduce (from the repository root, binaries from `go build ./experiments/...`):

```
THRESHOLD=0.4 SPEED=0 /tmp/asrlab -mode stream -hyp stream.jsonl data/vad-bench/att20/manifest.json 0,0,0,0,0
NORM=prod SPEED=0 /tmp/asrlab -mode stream -hyp prod.jsonl data/dictation-bench/dict/manifest.json 0,0,0,0,0
NORM=prod /tmp/asrlab -mode oracle -count 0 -hyp ami.jsonl data/english-bench/compare/ami-sub.json
/tmp/evaldaemon -speed 1 -gap 15 -threshold 0.5 -manifest data/vad-bench/esc50/manifest.json -out esc50.jsonl
/tmp/evalmeeting -manifest data/meeting-bench/meetings/subset.json -n 3 -speed 0 -tag norm -normalize
```
