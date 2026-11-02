# Entailment batch batch-009: sentences mode, rubric v4
This view has 973 lines and 50 items. The file reader shows at most 300 lines per call: read every line, paging with ranges such as `:301-600`, before writing
verdicts.


## Rubric

SENTENCE MODE. For each item, decide whether the CITED claims, each with its quote where one exists, jointly support the report SENTENCE as worded.
- supported: every assertion in the sentence is backed by at least one cited claim. Paraphrase is fine. A recommendation or inference is supported if it is
worded as one (e.g. "(our recommendation)", "(inferred)", "should", a harness-implications bullet) and the cited evidence motivates it.
- overstated: the direction is backed, but the sentence is stronger than its evidence. It drops a hedge, widens scope, adds a number or causal link, or states a
contested, secondary or hearsay claim as settled fact without a marker such as "(contested)" or "(secondary)".
- not_supported: at least one assertion has no backing in any cited claim, or a source is said to recommend something it does not.
- contradicted: a cited claim says the opposite.
Markers: each contested, secondary or hearsay clause needs its own inline marker; a section heading never counts as one.
Author positions: text labeled "(our design choice)", "(our recommendation)" or "(inferred)" is the authors' own position. Judge only whether its cited parts
are supported and whether the label is present.
Gaps: "[NFD]" declares that the evidence pack has no finding; never penalize the gap statement itself, judge the rest of the sentence.
Tables: a table item is the header row, a newline, then one data row; judge the cells against the header. Cited ids may appear bare in a ledger column.
Judge only from the cited claims and quotes. If unsure between two labels, choose the stricter one (later in the list).
reason: one sentence naming the unsupported or overstated part. It is required for every label except supported.
Source attribution: the sentence may name the source a cited claim comes from; the ledger records sources separately. A cited claim without a quote (SECONDARY
or HEARSAY tier) is judged on its claim text alone, and the sentence must mark it "(secondary)" or "(hearsay)".

Labels, least to most severe: supported, overstated, not_supported, contradicted
Write one JSON row per item to verdicts/<JUDGE>/batch-009.jsonl, with the label under the key "verdict": {"id": "<item id>", "verdict": "<label>", "reason":
"<one sentence>"} plus any fields the rubric adds.

## Items

### id: ca1523b5d9c5#74a2c8ab94

- **section:** 8.2 Level, AGC, clipping, device and codec
- **sentence:** Restoration gave over 4% relative WER reduction on utterances with more than 0.5% clipped samples [W8-C17].
- **cited:**
  - cid: W8-C17
    claim: Maymon et al. ('Restoration of clipped signals with application to speech recognition') show that their restoration methods can achieve over 4%
      relative WER reduction on utterances with more than 0.5% clipped samples.
    quote: the effects of these methods on the accuracy of speech recognition are studied, and it is shown that over 4% relative word error rate reduction can
      be achieved on speech utterances with more than 0.5% clipped samples.
    tier: PRIMARY
    contested: False
    source: Restoration of Clipped Signals with Application to Speech Recognition

### id: 73166de132db#98608f8094

- **section:** 8.2 Level, AGC, clipping, device and codec
- **sentence:** One forum user found quiet far-field audio (about ±0.05 amplitude) gave poor ASR, and peak normalisation seemed to fix it [W8-C19].
- **cited:**
  - cid: W8-C19
    claim: A forum user working on far-field ASR reports that quiet audio (about ±0.05 amplitude) gave subpar ASR and that peak normalisation before the model's
      processor seems to fix it.
    quote: i am currently working on far-field asr, and when the audio is quiet (+-0.05 amplitude), i find the asr performance subpar. does the model not
      perform loudness/peak normalisation in the processor? doing the peak normalisation before the processor seems to fix the asr issue, and i get numbers that
      i'd expect from the dataset.
    tier: PRIMARY
    contested: False
    source: ibm-granite/granite-speech-4.1-2b discussion #9: Is peak/loudness normalisation needed for quiet audio segments?

### id: 81122a4534b0#5cfe7aad01

- **section:** 8.2 Level, AGC, clipping, device and codec
- **sentence:** The ASR engine mattered much more than the recording device, though device choice had a statistically detectable effect on WER [W8-C26].
- **cited:**
  - cid: W8-C26
    claim: In Tran et al.'s study, variation across ASR engines was substantially larger than variation introduced by recording devices, though device choice
      had a statistically detectable effect on WER.
    quote: Variation across ASR engines was substantially larger than variation introduced by recording devices, although device choice had a statistically
      detectable effect across WER, clinical concept recall, and sentence-level semantic similarity.
    tier: PRIMARY
    contested: False
    source: Does Recording Hardware Matter for Clinical Speech Recognition? Evaluating ASR Performance Across Consumer Devices

### id: 505f89bd558f#8844a6f2cb

- **section:** 8.2 Level, AGC, clipping, device and codec
- **sentence:** A professional desktop microphone consistently gave the lowest WER in that study [W8-C27].
- **cited:**
  - cid: W8-C27
    claim: In Tran et al.'s device study, with their device selection and evaluation dataset, the professional-quality desktop microphone consistently produced
      the lowest WER.
    quote: With our device selection and evaluation dataset, the professional quality desktop microphone consistently produced the lowest WER.
    tier: PRIMARY
    contested: False
    source: Does Recording Hardware Matter for Clinical Speech Recognition? Evaluating ASR Performance Across Consumer Devices

### id: 45329e2e8210#c2ea4aef3c

- **section:** 8.2 Level, AGC, clipping, device and codec
- **sentence:** One laptop-microphone encounter reached 56% WER across all engines [W8-C28].
- **cited:**
  - cid: W8-C28
    claim: One encounter recorded through the laptop microphone had unusually high WER (56%) across all ASR engines.
    quote: Inspection of WER distributions identified one encounter with unusually high WER across all ASR engines with the he laptop microphone (WER 56%).
    tier: PRIMARY
    contested: False
    source: Does Recording Hardware Matter for Clinical Speech Recognition? Evaluating ASR Performance Across Consumer Devices

### id: 8c9522e1812c#acbce42af3

- **section:** 8.2 Level, AGC, clipping, device and codec
- **sentence:** Bluetooth headset mics on macOS switch to bidirectional audio, and Handy advises using a built-in or external mic instead [W13-C01].
- **cited:**
  - cid: W13-C01
    claim: Handy's README warns that a Bluetooth headset microphone on macOS may reduce playback quality or volume while recording because Bluetooth switches to
      bidirectional audio, and advises selecting the built-in or an external microphone instead.
    quote: Using a Bluetooth headset microphone on macOS may temporarily reduce playback quality or volume while recording because Bluetooth switches to
      bidirectional audio. Keep your headphones as the output device and select your Mac's built-in or an external microphone in Handy to avoid this.
    tier: PRIMARY
    contested: False
    source: cjpais/Handy README

### id: 5e151b592e89#aa9bd9155b

- **section:** 8.2 Level, AGC, clipping, device and codec
- **sentence:** In one guide, Silero VAD in Handy discarded most speech from a DJI Mic 3 Bluetooth input, and disabling VAD restored it [W13-C06].
- **cited:**
  - cid: W13-C06
    claim: The guide author found that Silero VAD in Handy discarded most speech from a DJI Mic 3 Bluetooth input, and disabling VAD restored full sentences.
    quote: Silero VAD discarded most speech from my DJI Mic 3 Bluetooth input; disabling it restored full sentences.
    tier: PRIMARY
    contested: False
    source: Global Dictation with Speech-to-Text

