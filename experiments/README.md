# Evaluation harness

Experiment code and results behind the dictation and meeting changes on `team-main` (commits `31fd9f5` to `e1dc926`), the recognizer comparison below, and the accuracy, speed and tooling round that followed the research run in `runs/20261102-dictation-wer` (known words matched by sound, numbers, capture edges, ONNX Runtime options, the optional Vulkan recognizer and the measured rejections), kept for review. None of it is part of the product build. The programs load the installed models from `~/.local/share/tacita/models` and read benchmark audio from `data/`, which is not committed (FLEURS and AMI are CC BY 4.0; GigaSpeech has its own terms); the scripts below rebuild it. Everything ran on a Ryzen 7 8845H with other work running, so latencies are indicative unless a section says a run had the machine to itself.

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
  - `-hyp FILE` (oracle and stream) writes each item's reference and hypothesis as JSON lines; oracle lines also carry tokens and log-probabilities.
  - `-threads`, `-spin`, `-mempattern` and `-blank` set the ONNX Runtime options and the blank penalty.
- **evaldaemon** (`go build -o /tmp/evaldaemon ./experiments/evaldaemon && /tmp/evaldaemon -speed 1 -n 8 -out e2e.jsonl -log e2e.log`) replays dictations through the real daemon and engines. It starts with the push command, stops 0.3 s after the audio and captures the paste, then reports WER and the time from Stop to paste. `-press-offset` and `-release-offset` move the press and release relative to the speech found in the audio, `-pre-roll` and `-release-tail` override the config, and `-baseline` pairs a run with an earlier one. `EVAL_VOCAB` and `EVAL_WORDS` load a custom-word and a Words file, and `EVAL_GGUF` selects the Vulkan engine. The previous pipeline was measured with the same program built in a worktree at `e1daa14` (`/tmp/tacita-old`).
- **bgvoice** (`go run ./experiments/bgvoice -step build|run|score [-sweep]`) measures the background-voice filter (`internal/voice`). `build` mixes AMI headset segments of 12 participants into 96 "dictations" (two per participant, four conditions each) and writes 30 s enrollment recordings from another meeting; `run` transcribes each the way the daemon does with a `voice.Tracker` beside it and caches tokens and measurements under `data/bgvoice/cache`; `score` scores the filter from the cache, `-sweep` searches the thresholds, `OPTS='{"NotYou":0.25}'` overrides the defaults and `EXPLAIN=1` lists the speaker's own words the filter removed.
- **evalmeeting** (`go build -o /tmp/evalmeeting ./experiments/evalmeeting && /tmp/evalmeeting -manifest data/meeting-bench/meetings/manifest.json -n 6`) transcribes each meeting with `transcript.Stream` (cached as `*.tokens.json`; `-speed` paces it) and diarizes it. It reports:
  - DER: 10 ms frames, 0.25 s collar, overlap scored, greedy one-to-one speaker mapping.
  - Word speaker accuracy: words inside a single reference speaker turn whose label maps to that speaker.
  - Cluster count (`speakers`) and labels left in the transcript (`labelled`).

  `-thresholds` sweeps the clustering threshold (0 runs the production diarizer), `-embedding` swaps the embedding model, and `-old` also scores the previous per-region pipeline and writes both transcripts for `eval/meeting_wer.py`.
- **eval/meeting_wer.py** computes speaker-agnostic WER of meeting transcripts in time order. It is for comparing pipelines, not an absolute score.
- **eval/compare_models.sh** runs every recognizer comparison below; **eval/compare_sets.py** builds its subset manifests.
- **eval/wer_normalized.py** compares two hypothesis files item by item. "whisper" scores the way NVIDIA's model cards and the leaderboard do (Whisper's English normalizer, split compounds not counted); "plain" only drops case and punctuation. The interval on the difference is a paired bootstrap over items, or over groups with `--block REGEX`; `--list-degraded N` lists the items B made worse and `--gate ABS,REL` fails when B is worse by more than both margins.
- **eval/metrics.py** scores one hypothesis file: plain, whisper and case- and punctuation-sensitive WER with S/D/I, insertion runs, and with `--terms`, term recall and precision and B-WER/U-WER. **eval/personal_set.py** turns dictations saved with `dictation.save_audio` into a test set (`stats`, `review`, `apply`, `manifest`). See `eval/README.md`.
- **gpubench** (`experiments/gpubench`) measures transcribe.cpp on Vulkan and on the CPU against the sherpa-onnx recognizers; see the GPU section below. It takes the same ONNX Runtime flags as asrlab, `-live DIR` to run the preview recognizer alongside, and `-mode live` for the preview recognizer alone.
- **vulkanbench** (`experiments/vulkanbench`) measures the shipped Vulkan recognizer's memory policies and runs it end to end through the daemon.
- **hexbench** (`experiments/hexbench/run.sh`) runs Tacita and the Hex 3.5.2 release end to end on the same dictations in real time; see "Tacita against Hex" below.
- **bench-run** (`experiments/bench-run [-x] CMD...`) runs a decoding job holding one of three machine-wide slots, or all of them with `-x` for timing and GPU runs; after parallel runs froze the laptop once, every script here goes through it. The scripts call it as `data/bench-run`: link it once with `ln -s ../experiments/bench-run data/bench-run`.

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
| Daemon after the accuracy, speed and tooling round (`67e767b`), real time, machine to itself | 8 dictations | 4.91% (37/753) | p50 0.09 s, p90 0.90 s |
| Same with the per-channel int8 final model (`parakeet-unified-en-0.6b-int8-pw`) | 8 dictations | 4.91% (37/753) | p50 0.00 s, p90 0.46 s |

Files:

- `eval-baseline.*` and `e2e-old.*`: previous daemon.
- `e2e-new.*`: new daemon before `Finish` reused the words before the last clear pause (p90 0.52 s).
- `e2e-final.*`, `stream-final.txt` and `oracle-final.txt`: the shipped code.
- `e2e-round2.*`: the code after the accuracy, speed and tooling round (ONNX Runtime spinning and memory pattern off, 0.1 s release tail, numbers in digits; the recognizer level normalization from the VAD section below is part of both runs), default options. It has the same words as the same 8 dictations in `results/vulkan/e2e-dict-sherpa-speed1` (two differ only by a period); the p90 is one dictation (`dict-02`, 0.90 s; the other seven 0.00–0.32 s).
- `e2e-int8-pw.*`: the same code and options with the re-quantized final model that now ships. Same WER; 5 of 8 transcripts differ, by punctuation or case in 5 places, "alpine-style" written as two words, and one name misheard differently in both runs ("Sapufigo" → "Sububilo"). `dict-02`, the slowest, takes 0.46 s instead of 0.90 s.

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

