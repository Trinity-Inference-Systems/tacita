# Entailment batch batch-008: sentences mode, rubric v4
This view has 847 lines and 50 items. The file reader shows at most 300 lines per call: read every line, paging with ranges such as `:301-600`, before writing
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
Write one JSON row per item to verdicts/<JUDGE>/batch-008.jsonl, with the label under the key "verdict": {"id": "<item id>", "verdict": "<label>", "reason":
"<one sentence>"} plus any fields the rubric adds.

## Items

### id: 6cf4b3bc54e5#f43d8460c1

- **section:** 7.3 Spoken commands vs literal words
- **sentence:** Wispr Flow applies styles per app category, and its Email style adds greetings, sign-offs and line breaks (secondary) [W15-C30].
- **cited:**
  - cid: W15-C30
    claim: Wispr Flow applies formatting styles by app category (Work, Email, Other) on Mac, Windows and Android, and its Email style adds greetings, sign-offs
      and line breaks.
    quote:
    tier: SECONDARY
    contested: False
    source: How to setup Flow Styles

### id: 8d6e050673de#f35b7fed1c

- **section:** 7.3 Spoken commands vs literal words
- **sentence:** Failure modes in a Linux tool: Vocalinux matched commands with exact lowercase strings, but whisper.cpp emitted "New line." and nothing matched
  [W15-C27].
- **cited:**
  - cid: W15-C27
    claim: In Vocalinux, whisper.cpp emits 'New line.' (capitalized, trailing period), which matches none of the exact-match command cases (e.g. text.lower() ==
      "new line").
    quote: whisper.cpp emits `New line.` (capitalized, trailing period), which matches none of the exact-match cases (e.g. `text.lower() == "new line"`).
    tier: PRIMARY
    contested: False
    source: Voice commands "new line" / "new paragraph" inject a stray "." or nothing instead of a line break · Issue #955 · VocaHQ/vocalinux

### id: 5e9a252d9966#6ad806b8e0

- **section:** 7.3 Spoken commands vs literal words
- **sentence:** Newlines sent by `xdotool type` were dropped by GTK apps on X11 [W15-C28].
- **cited:**
  - cid: W15-C28
    claim: The Vocalinux reporter found that newlines typed with xdotool type are discarded by GTK applications on X11 (xdotool sends them as the Linefeed
      keysym), so 'new line' produced nothing in GTK targets.
    quote: so every n inside an xdotool type chunk is discarded by any gtk target on x11. that covers both remaining failure modes: - standalone "new line" →
      injecttext("n") → xdotool type 'n' → linefeed → nothing appears;
    tier: PRIMARY
    contested: False
    source: Voice commands "new line" / "new paragraph" inject a stray "." or nothing instead of a line break · Issue #955 · VocaHQ/vocalinux

### id: 5566dd54843c#d0090507f0

- **section:** 7.3 Spoken commands vs literal words
- **sentence:** Tamka runs filler removal and repeat collapsing after Parakeet, then command rules (contested) [W7-C28].
- **cited:**
  - cid: W7-C28
    claim: Tamka runs a cleanup step after Parakeet that removes fillers and collapses immediate repeats, then applies spoken-command rules.
    quote: Tamka runs a cleanup step after Parakeet that removes fillers and collapses immediate repeats, followed by its spoken-command rules.
    tier: PRIMARY
    contested: True
    source: Tamka speech model benchmark (docs/benchmark.md)

### id: ce60d44c7f11#904cdd1306

- **section:** 7.4 Numbers and contractions are ambiguous
- **sentence:** Dragon writes numbers as numerals at or above a user threshold, else as words [W15-C17].
- **cited:**
  - cid: W15-C17
    claim: Dragon's number auto-formatting writes numbers as numerals when they are at or above a user-selected threshold and as words when at or below it.
    quote: If selected, Dragon formats numbers: **As numerals** when they are greater than or equal to the value in the drop-down list. For example, "5" when
      you say "five". **As words** when they are less than or equal to the value.
    tier: PRIMARY
    contested: False
    source: Auto-Formatting dialog box (Dragon for PC help)

### id: 43b177746fb9#a1847cde30

- **section:** 7.4 Numbers and contractions are ambiguous
- **sentence:** Its docs admit "Two Hundred Forty Fifth Street" could be 245th Street, 200 45th Street or 240 5th Street [W15-C18].
- **cited:**
  - cid: W15-C18
    claim: Dragon's documentation acknowledges that spoken street addresses are ambiguous for its formatter: 'Two Hundred Forty Fifth Street' could become 245th
      Street, 200 45th Street, or 240 5th Street.
    quote: Some addresses can be hard for Dragon to interpret. For example, Dragon could interpret "Two Hundred Forty Fifth Street" as 245th Street, 200 45th
      Street, or 240 5th Street.
    tier: PRIMARY
    contested: False
    source: Auto-Formatting dialog box (Dragon for PC help)

### id: 9548565876d4#ad935d2f30

- **section:** 7.4 Numbers and contractions are ambiguous
- **sentence:** Dragon always expands "It's always", since it may mean "It is" or "It has" [W15-C19].
- **cited:**
  - cid: W15-C19
    claim: Dragon always expands ambiguous contractions such as "It's always" regardless of the Expand Contractions setting, because the spoken form could mean
      'It is always' or 'It has always'.
    quote: In situations where your contractions are ambiguous, Dragon always expands the contraction, regardless of this setting. For example, if you say "It's
      always", you might mean "It is always" or "It has always".
    tier: PRIMARY
    contested: False
    source: Auto-Formatting dialog box (Dragon for PC help)

### id: f289c5deb66a#34613e01ac

- **section:** 7.4 Numbers and contractions are ambiguous
- **sentence:** Apple offers a "numeral" command for the next phrase [W15-C03].
- **cited:**
  - cid: W15-C03
    claim: Apple's Mac Dictation has a 'new line' command and a 'numeral' command that formats the next phrase as a number.
    quote: | **Command** | **Result** | | ------------- | ------------------------------------------- | | new line | Starts a new line. | | numeral | Formats
      the next phrase as a number. |
    tier: PRIMARY
    contested: False
    source: Commands for dictating text on Mac - Apple Support