### id: b299f2bf49fa#b0474cbd00

- **section:** 8.3 Pre-roll, tail and pauses
- **sentence:** TypeWhisper measured about 130 ms from recording request to first audio buffer, and lost the first word when speech started earlier [W13-C20].
- **cited:**
  - cid: W13-C20
    claim: Without pre-roll, the TypeWhisper author measured about 130 ms from recording request to first audio buffer, and the first word is lost whenever
      speech starts earlier than that.
    quote: built-in and usb inputs only call engine.prepare() in the prewarm and start the engine after the press, and clearrecordingbuffer discards anything
      captured before the request. request to first buffer was about 130 ms in my runs, and the first word is lost whenever speech starts earlier than that.
    tier: PRIMARY
    contested: False
    source: Add opt-in microphone pre-roll so the first words after the hotkey are not lost #1497

### id: 968d11cc6cc9#352db29730

- **section:** 8.3 Pre-roll, tail and pauses
- **sentence:** With a 500 ms ring-buffer pre-roll it was 100% at every offset [W13-C19, W13-C21].
- **cited:**
  - cid: W13-C19
    claim: TypeWhisper's opt-in microphone pre-roll keeps the selected non-Bluetooth input running with the last 500 ms of audio in a bounded in-memory ring
      buffer and prepends it to the recording when dictation starts.
    quote: adds an opt-in "microphone pre-roll" setting (off by default). while it is on, the selected non-bluetooth input keeps running and the last 500 ms of
      audio sit in a bounded in-memory ring buffer. when a dictation starts, that buffer is put in front of the recording, so words spoken right at or slightly
      before the hotkey press are no longer cut off.
    tier: PRIMARY
    contested: False
    source: Add opt-in microphone pre-roll so the first words after the hotkey are not lost #1497
  - cid: W13-C21
    claim: In TypeWhisper's measurement, mean word overlap with the test phrase was 67-92% without pre-roll for speech onsets up to +100 ms and 100% with
      pre-roll at every offset, with about 434-447 ms of pre-roll handed off per dictation.
    quote: Mean word overlap with the phrase was 67–92 % before for onsets up to +100 ms and 100 % after for every offset. The log shows about 434–447 ms of
      pre-roll handed off per dictation.
    tier: PRIMARY
    contested: False
    source: Add opt-in microphone pre-roll so the first words after the hotkey are not lost #1497

### id: bce6c3dddc8b#dde9374a00

- **section:** 8.3 Pre-roll, tail and pauses
- **sentence:** Cold capture lost initial syllables when speech came 150–300 ms before the mic was ready [W13-C10].
- **cited:**
  - cid: W13-C10
    claim: In Hex's replay harness, a warm 450 ms pre-roll kept the initial word even when speech began 300 ms before the key press, whereas cold capture with 0
      ms pre-roll lost initial syllables when speech preceded microphone readiness by 150-300 ms.
    quote: Warm 450 ms pre-roll kept the initial word even when speech began `-300 ms` before press, whereas cold 0 ms pre-roll lost initial syllables when
      speech preceded readiness by `150–300 ms`.
    tier: PRIMARY
    contested: False
    source: Hex (Rust) docs/features/dictation.md

### id: 496b466cd59c#4ded1f8900

- **section:** 8.3 Pre-roll, tail and pauses
- **sentence:** Keeping the recorder primed removed about 500 ms of latency for later recordings [W13-C08].
- **cited:**
  - cid: W13-C08
    claim: Hex's changelog says keeping AVAudioRecorder primed between sessions eliminated about 500 ms of latency for successive recordings.
    quote: Optimize recorder startup by keeping AVAudioRecorder primed between sessions, eliminating ~500ms latency for successive recordings
    tier: PRIMARY
    contested: False
    source: kitlangton/Hex CHANGELOG.md

### id: 7ed72dc2cf07#106889b3d9

- **section:** 8.3 Pre-roll, tail and pauses
- **sentence:** That fell to 7/10 at −100 ms and 2/10 at −200 ms [W13-C11].
- **cited:**
  - cid: W13-C11
    claim: Before Hex added a release tail, its replay of 102 clips with Unified English kept the final word on 10/10 real clips when the release came at 0 to
      +200 ms, but only 9/10 at -50 ms, 7/10 at -100 ms, 4/10 at -150 ms and 2/10 at -200 ms.
    quote: On 2026-10-15, before the tail, across 102 clips (70 real voice recordings, 20 macOS `say` clips, and 12 ElevenLabs `eleven_v4` clips) with Unified
      English, clips matched the release to the sample; releasing at `0 ms`..`+200 ms` kept the final word on 10/10 real clips (`-50 ms`: 9/10; `-100 ms`: 7/10;
      `-150 ms`: 4/10; `-200 ms`: 2/10).
    tier: PRIMARY
    contested: False
    source: Hex (Rust) docs/features/dictation.md

### id: 4f352a5b5e1a#b3c209336c

- **section:** 8.3 Pre-roll, tail and pauses
- **sentence:** Hex's 200 ms tail delays text by up to 200 ms (300 ms if the stream stalls) [W13-C12].
- **cited:**
  - cid: W13-C12
    claim: Hex's macOS coordinator blocks on its 200 ms post-release tail, so transcription and submission follow the key release by up to 200 ms (300 ms if the
      stream stalls).
    quote: The macOS coordinator blocks on the tail, so HUD Transcribing and submission follow the release by up to 200 ms (300 ms on a stalled stream).
    tier: PRIMARY
    contested: False
    source: Hex (Rust) docs/features/dictation.md

### id: 6529f0f6e18e#2ed11460b4

- **section:** 8.3 Pre-roll, tail and pauses
- **sentence:** Hex feeds 400 ms of silence when finishing a stream [W13-C13], and it pads clips under 1.5 s for its runtime [W13-C09].
- **cited:**
  - cid: W13-C13
    claim: When finishing a Unified English stream on macOS, Hex feeds 400 ms of silence, the same padding the whole-clip path receives.
    quote: collect the 200 ms tail - finish with the complete clip - feed any unfed remainder - macos unified english: feed 400 ms of silence, as the whole clip
      gets - finalize
    tier: PRIMARY
    contested: False
    source: Hex (Rust) docs/features/dictation.md
  - cid: W13-C09
    claim: Hex pads Parakeet recordings shorter than 1.5 s so that the FluidAudio runtime accepts them.
    quote: Pad sub-1.5s Parakeet recordings so FluidAudio accepts them
    tier: PRIMARY
    contested: False
    source: kitlangton/Hex CHANGELOG.md

### id: 9b4166911af9#ae3f84ab53

- **section:** 8.3 Pre-roll, tail and pauses
- **sentence:** Hex's live stream dropped words resuming after 6 s and 13 s pauses (contested) [W13-C16].
- **cited:**
  - cid: W13-C16
    claim: Hex documents that its live stream can drop the first words spoken after a pause, and because a stream with text is never retranscribed the loss
      reaches the pasted text; in real dictation, words resuming after 6 s and 13 s pauses were lost or garbled.
    quote: the stream can drop the first words spoken after a pause, and the paste carries the loss because a stream with text is never retranscribed. In real
      dictation the words that resumed after 6 s and 13 s pauses were lost or garbled.
    tier: PRIMARY
    contested: True
    source: Hex (Rust) docs/features/dictation.md

