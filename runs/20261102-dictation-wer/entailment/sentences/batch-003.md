# Entailment batch batch-003: sentences mode, rubric v4
This view has 863 lines and 50 items. The file reader shows at most 300 lines per call: read every line, paging with ranges such as `:301-600`, before writing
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
Write one JSON row per item to verdicts/<JUDGE>/batch-003.jsonl, with the label under the key "verdict": {"id": "<item id>", "verdict": "<label>", "reason":
"<one sentence>"} plus any fields the rubric adds.

## Items

### id: c373782291a6#e68c2a5c20

- **section:** 3.6 Decode-time biasing
- **sentence:** Growing lists shrink gains [W1-C20].
- **cited:**
  - cid: W1-C20
    claim: In Le et al., the B-WER gain of DB-RNNT over baseline B1 shrank progressively as the biasing list grew, and WFST shallow fusion showed a similar
      trend to a much lesser extent.
    quote: db-rnnt is also quite sensitive to the size of the biasing list, where the b-wer improvement compared to the baseline b1 gets progressively smaller
      as the biasing list gets larger. wfst shallow fusion exhibits a similar trend but to a much lesser extent.
    tier: PRIMARY
    contested: False
    source: Contextualized Streaming End-to-End Speech Recognition with Trie-Based Deep Biasing and Shallow Fusion

### id: 4795b492ee61#3d8275364e

- **section:** 3.6 Decode-time biasing
- **sentence:** In TurboBias, more distractors moved F-score 81.1% → 78.4% and WER 9.86% → 11.42%, still beating no boosting (12.83%) [W1-C23].
- **cited:**
  - cid: W1-C23
    claim: In TurboBias's list-size robustness test, key-phrase F-score fell from 81.1% to 78.4% and WER rose from 9.86% to 11.42% due to additional false
      accepts, though both stayed better than the no-boosting baseline (44.2% F-score, 12.83% WER).
    quote: Recognition accuracy has deteriorated from 81.1% to 78.4% F-score (gradient circles) and from 9.86% to 11.42% WER (purple plot) due to additional
      false accepts, but remains noticeably better than the baseline (44.2% F-score and 12.83% WER).
    tier: PRIMARY
    contested: False
    source: TurboBias: Universal ASR Context-Biasing powered by GPU-accelerated Phrase-Boosting Tree

### id: 722c5b8dc240#f1746424a1

- **section:** 3.6 Decode-time biasing
- **sentence:** Vendors warn that stronger boosts insert unspoken words [W14-C17, W14-C20].
- **cited:**
  - cid: W14-C17
    claim: Deepgram warns that the higher a keyword intensifier is set, the more likely the model predicts the keyword when it was not said.
    quote: There is no upper limit on intensifiers. However, the higher the intensifier is set, the more likely it is that the model will inaccurately predict
      the keyword when it has not been said.
    tier: PRIMARY
    contested: False
    source: Keywords - Deepgram Docs
  - cid: W14-C20
    claim: Google states that boost can increase false positives, where the boosted word or phrase appears in the transcript although it was not in the audio.
    quote: However, boost can also increase the likelihood of false positives; that is, cases where the word or phrase appears in the transcription even though
      it didn't occur in the audio.
    tier: PRIMARY
    contested: False
    source: Model adaptation - Cloud Speech-to-Text

### id: 432ed0aacbf2#6115fd226a

- **section:** 3.6 Decode-time biasing
- **sentence:** AssemblyAI advises starting with no keyterms (secondary) [W14-C27].
- **cited:**
  - cid: W14-C27
    claim: AssemblyAI recommends starting with no keyterms and warns that many terms, or common terms well represented in training data, can lead to
      overcorrections and hallucinations.
    quote:
    tier: SECONDARY
    contested: False
    source: Prompting and Keyterms - AssemblyAI Docs

### id: b2ea88d11602#eddb333f0b

- **section:** 3.6 Decode-time biasing
- **sentence:** Deepgram advises 20–50 terms [W14-C14].
- **cited:**
  - cid: W14-C14
    claim: Deepgram advises staying well under its 500-token keyterm limit and focusing on the 20-50 most important terms.
    quote: Stay well under the 500 token limit; focus on the most important 20-50 terms
    tier: PRIMARY
    contested: False
    source: Keyterm Prompting - Deepgram Docs

### id: ee08e142a962#ef3c60bfee

- **section:** 3.6 Decode-time biasing
- **sentence:** Microsoft caps lists at 2,000 [W14-C07].
- **cited:**
  - cid: W14-C07
    claim: Microsoft says a phrase list should not exceed 2,000 phrases and that a longer phrase list impacts quality and latency.
    quote: If you need to use a large list of phrases, a phrase list shouldn't have more than 2,000 phrases. Note that a longer phrase list will impact quality
      and latency.
    tier: PRIMARY
    contested: False
    source: Improve recognition accuracy with phrase list

### id: 487e8e0e981c#6f62475e0c

- **section:** 3.6 Decode-time biasing
- **sentence:** Unbiased-word WER barely moved in Le et al. [W1-C04].
- **cited:**
  - cid: W1-C04
    claim: Le et al. (2021) report that all of their proposed biasing techniques incurred minimal degradation of unbiased-word WER (U-WER) on the LibriSpeech
      biasing benchmark.
    quote: 5 results and discussion 5.1 librispeech results as shown in table 1, all of our proposed biasing techniques incur minimal degradation on u-wer, thus
      we focus exclusively on b-wer in the analysis.
    tier: PRIMARY
    contested: False
    source: Contextualized Streaming End-to-End Speech Recognition with Trie-Based Deep Biasing and Shallow Fusion

### id: be1fbe8cf0d6#6e77f790a5