### id: a7592b3f1351#604cf392dd

- **section:** 7.5 How WER is scored
- **sentence:** The Open ASR Leaderboard normalizes text before WER, including numbers ("zero" to "0"), spelling, and filler removal [W7-C16].
- **cited:**
  - cid: W7-C16
    claim: The Open ASR Leaderboard normalizes all text before computing WER, using a pipeline that includes number normalization (e.g., 'zero' to '0'),
      spelling standardization and the removal of filler words.
    quote: we normalize all text prior to computing wer. this normalization removes punctuation and casing, and applies an english text normalization pipeline
      closely following that of whisper [3]. the pipeline includes number normalization (e.g., "zero" to "0"), spelling standardization, and the removal of
      filler words.
    tier: PRIMARY
    contested: False
    source: (Open) ASR Leaderboard: Towards Reproducible and Transparent Multilingual and Long-Form Speech Recognition Evaluation

### id: 661dd991bb23#0370589082

- **section:** 7.5 How WER is scored
- **sentence:** Punctuation, casing and disfluencies (fillers, repetitions, repairs) are removed [W7-C22].
- **cited:**
  - cid: W7-C22
    claim: For the Open ASR Leaderboard's normalized transcriptions, punctuation, casing and disfluencies (fillers, repetitions, repairs) are removed.
    quote: For normalized transcriptions, punctuation and casing is removed, as well as disfluencies such as fillers (*e.g.*, “ah”, “uh”, “um”), repetitions,
      and repairs.
    tier: PRIMARY
    contested: False
    source: (Open) ASR Leaderboard: Towards Reproducible and Transparent Multilingual and Long-Form Speech Recognition Evaluation

### id: fec1d25d0ba5#7b55786822

- **section:** 7.5 How WER is scored
- **sentence:** Whisper's EnglishTextNormalizer drops hmm, mm, mhm, mmm, uh and um [W7-C17] and converts spelled numbers to numerals [W7-C18].
- **cited:**
  - cid: W7-C17
    claim: Whisper's EnglishTextNormalizer sets ignore_patterns to the regex \b(hmm|mm|mhm|mmm|uh|um)\b, matching the filler tokens hmm, mm, mhm, mmm, uh and
      um.
    quote: self.ignore_patterns = r"\b(hmm|mm|mhm|mmm|uh|um)\b"
    tier: PRIMARY
    contested: False
    source: Whisper EnglishTextNormalizer source (whisper/normalizers/english.py)
  - cid: W7-C18
    claim: Whisper's English number normalizer converts spelled-out numbers into Arabic numerals.
    quote: Convert any spelled-out numbers into arabic numbers, while handling:
    tier: PRIMARY
    contested: False
    source: Whisper EnglishTextNormalizer source (whisper/normalizers/english.py)

### id: 2a0cddac43a3#604edaf5d9

- **section:** 7.5 How WER is scored
- **sentence:** Whisper normalization lowered English WER by 5.1 points absolute [W7-C19].
- **cited:**
  - cid: W7-C19
    claim: Applying Whisper's normalization lowered measured English WER by 5.1 points absolute (Finnish 3.2), while Indic languages showed suspicious
      reductions of 21.9 to 152.2 points.
    quote: While the application of Whisper’s normalization results in modest WER improvements for English and Finnish, with an absolute reduction of 5.1% and
      3.2% respectively, Indic languages experience suspicious absolute WER reductions: 21.9% for Hindi, 41.5% for Tamil, and a substantial 152.2% for
      Malayalam.
    tier: PRIMARY
    contested: False
    source: What is lost in Normalization? Exploring Pitfalls in Multilingual ASR Model Evaluations

### id: 1ddc3be34d43#aa38849f75

- **section:** 7.5 How WER is scored
- **sentence:** Multi-reference scoring suggests reported WER over-estimates contentful errors [W7-C20].
- **cited:**
  - cid: W7-C20
    claim: Scoring against multiple references transcribed in opposing styles suggests existing WER reports significantly over-estimate contentful errors of
      state-of-the-art ASR.
    quote: in this work, we attempt to mitigate some of these differences by performing style-agnostic evaluation of asr systems using multiple references
      transcribed under opposing style parameters. as a result, we find that existing wer reports are likely significantly over-estimating the number of
      contentful errors made by state-of-the-art asr systems.
    tier: PRIMARY
    contested: False
    source: Style-agnostic evaluation of ASR using multiple reference transcripts

### id: a1be57b55b68#d832f466dc

- **section:** 7.5 How WER is scored
- **sentence:** Named entities remain a weak spot that hurts comprehension [W7-C21].
- **cited:**
  - cid: W7-C21
    claim: Earnings-21 found ASR accuracy poor for certain named-entity categories, a significant impediment to transcript comprehension.
    quote: Our analysis finds that ASR accuracy for certain NER categories is poor, presenting a significant impediment to transcript comprehension and usage.
    tier: PRIMARY
    contested: False
    source: Earnings-21: A Practical Benchmark for ASR in the Wild

### id: b268d26bb219#ae1bc03edc

- **section:** 7.5 How WER is scored
- **sentence:** The leaderboard authors suggest splitting tasks by whether disfluencies are modeled or verbatim output is required [W7-C23].
- **cited:**
  - cid: W7-C23
    claim: The Open ASR Leaderboard authors suggest separating tasks by whether disfluencies are modeled or verbatim transcription is required, because models
      differ in disfluency handling.
    quote: Additionally, because models vary in how they handle disfluencies, it may be valuable to differentiate tasks based on whether disfluencies are
      explicitly modeled or whether verbatim transcription is required.
    tier: PRIMARY
    contested: False
    source: (Open) ASR Leaderboard: Towards Reproducible and Transparent Multilingual and Long-Form Speech Recognition Evaluation