Both models are the int8 sherpa-onnx exports tacita installs, greedy decoding, scored with `eval/wer_normalized.py` ("whisper" normalization). A negative difference favours Unified. `scores.txt` has every pair, both normalizations and the error types; `*.jsonl.gz` hold every hypothesis. The GigaSpeech files leave out the reference transcripts, which GigaSpeech's terms do not allow republishing: score them with `--refs data/english-bench/open-asr/gigaspeech_cleaned-wav/manifest.json` after rebuilding that export.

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
- **Stop to paste, real time** (`e2e/`, `evaldaemon -speed 1 -n 8`, the README's eight dictations, run one after the other at load 1–2.6): the daemon before this work (`887ff7c`) scored 6.51% WER with latency p50 0.02 s, p90 0.45 s; with normalization and the no-words gate (`66345b7`) 4.91% with p50 0.02 s, p90 0.44 s. Normalization adds no measurable latency.
- **Shipped:** `audio.Normalized` in the daemon's decode closure.

Reproduce (from the repository root, binaries from `go build ./experiments/...`):

```
THRESHOLD=0.4 SPEED=0 /tmp/asrlab -mode stream -hyp stream.jsonl data/vad-bench/att20/manifest.json 0,0,0,0,0
NORM=prod SPEED=0 /tmp/asrlab -mode stream -hyp prod.jsonl data/dictation-bench/dict/manifest.json 0,0,0,0,0
NORM=prod /tmp/asrlab -mode oracle -count 0 -hyp ami.jsonl data/english-bench/compare/ami-sub.json
/tmp/evaldaemon -speed 1 -gap 15 -threshold 0.5 -manifest data/vad-bench/esc50/manifest.json -out esc50.jsonl
/tmp/evalmeeting -manifest data/meeting-bench/meetings/subset.json -n 3 -speed 0 -tag norm -normalize
```

### Number formatting and homophone rules (`results/formatting`)

`formatting/itn.py`, `formatting/sherpa_rule_fsts.py` and `formatting/homophones.py` score committed hypotheses. The FLEURS and AMI sets come from the one-pass runs, the dictations from the production stream. Read the folder's README for the tables.

- **wetext ITN:** wetext's English ITN FSTs load as sherpa-onnx `rule_fsts` but output empty text (122/122). Applied in Python, they break ordinals and units and fail the whisper gate.
- **r2 number rules (`text.FormatNumbers`, on by default as `polish.numbers`):** multi-word cardinals, thousands and years after in/since/by/of go to digits. Zero breaks on FLEURS and the dictations. Plain WER improves on FLEURS (+0.26 [+0.12, +0.44]) and on the dictations (+0.47 [+0.00, +1.04]). Whisper WER is unchanged. AMI, which spells numbers out, loses 0.10.
- **Homophones:** ten context rules fix nothing and break 6 utterances; not built.

### Known words matched by sound (`results/phonetic`)

`internal/phonetic` compares spans of one to three transcript words with the user's known words (Settings › Words plus every custom-word spelling) by a phone edit distance that charges little for confusable phones. Pronunciations come from CMUdict, from sounds-like hints, or from a graphone G2P trained on CMUdict by `phonetic/train_g2p.py`. Everything here is text-level, on the committed hypotheses.

- **G2P:** 69.72% word accuracy and 7.47% phone error rate on 12,730 held-out CMUdict words, 63.60% and 9.84% on the 923 names among them; 1.44 MB gzipped.
- **Threshold:** an oracle vocabulary of rare reference words measures fixes; a 303-term developer vocabulary whose terms never occur measures false fires over 14,814 dictation, FLEURS and AMI items.

  | Threshold | Words fixed / broken (dictations + FLEURS) | Control changes |
  | --- | --- | --- |
  | **0.10 (default)** | 5 + 12 / 0 | 0 |
  | 0.125 | 6 + 16 / 0 | 1 |
  | 0.15 | 6 + 26 / 0 | 5 |
  | 0.25 | 9 + 43 / 0 | 31 |

- **WER at the default** (whisper, oracle vocabulary, so an upper bound): dictations 4.37% → 4.14% (+0.23 [+0.05, +0.43]), FLEURS 3.53% → 3.45% (+0.08 [+0.03, +0.15]).
- **Dictionary words are never replaced by sound alone:** allowing it broke 18 FLEURS words and changed 128 control items at 0.10. "Schengen" heard as "Shingen" is fixed by sound; "Shigen", "Schingen" (0.217 away) and the real word "Shenzhen" need a sounds-like hint.
- **Cost:** 0.16 ms per 300-word text against 500 known words (2.4 ms if every unlisted word needs a fresh G2P prediction); 173 ms to build the matcher once per change of the lists, overlapped with speech; +7.8 MB (CMUdict) and +5.8 MB (G2P) only while known words exist; the binary grows by 2.3 MiB.

### Capture edges: pre-roll and release tail (`results/capture`)

`evaldaemon` gained `-press-offset`, `-release-offset`, `-pre-roll`, `-release-tail` and `-baseline`. Speech onset and end come from the audio's energy; press and release land in the 100 ms block that contains them. `results/capture/run.sh` runs every condition on FLEURS utterances: 20 in real time, 60 unpaced for accuracy.

- **The daemon dropped the block a release arrived in**, losing up to 100 ms of speech before every release. `audio.release_tail` is counted from that block's start, so 0.1 s keeps the block without waiting for another.

  | Release tail | Released at speech end | Released 0.1 s early | Added latency p90 (paired) |
  | --- | --- | --- | --- |
  | 0 (before) | last words 35/40, WER 5.69% | 33/40, 6.61% | – |
  | **0.1 s (default)** | 38/40, 5.01% | 35/40, 5.69% | +0.03 s / +0.12 s |
  | 0.2 s | 38/40, 5.47% | 38/40, 5.01% | +0.14 s / +0.14 s |

  Unpaced, a 0.1 s tail on a release 0.1 s early lifts last-word recall from 97 to 109 of 120 and WER by 1.90 points [+0.46, +4.46]; no condition gets significantly worse. Pooled over the three release offsets the tail adds +0.01 s at p50 and +0.02 s at p90; the +0.12 s comes from two clips whose speech runs to their very end.
- **Pre-roll:** 0.4 s already covers a press up to 0.3 s late; 0.5 and 0.6 s change first-word recall by at most one word in 120. It stays 0.4 s.
- **Open:** two very quiet clips (peaks −44 and −51 dBFS) paste nothing when released at or before the end of speech, with or without a tail, because the VAD never confirms speech.
- **`scripts/mic-ab`** records the processed default source and the raw microphone at once while you read a text, decodes both the way the daemon does and compares them. It needs your voice, so it has no results yet.

### Window boundaries (`results/boundary`)

Variants of `transcript.Stream`'s cut and merge, measured against the current code; none was better on any set, so none ships. `boundary.patch` holds all of them, and `experiments/boundary/run.sh` reruns them.

- **Today:** each pause, or 15 s of speech, re-decodes the unfinished audio plus 4 s of final audio; cuts fall between two recognized words at the quietest 20 ms; the merge already drops tokens timed before the cut.
- **Results** (current minus variant, whisper, 95% paired interval; negative = variant worse): dedupe of seam words within 0.3 s never fired; cutting at the quietest frame the VAD calls silence −0.05 [−0.28, +0.22]; cutting at the centre of the pause −0.28 [−0.52, −0.05]; 0.2 s of silence padding −2.46 [−7.21, +0.14] on the dictations and −1.02 [−1.67, −0.42] on 1000 AMI clips; padding clips to 1.5 s no effect.
- **Boundary census:** errors within ±1 s of a cut against elsewhere are 6.42% vs 6.09% on the dictations and 6.78% vs 4.83% on FLEURS, so a better merge could win only a few errors per set.
- **Open:** in one padded run the VAD missed 15 s of continuing speech and the 19 s window decoded to nothing; the no-context retry only checks VAD speech runs, so it did not fire. Unpadded runs never produced an empty window.

### ONNX Runtime session options (`results/speed`)

`speech.EngineOptions` passes ONNX Runtime session options to sherpa-onnx through its `cpu:<file>` provider config (written once to the cache directory, named by its content). `experiments/gpubench/speed.sh` runs the 24 dictations in real time through the production stream with the live preview alongside, each run with the machine to itself (load 1.5–3.2).

| Threads, spinning | Release-to-text p50 / p90 | CPU-s per audio-s | RSS peak |
| --- | --- | --- | --- |
| 4, on (before) | 0.360 / 0.547 s | 1.111 | 1,833 MB |
| **4, off (default now)** | 0.411 / 0.581 s | **0.488** | 1,819 MB |
| 8, on | 0.324 / 0.506 s | 2.117 | 1,818 MB |
| 8, off | 0.352 / 0.484 s | 0.637 | 1,839 MB |
| 4, off, memory pattern off (shipped) | 0.405 / 0.610 s | 0.489 | 1,638 MB |

- **Spinning off** cuts the CPU used during dictation by 56% for +51 ms at p50 and +34 ms at p90. The preview recognizer alone drops from 0.582 to 0.105 CPU-s per audio-s, and idle CPU after a stream from 0.028 cores to 0. Shipped as `asr.spinning = false`.
- **Memory pattern off** stops the second decode of a given length from keeping another ~70 MB, and lowers the stream's peak RSS by 181 MB at no measured time cost. Shipped in `daemon.BuildEngines`.
- **8 threads** with spinning off beat the old default on latency and CPU on this 8-core machine; untested on smaller CPUs, so the default stays 4.
- **Text:** identical for every setting (24 of 24 dictations, 647 of 647 FLEURS sentences).

### Blank penalty, re-decoding and token confidence (`results/decoder`, `results/speed`)

- **Blank penalty** (0 minus setting, whisper, 95% paired interval): dictation stream +0.05 / −0.70 / −0.70 at 0.25 / 0.5 / 0.75; FLEURS +0.01 / +0.05 / +0.01; 1,000 AMI headset clips +0.25 [+0.04, +0.47] / +0.21 / +0.11. On one-pass decodes it trades deletions for insertions as expected; in the dictation stream 0.5 doubles the deletions (15 → 31), mostly one dictation whose last sentence and a half vanish when the windows move. `asr.blank_penalty` stays 0.
- **Re-decoding** (`transcript.Stream` options, 24 dictations): no setting lowered the 2.89 seconds decoded per second of audio without costing WER. Less context (3 s, 2 s, none) loses 0.60–1.35 points with intervals excluding zero; `PauseCut` 0.7 saves 13% for −0.23 [−0.53, +0.05]; smaller `MaxWindow` decodes more. Defaults unchanged.
- **Confidence:** the minimum token probability of a word (`speech.Token.LogProb`) flags wrong words with AUC 0.812 on the dictations and 0.771 on FLEURS. Below 0.5 it flags 1–2% of words, about half of them wrong, but catches only 10–14% of errors; below 0.9 it catches 53–65% while four of five flagged words are right. A third of dictation errors are deletions, which no word score can flag. Not used to gate text; usable as a hint for a review view or the LLM polish.
- **Open:** small changes (3 s context, blank penalty 0.5) make the stream drop whole spans at window seams (`dict-14` loses its last ~15 words); the defaults never did on these sets. It looks like the gap in the empty-window retry noted under window boundaries.

### fp32 against int8, and re-quantized int8 (`results/quant`)

The official fp32 export of the same Parakeet Unified release (`csukuangfj2/sherpa-onnx-nemo-parakeet-unified-en-0.6b-non-streaming` at `e69c9fb5…`) against the installed int8, which also quantizes its convolutions (77 `ConvInteger`, per-tensor uint8). `quant/requant.py` builds per-channel QInt8 variants: `rq` (MatMul only), `rqconv` (MatMul and Conv) and `rqpw` (MatMul only, after rewriting the encoder's 48 pointwise Conv1d layers as MatMul). `quant/run.sh` runs everything through gpubench.

| Set | Input | int8 | fp32 | rqpw |
| --- | --- | --- | --- | --- |
| FLEURS | normalized | 3.53% | 3.52%, +0.01 [−0.08, +0.11] | 3.60%, −0.07 [−0.18, +0.04] |
| 24 dictations | normalized | 4.37% | 4.23%, +0.14 [−0.10, +0.42] | 4.28%, +0.09 [−0.14, +0.36] |
| 1,000 AMI clips | normalized | 8.90% | 8.87%, +0.03 [−0.31, +0.37] | 8.90%, +0.00 [−0.36, +0.37] |
| FLEURS | raw | 5.13% | 3.95%, +1.18 [+0.87, +1.53] | 4.03%, +1.10 [+0.77, +1.46] |

Whisper WER; differences are int8 minus the variant with the paired 95% interval.

- **The int8 loss exists only on raw, quiet input,** caused by the quantized convolutions (`rqconv` keeps it). The daemon's level normalization already removes it, so fp32 gains nothing in production and costs 1.2 GB and ~30% more time. Not shipped.
- **`rqpw` is about twice as fast at the same accuracy:** on the dictation path in real time with spinning and memory pattern off, release-to-text p50/p90 0.219/0.329 s against 0.405/0.610 s and 0.342 against 0.489 CPU-s per audio-s, for ~200 MB more peak RSS (1,836 against 1,638 MB). It passes `--gate 0.5,0.1` on all three normalized sets; the only interval that excludes zero is plain WER on normalized FLEURS, −0.15 [−0.28, −0.02]. The slow part of the installed int8 is `ConvInteger`.
- **Shipped as the default final model** (`final_en` in the model catalog, folder `parakeet-unified-en-0.6b-int8-pw`). The files are in this project's GitLab package registry, pinned by SHA-256, with the NVIDIA Open Model License and the `NOTICE.txt` its redistribution clause asks for; the license allows distributing derivative models. Until a user downloads it, the daemon keeps using the previous int8 export. Not yet measured on AVX2-only x86 or on arm64.

### Background voices (`bgvoice`)

Does dropping words someone else said help, and what does it cost the speaker? Set: the 12 AMI test-set participants with the most headset speech; two dictations each of four consecutive segments (2.5–10 s) from meetings other than the enrollment one, 0.8 s apart, and about 30 s of enrollment from the meeting with the most of their speech. Other people's segments (2–5 s, other meeting series) are reverberated (synthetic room, RT60 0.4 s) and mixed in: `gap-12` and `gap-6` put one in each pause, 12 and 6 dB below the speaker's active level; `over-12` lays one over every other segment, 12 dB down. Headset recordings also carry their own crosstalk. Transcribed with the shipped recognizer, VAD and `transcript.Stream` (no pacing, every voice check run), on orthanc.

WER against the speaker's own words (about 1,340 per condition), plain normalization:

| Filter | clean | gap-12 | gap-6 | over-12 |
| --- | --- | --- | --- | --- |
| off | 10.4% (S59 D66 I14) | 50.0% (S113 D39 I517) | 60.0% (S131 D78 I594) | 18.8% (S90 D106 I56) |
| loudness + confidence | 10.4% (S59 D66 I14) | 49.7% (S113 D39 I513) | 59.8% (S131 D78 I591) | 18.8% (S89 D107 I56) |
| loudness + confidence + voice (shipped) | 10.4% (S59 D66 I14) | 16.7% (S73 D73 I78) | 18.2% (S70 D127 I47) | 16.4% (S82 D117 I21) |

- **The voice check does the work.** Background words (insertions) fall by 85% at −12 dB and 92% at −6 dB; on clean speech not one word changes. The price is next to the other voice: 11–49 more of the speaker's words deleted per condition (up to 3.7% at −6 dB), mostly at the change of voice, where a 1.5 s check hears both.
- **A clearly different voice goes at any loudness** (similarity below `SureNotYou`, 0.15). The first version also required the word to be at least 3 dB quieter, so a neighbour as loud as the speaker always got through (`gap-6`: 28.0%, 171 insertions). On one user's own dictations their 1.5 s checks scored 0.34–0.73 against their voice, 16 AMI speakers −0.25 to 0.25; mixed in at the same level, every word of three other speakers was dropped and none of theirs.
- **Loudness and confidence alone barely help:** a voice 12 dB down, reverberant, is still recognized with confidence, so "quiet and unsure" seldom holds. They add the less certain cases (`NotYou` 0.2 with quiet or unsure).
- **Thresholds** (`voice.DefaultOptions`): none adds an error on clean speech. `SureNotYou` 0.1 / 0.15 / 0.2 gives 21.6% / 18.2% / 17.3% on `gap-6` with 114 / 127 / 131 deletions; 0.15 keeps the speaker's lowest real scores (0.34) well clear. The thresholds were chosen on this same set; real dictations with background talk (`dictation.save_audio`) would confirm them.
- **Pause gating dropped:** treating audio the voice check calls foreign as silence while recording (so it neither holds back a pause nor gets decoded) lost 7 of the speaker's words on clean speech (10.4% → 11.1%) and removed no more background. Not shipped.
- **Cost:** a 1.5 s check takes 15.7 ms on one thread (TitaNet-S fp32, this laptop), one every 0.5 s of speech; the filter takes 46 µs for a 150-word dictation. The model adds 107 MB RSS, loaded only while a voice is set up. A dynamically quantized int8 TitaNet-S needs 59 MB but takes 48.6 ms per check; not used.

## GPU path: transcribe.cpp (Vulkan) vs sherpa-onnx (CPU)

Hex runs the same Parakeet models as GGUF files on transcribe.cpp (ggml) with Metal or Vulkan. This section measures that path against tacita's sherpa-onnx int8 recognizers on one machine and the same audio, before any product change. Files are in `results/gpu`.

### Setup

- **Machine:** Ryzen 7 8845H (8 cores), Radeon 780M integrated GPU (2 GB carve-out, Mesa 26.0.8 RADV, Vulkan 1.4), 28 GB RAM, Ubuntu 26.04.
- **transcribe.cpp:** v0.4.1 (`4d7c1ccefd39e5a9ea36cca5f8fefc6dcc14b99b`, MIT), the release Hex pins (Hex adds one patch that only trims which Vulkan shaders are built). It is built the way Hex's Linux release is (`scripts/build-linux.sh` there): shared, `GGML_NATIVE=OFF` (AVX2 CPU kernels), no system BLAS. There is one build with Vulkan and one CPU-only build.
- **Threads:** 4 for every engine, tacita's default `asr.threads`.
- **Audio:** the 24 dictations (`data/dictation-bench/dict`) and the 647 FLEURS utterances (`data/dictation-bench/utt`) from Data above.

| Model | Source | sha256 |
| --- | --- | --- |
| Parakeet Unified English, GGUF Q8_0 | `handy-computer/parakeet-unified-en-0.6b-gguf` at `7e948f21b7bdbac698d3318db9d350f1096f3b6c` (Hex's pin) | `4b50b6dd…f38795` |
| Parakeet TDT 0.6B v2, GGUF Q8_0 | `handy-computer/parakeet-tdt-0.6b-v2-gguf` at `07cee0616125a08ef619729bb47f40ef747e4bc4` (Hex's pin) | `f0d0e99c…4e5caa` |
| Parakeet TDT 0.6B v3, GGUF Q8_0 | `handy-computer/parakeet-tdt-0.6b-v3-gguf` at `85ac09ea12fc4b1112fa76810059364bc6adc9de` (Hex's pin) | `5859f779…802cc7` |
| Unified English, sherpa-onnx int8 | the installed `sherpa-onnx-nemo-parakeet-unified-en-0.6b-int8-non-streaming` | encoder `6716910b…d577e0` |
| TDT v2, sherpa-onnx int8 | the installed `sherpa-onnx-nemo-parakeet-tdt-0.6b-v2-int8` | encoder `a32b12d1…51ab` |
| TDT v2, sherpa-onnx fp32 (control) | `csukuangfj/sherpa-onnx-nemo-parakeet-tdt-0.6b-v2` at `86891485dd8ad7cb28cb1aade45c3e23d0197c30` | `encoder.weights` `90cd4bb6…a47cfe` |

`build.sh` checks the full GGUF checksums.

**gpubench** (`experiments/gpubench`) loads one engine (sherpa-onnx through `internal/speech`, or transcribe.cpp through its C API with `-tags tcpp`) and runs one mode:

- `oracle` decodes each clip whole. This is the release-to-text of a recognizer without streaming. An item's latency is the median of round-robin passes (three for the dictations, one for FLEURS).
- `stream` drives tacita's `transcript.Stream` with the production options and the engine as its decoder, using asrlab's loop (VAD, pauses, Stop 0.3 s after the audio). It times `Finish`, which is the production release-to-text. `stream0` awaits each decode, as `SPEED=0` does; `stream1` paces the audio in real time. Its sherpa Unified run reproduces asrlab's 9.58% plain and 8.09% normalized WER.
- `native` feeds 100 ms blocks to transcribe.cpp's own buffered stream for Unified English, with Hex's default of 5.6 s left context, 1.04 s chunk and 1.04 s right context. It times Finish from the end of the input. Hex's pause cap does not apply, because the inserted pauses are at most 1.4 s.

Each run records:

- CPU time per second of audio.
- Peak RSS, split into anonymous memory and file pages.
- The process's GPU memory, from its amdgpu `fdinfo` (`drm-memory-vram` and `drm-memory-gtt`, sampled every 25 ms).
- Model load time and the first decode.
- The 1-minute load average before, during and after the run.

Timing runs started below a load of 3 on a machine shared with other work. gpubench's own threads count in the load, so sherpa-onnx and CPU runs read 4–5. Model files were in the page cache.

```sh
ln -s /path/to/main/checkout/data data   # in a worktree
experiments/gpubench/build.sh            # data/gpu: transcribe.cpp, GGUF models, gpubench-{vulkan,cpu,sherpa}
experiments/gpubench/run.sh              # results/gpu/*.txt, *.jsonl.gz and scores.txt
```

WER below uses "whisper" normalization. `scores.txt` has plain WER, intervals and error types for every pair. The first three tables were measured before team-main levelled each decode window (`audio.Normalized`). They keep their timings and memory, but their sherpa-onnx WER is too pessimistic. The level-normalized comparison follows them.

### Results

Release-to-text, 24 dictations of 31–68 s (2,152 words):

| Engine | Model | Path | WER | Latency p50 / p90 / max | CPU-s per audio-s | Peak memory |
| --- | --- | --- | --- | --- | --- | --- |
| sherpa-onnx CPU | Unified int8 | whole clip | 15.61% | 1.96 / 3.12 / 3.36 s | 0.185 | RSS 2.73 GB |
| sherpa-onnx CPU | v2 int8 | whole clip | 10.36% | 1.87 / 3.01 / 3.28 s | 0.178 | RSS 2.07 GB |
| sherpa-onnx CPU | v2 fp32 | whole clip | 10.13% | 2.29 / 3.64 / 3.91 s | 0.219 | RSS 3.39 GB |
| transcribe.cpp Vulkan | Unified Q8_0 | whole clip | 6.37% | 0.53 / 0.79 / 0.82 s | 0.012 | RSS 0.34 + GTT 0.98 + VRAM 0.16 GB |
| transcribe.cpp Vulkan | v2 Q8_0 | whole clip | 9.67% | 0.46 / 1.37 / 1.40 s | 0.015 | RSS 0.35 + GTT 1.23 GB |
| transcribe.cpp Vulkan | v3 Q8_0 | whole clip | 11.11% | 0.55 / 1.43 / 1.56 s | 0.023 | RSS 0.40 + GTT 1.24 GB |
| transcribe.cpp CPU | Unified Q8_0 | whole clip | 6.37% | 2.82 / 4.43 / 4.81 s | 0.261 | RSS 1.51 GB (0.71 file) |
| transcribe.cpp CPU | v2 Q8_0 | whole clip | 9.62% | 2.64 / 4.18 / 4.42 s | 0.243 | RSS 1.71 GB (0.71 file) |
| sherpa-onnx CPU | Unified int8 | `transcript.Stream`, real time | 8.09% | 0.33 / 0.51 / 0.67 s | 0.513 | RSS 1.76 GB |
| transcribe.cpp Vulkan | Unified Q8_0 | `transcript.Stream`, real time | 4.18% | 0.15 / 0.20 / 0.26 s | 0.088 | RSS 0.52 + GTT 0.70 + VRAM 0.08 GB |
| transcribe.cpp CPU | Unified Q8_0 | `transcript.Stream`, real time | 4.18% | 0.48 / 0.81 / 0.97 s | 0.621 | RSS 1.82 GB (0.72 file) |
| transcribe.cpp Vulkan | Unified Q8_0 | buffered stream (Hex), real time | 7.16% | 0.14 / 0.15 / 0.15 s | 0.091 | RSS 0.37 + GTT 0.70 GB |
| transcribe.cpp CPU | Unified Q8_0 | buffered stream (Hex), real time | 6.97% | 0.43 / 0.45 / 0.46 s | 1.401 | RSS 1.29 GB (0.71 file) |

`transcript.Stream` with each decode awaited (`stream0`, median of three passes):

| Engine | Model | WER | Finish p50 / p90 / max | Peak memory |
| --- | --- | --- | --- | --- |
| sherpa-onnx CPU | Unified int8 | 8.09% | 0.24 / 0.44 / 0.71 s | RSS 1.84 GB |
| sherpa-onnx CPU | v2 int8 | 6.37% | 0.30 / 0.62 / 0.70 s | RSS 1.67 GB |
| transcribe.cpp Vulkan | Unified Q8_0 | 4.18% | 0.12 / 0.19 / 0.27 s | RSS 0.60 + GTT 0.70 + VRAM 0.08 GB |
| transcribe.cpp Vulkan | v2 Q8_0 | 5.34% | 0.13 / 0.23 / 0.24 s | RSS 0.65 + GTT 0.70 + VRAM 0.08 GB |
| transcribe.cpp CPU | Unified Q8_0 | 4.18% | 0.33 / 0.66 / 1.07 s | RSS 1.98 GB (0.72 file) |

FLEURS, 647 utterances of 3.6–29.3 s (14,557 words), each decoded whole:

| Engine | Model | WER | Latency p50 / p90 | Decode s per audio s | CPU-s per audio-s | Peak memory |
| --- | --- | --- | --- | --- | --- | --- |
| sherpa-onnx CPU | Unified int8 | 5.13% | 0.37 / 0.56 s | 0.040 | 0.180 | RSS 1.94 GB |
| sherpa-onnx CPU | v2 int8 | 4.58% | 0.36 / 0.53 s | 0.038 | 0.172 | RSS 1.78 GB |
| sherpa-onnx CPU | v2 fp32 | 4.09% | 0.46 / 0.68 s | 0.048 | 0.224 | RSS 3.11 GB |
| transcribe.cpp Vulkan | Unified Q8_0 | 3.48% | 0.13 / 0.17 s | 0.013 | 0.015 | RSS 0.77 + GTT 0.74 + VRAM 0.13 GB |
| transcribe.cpp Vulkan | v2 Q8_0 | 3.62% | 0.12 / 0.16 s | 0.012 | 0.014 | RSS 0.72 + GTT 0.88 + VRAM 0.14 GB |
| transcribe.cpp Vulkan | v3 Q8_0 | 4.37% | 0.16 / 0.21 s | 0.017 | 0.022 | RSS 0.81 + GTT 0.89 + VRAM 0.14 GB |
| transcribe.cpp CPU | Unified Q8_0 | 3.47% | 0.55 / 0.84 s | 0.058 | 0.232 | RSS 1.84 GB (0.71 file) |
| transcribe.cpp CPU | v2 Q8_0 | 3.63% | 0.54 / 0.83 s | 0.058 | 0.230 | RSS 1.85 GB (0.71 file) |

With the daemon's decode-window level normalization (`-norm`, which is `audio.Normalized` as in `internal/daemon/session.go`) applied to both engines' decode inputs. These runs measured accuracy only: Unified English, `transcript.Stream` with each decode awaited, one pass (`*-norm` files):

| Set | sherpa-onnx int8 | transcribe.cpp Q8_0 (Vulkan) | transcribe.cpp − sherpa-onnx (95% interval) | Without normalization, sherpa-onnx / transcribe.cpp |
| --- | --- | --- | --- | --- |
| 24 dictations, `transcript.Stream` | 4.37% | 4.18% | −0.19 (−0.54, +0.19) | 8.09% / 4.18% |
| 24 dictations, whole recording | 6.41% | 4.60% | −1.81 (−3.86, −0.40) | 15.61% / 6.37% |
| FLEURS, 647 utterances, one pass | 3.53% | 3.57% | +0.03 (−0.13, +0.20) | 5.13% / 3.48% |

- **With levelled input the two runtimes are equally accurate.**
  - **Unnormalized:** without normalization the GGUF files looked much better (4.18% against 8.09% in the stream, 3.48% against 5.13% on FLEURS).
  - **The lead was level:** that lead came from the input level, not the runtime. sherpa-onnx's int8 export loses quiet FLEURS speech, and normalization gains it 3.72 points in the stream (interval −7.07, −1.36). transcribe.cpp gains nothing there (4.18% both ways).
  - **Levelled:** with both levelled, the stream ties at 4.37% against 4.18% (−0.54, +0.19) and FLEURS ties at 3.53% against 3.57%.
  - **Whole recordings:** only whole 31–68 s recordings still differ, at 6.41% against 4.60%: sherpa-onnx makes 52 deletions against 19. The production stream decodes windows of at most 15 s, so this difference does not reach a dictation.
- **The Vulkan and CPU builds of transcribe.cpp give near-identical transcripts:** 3.48% against 3.47% on FLEURS. Unified's transcripts are identical for all 24 dictations and for 634 of the 647 FLEURS utterances.
- **The v2, v3 and fp32 rows predate normalization.** Read them as unnormalized comparisons only. The fp32 control (4.09% against int8's 4.58% on FLEURS) shows int8 sensitivity on raw input; it says nothing about levelled input, which was not run for v2.
- **Hex's buffered stream is less accurate than tacita's windowing:** 7.16% against 4.18% for the levelled `transcript.Stream` on the same file (interval +1.08, +5.41), with 73 deletions against 14. It was fed the raw audio, since a stream has no window to level, and transcribe.cpp did not need the level above. Its Finish takes 0.14 s on Vulkan, no faster than `transcript.Stream` on Vulkan (0.15 s p50, 0.20 s p90). It decodes 0.08–0.13 s per second of audio on Vulkan, 7–10 times the whole-clip cost. On the CPU it keeps up (blocks at most 0.30 s late), but it occupies 1.4 cores for as long as the dictation lasts.
- **Latency on Vulkan:**
  - A whole FLEURS sentence takes 0.13 s against 0.37 s with sherpa-onnx. A 46 s dictation takes 0.53 s against 1.96 s.
  - In the production stream, release-to-text drops from p50 0.33 s and p90 0.51 s to 0.15 s and 0.20 s.
  - transcribe.cpp on the CPU (AVX2, no BLAS, as Hex ships it) decodes about 1.45× slower than sherpa-onnx. In the real-time stream on the CPU, release-to-text rises to p50 0.48 s and p90 0.81 s, against 0.33 s and 0.51 s.
- **CPU use:** Vulkan needs 0.012–0.015 CPU seconds per second of audio for whole clips, against 0.18 for sherpa-onnx. In the real-time stream it needs 0.09 against 0.51. That leaves the cores and the battery to other work.
- **Memory:** tacita holds about 2 GB resident.
  - **sherpa-onnx:** a process with only the int8 recognizer peaks at 1.8 GB RSS in the stream and 2.7 GB for whole 68 s recordings, all of it anonymous memory.
  - **transcribe.cpp on Vulkan:** process RSS of 0.3–0.8 GB, plus 0.7–1.2 GB of GTT and at most 0.16 GB of VRAM. The 697 MiB of weights live in GTT, outside the RSS. On this integrated GPU both GTT and the carve-out are system memory. For Unified the total is 1.3–1.6 GB against 1.8–2.7 GB, 0.3–1.25 GB less.
  - **Growth over time:** with transcribe.cpp the anonymous RSS grew from 0.05 GB after load to 0.69 GB over the 647 FLEURS decodes, but 390 MiB of that is the audio gpubench loads up front: the library itself levels off at about 250 MB (`results/vulkan`). Hex's session rotation (a fresh session after every decode, `-rotate`) does not help (288 MB). The shipped engine keeps one session and calls `malloc_trim` after 1 s without a decode, which holds it at 108–119 MB between dictations with no measurable decode cost.
  - **transcribe.cpp on the CPU:** peaks at 1.5–2.0 GB RSS, 0.71–0.72 GB of which is the memory-mapped GGUF in reclaimable page cache.
- **Load and warm-up:**
  - Loading a GGUF takes 0.23–0.67 s, including the 697 MiB copy to the device on Vulkan. The sherpa-onnx int8 models take 1.6–2.0 s, and the fp32 one 2.1–2.2 s.
  - The first decode of a dictation takes 0.46 s on Vulkan against 1.6 s for sherpa-onnx. With Mesa's shader cache disabled (`oracle-dict-vk-unified-cold`) it takes 0.69 s.
- **Build:** a first build linked to multi-threaded OpenBLAS, the default for transcribe.cpp source builds, spent about eight times the CPU time with no gain in speed during a smoke test. Hex's release links no BLAS, and neither do these builds.

### Recommendation

Adopt transcribe.cpp only as an optional Vulkan decoder behind `transcript.Stream`, not as tacita's default recognizer runtime. Keep sherpa-onnx on the CPU. This is now shipped as `asr.engine = "vulkan"` in builds made with `scripts/install --vulkan` (`results/vulkan`): through the real daemon in real time, 24 dictations gave 4.14% against sherpa-onnx's 4.32% whisper WER (−0.19 [−0.56, +0.19], a tie) and stop-to-paste p50/p90 of 0.08/0.19 s against 0.30/0.55 s. A GGUF that fails to load or decode falls back to sherpa-onnx.

- **Accuracy:** no reason to switch. With the daemon's level normalization, sherpa-onnx's int8 Unified matches the GGUF Q8_0 file in the stream and on FLEURS.
- **On a working Vulkan driver the gain is speed and footprint:**
  - Release-to-text of 0.15 s p50 and 0.20 s p90, against 0.33 s and 0.51 s.
  - A sixth of the CPU time.
  - 0.3–1.25 GB less memory.

  These timings were measured without normalization. The unpaced levelled runs show the same Finish times: 0.13 s and 0.19 s against 0.24 s and 0.43 s.
- **On the CPU alone transcribe.cpp loses:** the same accuracy at 1.45 times sherpa-onnx's decode time (0.48 s against 0.33 s p50 and 0.81 s against 0.51 s p90 in the real-time stream).
- **What it would replace:** on GPU machines, `speech.Offline` and its `Refiner`, loading `parakeet-unified-en-0.6b-Q8_0.gguf`. `transcript.Stream`'s windowing, normalization and preview stay. Do not take Hex's buffered stream as the dictation text.
- **What it costs:** a second inference runtime beside sherpa-onnx, which stays for the CPU path, the VAD, the wake phrase and diarization. It also adds the Vulkan shader build and per-driver probing. That is worth it if lower release-to-text and CPU load on GPU machines are wanted. Accuracy alone does not justify it.

Conditions:

- **GPU backend:** use Vulkan only on a GPU device that passes a load-and-decode probe. Fall back to sherpa-onnx when the probe fails or the library reports `TRANSCRIBE_ERR_BACKEND`. Only Mesa RADV on an RDNA3 integrated GPU was measured. NVIDIA, Intel, Windows drivers and Metal on macOS are not.
- **Memory:** about 1 GB of GPU-visible memory (GTT or VRAM) for the weights and buffers. On integrated GPUs that is system memory, so the saving is the difference above, not the whole RSS.
- **Build:** build as Hex does, with `GGML_NATIVE=OFF` and no system BLAS. The Vulkan shaders need `glslc` at build time and the Vulkan loader at run time. transcribe.cpp ships Silero VAD and Sortformer, which were not evaluated.
- **Not measured:**
  - Meetings and far-field audio.
  - Cold page-cache loads.
  - The RSS growth over a long-running process (resolved above).

## Tacita against Hex, end to end (`results/hexbench`)

The applications themselves, not their recognizers, on the first 8 dictations (6.1 min, 753 words) in real time, on the machine above with nothing else heavy running (load 1.6–2.1). `hexbench/run.sh` downloads and checks everything it needs.

- **Hex:** the 3.5.2 Linux release binary (`hex-3.5.2-linux-x64`, sha256 `4e066beb…836731a`) with the models it pins (Parakeet Unified English Q8_0, Silero VAD 6.2), isolated as Hex's own `perf/` benches isolate it: its own data folder, Xvfb, D-Bus session and runtime directory, no updates. `HEX_AUDIO_FIXTURE` stands in for the microphone; the driver starts each dictation as its recording begins and sends `dictation stop --print` 0.3 s after it ends, through the local API as the `hex` CLI does. Default settings except: no sounds, and the indicator hidden (on Xvfb it renders on llvmpipe, about two cores while recording). One warm-up dictation first, as Hex's dictation bench does. Hex picked Vulkan on the 780M and streamed.
- **Tacita:** `evaldaemon -speed 1` at `989b767`, default config (sherpa-onnx with the per-channel int8 final model, 4 threads), and with `asr.engine = "vulkan"` on the same GGUF Hex uses.
- **Both:** the same audio and the same Stop (0.3 s after the recording, after 0.6 s of lead room tone); latency is Stop to text. CPU and peak memory are of the process tree, sampled every 0.25 s; GTT and VRAM from amdgpu `fdinfo`.

| App | Engine | WER (whisper) | Stop to text p50 / p90 / max | CPU-s per audio-s | Peak memory |
| --- | --- | --- | --- | --- | --- |
| Hex 3.5.2 | transcribe.cpp Vulkan | 4.52% (S20 D9 I5) | 1.16 / 1.65 / 1.65 s | 0.092 | RSS 0.28 + GTT 0.69 + VRAM 0.28 GB |
| Tacita | sherpa-onnx CPU (default) | 3.72% (S19 D4 I5) | 0.00 / 0.47 / 0.47 s | 0.384 | RSS 1.82 GB |
| Tacita | transcribe.cpp Vulkan | 3.85% (S21 D4 I4) | 0.00 / 0.31 / 0.31 s | 0.223 | RSS 0.66 + GTT 0.69 + VRAM 0.08 GB |

- **Accuracy:** Hex − Tacita is +0.80 points against the CPU engine (95% interval −0.28, +2.11) and +0.66 against Vulkan (−0.66, +2.09): Tacita is ahead, but 8 dictations do not settle it. The difference is deletions (9 against 4).
- **Latency:** Hex's stream judged itself unusable on 5 of the 8 dictations (`source=fallback`: its coverage check found speech the stream had not transcribed) and decoded the whole recording after Stop, 1.07–1.65 s; the 3 it kept took 0.56–0.59 s. Tacita had pasted 5 of 8 within 2 ms of Stop, because `transcript.Stream` has decoded everything up to the last pause by then; the other 3 took 0.16–0.47 s.
- **Caveat on Tacita's latency:** evaldaemon feeds the audio after Stop unpaced, so Tacita's 0.1 s `audio.release_tail` costs no wall time here; a real release adds up to 0.1 s. Hex's release tail (adaptive, at most 0.2 s) is inside its numbers.
- **CPU and memory:** Hex on Vulkan uses the least CPU (0.09 against 0.22 for Tacita on Vulkan, whose preview recognizer and VAD stay on the CPU) and the least resident memory. Tacita's CPU path holds 1.8 GB.
- **Not measured:** the indicator and overlay of either app, Hex on the CPU (it transcribes the whole clip after Stop there), the other 16 dictations, real microphones.

## Mixed-precision `MXFP4` Hessian GPTQ & `CPU_REPACK` (`quant-mxfp4`, `results/quant-mxfp4`)

A 50-model quantization sweep of Parakeet Unified English 0.6B (`experiments/quant-mxfp4`) replaced both the 688 MB ONNX `int8-pw` model and the 731 MB `Q8_0` GGUF with a single 356.4 MB unified GGUF (`parakeet-unified-en-0.6b-UD-MXFP4-Q6-GPTQ-d10.gguf`, `4.84 bpw`) running on `transcribe.cpp v0.6.0` across Metal, Vulkan, and `CPU_REPACK` SIMD.

- **Method:** Sensitivity-guided mixed precision (`Q8_0` on `pred`/`joint`/`pre_encode`, `Q6_K` on the 83 outlier projections) plus custom GPU `cuSOLVER` `float64` Cholesky $H^{-1}$ GPTQ `MXFP4` on the remaining 182 projections using exact Hessians collected on disjoint `giga-calib300` (`265/265`, `corr ≥ 0.99984` vs 1st-order `imatrix`). Regularizing with Tikhonov `--damp 0.10` (`max_chol_chk = 2.76e-13`) eliminated the clean-nullspace AMI regression seen at `--damp 0.01`.
- **Accuracy (`results/quant-mxfp4/score-all-50-final.txt`, 10k paired bootstrap):** Beats both `F16` (3/4 domains) and desktop `rqpw` (all domains) on **both W4A8 and W4A16**: `FLEURS 3.57% / 3.59%`, `Dict stream0 4.18% / 4.14%`, `AMI-1000 8.80% / 8.82%` (#1 overall), `-20 dB quiet 16.50% / 16.73%` (#1 overall), `0` non-speech hallucinations. Only NVIDIA Blackwell `sm_120` W4A4 CUDA MMQ degraded `MXFP4`; W4A8 (CPU/NEON) and W4A16 (Metal/Vulkan) matched within `±0.01–0.05pp` with 89–90/90 clip-by-clip parity across x86_64, Pixel 8, and iPhone 17 Pro.
- **CPU speedup (`packaging/patches/transcribe-cpu-repack-mxfp4.patch`):** Upstream `transcribe.cpp v0.6.0` skipped `ggml`'s `CPU_REPACK` buffer for `MXFP4`. Routing 2D `MXFP4` weights to `CPU_REPACK` (with a safe `probe->extra != nullptr` ISA capability check) cut Ryzen CPU RTF by **2.07×** (`0.0986 → 0.0476 RTF`, `591 MB` peak RSS — faster than `Q8_0` at `0.0530 RTF` and 3× less RAM than `sherpa-onnx`).
- **Shipped:** Default `final_en` model (`parakeet-unified-en-0.6b-ud-mxfp4-q6-gptq`, pinned by SHA-256 in this project's GitLab package registry) and `asr.engine = "auto"` with `transcribe.cpp v0.6.0` built across Linux (x86_64/aarch64 Vulkan+CPU_REPACK), macOS (arm64 Metal + x86_64 AVX2 CPU_REPACK), and Windows (x64 `mingw-w64` CPU_REPACK). See `results/quant-mxfp4/README.md` for all tables and device logs.