- **section:** 3.6 Decode-time biasing
- **sentence:** Bias-list sources: synthetic rare words plus 500 distractors halved rare-word WER [W1-C05].
- **cited:**
  - cid: W1-C05
    claim: In ConEC's icefall baseline, simple shallow fusion with a synthesized context (all reference rare words plus 500 distractors per utterance) cut
      rare-word WER by 50% without harming common-word WER.
    quote: Simple shallow fusion method with the synthesized context consisting of all rare words in the reference transcription combined with 500 distractors
      for each utterance, remarkably reduces the rare words WERby50%withoutharmingcommonwordsWER.
    tier: PRIMARY
    contested: False
    source: ConEC: Earnings Call Dataset with Real-world Contexts for Benchmarking Contextual Speech Recognition

### id: 1b1df84d6f36#4e4a59182c

- **section:** 3.6 Decode-time biasing
- **sentence:** Real-world contexts raised common-word WER [W1-C26].
- **cited:**
  - cid: W1-C26
    claim: On ConEC, biasing with the real-world contexts raised common-word and non-entity WERs, which the authors take as evidence that such contexts are
      noisier.
    quote: On the other hand, common words and non-entity words have higher WERs, which indicates such real-world contexts are noisier.
    tier: PRIMARY
    contested: False
    source: ConEC: Earnings Call Dataset with Real-world Contexts for Benchmarking Contextual Speech Recognition

### id: aa096d6d1525#3e99ec0df3

- **section:** 3.6 Decode-time biasing
- **sentence:** Participant names gave the best entity coverage [W1-C27].
- **cited:**
  - cid: W1-C27
    claim: In ConEC, PERSON and ORG entity coverage was highest once participant names and affiliations were included; slides and earnings releases alone
      covered only 30% (PERSON) and 56% (ORG).
    quote: From Table 1, PERSON and ORG have the highest coverage after including names and affiliation information. Otherwise, the coverage is only 30% and 56%
      for PERSON and ORG from the slides and earnings releases.
    tier: PRIMARY
    contested: False
    source: ConEC: Earnings Call Dataset with Real-world Contexts for Benchmarking Contextual Speech Recognition

### id: 094711027c73#4b37e10e95

- **section:** 3.6 Decode-time biasing
- **sentence:** Wispr Flow uses on-screen names [W1-C28].
- **cited:**
  - cid: W1-C28
    claim: Wispr Flow uses names and context visible on screen, such as email recipients, to recognize proper nouns and preserve their capitalization.
    quote: Flow uses names and context visible on screen, such as email recipients, to recognize proper nouns and preserve capitalization.
    tier: PRIMARY
    contested: False
    source: Context Awareness | Wispr Flow Help Center

### id: ec427fcfe4fd#fc629fc992

- **section:** 3.6 Decode-time biasing
- **sentence:** It auto-learns from user edits, skipping common words and famous names [W1-C29, W1-C30].
- **cited:**
  - cid: W1-C29
    claim: On Mac and Windows, Wispr Flow automatically adds corrected words to the personal dictionary only when 'auto-learn words' is on and the user edits
      the dictated text.
    quote: words flow learns on its own on mac and windows, flow adds corrected words to your personal dictionary automatically only when "auto-learn words" is
      on and you change the dictated text; with the setting off, nothing is learned.
    tier: PRIMARY
    contested: False
    source: Teach Flow your words with the dictionary | Wispr Flow Help Center
  - cid: W1-C30
    claim: Wispr Flow's auto-learning skips everyday words, very common names, globally famous names and everyday acronyms.
    quote: edit or delete an auto-learned entry like any other. skipped: file names and paths, web addresses and domains, partial email addresses, code symbols,
      keys, hashes, ids, numbers, dates, markdown, emoji, everyday words, very common names such as john, sarah, or mike, globally famous names, and everyday
      acronyms such as pdf, ceo, or asap.
    tier: PRIMARY
    contested: False
    source: Teach Flow your words with the dictionary | Wispr Flow Help Center

### id: 1860cbdb15dd#1c7d1564fd

- **section:** 3.6 Decode-time biasing
- **sentence:** Dragon promotes temporary words once used [W14-C25].
- **cited:**
  - cid: W14-C25
    claim: Dragon adds new words found in an original email as temporary vocabulary words and promotes them to regular words if the user sends an email using
      them.
    quote: Dragon finds new words from the original email and adds them as temporary words to the Active Vocabulary. Then, if you send an email using any
      temporary words, they are added as regular words.
    tier: PRIMARY
    contested: False
    source: Vocabulary Editor dialog box - Dragon Professional Group help

### id: dfbfe05e11b2#bdff86f4af

- **section:** 3.7 What this means for dictatr
- **sentence:** Do not ship sherpa-onnx hotwords on Parakeet now (our recommendation) [L1-C07, L1-C24, L1-C25, W1-C16].
- **cited:**
  - cid: L1-C07
    claim: In dictatr's experiments, modified beam search on decode windows scored 12.06% WER against 10.28% for greedy decoding with the same window options.
    quote: `pv-beam`: modified beam search on windows, 12.06% against 10.28% greedy in `pc-3,20,0.6,1.0`.
    tier: PRIMARY
    contested: False
    source: dictatr experiments/README.md at f813a3c
  - cid: L1-C24
    claim: At hotword score 3, sherpa-onnx modified beam search corrected one of two Schengen errors in one recording and none of the Shenzhen errors in the
      other.
    quote: At hotword score 3, modified beam search corrected the second Schengen in fleurs-0073.wav but not the first, and left both Shenzhen errors in
      fleurs-0104.wav.
    tier: PRIMARY
    contested: False
    source: L1 local probes: installed model files and shipped sherpa-onnx decoder classes (_local/probes.md)
  - cid: L1-C25
    claim: At hotword scores 5 and 8, sherpa-onnx modified beam search emitted hundreds of repeated hotword tokens on all probed files, including one whose
      reference lacks the word.
    quote: At hotword score 5 and 8, modified beam search emitted hundreds of repeated Schengen tokens on all three files, including fleurs-0000.wav, whose
      reference does not contain Schengen (511 and 1197 tokens against 41).
    tier: PRIMARY
    contested: False
    source: L1 local probes: installed model files and shipped sherpa-onnx decoder classes (_local/probes.md)
  - cid: W1-C16
    claim: The author of sherpa-onnx PR #3077 reported that tuning hotwords either raised hallucination and WER too much or made the hotwords rarely take
      effect.
    quote: Whenever I get it to actually utilize the hotwords to a level that would make them useful, it increases hallucination and WER too much. On the flip
      side, whenever I tune it to be more stable, the hotwords very rarely take hold, making hotwords as a feature fairly useless to begin with.
    tier: PRIMARY
    contested: True
    source: Why parakeet (transducer model) can't support hotwords? (#2541)