### id: 144da68c826a#3e983713f4

- **section:** 8.3 Pre-roll, tail and pauses
- **sentence:** Its PauseCap fix feeds the stream only the first 2.5 s and last 0.3 s of each pause [W13-C17].
- **cited:**
  - cid: W13-C17
    claim: Hex's mitigation (PauseCap) feeds a dictation stream only the first 2.5 s and last 0.3 s of each pause, while the clip and its offline fallback keep
      every sample.
    quote: the engine's `PauseCap` now feeds a dictation stream only the first 2.5 s and last 0.3 s of each pause (20 ms frames the meeting pause detector calls
      not speech); the clip and its offline fallback keep every sample
    tier: PRIMARY
    contested: False
    source: Hex (Rust) docs/features/dictation.md

### id: f68e01559e0d#6473f5b85f

- **section:** 8.3 Pre-roll, tail and pauses
- **sentence:** One contributor's replays went from 18/36 to 0/36 lost words, but this was not re-measured on a real model [W13-C18].
- **cited:**
  - cid: W13-C18
    claim: A contributor's (ElliottH) Metal replays went from 18/36 to 0/36 lost words for 6-14 s gaps of silence or steady noise, and Hex notes this was not
      re-measured on a real model.
    quote: Not re-measured on a real model here; ElliottH's Metal replays went from 18/36 to 0/36 lost words for 6–14 s gaps of silence or steady noise.
    tier: PRIMARY
    contested: False
    source: Hex (Rust) docs/features/dictation.md

### id: 41b2b13f6d41#1c1009a918

- **section:** 8.3 Pre-roll, tail and pauses
- **sentence:** Silero pads chunks by 30 ms by default [W17-C20] and waits 100 ms of silence before ending a chunk [W17-C30].
- **cited:**
  - cid: W17-C20
    claim: Silero VAD's get_speech_timestamps pads each final speech chunk on both sides by speech_pad_ms, which defaults to 30 ms.
    quote: speech_pad_ms: int (default - 30 milliseconds) Final speech chunks are padded by speech_pad_ms each side
    tier: PRIMARY
    contested: False
    source: silero-vad utils_vad.py (get_speech_timestamps, VADIterator)
  - cid: W17-C30
    claim: Silero VAD waits min_silence_duration_ms (default 100 ms) at the end of each speech chunk before separating it.
    quote: min_silence_duration_ms: int (default - 100 milliseconds) In the end of each speech chunk wait for min_silence_duration_ms before separating it
    tier: PRIMARY
    contested: False
    source: silero-vad utils_vad.py (get_speech_timestamps, VADIterator)

### id: 5dc1fa0296f6#b6ceb49560