### id: d2960efdba69#e9ecb98f7a

- **section:** 7.5 How WER is scored
- **sentence:** An off-the-shelf detector on ASR output significantly raised error on fluent words [W7-C25].
- **cited:**
  - cid: W7-C25
    claim: Applying an off-the-shelf disfluency detector to baseline ASR output significantly increased the error rate on fluent words (FER).
    quote: the baseline asr models (without disfluency detection) have the lowest error rate on fluent areas (i.e. fer). however, when we apply the
      "off-the-shelf" disfluency detection model on the output of the baseline asr models, fer significantly increases
    tier: PRIMARY
    contested: False
    source: End-to-End Speech Recognition and Disfluency Removal

### id: 44f0af7ac6a8#a76c937c01

- **section:** 7.5 How WER is scored
- **sentence:** In the pipeline, ASR errors usually caused detection errors [W7-C26].
- **cited:**
  - cid: W7-C26
    claim: In the pipeline system, ASR errors usually caused disfluency detection errors.
    quote: ASR errors usually lead to disfluency detection errors in the pipeline model (see #1-3).
    tier: PRIMARY
    contested: False
    source: End-to-End Speech Recognition and Disfluency Removal

### id: 4d35c62bd2ec#e8cbe25992

- **section:** 7.5 How WER is scored
- **sentence:** Still, E2E fluent-output ASR did slightly worse than ASR plus a specialized detector [W7-C24].
- **cited:**
  - cid: W7-C24
    claim: End-to-end ASR trained to output fluent transcripts learns to drop disfluencies but performs slightly worse than an ASR plus specialized
      disfluency-detector pipeline.
    quote: We show that end-to-end models do learn to directly generate fluent transcripts; however, their performance is slightly worse than a baseline
      pipeline approach consisting of an ASR system and a specialized disfluency detection model.
    tier: PRIMARY
    contested: False
    source: End-to-End Speech Recognition and Disfluency Removal

### id: 49970b431fce#126952d780

- **section:** 7.6 What this means for dictatr
- **sentence:** - **Report two scores.** Keep `wer_normalized.py` (Whisper-style) for model comparisons, and add a formatted score (PC-WER, PuncER, CaseER) on
  punctuated references only, in asrlab and evaldaemon (our recommendation) [W7-C13, W7-C15, W7-C16, W7-C19].
- **cited:**
  - cid: W7-C13
    claim: Cui et al. define Punctuation-only Error Rate (PuncER), Case-only Error Rate (CaseER) and Punctuation-Case-aware WER (PC-WER) to score punctuation
      and casing alongside WER.
    quote: To better assess punctuation and casing performance and standardize error comparisons, we introduce Punctuation-only Error Rate (PuncER), Case-only
      Error Rate (CaseER) and Punctuation-Case-aware WER (PC-WER) alongside the WER.
    tier: PRIMARY
    contested: False
    source: End-to-end Joint Punctuated and Normalized ASR with a Limited Amount of Punctuated Training Data
  - cid: W7-C15
    claim: Tamka's 'formatting errors' metric is WER counting punctuation and capitals, scored only on FLEURS and Earnings-22 because their references are
      punctuated.
    quote: Formatting errors is the same measure counting punctuation and capitals. It is scored only on FLEURS and Earnings-22, whose references are
      punctuated.
    tier: PRIMARY
    contested: False
    source: Tamka speech model benchmark (docs/benchmark.md)
  - cid: W7-C16
    claim: The Open ASR Leaderboard normalizes all text before computing WER, using a pipeline that includes number normalization (e.g., 'zero' to '0'),
      spelling standardization and the removal of filler words.
    quote: we normalize all text prior to computing wer. this normalization removes punctuation and casing, and applies an english text normalization pipeline
      closely following that of whisper [3]. the pipeline includes number normalization (e.g., "zero" to "0"), spelling standardization, and the removal of
      filler words.
    tier: PRIMARY
    contested: False
    source: (Open) ASR Leaderboard: Towards Reproducible and Transparent Multilingual and Long-Form Speech Recognition Evaluation
  - cid: W7-C19
    claim: Applying Whisper's normalization lowered measured English WER by 5.1 points absolute (Finnish 3.2), while Indic languages showed suspicious
      reductions of 21.9 to 152.2 points.
    quote: While the application of Whisper’s normalization results in modest WER improvements for English and Finnish, with an absolute reduction of 5.1% and
      3.2% respectively, Indic languages experience suspicious absolute WER reductions: 21.9% for Hindi, 41.5% for Tamil, and a substantial 152.2% for
      Malayalam.
    tier: PRIMARY
    contested: False
    source: What is lost in Normalization? Exploring Pitfalls in Multilingual ASR Model Evaluations

### id: 2224621b0f9f#36fc5dfd67

- **section:** 7.6 What this means for dictatr
- **sentence:** Risk: normalized WER hides every formatting win or loss below (our recommendation) [W7-C17, W7-C18, W7-C22].
- **cited:**
  - cid: W7-C17
    claim: Whisper's EnglishTextNormalizer sets ignore_patterns to the regex \b(hmm|mm|mhm|mmm|uh|um)\b, matching the filler tokens hmm, mm, mhm, mmm, uh and
      um.
    quote: self.ignore_patterns = r"\b(hmm|mm|mhm|mmm|uh|um)\b"
    tier: PRIMARY
    contested: False
    source: Whisper EnglishTextNormalizer source (whisper/normalizers/english.py)
  - cid: W7-C18
    claim: Whisper's English number normalizer converts spelled-out numbers into Arabic numerals.
    quote: Convert any spelled-out numbers into arabic numbers, while handling:
    tier: PRIMARY
    contested: False
    source: Whisper EnglishTextNormalizer source (whisper/normalizers/english.py)
  - cid: W7-C22
    claim: For the Open ASR Leaderboard's normalized transcriptions, punctuation, casing and disfluencies (fillers, repetitions, repairs) are removed.
    quote: For normalized transcriptions, punctuation and casing is removed, as well as disfluencies such as fillers (*e.g.*, “ah”, “uh”, “um”), repetitions,
      and repairs.
    tier: PRIMARY
    contested: False
    source: (Open) ASR Leaderboard: Towards Reproducible and Transparent Multilingual and Long-Form Speech Recognition Evaluation

### id: 2ba160ae4a3e#e18e811846

- **section:** 7.6 What this means for dictatr
- **sentence:** - **Try WFST ITN via sherpa-onnx `rule_fsts`/`rule_fars`.** Use WeTextProcessing's English FST first (our recommendation) [W7-C06, W7-C07,
  W7-C08].