### id: 71438f02f317#c3a3171f58

- **section:** 3.7 What this means for dictatr
- **sentence:** If retested, use BPE-piece hotwords, scores ≤ 3, and a repetition guard; gate in asrlab on the 24 dictations plus FLEURS (our recommendation)
  [L1-C22, L1-C25].
- **cited:**
  - cid: L1-C22
    claim: For the installed Parakeet model, hotwords written as plain words failed to encode and were skipped, while the same word written as BPE pieces
      encoded without error.
    quote: Hotwords written as plain words (Schengen, Shenzhen) failed to encode for the installed model and were skipped; the same word written as BPE pieces
      encoded without error.
    tier: PRIMARY
    contested: False
    source: L1 local probes: installed model files and shipped sherpa-onnx decoder classes (_local/probes.md)
  - cid: L1-C25
    claim: At hotword scores 5 and 8, sherpa-onnx modified beam search emitted hundreds of repeated hotword tokens on all probed files, including one whose
      reference lacks the word.
    quote: At hotword score 5 and 8, modified beam search emitted hundreds of repeated Schengen tokens on all three files, including fleurs-0000.wav, whose
      reference does not contain Schengen (511 and 1197 tokens against 41).
    tier: PRIMARY
    contested: False
    source: L1 local probes: installed model files and shipped sherpa-onnx decoder classes (_local/probes.md)

### id: a399c75a949d#5a8d746e64

- **section:** 3.7 What this means for dictatr
- **sentence:** Extend ApplyCustomWords into a structured lexicon: written form, spoken/sounds-like variants, optional pronunciation (our recommendation)
  [L1-C12, W14-C01, W14-C24].
- **cited:**
  - cid: L1-C12
    claim: dictatr's ApplyCustomWords replaces whole-word, case-insensitive mishearings.
    quote: ApplyCustomWords replaces whole-word, case-insensitive mishearings.
    tier: PRIMARY
    contested: False
    source: dictatr internal/text/cleanup.go at f813a3c
  - cid: W14-C01
    claim: Amazon Transcribe custom vocabulary tables have four columns: Phrase, SoundsLike, IPA and DisplayAs.
    quote: Vocabulary tables must consist of four columns (Phrase, SoundsLike, IPA, and DisplayAs), which can be included in any order:
    tier: PRIMARY
    contested: False
    source: Creating a custom vocabulary using a table - Amazon Transcribe
  - cid: W14-C24
    claim: Dragon's spoken form is the pronunciation it uses to recognize a word, phrase or command, and users set it for words Dragon might not understand
      easily, e.g. spoken form "shoo tsee" for the name Hsueh-tze.
    quote: Pronunciation of the word, phrase, or command. Dragon uses this to recognize your spoken words and phrases. You specify the spoken form to: Provide
      pronunciations for words that Dragon might not understand easily. For example, for the name Hsueh-tze, you could specify spoken form "shoo tsee".
    tier: PRIMARY
    contested: False
    source: Vocabulary Editor dialog box - Dragon Professional Group help

### id: b611b92602e2#f3c9483ea5

- **section:** 3.7 What this means for dictatr
- **sentence:** Score with wer_normalized.py and a per-entry hit/false-hit count in evaldaemon (our recommendation) [W3-C06].
- **cited:**
  - cid: W3-C06
    claim: SpellMapper's precision of 77–87% means it generates many false positives.
    quote: The precision metrics between 77-87% show that the model generates many false positives.
    tier: PRIMARY
    contested: False
    source: SpellMapper (full text, HTML v1)

### id: 2f7c4de45a77#e3983190cd

- **section:** 3.7 What this means for dictatr
- **sentence:** Add phonetic fallback matching in Go: reuse the user's TTS dictionary first, then a BSD/Apache G2P for unknown words, with a confusion-weighted
  phone distance (our recommendation) [W3-C15, W3-C17, W3-C14, W3-C10].