- **section:** 8.3 Pre-roll, tail and pauses
- **sentence:** One project clipped soft first words with 0.1 s padding and moved to 0.2 s (secondary) [W17-C21].
- **cited:**
  - cid: W17-C21
    claim: A scriptrs pull request reports that after long silence its VAD planning clipped soft first words when regions had only 0.1 s of padding, and it
      adopted 0.2 s padding.
    quote:
    tier: SECONDARY
    contested: False
    source: Pad VAD regions by 0.2 s to keep soft first words (scriptrs PR #27)

### id: 10344e5138e9#f44c0379c1

- **section:** 8.3 Pre-roll, tail and pauses
- **sentence:** That change moved WER by −0.11 to +0.07 points, and 0.3–0.5 s padding cost AMI accuracy (secondary, contested) [W17-C28].
- **cited:**
  - cid: W17-C28
    claim: Per the scriptrs PR as summarized by search, 0.2 s padding moved WER between -0.11 and +0.07 points per test set, and larger 0.3 s and 0.5 s padding
      cost AMI headset accuracy.
    quote:
    tier: SECONDARY
    contested: True
    source: Pad VAD regions by 0.2 s to keep soft first words (scriptrs PR #27)

### id: 8d85211b9785#988b241a32

- **section:** 8.3 Pre-roll, tail and pauses
- **sentence:** Stripping silences with VAD had no accuracy effect in AssemblyAI's ablation [W17-C27].
- **cited:**
  - cid: W17-C27
    claim: In AssemblyAI's Conformer-1 ablation, using VAD to strip silences before decoding had no effect on accuracy.
    quote: First, we show that using voice activity detector (VAD) to strip out silences prior to decoding has no effect on accuracy, which indicates that the
      model already does well in the presence of silences (i.e. does not produce hallucinations).
    tier: PRIMARY
    contested: False
    source: Conformer-1: Robust ASR via Large-Scale Semisupervised Bootstrapping

### id: 1764aefacde1#525f26b357

- **section:** 8.3 Pre-roll, tail and pauses
- **sentence:** VAD choice had minor WER influence in another study [W8-C25].
- **cited:**
  - cid: W8-C25
    claim: In Sapeha et al.'s study, VAD choice had a comparatively minor influence on WER, with curves for different VAD variants largely overlapping within
      each ASR and noise-suppression group.
    quote: VAD has a comparatively minor influence on WER, as curves for different VAD variants largely overlap within each ASR/NS group.
    tier: PRIMARY
    contested: False
    source: A Comparative Study of Noise Effects, VAD, and ASR Methods in Speech Recognition

### id: 82b4831c4536#c0edc83d3f

- **section:** 8.4 Segmentation and merging windows
- **sentence:** NeMo uses buffered inference for audio longer than 20–30 s, with 5–10 s chunks plus context [W8-C21, W8-C22].
- **cited:**
  - cid: W8-C21
    claim: NVIDIA's NeMo describes buffered inference as the primary transcription mode when the audio segment is longer than 20-30 seconds.
    quote: Buffered inference is the primary form of audio transcription when the audio segment is longer than 20-30 seconds.
    tier: PRIMARY
    contested: False
    source: NeMo speech_to_text_buffered_infer_rnnt.py (buffered RNNT/TDT inference)
  - cid: W8-C22
    claim: NeMo's buffered inference uses large chunks of 5-10 seconds plus an extra buffer for context.
    quote: Buffered inference will use large chunk sizes (5-10 seconds) + some additional buffer for context.
    tier: PRIMARY
    contested: False
    source: NeMo speech_to_text_buffered_infer_rnnt.py (buffered RNNT/TDT inference)

### id: d9559436bae5#6a965e3c1c

- **section:** 8.4 Segmentation and merging windows
- **sentence:** Its default merge is "middle" for RNN-T and "tdt" for TDT [W17-C01, W8-C23].
- **cited:**
  - cid: W17-C01
    claim: NeMo's buffered transducer inference script defaults merge_algo to 'middle' for RNNT and 'tdt' for TDT models, and raises an error if merge_algo is
      anything other than 'tdt' for a TDT model.
    quote: cfg.mergealgo = "tdt" if modelistdt else "middle" logging.info(f"mergealgo not specified. we use the default algorithm (middle for rnnt and tdt for
      tdt).") if modelistdt and cfg.mergealgo != "tdt": raise valueerror("mergealgo must be 'tdt' for tdt models")
    tier: PRIMARY
    contested: False
    source: NeMo speech_to_text_buffered_infer_rnnt.py (buffered RNNT/TDT inference, merge_algo middle|lcs|tdt)
  - cid: W8-C23
    claim: NeMo's buffered RNNT script defaults to the 'tdt' merge algorithm for TDT models and 'middle' for RNNT models.
    quote: merge algorithm for transducers choices=['middle', 'lcs', 'tdt'], choice of algorithm to apply during inference. if none, we use 'middle' for rnnt
      and 'tdt' for tdt.
    tier: PRIMARY
    contested: False
    source: NeMo speech_to_text_buffered_infer_rnnt.py (buffered RNNT/TDT inference)

### id: eb4bead766fe#072bd3c9cd

- **section:** 8.4 Segmentation and merging windows
- **sentence:** Unified is RNN-T, so "middle" is the NeMo default that applies (inferred) [L1-C26, W17-C01].
- **cited:**
  - cid: L1-C26
    claim: The installed Parakeet Unified export is an RNN-T model (EncDecRNNTBPEModel) whose joiner outputs 1025 classes (1024 tokens plus blank) with no
      duration outputs, so it is not a TDT model.
    quote: The installed Parakeet Unified export is an RNN-T model (encoder metadata model_type EncDecRNNTBPEModel) whose joiner outputs 1025 classes, the
      1024-token vocabulary plus blank, with no duration outputs, so it is not a TDT model.
    tier: PRIMARY
    contested: False
    source: L1 local probes: installed model files and shipped sherpa-onnx decoder classes (_local/probes.md)
  - cid: W17-C01
    claim: NeMo's buffered transducer inference script defaults merge_algo to 'middle' for RNNT and 'tdt' for TDT models, and raises an error if merge_algo is
      anything other than 'tdt' for a TDT model.
    quote: cfg.mergealgo = "tdt" if modelistdt else "middle" logging.info(f"mergealgo not specified. we use the default algorithm (middle for rnnt and tdt for
      tdt).") if modelistdt and cfg.mergealgo != "tdt": raise valueerror("mergealgo must be 'tdt' for tdt models")
    tier: PRIMARY
    contested: False
    source: NeMo speech_to_text_buffered_infer_rnnt.py (buffered RNNT/TDT inference, merge_algo middle|lcs|tdt)

### id: 5048b2594a3e#67129a0e6d

- **section:** 8.4 Segmentation and merging windows
- **sentence:** Middle-token merging usually makes fewer mistakes than LCS but needs future context [W17-C04].
- **cited:**
  - cid: W17-C04
    claim: NeMo's tutorial says the Middle Token algorithm performs well in general and its mistakes are often fewer than LCS Merge's, but it requires future
      context, which may increase latency by a small amount.
    quote: The `Middle Token` algorithm performs well in general, and its mistakes are often fewer than the `LCS Merge` algorithm but requires future context,
      which may increase latency by a small amount.
    tier: PRIMARY
    contested: False
    source: NeMo tutorial: Buffered Transducer evaluation with Longest Common Subsequence Merge

### id: 11d319e5c186#5c579e53bd

- **section:** 8.4 Segmentation and merging windows
- **sentence:** LCS merge has to cope with different subword splits [W17-C03].
- **cited:**
  - cid: W17-C03
    claim: Because the same text can be split into different subword sequences in two overlapping buffers, NeMo's LCS merge needs extra expansion steps to
      handle imperfect alignment.
    quote: While the idea is simple, since the same text can be represented by a different combination of sub-words, some additional expansion steps must be
      accounted for to account for imperfect alignment between two buffers.
    tier: PRIMARY
    contested: False
    source: NeMo tutorial: Buffered Transducer evaluation with Longest Common Subsequence Merge

### id: f358e73a99d0#b731345dee

- **section:** 8.4 Segmentation and merging windows
- **sentence:** It needed a leftmost-LCS fix to avoid over-large merges and deletions [W17-C23], and overall its WER is slightly above baseline (contested)
  [W17-C22].
- **cited:**
  - cid: W17-C23
    claim: NeMo had to add a leftmost-LCS search because, without it, intermediate tokens that exactly matched the next buffer were deleted, causing over-large
      merges and a high deletion rate.
    quote: 3.1 find largest score for lcs at the leftmost target axis: this fixed cases where intermediate tokens are an exact match to subsequent buffer
      getting deleted (causing a larger merge than expected and incurring a high deletion rate).
    tier: PRIMARY
    contested: False
    source: NeMo tutorial: Buffered Transducer evaluation with Longest Common Subsequence Merge
  - cid: W17-C22
    claim: NeMo's LCS-merge tutorial states that WER on a subset may go either way relative to the baseline, but over all samples LCS merge's WER is slightly
      higher than the baseline.
    quote: Depending on the data subset chosen (or randomly sampled), the WER for this algorithm may be higher or lower than the baseline. Note that if you
      select all the samples in the dataset, then the WER of this method is slightly higher than the baseline.
    tier: PRIMARY
    contested: True
    source: NeMo tutorial: Buffered Transducer evaluation with Longest Common Subsequence Merge

### id: bd799ca87c0d#b6d746cbeb

- **section:** 8.4 Segmentation and merging windows
- **sentence:** Chiu et al. align overlapping windows with an edit-distance program, prefer words further from the boundary, and double compute [W17-C05,
  W17-C06, W17-C07].
- **cited:**
  - cid: W17-C05
    claim: Chiu et al.'s overlapping inference matches hypotheses from overlapping windows with an edit-distance-style dynamic program that only allows matching
      words whose windows overlap.
    quote: the problem closely resembles the editing distance minimization that is commonly used in wer calculation, with only a minor difference in that it
      constrains to disallow words that are more than one window away from being matched. in other words, the process only matches words where their windows
      overlap. the solution can be found efficiently using a dynamic programming algorithm.
    tier: PRIMARY
    contested: False
    source: A Comparison of End-to-End Models for Long-Form Speech Recognition
  - cid: W17-C06
    claim: When overlapping segments give conflicting predictions, Chiu et al.'s overlapping inference prefers the predictions further from the utterance
      boundary.
    quote: In case there are conflicts in predictions, it prefers the predictions further from the utterance boundary.
    tier: PRIMARY
    contested: False
    source: A Comparison of End-to-End Models for Long-Form Speech Recognition
  - cid: W17-C07
    claim: Chiu et al.'s overlapping inference doubles inference computation cost.
    quote: overlapping inference increases inference computation cost to 2x.
    tier: PRIMARY
    contested: False
    source: A Comparison of End-to-End Models for Long-Form Speech Recognition

### id: 2beff928d472#beb67c9892

- **section:** 8.4 Segmentation and merging windows
- **sentence:** For RNN-T, word position is taken as the emission time step [W17-C15]. 50% overlap is best ignoring compute; less overlap is faster [W17-C08].
- **cited:**
  - cid: W17-C15
    claim: For RNN-T, Chiu et al. take a word's position for boundary tie-breaking to be the time step at which the model emits the word.
    quote: For the RNN-T model we define sjis^{i}_{j} as the time step that the model decides to emit the word
    tier: PRIMARY
    contested: False
    source: A Comparison of End-to-End Models for Long-Form Speech Recognition
  - cid: W17-C08
    claim: VADOI reports that, ignoring compute, 50% overlap gives the best long-form performance, while lower overlap percentages decode faster.
    quote: Setting aside computational cost, the setup with 50% overlapping during inference can achieve the best performance. However, a lower overlapping
      percentage has an advantage of fast inference speed.
    tier: PRIMARY
    contested: False
    source: VADOI: Voice-Activity-Detection Overlapping Inference For End-to-end Long-form Speech Recognition

### id: f2cf5b1be1db#91bfdc41c8

- **section:** 8.4 Segmentation and merging windows
- **sentence:** RNN-T models do poorly near utterance edges [W17-C10].
- **cited:**
  - cid: W17-C10
    claim: AssemblyAI observed that their RNN-T models perform poorly near the beginning and end of utterances, and handled it by decoding overlapping segments
      and joining partial transcripts by matching strings near their ends.
    quote: From our observations, RNN-T models perform poorly near the beginning and end of the utterances. Overlapping inference resolves this issue by
      decoding overlapping audio segments and joining the overlapping partial transcripts by matching strings near the ends.
    tier: PRIMARY
    contested: False
    source: Conformer-1: Robust ASR via Large-Scale Semisupervised Bootstrapping

### id: f8d3850fae59#35f1bfec47

- **section:** 8.4 Segmentation and merging windows
- **sentence:** Fixed cuts can split a word unrecoverably [W17-C11].
- **cited:**
  - cid: W17-C11
    claim: Chiu et al. note that with fixed-length segmentation a segment boundary may cut through the middle of a word, making it impossible to recover the
      original word from either segment.
    quote: break a long utterance into fixed length segments, and then transcribe each segment independently. this however will result in deteriorated
      performance especially at the segment boundaries, for two reasons. first, a segment boundary may cut through the middle of a word, making it impossible to
      recover the original word from either of the segments
    tier: PRIMARY
    contested: False
    source: A Comparison of End-to-End Models for Long-Form Speech Recognition

### id: 6365241ba211#2bf74f49dc

- **section:** 8.4 Segmentation and merging windows
- **sentence:** Cutting at minimum voice activity [W17-C12] or at silences over 100 ms [W17-C13] avoids that.
- **cited:**
  - cid: W17-C12
    claim: WhisperX caps segment length by cutting long speech segments at the point of minimum voice-activation score (min-cut).
    quote: specifically, we limit the length of active speech segments to be no longer than the maximum input duration of the asr model. this is achieved by
      cutting longer speech segments at the point of minimum voice activation score (min-cut).
    tier: PRIMARY
    contested: False
    source: WhisperX: Time-Accurate Speech Transcription of Long-Form Audio (v2 HTML)
  - cid: W17-C13
    claim: Silero VAD splits chunks longer than max_speech_duration_s at a silence of more than 100 ms when one exists, and otherwise cuts aggressively just
      before the maximum duration.
    quote: Chunks longer than max_speech_duration_s will be split at the timestamp of the last silence that lasts more than 100ms (if any), to prevent
      aggressive cutting. Otherwise, they will be split aggressively just before max_speech_duration_s.
    tier: PRIMARY
    contested: False
    source: silero-vad utils_vad.py (get_speech_timestamps, VADIterator)

### id: fa7a4701b96d#a9cfbc8d7a

- **section:** 8.4 Segmentation and merging windows
- **sentence:** Batched sliding windows without VAD significantly degraded Whisper's WER (contested) [W17-C24].
- **cited:**
  - cid: W17-C24
    claim: WhisperX found that batched sliding-window inference without VAD significantly degrades Whisper's WER through boundary effects, even with Hugging
      Face's heuristic overlapped chunking.
    quote: Batch inference without VAD, using a sliding window, significantly degrades WER due to boundary effects, even with heuristic overlapped chunking as
      in huggingface
    tier: PRIMARY
    contested: True
    source: WhisperX: Time-Accurate Speech Transcription of Long-Form Audio (v2 HTML)

### id: b52d3d0b928e#9722d7266c

- **section:** 8.4 Segmentation and merging windows
- **sentence:** Resetting decoder state and re-priming it with recent tokens reduced boundary errors in one chunked model [W17-C14, W17-C26].
- **cited:**
  - cid: W17-C14
    claim: In Aligner-Encoder chunked decoding, resetting the prediction-network state at a chunk boundary and then priming it by re-processing the last several
      tokens reduced boundary errors without raising later deletions.
    quote: The best performance, however, came from a middle approach: at the chunk boundary we reset the prediction network state but then “prime” it by
      re-processing the last several tokens through it. We found state-priming to reduce the number of errors at the boundary without raising later deletions.
    tier: PRIMARY
    contested: False
    source: Aligner-Encoders: Self-Attention Transformers Can Be Self-Transducers
  - cid: W17-C26
    claim: In Aligner-Encoder chunked decoding, chunk sizes close to the training length led to more deletions near chunk ends, and resetting the
      prediction-network state worked better.
    quote: When we experimented with chunk sizes close to the training length, however, it led to increased deletions near the chunk ends. It was actually
      better to reset the prediction network state.
    tier: PRIMARY
    contested: False
    source: Aligner-Encoders: Self-Attention Transformers Can Be Self-Transducers

### id: 167c774d7ed9#bba92b3430

- **section:** 8.4 Segmentation and merging windows
- **sentence:** sherpa-onnx offline results can carry per-token timestamps and durations, but they may be NULL [W17-C16, W17-C17, L1-C20].
- **cited:**
  - cid: W17-C16
    claim: sherpa-onnx's offline recognizer result can carry per-token timestamps in seconds, parallel to the token array, but the field may be NULL when the
      model provides none.
    quote: optional token timestamps in seconds. this field may be null when the model does not provide token timestamps. when non-null, it contains count
      entries and is parallel to tokensarr.
    tier: PRIMARY
    contested: False
    source: sherpa-onnx C API: SherpaOnnxOfflineRecognizerResult Struct Reference
  - cid: W17-C17
    claim: sherpa-onnx's offline result also has an optional per-token durations array in seconds, parallel to the token array.
    quote: Optional token durations in seconds, parallel to `tokens_arr`.
    tier: PRIMARY
    contested: False
    source: sherpa-onnx C API: SherpaOnnxOfflineRecognizerResult Struct Reference
  - cid: L1-C20
    claim: sherpa-onnx 1.13.8's Go offline result carries per-token log-probabilities alongside tokens, timestamps and durations.
    quote: Text string Tokens []string Timestamps []float32 Durations []float32 YsLogProbs []float32
    tier: PRIMARY
    contested: False
    source: sherpa-onnx Go bindings v1.13.8 (sherpa_onnx.go, Linux module)

### id: ffe7ee8d28d4#5541558c99

- **section:** 8.4 Segmentation and merging windows
- **sentence:** Qwen3-ASR via sherpa-onnx returns none [L1-C10].
- **cited:**
  - cid: L1-C10
    claim: Qwen3-ASR through sherpa-onnx returns no token times, which dictatr's incremental transcript and speaker labels need.
    quote: through sherpa-onnx it decodes 0.43-0.87 s per second of audio, against 0.06-0.08 for either parakeet, and returns no token times, which the
      incremental transcript and speaker labels need.
    tier: PRIMARY
    contested: False
    source: dictatr experiments/README.md at f813a3c

### id: bd5720b91277#1a530370e0

- **section:** 8.4 Segmentation and merging windows
- **sentence:** TDT models may give inaccurate word timestamps (contested) [W17-C18].
- **cited:**
  - cid: W17-C18
    claim: NVIDIA authors state that the token-and-duration transducer, while efficient to decode, may delay duration emission, making word-level start and end
      timestamps inaccurate.
    quote: proposes a time-token transducer to jointly model label and token duration prediction. While the model is efficient in decoding, it may delay the
      duration emission which leads to inaccurate word-level start and end timestamps.
    tier: PRIMARY
    contested: True
    source: Word Level Timestamp Generation for Automatic Speech Recognition and Translation

### id: 49bb56aeaf80#e381f6076c

- **section:** 8.5 What this means for dictatr
- **sentence:** | Action | Cost / risk | Evaluation | Claims |
- | A/B the PipeWire WebRTC noise suppression and AGC chain against raw capture; default to raw if it does not win (our recommendation) | Free; risk of worse
  WER in real noise | Record the same dictations through both paths at once; score with asrlab + wer_normalized.py | W8-C05, W8-C06, W8-C07, W8-C08, W8-C11 |
- **cited:**
  - cid: W8-C05
    claim: Chondhekar et al. found unenhanced noisy audio had lower semWER than enhanced audio in all 40 tested model-by-condition configurations, with absolute
      semWER increases from 1.1% to 46.6%.
    quote: original noisy audio achieves lower semwer than enhanced audio in all 40 tested configurations (4 models ×times 10 conditions), with degradations
      ranging from 1.1% to 46.6% absolute semwer increase.
    tier: PRIMARY
    contested: True
    source: When De-noising Hurts: A Systematic Study of Speech Enhancement Effects on Modern Medical ASR Systems
  - cid: W8-C06
    claim: In 'When De-noising Hurts', Gaussian noise at amplitude 0.017 produced the most dramatic degradation: Parakeet's semWER rose from 15.58% to 27.48%
      and Whisper's from 16.19% to 51.11%.
    quote: Gaussian Noise: This condition produces the most dramatic degradation. At amplitude 0.017, Whisper’s semWER increases from 16.19% to 51.11%, while
      Gemini shows an even more severe degradation from 11.2% to 57.77%. Parakeet also experiences a significant rise from 15.58% to 27.48%.
    tier: PRIMARY
    contested: False
    source: When De-noising Hurts: A Systematic Study of Speech Enhancement Effects on Modern Medical ASR Systems
  - cid: W8-C07
    claim: In 'When De-noising Hurts', transient short-noise bursts at 10 dB SNR took Parakeet's semWER from 10.05% to 13.29% (Whisper 8.0% to 17.68%), and the
      paper says enhancement provides no benefit at any SNR level for short noise.
    quote: Short Noise: Transient noise bursts show similar patterns. At SNR 10dB, Whisper’s semWER increases from 8.0% to 17.68%. Parakeet: 10.05% to 13.29%.
      Gemini: 6.42% to 9.52%. Parrotlet-a: 3.49% to 6.88%. Enhancement provides no benefit at any SNR level for short noise.
    tier: PRIMARY
    contested: False
    source: When De-noising Hurts: A Systematic Study of Speech Enhancement Effects on Modern Medical ASR Systems
  - cid: W8-C08
    claim: Chondhekar et al. note that their deployments, mostly on non-mobile single-microphone devices, capture audio through an OS-managed pipeline that
      often applies noise suppression or echo cancellation by default.
    quote: with the majority being done on non-mobile devices having typically a single microphone. the audio is captured through an operating system (os)
      managed audio pipeline, which often applies signal processing such as noise suppression or echo cancellation by default.
    tier: PRIMARY
    contested: False
    source: When De-noising Hurts: A Systematic Study of Speech Enhancement Effects on Modern Medical ASR Systems
  - cid: W8-C11
    claim: In Sapeha et al.'s pipeline study, denoising tended to help wav2vec2 under noise but was neutral to slightly adverse for faster-whisper, and VAD
      effects were negligible on GTA but detectable on AMI.
    quote: denoising tended to benefit wav2vec2 under noisy conditions while being neutral to slightly adverse for faster-whisper, and VAD effects were
      dataset-dependent (negligible on GTA, but statistically detectable on AMI).
    tier: PRIMARY
    contested: False
    source: A Comparative Study of Noise Effects, VAD, and ASR Methods in Speech Recognition

### id: 4ebd1f7d10ac#ce20a1c12a

- **section:** 8.5 What this means for dictatr
- **sentence:** | Action | Cost / risk | Evaluation | Claims |
- | Do not add a neural denoiser; if one is tried, mix back raw signal (our recommendation) | Adds CPU and memory; artifact risk | Sweep the mix ratio in asrlab
  on noisy clips | W8-C02, W8-C04, W8-C12 |
- **cited:**
  - cid: W8-C02
    claim: Iwamoto et al. experimentally identify the artifact component of speech-enhancement error as the main cause of ASR performance degradation, and find
      that mitigating the artifact can greatly improve ASR performance.
    quote: we experimentally identify the artifact component as the main cause of performance degradation, and we find that mitigating the artifact can greatly
      improve asr performance.
    tier: PRIMARY
    contested: False
    source: How bad are artifacts?: Analyzing the impact of speech enhancement errors on ASR
  - cid: W8-C04
    claim: The OA method gave about 20% relative WER improvement on the CHiME-3 real-recording test set for scaling ω_obs in the range [0.3, 0.8].
    quote: the oa method was not overly sensitive to the value of ωobsomega{text{obs}}, since it could provide about 20 % relative wer improvement for scaling
      ωobsomega{text{obs}} in the range of [0.3, 0.8] on the popular chime-3 real-recording test set.
    tier: PRIMARY
    contested: False
    source: How bad are artifacts?: Analyzing the impact of speech enhancement errors on ASR
  - cid: W8-C12
    claim: Sapeha et al. conclude that for faster-whisper DeepFilterNet and VAD do not yield consistent WER gains and may increase runtime, so unnecessary
      preprocessing should be avoided.
    quote: As a practical guideline, the best accuracy-first configuration is obtained by selecting faster-whisper and avoiding unnecessary preprocessing
      stages: DeepFilterNet and VAD do not yield consistent WER gains for faster-whisper and may increase runtime.
    tier: PRIMARY
    contested: False
    source: A Comparative Study of Noise Effects, VAD, and ASR Methods in Speech Recognition

### id: 3a8ac97effb5#4b15e5ed9f

- **section:** 8.5 What this means for dictatr
- **sentence:** | Action | Cost / risk | Evaluation | Claims |
- | Log peak level and clipped-sample fraction per dictation; warn on clipping; test peak normalisation for quiet input (our recommendation) | Negligible |
  evaldaemon per-dictation fields vs WER | W8-C17, W8-C18, W8-C19 |
- **cited:**
  - cid: W8-C17
    claim: Maymon et al. ('Restoration of clipped signals with application to speech recognition') show that their restoration methods can achieve over 4%
      relative WER reduction on utterances with more than 0.5% clipped samples.
    quote: the effects of these methods on the accuracy of speech recognition are studied, and it is shown that over 4% relative word error rate reduction can
      be achieved on speech utterances with more than 0.5% clipped samples.
    tier: PRIMARY
    contested: False
    source: Restoration of Clipped Signals with Application to Speech Recognition
  - cid: W8-C18
    claim: Clipping cannot be perfectly restored, so avoiding it at capture is preferable to repairing it.
    quote: Clipping distorts the signal in a way that cannot be perfectly restored. ... It is therefore preferable to avoid clipping in the first place.
    tier: PRIMARY
    contested: False
    source: Restoration of Clipped Signals with Application to Speech Recognition
  - cid: W8-C19
    claim: A forum user working on far-field ASR reports that quiet audio (about ±0.05 amplitude) gave subpar ASR and that peak normalisation before the model's
      processor seems to fix it.
    quote: i am currently working on far-field asr, and when the audio is quiet (+-0.05 amplitude), i find the asr performance subpar. does the model not
      perform loudness/peak normalisation in the processor? doing the peak normalisation before the processor seems to fix the asr issue, and i get numbers that
      i'd expect from the dataset.
    tier: PRIMARY
    contested: False
    source: ibm-granite/granite-speech-4.1-2b discussion #9: Is peak/loudness normalisation needed for quiet audio segments?

### id: db3ef8084875#ddc9ef8115

- **section:** 8.5 What this means for dictatr
- **sentence:** | Action | Cost / risk | Evaluation | Claims |
- | 450–500 ms warm pre-roll ring buffer (our recommendation) | A few hundred ms of buffer; mic stays open | Replay with speech onset −300 to +100 ms; check
  first-word recall | W13-C10, W13-C19, W13-C21 |
- **cited:**
  - cid: W13-C10
    claim: In Hex's replay harness, a warm 450 ms pre-roll kept the initial word even when speech began 300 ms before the key press, whereas cold capture with 0
      ms pre-roll lost initial syllables when speech preceded microphone readiness by 150-300 ms.
    quote: Warm 450 ms pre-roll kept the initial word even when speech began `-300 ms` before press, whereas cold 0 ms pre-roll lost initial syllables when
      speech preceded readiness by `150–300 ms`.
    tier: PRIMARY
    contested: False
    source: Hex (Rust) docs/features/dictation.md
  - cid: W13-C19
    claim: TypeWhisper's opt-in microphone pre-roll keeps the selected non-Bluetooth input running with the last 500 ms of audio in a bounded in-memory ring
      buffer and prepends it to the recording when dictation starts.
    quote: adds an opt-in "microphone pre-roll" setting (off by default). while it is on, the selected non-bluetooth input keeps running and the last 500 ms of
      audio sit in a bounded in-memory ring buffer. when a dictation starts, that buffer is put in front of the recording, so words spoken right at or slightly
      before the hotkey press are no longer cut off.
    tier: PRIMARY
    contested: False
    source: Add opt-in microphone pre-roll so the first words after the hotkey are not lost #1497
  - cid: W13-C21
    claim: In TypeWhisper's measurement, mean word overlap with the test phrase was 67-92% without pre-roll for speech onsets up to +100 ms and 100% with
      pre-roll at every offset, with about 434-447 ms of pre-roll handed off per dictation.
    quote: Mean word overlap with the phrase was 67–92 % before for onsets up to +100 ms and 100 % after for every offset. The log shows about 434–447 ms of
      pre-roll handed off per dictation.
    tier: PRIMARY
    contested: False
    source: Add opt-in microphone pre-roll so the first words after the hotkey are not lost #1497

### id: 1c4a4db30e7f#d443ac2819

- **section:** 8.5 What this means for dictatr
- **sentence:** | Action | Cost / risk | Evaluation | Claims |
- | 200 ms release tail plus silence padding at stream end (our recommendation) | Up to 200 ms on release; may exceed the 100 ms p90 budget | Hex-style sweep of
  release offset; check last-word recall and p90 latency | W13-C11, W13-C12, W13-C13 |
- **cited:**
  - cid: W13-C11
    claim: Before Hex added a release tail, its replay of 102 clips with Unified English kept the final word on 10/10 real clips when the release came at 0 to
      +200 ms, but only 9/10 at -50 ms, 7/10 at -100 ms, 4/10 at -150 ms and 2/10 at -200 ms.
    quote: On 2026-10-15, before the tail, across 102 clips (70 real voice recordings, 20 macOS `say` clips, and 12 ElevenLabs `eleven_v4` clips) with Unified
      English, clips matched the release to the sample; releasing at `0 ms`..`+200 ms` kept the final word on 10/10 real clips (`-50 ms`: 9/10; `-100 ms`: 7/10;
      `-150 ms`: 4/10; `-200 ms`: 2/10).
    tier: PRIMARY
    contested: False
    source: Hex (Rust) docs/features/dictation.md
  - cid: W13-C12
    claim: Hex's macOS coordinator blocks on its 200 ms post-release tail, so transcription and submission follow the key release by up to 200 ms (300 ms if the
      stream stalls).
    quote: The macOS coordinator blocks on the tail, so HUD Transcribing and submission follow the release by up to 200 ms (300 ms on a stalled stream).
    tier: PRIMARY
    contested: False
    source: Hex (Rust) docs/features/dictation.md
  - cid: W13-C13
    claim: When finishing a Unified English stream on macOS, Hex feeds 400 ms of silence, the same padding the whole-clip path receives.
    quote: collect the 200 ms tail - finish with the complete clip - feed any unfed remainder - macos unified english: feed 400 ms of silence, as the whole clip
      gets - finalize
    tier: PRIMARY
    contested: False
    source: Hex (Rust) docs/features/dictation.md

### id: 0a6fb833a01a#65e8f6e91f

- **section:** 8.5 What this means for dictatr
- **sentence:** | Action | Cost / risk | Evaluation | Claims |
- | Cap long pauses fed to the live stream (our recommendation) | Low | Replay 6–14 s pauses; count lost words | W13-C16, W13-C17, W13-C18 |
- **cited:**
  - cid: W13-C16
    claim: Hex documents that its live stream can drop the first words spoken after a pause, and because a stream with text is never retranscribed the loss
      reaches the pasted text; in real dictation, words resuming after 6 s and 13 s pauses were lost or garbled.
    quote: the stream can drop the first words spoken after a pause, and the paste carries the loss because a stream with text is never retranscribed. In real
      dictation the words that resumed after 6 s and 13 s pauses were lost or garbled.
    tier: PRIMARY
    contested: True
    source: Hex (Rust) docs/features/dictation.md
  - cid: W13-C17
    claim: Hex's mitigation (PauseCap) feeds a dictation stream only the first 2.5 s and last 0.3 s of each pause, while the clip and its offline fallback keep
      every sample.
    quote: the engine's `PauseCap` now feeds a dictation stream only the first 2.5 s and last 0.3 s of each pause (20 ms frames the meeting pause detector calls
      not speech); the clip and its offline fallback keep every sample
    tier: PRIMARY
    contested: False
    source: Hex (Rust) docs/features/dictation.md
  - cid: W13-C18
    claim: A contributor's (ElliottH) Metal replays went from 18/36 to 0/36 lost words for 6-14 s gaps of silence or steady noise, and Hex notes this was not
      re-measured on a real model.
    quote: Not re-measured on a real model here; ElliottH's Metal replays went from 18/36 to 0/36 lost words for 6–14 s gaps of silence or steady noise.
    tier: PRIMARY
    contested: False
    source: Hex (Rust) docs/features/dictation.md

