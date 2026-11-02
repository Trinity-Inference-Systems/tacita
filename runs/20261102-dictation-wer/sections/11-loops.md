## 11. What dictation products do, learning from corrections, and measuring changes

### 11.1 Custom words and replacements

A Handy setup guide (blog) says Handy's fuzzy Custom Words match similar spellings and sounds, so similar ordinary words can become names [W13-C04] (contested). A contributor reports they never reliably fixed names the model kept mishearing, and a lower threshold that caught one term broke other words [W13-C02] (contested). In the guide author's checks (blog), setting the Word Correction Threshold to 0.06 instead of 0.18 stopped unwanted substitutions in ordinary sentences while preserving useful corrections, but the conservative setting also left more mistakes unchanged [W13-C05].

The proposed fix is exact, case-insensitive, whole-word replacements, run after fuzzy matching and before filler filtering [W13-C03]. Wispr Flow's replacements are also literal; the longer phrase wins on overlap [W13-C27, W16-C04].

Rule order causes bugs in other products. TypeWhisper applied corrections alphabetically, so a shorter prefix entry blocked a longer one [W13-C25]. It also ran corrections after LLM post-processing, which rewrote misrecognitions beyond exact match [W13-C22]. One user reports this missed 3 of about 40 dictations that should have been corrected (single report) [W13-C23]. The LLM also pushed real names toward common words [W13-C24].

dictatr already avoids both bugs. Its cleanup applies custom words before filler removal and before the optional LLM polish [L1-C27], in longest-key-first order [L1-C28, L1-C29], as whole-word, case-insensitive replacements [L1-C12]. Filler removal is on by default [L1-C30], and the polish prompt already carries the user's preferred spellings [L1-C14].

### 11.2 Context, warm-up, pre-roll and finalize latency

Wispr Flow uses names visible on screen, such as email recipients, to recognize proper nouns [W13-C28]. It skips context when reading it cannot finish quickly [W13-C29]. It also skips formatting for command mode and AI apps, and returns the raw transcript if formatting fails [W13-C30]. Superwhisper uses app, selected-text and clipboard context [W13-C34] (secondary). Dragon can adapt to the user's Sent email [W13-C31].

| Product | Mechanism | Reported result | cids |
|---|---|---|---|
| Hex | Primed AVAudioRecorder | ~500 ms less latency on successive recordings | W13-C08 |
| Hex | 1 s silent probe on model load | Prewarms stream graph | W13-C14 |
| Hex replay | 450 ms warm pre-roll vs 0 ms cold | Pre-roll kept the first word with speech 300 ms before key press; cold capture lost syllables at 150–300 ms | W13-C10 |
| TypeWhisper | 500 ms ring buffer, non-Bluetooth only | ~130 ms to first buffer without it; word overlap 67–92% without vs 100% with (single report) | W13-C19, W13-C20, W13-C21 |
| Hex | Pads Parakeet clips < 1.5 s | Needed by FluidAudio runtime | W13-C09 |
| dictatr | Keeps 0.4 s of pre-trigger audio on key/click starts | Already shipped; edge loss not measured [NFD] | L1-C45 |

Before Hex added a release tail, the final word survived 10/10 real clips at 0 to +200 ms release, 9/10 at −50 ms, 7/10 at −100 ms, 4/10 at −150 ms and 2/10 at −200 ms (Unified English) [W13-C11]. Hex's macOS coordinator now blocks on a 200 ms tail (300 ms if stalled), so submission follows release by up to that long [W13-C12], and for macOS Unified English it feeds 400 ms of silence at finalize [W13-C13]. In a 1x FLEURS replay, Hex's stream finished 34–40 ms after the tail (163 ms cold); whole-clip transcription of 10.6–54.6 s clips took 168–889 ms [W13-C15]. These are Hex's engine and hardware. In dictatr's GPU benchmark on a Ryzen 7 8845H with a Radeon 780M (Mesa RADV Vulkan) [L1-C52], Hex's buffered stream scored 7.16% WER against 4.18% for dictatr's levelled windowing (transcribe.cpp running a GGUF Q8_0 export of Parakeet Unified on Vulkan [L1-C39, L1-C54]), with 73 deletions against 14 [L1-C40], and held 1.4 cores for the whole dictation [L1-C41].

Failure reports:
- Hex's stream can drop words after 6–13 s pauses, and the loss reaches the pasted text [W13-C16] (contested). Feeding only the first 2.5 s and last 0.3 s of each pause [W13-C17] cut lost words from 18/36 to 0/36 in replays, not re-measured on a real model [W13-C18].
- In Handy, Silero VAD discarded most speech from a Bluetooth mic (blog) [W13-C06].
- An INT8 encoder dropped passages from a ~70 s recording; an FP32 encoder restored them (blog) [W13-C07] (contested).

### 11.3 Learning from corrections

Wispr Flow auto-learns only when the user edits dictated text, and not every edit becomes an entry [W16-C01]. It skips paths, URLs, code, IDs, numbers, dates, everyday words and common names [W16-C02], and never re-adds deleted words [W16-C03]. VoiceInk suggests replacements from corrections offline [W13-C33] (secondary). Dragon reuses corrected words [W16-C05].

A proposed, unshipped macOS design captures edits after paste [W16-C08] (secondary). It reads AXValue at paste time and re-reads it later or after 60 s. It diffs the words and keeps 1–3-word similar substitutions. A pair is promoted after two sightings, and secure fields are skipped. One terminal app that does not expose AXTextArea breaks such tools [W16-C09] (secondary).

