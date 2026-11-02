## 7. Formatting, spoken commands, ITN and how WER is scored

### 7.1 Inverse text normalization (ITN): rules, not neural

Many state-of-the-art ITN systems use hand-written WFST grammars, because ITN tolerates almost no unrecoverable errors [W7-C01]. The risk is real: an ITN error can change meaning, e.g. "one hundred and twenty three dollars" becoming $23 [W7-C27]. Most NeMo ITN failures come from context (is "two pounds" weight or money?) or from the long tail of special cases [W7-C03]. On full sentences of the Google text normalization test data, NeMo ITN scores 12.7% WER against 0.9% for a neural model with covering grammars; the authors say the two numbers are not comparable [W7-C02]. A naive word2number converter scored lower exact match than NeMo ITN on the cleaned data: 98.5% on CARDINAL and 78.65% on DECIMAL [W7-C04].

Tooling exists. Pynini writes WFST grammars on OpenFst and exports them as FAR files [W7-C05]. WeTextProcessing (Pynini/OpenFst) ships English TN and ITN in its published package [W7-C06]. sherpa-onnx 1.13.8's Go offline recognizer config has rule FST/FAR fields [L1-C15]. sherpa-onnx's streaming (online) ITN example passes `rule_fsts` when building the online transducer recognizer [W7-C07]. In sherpa-onnx v1.13.8 the offline recognizer takes several comma-separated FSTs in `rule_fsts` and archives in `rule_fars` (secondary) [W7-C08]. Because these are recognizer config fields, ITN would run inside sherpa-onnx, before dictatr's Go code sees the text (inferred) [L1-C15].

Number formatters fail in visible ways. In the tamka benchmark, FluidAudio's formatter fixed money and dates but also wrote "1 of the things" and "1.17 1000000000", and dropped an "and" [W7-C30]. Parakeet itself is verbatim: it keeps "uh", "um" and repeats, sometimes spells numbers out, and once invented a currency sign [W7-C29].

### 7.2 Punctuation and capitalization

A post-hoc punctuation and case model adds size and inference time, and it has no acoustic cues [W7-C10]. Cui et al. found an end-to-end punctuated transducer (2-Decoder) cut punctuation-case-aware WER by up to 24% relative, 11.70% to 8.85%, against a cascade [W7-C09]. Their conditioned-predictor model ran at RTF 0.44 versus 0.79 for the cascade [W7-C11]. E2E punctuated models are reported to recognize words less accurately than equal-sized normalized models (hearsay) [W7-C12]. These results concern models we cannot swap; dictatr's model is fixed (inferred) [W7-C09].

Metrics exist to score this separately: PuncER, CaseER and PC-WER [W7-C13]. Tamka's "formatting errors" metric is WER including punctuation and capitals, run only on FLEURS and Earnings-22, whose references are punctuated [W7-C15]. In that benchmark, Granite Speech 2B with keywords often dropped punctuation and capitals entirely [W7-C14].

### 7.3 Spoken commands vs literal words

| Product | Mechanism | Claims |
|---|---|---|
| Apple Mac Dictation | Format, punctuation, capital and symbol commands always live; adds some punctuation automatically; "new line", "numeral" | W15-C01, W15-C02, W15-C03 |
| Apple Voice Control | When on, replaces standard Dictation | W15-C04 |
| Windows voice typing | User-set wait before running a command; "start spelling" mode for letters, symbols, ICAO words; Fluid dictation uses on-device small LMs for grammar, punctuation, fillers (Copilot+ PCs) | W15-C05, W15-C06, W15-C07 |
| Gboard | Spoken punctuation, not in every language | W15-C08 |
| Dragon | Auto commas/periods off by default, pause-based; number threshold; Numbers Mode; prompts when user edits formatted text | W15-C20, W15-C17, W15-C23, W15-C22 |
| Talon | Commands win in dictation mode; "escape" prefix types the words literally; formatters ("snake hello world" → hello_world); app/window-specific command sets | W15-C12, W15-C13, W15-C09, W15-C11 |
| Serenade | "escape" for literal "dash"; Command Mode default; identifiers formatted from names in scope | W15-C24, W15-C26, W15-C25 |

The common pattern for literal words is an explicit escape word [W15-C13, W15-C24] or a separate mode [W15-C06, W15-C23, W15-C26]. Timing matters too. Windows exposes a command delay setting [W15-C05]. An Apple user reports that pausing too long before "period" yields the word, not the mark (secondary, contested) [W15-C29]. Dragon has an option so formatting survives a mid-phrase pause [W15-C21].