- **cited:**
  - cid: W3-C15
    claim: DeepPhonemizer by default applies a stored word-phoneme dictionary first and uses its Transformer model only to predict out-of-dictionary words.
    quote: By default, the phonemizer stores a dictionary of word-phoneme mappings that is applied first, and it uses the Transformer model only to predict
      out-of-dictionary words.
    tier: PRIMARY
    contested: False
    source: DeepPhonemizer: grapheme to phoneme conversion with deep learning
  - cid: W3-C17
    claim: Phonetisaurus is licensed under the BSD 3-Clause licence.
    quote: BSD-3-Clause license
    tier: PRIMARY
    contested: False
    source: Phonetisaurus G2P
  - cid: W3-C14
    claim: The g2p_en repository is licensed under Apache License 2.0.
    quote: License: Apache License 2.0
    tier: PRIMARY
    contested: False
    source: g2pE: A Simple Python Module for English Grapheme To Phoneme Conversion
  - cid: W3-C10
    claim: In Apple's phonetic correction, phone confusion probabilities are learned by aligning phonetic hypotheses with ground-truth transcriptions and
      estimating the confusion probabilities directly from the alignment.
    quote: 2.1.2. phonetic confusion, deletion and insertion the emission probabilities p (o ∣ o ' ) with o,o ' ∈ p ̄ and insertion probability p ins are
      learned by aligning phonetic hypothesis and ground-truth transcriptions and estimating the confusion probabilities directly from the alignment [22].
    tier: PRIMARY
    contested: False
    source: Phonetically-Augmented Discriminative Rescoring for Voice Search Error Correction

### id: b827e4a3aa49#0c7f02b6d1

- **section:** 3.7 What this means for dictatr
- **sentence:** Measure precision on a no-vocabulary control set (our recommendation) [W3-C07, W1-C26].
- **cited:**
  - cid: W3-C07
    claim: SpellMapper false positives are user-vocabulary phrases hallucinated into unrelated text; the paper's example corrupts the phrase "an artist’s right
      to fail".
    quote: precision (2) is affected by the ratio of false positives - hallucinating user phrases in the unrelated text, e.g., an artist's right to fail =⁣= an
      artist's reilly to fail.
    tier: PRIMARY
    contested: False
    source: SpellMapper (full text, HTML v1)
  - cid: W1-C26
    claim: On ConEC, biasing with the real-world contexts raised common-word and non-entity WERs, which the authors take as evidence that such contexts are
      noisier.
    quote: On the other hand, common words and non-entity words have higher WERs, which indicates such real-world contexts are noisier.
    tier: PRIMARY
    contested: False
    source: ConEC: Earnings Call Dataset with Real-world Contexts for Benchmarking Contextual Speech Recognition

### id: a16b779a0624#a31e26e94d

- **section:** 3.7 What this means for dictatr
- **sentence:** Keep lists short and user-sourced: corrections after paste, with common-word filters (our recommendation) [W1-C29, W1-C30, W1-C20, W14-C14].
- **cited:**
  - cid: W1-C29
    claim: On Mac and Windows, Wispr Flow automatically adds corrected words to the personal dictionary only when 'auto-learn words' is on and the user edits
      the dictated text.
    quote: words flow learns on its own on mac and windows, flow adds corrected words to your personal dictionary automatically only when "auto-learn words" is
      on and you change the dictated text; with the setting off, nothing is learned.
    tier: PRIMARY
    contested: False
    source: Teach Flow your words with the dictionary | Wispr Flow Help Center
  - cid: W1-C30
    claim: Wispr Flow's auto-learning skips everyday words, very common names, globally famous names and everyday acronyms.
    quote: edit or delete an auto-learned entry like any other. skipped: file names and paths, web addresses and domains, partial email addresses, code symbols,
      keys, hashes, ids, numbers, dates, markdown, emoji, everyday words, very common names such as john, sarah, or mike, globally famous names, and everyday
      acronyms such as pdf, ceo, or asap.
    tier: PRIMARY
    contested: False
    source: Teach Flow your words with the dictionary | Wispr Flow Help Center
  - cid: W1-C20
    claim: In Le et al., the B-WER gain of DB-RNNT over baseline B1 shrank progressively as the biasing list grew, and WFST shallow fusion showed a similar
      trend to a much lesser extent.
    quote: db-rnnt is also quite sensitive to the size of the biasing list, where the b-wer improvement compared to the baseline b1 gets progressively smaller
      as the biasing list gets larger. wfst shallow fusion exhibits a similar trend but to a much lesser extent.
    tier: PRIMARY
    contested: False
    source: Contextualized Streaming End-to-End Speech Recognition with Trie-Based Deep Biasing and Shallow Fusion
  - cid: W14-C14
    claim: Deepgram advises staying well under its 500-token keyterm limit and focusing on the 20-50 most important terms.
    quote: Stay well under the 500 token limit; focus on the most important 20-50 terms
    tier: PRIMARY
    contested: False
    source: Keyterm Prompting - Deepgram Docs

### id: 84a11d4a4f13#a27f6da4e9

- **section:** 3.7 What this means for dictatr
- **sentence:** Normalize acronyms in scoring and add letter-sequence handling (our recommendation) [L1-C08, L1-C06, W3-C24].
- **cited:**
  - cid: L1-C08
    claim: dictatr's experiments found that AMI writes acronyms as spelled letters while Parakeet Unified writes them as words, which counts as errors.
    quote: **Scoring conventions:** AMI spells acronyms as letters ("T. V.", "L. C. D."). Unified writes "TV" and "LCD", which counts as errors
    tier: PRIMARY
    contested: False
    source: dictatr experiments/README.md at f813a3c
  - cid: L1-C06
    claim: On AMI headset clips, the top substitutions include t → tv (84), l → lcd (39), a → the (31) and x → xml (21).
    quote: Top substitutions on AMI headset (reference → hypothesis): t → tv (84); l → lcd (39); a → the (31); yep → yeah (30); that → it (29); yeah → no (25);
      kay → okay (25); yeah → yep (21); x → xml (21);
    tier: PRIMARY
    contested: False
    source: L1 error census of the shipped recognizer (_local/census.md, generated by _local/census.py)
  - cid: W3-C24
    claim: In Dragon's dictation mode, dictated letters are assumed to be initials or acronyms and are uppercase by default unless Dragon interprets the letter
      as a word such as "a".
    quote: Because **Dictation mode** is not optimal for spelling out words, it assumes dictated letters are initials or acronyms (see examples below). Letters
      are uppercase by default, unless Dragon interprets the letter as a word (such as "a").
    tier: PRIMARY
    contested: False
    source: Dictating letters (Dragon for Mac 6 help)

### id: 8b8a08f3cfd6#a86485fca4

- **section:** 3.7 What this means for dictatr
- **sentence:** Track greedy boosting (GPU-PB style) as a sherpa-onnx change; it fits greedy but risks out-of-list words (our recommendation) [W1-C01, W1-C22].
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

### id: 786fc0ce9c08#96469ba537

- **section:** 4.1 How big the problem is in dictatr's census
- **sentence:** On the 24 read dictations, the production stream makes 106 errors over 2,152 reference words (4.93% WER) [L1-C01].
- **cited:**
  - cid: L1-C01
    claim: On the 24 read dictations, the production stream makes 106 errors over 2,152 reference words (4.93% WER): 76 substitutions, 17 deletions and 13
      insertions.
    quote: dictation, production stream (24 read dictations, levelled) source: experiments/results/gpu/stream0-dict-sherpa-unified-norm.jsonl.gz. 24 items, 2152
      reference words, 106 errors, wer 4.93% (substitutions 76, deletions 17, insertions 13).
    tier: PRIMARY
    contested: False
    source: L1 error census of the shipped recognizer (_local/census.md, generated by _local/census.py)

### id: dd6ea06e1e39#678c559722

- **section:** 4.1 How big the problem is in dictatr's census
- **sentence:** Of those, near-homophone substitutions are 17.0% and exact homophones 1.9%, while rare/OOV words are 34.9% [L1-C02].
- **cited:**
  - cid: L1-C02
    claim: On the dictation set, rare/OOV reference words cause 34.9% of errors, near-homophone substitutions 17.0%, and homophones 1.9%.
    quote: On the dictation set, of 106 errors: rare/OOV 37 (34.9%), function/filler 19 (17.9%), near-homophone 18 (17.0%), other substitution 14 (13.2%), other
      insertion 10 (9.4%), other deletion 6 (5.7%), homophone 2 (1.9%).
    tier: PRIMARY
    contested: False
    source: L1 error census of the shipped recognizer (_local/census.md, generated by _local/census.py)

### id: f2f94922e25f#7c06488239

- **section:** 4.1 How big the problem is in dictatr's census
- **sentence:** FLEURS read sentences look similar: near-homophones 16.2%, exact homophones 4.4%, rare/OOV 31.5% [L1-C03].
- **cited:**
  - cid: L1-C03
    claim: On FLEURS read sentences, rare or out-of-CMUdict words cause 31.5% of errors, near-homophones 16.2% and exact homophones 4.4%.
    quote: On FLEURS, of 591 errors: rare/OOV 186 (31.5%), function/filler 120 (20.3%), near-homophone 96 (16.2%), other substitution 81 (13.7%), other deletion
      44 (7.4%), other insertion 38 (6.4%), homophone 26 (4.4%).
    tier: PRIMARY
    contested: False
    source: L1 error census of the shipped recognizer (_local/census.md, generated by _local/census.py)

### id: f690a1f41d3b#3f7463fb2c

- **section:** 4.1 How big the problem is in dictatr's census
- **sentence:** On AMI headset meetings, function words and fillers dominate at 51.5%, and exact homophones are 0.5% [L1-C04].
- **cited:**
  - cid: L1-C04
    claim: On AMI headset meeting clips, function words and fillers cause 51.5% of errors, while rare words cause 5.1% and exact homophones 0.5%.
    quote: On AMI headset, of 9570 errors: function/filler 4925 (51.5%), other deletion 1870 (19.5%), other substitution 1079 (11.3%), near-homophone 657
      (6.9%), other insertion 505 (5.3%), rare/OOV 486 (5.1%), homophone 48 (0.5%).
    tier: PRIMARY
    contested: False
    source: L1 error census of the shipped recognizer (_local/census.md, generated by _local/census.py)

### id: f7e77e369370#f63ada6066

- **section:** 4.1 How big the problem is in dictatr's census
- **sentence:** They include the → a (2), kundalini → kadali (2), schengen → shenzhen (1) and asus → asis (1) [L1-C05].
- **cited:**
  - cid: L1-C05
    claim: The dictation-set top substitutions include the → a (2), kundalini → kadali (2), schengen → shenzhen (1) and asus → asis (1).
    quote: Top substitutions on the dictation set (reference → hypothesis): the → a (2); kundalini → kadali (2); schengen → shenzhen (1); purposefully →
      purposely (1); rip → rib (1); pa → pay (1); amb → am (1); tunafish → tuna (1); etc → fish (1); year → years (1); asus → asis (1); eee → epc (1).
    tier: PRIMARY
    contested: False
    source: L1 error census of the shipped recognizer (_local/census.md, generated by _local/census.py)

### id: 601d75a33555#7b74f828d1

- **section:** 4.1 How big the problem is in dictatr's census
- **sentence:** Several AMI "substitutions" are scoring artefacts, such as t → tv (84) and l → lcd (39) [L1-C06].
- **cited:**
  - cid: L1-C06
    claim: On AMI headset clips, the top substitutions include t → tv (84), l → lcd (39), a → the (31) and x → xml (21).
    quote: Top substitutions on AMI headset (reference → hypothesis): t → tv (84); l → lcd (39); a → the (31); yep → yeah (30); that → it (29); yeah → no (25);
      kay → okay (25); yeah → yep (21); x → xml (21);
    tier: PRIMARY
    contested: False
    source: L1 error census of the shipped recognizer (_local/census.md, generated by _local/census.py)

### id: fa8ef04bc1b2#5c363f78ab

- **section:** 4.1 How big the problem is in dictatr's census
- **sentence:** AMI spells acronyms as letters, while Parakeet Unified writes them as words [L1-C08].
- **cited:**
  - cid: L1-C08
    claim: dictatr's experiments found that AMI writes acronyms as spelled letters while Parakeet Unified writes them as words, which counts as errors.
    quote: **Scoring conventions:** AMI spells acronyms as letters ("T. V.", "L. C. D."). Unified writes "TV" and "LCD", which counts as errors
    tier: PRIMARY
    contested: False
    source: dictatr experiments/README.md at f813a3c

### id: 3b6ef145aa6b#4bad72dde1

- **section:** 4.1 How big the problem is in dictatr's census
- **sentence:** So a classic homophone corrector (their/there, its/it's) can reach at most about 2–4% of errors on read speech (inferred) [L1-C02, L1-C03].
- **cited:**
  - cid: L1-C02
    claim: On the dictation set, rare/OOV reference words cause 34.9% of errors, near-homophone substitutions 17.0%, and homophones 1.9%.
    quote: On the dictation set, of 106 errors: rare/OOV 37 (34.9%), function/filler 19 (17.9%), near-homophone 18 (17.0%), other substitution 14 (13.2%), other
      insertion 10 (9.4%), other deletion 6 (5.7%), homophone 2 (1.9%).
    tier: PRIMARY
    contested: False
    source: L1 error census of the shipped recognizer (_local/census.md, generated by _local/census.py)
  - cid: L1-C03
    claim: On FLEURS read sentences, rare or out-of-CMUdict words cause 31.5% of errors, near-homophones 16.2% and exact homophones 4.4%.
    quote: On FLEURS, of 591 errors: rare/OOV 186 (31.5%), function/filler 120 (20.3%), near-homophone 96 (16.2%), other substitution 81 (13.7%), other deletion
      44 (7.4%), other insertion 38 (6.4%), homophone 26 (4.4%).
    tier: PRIMARY
    contested: False
    source: L1 error census of the shipped recognizer (_local/census.md, generated by _local/census.py)

### id: 3bfa427ab29e#245c9d2225

- **section:** 4.1 How big the problem is in dictatr's census
- **sentence:** Most of the "near-homophone" share looks like rare names misheard as common words, which is a vocabulary problem (inferred) [L1-C05, L1-C23].
- **cited:**
  - cid: L1-C05
    claim: The dictation-set top substitutions include the → a (2), kundalini → kadali (2), schengen → shenzhen (1) and asus → asis (1).
    quote: Top substitutions on the dictation set (reference → hypothesis): the → a (2); kundalini → kadali (2); schengen → shenzhen (1); purposefully →
      purposely (1); rip → rib (1); pa → pay (1); amb → am (1); tunafish → tuna (1); etc → fish (1); year → years (1); asus → asis (1); eee → epc (1).
    tier: PRIMARY
    contested: False
    source: L1 error census of the shipped recognizer (_local/census.md, generated by _local/census.py)
  - cid: L1-C23
    claim: Greedy Parakeet decoding wrote Schengen as Shigen and Schingen in one FLEURS recording and as Shenzhen twice in another.
    quote: Greedy decoding wrote Schengen as Shigen and Schingen in fleurs-0073.wav and as Shenzhen twice in fleurs-0104.wav.
    tier: PRIMARY
    contested: False
    source: L1 local probes: installed model files and shipped sherpa-onnx decoder classes (_local/probes.md)

### id: 52a465c768b8#0b95aa03fb

- **section:** 4.2 Methods: confusion sets vs masked-LM scoring
- **sentence:** | Method | Reported result | Conditions | Cids |
- | Per-set classifiers (Carlson et al. 2001) | .981 accuracy on 19 sets, .973 on 265 sets | synthetic data (hearsay) | W4-C02 |
- **cited:**
  - cid: W4-C02
    claim: Zesch et al. report that Carlson et al. (2001), with per-confusion-set classifiers, reached .981 on 19 frequent confusion sets and .973 on 265
      confusion sets on synthetic data.
    quote: They report a ‘performance’ (which we interpret as accuracy) of .981 for 19 highly frequent confusion sets, and .973 for a larger set of 265
      confusion sets.
    tier: HEARSAY
    contested: False
    source: Transformer-Based Real-Word Spelling Error Feedback with Configurable Confusion Sets

### id: 8a1fb794faf5#7d4ac60730

- **section:** 4.2 Methods: confusion sets vs masked-LM scoring
- **sentence:** | Method | Reported result | Conditions | Cids |
- | Masked LM fill-mask plus confusion sets (Zesch et al.) | .965 accuracy | NEWS, 52 sets, threshold μ = 10; not directly comparable to the above (contested) |
  W4-C01 |
- **cited:**
  - cid: W4-C01
    claim: Converted to accuracy, Zesch et al.'s approach scores .965 on the NEWS dataset with 52 confusion sets and μ = 10, in the same ballpark as, but not
      directly comparable to, the .981 and .973 accuracies reported by Carlson et al. (2001).
    quote: they report a 'performance' (which we interpret as accuracy) of .981 for 19 highly frequent confusion sets, and .973 for a larger set of 265
      confusion sets. converting our metrics into accuracy, we obtain on the news dataset an accuracy of .965 (for our 52 confusion sets and μ = 10), which is
      in the same ballpark but as dis- cussed above not directly comparable.
    tier: PRIMARY
    contested: True
    source: Transformer-Based Real-Word Spelling Error Feedback with Configurable Confusion Sets

### id: 23f83fc20d1b#2924b85df9

- **section:** 4.2 Methods: confusion sets vs masked-LM scoring
- **sentence:** | Method | Reported result | Conditions | Cids |
- | Winnow (WinSpell) vs Bayesian (BaySpell) | WinSpell significantly more accurate | full, unpruned feature set | W4-C04 |
- **cited:**
  - cid: W4-C04
    claim: Golding and Roth report that WinSpell, a Winnow-based classifier with an unpruned feature set, achieves significantly higher accuracy than the
      Bayesian BaySpell on context-sensitive spelling correction.
    quote: When run with a full (unpruned) set of features, WinSpell achieves accuracies significantly higher than BaySpell was able to achieve in either the
      pruned or unpruned condition
    tier: PRIMARY
    contested: False
    source: A Winnow-Based Approach to Context-Sensitive Spelling Correction

### id: d84fbf01655f#c8b91c2a96

- **section:** 4.2 Methods: confusion sets vs masked-LM scoring
- **sentence:** | Method | Reported result | Conditions | Cids |
- | RoBERTa pseudo-log-likelihood rescoring | 30% relative WER reduction (contested) | end-to-end LibriSpeech model | W4-C05 |
- **cited:**
  - cid: W4-C05
    claim: Rescoring hypotheses with RoBERTa pseudo-log-likelihood reduced an end-to-end LibriSpeech model's WER by 30% relative.
    quote: By rescoring ASR and NMT hypotheses, RoBERTa reduces an end-to-end LibriSpeech model's WER by 30% relative
    tier: PRIMARY
    contested: True
    source: Masked Language Model Scoring

### id: 57b2f09bb734#302e28b3fa

- **section:** 4.2 Methods: confusion sets vs masked-LM scoring
- **sentence:** Zesch et al. therefore restrict it to confusion sets [W4-C03].
- **cited:**
  - cid: W4-C03
    claim: Even if one is ready to invest the compute, blindly following this (fill-mask) approach could introduce new errors such as false alarms; the authors
      therefore combine the approach with confusion sets.
    quote: also, even if we are ready to invest the compute, blindly following this approach could introduce new errors. for example, people with lots of money
      usually live in big [mask]. 5https://huggingface.co/tasks/ fill-mask <!-- page 3 -- returns cities with a probability of 0.74 and would thus result in a
      false alarm. we thus combine this approach with confusion sets.
    tier: PRIMARY
    contested: False
    source: Transformer-Based Real-Word Spelling Error Feedback with Configurable Confusion Sets

### id: b8c385fa4e90#7905974af8

- **section:** 4.2 Methods: confusion sets vs masked-LM scoring
- **sentence:** Fill-mask cannot score words outside the model vocabulary, so sets with any OOV member were dropped [W4-C28].
- **cited:**
  - cid: W4-C28
    claim: Because fill-mask cannot return probabilities for words outside the model vocabulary, confusion sets with any out-of-vocabulary member were
      discarded.
    quote: As a limitation of the fill-mask task is that it cannot directly return probabilities for words that are not in the model vocabulary, we discard
      confusion sets where at least one element of the set is out-of-vocabulary.
    tier: PRIMARY
    contested: False
    source: Transformer-Based Real-Word Spelling Error Feedback with Configurable Confusion Sets

### id: a8690e53e062#3a22d529ce

- **section:** 4.2 Methods: confusion sets vs masked-LM scoring
- **sentence:** It covers only single-word errors, which excludes sets like {a life, alive} and {its, it's} [W4-C29].
- **cited:**
  - cid: W4-C29
    claim: The masked-LM confusion-set method covers only single-word errors and excludes multi-word sets such as {a life, alive} and apostrophe sets such as
      {its, it’s}.
    quote: Another limitation is that we only cover single word errors excluding confusion sets with multi-word tokens, like {a life, alive}, or with
      apostrophes, like {its, it’s}.
    tier: PRIMARY
    contested: False
    source: Transformer-Based Real-Word Spelling Error Feedback with Configurable Confusion Sets

### id: 7f8e403904b9#8305287e1a

- **section:** 4.2 Methods: confusion sets vs masked-LM scoring
- **sentence:** This can be slow [W4-C09].
- **cited:**
  - cid: W4-C09
    claim: Bidirectional pseudo-log-likelihood scoring requires running the model once per word with that word masked, which can be slow or computationally
      expensive.
    quote: However, this comes with the cost of running the model *|W |* times (with each *w<sub>t</sub>* replaced by the [MASK] token), which can be slow or
      computationally expensive.
    tier: PRIMARY
    contested: False
    source: Effect and Analysis of Large-scale Language Model Rescoring on Competitive ASR Systems

### id: 0d76d083ba5e#fab0f936ff

- **section:** 4.2 Methods: confusion sets vs masked-LM scoring
- **sentence:** MLMs can be fine-tuned to score without masking, in one pass [W4-C06].
- **cited:**
  - cid: W4-C06
    claim: MLMs can be finetuned to output sentence scores without masking, so scoring needs only a single inference pass.
    quote: One can finetune MLMs to give scores without masking, enabling computation in a single inference pass.
    tier: PRIMARY
    contested: False
    source: Masked Language Model Scoring

### id: 0a136a07881e#d268cc52d8

- **section:** 4.2 Methods: confusion sets vs masked-LM scoring
- **sentence:** A confusion-set checker only needs to mask the few positions that hold a set member (inferred) [W4-C03, W4-C09].
- **cited:**
  - cid: W4-C03
    claim: Even if one is ready to invest the compute, blindly following this (fill-mask) approach could introduce new errors such as false alarms; the authors
      therefore combine the approach with confusion sets.
    quote: also, even if we are ready to invest the compute, blindly following this approach could introduce new errors. for example, people with lots of money
      usually live in big [mask]. 5https://huggingface.co/tasks/ fill-mask <!-- page 3 -- returns cities with a probability of 0.74 and would thus result in a
      false alarm. we thus combine this approach with confusion sets.
    tier: PRIMARY
    contested: False
    source: Transformer-Based Real-Word Spelling Error Feedback with Configurable Confusion Sets
  - cid: W4-C09
    claim: Bidirectional pseudo-log-likelihood scoring requires running the model once per word with that word masked, which can be slow or computationally
      expensive.
    quote: However, this comes with the cost of running the model *|W |* times (with each *w<sub>t</sub>* replaced by the [MASK] token), which can be slow or
      computationally expensive.
    tier: PRIMARY
    contested: False
    source: Effect and Analysis of Large-scale Language Model Rescoring on Competitive ASR Systems

### id: 3ea3a68ee0c7#a0c5d564c7

- **section:** 4.2 Methods: confusion sets vs masked-LM scoring
- **sentence:** Local context matters most: rescoring stayed competitive with half the context, and the authors expect the nearby ~20 words to carry most of the
  effect [W4-C10].
- **cited:**
  - cid: W4-C10
    claim: From context-size experiments on LLM rescoring, the authors observed competitive performance with shorter (×1/2) context size across all models and
      sizes and therefore expect that local context (nearby 20 words) has the highest impact on LLM rescoring.
    quote: while longer (×2) context size improved rescoring in the case of bert-base, we actually observed competitive performance with shorter (× 1 / 2 )
      context size across all models and sizes (base and large). therefore, we expect that local context (nearby 20 words) has the highest impact on llm
      rescoring.
    tier: PRIMARY
    contested: False
    source: Effect and Analysis of Large-scale Language Model Rescoring on Competitive ASR Systems

### id: a4e5ddbb9f01#ceeeab36ec

- **section:** 4.2 Methods: confusion sets vs masked-LM scoring
- **sentence:** ELECTRA's discriminator is pretrained to flag, per token, whether a plausible substitute replaced it [W4-C23].
- **cited:**
  - cid: W4-C23
    claim: ELECTRA's discriminator is pretrained to predict, for every input token, whether it was replaced by a plausible generator sample.
    quote: instead of masking the input, our approach corrupts it by replacing some tokens with plausible alternatives sampled from a small generator network.
      then, instead of training a model that predicts the original identities of the corrupted tokens, we train a discriminative model that predicts whether
      each token in the corrupted input was replaced by a generator sample or not.
    tier: PRIMARY
    contested: False
    source: ELECTRA: Pre-training Text Encoders as Discriminators Rather Than Generators

### id: 838748521ec6#ceeeab36ec

- **section:** 4.2 Methods: confusion sets vs masked-LM scoring
- **sentence:** That matches "is this word a mishearing?" (inferred) [W4-C23].
- **cited:**
  - cid: W4-C23
    claim: ELECTRA's discriminator is pretrained to predict, for every input token, whether it was replaced by a plausible generator sample.
    quote: instead of masking the input, our approach corrupts it by replacing some tokens with plausible alternatives sampled from a small generator network.
      then, instead of training a model that predicts the original identities of the corrupted tokens, we train a discriminative model that predicts whether
      each token in the corrupted input was replaced by a generator sample or not.
    tier: PRIMARY
    contested: False
    source: ELECTRA: Pre-training Text Encoders as Discriminators Rather Than Generators

### id: 40e9be2c6cac#da6eca2f9c

- **section:** 4.3 Results on ASR output: strong vs weak baselines
- **sentence:** GPT-2 rescoring on Hub5 2000 Switchboard and CallHome did not improve WER by 0.1 or more for any λ or configuration [W4-C08].
- **cited:**
  - cid: W4-C08
    claim: On the Hub5 2000 Switchboard and CallHome test sets, GPT-2 rescoring did not improve WER by 0.1 or more for any value of λ or model configuration.
    quote: we report our baseline and llm rescored results on the hub5 2000 switchboard (swb) and callhome (ch) evaluation test sets. 4. results we show the llm
      rescoring results with 16-best hypotheses in table 1 and 100-best hypotheses in table 2. results for the gpt-2 models are omitted since they did not
      improve wer (0.1 or more) with any value of λ or model configurations.
    tier: PRIMARY
    contested: False
    source: Effect and Analysis of Large-scale Language Model Rescoring on Competitive ASR Systems

### id: d041ede87fca#62e4fa74ff

- **section:** 4.3 Results on ASR output: strong vs weak baselines
- **sentence:** LLM rescoring of 16-best lists gave 0.3 absolute on SWB [W4-C07].
- **cited:**
  - cid: W4-C07
    claim: LLM rescoring with 16-best hypotheses achieved an absolute WER reduction of 0.3 on SWB.
    quote: firstly, we note that llm rescoring with 16-best hypotheses achieves absolute wer reduction of 0.3 for swb
    tier: PRIMARY
    contested: False
    source: Effect and Analysis of Large-scale Language Model Rescoring on Competitive ASR Systems

### id: 5ae52a925de4#0df72cb8d3

- **section:** 4.3 Results on ASR output: strong vs weak baselines
- **sentence:** Rescoring also trades error types: when deletions drop, insertions tend to rise [W4-C11].
- **cited:**
  - cid: W4-C11
    claim: LLM rescoring shows a trade-off: when deletion errors are reduced, insertion errors tend to increase.
    quote: First of all, in general we notice a trade-off between deletion and insertion error reduction, i.e. when deletion error is reduced (correct words are
      inserted), insertion error tends to increase (incorrect words are inserted).
    tier: PRIMARY
    contested: False
    source: Effect and Analysis of Large-scale Language Model Rescoring on Competitive ASR Systems

### id: 44c425b01124#6c6be22416

- **section:** 4.3 Results on ASR output: strong vs weak baselines
- **sentence:** The LM helps most on content words and on removing wrong rare words, with smaller gains on high-frequency words [W4-C12].
- **cited:**
  - cid: W4-C12
    claim: For bidirectional LM rescoring, the LM's knowledge helped most on content words and on removing incorrect rare words, with smaller gains on
      high-frequency words.
    quote: Therefore, while LLM also improves on high frequency words, LLM’s knowledge is most helpful for improving ASR on content words and *removing*
      incorrect rare words.
    tier: PRIMARY
    contested: False
    source: Effect and Analysis of Large-scale Language Model Rescoring on Competitive ASR Systems

### id: 2933fcd8cfc7#05defe47f2

- **section:** 4.3 Results on ASR output: strong vs weak baselines
- **sentence:** Van Gysel et al. combined ASR output with phonetic alternatives in a rescorer and gained 4.4–7.6% relative WER on popular movie-title benchmarks
  [W4-C15].
- **cited:**
  - cid: W4-C15
    claim: Van Gysel et al.'s approach, whose rescorer component combines the ASR model recognition and phonetic alternatives, improved WER by 4.4% to 7.6%
      relative on benchmarks of popular movie titles over a series of competitive baselines.
    quote: (b) a rescorer component that combines the asr model recognition and the phonetic alternatives, and select a final system output. we find that our
      approach improves word error rate between 4.4 and 7.6% relative on benchmarks of popular movie titles over a series of compet- itive baselines.
    tier: PRIMARY
    contested: False
    source: Phonetically-Augmented Discriminative Rescoring for Voice Search Error Correction

### id: 48e81109e995#a81565c8d4

- **section:** 4.3 Results on ASR output: strong vs weak baselines
- **sentence:** In G-SPIN, an LLM choosing among phonetic candidates beat picking the top masked-LM candidate [W4-C13].
- **cited:**
  - cid: W4-C13
    claim: In G-SPIN, selecting the correction with an LLM significantly outperformed selecting the highest masked-LM-probability candidate in WER.
    quote: to evaluate contextual candidate selection, we compare our llm-based selection against an mlm-based baseline, where the candidate with the highest
      masked language model probability is chosen. as shown in figure 2, the llm-based method significantly outperforms mlm-based selection in terms of wer
    tier: PRIMARY
    contested: False
    source: Graph-Based Phonetic Error Correction of Noisy ASR