### id: d0a7ca12b177#6460b56d20

- **section:** 8.5 What this means for dictatr
- **sentence:** | Action | Cost / risk | Evaluation | Claims |
- | For long dictations, cut at silence and merge by token time, preferring words away from boundaries (our recommendation) | Overlap up to doubles compute |
  asrlab on long clips; count boundary insertions and deletions | W17-C05, W17-C06, W17-C07, W17-C13, W17-C16 |
- **cited:**
  - cid: W17-C05
    claim: Chiu et al.'s overlapping inference matches hypotheses from overlapping windows with an edit-distance-style dynamic program that only allows matching
      words whose windows overlap.
    quote: the problem closely resembles the editing distance minimization that is commonly used in wer calculation, with only a minor difference in that it
      constrains to disallow words that are more than one window away from being matched. in other words, the process only matches words where their windows
      overlap. the solution can be found efficiently using a dynamic programming algorithm.
    tier: PRIMARY
    contested: False
    source: A Comparison of End-to-End Models for Long-Form Speech Recognition
  - cid: W17-C06
    claim: When overlapping segments give conflicting predictions, Chiu et al.'s overlapping inference prefers the predictions further from the utterance
      boundary.
    quote: In case there are conflicts in predictions, it prefers the predictions further from the utterance boundary.
    tier: PRIMARY
    contested: False
    source: A Comparison of End-to-End Models for Long-Form Speech Recognition
  - cid: W17-C07
    claim: Chiu et al.'s overlapping inference doubles inference computation cost.
    quote: overlapping inference increases inference computation cost to 2x.
    tier: PRIMARY
    contested: False
    source: A Comparison of End-to-End Models for Long-Form Speech Recognition
  - cid: W17-C13
    claim: Silero VAD splits chunks longer than max_speech_duration_s at a silence of more than 100 ms when one exists, and otherwise cuts aggressively just
      before the maximum duration.
    quote: Chunks longer than max_speech_duration_s will be split at the timestamp of the last silence that lasts more than 100ms (if any), to prevent
      aggressive cutting. Otherwise, they will be split aggressively just before max_speech_duration_s.
    tier: PRIMARY
    contested: False
    source: silero-vad utils_vad.py (get_speech_timestamps, VADIterator)
  - cid: W17-C16
    claim: sherpa-onnx's offline recognizer result can carry per-token timestamps in seconds, parallel to the token array, but the field may be NULL when the
      model provides none.
    quote: optional token timestamps in seconds. this field may be null when the model does not provide token timestamps. when non-null, it contains count
      entries and is parallel to tokensarr.
    tier: PRIMARY
    contested: False
    source: sherpa-onnx C API: SherpaOnnxOfflineRecognizerResult Struct Reference