Talon's prose formatters keep hyphens and apostrophes; code formatters strip punctuation to make a valid identifier [W15-C10]. A community blog reports that Talon's dictation mode tracks a spoken sentence-ending mark and then spaces and capitalizes the next phrase [W15-C15], but that this state comes from the last spoken commands, so it goes stale when the cursor moves [W15-C16]. Talon's context-sensitive option reads text near the cursor by select-and-copy; it may be slow and fail in some apps [W15-C14]. Wispr Flow applies styles per app category, and its Email style adds greetings, sign-offs and line breaks (secondary) [W15-C30].

Failure modes in a Linux tool: Vocalinux matched commands with exact lowercase strings, but whisper.cpp emitted "New line." and nothing matched [W15-C27]. In one user's issue report, newlines sent by `xdotool type` were dropped by GTK apps on X11 [W15-C28]. Tamka runs filler removal and repeat collapsing after Parakeet, then command rules (contested) [W7-C28].

### 7.4 Numbers and contractions are ambiguous

Dragon writes numbers as numerals at or above a user threshold, else as words [W15-C17]. Its docs admit "Two Hundred Forty Fifth Street" could be 245th Street, 200 45th Street or 240 5th Street [W15-C18]. Dragon always expands "It's always", since it may mean "It is" or "It has" [W15-C19]. Apple offers a "numeral" command for the next phrase [W15-C03].

### 7.5 How WER is scored

The Open ASR Leaderboard normalizes text before WER, including numbers ("zero" to "0"), spelling, and filler removal [W7-C16]. In its normalized reference transcriptions, punctuation, casing and disfluencies (fillers, repetitions, repairs) are removed [W7-C22]. Whisper's EnglishTextNormalizer drops hmm, mm, mhm, mmm, uh and um [W7-C17] and converts spelled numbers to numerals [W7-C18]. It does not remove repetitions or repairs, so output that removes them is scored as deletions against verbatim references unless those references are disfluency-cleaned (inferred) [W7-C17, W7-C22]. Whisper normalization lowered English WER by 5.1 points absolute [W7-C19]. Multi-reference scoring suggests reported WER over-estimates contentful errors [W7-C20]. On Earnings-21, ASR accuracy was poor for certain named-entity categories, which the authors call a significant impediment to transcript comprehension [W7-C21]. The leaderboard authors suggest splitting tasks by whether disfluencies are modeled or verbatim output is required [W7-C23].

dictatr's own baseline has three figures, depending on the scorer. The L1 error census, which uses Whisper's English normalizer without merging compounds [L1-C47], gives 4.93% (106 errors over 2,152 words on the 24 read dictations) [L1-C01]. dictatr's GPU benchmark, whose WER figures use "whisper" normalization [L1-C50], gives 4.37% on the levelled production stream with sherpa-onnx int8 [L1-C39]. Plain WER after audio normalization, scored with `wer_normalized.py`, is 5.65% [L1-C09]. `wer_normalized.py` already computes a paired bootstrap interval on WER differences [L1-C43]. The 24 dictations [L1-C01] are read FLEURS sentences [L1-C44], so they overlap FLEURS; that they contain little formatting (numbers, commands) and do not reflect the user's own vocabulary or spontaneous speech is our inference (inferred).

Disfluency removal has a cost. An off-the-shelf detector on ASR output significantly raised error on fluent words [W7-C25]. In the pipeline, ASR errors usually caused detection errors [W7-C26]. Still, E2E fluent-output ASR did slightly worse than ASR plus a specialized detector [W7-C24].

### 7.6 What this means for dictatr

