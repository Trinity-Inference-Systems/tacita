# Entailment batch batch-013: sentences mode, rubric v4
This view has 1409 lines and 50 items. The file reader shows at most 300 lines per call: read every line, paging with ranges such as `:301-600`, before writing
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
Write one JSON row per item to verdicts/<JUDGE>/batch-013.jsonl, with the label under the key "verdict": {"id": "<item id>", "verdict": "<label>", "reason":
"<one sentence>"} plus any fields the rubric adds.

## Items

### id: f961a2426f17#f7c12fadba

- **section:** 11.3 Learning from corrections
- **sentence:** Dragon reuses corrected words [W16-C05].
- **cited:**
  - cid: W16-C05
    claim: Nuance documents that Dragon learns from user corrections and uses the corrected words the next time they are dictated.
    quote: Dragon learns from your corrections and uses the corrected words the next time you dictate them.
    tier: PRIMARY
    contested: False
    source: About improving accuracy (Dragon Professional Group help)

### id: ab706a294ed0#7df0257dd4

- **section:** 11.3 Learning from corrections
- **sentence:** A proposed, unshipped macOS design captures edits after paste [W16-C08] (secondary).
- **cited:**
  - cid: W16-C08
    claim: A proposed (unshipped) open-source macOS dictation design reads AXFocusedUIElement, AXValue and AXSelectedTextRange at paste time, re-reads AXValue
      on focus loss, next dictation or after 60 s, locates the span by surrounding text, diffs words, keeps only 1-3-word similar substitutions, promotes a pair
      to a replacement after it is seen twice, and skips secure text fields and apps without AXValue.
    quote:
    tier: SECONDARY
    contested: False
    source: Dictation: hold or double tap to talk, pasted where you type (PR #16, scrawl-macos15)

### id: 51ff6d6aa78c#fe5fc911dc

- **section:** 11.3 Learning from corrections
- **sentence:** Apps that do not expose AXTextArea break such tools [W16-C09] (secondary).
- **cited:**
  - cid: W16-C09
    claim: A GitHub issue reports that a terminal app's view does not expose an AXTextArea, which breaks accessibility-based dictation tools such as Willow
      Voice.
    quote:
    tier: SECONDARY
    contested: False
    source: Terminal view doesn't expose AXTextArea - breaks accessibility-based dictation tools (Willow Voice)

### id: fe9b0597a051#0d63101225

- **section:** 11.3 Learning from corrections
- **sentence:** Recall reached 64.4% with names-only corrections and 73.5% with all errors corrected [W16-C11, W16-C12].
- **cited:**
  - cid: W16-C11
    claim: On a dataset designed to contain hard-to-recognize person names, baseline proper-name recall was 2.4%, and a data synthesis approach raised it to
      48.6% with no need for speech input from the user.
    quote: we evaluate the algorithms on a dataset that we designed to contain names of persons that are difficult to recognize. therefore, the baseline recall
      rate for proper names in this dataset is very low: 2.4%. a data synthesis approach we developed brings it to 48.6%, with no need for speech input from the
      user.
    tier: PRIMARY
    contested: False
    source: Personalization of End-to-end Speech Recognition On Mobile Devices For Named Entities
  - cid: W16-C12
    claim: With speech input, name recall reached 64.4% when the user corrected only the names and 73.5% when the user corrected all recognition errors, so the
      amount of user correction effort changed the gain.
    quote: With speech input, if the user corrects only the names, the name recall rate improves to 64.4%. If the user corrects all the recognition errors, we
      achieve the best recall of 73.5%.
    tier: PRIMARY
    contested: False
    source: Personalization of End-to-end Speech Recognition On Mobile Devices For Named Entities

### id: 90ee8f5160a6#b08823cd3f

- **section:** 11.3 Learning from corrections
- **sentence:** This used model adaptation, which dictatr's constraints exclude (inferred) [W16-C13].
- **cited:**
  - cid: W16-C13
    claim: To avoid uploading user data and storing personalized models on a server, Sim et al. ran the entire personalization workflow on the mobile device.
    quote: To eliminate the need to upload user data and store personalized models on a server, we focus on performing the entire personalization workflow on a
      mobile device.
    tier: PRIMARY
    contested: False
    source: Personalization of End-to-end Speech Recognition On Mobile Devices For Named Entities

### id: 254e64c559f4#b421b347fb

- **section:** 11.3 Learning from corrections
- **sentence:** They score with keyword precision and recall [W16-C25].
- **cited:**
  - cid: W16-C25
    claim: Sim et al. propose keyword-dependent precision and recall metrics to measure vocabulary acquisition performance in ASR personalization.
    quote: We propose using keyword-dependent precision and recall metrics to measure vocabulary acquisition performance.
    tier: PRIMARY
    contested: False
    source: Personalization of End-to-end Speech Recognition On Mobile Devices For Named Entities

### id: d883610df8d6#29846bb8fa

- **section:** 11.4 Disagreement between recognizers
- **sentence:** Agreement among recognizers trained on different dialects strongly signals a correct transcript [W16-C26], but 3-of-3 agreement covered only
  about 20% of English data [W16-C27].
- **cited:**
  - cid: W16-C26
    claim: Google reports that when several recognizers trained on different dialects agree on a transcript, this is an extremely strong signal that the
      transcript is correct.
    quote: the recognizers we use are trained on data from different dialects of the same language, and this diversity leads them to make different mistakes in
      transcribing speech utterances. in this work we show, however, that when they agree, this is an extremely strong signal that the transcript is correct.
    tier: PRIMARY
    contested: False
    source: High Quality Agreement-Based Semi-Supervised Training Data for Acoustic Modeling
  - cid: W16-C27
    claim: 3-out-of-3 agreement among English dialect recognizers was obtained on around 20% of the processed data, while 3-out-of-4 agreement rates for Arabic
      were closer to 30%.
    quote: For English dialects, 3-out-of-3 agreement was obtained on around 20% of the data processed, while for Arabic languages, the 3-out-of-4 agreement
      rates were closer to 30%.
    tier: PRIMARY
    contested: False
    source: High Quality Agreement-Based Semi-Supervised Training Data for Acoustic Modeling

### id: 6bee6c3221e2#744ce40c3d

- **section:** 11.4 Disagreement between recognizers
- **sentence:** Errors are correlated [W16-C28], and words known to one system are never selected [W16-C29].
- **cited:**
  - cid: W16-C28
    claim: Recognizer errors are not fully independent: a word mispronounced to sound like another word raises the chance of the same substitution error across
      all systems in the ensemble.
    quote: We do not expect that this assumption holds up universally, since the mistakes made by each recognizer are not completely independent. For example,
      the presence of a word mispronounced to sound like another word in- creases the likelihood of a substitution error across all considered systems.
    tier: PRIMARY
    contested: False
    source: High Quality Agreement-Based Semi-Supervised Training Data for Acoustic Modeling
  - cid: W16-C29
    claim: Agreement-based selection biases the linguistic content: words belonging only to a single dialect are never selected by agreement with the other
      dialects' recognizers.
    quote: One potential drawback of this technique is that it introduces a certain bias in the linguistic content observed in the transcripts produced. This is
      because words only belonging to a single dialect will never be chosen by agreement with the other dialects.
    tier: PRIMARY
    contested: False
    source: High Quality Agreement-Based Semi-Supervised Training Data for Acoustic Modeling

### id: 1cbd79b7cf7a#d7ab37e1ed

- **section:** 11.5 Measuring changes
- **sentence:** - Paired tests on one test set detect differences about 4× smaller than tests across independent sets [W16-C17, W16-C20].
- **cited:**
  - cid: W16-C17
    claim: Bisani and Ney estimate that comparing two systems on independent test sets would need about a four times larger WER difference to reach similar
      significance as the paired comparison on the same test set.
    quote: we see that a four times higher difference in word error rate would be necessary to achieve a similar level of significance, if the tests were done
      on independent test sets.
    tier: PRIMARY
    contested: False
    source: Bootstrap Estimates for Confidence Intervals in ASR Performance Evaluation
  - cid: W16-C20
    claim: NIST's sc_stats statistically compares two or more ASR systems that were run on identical test data.
    quote: sc_stats is a program which statistically compares the performance of two or more Automatic Speech Recognition (ASR) systems which have been run on
      identical test data.
    tier: PRIMARY
    contested: False
    source: sc_stats - SCLITE's Statistical System Comparison Program (NIST SCTK docs)

### id: 4681e4e48010#87cebc763d

- **section:** 11.5 Measuring changes
- **sentence:** - Sentence-level bootstrap is too optimistic; use block or speaker bootstrap [W16-C16, W16-C19].
- **cited:**
  - cid: W16-C16
    claim: Bisani and Ney found that sentence-wise bootstrap gives considerably smaller standard errors and narrower intervals than speaker-wise bootstrap and
      that the sentence-level intervals are too optimistic because they wrongly assume independence.
    quote: Therefore we have applied the bootstrap method on the speaker level as well as on the sentence level: the sentence-wise bootstrap produces
      considerably smaller standard errors and narrower confidence intervals. Due their false assumption of independence the sentence-level confidence intervals
      are too optimistic and should not be trusted.
    tier: PRIMARY
    contested: False
    source: Bootstrap Estimates for Confidence Intervals in ASR Performance Evaluation
  - cid: W16-C19
    claim: Liu and Peng show that plain bootstrap significance analysis fails with dependent data such as correlated utterances from the same speaker, and
      propose blockwise bootstrap that resamples nonoverlapping blocks of utterances.
    quote: However, this method fails in dealing with dependent data, which is prevalent in speech world - for example, ASR performance on utterances from the
      same speaker could be correlated. In this paper we present blockwise bootstrap approach - by dividing evaluation utterances into nonoverlapping blocks,
      this method resamples these blocks instead of original data.
    tier: PRIMARY
    contested: False
    source: Statistical Testing on ASR Performance via Blockwise Bootstrap

### id: d7c9d74be752#ca54885a87

- **section:** 11.5 Measuring changes
- **sentence:** - If 50% of sentences improve and 45% degrade, the gain may be random [W16-C18].
- **cited:**
  - cid: W16-C18
    claim: Bisani and Ney contrast a case where errors drop on 5% of sentences with the rest unchanged against one where 50% of sentences improve and 45%
      degrade, noting that the latter overall improvement could very well be random.
    quote: of errors drops on 5% of the sentences while the others remain unchanged, but if 50% of the sentences improved while 45% de- graded, the overall
      improvement could very well be random.
    tier: PRIMARY
    contested: False
    source: Bootstrap Estimates for Confidence Intervals in ASR Performance Evaluation

### id: afc371d42c0c#4252a5d319

- **section:** 11.5 Measuring changes
- **sentence:** - AssemblyAI suggests 100–300 files per slice [W16-C21].
- **cited:**
  - cid: W16-C21
    claim: AssemblyAI recommends a golden set of 100-300 representative files per audio slice, each with a corrected reference transcript, kept in version
      control or object storage.
    quote: Keep 100–300 representative files per audio slice (for example: phone calls, meetings, accented speech), each with a corrected reference transcript,
      in version control or object storage.
    tier: PRIMARY
    contested: False
    source: How to measure transcription accuracy and evaluate speech recognition models

### id: 368f33b43413#a3f5c6397b

- **section:** 11.5 Measuring changes
- **sentence:** Fail a slice only above +0.5 points **and** +5% relative [W16-C22].
- **cited:**
  - cid: W16-C22
    claim: AssemblyAI suggests failing a WER regression run only if a slice's WER rises by more than 0.5 points and more than 5% relative to baseline, requiring
      both so tiny moves on low-WER slices do not fail the build.
    quote: A sensible starting point: fail the run if any slice's WER rises more than 0.5 points and more than 5% relative to baseline. Requiring both keeps
      tiny moves on low-WER slices from failing the build.
    tier: PRIMARY
    contested: False
    source: How to measure transcription accuracy and evaluate speech recognition models

### id: 5e69db64fb0c#3565d09827

- **section:** 11.5 Measuring changes
- **sentence:** Run three unchanged runs first, since one pinned model swung 1.6 points [W16-C23].
- **cited:**
  - cid: W16-C23
    claim: AssemblyAI advises running the suite three times with nothing changed before trusting a gate, reporting that the same audio on the same pinned model
      moved 1.6 WER points between runs on a small slice.
    quote: Before you trust any gate, run the suite three times with nothing changed and set it above the spread you see. In our test, the same audio on the
      same pinned model moved 1.6 points between runs on a small slice.
    tier: PRIMARY
    contested: False
    source: How to measure transcription accuracy and evaluate speech recognition models

### id: ccca1da34a62#eabf994767

- **section:** 11.5 Measuring changes
- **sentence:** Faulty references can penalize a better model [W16-C24].
- **cited:**
  - cid: W16-C24
    claim: AssemblyAI found that customer benchmarks showing its newer model as worse were driven by systematic errors in the human reference transcripts, which
      penalized the newer model for being more accurate than the humans.
    quote: remember those universal-3 pro customers whose wer went up? when we pulled their reference files apart, the human transcripts were full of systematic
      errors, and the benchmark was penalizing the newer model for being more accurate than the humans.
    tier: PRIMARY
    contested: False
    source: How to measure transcription accuracy and evaluate speech recognition models

### id: d9c2fce0a257#ec068398bf

- **section:** 11.6 What this means for dictatr
- **sentence:** Add exact replacements, longest match first, before any LLM step, with asrlab cases for ordering bugs (our recommendation) [W13-C03, W13-C25,
  W13-C27, W13-C22].
- **cited:**
  - cid: W13-C03
    claim: A proposed Handy Word Replacements feature applies exact, case-insensitive, whole-word from-to substitutions to every transcription, treats an empty
      target as deletion, and runs after fuzzy Custom Words and before filler filtering.
    quote: Word Replacements adds explicit from->to rules: exact, case-insensitive, whole-word substitution applied to every transcription (an empty target
      removes a word). Runs after fuzzy Custom Words and before filler filtering so the output stays clean.
    tier: PRIMARY
    contested: False
    source: feat: add deterministic Word Replacements (exact find & replace) for transcripts #1533
  - cid: W13-C25
    claim: TypeWhisper applied corrections in alphabetical order of the original text, so a shorter entry that is a prefix of a longer one won and blocked the
      longer correction.
    quote: Corrections are applied in alphabetical order of the original text, so a shorter entry that is a prefix of a longer one wins: with `clawed` →
      `Claude` and `clawed code` → `Claude Code`, "clawed code" becomes "Claude code" because `clawed` is applied first and the longer entry can no longer
      match.
    tier: PRIMARY
    contested: False
    source: Dictionary corrections run after LLM post-processing, so the LLM rewrites misrecognitions before corrections can match #1418
  - cid: W13-C27
    claim: Wispr Flow prefers the longer phrase when correction rules overlap, and its replacements are literal and not language-aware.
    quote: Flow prefers the longer phrase when rules overlap, and replacements are literal and not language-aware, so avoid mapping phrases you want left alone.
    tier: PRIMARY
    contested: False
    source: Teach Flow your words with the dictionary | Wispr Flow Help Center
  - cid: W13-C22
    claim: A TypeWhisper user reported that dictionary corrections run after LLM post-processing, so when a workflow is active the model sees the raw
      misrecognition first and often rewrites it into a form the exact-match correction no longer recognizes.
    quote: Dictionary corrections run after LLM post-processing, so when a workflow is active the model sees the raw misrecognition first and often rewrites it
      into a form the exact-match correction no longer recognizes.
    tier: PRIMARY
    contested: False
    source: Dictionary corrections run after LLM post-processing, so the LLM rewrites misrecognitions before corrections can match #1418

### id: ce7a6a3cfb69#36f43f9602

- **section:** 11.6 What this means for dictatr
- **sentence:** Sweep the threshold, reporting false substitutions apart from keyword recall (our recommendation) [W13-C02, W13-C05, W16-C25].
- **cited:**
  - cid: W13-C02
    claim: A Handy contributor reports that Handy's fuzzy Custom Words never reliably fixed names the model consistently mishears, and that lowering the
      matching threshold to catch one term mis-corrected other words.
    quote: i dictate a lot and a few names always come out wrong no matter what - for me, "kortix" always gets transcribed as "cortex", even with it added as a
      custom word. custom words is fuzzy, so it never reliably fixes them, and lowering the threshold to catch one term just mis-corrects others.
    tier: PRIMARY
    contested: True
    source: feat: add deterministic Word Replacements (exact find & replace) for transcripts #1533
  - cid: W13-C05
    claim: In the guide author's text-correction checks, lowering Handy's Word Correction Threshold from 0.18 to 0.06 prevented unwanted substitutions in
      ordinary sentences while keeping useful corrections, but the conservative setting also leaves more mistakes unchanged.
    quote: In text-correction checks, reducing Word Correction Threshold from 0.18 to 0.06 prevented unwanted substitutions in ordinary sentences while
      preserving useful corrections. This conservative setting also leaves more mistakes unchanged; it is a starting point to test with your own vocabulary.
    tier: PRIMARY
    contested: False
    source: Global Dictation with Speech-to-Text
  - cid: W16-C25
    claim: Sim et al. propose keyword-dependent precision and recall metrics to measure vocabulary acquisition performance in ASR personalization.
    quote: We propose using keyword-dependent precision and recall metrics to measure vocabulary acquisition performance.
    tier: PRIMARY
    contested: False
    source: Personalization of End-to-end Speech Recognition On Mobile Devices For Named Entities

### id: d473380d602a#4d18f1fe4c

- **section:** 11.6 What this means for dictatr
- **sentence:** Score first-word retention in evaldaemon at onsets from −300 to +100 ms (our recommendation) [W13-C10, W13-C21, W13-C08, W13-C14].
- **cited:**
  - cid: W13-C10
    claim: In Hex's replay harness, a warm 450 ms pre-roll kept the initial word even when speech began 300 ms before the key press, whereas cold capture with 0
      ms pre-roll lost initial syllables when speech preceded microphone readiness by 150-300 ms.
    quote: Warm 450 ms pre-roll kept the initial word even when speech began `-300 ms` before press, whereas cold 0 ms pre-roll lost initial syllables when
      speech preceded readiness by `150–300 ms`.
    tier: PRIMARY
    contested: False
    source: Hex (Rust) docs/features/dictation.md
  - cid: W13-C21
    claim: In TypeWhisper's measurement, mean word overlap with the test phrase was 67-92% without pre-roll for speech onsets up to +100 ms and 100% with
      pre-roll at every offset, with about 434-447 ms of pre-roll handed off per dictation.
    quote: Mean word overlap with the phrase was 67–92 % before for onsets up to +100 ms and 100 % after for every offset. The log shows about 434–447 ms of
      pre-roll handed off per dictation.
    tier: PRIMARY
    contested: False
    source: Add opt-in microphone pre-roll so the first words after the hotkey are not lost #1497
  - cid: W13-C08
    claim: Hex's changelog says keeping AVAudioRecorder primed between sessions eliminated about 500 ms of latency for successive recordings.
    quote: Optimize recorder startup by keeping AVAudioRecorder primed between sessions, eliminating ~500ms latency for successive recordings
    tier: PRIMARY
    contested: False
    source: kitlangton/Hex CHANGELOG.md
  - cid: W13-C14
    claim: When a model is loaded or switched, Hex probes a one-second silent stream, which also prewarms the stream graph.
    quote: Load or switch model -> Probe a one-second silent stream (also prewarms the stream graph)
    tier: PRIMARY
    contested: False
    source: Hex (Rust) docs/features/dictation.md

### id: 17c898079d83#229ddc024c

- **section:** 11.6 What this means for dictatr
- **sentence:** Risk: the mic stays open; skip Bluetooth [W13-C01, W13-C19].
- **cited:**
  - cid: W13-C01
    claim: Handy's README warns that a Bluetooth headset microphone on macOS may reduce playback quality or volume while recording because Bluetooth switches to
      bidirectional audio, and advises selecting the built-in or an external microphone instead.
    quote: Using a Bluetooth headset microphone on macOS may temporarily reduce playback quality or volume while recording because Bluetooth switches to
      bidirectional audio. Keep your headphones as the output device and select your Mac's built-in or an external microphone in Handy to avoid this.
    tier: PRIMARY
    contested: False
    source: cjpais/Handy README
  - cid: W13-C19
    claim: TypeWhisper's opt-in microphone pre-roll keeps the selected non-Bluetooth input running with the last 500 ms of audio in a bounded in-memory ring
      buffer and prepends it to the recording when dictation starts.
    quote: adds an opt-in "microphone pre-roll" setting (off by default). while it is on, the selected non-bluetooth input keeps running and the last 500 ms of
      audio sit in a bounded in-memory ring buffer. when a dictation starts, that buffer is put in front of the recording, so words spoken right at or slightly
      before the hotkey press are no longer cut off.
    tier: PRIMARY
    contested: False
    source: Add opt-in microphone pre-roll so the first words after the hotkey are not lost #1497

### id: f3a8a4e8d2a8#5d7d64714a

- **section:** 11.6 What this means for dictatr
- **sentence:** Gate on last-word retention and finalize p90 ≤ 100 ms (our recommendation) [W13-C11, W13-C12, W13-C13, W13-C15].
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
  - cid: W13-C15
    claim: In a Hex replay of FLEURS clips at 1x into its production engine, every clip finished from the live stream 34-40 ms after the release tail (163 ms
      for the first, cold clip), against 168-889 ms for whole-clip transcription of 10.6-54.6 s clips.
    quote: FLEURS clips replayed at 1× into the production engine with live text:** the stream qualified and every clip finished from it in 34–40 ms after the
      release tail (163 ms for the first, cold), against 168–889 ms whole-clip for 10.6–54.6 s.
    tier: PRIMARY
    contested: False
    source: Hex (Rust) docs/features/dictation.md

### id: 985572acea3a#65e8f6e91f

- **section:** 11.6 What this means for dictatr
- **sentence:** Add 6–14 s pause clips to asrlab and test pause trimming (our recommendation) [W13-C16, W13-C17, W13-C18].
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

### id: 7354d8edae83#39275f3a3b

- **section:** 11.6 What this means for dictatr
- **sentence:** Use the logged pairs as a personal test set (our recommendation) [W16-C08, W16-C02, W16-C03].
- **cited:**
  - cid: W16-C08
    claim: A proposed (unshipped) open-source macOS dictation design reads AXFocusedUIElement, AXValue and AXSelectedTextRange at paste time, re-reads AXValue
      on focus loss, next dictation or after 60 s, locates the span by surrounding text, diffs words, keeps only 1-3-word similar substitutions, promotes a pair
      to a replacement after it is seen twice, and skips secure text fields and apps without AXValue.
    quote:
    tier: SECONDARY
    contested: False
    source: Dictation: hold or double tap to talk, pasted where you type (PR #16, scrawl-macos15)
  - cid: W16-C02
    claim: Wispr Flow's auto-learn skips file names and paths, web addresses, partial emails, code symbols, keys, hashes, IDs, numbers, dates, markdown, emoji,
      everyday words, very common first names, globally famous names and everyday acronyms.
    quote: **Skipped:** File names and paths, web addresses and domains, partial email addresses, code symbols, keys, hashes, IDs, numbers, dates, markdown,
      emoji, everyday words, very common names such as John, Sarah, or Mike, globally famous names, and everyday acronyms such as PDF, CEO, or ASAP.
    tier: PRIMARY
    contested: False
    source: Teach Flow your words with the dictionary (Wispr Flow Help Center)
  - cid: W16-C03
    claim: In Wispr Flow, deleting a dictionary entry on desktop is permanent and auto-learning will not re-add a deleted word.
    quote: Deleting on desktop is permanent, and auto-learning will not re-add a deleted word.
    tier: PRIMARY
    contested: False
    source: Teach Flow your words with the dictionary (Wispr Flow Help Center)

### id: fe08b74df7cb#fe5fc911dc

- **section:** 11.6 What this means for dictatr
- **sentence:** Risk: apps without AX support [W16-C09].
- **cited:**
  - cid: W16-C09
    claim: A GitHub issue reports that a terminal app's view does not expose an AXTextArea, which breaks accessibility-based dictation tools such as Willow
      Voice.
    quote:
    tier: SECONDARY
    contested: False
    source: Terminal view doesn't expose AXTextArea - breaks accessibility-based dictation tools (Willow Voice)

### id: 864d02de15e0#8f8f3c54e1

- **section:** 11.6 What this means for dictatr
- **sentence:** Add paired block-bootstrap intervals and improved/degraded counts to wer_normalized.py (our recommendation) [W16-C16, W16-C17, W16-C18,
  W16-C19].
- **cited:**
  - cid: W16-C16
    claim: Bisani and Ney found that sentence-wise bootstrap gives considerably smaller standard errors and narrower intervals than speaker-wise bootstrap and
      that the sentence-level intervals are too optimistic because they wrongly assume independence.
    quote: Therefore we have applied the bootstrap method on the speaker level as well as on the sentence level: the sentence-wise bootstrap produces
      considerably smaller standard errors and narrower confidence intervals. Due their false assumption of independence the sentence-level confidence intervals
      are too optimistic and should not be trusted.
    tier: PRIMARY
    contested: False
    source: Bootstrap Estimates for Confidence Intervals in ASR Performance Evaluation
  - cid: W16-C17
    claim: Bisani and Ney estimate that comparing two systems on independent test sets would need about a four times larger WER difference to reach similar
      significance as the paired comparison on the same test set.
    quote: we see that a four times higher difference in word error rate would be necessary to achieve a similar level of significance, if the tests were done
      on independent test sets.
    tier: PRIMARY
    contested: False
    source: Bootstrap Estimates for Confidence Intervals in ASR Performance Evaluation
  - cid: W16-C18
    claim: Bisani and Ney contrast a case where errors drop on 5% of sentences with the rest unchanged against one where 50% of sentences improve and 45%
      degrade, noting that the latter overall improvement could very well be random.
    quote: of errors drops on 5% of the sentences while the others remain unchanged, but if 50% of the sentences improved while 45% de- graded, the overall
      improvement could very well be random.
    tier: PRIMARY
    contested: False
    source: Bootstrap Estimates for Confidence Intervals in ASR Performance Evaluation
  - cid: W16-C19
    claim: Liu and Peng show that plain bootstrap significance analysis fails with dependent data such as correlated utterances from the same speaker, and
      propose blockwise bootstrap that resamples nonoverlapping blocks of utterances.
    quote: However, this method fails in dealing with dependent data, which is prevalent in speech world - for example, ASR performance on utterances from the
      same speaker could be correlated. In this paper we present blockwise bootstrap approach - by dividing evaluation utterances into nonoverlapping blocks,
      this method resamples these blocks instead of original data.
    tier: PRIMARY
    contested: False
    source: Statistical Testing on ASR Performance via Blockwise Bootstrap

### id: 9c712e5ae960#62125d2b8b

- **section:** 11.6 What this means for dictatr
- **sentence:** Set a per-slice gate of +0.5 points and +5% relative after three noise-floor runs, and audit references (our recommendation) [W16-C22, W16-C23,
  W16-C24].
- **cited:**
  - cid: W16-C22
    claim: AssemblyAI suggests failing a WER regression run only if a slice's WER rises by more than 0.5 points and more than 5% relative to baseline, requiring
      both so tiny moves on low-WER slices do not fail the build.
    quote: A sensible starting point: fail the run if any slice's WER rises more than 0.5 points and more than 5% relative to baseline. Requiring both keeps
      tiny moves on low-WER slices from failing the build.
    tier: PRIMARY
    contested: False
    source: How to measure transcription accuracy and evaluate speech recognition models
  - cid: W16-C23
    claim: AssemblyAI advises running the suite three times with nothing changed before trusting a gate, reporting that the same audio on the same pinned model
      moved 1.6 WER points between runs on a small slice.
    quote: Before you trust any gate, run the suite three times with nothing changed and set it above the spread you see. In our test, the same audio on the
      same pinned model moved 1.6 points between runs on a small slice.
    tier: PRIMARY
    contested: False
    source: How to measure transcription accuracy and evaluate speech recognition models
  - cid: W16-C24
    claim: AssemblyAI found that customer benchmarks showing its newer model as worse were driven by systematic errors in the human reference transcripts, which
      penalized the newer model for being more accurate than the humans.
    quote: remember those universal-3 pro customers whose wer went up? when we pulled their reference files apart, the human transcripts were full of systematic
      errors, and the benchmark was penalizing the newer model for being more accurate than the humans.
    tier: PRIMARY
    contested: False
    source: How to measure transcription accuracy and evaluate speech recognition models

### id: 804f58e5707f#73cc116444

- **section:** 11.6 What this means for dictatr
- **sentence:** Use recognizer disagreement only to pick utterances for review (our recommendation) [W16-C26, W16-C28, W16-C29].
- **cited:**
  - cid: W16-C26
    claim: Google reports that when several recognizers trained on different dialects agree on a transcript, this is an extremely strong signal that the
      transcript is correct.
    quote: the recognizers we use are trained on data from different dialects of the same language, and this diversity leads them to make different mistakes in
      transcribing speech utterances. in this work we show, however, that when they agree, this is an extremely strong signal that the transcript is correct.
    tier: PRIMARY
    contested: False
    source: High Quality Agreement-Based Semi-Supervised Training Data for Acoustic Modeling
  - cid: W16-C28
    claim: Recognizer errors are not fully independent: a word mispronounced to sound like another word raises the chance of the same substitution error across
      all systems in the ensemble.
    quote: We do not expect that this assumption holds up universally, since the mistakes made by each recognizer are not completely independent. For example,
      the presence of a word mispronounced to sound like another word in- creases the likelihood of a substitution error across all considered systems.
    tier: PRIMARY
    contested: False
    source: High Quality Agreement-Based Semi-Supervised Training Data for Acoustic Modeling
  - cid: W16-C29
    claim: Agreement-based selection biases the linguistic content: words belonging only to a single dialect are never selected by agreement with the other
      dialects' recognizers.
    quote: One potential drawback of this technique is that it introduces a certain bias in the linguistic content observed in the transcripts produced. This is
      because words only belonging to a single dialect will never be chosen by agreement with the other dialects.
    tier: PRIMARY
    contested: False
    source: High Quality Agreement-Based Semi-Supervised Training Data for Acoustic Modeling

### id: d76154e496fe#6473f5b85f

- **section:** 11.7 Open questions / [NFD]
- **sentence:** - The pause-trimming result is unverified on a real model [W13-C18].
- **cited:**
  - cid: W13-C18
    claim: A contributor's (ElliottH) Metal replays went from 18/36 to 0/36 lost words for 6-14 s gaps of silence or steady noise, and Hex notes this was not
      re-measured on a real model.
    quote: Not re-measured on a real model here; ElliottH's Metal replays went from 18/36 to 0/36 lost words for 6–14 s gaps of silence or steady noise.
    tier: PRIMARY
    contested: False
    source: Hex (Rust) docs/features/dictation.md

### id: d4d8a2f67ea3#3f47802983

- **section:** 11.7 Open questions / [NFD]
- **sentence:** [W13-C07]
- **cited:**
  - cid: W13-C07
    claim: In the guide author's tests, an older ONNX INT8 encoder omitted passages from a roughly 70-second recording, and replacing only that encoder with
      FP32 restored them.
    quote: In my tests, the older ONNX INT8 encoder also omitted passages from a roughly 70-second recording; replacing only that encoder with FP32 restored
      them.
    tier: PRIMARY
    contested: True
    source: Global Dictation with Speech-to-Text

### id: 2fa875d636bb#96469ba537

- **section:** 12.1 Basis for the ranking
- **sentence:** On 24 read dictations the production stream makes 106 errors over 2,152 words (4.93% WER); 76 are substitutions [L1-C01].
- **cited:**
  - cid: L1-C01
    claim: On the 24 read dictations, the production stream makes 106 errors over 2,152 reference words (4.93% WER): 76 substitutions, 17 deletions and 13
      insertions.
    quote: dictation, production stream (24 read dictations, levelled) source: experiments/results/gpu/stream0-dict-sherpa-unified-norm.jsonl.gz. 24 items, 2152
      reference words, 106 errors, wer 4.93% (substitutions 76, deletions 17, insertions 13).
    tier: PRIMARY
    contested: False
    source: L1 error census of the shipped recognizer (_local/census.md, generated by _local/census.py)

### id: c184c26cfbd1#678c559722

- **section:** 12.1 Basis for the ranking
- **sentence:** Rare or out-of-vocabulary words cause 34.9% of these errors, near-homophones 17.0% and exact homophones 1.9% [L1-C02].
- **cited:**
  - cid: L1-C02
    claim: On the dictation set, rare/OOV reference words cause 34.9% of errors, near-homophone substitutions 17.0%, and homophones 1.9%.
    quote: On the dictation set, of 106 errors: rare/OOV 37 (34.9%), function/filler 19 (17.9%), near-homophone 18 (17.0%), other substitution 14 (13.2%), other
      insertion 10 (9.4%), other deletion 6 (5.7%), homophone 2 (1.9%).
    tier: PRIMARY
    contested: False
    source: L1 error census of the shipped recognizer (_local/census.md, generated by _local/census.py)

### id: e6874d98e92b#20e36dfe35

- **section:** 12.1 Basis for the ranking
- **sentence:** The largest non-model gain so far is window level normalization: +3.55 points plain WER (95% interval +1.14 to +6.88) [L1-C09].
- **cited:**
  - cid: L1-C09
    claim: In dictatr's experiments, normalization moved the 24-dictation production stream from 9.21% before to 5.65% after, a +3.55-point plain-WER difference
      (95% interval +1.14 to +6.88) favouring normalization.
    quote: Before and after, scored with `eval/wer_normalized.py` (`scores.txt`; a positive difference favours normalization):
    
    | Speech | Set | Before | After | Difference, plain (95% interval) |
    | --- | --- | --- | --- | --- |
    | Dictation, production stream | 24 dictations | 9.21% | 5.65% | +3.55 (+1.14, +6.88) |
    tier: PRIMARY
    contested: False
    source: dictatr experiments/README.md at f813a3c

### id: 480f9a9190c4#90098b5f12

- **section:** 12.1 Basis for the ranking
- **sentence:** A paired comparison on the same audio needs a WER gap about four times smaller than separate test sets [W16-C17].
- **cited:**
  - cid: W16-C17
    claim: Bisani and Ney estimate that comparing two systems on independent test sets would need about a four times larger WER difference to reach similar
      significance as the paired comparison on the same test set.
    quote: we see that a four times higher difference in word error rate would be necessary to achieve a similar level of significance, if the tests were done
      on independent test sets.
    tier: PRIMARY
    contested: False
    source: Bootstrap Estimates for Confidence Intervals in ASR Performance Evaluation

### id: aef180d48b06#df55840cb0

- **section:** 12.1 Basis for the ranking
- **sentence:** So measurement tooling comes first (our recommendation) [W16-C17, W16-C23].
- **cited:**
  - cid: W16-C17
    claim: Bisani and Ney estimate that comparing two systems on independent test sets would need about a four times larger WER difference to reach similar
      significance as the paired comparison on the same test set.
    quote: we see that a four times higher difference in word error rate would be necessary to achieve a similar level of significance, if the tests were done
      on independent test sets.
    tier: PRIMARY
    contested: False
    source: Bootstrap Estimates for Confidence Intervals in ASR Performance Evaluation
  - cid: W16-C23
    claim: AssemblyAI advises running the suite three times with nothing changed before trusting a gate, reporting that the same audio on the same pinned model
      moved 1.6 WER points between runs on a small slice.
    quote: Before you trust any gate, run the suite three times with nothing changed and set it above the spread you see. In our test, the same audio on the
      same pinned model moved 1.6 points between runs on a small slice.
    tier: PRIMARY
    contested: False
    source: How to measure transcription accuracy and evaluate speech recognition models

### id: 0111205e8464#f3107a9e88

- **section:** 12.2 Do first
- **sentence:** | Change | Targets | Evidence | Expected effect | Cost/risk | Evaluate |
- | Paired A/B in wer_normalized.py, bootstrapped in session blocks; list degraded utterances; gate on >0.5 pt and >5% relative | Decision noise | W16-C17,
  W16-C18, W16-C19, W16-C22, W16-C23 | ~4× smaller detectable gap; same audio moved 1.6 pt between runs at one vendor | Python only | Run the baseline 3×
  unchanged |
- **cited:**
  - cid: W16-C17
    claim: Bisani and Ney estimate that comparing two systems on independent test sets would need about a four times larger WER difference to reach similar
      significance as the paired comparison on the same test set.
    quote: we see that a four times higher difference in word error rate would be necessary to achieve a similar level of significance, if the tests were done
      on independent test sets.
    tier: PRIMARY
    contested: False
    source: Bootstrap Estimates for Confidence Intervals in ASR Performance Evaluation
  - cid: W16-C18
    claim: Bisani and Ney contrast a case where errors drop on 5% of sentences with the rest unchanged against one where 50% of sentences improve and 45%
      degrade, noting that the latter overall improvement could very well be random.
    quote: of errors drops on 5% of the sentences while the others remain unchanged, but if 50% of the sentences improved while 45% de- graded, the overall
      improvement could very well be random.
    tier: PRIMARY
    contested: False
    source: Bootstrap Estimates for Confidence Intervals in ASR Performance Evaluation
  - cid: W16-C19
    claim: Liu and Peng show that plain bootstrap significance analysis fails with dependent data such as correlated utterances from the same speaker, and
      propose blockwise bootstrap that resamples nonoverlapping blocks of utterances.
    quote: However, this method fails in dealing with dependent data, which is prevalent in speech world - for example, ASR performance on utterances from the
      same speaker could be correlated. In this paper we present blockwise bootstrap approach - by dividing evaluation utterances into nonoverlapping blocks,
      this method resamples these blocks instead of original data.
    tier: PRIMARY
    contested: False
    source: Statistical Testing on ASR Performance via Blockwise Bootstrap
  - cid: W16-C22
    claim: AssemblyAI suggests failing a WER regression run only if a slice's WER rises by more than 0.5 points and more than 5% relative to baseline, requiring
      both so tiny moves on low-WER slices do not fail the build.
    quote: A sensible starting point: fail the run if any slice's WER rises more than 0.5 points and more than 5% relative to baseline. Requiring both keeps
      tiny moves on low-WER slices from failing the build.
    tier: PRIMARY
    contested: False
    source: How to measure transcription accuracy and evaluate speech recognition models
  - cid: W16-C23
    claim: AssemblyAI advises running the suite three times with nothing changed before trusting a gate, reporting that the same audio on the same pinned model
      moved 1.6 WER points between runs on a small slice.
    quote: Before you trust any gate, run the suite three times with nothing changed and set it above the spread you see. In our test, the same audio on the
      same pinned model moved 1.6 points between runs on a small slice.
    tier: PRIMARY
    contested: False
    source: How to measure transcription accuracy and evaluate speech recognition models

### id: 3aa8773745ba#87be1cec06

- **section:** 12.2 Do first
- **sentence:** | Change | Targets | Evidence | Expected effect | Cost/risk | Evaluate |
- | Add metrics: B-WER/U-WER, custom-word precision/recall, PC-WER, hallucinated words, plain beside normalized WER | Biasing, formatting, scoring | W1-C04,
  W16-C25, W7-C13, W5-C13, W7-C19, L1-C06 | Normalization alone moved English WER 5.1 pt; 84 AMI t→tv substitutions are convention | Small | Every asrlab set |
- **cited:**
  - cid: W1-C04
    claim: Le et al. (2021) report that all of their proposed biasing techniques incurred minimal degradation of unbiased-word WER (U-WER) on the LibriSpeech
      biasing benchmark.
    quote: 5 results and discussion 5.1 librispeech results as shown in table 1, all of our proposed biasing techniques incur minimal degradation on u-wer, thus
      we focus exclusively on b-wer in the analysis.
    tier: PRIMARY
    contested: False
    source: Contextualized Streaming End-to-End Speech Recognition with Trie-Based Deep Biasing and Shallow Fusion
  - cid: W16-C25
    claim: Sim et al. propose keyword-dependent precision and recall metrics to measure vocabulary acquisition performance in ASR personalization.
    quote: We propose using keyword-dependent precision and recall metrics to measure vocabulary acquisition performance.
    tier: PRIMARY
    contested: False
    source: Personalization of End-to-end Speech Recognition On Mobile Devices For Named Entities
  - cid: W7-C13
    claim: Cui et al. define Punctuation-only Error Rate (PuncER), Case-only Error Rate (CaseER) and Punctuation-Case-aware WER (PC-WER) to score punctuation
      and casing alongside WER.
    quote: To better assess punctuation and casing performance and standardize error comparisons, we introduce Punctuation-only Error Rate (PuncER), Case-only
      Error Rate (CaseER) and Punctuation-Case-aware WER (PC-WER) alongside the WER.
    tier: PRIMARY
    contested: False
    source: End-to-end Joint Punctuated and Normalized ASR with a Limited Amount of Punctuated Training Data
  - cid: W5-C13
    claim: Prompted LLM correctors had 3-12% hallucinated words, whereas the specialized ECLM had none.
    quote: More critically, all LLMs exhibit high hallucination rates (3–12%), whereas our ECLM produces zero hallucinations.
    tier: PRIMARY
    contested: False
    source: Revisiting ASR Error Correction with Specialized Models (Gu et al., Apple)
  - cid: W7-C19
    claim: Applying Whisper's normalization lowered measured English WER by 5.1 points absolute (Finnish 3.2), while Indic languages showed suspicious
      reductions of 21.9 to 152.2 points.
    quote: While the application of Whisper’s normalization results in modest WER improvements for English and Finnish, with an absolute reduction of 5.1% and
      3.2% respectively, Indic languages experience suspicious absolute WER reductions: 21.9% for Hindi, 41.5% for Tamil, and a substantial 152.2% for
      Malayalam.
    tier: PRIMARY
    contested: False
    source: What is lost in Normalization? Exploring Pitfalls in Multilingual ASR Model Evaluations
  - cid: L1-C06
    claim: On AMI headset clips, the top substitutions include t → tv (84), l → lcd (39), a → the (31) and x → xml (21).
    quote: Top substitutions on AMI headset (reference → hypothesis): t → tv (84); l → lcd (39); a → the (31); yep → yeah (30); that → it (29); yeah → no (25);
      kay → okay (25); yeah → yep (21); x → xml (21);
    tier: PRIMARY
    contested: False
    source: L1 error census of the shipped recognizer (_local/census.md, generated by _local/census.py)

### id: 9a90a964f221#6bdfb04452

- **section:** 12.2 Do first
- **sentence:** | Change | Targets | Evidence | Expected effect | Cost/risk | Evaluate |
- | ORT config via `cpu:<file>`: spinning off, `EnableMemPattern=0`; then threads 4/6/7 | Latency, CPU, RSS | W9-C05, W9-C26, W9-C28, W9-C34, W9-C40 | One Linux
  host, 3 pools × 7 threads: 662→107 ms for 5 s audio; mem pattern off removed doubled retained memory without slowdown | Config only; check keys in ORT 1.28.2
  | evaldaemon p90, CPU-s/audio-s, RSS |
- **cited:**
  - cid: W9-C05
    claim: A merged sherpa FAQ documents that the sherpa-onnx provider config file supports GraphOptimizationLevel, LogSeverityLevel, ProfilingFilePrefix,
      SessionConfig.* entries and provider options.
    quote: the other keys the config file supports (GraphOptimizationLevel, LogSeverityLevel, ProfilingFilePrefix, `SessionConfig.*`, provider options) with a
      pointer to the comments in `sherpa-onnx/csrc/session.cc`
    tier: PRIMARY
    contested: False
    source: Add FAQ: reduce memory usage after decoding long audio files · Pull Request #853 · k2-fsa/sherpa
  - cid: W9-C26
    claim: On one Linux host with all three NeMo transducer session pools at seven threads, five-second audio took 662.35 ms with spinning and 107.17 ms
      without.
    quote: On one Linux host, a control holding all three pools at seven threads measured **662.35 ms with spinning and 107.17 ms without spinning** for
      five-second audio.
    tier: PRIMARY
    contested: False
    source: KoljaB/sherpa-onnx-cpu-tuning: Experimental sherpa-ONNX CPU session tuning
  - cid: W9-C28
    claim: The repo's 2026-09-18 comparison chose official sherpa-onnx 1.13.8 with seven threads and spinning disabled, which outperformed its earlier custom
      wheel on an Intel i9-13900KF host.
    quote: The 2026-09-18 comparison selected **official sherpa-ONNX 1.13.8 with seven threads and spinning disabled**. It outperformed our earlier custom wheel
      on the tested Ubuntu 24.04 x86-64 / CPython 3.12 / Intel i9-13900KF host.
    tier: PRIMARY
    contested: False
    source: KoljaB/sherpa-onnx-cpu-tuning: Experimental sherpa-ONNX CPU session tuning
  - cid: W9-C34
    claim: In sherpa-onnx 1.13.8, disabling the ORT memory pattern removed the doubling of retained memory with no measurable slowdown, while disabling the CPU
      memory arena returned memory to the OS at about 23% extra time per decode.
    quote: `EnableMemPattern=0` removes the doubling with no measurable slowdown, while `EnableCpuMemArena=0` returns memory to the OS at ~23% extra time per
      decode.
    tier: PRIMARY
    contested: False
    source: [BUG] Offline recognizer retains ~2x its decode working set after repeated decode (CPU memory arena / memory pattern) · Issue #4138
  - cid: W9-C40
    claim: The #4138 reproduction ran sherpa-onnx 1.13.8 prebuilt Linux x64 libraries bundling onnxruntime 1.28.2.
    quote: `sherpa-onnx` version: 1.13.8 (prebuilt Linux x64 static lib, bundled onnxruntime 1.28.2); behavior confirmed unchanged on current master's
      `session.cc`
    tier: PRIMARY
    contested: False
    source: [BUG] Offline recognizer retains ~2x its decode working set after repeated decode (CPU memory arena / memory pattern) · Issue #4138

### id: 131ac0e5f25b#bdead90d57

- **section:** 12.2 Do first
- **sentence:** | Change | Targets | Evidence | Expected effect | Cost/risk | Evaluate |
- | 400–500 ms pre-roll ring buffer; release tail decoded while captured | First/last-word deletions | W13-C10, W13-C11, W13-C12, W13-C21 | Word overlap 67–92%
  → 100% for onsets up to +100 ms (TypeWhisper); final word kept on 2/10 clips released 200 ms early (Hex) | Mic stays open; blocking tail breaks the bar |
  Key-offset replay |
- **cited:**
  - cid: W13-C10
    claim: In Hex's replay harness, a warm 450 ms pre-roll kept the initial word even when speech began 300 ms before the key press, whereas cold capture with 0
      ms pre-roll lost initial syllables when speech preceded microphone readiness by 150-300 ms.
    quote: Warm 450 ms pre-roll kept the initial word even when speech began `-300 ms` before press, whereas cold 0 ms pre-roll lost initial syllables when
      speech preceded readiness by `150–300 ms`.
    tier: PRIMARY
    contested: False
    source: Hex (Rust) docs/features/dictation.md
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
  - cid: W13-C21
    claim: In TypeWhisper's measurement, mean word overlap with the test phrase was 67-92% without pre-roll for speech onsets up to +100 ms and 100% with
      pre-roll at every offset, with about 434-447 ms of pre-roll handed off per dictation.
    quote: Mean word overlap with the phrase was 67–92 % before for onsets up to +100 ms and 100 % after for every offset. The log shows about 434–447 ms of
      pre-roll handed off per dictation.
    tier: PRIMARY
    contested: False
    source: Add opt-in microphone pre-roll so the first words after the hotkey are not lost #1497

### id: 1322809eb766#c94d9ef1e4

- **section:** 12.2 Do first
- **sentence:** | Change | Targets | Evidence | Expected effect | Cost/risk | Evaluate |
- | Custom words: one longest-match-first pass on tokens, before LLM polish, validated at load | Lost corrections | W13-C22, W13-C23, W13-C25, W14-C13 | One
  user lost 3 of ~40 corrections to LLM-first ordering | Microseconds (inferred) | Unit tests; term survival through polish |
- **cited:**
  - cid: W13-C22
    claim: A TypeWhisper user reported that dictionary corrections run after LLM post-processing, so when a workflow is active the model sees the raw
      misrecognition first and often rewrites it into a form the exact-match correction no longer recognizes.
    quote: Dictionary corrections run after LLM post-processing, so when a workflow is active the model sees the raw misrecognition first and often rewrites it
      into a form the exact-match correction no longer recognizes.
    tier: PRIMARY
    contested: False
    source: Dictionary corrections run after LLM post-processing, so the LLM rewrites misrecognitions before corrections can match #1418
  - cid: W13-C23
    claim: In the reporter's history from late August to mid-September, 3 of about 40 dictations where a correction should have applied were missed through this
      LLM-before-correction ordering.
    quote: In my history from late August to mid-September, 3 of about 40 dictations where a correction should have applied were missed this way.
    tier: PRIMARY
    contested: False
    source: Dictionary corrections run after LLM post-processing, so the LLM rewrites misrecognitions before corrections can match #1418
  - cid: W13-C25
    claim: TypeWhisper applied corrections in alphabetical order of the original text, so a shorter entry that is a prefix of a longer one won and blocked the
      longer correction.
    quote: Corrections are applied in alphabetical order of the original text, so a shorter entry that is a prefix of a longer one wins: with `clawed` →
      `Claude` and `clawed code` → `Claude Code`, "clawed code" becomes "Claude code" because `clawed` is applied first and the longer entry can no longer
      match.
    tier: PRIMARY
    contested: False
    source: Dictionary corrections run after LLM post-processing, so the LLM rewrites misrecognitions before corrections can match #1418
  - cid: W14-C13
    claim: Deepgram's malformed keyterm forms return no error; the API treats each as a single literal keyterm and silently boosts nothing.
    quote: None of the **Don't** forms return an error—the API accepts the value and treats it as a single literal keyterm, so it silently boosts nothing
      instead of failing.
    tier: PRIMARY
    contested: False
    source: Keyterm Prompting - Deepgram Docs

### id: 3e471e18401e#a4fd004f04

- **section:** 12.2 Do first
- **sentence:** | Change | Targets | Evidence | Expected effect | Cost/risk | Evaluate |
- | Blank penalty sweep 0–0.75 | Deletions | W11-C20, W11-C23, W11-C24, W6-C13 | Korean meetings: 0.5 cut deletions 89→47 and 43→23, CER 20.7→19.8% and
  5.6→5.7%; 1.0 added insertions | Config only; shifts confidence | S/D/I per set |
- **cited:**
  - cid: W11-C20
    claim: sherpa-onnx's NeMo transducer greedy decoder implements blank penalty by subtracting the penalty from the blank logit.
    quote: p_logit[blank_id] -= blank_penalty;
    tier: PRIMARY
    contested: False
    source: sherpa-onnx offline-transducer-greedy-search-nemo-decoder.cc (master)
  - cid: W11-C23
    claim: In the PR's blank penalty sweep, 0.5 cut deletions from 89 to 47 (meeting 1) and from 43 to 23 (meeting 2) versus 0, while CER moved from 20.7% to
      19.8% and from 5.6% to 5.7%.
    quote: | blank penalty | 회의 1 CER · 대체·삭제·삽입 | 회의 2 CER · 대체·삭제·삽입 | |---|---|---| | 0 | 20.7% · 94·89·14 | 5.6% · 65·43·29 | | 0.25 | 19.6% · 107·60·19 |
      5.5% · 66·34·34 | | **0.5** | 19.8% · 111·47·30 | 5.7% · 74·23·41 | | 0.75 | 19.9% · 114·56·19 | 5.8% · 77·22·42 | | 1.0 | 20.9% · 93·57·49 | 6.5% ·
      79·24·56 |
    tier: PRIMARY
    contested: False
    source: blank penalty 기본 0.5, 마이크 장치 확인·입력 이상 경고 (nineouting-stt PR #6)
  - cid: W11-C24
    claim: In the same sweep, blank_penalty 1.0 raised CER to 20.9% and 6.5% (from 20.7% and 5.6% at 0) as insertions rose from 14 to 49 and from 29 to 56.
    quote: | blank penalty | 회의 1 CER · 대체·삭제·삽입 | 회의 2 CER · 대체·삭제·삽입 | |---|---|---| | 0 | 20.7% · 94·89·14 | 5.6% · 65·43·29 | | 0.25 | 19.6% · 107·60·19 |
      5.5% · 66·34·34 | | **0.5** | 19.8% · 111·47·30 | 5.7% · 74·23·41 | | 0.75 | 19.9% · 114·56·19 | 5.8% · 77·22·42 | | 1.0 | 20.9% · 93·57·49 | 6.5% ·
      79·24·56 |
    tier: PRIMARY
    contested: False
    source: blank penalty 기본 0.5, 마이크 장치 확인·입력 이상 경고 (nineouting-stt PR #6)
  - cid: W6-C13
    claim: In sherpa-onnx v1.13.8, the NeMo TDT greedy decoder applies LogSoftmax to the token logits and keeps the log-probability of the selected token.
    quote: auto y = staticcast (std::distance( tokenlogits, std::maxelement(tokenlogits, tokenlogits + vocabsize))); // apply logsoftmax to token logits and get
      log probability std::copy(tokenlogits, tokenlogits + vocabsize, tokenlogitscopy.begin()); logsoftmax(tokenlogitscopy.data(), vocabsize); float logprob =
      tokenlogitscopy[y];
    tier: PRIMARY
    contested: False
    source: sherpa-onnx v1.13.8 offline-transducer-greedy-search-nemo-decoder.cc

### id: 6c3c29fb6dae#51e67ccc24

- **section:** 12.3 Measure next
- **sentence:** | Change | Targets | Evidence | Expected effect | Cost/risk | Evaluate |
- | fp32 vs int8 encoder A/B; if int8 loses, per-channel MatMul-only int8 | Drops on quiet/long audio | W11-C01, W11-C05, W11-C06, W11-C14 | TDT v3, not
  Unified: int8 18.26% vs fp32 8.28%; re-quantized 11.1%, faster than shipped int8. Unified 4-bit 5.75% vs int8 5.45%, within noise | Memory unmeasured | All
  sets, quiet lane, empty outputs |
- **cited:**
  - cid: W11-C01
    claim: Vesper reports that sherpa-onnx's dynamic INT8 Parakeet TDT v3 artifacts (QUInt8 encoder, dynamic activation quantization) scored 18.26% WER versus
      8.28% for the same model in FP32 on 72 public FLEURS en-US clips.
    quote: The shipped Parakeet CPU artifacts use sherpa-onnx's dynamic INT8 quantization (QUInt8 encoder, dynamic activation quantization). On 72 public FLEURS
      en-US clips through the Vesper engine ([#233](https://github.com/rahulsharmavishwakarma/vesper/issues/233) comment, 21 Oct 2026), Parakeet TDT v3 INT8
      scored **18.26% WER** against **8.28%** for the same model in FP32.
    tier: PRIMARY
    contested: False
    source: Replace dynamic INT8 Parakeet CPU artifacts with 4-bit weight-only quantization (Vesper issue #251)
  - cid: W11-C05
    claim: WordFlow found the Parakeet v3 int8 accuracy loss comes from the int8 encoder: an fp32 encoder with the int8 decoder is fine, while an int8 encoder
      with the fp32 decoder is not.
    quote: v3 int8 (before) 19.3% 5 v3 fp32 (this pr) 10.3% 0 v3 fp16 10.3% 0 (but 3x slower on cpu) v2 int8 11.0% 0 - the cause is the int8 encoder. an fp32
      encoder with the int8 decoder is fine; an int8 encoder with the fp32 decoder is not.
    tier: PRIMARY
    contested: False
    source: Run Parakeet v3 in full precision: its int8 encoder drops sentences (WordFlow PR #88)
  - cid: W11-C06
    claim: WordFlow's own per-channel dynamic int8 re-quantization of the fp32 encoder, MatMuls only, gave 11.1% WER with no truncations at 881 MB and 1.45 GB
      of memory, and ran faster than the existing int8.
    quote: Re-quantizing the fp32 encoder ourselves (per-channel dynamic int8 on MatMuls only) gave **11.1% WER with no truncations, at 881 MB and 1.45 GB of
      memory**. It also ran faster than the current int8.
    tier: PRIMARY
    contested: False
    source: Run Parakeet v3 in full precision: its int8 encoder drops sentences (WordFlow PR #88)
  - cid: W11-C14
    claim: For Parakeet v2 and Parakeet Unified, 4-bit weight-only showed no gain on 94 held-out clips (v2 4.95% to 5.05%, Unified 5.45% to 5.75%), both within
      noise and slower.
    quote: Parakeet v2 and Unified: 4-bit weight-only showed no gain on 94 held-out clips (v2 4.95% → 5.05%, Unified 5.45% → 5.75%; both within noise and
      slower).
    tier: PRIMARY
    contested: False
    source: Replace dynamic INT8 Parakeet CPU artifacts with 4-bit weight-only quantization (Vesper issue #251)

### id: 5b343cbca6a5#5dac9893bf

- **section:** 12.3 Measure next
- **sentence:** | Change | Targets | Evidence | Expected effect | Cost/risk | Evaluate |
- | Word confidence (min YsLogProbs) gates polish and corrections | Over-correction | L1-C21, W6-C09, W6-C11, W6-C17 | Whisper: 0.7 threshold kept WER stable,
  fewer LLM calls; no signal for deletions | Free; may be overconfident | Detection precision/recall |
- **cited:**
  - cid: L1-C21
    claim: With the installed Parakeet model, sherpa-onnx 1.13.8 greedy decoding returned one log-probability per token on every probed file.
    quote: Greedy decoding returned one log-probability per token for every file (tokens=63/66/40, ys_log_probs=63/66/40).
    tier: PRIMARY
    contested: False
    source: L1 local probes: installed model files and shipped sherpa-onnx decoder classes (_local/probes.md)
  - cid: W6-C09
    claim: Laptev and Ginsburg call a model overconfident when the median probability of its incorrect predictions exceeds 0.9, and say this is typical of
      overtrained CTC and RNN-T models.
    quote: We consider a model to be overconfident when its median probability of incorrect predictions is above 0.9. This situation is typical for overtrained
      CTC and RNN-T models.
    tier: PRIMARY
    contested: False
    source: Fast Entropy-Based Methods of Word-Level Confidence Estimation for End-To-End Automatic Speech Recognition
  - cid: W6-C11
    claim: Token-level confidence of this kind cannot score deletions: the authors removed deletions because no confidence exists for units that were not
      emitted.
    quote: Then all deletions were removed because our methods cannot produce confidence for not-emitted units, and the words were classified as correct and
      incorrect (substitutions and insertions).
    tier: PRIMARY
    contested: False
    source: Fast Entropy-Based Methods of Word-Level Confidence Estimation for End-To-End Automatic Speech Recognition
  - cid: W6-C17
    claim: For confidence-gated LLM correction of Whisper output, a lowest-word confidence threshold of 0.7 balanced stable WER against the number of utterances
      sent to the LLM.
    quote: shows the effect of varying the lowest-word confidence thresholds. A value of 0.7 provides a good trade-off of stable ASR performance and reducing
      the number of utterances that needs to be corrected by the LLM.
    tier: PRIMARY
    contested: False
    source: Towards interfacing large language models with ASR systems using confidence measures and prompting

### id: 0c3dd2f57e9a#e940eb72ed

- **section:** 12.3 Measure next
- **sentence:** | Change | Targets | Evidence | Expected effect | Cost/risk | Evaluate |
- | Phonetic matching over custom words (CMUdict, G2P at save time, asrlab confusions) plus common-word deny-list | Rare-word substitutions | L1-C23, W3-C02,
  W3-C06, W3-C08, W13-C02 | SpellMapper 6.4–21.4% relative (contested), precision 77–87% | Fuzzy matching mis-corrected other words (contested) | Fixed vs
  introduced per threshold; vocabulary-free set |
- **cited:**
  - cid: L1-C23
    claim: Greedy Parakeet decoding wrote Schengen as Shigen and Schingen in one FLEURS recording and as Shenzhen twice in another.
    quote: Greedy decoding wrote Schengen as Shigen and Schingen in fleurs-0073.wav and as Shenzhen twice in fleurs-0104.wav.
    tier: PRIMARY
    contested: False
    source: L1 local probes: installed model files and shipped sherpa-onnx decoder classes (_local/probes.md)
  - cid: W3-C02
    claim: SpellMapper post-correction gives a 6.4–21.4% relative WER decrease on three public datasets from different domains.
    quote: The proposed spellchecking approach demonstrates sustainable improvement (6.4-21.4% relative WER decrease) on three public datasets from different
      domains
    tier: PRIMARY
    contested: True
    source: SpellMapper (full text, HTML v1)
  - cid: W3-C06
    claim: SpellMapper's precision of 77–87% means it generates many false positives.
    quote: The precision metrics between 77-87% show that the model generates many false positives.
    tier: PRIMARY
    contested: False
    source: SpellMapper (full text, HTML v1)
  - cid: W3-C08
    claim: SpellMapper's authors state that edit-distance candidate retrieval is slow, non-trainable and may have low recall because it relies only on common
      letters.
    quote: However, the edit-distance approach is slow, non-trainable, and may have low recall as it relies only on common letters.
    tier: PRIMARY
    contested: False
    source: SpellMapper: A non-autoregressive neural spellchecker for ASR customization with candidate retrieval based on n-gram mappings
  - cid: W13-C02
    claim: A Handy contributor reports that Handy's fuzzy Custom Words never reliably fixed names the model consistently mishears, and that lowering the
      matching threshold to catch one term mis-corrected other words.
    quote: i dictate a lot and a few names always come out wrong no matter what - for me, "kortix" always gets transcribed as "cortex", even with it added as a
      custom word. custom words is fuzzy, so it never reliably fixes them, and lowering the threshold to catch one term just mis-corrects others.
    tier: PRIMARY
    contested: True
    source: feat: add deterministic Word Replacements (exact find & replace) for transcripts #1533

### id: 253925410c2c#f840eb498a

- **section:** 12.3 Measure next
- **sentence:** | Change | Targets | Evidence | Expected effect | Cost/risk | Evaluate |
- | Left context capped at 5.6 s; fewer re-decodes; finalize from live state with whole-clip fallback | CPU, release latency | W9-C15, W9-C18, W9-C21, W13-C15,
  W13-C16 | 34–40 ms after tail vs 168–889 ms whole-clip (Hex); words lost after 6–13 s pauses (contested) | WER can shift non-monotonically | WER vs CPU-s per
  audio-s |
- **cited:**
  - cid: W9-C15
    claim: Adding large overlapping left/right context buffers to each chunk narrows the streaming-offline accuracy gap but requires significant redundant
      computation on the overlapping segments.
    quote: The accuracy gap between streaming and offline models can be reduced by using large overlapping buffers where left and right contexts are added to
      each chunk of audio, however, this requires significant redundant computations for overlapping segments.
    tier: PRIMARY
    contested: False
    source: Stateful Conformer with Cache-based Inference for Streaming Automatic Speech Recognition
  - cid: W9-C18
    claim: In NVIDIA's experiments, buffered RNNT streaming was not robust to buffer and chunk size settings, while cache-aware models were more robust and more
      accurate at lower latency.
    quote: Additionally, in our experiments the performance of the buffered RNNT was not robust to the buffer and chunk size parameters, while cache-aware
      models were more robust and showed better accuracy with lower latency.
    tier: PRIMARY
    contested: False
    source: Stateful Conformer with Cache-based Inference for Streaming Automatic Speech Recognition
  - cid: W9-C21
    claim: Parakeet-unified-en-0.6b uses 5.6 s of left context by default in streaming, the value used in training, and NVIDIA suggests tuning it for the
      accuracy/speed trade-off.
    quote: For the left context we use 5.6s by default (5.6s was used during the model training), but you can try to find the optimal value for better
      accuracy/speed trade-off.
    tier: PRIMARY
    contested: False
    source: nvidia/parakeet-unified-en-0.6b model card
  - cid: W13-C15
    claim: In a Hex replay of FLEURS clips at 1x into its production engine, every clip finished from the live stream 34-40 ms after the release tail (163 ms
      for the first, cold clip), against 168-889 ms for whole-clip transcription of 10.6-54.6 s clips.
    quote: FLEURS clips replayed at 1× into the production engine with live text:** the stream qualified and every clip finished from it in 34–40 ms after the
      release tail (163 ms for the first, cold), against 168–889 ms whole-clip for 10.6–54.6 s.
    tier: PRIMARY
    contested: False
    source: Hex (Rust) docs/features/dictation.md
  - cid: W13-C16
    claim: Hex documents that its live stream can drop the first words spoken after a pause, and because a stream with text is never retranscribed the loss
      reaches the pasted text; in real dictation, words resuming after 6 s and 13 s pauses were lost or garbled.
    quote: the stream can drop the first words spoken after a pause, and the paste carries the loss because a stream with text is never retranscribed. In real
      dictation the words that resumed after 6 s and 13 s pauses were lost or garbled.
    tier: PRIMARY
    contested: True
    source: Hex (Rust) docs/features/dictation.md

### id: 812932da70a7#eb48b450cd

- **section:** 12.3 Measure next
- **sentence:** | Change | Targets | Evidence | Expected effect | Cost/risk | Evaluate |
- | Boundary code: timestamp dedupe with 1–3 frames slack; lowest-VAD cut; silence-pad short clips | Duplicated/dropped words | W17-C09, W17-C12, W17-C19,
  W17-C22, W17-C28 | Unmeasured; LCS merge slightly worse overall (contested); 0.2 s padding −0.11 to +0.07 pt (secondary, contested) | Swallowed repeats |
  Boundary census |
- **cited:**
  - cid: W17-C09
    claim: Hugging Face observed that, with chunking with stride, most of the bad inference is kept within the strides, which get dropped, leading to a proper
      inference of the full text.
    quote: in practice, we observed that most of the bad inference is kept within the strides, which get dropped before inference, leading to a proper inference
      of the full text.
    tier: PRIMARY
    contested: False
    source: Making automatic speech recognition work on large files with Wav2Vec2 in Transformers
  - cid: W17-C12
    claim: WhisperX caps segment length by cutting long speech segments at the point of minimum voice-activation score (min-cut).
    quote: specifically, we limit the length of active speech segments to be no longer than the maximum input duration of the asr model. this is achieved by
      cutting longer speech segments at the point of minimum voice activation score (min-cut).
    tier: PRIMARY
    contested: False
    source: WhisperX: Time-Accurate Speech Transcription of Long-Form Audio (v2 HTML)
  - cid: W17-C19
    claim: NVIDIA's word-timestamp evaluation used a 240 ms tolerance instead of 200 ms because their encoder runs at an 80 ms frame rate.
    quote: The chosen threshold of 240 ms (instead of 200 ms in [[4](#bib.bib4)]) is because our encoder has a encoding rate of 80 ms.
    tier: PRIMARY
    contested: False
    source: Word Level Timestamp Generation for Automatic Speech Recognition and Translation
  - cid: W17-C22
    claim: NeMo's LCS-merge tutorial states that WER on a subset may go either way relative to the baseline, but over all samples LCS merge's WER is slightly
      higher than the baseline.
    quote: Depending on the data subset chosen (or randomly sampled), the WER for this algorithm may be higher or lower than the baseline. Note that if you
      select all the samples in the dataset, then the WER of this method is slightly higher than the baseline.
    tier: PRIMARY
    contested: True
    source: NeMo tutorial: Buffered Transducer evaluation with Longest Common Subsequence Merge
  - cid: W17-C28
    claim: Per the scriptrs PR as summarized by search, 0.2 s padding moved WER between -0.11 and +0.07 points per test set, and larger 0.3 s and 0.5 s padding
      cost AMI headset accuracy.
    quote:
    tier: SECONDARY
    contested: True
    source: Pad VAD regions by 0.2 s to keep soft first words (scriptrs PR #27)

### id: 9a5b53dee164#15191f17c7

- **section:** 12.3 Measure next
- **sentence:** | Change | Targets | Evidence | Expected effect | Cost/risk | Evaluate |
- | Rule-based formatting on normalized tokens: spoken punctuation with escape word, acronym letter runs, unambiguous numbers only | Formatting, acronyms |
  W15-C13, W15-C27, W3-C24, W7-C03, W7-C27 | Unmeasured | Lost literal words; meaning-changing numbers | PC-WER; number slice |
- **cited:**
  - cid: W15-C13
    claim: Talon handles the clash between commands and literal words with an 'escape' prefix: words after 'escape' are typed as text even if they would
      otherwise be a dictation-mode command.
    quote: To dictate words that would otherwise get interpreted as dictation mode commands, you can say `escape` followed by the words you want transcribed,
      such as saying `escape press air` to dictate the text "press air".
    tier: PRIMARY
    contested: False
    source: Basic Usage | Talon Community Wiki
  - cid: W15-C27
    claim: In Vocalinux, whisper.cpp emits 'New line.' (capitalized, trailing period), which matches none of the exact-match command cases (e.g. text.lower() ==
      "new line").
    quote: whisper.cpp emits `New line.` (capitalized, trailing period), which matches none of the exact-match cases (e.g. `text.lower() == "new line"`).
    tier: PRIMARY
    contested: False
    source: Voice commands "new line" / "new paragraph" inject a stray "." or nothing instead of a line break · Issue #955 · VocaHQ/vocalinux
  - cid: W3-C24
    claim: In Dragon's dictation mode, dictated letters are assumed to be initials or acronyms and are uppercase by default unless Dragon interprets the letter
      as a word such as "a".
    quote: Because **Dictation mode** is not optimal for spelling out words, it assumes dictated letters are initials or acronyms (see examples below). Letters
      are uppercase by default, unless Dragon interprets the letter as a word (such as "a").
    tier: PRIMARY
    contested: False
    source: Dictating letters (Dragon for Mac 6 help)
  - cid: W7-C03
    claim: Most NeMo ITN failures come from contextual disambiguation (e.g. 'two pounds' as weight or money) or from the long tail of special cases.
    quote: most failing cases come from contextual disambiguation or the long tail of special cases. for example, "two pounds" can be ei- ther 2 lb or £2,
    tier: PRIMARY
    contested: False
    source: NeMo Inverse Text Normalization: From Development To Production
  - cid: W7-C27
    claim: ITN errors can be catastrophic when they change meaning, e.g. 'one hundred and twenty three dollars' becoming $23.
    quote: itn is heavily used in mobile spoken assistants and demands very low error rates [5]. further, some errors can be catastrophic if they alter the
      semantics of the input, e.g. "one hundred and twenty three dollars" ! $23, see [5].
    tier: PRIMARY
    contested: False
    source: NeMo Inverse Text Normalization: From Development To Production

### id: 4515b409c187#71640ab87d

- **section:** 12.4 Later or only if
- **sentence:** | Change | Targets | Evidence | Expected effect | Cost/risk | Only if |
- | Greedy boosting tree or n-gram fusion in a patched decoder | Rare words | W1-C01, W1-C22, W2-C03, W2-C18 | Key-phrase F-score +8–10 pt greedy (GPU);
  8.4–9.7% relative with domain LMs | C++ fork; U-WER can rise | Phonetic matching falls short |
- **cited:**
  - cid: W1-C01
    claim: GPU-PB phrase boosting improved key-phrase F-score by 8-10% absolute with greedy decoding and 17-23% absolute with beam search, with an additional
      improvement in overall WER relative to no boosting.
    quote: The obtained results showed an improvement of key phrases recognition (F-score) by 8-10% in greedy and 17-23% absolute in beam search decoding, with
      an additional improvement in overall WER relative to the baseline without phrase-boosting.
    tier: PRIMARY
    contested: False
    source: TurboBias: Universal ASR Context-Biasing powered by GPU-accelerated Phrase-Boosting Tree
  - cid: W1-C22
    claim: TurboBias notes that greedy decoding with GPU-PB can degrade the accuracy of words that are not in the context list.
    quote: Another feature of greedy decoding with GPU-PB for all ASR models is the potential for recognition accuracy degradation of words not included in the
      context list.
    tier: PRIMARY
    contested: False
    source: TurboBias: Universal ASR Context-Biasing powered by GPU-accelerated Phrase-Boosting Tree
  - cid: W2-C03
    claim: Greedy decoding with NGPU-LM gave relative WER reductions from 8.4% (both transducer models on SPGI) to 9.7% (TDT on SLURP).
    quote: With the proposed greedy decoding using NGPU-LM, we achieve relative word error rate reduction (WERR) ranging from 8.4% (both models on SPGI) to 9.7%
      (TDT on SLURP).
    tier: PRIMARY
    contested: False
    source: NGPU-LM: GPU-Accelerated N-Gram Language Model for Context-Biasing in Greedy ASR Decoding
  - cid: W2-C18
    claim: In the sherpa-onnx offline example, the LODR FST is used only when an RNN LM is also given.
    quote: "--lm", metavar="file", type=str, default="", help="path to rnn lm model", ) parser.addargument( "--lm-scale", metavar="lmscale", type=float,
      default=0.1, help="lm model scale for rescoring", ) parser.addargument( "--lodr-fst", metavar="file", type=str, default="", help="path to lodr fst model.
      used only when --lm is given."
    tier: PRIMARY
    contested: False
    source: sherpa-onnx v1.13.8 python-api-examples/offline-decode-files.py

### id: 478852af715b#ab9cd2a164

- **section:** 12.4 Later or only if
- **sentence:** | Change | Targets | Evidence | Expected effect | Cost/risk | Only if |
- | Confidence-weighted merge with the zipformer | Substitutions | W6-C04, W6-C05, W6-C06, W6-C26 | Weighted beat unweighted voting in 40/48 cases by 0.1–1.5 pt
  | Weak member adds errors | Oracle shows complementary errors |
- **cited:**
  - cid: W6-C04
    claim: ROVER works best when the combined models are diverse enough to make different categories of errors.
    quote: ROVER is known to perform best when using various models, so it can exploit differences in the categories of errors generated by the different ASR
      systems
    tier: PRIMARY
    contested: False
    source: Bridging the gap between streaming and non-streaming ASR systems by distilling ensembles of CTC and RNN-T models
  - cid: W6-C05
    claim: Audhkhasi et al. show that, per aligned cohort set, approximate ROVER WER equals the average approximate WER of the member systems minus the ensemble
      diversity.
    quote: Theorem 2 says that for any cohort set, the approximate ROVER WER equals the average approximate WER of the individual systems minus the diversity of
      the ASR system ensemble defined as
    tier: PRIMARY
    contested: False
    source: Theoretical Analysis of Diversity in an Ensemble of Automatic Speech Recognition Systems
  - cid: W6-C06
    claim: CRF confidence-weighted ROVER beat unweighted ROVER in 40 of 48 cases, by 0.1 to 1.5 absolute WER points.
    quote: We observe that the CRF confidence weighted ROVER reduces WER beyond the unweighted ROVER in 40 out of all 48 cases. This reduction in WER ranges
      from 0.1% to 1.5% (absolute).
    tier: PRIMARY
    contested: False
    source: Theoretical Analysis of Diversity in an Ensemble of Automatic Speech Recognition Systems
  - cid: W6-C26
    claim: Audhkhasi et al. conclude that word-frequency-based ROVER may not always reduce the WER beyond that of the best component ASR system.
    quote: This leads us to conclude that the word frequency-based ROVER algorithm may not always reduce the WER beyond the WER of the best component ASR
      system.
    tier: PRIMARY
    contested: False
    source: Theoretical Analysis of Diversity in an Ensemble of Automatic Speech Recognition Systems

### id: f43323f705fd#48482d8baa

- **section:** 12.4 Later or only if
- **sentence:** | Change | Targets | Evidence | Expected effect | Cost/risk | Only if |
- | Joiner-only personalization from fp32 `.nemo` | Names | W12-C33, W12-C34, W12-C35, W12-C37 | 30.9%→25.2% after 5 rounds; no gain if re-quantized between
  rounds | NeMo tooling; drift | Personal test set exists |
- **cited:**
  - cid: W12-C33
    claim: Personalization lowered WER from a 30.9% baseline to 25.2% after 5 training rounds when weights were not re-quantized between rounds.
    quote: The WER of the baseline model is 30.9%. If the model weights are not quantized between training rounds, the WER performance improves to 25.2% after 5
      training rounds.
    tier: PRIMARY
    contested: False
    source: Robust Continuous On-device Personalization for Automatic Speech Recognition
  - cid: W12-C34
    claim: With model weights quantized between training rounds, the personalized model achieved no improvement over the baseline, and the average relative
      weight change was only 0.2% (vs 5.6% without quantization, where WER improved to 25.2% after 5 rounds).
    quote: if the model weights are not quantized between training rounds, the wer performance improves to 25.2% after 5 training rounds. however, with
      quantization, the personalized model achieves no improvement over the baseline. the average relative weight change between the initial and personalized
      models was only 0.2% (compared to 5.6% for the case without quantization).
    tier: PRIMARY
    contested: False
    source: Robust Continuous On-device Personalization for Automatic Speech Recognition
  - cid: W12-C35
    claim: On Librispeaker data, after about 11 minutes of training data, further personalization rounds substantially increased WER unless acceptance criteria
      rejected the bad models.
    quote: However, on the Librispeaker and Librispeaker TTS data sets, after about 11 minutes of training data (6 or 10 training rounds, respectively), we
      observe a sub- stantial WER increase with subsequent training rounds, which can be prevented by using the appropriate acceptance criteria.
    tier: PRIMARY
    contested: False
    source: Robust Continuous On-device Personalization for Automatic Speech Recognition
  - cid: W12-C37
    claim: Without acceptance criteria, catastrophic forgetting on voice search got worse with a longer training horizon; acceptance criteria based on loss, WER
      and a regression eval suppressed it substantially.
    quote: the baseline model, which was trained with data from multi- ple domains including voice search [24], achieved 6.7% wer on the voice search test sets.
      without any acceptance criterion ("always accept"), the forgetting effect is worse with a longer training horizon. with acceptance criteria ("loss + wer +
      regression eval"), the effect is suppressed substantially.
    tier: PRIMARY
    contested: False
    source: Robust Continuous On-device Personalization for Automatic Speech Recognition

### id: e9a2655ee2a1#61f05bc87b

- **section:** 12.4 Later or only if
- **sentence:** | Change | Targets | Evidence | Expected effect | Cost/risk | Only if |
- | Small specialized corrector | Conversational errors | W5-C04, W5-C14, W5-C17 | −24% relative CHiME-6, −13% CallHome on Parakeet output | 44 ms on an H100 |
  Meeting-style use matters |
- **cited:**
  - cid: W5-C04
    claim: HyPoradise reports little room for correction on LibriSpeech when the baseline WER is already low (1.8% with WavLM).
    quote: On LibriSpeech, when the WER is low (1.8% by WavLM), there is less room to correct recognition errors with proposed framework.
    tier: PRIMARY
    contested: False
    source: HyPoradise: An Open Baseline for Generative Speech Recognition with Large Language Models (full text v2)
  - cid: W5-C14
    claim: An ECLM correcting Parakeet outputs cut relative WER by 24% on CHiME-6, 13% on CallHome and 7% on Switchboard.
    quote: On conversational and noisy datasets (CHiME-6, CallHome, Switchboard), where Parakeet produces frequent errors due to overlapping speech,
      disfluencies, and background noise, the ECLM provides substantial improvements: 24% relative reduction on CHiME-6, 13% on CallHome, and 7% on Switchboard.
    tier: PRIMARY
    contested: False
    source: Revisiting ASR Error Correction with Specialized Models (Gu et al., Apple)
  - cid: W5-C17
    claim: Gu et al. report their ECLM's latency as 44 ms.
    quote: Our ECLM runs at 44 ms
    tier: PRIMARY
    contested: False
    source: Revisiting ASR Error Correction with Specialized Models (Gu et al., Apple)

### id: 455d48f54484#9220a82d5c

- **section:** 12.4 Later or only if
- **sentence:** | Change | Targets | Evidence | Expected effect | Cost/risk | Only if |
- | Confusion-set homophone checker | Homophones | L1-C02, W4-C31 | Ceiling 1.9% of errors | False alarms out of domain | Census grows |
- **cited:**
  - cid: L1-C02
    claim: On the dictation set, rare/OOV reference words cause 34.9% of errors, near-homophone substitutions 17.0%, and homophones 1.9%.
    quote: On the dictation set, of 106 errors: rare/OOV 37 (34.9%), function/filler 19 (17.9%), near-homophone 18 (17.0%), other substitution 14 (13.2%), other
      insertion 10 (9.4%), other deletion 6 (5.7%), homophone 2 (1.9%).
    tier: PRIMARY
    contested: False
    source: L1 error census of the shipped recognizer (_local/census.md, generated by _local/census.py)
  - cid: W4-C31
    claim: On learner text (EDUCATIONAL), the detector's false-alarm rate was about 100 times higher than on news, rising from .001 to .107.
    quote: Also on the EDUCATIONAL dataset, the false-alarm rate increases about 100-fold compared to the NEWS dataset (from .001 to .107).
    tier: PRIMARY
    contested: False
    source: Transformer-Based Real-Word Spelling Error Feedback with Configurable Confusion Sets