### id: 4b6597e45809#534659f017

- **section:** 8.5 What this means for dictatr
- **sentence:** | Action | Cost / risk | Evaluation | Claims |
- | Flag Bluetooth input; warn about VAD use on it (our recommendation) | Low | Device field in evaldaemon logs | W13-C01, W13-C06, W8-C26 |
- **cited:**
  - cid: W13-C01
    claim: Handy's README warns that a Bluetooth headset microphone on macOS may reduce playback quality or volume while recording because Bluetooth switches to
      bidirectional audio, and advises selecting the built-in or an external microphone instead.
    quote: Using a Bluetooth headset microphone on macOS may temporarily reduce playback quality or volume while recording because Bluetooth switches to
      bidirectional audio. Keep your headphones as the output device and select your Mac's built-in or an external microphone in Handy to avoid this.
    tier: PRIMARY
    contested: False
    source: cjpais/Handy README
  - cid: W13-C06
    claim: The guide author found that Silero VAD in Handy discarded most speech from a DJI Mic 3 Bluetooth input, and disabling VAD restored full sentences.
    quote: Silero VAD discarded most speech from my DJI Mic 3 Bluetooth input; disabling it restored full sentences.
    tier: PRIMARY
    contested: False
    source: Global Dictation with Speech-to-Text
  - cid: W8-C26
    claim: In Tran et al.'s study, variation across ASR engines was substantially larger than variation introduced by recording devices, though device choice
      had a statistically detectable effect on WER.
    quote: Variation across ASR engines was substantially larger than variation introduced by recording devices, although device choice had a statistically
      detectable effect across WER, clinical concept recall, and sentence-level semantic similarity.
    tier: PRIMARY
    contested: False
    source: Does Recording Hardware Matter for Clinical Speech Recognition? Evaluating ASR Performance Across Consumer Devices