- **cited:**
  - cid: W7-C06
    claim: WeTextProcessing (Pynini/OpenFst WFST TN and ITN) ships English in its published package, alongside Chinese and Japanese.
    quote: The published package includes Chinese, English, and Japanese.
    tier: PRIMARY
    contested: False
    source: WeTextProcessing: rule-based TN and ITN
  - cid: W7-C07
    claim: sherpa-onnx's streaming ITN example passes rule_fsts to sherpa_onnx.OnlineRecognizer.from_transducer when creating the recognizer.
    quote: return sherpaonnx.onlinerecognizer.fromtransducer( encoder=encoder, decoder=decoder, joiner=joiner, tokens=tokens, debug=true, rulefsts=rulefsts, )
    tier: PRIMARY
    contested: False
    source: sherpa-onnx inverse-text-normalization-online-asr.py example
  - cid: W7-C08
    claim: In sherpa-onnx v1.13.8 the offline recognizer's rule_fsts takes several comma-separated ITN FSTs and rule_fars takes FST archives.
    quote:
    tier: SECONDARY
    contested: False
    source: sherpa-onnx v1.13.8 offline_recognizer.py (rule_fsts/rule_fars docstring)

### id: e0aaf016c8ee#f484d9150a

- **section:** 7.6 What this means for dictatr
- **sentence:** Test: a number/money/date/address set, scored by exact match and by meaning-changing errors such as $23-type swaps (our recommendation) [W7-C27,
  W15-C18, W7-C30].
- **cited:**
  - cid: W7-C27
    claim: ITN errors can be catastrophic when they change meaning, e.g. 'one hundred and twenty three dollars' becoming $23.
    quote: itn is heavily used in mobile spoken assistants and demands very low error rates [5]. further, some errors can be catastrophic if they alter the
      semantics of the input, e.g. "one hundred and twenty three dollars" ! $23, see [5].
    tier: PRIMARY
    contested: False
    source: NeMo Inverse Text Normalization: From Development To Production
  - cid: W15-C18
    claim: Dragon's documentation acknowledges that spoken street addresses are ambiguous for its formatter: 'Two Hundred Forty Fifth Street' could become 245th
      Street, 200 45th Street, or 240 5th Street.
    quote: Some addresses can be hard for Dragon to interpret. For example, Dragon could interpret "Two Hundred Forty Fifth Street" as 245th Street, 200 45th
      Street, or 240 5th Street.
    tier: PRIMARY
    contested: False
    source: Auto-Formatting dialog box (Dragon for PC help)
  - cid: W7-C30
    claim: FluidAudio's number formatter fixed money and dates but also produced wrong output such as '1 of the things', '1.17 1000000000', and dropped an
      'and'.
    quote: It fixed money and dates ("$1,250.", "January 5, 2025") but also wrote "1 of the things", turned "1.17 billion" into "1.17 1000000000", and dropped
      the "and" from "one question and two ideas".
    tier: PRIMARY
    contested: False
    source: Tamka speech model benchmark (docs/benchmark.md)

### id: 932c9dfaed2f#196122c49f

- **section:** 7.6 What this means for dictatr
- **sentence:** Check p90 latency added stays ≤ 100 ms in evaldaemon (our recommendation) [W7-C01].
- **cited:**
  - cid: W7-C01
    claim: Many state-of-the-art ITN systems use hand-written WFST grammars because ITN has extremely low tolerance for unrecoverable errors.
    quote: Many state-of-the-art ITN systems use hand-written weighted finite-state transducer(WFST) grammars since this task has extremely low tolerance to
      unrecoverable errors.
    tier: PRIMARY
    contested: False
    source: NeMo Inverse Text Normalization: From Development To Production

### id: 4e03d9d942ba#136afe521d

- **section:** 7.6 What this means for dictatr
- **sentence:** - **Avoid naive word2number.** It loses badly on decimals (our recommendation) [W7-C04].
- **cited:**
  - cid: W7-C04
    claim: The naive word2number converter scored lower exact match than NeMo ITN on the cleaned dataset: 98.5% on CARDINAL and 78.65% on DECIMAL.
    quote: In general, the exact match scores of *word2number* are lower than those of NeMo ITN, with a exact match of 98.5% for CARDINAL, and 78.65% for
      DECIMAL on the cleaned dataset.
    tier: PRIMARY
    contested: False
    source: NeMo Inverse Text Normalization: From Development To Production

### id: 7729f41aa024#f3159ce19e

- **section:** 7.6 What this means for dictatr
- **sentence:** - **Command layer before ITN.** Match commands on case- and punctuation-normalized tokens, not exact strings; add an "escape" word for literals
  (our recommendation) [W15-C27, W15-C13, W15-C24].
