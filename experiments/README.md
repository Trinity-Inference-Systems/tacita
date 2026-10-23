# Evaluation harness

Experiment code and results behind the dictation and meeting changes on `team-main` (commits `31fd9f5` to `e1dc926`), kept for review. None of it is part of the product build. The programs load the installed models from `~/.local/share/dictatr/models` and read benchmark audio from `data/`, which is not committed (FLEURS and AMI are CC BY 4.0); the scripts below rebuild it. Everything ran on a Ryzen 7 8845H with other work running, so latencies are indicative.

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

## Programs

- **asrlab** (`go build -o /tmp/asrlab ./experiments/asrlab`)
  - `-mode mkdict` builds the dictation sets above.
  - `-mode oracle MANIFEST` decodes each WAV in one pass (`-method modified_beam_search` for beam search, `-model DIR` for another Parakeet).
  - `-mode simulate MANIFEST minGap,longPause,maxWindow,stableTail,minSilence,ctx,gapAny,minWindow` is the offline prototype of the window and cut policy.
  - `-mode stream MANIFEST Context,MaxWindow,MinGap,PauseCut,StableTail` drives `internal/transcript.Stream` the way the daemon does and reports WER, audio decoded per second of input and `Finish` latency. Zero fields take the production defaults. `SPEED` paces the audio; `SPEED=0` waits for each decode, as a decoder that keeps up with real time would.
  - `-mode probe|speed WAV...` prints recognizer output and speed.
- **evaldaemon** (`go build -o /tmp/evaldaemon ./experiments/evaldaemon && /tmp/evaldaemon -speed 1 -n 8 -out e2e.jsonl -log e2e.log`) replays dictations through the real daemon and engines. It starts with the push command, stops 0.3 s after the audio and captures the paste, then reports WER and the time from Stop to paste. The previous pipeline was measured with the same program built in a worktree at `e1daa14` (`/tmp/dictatr-old`).
- **evalmeeting** (`go build -o /tmp/evalmeeting ./experiments/evalmeeting && /tmp/evalmeeting -manifest data/meeting-bench/meetings/manifest.json -n 6`) transcribes each meeting with `transcript.Stream` (cached as `*.tokens.json`; `-speed` paces it) and diarizes it. It reports:
  - DER: 10 ms frames, 0.25 s collar, overlap scored, greedy one-to-one speaker mapping.
  - Word speaker accuracy: words inside a single reference speaker turn whose label maps to that speaker.
  - Cluster count (`speakers`) and labels left in the transcript (`labelled`).

  `-thresholds` sweeps the clustering threshold (0 runs the production diarizer), `-embedding` swaps the embedding model, and `-old` also scores the previous per-region pipeline and writes both transcripts for `eval/meeting_wer.py`.
- **eval/meeting_wer.py** computes speaker-agnostic WER of meeting transcripts in time order. It is for comparing pipelines, not an absolute score.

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
- `pw-*`: the final round. Context 4 with 15 s windows (9.58%) shipped. `pw-v2` runs Parakeet TDT 0.6B v2 with the options of `pv-4,20,0.6,1.0,1`: 7.80% against 9.77% for Unified. Unified stays: its published AMI meeting WER is better (10.14% against 11.16%), and switching to it was a deliberate recent choice.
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
