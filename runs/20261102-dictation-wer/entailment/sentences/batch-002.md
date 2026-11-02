# Entailment batch batch-002: sentences mode, rubric v4
This view has 754 lines and 50 items. The file reader shows at most 300 lines per call: read every line, paging with ranges such as `:301-600`, before writing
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
Write one JSON row per item to verdicts/<JUDGE>/batch-002.jsonl, with the label under the key "verdict": {"id": "<item id>", "verdict": "<label>", "reason":
"<one sentence>"} plus any fields the rubric adds.

## Items

### id: 9085914c4cc4#3403582347

- **section:** 3.3 Phonetic-similarity correction and its precision limit
- **sentence:** Its corrector is a 67M-parameter BERT [W3-C04].
- **cited:**
  - cid: W3-C04
    claim: SpellMapper's corrector uses a pre-trained BERT backbone with 67M parameters.
    quote: We use a pre-trained BERT model with 67M parameters as a backbone model
    tier: PRIMARY
    contested: False
    source: SpellMapper (full text, HTML v1)

### id: 1d0489754b48#f3c9483ea5

- **section:** 3.3 Phonetic-similarity correction and its precision limit
- **sentence:** Precision of 77–87% means many false positives [W3-C06].
- **cited:**
  - cid: W3-C06
    claim: SpellMapper's precision of 77–87% means it generates many false positives.
    quote: The precision metrics between 77-87% show that the model generates many false positives.
    tier: PRIMARY
    contested: False
    source: SpellMapper (full text, HTML v1)

### id: 45d2ccf2390c#275a802f4b

- **section:** 3.3 Phonetic-similarity correction and its precision limit
- **sentence:** These are vocabulary phrases hallucinated into unrelated text, e.g. corrupting "an artist's right to fail" [W3-C07].
- **cited:**
  - cid: W3-C07
    claim: SpellMapper false positives are user-vocabulary phrases hallucinated into unrelated text; the paper's example corrupts the phrase "an artist’s right
      to fail".
    quote: precision (2) is affected by the ratio of false positives - hallucinating user phrases in the unrelated text, e.g., an artist's right to fail =⁣= an
      artist's reilly to fail.
    tier: PRIMARY
    contested: False
    source: SpellMapper (full text, HTML v1)

### id: 882edbec4c37#d5bb279dfa

- **section:** 3.3 Phonetic-similarity correction and its precision limit
- **sentence:** Its test vocabularies come from each user's own reference texts, an optimistic setting [W3-C05].
- **cited:**
  - cid: W3-C05
    claim: In SpellMapper's evaluation, each user's custom vocabulary is built from capitalized multi-word phrases and rare words taken from that user's
      reference texts.
    quote: we select capitalized multi-word phrases and rare words from their reference texts to serve as custom vocabulary.
    tier: PRIMARY
    contested: False
    source: SpellMapper (full text, HTML v1)

### id: 52c5793164d6#ce755073e4

- **section:** 3.3 Phonetic-similarity correction and its precision limit
- **sentence:** Its authors call edit-distance retrieval slow, non-trainable and low-recall [W3-C08].
- **cited:**
  - cid: W3-C08
    claim: SpellMapper's authors state that edit-distance candidate retrieval is slow, non-trainable and may have low recall because it relies only on common
      letters.
    quote: However, the edit-distance approach is slow, non-trainable, and may have low recall as it relies only on common letters.
    tier: PRIMARY
    contested: False
    source: SpellMapper: A non-autoregressive neural spellchecker for ASR customization with candidate retrieval based on n-gram mappings

### id: 87963fc670b2#aa06353741

- **section:** 3.3 Phonetic-similarity correction and its precision limit
- **sentence:** Apple's phonetic search plus rescoring improves WER 4.4–7.6% relative on movie-title benchmarks [W3-C09].
- **cited:**
  - cid: W3-C09
    claim: Apple's phonetic search plus rescoring improves WER by 4.4–7.6% relative on benchmarks of popular movie titles.
    quote: a phonetic search based on the asr model's output that generates phonetic alternatives that may not be considered by the e2e system, and (b) a
      rescorer component that combines the asr model recognition and the phonetic alternatives, and select a final system output. we find that our approach
      improves word error rate between 4.4 and 7.6% relative on benchmarks of popular movie titles
    tier: PRIMARY
    contested: False
    source: Phonetically-Augmented Discriminative Rescoring for Voice Search Error Correction

### id: 024f791b13d3#106f1a89e6