- **Report two scores.** Keep `wer_normalized.py` (Whisper-style, with its existing paired bootstrap) for model comparisons [L1-C43, L1-C49], and add a formatted score (PC-WER, PuncER, CaseER) on punctuated references only, in asrlab and evaldaemon (our recommendation) [W7-C13, W7-C15, W7-C16, W7-C19]. Always state which scorer a WER came from (our recommendation): 4.93% census with Whisper normalization and no compound merging [L1-C47, L1-C01], 4.37% from the GPU benchmark's "whisper" normalization [L1-C50, L1-C39], 5.65% plain WER scored with `wer_normalized.py` [L1-C09]. Cost: low; scoring is offline and adds no runtime latency. Risk: normalized WER hides every formatting win or loss below (our recommendation) [W7-C17, W7-C18, W7-C22]. A formatted set should be new: the 24 dictations [L1-C01] are read FLEURS sentences [L1-C44], which likely have little to format (inferred; our recommendation).
- **Command layer on the decoder's text, ITN last.** Match commands on case- and punctuation-normalized tokens, not exact strings; add an "escape" word for literals (our recommendation) [W15-C27, W15-C13, W15-C24]. Test with a list of utterances that must be commands and ones that must be literal words; count both error types (our recommendation) [W15-C12]. Cost: low, pure Go string work, far below 100 ms (inferred).
- **Try WFST ITN, as one of two mechanisms.** Option (a): sherpa-onnx `rule_fsts`/`rule_fars` [L1-C15] (secondary) [W7-C08], starting from WeTextProcessing's English ITN [W7-C06] (our recommendation). With this option, ITN runs inside the recognizer before Go sees the text, so commands would see ITN output; the offline path's handling of tokens and log-probs under ITN is not in this pack, so re-check any token→word confidence mapping with ITN on (inferred) [L1-C15, L1-C20]. Option (b): apply rule-based formatting in Go after the command layer, which keeps commands and confidence on raw decoder output (our recommendation). Whether WeTextProcessing's English ITN loads as a sherpa-onnx rule FST is unverified [NFD]. Test either option on a number/money/date/address set, scored by exact match and by meaning-changing errors such as $23-type swaps (our recommendation) [W7-C27, W15-C18, W7-C30]. Accept only with ≤ 100 ms added p90 and ≤ ~300 MB added RSS in evaldaemon (our recommendation).
- **Avoid naive word2number.** It scored 78.65% exact match on DECIMAL, below NeMo ITN (our recommendation) [W7-C04].
- **Inject newlines as key events, not typed text.** The evidence is one user's issue report on GTK/X11; verify on GTK/X11 and Wayland targets (our recommendation) [W15-C28].
- **Fillers: measure what ships.** dictatr already removes fillers by default [L1-C30], after custom words and before the optional LLM polish [L1-C27]; this is not new work. Score raw vs cleaned output with fillers in and out of the reference, and remember that `wer_normalized.py`'s "whisper" mode uses Whisper's English normalizer [L1-C49], which drops only listed fillers (hmm, mm, mhm, mmm, uh, um) [W7-C17]. Add repeat collapsing (as tamka does, contested [W7-C28]) only if it wins on a set that contains legitimate repeats such as "had had" (our recommendation). Be cautious with an off-the-shelf disfluency detector on ASR output (our recommendation): in one study it significantly raised fluent-word error [W7-C25], and in the pipeline ASR errors usually led to detection errors [W7-C26]. Measuring fluent-word error needs disfluency-annotated references, which dictatr's sets are not shown to have (inferred). The LLM polish is an external endpoint call [L1-C31] whose request allows up to a 12 s timeout [L1-C32]; its actual latency is unmeasured [NFD], so do not count it as the filler mechanism inside the run brief's 100 ms added-p90 bar [L1-C48] (our recommendation).
- **Number mode.** Offer a numeral threshold or "numeral" command rather than guessing everywhere (our recommendation) [W15-C17, W15-C23, W15-C03].
- **Do not track capitalization state across cursor moves** without reading context; reset after focus changes (our recommendation). The source for stale state is a community blog [W15-C16]; context reading by select-and-copy may be slow or fail in some apps [W15-C14].

### 7.7 Open questions / [NFD]

- Latency and memory of WeTextProcessing English FSTs inside sherpa-onnx on dictatr hardware: [NFD].
- Whether WeTextProcessing's English ITN loads as a single sherpa-onnx rule FST, and whether ITN changes the offline result's tokens/log-probs: [NFD].
- Accuracy of any punctuation/case restoration model compatible with Parakeet Unified output under the 100 ms / 300 MB budget: [NFD].
- Whether Parakeet Unified (RNN-T) emits punctuation and casing at useful quality; tamka's notes cover verbatim behavior, not PC-WER [W7-C29].
- Command false-trigger rates for pause-based vs escape-based designs: [NFD].
- Per-app formatting benefit (e.g. email vs code): only vendor docs, no measurements [W15-C30].
