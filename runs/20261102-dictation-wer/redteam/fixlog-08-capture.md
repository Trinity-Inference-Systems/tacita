# Fix log: 08-capture

## Fixlist
- 5048b2594a3e#67129a0e6d (middle vs LCS) → changed "usually" to "often" and restored "may add a small amount of latency" [W17-C04].
- f2cf5b1be1db#91bfdc41c8 (RNN-T edges) → scoped to "AssemblyAI observed that its own RNN-T models…" [W17-C10].
- 6365241ba211#2bf74f49dc (min-cut/silence "avoids that") → split into two descriptive sentences, added Silero's fallback to an aggressive cut, and reduced the conclusion to "should reduce … neither source measures this (inferred)".
- 1c4a4db30e7f#d443ac2819 (tail row, 100 ms budget) → stated before the table that the bar comes from the brief; rewrote the row to a tail of ≤ ~100 ms or one kept only while speech is still active, and said that a 200 ms blocking tail breaks the bar.

## RT3 findings (§8)
- 1 → partly fixed. dictatr's PipeWire WebRTC chain is now grounded in L1-C33/L1-C34 (orchestrator correction), so the finding's "not established" wording is rejected for Linux. macOS/Windows are marked [NFD]. W8-C08 is scoped to the authors' deployments. Added the note that the evidence covers other enhancers, not WebRTC [NFD]. Row 1 is reworded to a per-OS check.
- 2 → fixed: ≤ ~100 ms tail or speech-gated tail; the "X ms rescues only X ms early" point is marked (inferred); finalize-padding cost is now in the cost and evaluation columns; full W13-C11 offsets added in §8.3. Cross-section wording in §1/§11/§12 belongs to other fixers.
- 5 → fixed: §8.2 now opens with dictatr's existing window levelling [L1-C09, plain WER, wer_normalized.py]; the row now logs before/after levelling and checks limiting vs clipping; W8-C19 is described as a forum thread on a different model (granite-speech). W11-C27 is not in this pack, so it was not added.
- 6 → fixed: described as a medical-ASR study scored with semWER and including a model called Parakeet, not established as Unified. "TDT" was not stated because the pack claims don't say it. (contested) kept.
- 7 → fixed: §8.4 now opens with dictatr's existing overlapping windows and its 2.89 s/audio-s re-decode rate [L1-C07, L1-C35]; the row now compares against the current merge with the 100 ms p90 check; the [NFD] bullet is replaced with an evaldaemon measurement.
- 13 → fixed: the Bluetooth warning is now about playback only; the VAD case is flagged as a single anecdote; the row is now "log device, compare WER by device class".
- 15 → fixed: the row now tunes the existing 0.4 s pre-roll [L1-C45]; cost adds non-Bluetooth only, privacy, and macOS-only evidence.
- 16 → fixed: the row is conditional on dictatr using a non-retranscribed stream, with contested/unverified caveats, and the evaluation confirms the failure first.
- 20 → fixed (same as fixlist items 1–3).
- 21c → fixed: W8-C05 is marked (contested) in row 1; W8-C14 (contested) marked in row 2.
- 24 → fixed: cited W8-C14 alongside W8-C04, with the CHiME-3/older back-end caveat.
- 3, 4, 8–12, 14, 17–19, 21a/b, 22, 23, 25 → not applicable (§9 or other sections).

## Orchestrator corrections applied
- L1-C33/C34 (PipeWire, voiceio_source), L1-C35 (2.89 s), L1-C45 (0.4 s pre-roll), L1-C43 (paired bootstrap exists), L1-C44 (FLEURS read dictations); the WER figure is labelled plain/wer_normalized.py.

## Round 2
- 8.1 "None of the enhancement evidence… other enhancers" → replaced with "No claim in this pack measures WebRTC processing on ASR [NFD]".
- 8.3 "Start-of-dictation loss is measured." → deleted; pre-roll code sentence kept with L1-C45.
- 8.3 "All of this pre-roll evidence comes from macOS products" → replaced with "None of this pre-roll evidence was measured in dictatr's own capture path [NFD]".
- 8.4 "dictatr already decodes overlapping windows [L1-C07]" → re-decoding of unfinished part with prior seconds [L1-C51]; decoded/audio=2.89 logged [L1-C35]; "already stitches" marked (inferred).
- 8.5 denoiser row → dropped "older back-end" (now "CHiME-3 real recordings"); Whisper weak-correction marked (contested).
- 8.5 pre-roll row → removed "privacy and indicator implications" and "macOS evidence only"; "mic stays open" marked (inferred); non-Bluetooth attributed to TypeWhisper; dropped W13-C01.
- 8.6 24 dictations → count cited to L1-C01, FLEURS to L1-C44, user-speech conclusion marked (inferred).