On hard names, Sim et al. raised recall from 2.4% to 48.6% with synthesized data. Recall reached 64.4% with names-only corrections and 73.5% with all errors corrected [W16-C11, W16-C12]. They ran the whole personalization workflow on the device [W16-C13]; §10 covers adapting dictatr's weights. They score with keyword precision and recall [W16-C25].

### 11.4 Disagreement between recognizers

Agreement among recognizers trained on different dialects strongly signals a correct transcript [W16-C26], but 3-of-3 agreement covered only about 20% of English data [W16-C27]. Errors are correlated [W16-C28], and words known to one system are never selected [W16-C29].

### 11.5 Measuring changes

- Paired tests on one test set detect differences about 4× smaller than tests across independent sets [W16-C17, W16-C20]. dictatr's wer_normalized.py already computes a paired bootstrap over items [L1-C43], so this gain is already in hand.
- Sentence-level bootstrap is too optimistic; use block or speaker bootstrap [W16-C16, W16-C19]. This widens intervals for one speaker's correlated dictations rather than narrowing them.
- If 50% of sentences improve and 45% degrade, the gain may be random [W16-C18].
- The existing paired interval on the 24 dictations was +1.14 to +6.88 points, 5.7 points wide [L1-C09]. These 24 dictations [L1-C01] are read FLEURS sentences [L1-C44], so they overlap FLEURS and do not reflect the user's own vocabulary (inferred).
- AssemblyAI (vendor blog) suggests 100–300 files per slice [W16-C21]. Fail a slice only above +0.5 points **and** +5% relative [W16-C22]. Run three unchanged runs first, since one pinned hosted model swung 1.6 points on a small slice [W16-C23]. Faulty references can penalize a better model [W16-C24].

### 11.6 What this means for dictatr

1. Keep the existing custom-word order (before fillers and polish, longest key first) [L1-C27, L1-C28]. Extend only: add asrlab cases for prefix overlap and for a term surviving the polish, which is an external endpoint call outside the 100 ms local budget [L1-C31, L1-C32] (our recommendation) [W13-C25, W13-C22, W13-C24]. Cost: low.
2. Keep fuzzy words opt-in. Sweep the threshold, reporting false substitutions apart from keyword recall (our recommendation) [W13-C02, W13-C05, W16-C25].
3. Tune the existing 0.4 s pre-trigger buffer [L1-C45] toward the 450 ms warm pre-roll Hex replayed [W13-C10] and TypeWhisper's 500 ms ring buffer [W13-C19], and add a warm-up probe like Hex's 1 s silent probe [W13-C14] (our recommendation). Score first-word retention in evaldaemon at onsets from −300 to +100 ms before changing it (our recommendation) [W13-C10, W13-C21, W13-C14]. Risk: the mic stays open; skip Bluetooth [W13-C01, W13-C19].
4. Release tail: Hex's macOS 200 ms tail delays submission by up to 200 ms [W13-C12]; a tail of T ms likely adds up to T ms of wait, counting fully against the 100 ms p90 bar [L1-C48] (inferred). Before the tail, early releases lost the final word on −50 ms (9/10 kept) and −100 ms (7/10 kept) clips [W13-C11]; a tail of ≤100 ms might recover these within the bar, while 200 ms would need overlap with existing finalize work (inferred). Sweep 50/100/150/200 ms and gate on last-word recall and on *added release-to-text p90* (≤ +100 ms over baseline) in evaldaemon (our recommendation). Do not adopt Hex's buffered stream: it lost accuracy and CPU here [L1-C40, L1-C41].
5. Add 6–14 s pause clips to asrlab and test pause trimming (our recommendation) [W13-C16, W13-C17, W13-C18].
6. Capture corrections through accessibility read-back, with Wispr-style exclusions and promotion after two sightings [W16-C08] (secondary) [W16-C02, W16-C03]. Use the logged pairs as a personal test set, which the read-FLEURS dictations cannot replace [L1-C44] (our recommendation). Risk: some apps do not expose their text, as reported for one terminal [W16-C09] (secondary).
7. Extend wer_normalized.py's existing paired item bootstrap [L1-C43] with session/block resampling and improved/degraded counts; expect wider, honest intervals, not a smaller detectable gap (our recommendation) [W16-C16, W16-C18, W16-C19].
8. Run the baseline 3× unchanged in real-time mode to measure timing-induced spread; in awaited mode expect identical output. Set the gate from the paired block-bootstrap interval [W16-C19], not from run-to-run spread (our recommendation). A 0.5-point gate [W16-C22] (vendor blog) likely needs a set far larger than 24 dictations, given the 5.7-point interval width on them [L1-C09] (inferred). Audit references [W16-C24] (vendor blog) (our recommendation).
9. Use recognizer disagreement only to pick utterances for review (our recommendation) [W16-C26, W16-C28, W16-C29].

### 11.7 Open questions / [NFD]

- There is no measured WER effect for replacements or auto-learned dictionaries [NFD].
- Screen-context biasing has no accuracy or latency numbers [NFD].
- The pause-trimming result is unverified on a real model [W13-C18].
- Is INT8 passage omission reproducible on dictatr's models? [W13-C07]
- How reliable is correction capture on Linux and Windows? [NFD]
- dictatr's own edge-word loss with its 0.4 s pre-trigger buffer is unmeasured [NFD].