- **cited:**
  - cid: W15-C27
    claim: In Vocalinux, whisper.cpp emits 'New line.' (capitalized, trailing period), which matches none of the exact-match command cases (e.g. text.lower() ==
      "new line").
    quote: whisper.cpp emits `New line.` (capitalized, trailing period), which matches none of the exact-match cases (e.g. `text.lower() == "new line"`).
    tier: PRIMARY
    contested: False
    source: Voice commands "new line" / "new paragraph" inject a stray "." or nothing instead of a line break · Issue #955 · VocaHQ/vocalinux
  - cid: W15-C13
    claim: Talon handles the clash between commands and literal words with an 'escape' prefix: words after 'escape' are typed as text even if they would
      otherwise be a dictation-mode command.
    quote: To dictate words that would otherwise get interpreted as dictation mode commands, you can say `escape` followed by the words you want transcribed,
      such as saying `escape press air` to dictate the text "press air".
    tier: PRIMARY
    contested: False
    source: Basic Usage | Talon Community Wiki
  - cid: W15-C24
    claim: Serenade maps spoken words such as 'dash' to symbols; to get the literal word instead of the symbol, the user can escape it by saying 'escape'.
    quote: If you want to use the literal text representation of a symbol (e.g., the word `dash` rather than the `-` character, you can escape it by saying
      escape.
    tier: PRIMARY
    contested: False
    source: Serenade | Code with voice (docs)

### id: 637ee868292a#c0cf15d963

- **section:** 7.6 What this means for dictatr
- **sentence:** Test with a list of utterances that must be commands and ones that must be literal words; count both error types (our recommendation) [W15-C12].
- **cited:**
  - cid: W15-C12
    claim: In Talon's dictation mode, commands still take precedence: only speech that is not a command is typed as text.
    quote: Enables dictation mode. In dictation mode, anything you say that is not a command is interpreted as text to type.
    tier: PRIMARY
    contested: False
    source: Default commands · Talon

### id: 7b0a4ffef1a8#6ad806b8e0

- **section:** 7.6 What this means for dictatr
- **sentence:** - **Inject newlines as key events, not typed text.** Verify on GTK/X11 and Wayland targets (our recommendation) [W15-C28].
- **cited:**
  - cid: W15-C28
    claim: The Vocalinux reporter found that newlines typed with xdotool type are discarded by GTK applications on X11 (xdotool sends them as the Linefeed
      keysym), so 'new line' produced nothing in GTK targets.
    quote: so every n inside an xdotool type chunk is discarded by any gtk target on x11. that covers both remaining failure modes: - standalone "new line" →
      injecttext("n") → xdotool type 'n' → linefeed → nothing appears;
    tier: PRIMARY
    contested: False
    source: Voice commands "new line" / "new paragraph" inject a stray "." or nothing instead of a line break · Issue #955 · VocaHQ/vocalinux

### id: 9aaa6f0f70c4#aac34a37f9

- **section:** 7.6 What this means for dictatr
- **sentence:** - **Fillers: optional, measured.** A rule that drops um/uh and collapses immediate repeats is cheap; a learned detector can hurt fluent words
  (our recommendation) [W7-C28, W7-C29, W7-C25, W7-C26].
- **cited:**
  - cid: W7-C28
    claim: Tamka runs a cleanup step after Parakeet that removes fillers and collapses immediate repeats, then applies spoken-command rules.
    quote: Tamka runs a cleanup step after Parakeet that removes fillers and collapses immediate repeats, followed by its spoken-command rules.
    tier: PRIMARY
    contested: True
    source: Tamka speech model benchmark (docs/benchmark.md)
  - cid: W7-C29
    claim: Parakeet transcribes verbatim: it keeps 'uh', 'um' and repeats, sometimes spells numbers out, and once invented a currency sign.
    quote: Parakeet writes verbatim. It keeps "uh", "um" and repeats ("at the at the"), sometimes spells numbers out ("seventy percent to one point one seven"),
      and once invented a currency sign.
    tier: PRIMARY
    contested: False
    source: Tamka speech model benchmark (docs/benchmark.md)
  - cid: W7-C25
    claim: Applying an off-the-shelf disfluency detector to baseline ASR output significantly increased the error rate on fluent words (FER).
    quote: the baseline asr models (without disfluency detection) have the lowest error rate on fluent areas (i.e. fer). however, when we apply the
      "off-the-shelf" disfluency detection model on the output of the baseline asr models, fer significantly increases
    tier: PRIMARY
    contested: False
    source: End-to-End Speech Recognition and Disfluency Removal
  - cid: W7-C26
    claim: In the pipeline system, ASR errors usually caused disfluency detection errors.
    quote: ASR errors usually lead to disfluency detection errors in the pipeline model (see #1-3).
    tier: PRIMARY
    contested: False
    source: End-to-End Speech Recognition and Disfluency Removal

### id: baa815cc5a92#e9ecb98f7a

- **section:** 7.6 What this means for dictatr
- **sentence:** Score fluent-word error before and after on asrlab (our recommendation) [W7-C25].
- **cited:**
  - cid: W7-C25
    claim: Applying an off-the-shelf disfluency detector to baseline ASR output significantly increased the error rate on fluent words (FER).
    quote: the baseline asr models (without disfluency detection) have the lowest error rate on fluent areas (i.e. fer). however, when we apply the
      "off-the-shelf" disfluency detection model on the output of the baseline asr models, fer significantly increases
    tier: PRIMARY
    contested: False
    source: End-to-End Speech Recognition and Disfluency Removal

### id: bd0d35c74ff2#c5af8bca8f

- **section:** 7.6 What this means for dictatr
- **sentence:** - **Number mode.** Offer a numeral threshold or "numeral" command rather than guessing everywhere (our recommendation) [W15-C17, W15-C23,
  W15-C03].
- **cited:**
  - cid: W15-C17
    claim: Dragon's number auto-formatting writes numbers as numerals when they are at or above a user-selected threshold and as words when at or below it.
    quote: If selected, Dragon formats numbers: **As numerals** when they are greater than or equal to the value in the drop-down list. For example, "5" when
      you say "five". **As words** when they are less than or equal to the value.
    tier: PRIMARY
    contested: False
    source: Auto-Formatting dialog box (Dragon for PC help)
  - cid: W15-C23
    claim: Dragon offers a Numbers Mode that users switch into before or during dictation to force numbers to come out as numerals rather than words.
    quote: If you frequently dictate numbers that must be in numeral form ("4") rather than text form ("four"), you can switch to Numbers Mode before or during
      your dictation.
    tier: PRIMARY
    contested: False
    source: Dictating numbers (Dragon Professional Group help)
  - cid: W15-C03
    claim: Apple's Mac Dictation has a 'new line' command and a 'numeral' command that formats the next phrase as a number.
    quote: | **Command** | **Result** | | ------------- | ------------------------------------------- | | new line | Starts a new line. | | numeral | Formats
      the next phrase as a number. |
    tier: PRIMARY
    contested: False
    source: Commands for dictating text on Mac - Apple Support

### id: 0b2b7c23531d#90e816ee80

- **section:** 7.6 What this means for dictatr
- **sentence:** - **Do not track capitalization state across cursor moves** without reading context; reset after focus changes (our recommendation) [W15-C16,
  W15-C14].
- **cited:**
  - cid: W15-C16
    claim: Talon's dictation auto-capitalization decides from the commands the user last spoke, so after the cursor is moved elsewhere it keeps capitalizing (or
      not) based on stale state.
    quote: whether the dictation.py file thinks a word should be auto-capitalized depends entirely on the last commands you said- so if you say a command, then
      move the cursor to a different place in the document, the dictation.py command will have no idea that you moved elsewhere in the document and will still
      be capitalizing (or not capitalizing) things based on the things you said
    tier: PRIMARY
    contested: False
    source: Getting Started With Dictation Mode – Ataraxy
  - cid: W15-C14
    claim: Talon's context-sensitive dictation setting can be enabled to improve automatic spacing and capitalization in dictation mode, but it may be slow and
      may not work in some applications because it relies on selecting and copying the text near the cursor.
    quote: to improve automatic spacing and capitalization in dictation mode, you can enable the user.contextsensitivedictation setting. you can enable this
      globally in the settings.talon file, which you can open by saying customize settings. context sensitive dictation may be slow and may not work in some
      applications because it relies on selecting and copying the text near the cursor
    tier: PRIMARY
    contested: False
    source: Basic Usage | Talon Community Wiki

### id: 8089e9fa4c08#17d318f047

- **section:** 7.7 Open questions / [NFD]
- **sentence:** - Whether Parakeet Unified (RNN-T) emits punctuation and casing at useful quality; tamka's notes cover verbatim behavior, not PC-WER [W7-C29].
- **cited:**
  - cid: W7-C29
    claim: Parakeet transcribes verbatim: it keeps 'uh', 'um' and repeats, sometimes spells numbers out, and once invented a currency sign.
    quote: Parakeet writes verbatim. It keeps "uh", "um" and repeats ("at the at the"), sometimes spells numbers out ("seventy percent to one point one seven"),
      and once invented a currency sign.
    tier: PRIMARY
    contested: False
    source: Tamka speech model benchmark (docs/benchmark.md)

### id: 63a3a92babe9#f43d8460c1

- **section:** 7.7 Open questions / [NFD]
- **sentence:** - Per-app formatting benefit (e.g. email vs code): only vendor docs, no measurements [W15-C30].
- **cited:**
  - cid: W15-C30
    claim: Wispr Flow applies formatting styles by app category (Work, Email, Other) on Mac, Windows and Android, and its Email style adds greetings, sign-offs
      and line breaks.
    quote:
    tier: SECONDARY
    contested: False
    source: How to setup Flow Styles

### id: 348bb43eb044#a3e4fa5bdb

- **section:** 8.1 Speech enhancement and noise suppression
- **sentence:** Most single-channel speech enhancement only slightly improves ASR, or degrades it [W8-C01].
- **cited:**
  - cid: W8-C01
    claim: Iwamoto et al. state that most single-channel speech enhancement approaches only slightly improve or even degrade ASR performance.
    quote: Most single-channel SE approaches tend to only slightly improve or even degrade ASR performance
    tier: PRIMARY
    contested: False
    source: How bad are artifacts?: Analyzing the impact of speech enhancement errors on ASR

### id: 174e632da4e1#18e4bd3e68

- **section:** 8.1 Speech enhancement and noise suppression
- **sentence:** Enhancement artifacts, not leftover noise, are identified as the main cause of the degradation [W8-C02].
- **cited:**
  - cid: W8-C02
    claim: Iwamoto et al. experimentally identify the artifact component of speech-enhancement error as the main cause of ASR performance degradation, and find
      that mitigating the artifact can greatly improve ASR performance.
    quote: we experimentally identify the artifact component as the main cause of performance degradation, and we find that mitigating the artifact can greatly
      improve asr performance.
    tier: PRIMARY
    contested: False
    source: How bad are artifacts?: Analyzing the impact of speech enhancement errors on ASR

### id: 8f2c17b3a830#bebb71a086

- **section:** 8.1 Speech enhancement and noise suppression
- **sentence:** In that experiment the unmodified enhanced signal did not beat the raw noisy signal [W8-C03].
- **cited:**
  - cid: W8-C03
    claim: In Iwamoto et al.'s experiment, the unmodified enhanced signals did not improve ASR performance even compared to the unprocessed observed signals.
    quote: From the figure, we confirm that the original enhanced signals do not improve the ASR performance even compared to the observed signals.
    tier: PRIMARY
    contested: False
    source: How bad are artifacts?: Analyzing the impact of speech enhancement errors on ASR

### id: 517efaab1e1e#461eaee8f9

- **section:** 8.1 Speech enhancement and noise suppression
- **sentence:** Mixing some of the observed signal back in (the OA method, ω_obs 0.3–0.8) gave about 20% relative WER improvement on CHiME-3 real recordings
  [W8-C04].
- **cited:**
  - cid: W8-C04
    claim: The OA method gave about 20% relative WER improvement on the CHiME-3 real-recording test set for scaling ω_obs in the range [0.3, 0.8].
    quote: the oa method was not overly sensitive to the value of ωobsomega{text{obs}}, since it could provide about 20 % relative wer improvement for scaling
      ωobsomega{text{obs}} in the range of [0.3, 0.8] on the popular chime-3 real-recording test set.
    tier: PRIMARY
    contested: False
    source: How bad are artifacts?: Analyzing the impact of speech enhancement errors on ASR

### id: c77386584dda#e83aae07e5

- **section:** 8.1 Speech enhancement and noise suppression
- **sentence:** Distortion and artifacts from enhancement often significantly degrade ASR rates [W8-C09], and small enhancement models often cannot reach
  sufficient quality [W8-C10].
- **cited:**
  - cid: W8-C09
    claim: Braun and Gamper state that the speech distortion and artifacts introduced by speech enhancement greatly harm quality and intelligibility and often
      significantly degrade ASR rates.
    quote: furthermore, the introduced speech distortion and artifacts greatly harm speech quality and intelligibility, and often significantly degrade
      automatic speech recognition (asr) rates.
    tier: PRIMARY
    contested: False
    source: Effect of noise suppression losses on speech distortion and ASR performance
  - cid: W8-C10
    claim: Braun and Gamper report that enhancement quality scales with model size and small models often cannot reach sufficient quality.
    quote: However, the speech quality scales directly with the model size, and small models are often still unable to achieve sufficient quality.
    tier: PRIMARY
    contested: False
    source: Effect of noise suppression losses on speech distortion and ASR performance

### id: c91ef4ace920#5219d10533

- **section:** 8.1 Speech enhancement and noise suppression
- **sentence:** Unenhanced noisy audio had lower semWER than enhanced audio in all 40 model-by-condition configurations, with increases of 1.1 to 46.6 points
  (contested) [W8-C05].
- **cited:**
  - cid: W8-C05
    claim: Chondhekar et al. found unenhanced noisy audio had lower semWER than enhanced audio in all 40 tested model-by-condition configurations, with absolute
      semWER increases from 1.1% to 46.6%.
    quote: original noisy audio achieves lower semwer than enhanced audio in all 40 tested configurations (4 models ×times 10 conditions), with degradations
      ranging from 1.1% to 46.6% absolute semwer increase.
    tier: PRIMARY
    contested: True
    source: When De-noising Hurts: A Systematic Study of Speech Enhancement Effects on Modern Medical ASR Systems

### id: e80f4ac14cc5#24ed20c697

- **section:** 8.1 Speech enhancement and noise suppression
- **sentence:** Under Gaussian noise at amplitude 0.017, Parakeet went from 15.58% to 27.48% semWER, and Whisper from 16.19% to 51.11% [W8-C06].
- **cited:**
  - cid: W8-C06
    claim: In 'When De-noising Hurts', Gaussian noise at amplitude 0.017 produced the most dramatic degradation: Parakeet's semWER rose from 15.58% to 27.48%
      and Whisper's from 16.19% to 51.11%.
    quote: Gaussian Noise: This condition produces the most dramatic degradation. At amplitude 0.017, Whisper’s semWER increases from 16.19% to 51.11%, while
      Gemini shows an even more severe degradation from 11.2% to 57.77%. Parakeet also experiences a significant rise from 15.58% to 27.48%.
    tier: PRIMARY
    contested: False
    source: When De-noising Hurts: A Systematic Study of Speech Enhancement Effects on Modern Medical ASR Systems

### id: 5dd252d26c9e#573acd8d13

- **section:** 8.1 Speech enhancement and noise suppression
- **sentence:** For short noise bursts at 10 dB SNR, Parakeet went from 10.05% to 13.29%, and the paper found no benefit from enhancement at any SNR for short
  noise [W8-C07].
- **cited:**
  - cid: W8-C07
    claim: In 'When De-noising Hurts', transient short-noise bursts at 10 dB SNR took Parakeet's semWER from 10.05% to 13.29% (Whisper 8.0% to 17.68%), and the
      paper says enhancement provides no benefit at any SNR level for short noise.
    quote: Short Noise: Transient noise bursts show similar patterns. At SNR 10dB, Whisper’s semWER increases from 8.0% to 17.68%. Parakeet: 10.05% to 13.29%.
      Gemini: 6.42% to 9.52%. Parrotlet-a: 3.49% to 6.88%. Enhancement provides no benefit at any SNR level for short noise.
    tier: PRIMARY
    contested: False
    source: When De-noising Hurts: A Systematic Study of Speech Enhancement Effects on Modern Medical ASR Systems

### id: 7cc39d37d280#a3b5a08b61

- **section:** 8.1 Speech enhancement and noise suppression
- **sentence:** The authors note that OS-managed capture pipelines often apply noise suppression or echo cancellation by default [W8-C08].
- **cited:**
  - cid: W8-C08
    claim: Chondhekar et al. note that their deployments, mostly on non-mobile single-microphone devices, capture audio through an OS-managed pipeline that
      often applies noise suppression or echo cancellation by default.
    quote: with the majority being done on non-mobile devices having typically a single microphone. the audio is captured through an operating system (os)
      managed audio pipeline, which often applies signal processing such as noise suppression or echo cancellation by default.
    tier: PRIMARY
    contested: False
    source: When De-noising Hurts: A Systematic Study of Speech Enhancement Effects on Modern Medical ASR Systems

### id: c1b068fea675#a3b5a08b61

- **section:** 8.1 Speech enhancement and noise suppression
- **sentence:** That describes dictatr's PipeWire WebRTC chain (inferred) [W8-C08].
- **cited:**
  - cid: W8-C08
    claim: Chondhekar et al. note that their deployments, mostly on non-mobile single-microphone devices, capture audio through an OS-managed pipeline that
      often applies noise suppression or echo cancellation by default.
    quote: with the majority being done on non-mobile devices having typically a single microphone. the audio is captured through an operating system (os)
      managed audio pipeline, which often applies signal processing such as noise suppression or echo cancellation by default.
    tier: PRIMARY
    contested: False
    source: When De-noising Hurts: A Systematic Study of Speech Enhancement Effects on Modern Medical ASR Systems

### id: d0b2a40fdb9a#666fbb0e8e

- **section:** 8.1 Speech enhancement and noise suppression
- **sentence:** Denoising tended to help wav2vec2 under noise but was neutral to slightly adverse for faster-whisper [W8-C11].
- **cited:**
  - cid: W8-C11
    claim: In Sapeha et al.'s pipeline study, denoising tended to help wav2vec2 under noise but was neutral to slightly adverse for faster-whisper, and VAD
      effects were negligible on GTA but detectable on AMI.
    quote: denoising tended to benefit wav2vec2 under noisy conditions while being neutral to slightly adverse for faster-whisper, and VAD effects were
      dataset-dependent (negligible on GTA, but statistically detectable on AMI).
    tier: PRIMARY
    contested: False
    source: A Comparative Study of Noise Effects, VAD, and ASR Methods in Speech Recognition

### id: 79955de297e7#f962a71ce4

- **section:** 8.1 Speech enhancement and noise suppression
- **sentence:** Its benefit was mainly for wav2vec2 at low SNR (contested) [W8-C13].
- **cited:**
  - cid: W8-C13
    claim: In Sapeha et al.'s study, noise suppression primarily benefited wav2vec2, especially at low SNR, while its effect on faster-whisper was small.
    quote: As on AMI, NS primarily benefits wav2vec2 (especially at low SNR), while its effect on faster-whisper is small.
    tier: PRIMARY
    contested: True
    source: A Comparative Study of Noise Effects, VAD, and ASR Methods in Speech Recognition

### id: 0833004a3ec7#fd421bced1

- **section:** 8.1 Speech enhancement and noise suppression
- **sentence:** With FRCRN on VoiceBank+DEMAND, Whisper did best under weak correction (6.44 to 5.57 WER at alpha 0.25) and went back to 6.46 at full
  correction. wav2vec2 improved from 17.13 to 10.20 (contested) [W8-C14].
- **cited:**
  - cid: W8-C14
    claim: With FRCRN on VoiceBank+DEMAND, Whisper's WER was best under weak mask-magnitude correction (6.44 to 5.57 at alpha .25) and returned to 6.46 at full
      correction, while wav2vec2 improved from 17.13 to 10.20 near full correction.
    quote: On VoiceBank+DEMAND with FRCRN, wav2vec2.0 improves from 17.13 to 10.20 WER near full magnitude correction ($\alpha=.85$), while Whisper reaches its
      best WER under much weaker correction, improving from 6.44 to 5.57 at $\alpha=.25$ and returning to 6.46 at full magnitude.
    tier: PRIMARY
    contested: True
    source: Where Speech Enhancement Hurts Recognition: An Inference Time Polar Projection Diagnosis

### id: bdfa72b9c9b8#37c0f6d60e

- **section:** 8.1 Speech enhancement and noise suppression
- **sentence:** For faster-whisper, DeepFilterNet and VAD gave no consistent WER gain and may add runtime [W8-C12].
- **cited:**
  - cid: W8-C12
    claim: Sapeha et al. conclude that for faster-whisper DeepFilterNet and VAD do not yield consistent WER gains and may increase runtime, so unnecessary
      preprocessing should be avoided.
    quote: As a practical guideline, the best accuracy-first configuration is obtained by selecting faster-whisper and avoiding unnecessary preprocessing
      stages: DeepFilterNet and VAD do not yield consistent WER gains for faster-whisper and may increase runtime.
    tier: PRIMARY
    contested: False
    source: A Comparative Study of Noise Effects, VAD, and ASR Methods in Speech Recognition

### id: fb7cd77eee42#107ca39889

- **section:** 8.1 Speech enhancement and noise suppression
- **sentence:** They reach about 30–35% at 0 dB, with a sharp cliff only below −10 dB [W8-C15].
- **cited:**
  - cid: W8-C15
    claim: In Katkov et al.'s noise benchmark, large models (Fast-Conformer, Conformer-Transducer, Whisper-Large-v3) stay below 25% WER down to 10 dB SNR,
      around 30-35% at 0 dB, with a marked cliff only below -10 dB.
    quote: All large-capacity models—Fast-Conformer, Conformer-Transducer, and Whisper-Large-v3—stay below 25 % WER down to 10 dB and hover around 30–35 % even
      at 0 dB. A marked quality cliff appears only after the SNR drops past –10 dB
    tier: PRIMARY
    contested: False
    source: Speech recognition in adverse conditions: synthetic transformations and real environmental noise

### id: 4a78920963d3#93af006f06

- **section:** 8.1 Speech enhancement and noise suppression
- **sentence:** In extreme noise, Conformer models fail by producing empty or near-empty output [W8-C16].
- **cited:**
  - cid: W8-C16
    claim: In extreme noise, Conformer-based models tended to fail through empty or near-empty outputs, while Whisper Base produced long repetitive hallucinated
      hypotheses.
    quote: In extreme noise regimes, Whisper Base frequently entered hallucination-dominated failure modes, producing excessively long and repetitive
      hypotheses, whereas Conformer-based models tended to fail more consistently through empty or near-empty outputs.
    tier: PRIMARY
    contested: False
    source: Speech recognition in adverse conditions: synthetic transformations and real environmental noise

### id: 14c2296f9bf9#5e87082474

- **section:** 8.2 Level, AGC, clipping, device and codec
- **sentence:** Clipping cannot be fully restored, so avoiding it at capture is better than repairing it [W8-C18].
- **cited:**
  - cid: W8-C18
    claim: Clipping cannot be perfectly restored, so avoiding it at capture is preferable to repairing it.
    quote: Clipping distorts the signal in a way that cannot be perfectly restored. ... It is therefore preferable to avoid clipping in the first place.
    tier: PRIMARY
    contested: False
    source: Restoration of Clipped Signals with Application to Speech Recognition