### id: 49cb272f4e84#e700790f49

- **section:** 9.1 What dictatr runs today
- **sentence:** dictatr ships Parakeet Unified as four files: int8 encoder, decoder and joiner, plus tokens.txt [L1-C18].
- **cited:**
  - cid: L1-C18
    claim: The installed Parakeet Unified model directory contains exactly decoder.int8.onnx, encoder.int8.onnx, joiner.int8.onnx and tokens.txt.
    quote: The installed Parakeet Unified model directory contains exactly these files: decoder.int8.onnx encoder.int8.onnx joiner.int8.onnx tokens.txt
    tier: PRIMARY
    contested: False
    source: L1 local probes: installed model files and shipped sherpa-onnx decoder classes (_local/probes.md)

### id: 991c67e9a65d#f259c6b047

- **section:** 9.1 What dictatr runs today
- **sentence:** The export is an RNN-T model with 1025 joiner outputs and no duration outputs, so it is not TDT [L1-C26].
- **cited:**
  - cid: L1-C26
    claim: The installed Parakeet Unified export is an RNN-T model (EncDecRNNTBPEModel) whose joiner outputs 1025 classes (1024 tokens plus blank) with no
      duration outputs, so it is not a TDT model.
    quote: The installed Parakeet Unified export is an RNN-T model (encoder metadata model_type EncDecRNNTBPEModel) whose joiner outputs 1025 classes, the
      1024-token vocabulary plus blank, with no duration outputs, so it is not a TDT model.
    tier: PRIMARY
    contested: False
    source: L1 local probes: installed model files and shipped sherpa-onnx decoder classes (_local/probes.md)

### id: 5d6eccbaf1a0#7453a3399b

- **section:** 9.1 What dictatr runs today
- **sentence:** NVIDIA describes it as a 24-layer FastConformer encoder with an RNNT decoder [W9-C23].
- **cited:**
  - cid: W9-C23
    claim: The Parakeet-unified-en-0.6b model card describes a 24-layer FastConformer encoder with an RNNT decoder.
    quote: The model is based on the FastConformer encoder architecture [2] with 24 encoder layers and an RNNT (Recurrent Neural Network Transducer) decoder.
    tier: PRIMARY
    contested: False
    source: nvidia/parakeet-unified-en-0.6b model card

### id: 00feca830550#18b8179145

- **section:** 9.1 What dictatr runs today
- **sentence:** The offline recognizer decodes greedily [L1-C11].
- **cited:**
  - cid: L1-C11
    claim: dictatr's offline English Parakeet transducer recognizer decodes greedily.
    quote: offline is the english parakeet transducer recognizer. it is safe for // concurrent use; decodes are serialized. // // it decodes greedily.
    tier: PRIMARY
    contested: False
    source: dictatr internal/speech/engines.go at f813a3c