- **section:** 3.3 Phonetic-similarity correction and its precision limit
- **sentence:** It learns phone confusion probabilities by aligning phonetic hypotheses with ground truth [W3-C10].
- **cited:**
  - cid: W3-C10
    claim: In Apple's phonetic correction, phone confusion probabilities are learned by aligning phonetic hypotheses with ground-truth transcriptions and
      estimating the confusion probabilities directly from the alignment.
    quote: 2.1.2. phonetic confusion, deletion and insertion the emission probabilities p (o ∣ o ' ) with o,o ' ∈ p ̄ and insertion probability p ins are
      learned by aligning phonetic hypothesis and ground-truth transcriptions and estimating the confusion probabilities directly from the alignment [22].
    tier: PRIMARY
    contested: False
    source: Phonetically-Augmented Discriminative Rescoring for Voice Search Error Correction

### id: 04dc6b9d6cac#ae16722190

- **section:** 3.3 Phonetic-similarity correction and its precision limit
- **sentence:** Yet removing its phonetic features improved quality slightly in an ablation (contested) [W3-C12].
- **cited:**
  - cid: W3-C12
    claim: In an ablation of Apple's phonetic-correction rescorer, removal of the phonetic features improved quality slightly.
    quote: and removal of the phonetic features improves quality slightly.
    tier: PRIMARY
    contested: True
    source: Phonetically-Augmented Discriminative Rescoring for Voice Search Error Correction

### id: ea6d7ec12f75#717b2dac5b

- **section:** 3.3 Phonetic-similarity correction and its precision limit
- **sentence:** The same authors warn that TTS-generated training data can bias a corrector toward synthetic-audio errors (contested) [W3-C11].
- **cited:**
  - cid: W3-C11
    claim: Van Gysel et al. argue that relying on TTS to inject text-only data such as new entities into correction training can bias the system towards errors
      that only occur in synthetic audio.
    quote: (2) reliance on TTS to inject text-only data (such as new entities) can bias the system towards errors that only occur in synthetic audio.
    tier: PRIMARY
    contested: True
    source: Phonetically-Augmented Discriminative Rescoring for Voice Search Error Correction

### id: 9d5b273d8fcc#5aff8382e9

- **section:** 3.3 Phonetic-similarity correction and its precision limit
- **sentence:** For name matching, Double Metaphone had the best average recall (0.221), ahead of Metaphone (0.209) and Soundex (0.208) (secondary) [W3-C27].
- **cited:**
  - cid: W3-C27
    claim: In the SpokenName2Vec evaluation of phonetic encoding algorithms for name matching, Double Metaphone had the highest average recall (0.221), ahead of
      Metaphone (0.209) and Soundex (0.208).
    quote:
    tier: SECONDARY
    contested: False
    source: How Does That Sound? Multi-Language SpokenName2Vec Algorithm Using Speech Generation and Deep Learning

### id: 9a580578515b#5aff8382e9

- **section:** 3.3 Phonetic-similarity correction and its precision limit
- **sentence:** Recall that low suggests plain phonetic codes are weak alone (inferred) [W3-C27].
- **cited:**
  - cid: W3-C27
    claim: In the SpokenName2Vec evaluation of phonetic encoding algorithms for name matching, Double Metaphone had the highest average recall (0.221), ahead of
      Metaphone (0.209) and Soundex (0.208).
    quote:
    tier: SECONDARY
    contested: False
    source: How Does That Sound? Multi-Language SpokenName2Vec Algorithm Using Speech Generation and Deep Learning

### id: 53a323f21ba8#383d0f7675

- **section:** 3.3 Phonetic-similarity correction and its precision limit
- **sentence:** Phonetic-similarity entity correction has reported drawbacks when the output differs in word form (secondary, contested) [W3-C29].
- **cited:**
  - cid: W3-C29
    claim: Luo et al. (EMNLP 2025) report a drawback of named-entity correction methods based on phonetic-level similarity and present their generative
      annotation method as effective where the ASR output differs from the entity in word form.
    quote:
    tier: SECONDARY
    contested: True
    source: Generative Annotation for ASR Named Entity Correction

### id: dff6612f7b13#8103758acc

- **section:** 3.4 G2P options
- **sentence:** | Option | Method | Licence | Notes | cids |
- | CMUdict 0.7b | ~138k manual ARPAbet entries | [NFD] | Base lexicon | W3-C18 |
- **cited:**
  - cid: W3-C18
    claim: CMUdict 0.7b contains about 138k manual pronunciation entries in the ARPAbet phoneme set.
    quote: For English we use CMUDICT 0.7b with about 138k manual pronunciation entries using the ARPAbet phoneme set.
    tier: PRIMARY
    contested: False
    source: Multitask Sequence-to-Sequence Models for Grapheme-to-Phoneme Conversion

### id: 8cd502c55fce#06427b221f

- **section:** 3.4 G2P options
- **sentence:** | Option | Method | Licence | Notes | cids |
- | Sequitur | Joint-sequence n-gram | [NFD] | 6.12% PER, 25.71% word error on CMUdict (secondary) | W3-C19, W3-C20 |
- **cited:**
  - cid: W3-C19
    claim: Milde et al. found that, comparing individual models, traditional joint-sequence n-gram G2P (Sequitur) was still largely favored over their seq2seq
      models.
    quote: Our results still largely favor traditional joint sequence n-gram modelling (with Sequitur G2P) if individual models are com- pared, similarly to
      related work.
    tier: PRIMARY
    contested: False
    source: Multitask Sequence-to-Sequence Models for Grapheme-to-Phoneme Conversion
  - cid: W3-C20
    claim: On a stress-free CMUdict 0.7b test set, Milde et al.'s Table 3 lists Sequitur G2P (order 8) at 6.12% PER and 25.71% WER, the best single model, and
      an n-best system combination at 5.76% PER and 24.88% WER.
    quote:
    tier: SECONDARY
    contested: False
    source: Multitask Sequence-to-Sequence Models for Grapheme-to-Phoneme Conversion

### id: abf5f8c307dc#1d969c8e48

- **section:** 3.4 G2P options
- **sentence:** | Option | Method | Licence | Notes | cids |
- | Phonetisaurus | OpenFst-based | BSD-3 | Built for ASR | W3-C16, W3-C17 |
- **cited:**
  - cid: W3-C16
    claim: Phonetisaurus trains and applies grapheme-to-phoneme models for speech recognition using the OpenFst framework.
    quote: This repository contains scripts suitable for training, evaluating and using grapheme-to-phoneme models for speech recognition using the OpenFst
      framework.
    tier: PRIMARY
    contested: False
    source: Phonetisaurus G2P
  - cid: W3-C17
    claim: Phonetisaurus is licensed under the BSD 3-Clause licence.
    quote: BSD-3-Clause license
    tier: PRIMARY
    contested: False
    source: Phonetisaurus G2P

### id: ab0a6147185e#c0670494b2

- **section:** 3.4 G2P options
- **sentence:** | Option | Method | Licence | Notes | cids |
- | g2p_en | Neural OOV prediction | Apache 2.0 | Python | W3-C13, W3-C14 |
- **cited:**
  - cid: W3-C13
    claim: g2p_en predicts pronunciations for out-of-vocabulary words with a neural network model.
    quote: For OOVs, we predict their pronunciations using our neural net model.
    tier: PRIMARY
    contested: False
    source: g2pE: A Simple Python Module for English Grapheme To Phoneme Conversion
  - cid: W3-C14
    claim: The g2p_en repository is licensed under Apache License 2.0.
    quote: License: Apache License 2.0
    tier: PRIMARY
    contested: False
    source: g2pE: A Simple Python Module for English Grapheme To Phoneme Conversion

### id: ce3ec51777cf#578b0790e8

- **section:** 3.4 G2P options
- **sentence:** | Option | Method | Licence | Notes | cids |
- | DeepPhonemizer | Dictionary first, Transformer for OOV | [NFD] | Same pattern as a custom TTS dictionary | W3-C15 |
- **cited:**
  - cid: W3-C15
    claim: DeepPhonemizer by default applies a stored word-phoneme dictionary first and uses its Transformer model only to predict out-of-dictionary words.
    quote: By default, the phonemizer stores a dictionary of word-phoneme mappings that is applied first, and it uses the Transformer model only to predict
      out-of-dictionary words.
    tier: PRIMARY
    contested: False
    source: DeepPhonemizer: grapheme to phoneme conversion with deep learning

### id: e93b79ac7e46#bf16528d00

- **section:** 3.4 G2P options
- **sentence:** | Option | Method | Licence | Notes | cids |
- | OpenPhonemizer | espeak-compatible IPA | Permissive, non-GPL use | Dictionary adds ~100 MB but is much faster | W3-C21, W3-C22 |
- **cited:**
  - cid: W3-C21
    claim: OpenPhonemizer is a permissively licensed phonemizer that replicates espeak's phonemizer and is designed as a drop-in replacement for it, meaning it
      can be used in software that is not GPL licensed.
    quote: a permissively licensed, open sourced, local ipa phonemizer (g2p) powered by deep learning. this phonemizer attempts to replicate the espeak
      phonemizer while remaining permissively-licensed. openphonemizer is designed to be a drop-in replacement for espeak's phonemizer. this means you can use
      deepphonemizer in your software even if your software is not gpl licensed.
    tier: PRIMARY
    contested: False
    source: OpenPhonemizer: espeak-compatible, permissively-licensed IPA phonemizer
  - cid: W3-C22
    claim: Loading OpenPhonemizer's built-in word/phoneme dictionary makes the model about 100 MB larger and use more memory, but much faster.
    quote: Please note that by default, OpenPhonemizer loads a built-in dictionary of words/phonemes. Because storage is quite inefficient, the model is ~100MB
      larger and uses more memory, however it is _much_ faster.
    tier: PRIMARY
    contested: False
    source: OpenPhonemizer: espeak-compatible, permissively-licensed IPA phonemizer

### id: 9f6a8e6c277c#ddbea65ea6

- **section:** 3.4 G2P options
- **sentence:** Traditional n-gram G2P was still largely favoured over seq2seq models [W3-C19].
- **cited:**
  - cid: W3-C19
    claim: Milde et al. found that, comparing individual models, traditional joint-sequence n-gram G2P (Sequitur) was still largely favored over their seq2seq
      models.
    quote: Our results still largely favor traditional joint sequence n-gram modelling (with Sequitur G2P) if individual models are com- pared, similarly to
      related work.
    tier: PRIMARY
    contested: False
    source: Multitask Sequence-to-Sequence Models for Grapheme-to-Phoneme Conversion

### id: a7e63c1c11d7#82e2234796

- **section:** 3.4 G2P options
- **sentence:** A combined n-best system reached 5.76% PER (secondary) [W3-C20].
- **cited:**
  - cid: W3-C20
    claim: On a stress-free CMUdict 0.7b test set, Milde et al.'s Table 3 lists Sequitur G2P (order 8) at 6.12% PER and 25.71% WER, the best single model, and
      an n-best system combination at 5.76% PER and 24.88% WER.
    quote:
    tier: SECONDARY
    contested: False
    source: Multitask Sequence-to-Sequence Models for Grapheme-to-Phoneme Conversion

### id: 23c05d441f0e#3352b33aa6

- **section:** 3.4 G2P options
- **sentence:** Even the best system gets about a quarter of words wrong at word level, so a hand-checked dictionary should take priority over G2P (inferred)
  [W3-C20, W3-C15].
- **cited:**
  - cid: W3-C20
    claim: On a stress-free CMUdict 0.7b test set, Milde et al.'s Table 3 lists Sequitur G2P (order 8) at 6.12% PER and 25.71% WER, the best single model, and
      an n-best system combination at 5.76% PER and 24.88% WER.
    quote:
    tier: SECONDARY
    contested: False
    source: Multitask Sequence-to-Sequence Models for Grapheme-to-Phoneme Conversion
  - cid: W3-C15
    claim: DeepPhonemizer by default applies a stored word-phoneme dictionary first and uses its Transformer model only to predict out-of-dictionary words.
    quote: By default, the phonemizer stores a dictionary of word-phoneme mappings that is applied first, and it uses the Transformer model only to predict
      out-of-dictionary words.
    tier: PRIMARY
    contested: False
    source: DeepPhonemizer: grapheme to phoneme conversion with deep learning

### id: 81e4b57641bc#5c363f78ab

- **section:** 3.5 Spelled letters and acronyms
- **sentence:** dictatr found AMI writes acronyms as spelled letters while Parakeet Unified writes words, which scores as errors [L1-C08].
- **cited:**
  - cid: L1-C08
    claim: dictatr's experiments found that AMI writes acronyms as spelled letters while Parakeet Unified writes them as words, which counts as errors.
    quote: **Scoring conventions:** AMI spells acronyms as letters ("T. V.", "L. C. D."). Unified writes "TV" and "LCD", which counts as errors
    tier: PRIMARY
    contested: False
    source: dictatr experiments/README.md at f813a3c

### id: 8d645fd897a2#7b74f828d1

- **section:** 3.5 Spelled letters and acronyms
- **sentence:** AMI's top substitutions are t → tv (84), l → lcd (39) and x → xml (21) [L1-C06].
- **cited:**
  - cid: L1-C06
    claim: On AMI headset clips, the top substitutions include t → tv (84), l → lcd (39), a → the (31) and x → xml (21).
    quote: Top substitutions on AMI headset (reference → hypothesis): t → tv (84); l → lcd (39); a → the (31); yep → yeah (30); that → it (29); yeah → no (25);
      kay → okay (25); yeah → yep (21); x → xml (21);
    tier: PRIMARY
    contested: False
    source: L1 error census of the shipped recognizer (_local/census.md, generated by _local/census.py)

### id: d6e06cb7503f#1ccbf26fc6

- **section:** 3.5 Spelled letters and acronyms
- **sentence:** Dragon assumes dictated letters are initials or acronyms, uppercase by default [W3-C24].
- **cited:**
  - cid: W3-C24
    claim: In Dragon's dictation mode, dictated letters are assumed to be initials or acronyms and are uppercase by default unless Dragon interprets the letter
      as a word such as "a".
    quote: Because **Dictation mode** is not optimal for spelling out words, it assumes dictated letters are initials or acronyms (see examples below). Letters
      are uppercase by default, unless Dragon interprets the letter as a word (such as "a").
    tier: PRIMARY
    contested: False
    source: Dictating letters (Dragon for Mac 6 help)

### id: 76c6b7ec0eac#2b97bc72ac

- **section:** 3.5 Spelled letters and acronyms
- **sentence:** It formats acronyms said as words (NATO) or as letters (HTML) [W3-C25].
- **cited:**
  - cid: W3-C25
    claim: Dragon recognizes many acronyms and formats them automatically, whether they are pronounced as words (NATO, AIDS) or as letters (HTML, BBC).
    quote: Dragon recognizes many acronyms and will automatically format them correctly. In Dictation mode, you can pronounce acronyms the way you would
      normally, whether they are pronounced as words (e.g. NATO, AIDS) or letters (e.g. HTML, BBC).
    tier: PRIMARY
    contested: False
    source: Dictating letters (Dragon for Mac 6 help)

### id: 2a6aa4fa7f55#328fd3b642

- **section:** 3.5 Spelled letters and acronyms
- **sentence:** Its spelling mode accepts only letters and numbers, reducing misinterpretation [W3-C23].
- **cited:**
  - cid: W3-C23
    claim: Dragon's spelling mode understands only letters and numbers, which makes it less likely to misinterpret speech.
    quote: spelling mode, however, will generally produce better results because: - it only understands letters and numbers, so it is less likely to
      misinterpret your speech.
    tier: PRIMARY
    contested: False
    source: Dictating letters (Dragon for Mac 6 help)

### id: 1a0a505f65ef#5f541d9ea3

- **section:** 3.5 Spelled letters and acronyms
- **sentence:** A lightweight seq2seq spelling generator beat an LM-driven rule baseline for spoken name capture [W3-C26].
- **cited:**
  - cid: W3-C26
    claim: A lightweight seq2seq system that generates a name spelling from varied user input outperforms a strong LM-driven rule-based baseline for spoken name
      capture.
    quote: capture the person names from the caller utterances in response to the prompt "say and spell your first/last name". inspired from work on spell
      correction, disfluency removal and text normalization, we propose a lightweight seq-2-seq system which generates a name spell from a varying user input.
      our proposed method outperforms the strong baseline which is based on lm-driven rule-based approach.
    tier: PRIMARY
    contested: False
    source: Seq-2-Seq based Refinement of ASR Output for Spoken Name Capture

### id: 5b441a8c83f5#b4f6b0b3a8

- **section:** 3.6 Decode-time biasing
- **sentence:** sherpa-onnx hotwords need modified_beam_search; greedy does not support them [W1-C11]. dictatr's Parakeet decodes greedily [L1-C11].
- **cited:**
  - cid: W1-C11
    claim: sherpa-onnx hotwords require the modified_beam_search decoding method; the default greedy_search does not support hotwords.
    quote: Also, you have to change the decoding method to `modified_beam_search` to use hotwords. The default decoding method `greedy_search` does not support
      hotwords.
    tier: PRIMARY
    contested: False
    source: Hotwords (Contextual biasing) — sherpa 1.3 documentation
  - cid: L1-C11
    claim: dictatr's offline English Parakeet transducer recognizer decodes greedily.
    quote: offline is the english parakeet transducer recognizer. it is safe for // concurrent use; decodes are serialized. // // it decodes greedily.
    tier: PRIMARY
    contested: False
    source: dictatr internal/speech/engines.go at f813a3c

### id: 1811b3012dae#f1d4e7d251

- **section:** 3.6 Decode-time biasing
- **sentence:** The 1.13.8 Go config offers both methods, hotwords file and score [L1-C15].
- **cited:**
  - cid: L1-C15
    claim: sherpa-onnx 1.13.8's Go offline recognizer config offers greedy_search or modified_beam_search decoding plus hotwords file and score, blank penalty,
      rule FSTs/FARs and a homophone replacer.
    quote: // Valid decoding method: greedy_search, modified_beam_search DecodingMethod string // Used only when DecodingMethod is modified_beam_search.
      MaxActivePaths int HotwordsFile string HotwordsScore float32 BlankPenalty float32 RuleFsts string RuleFars string Hr HomophoneReplacerConfig
    tier: PRIMARY
    contested: False
    source: sherpa-onnx Go bindings v1.13.8 (sherpa_onnx.go, Linux module)

### id: 9f99ace1b7e2#d8c65b4e1e

- **section:** 3.6 Decode-time biasing
- **sentence:** The shipped library contains a NeMo-transducer beam decoder [L1-C19, W1-C13].
- **cited:**
  - cid: L1-C19
    claim: The sherpa-onnx 1.13.8 library that dictatr ships contains a modified-beam-search decoder for NeMo transducers.
    quote: The shipped sherpa-onnx 1.13.8 C API library contains the class OfflineTransducerModifiedBeamSearchNeMoDecoder.
    tier: PRIMARY
    contested: False
    source: L1 local probes: installed model files and shipped sherpa-onnx decoder classes (_local/probes.md)
  - cid: W1-C13
    claim: sherpa-onnx PR #3077 adds a modified beam search decoder for NeMo transducer models, including TDT models like Parakeet, which enables hotwords for
      them.
    quote: adds offlinetransducermodifiedbeamsearchnemodecoder class that implements modified beam search decoding for nemo transducer models (including tdt
      models like parakeet) - enables hotwords/context biasing support for nemo transducers via the existing contextgraph infrastructure
    tier: PRIMARY
    contested: False
    source: Add modified beam search and hotwords support for NeMo transducer models (#3077)

### id: dd969e007074#be7e59cc18

- **section:** 3.6 Decode-time biasing
- **sentence:** Locally, beam search scored 12.06% WER against 10.28% greedy with the same windows [L1-C07].
- **cited:**
  - cid: L1-C07
    claim: In dictatr's experiments, modified beam search on decode windows scored 12.06% WER against 10.28% for greedy decoding with the same window options.
    quote: `pv-beam`: modified beam search on windows, 12.06% against 10.28% greedy in `pc-3,20,0.6,1.0`.
    tier: PRIMARY
    contested: False
    source: dictatr experiments/README.md at f813a3c

### id: 831d2514960d#44f6bd00bb

- **section:** 3.6 Decode-time biasing
- **sentence:** Plain-word hotwords failed to encode and were skipped; BPE pieces worked [L1-C22].
- **cited:**
  - cid: L1-C22
    claim: For the installed Parakeet model, hotwords written as plain words failed to encode and were skipped, while the same word written as BPE pieces
      encoded without error.
    quote: Hotwords written as plain words (Schengen, Shenzhen) failed to encode for the installed model and were skipped; the same word written as BPE pieces
      encoded without error.
    tier: PRIMARY
    contested: False
    source: L1 local probes: installed model files and shipped sherpa-onnx decoder classes (_local/probes.md)

### id: a0d4cec6acf8#083733bf2f

- **section:** 3.6 Decode-time biasing
- **sentence:** Greedy wrote Schengen as Shigen, Schingen and Shenzhen [L1-C23].
- **cited:**
  - cid: L1-C23
    claim: Greedy Parakeet decoding wrote Schengen as Shigen and Schingen in one FLEURS recording and as Shenzhen twice in another.
    quote: Greedy decoding wrote Schengen as Shigen and Schingen in fleurs-0073.wav and as Shenzhen twice in fleurs-0104.wav.
    tier: PRIMARY
    contested: False
    source: L1 local probes: installed model files and shipped sherpa-onnx decoder classes (_local/probes.md)

### id: 84c734a1e6e1#8370cc74e0

- **section:** 3.6 Decode-time biasing
- **sentence:** At score 3, beam search fixed one of two Schengen errors and none of the Shenzhen ones [L1-C24].
- **cited:**
  - cid: L1-C24
    claim: At hotword score 3, sherpa-onnx modified beam search corrected one of two Schengen errors in one recording and none of the Shenzhen errors in the
      other.
    quote: At hotword score 3, modified beam search corrected the second Schengen in fleurs-0073.wav but not the first, and left both Shenzhen errors in
      fleurs-0104.wav.
    tier: PRIMARY
    contested: False
    source: L1 local probes: installed model files and shipped sherpa-onnx decoder classes (_local/probes.md)

### id: 7e90d87c5a2f#8bd4047a7d

- **section:** 3.6 Decode-time biasing
- **sentence:** At scores 5 and 8 it emitted hundreds of repeated hotword tokens on every file, including one without the word [L1-C25].
- **cited:**
  - cid: L1-C25
    claim: At hotword scores 5 and 8, sherpa-onnx modified beam search emitted hundreds of repeated hotword tokens on all probed files, including one whose
      reference lacks the word.
    quote: At hotword score 5 and 8, modified beam search emitted hundreds of repeated Schengen tokens on all three files, including fleurs-0000.wav, whose
      reference does not contain Schengen (511 and 1197 tokens against 41).
    tier: PRIMARY
    contested: False
    source: L1 local probes: installed model files and shipped sherpa-onnx decoder classes (_local/probes.md)

### id: 886bbdd09a27#de4776e646

- **section:** 3.6 Decode-time biasing
- **sentence:** The PR author also found hotwords either raised hallucination and WER or rarely fired (contested) [W1-C16].
- **cited:**
  - cid: W1-C16
    claim: The author of sherpa-onnx PR #3077 reported that tuning hotwords either raised hallucination and WER too much or made the hotwords rarely take
      effect.
    quote: Whenever I get it to actually utilize the hotwords to a level that would make them useful, it increases hallucination and WER too much. On the flip
      side, whenever I tune it to be more stable, the hotwords very rarely take hold, making hotwords as a feature fairly useless to begin with.
    tier: PRIMARY
    contested: True
    source: Why parakeet (transducer model) can't support hotwords? (#2541)

### id: 9d3768b4acd1#fd4855ecbd

- **section:** 3.6 Decode-time biasing
- **sentence:** A user saw digit strings corrupted under beam search while greedy was almost always correct (contested) [W1-C17].
- **cited:**
  - cid: W1-C17
    claim: A user reported that repeated 'four four two four one' utterances came out as 'four four one', 'four four four' or 'four two four one', while
      standard greedy search was almost always correct.
    quote: When I say "four four two four one" over and over I get results like "four four one", "four four four", "four two four one". When I use the standard
      greedy search it is pretty much exactly correct every time.
    tier: PRIMARY
    contested: True
    source: Why parakeet (transducer model) can't support hotwords? (#2541)

### id: 723ead289e13#c570f48195

- **section:** 3.6 Decode-time biasing
- **sentence:** The Aho-Corasick graph boosts partial matches and cancels the boost if no hotword completes [W1-C12].
- **cited:**
  - cid: W1-C12
    claim: sherpa-onnx's Aho-Corasick hotword graph boosts a path on any partial match and cancels the accumulated boost if the path fails to complete a
      hotword.
    quote: we will boost the path when any partial sequence is matched, if the path finally fails to full match any hotwords, the boosted score will be canceled
    tier: PRIMARY
    contested: False
    source: Hotwords (Contextual biasing) — sherpa 1.3 documentation

### id: da4588ae8451#07398002dc

- **section:** 3.6 Decode-time biasing
- **sentence:** NeMo says key phrases must match the model's capitalization [W1-C15].
- **cited:**
  - cid: W1-C15
    claim: NeMo's docs say key phrases must be capitalized in advance for models that output capitalization by default, such as parakeet-tdt-0.6b-v2, including
      full capitalization of abbreviations.
    quote: for ASR models that support capitalization by default (e.g., Canary or parakeet-tdt-0.6b-v2), you need to capitalize all the key phrases in advance
      (and capitalize the full word for abbreviations).
    tier: PRIMARY
    contested: False
    source: Word Boosting — NeMo-Speech

### id: 85e6010b0387#401cdc1a47

- **section:** 3.6 Decode-time biasing
- **sentence:** Greedy-compatible GPU-PB boosting raised key-phrase F-score 8–10% absolute greedy, 17–23% with beam, and improved overall WER [W1-C01].
- **cited:**
  - cid: W1-C01
    claim: GPU-PB phrase boosting improved key-phrase F-score by 8-10% absolute with greedy decoding and 17-23% absolute with beam search, with an additional
      improvement in overall WER relative to no boosting.
    quote: The obtained results showed an improvement of key phrases recognition (F-score) by 8-10% in greedy and 17-23% absolute in beam search decoding, with
      an additional improvement in overall WER relative to the baseline without phrase-boosting.
    tier: PRIMARY
    contested: False
    source: TurboBias: Universal ASR Context-Biasing powered by GPU-accelerated Phrase-Boosting Tree

### id: e54507dc75e0#29a3ed0d2d

- **section:** 3.6 Decode-time biasing
- **sentence:** It cost 2–5% RTFx with lists up to 1,000 phrases [W1-C02].
- **cited:**
  - cid: W1-C02
    claim: GPU-PB slowed decoding by an average of 2-5% RTFx across all models and datasets tested, including context lists of up to 1000 phrases, even with
      beam search.
    quote: GPU-PB demonstrated an average slowdown of 2-5% in RTFx across all ASR models and datasets considered (including test sets with a context list size
      of up to 1000 phrases – MultiMed), even in the case of beam search.
    tier: PRIMARY
    contested: False
    source: TurboBias: Universal ASR Context-Biasing powered by GPU-accelerated Phrase-Boosting Tree

### id: 0e87ea7633b8#6a0ad923ca

- **section:** 3.6 Decode-time biasing
- **sentence:** Gains were largest where key phrases were dense [W1-C03].
- **cited:**
  - cid: W1-C03
    claim: GPU-PB's overall WER gain was largest on CSTalks, the test set with the highest density of context-list key phrases.
    quote: GPU-PB improved the accuracy of key phrase recognition (F-score) and also achieved additional improvements in overall speech recognition accuracy
      (WER) for almost all cases considered. This effect is most noticeable for the CSTalks dataset, as it has the highest density of key phrases from the
      context list, for which recognition accuracy can be improved.
    tier: PRIMARY
    contested: False
    source: TurboBias: Universal ASR Context-Biasing powered by GPU-accelerated Phrase-Boosting Tree

### id: 8aa1d6cb7efe#492c3bda50

- **section:** 3.6 Decode-time biasing
- **sentence:** Greedy boosting can degrade words outside the list [W1-C22].
- **cited:**
  - cid: W1-C22
    claim: TurboBias notes that greedy decoding with GPU-PB can degrade the accuracy of words that are not in the context list.
    quote: Another feature of greedy decoding with GPU-PB for all ASR models is the potential for recognition accuracy degradation of words not included in the
      context list.
    tier: PRIMARY
    contested: False
    source: TurboBias: Universal ASR Context-Biasing powered by GPU-accelerated Phrase-Boosting Tree

### id: d5ed57c55bf2#9a88d5c217

- **section:** 3.6 Decode-time biasing
- **sentence:** CTC-WS gave the best greedy accuracy but needs full audio [W1-C08].
- **cited:**
  - cid: W1-C08
    claim: In TurboBias's comparison, CTC-WS gave the best accuracy in greedy decoding, but its word detector needs the full audio file, which limits it to
      non-streaming use.
    quote: The CTC-WS approach showed the best accuracy in greedy decoding due to the presence of an additional word detector, which requires access to the full
      audio file. This limitation restricts the use of CTC-WS in streaming mode.
    tier: PRIMARY
    contested: False
    source: TurboBias: Universal ASR Context-Biasing powered by GPU-accelerated Phrase-Boosting Tree

### id: 5a9705a5d673#9caef95339

- **section:** 3.6 Decode-time biasing
- **sentence:** It replaces greedy spans with context-graph matches [W1-C06].
- **cited:**
  - cid: W1-C06
    claim: CTC-WS matches CTC log-probabilities against a compact context graph to find biasing candidates and replaces the corresponding greedy-recognition
      spans with valid candidates.
    quote: The proposed method matches CTC log-probabilities against a compact context graph to detect potential context-biasing candidates. The valid
      candidates then replace their greedy recognition counterparts in corresponding frame intervals.
    tier: PRIMARY
    contested: False
    source: Fast Context-Biasing for CTC and Transducer ASR models with CTC-based Word Spotter

### id: ae53944c8b93#f460131672

- **section:** 3.6 Decode-time biasing
- **sentence:** It needs a hybrid Transducer-CTC model [W1-C07].
- **cited:**
  - cid: W1-C07
    claim: A hybrid Transducer-CTC model enables applying CTC-WS to the Transducer model.
    quote: A Hybrid Transducer-CTC model enables the CTC-WS application for the Transducer model.
    tier: PRIMARY
    contested: False
    source: Fast Context-Biasing for CTC and Transducer ASR models with CTC-based Word Spotter

### id: 52792421bda4#851b01d9f7

- **section:** 3.6 Decode-time biasing
- **sentence:** The installed export is RNN-T only, no CTC head reported [L1-C26, L1-C18].
- **cited:**
  - cid: L1-C26
    claim: The installed Parakeet Unified export is an RNN-T model (EncDecRNNTBPEModel) whose joiner outputs 1025 classes (1024 tokens plus blank) with no
      duration outputs, so it is not a TDT model.
    quote: The installed Parakeet Unified export is an RNN-T model (encoder metadata model_type EncDecRNNTBPEModel) whose joiner outputs 1025 classes, the
      1024-token vocabulary plus blank, with no duration outputs, so it is not a TDT model.
    tier: PRIMARY
    contested: False
    source: L1 local probes: installed model files and shipped sherpa-onnx decoder classes (_local/probes.md)
  - cid: L1-C18
    claim: The installed Parakeet Unified model directory contains exactly decoder.int8.onnx, encoder.int8.onnx, joiner.int8.onnx and tokens.txt.
    quote: The installed Parakeet Unified model directory contains exactly these files: decoder.int8.onnx encoder.int8.onnx joiner.int8.onnx tokens.txt
    tier: PRIMARY
    contested: False
    source: L1 local probes: installed model files and shipped sherpa-onnx decoder classes (_local/probes.md)

### id: 8f73bab42742#86ee6b3290

- **section:** 3.6 Decode-time biasing
- **sentence:** A CTC "unified" variant appears in NVIDIA's catalog (secondary) [W1-C10].
- **cited:**
  - cid: W1-C10
    claim: NVIDIA's NGC catalog lists a model named parakeet-ctc-riva-0-6b-unified-en-us, suggesting a CTC variant exists in the 'unified' 0.6B English line.
    quote:
    tier: SECONDARY
    contested: False
    source: NGC Catalog: parakeet-ctc-riva-0-6b-unified-en-us

### id: d7a65710762f#798427fa23

- **section:** 3.6 Decode-time biasing
- **sentence:** Keyword biasing improved named entities 14.6–22% relative but not overall WER (contested) [W1-C18].
- **cited:**
  - cid: W1-C18
    claim: In Thorbecke et al., keyword biasing gave the biggest named-entity improvement (14.6% DefinedAI, 22% Earnings21 relative to baseline), yet overall
      WER did not improve or even degraded, e.g., on Earnings21.
    quote: sf-ac of n-gram lm+keywords the biggest improvement on nes is always achieved with keyword biasing: 14.6% for definedai and 22% for earnings21 of
      relative improvement w.r.t. baseline (tab. ii). yet, the overall wer does not improve or even degrades, e.g., in the case of earnings21.
    tier: PRIMARY
    contested: True
    source: LM-assisted keyword biasing with Aho-Corasick algorithm for Transducer-based ASR

### id: 9839f3e994a6#f2740484d7

- **section:** 3.6 Decode-time biasing
- **sentence:** Adding an n-gram LM recovered 1–21.6% [W1-C19].
- **cited:**
  - cid: W1-C19
    claim: Combining keyword biasing with an n-gram LM improved overall WER relative to keyword biasing alone by 3.8%, 21.6%, 3.6%, 3.9%, 1% and 2.6% on
      DefinedAI, Earnings21 and CommonVoice EN, DE, FR, ES.
    quote: The overall WER is improved if keyword biasing is combined with n-gram LM: relative improvement w.r.t. keyword biasing alone is by 3.8%, 21.6%, 3.6%,
      3.9%, 1%, and 2.6% for DefinedAI, Earnings21, and CommonVoice EN, DE, FR, and ES respectively.
    tier: PRIMARY
    contested: False
    source: LM-assisted keyword biasing with Aho-Corasick algorithm for Transducer-based ASR

