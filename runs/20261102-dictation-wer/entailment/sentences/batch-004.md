# Entailment batch batch-004: sentences mode, rubric v4
This view has 857 lines and 50 items. The file reader shows at most 300 lines per call: read every line, paging with ranges such as `:301-600`, before writing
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
Write one JSON row per item to verdicts/<JUDGE>/batch-004.jsonl, with the label under the key "verdict": {"id": "<item id>", "verdict": "<label>", "reason":
"<one sentence>"} plus any fields the rubric adds.

## Items

### id: 7ab3ecaa0cd8#3d655b36a9

- **section:** 4.3 Results on ASR output: strong vs weak baselines
- **sentence:** Its noisy test data was made by mixing noise into clean audio (contested) [W4-C14].
- **cited:**
  - cid: W4-C14
    claim: For G-SPIN's experimental setup (Loquacious-set), parallel noisy-clean pairs were created by injecting environmental and ambient noise samples into
      clean audio.
    quote: for our experimental setup, we use loquacious-set parcollet et al. (2025), which contains noisy and clean output, making it perfect for our use case.
      to create parallel noisy-clean pairs, we systematically injected pure environmental and ambient noise samples into the clean audio.
    tier: PRIMARY
    contested: True
    source: Graph-Based Phonetic Error Correction of Noisy ASR

### id: 5b409f2e5a8c#d6f311d703

- **section:** 4.3 Results on ASR output: strong vs weak baselines
- **sentence:** A call-transcript correction app resolved 60.3% of targeted errors (95% CI .469–.738) on 500 surveys [W4-C16].
- **cited:**
  - cid: W4-C16
    claim: Manually tested on a subset of 500 surveys with verification data, the transcript-correction algorithm resolved 60.3% of the errors of interest (95%
      CI [.469, .738]).
    quote: We manually tested the app on a subset of 500 surveys for which we had verification data. Among these transcripts, the algorithm successfully
      resolved 60.3% of the errors of interest (95% CI [.469, .738]).
    tier: PRIMARY
    contested: False
    source: Disambiguation and Error Resolution in Call Transcripts

### id: 54ee14417956#d9a94eeab7

- **section:** 4.3 Results on ASR output: strong vs weak baselines
- **sentence:** It needed the two previous words, the candidate and the next word as input [W4-C17].
- **cited:**
  - cid: W4-C17
    claim: The transcript-correction app required the user to input the previous two words, the candidate word, and the following word.
    quote: The user inputs the previous two words, the candidate word, and the following word.
    tier: PRIMARY
    contested: False
    source: Disambiguation and Error Resolution in Call Transcripts

### id: ead42476cba2#18b8179145

- **section:** 4.3 Results on ASR output: strong vs weak baselines
- **sentence:** Its offline recognizer decodes greedily [L1-C11].
- **cited:**
  - cid: L1-C11
    claim: dictatr's offline English Parakeet transducer recognizer decodes greedily.
    quote: offline is the english parakeet transducer recognizer. it is safe for // concurrent use; decodes are serialized. // // it decodes greedily.
    tier: PRIMARY
    contested: False
    source: dictatr internal/speech/engines.go at f813a3c

### id: ba26c1827516#be7e59cc18

- **section:** 4.3 Results on ASR output: strong vs weak baselines
- **sentence:** Modified beam search on windows scored 12.06% WER against 10.28% greedy [L1-C07].
- **cited:**
  - cid: L1-C07
    claim: In dictatr's experiments, modified beam search on decode windows scored 12.06% WER against 10.28% for greedy decoding with the same window options.
    quote: `pv-beam`: modified beam search on windows, 12.06% against 10.28% greedy in `pc-3,20,0.6,1.0`.
    tier: PRIMARY
    contested: False
    source: dictatr experiments/README.md at f813a3c

### id: 1112e7118c59#d5939098f8

- **section:** 4.3 Results on ASR output: strong vs weak baselines
- **sentence:** Any disambiguator should therefore work on the 1-best text (inferred) [L1-C07, L1-C11].
- **cited:**
  - cid: L1-C07
    claim: In dictatr's experiments, modified beam search on decode windows scored 12.06% WER against 10.28% for greedy decoding with the same window options.
    quote: `pv-beam`: modified beam search on windows, 12.06% against 10.28% greedy in `pc-3,20,0.6,1.0`.
    tier: PRIMARY
    contested: False
    source: dictatr experiments/README.md at f813a3c
  - cid: L1-C11
    claim: dictatr's offline English Parakeet transducer recognizer decodes greedily.
    quote: offline is the english parakeet transducer recognizer. it is safe for // concurrent use; decodes are serialized. // // it decodes greedily.
    tier: PRIMARY
    contested: False
    source: dictatr internal/speech/engines.go at f813a3c

### id: bcfdd5ddb6e3#4cec5a9d7a

- **section:** 4.4 Small on-device encoders
- **sentence:** | Model | Size | Latency | Conditions | Cids |
- | MobileBERT | [NFD] | 62 ms | Pixel 4; GLUE 77.7, 0.6 below BERT-base | W4-C18 |
- **cited:**
  - cid: W4-C18
    claim: MobileBERT reaches a GLUE score of 77.7, 0.6 below BERT-base, with 62 ms latency on a Pixel 4 phone.
    quote: On the natural language inference tasks of GLUE, MobileBERT achieves a GLUEscore o 77.7 (0.6 lower than BERT_BASE), and 62 ms latency on a Pixel 4
      phone.
    tier: PRIMARY
    contested: False
    source: MobileBERT: a Compact Task-Agnostic BERT for Resource-Limited Devices

### id: d88114ad40a4#48028337de

- **section:** 4.4 Small on-device encoders
- **sentence:** | Model | Size | Latency | Conditions | Cids |
- | TinyBERT-4L | 14.3M params, 55 MB | 18 ms CPU | single sample, 50–100 runs, Colab CPU | W4-C19, W4-C22 |
- **cited:**
  - cid: W4-C19
    claim: In one 2026 CPU benchmark, TinyBERT-4L had 14.3M parameters, a 55 MB size and 18 ms CPU latency.
    quote: At 14.3M parameters, 55 MB, and 18 ms CPU latency, TinyBERT-4L achieves 87.8% F1 on C-MAPSS
    tier: PRIMARY
    contested: False
    source: Lightweight Transformer Models for On-Device Fault Detection: A Benchmark Study on Resource-Constrained Deployment
  - cid: W4-C22
    claim: The benchmark measured single-sample CPU inference latency, averaged over 50-100 runs with warmup, on both a T4 GPU and a Colab CPU.
    quote: CPU inference latency (single-sample, averaged over 50–100 runs with warmup), measured on both T4 GPU and Colab CPU.
    tier: PRIMARY
    contested: False
    source: Lightweight Transformer Models for On-Device Fault Detection: A Benchmark Study on Resource-Constrained Deployment

### id: c1df09cc82a1#597a8589ca

- **section:** 4.4 Small on-device encoders
- **sentence:** | Model | Size | Latency | Conditions | Cids |
- | TinyBERT-4L INT8 | 41 MB | negligible change | 86.9% F1 on a fault-detection task | W4-C20 |
- **cited:**
  - cid: W4-C20
    claim: INT8 quantization shrank TinyBERT-4L from 55 MB to 41 MB (25% size reduction) at 86.9% F1 with negligible latency change.
    quote: finding 3: int8 quantization preserves accuracy with meaningful size reduction. tinybert-4l + int8 achieves 86.9% f1 at 41 mb (25% size reduction
      from 55 mb) with negligible latency change.
    tier: PRIMARY
    contested: False
    source: Lightweight Transformer Models for On-Device Fault Detection: A Benchmark Study on Resource-Constrained Deployment

### id: fdf23c2fb65f#379f524efa

- **section:** 4.4 Small on-device encoders
- **sentence:** | Model | Size | Latency | Conditions | Cids |
- | DistilBERT INT8 | 255 MB → 132 MB | [NFD] | 1.8% F1 loss | W4-C21 |
- **cited:**
  - cid: W4-C21
    claim: INT8 quantization reduced DistilBERT from 255 MB to 132 MB (48% reduction) with a 1.8% F1 loss.
    quote: distilbert + int8 reduces from 255 mb to 132 mb (48% reduction) with 1.8% f1 loss.
    tier: PRIMARY
    contested: False
    source: Lightweight Transformer Models for On-Device Fault Detection: A Benchmark Study on Resource-Constrained Deployment

### id: 70871317d949#5c12e5b69f

- **section:** 4.4 Small on-device encoders
- **sentence:** | Model | Size | Latency | Conditions | Cids |
- | ELECTRA-small | ~14M params (secondary) | [NFD] | — | W4-C24 |
- **cited:**
  - cid: W4-C24
    claim: The small ELECTRA model has about 14M parameters.
    quote:
    tier: SECONDARY
    contested: False
    source: ELECTRA - Hugging Face Transformers docs

### id: a8caa2c00f6f#b7448319d9

- **section:** 4.4 Small on-device encoders
- **sentence:** These figures come from non-ASR tasks and other hardware [W4-C18, W4-C22].
- **cited:**
  - cid: W4-C18
    claim: MobileBERT reaches a GLUE score of 77.7, 0.6 below BERT-base, with 62 ms latency on a Pixel 4 phone.
    quote: On the natural language inference tasks of GLUE, MobileBERT achieves a GLUEscore o 77.7 (0.6 lower than BERT_BASE), and 62 ms latency on a Pixel 4
      phone.
    tier: PRIMARY
    contested: False
    source: MobileBERT: a Compact Task-Agnostic BERT for Resource-Limited Devices
  - cid: W4-C22
    claim: The benchmark measured single-sample CPU inference latency, averaged over 50-100 runs with warmup, on both a T4 GPU and a Colab CPU.
    quote: CPU inference latency (single-sample, averaged over 50–100 runs with warmup), measured on both T4 GPU and Colab CPU.
    tier: PRIMARY
    contested: False
    source: Lightweight Transformer Models for On-Device Fault Detection: A Benchmark Study on Resource-Constrained Deployment

### id: 2444c68b7fde#ec62334512

- **section:** 4.4 Small on-device encoders
- **sentence:** Latency on the Ryzen 8845H is unmeasured (inferred) [W4-C19, W4-C20].
- **cited:**
  - cid: W4-C19
    claim: In one 2026 CPU benchmark, TinyBERT-4L had 14.3M parameters, a 55 MB size and 18 ms CPU latency.
    quote: At 14.3M parameters, 55 MB, and 18 ms CPU latency, TinyBERT-4L achieves 87.8% F1 on C-MAPSS
    tier: PRIMARY
    contested: False
    source: Lightweight Transformer Models for On-Device Fault Detection: A Benchmark Study on Resource-Constrained Deployment
  - cid: W4-C20
    claim: INT8 quantization shrank TinyBERT-4L from 55 MB to 41 MB (25% size reduction) at 86.9% F1 with negligible latency change.
    quote: finding 3: int8 quantization preserves accuracy with meaningful size reduction. tinybert-4l + int8 achieves 86.9% f1 at 41 mb (25% size reduction
      from 55 mb) with negligible latency change.
    tier: PRIMARY
    contested: False
    source: Lightweight Transformer Models for On-Device Fault Detection: A Benchmark Study on Resource-Constrained Deployment

### id: 2d7d0b76dbfc#fcee46552e

- **section:** 4.5 Building confusion sets
- **sentence:** CMU hosts a General American English homophone list based on Townsend's 1975 handbook [W4-C26].
- **cited:**
  - cid: W4-C26
    claim: The CMU AI Repository hosts a list of General American English homophones based on Townsend's 1975 Handbook of Homophones.
    quote: this directory contains a list of homophones in "general american english". homophones are words that "sound the same" but are spelled differently.
      for example, "bear" and "bare" are homophones, but "bear" (noun) and "bear" (verb) are not. this list is based on the book "handbook of homophones" by
      william cameron townsend, 1975.
    tier: PRIMARY
    contested: False
    source: HOMOPHONES: List of homophones in General American English

### id: a89d241dce26#958116f44b

- **section:** 4.5 Building confusion sets
- **sentence:** CMUdict may be used for any purpose without restriction [W4-C27].
- **cited:**
  - cid: W4-C27
    claim: CMUdict may be used for any research or commercial purpose without restriction.
    quote: Use of this dictionary for any research or commercial purpose is completely unrestricted.
    tier: PRIMARY
    contested: False
    source: cmusphinx/cmudict: CMU US English Dictionary

### id: 824e77567518#7a7da692f1

- **section:** 4.5 Building confusion sets
- **sentence:** Van Gysel et al. learned phonetic confusion and insertion probabilities by aligning phonetic hypotheses to ground-truth transcripts [W4-C25].
  dictatr could mine pairs the same way from its own census output (inferred) [W4-C25, L1-C05]. sherpa-onnx 1.13.8 also ships a homophone replacer that takes a
  lexicon and rule FSTs [L1-C15, L1-C17].
- **cited:**
  - cid: W4-C25
    claim: Phonetic confusion (emission) and insertion probabilities for the phonetic search were learned by aligning phonetic hypotheses with ground-truth
      transcriptions and estimating the confusion probabilities directly from the alignment.
    quote: 2.1.2. phonetic confusion, deletion and insertion the emission probabilities p (o ∣ o ' ) with o,o ' ∈ p ̄ and insertion probability p ins are
      learned by aligning phonetic hypothesis and ground-truth transcriptions and estimating the confusion probabilities directly from the alignment [22].
    tier: PRIMARY
    contested: False
    source: Phonetically-Augmented Discriminative Rescoring for Voice Search Error Correction
  - cid: L1-C05
    claim: The dictation-set top substitutions include the → a (2), kundalini → kadali (2), schengen → shenzhen (1) and asus → asis (1).
    quote: Top substitutions on the dictation set (reference → hypothesis): the → a (2); kundalini → kadali (2); schengen → shenzhen (1); purposefully →
      purposely (1); rip → rib (1); pa → pay (1); amb → am (1); tunafish → tuna (1); etc → fish (1); year → years (1); asus → asis (1); eee → epc (1).
    tier: PRIMARY
    contested: False
    source: L1 error census of the shipped recognizer (_local/census.md, generated by _local/census.py)
  - cid: L1-C15
    claim: sherpa-onnx 1.13.8's Go offline recognizer config offers greedy_search or modified_beam_search decoding plus hotwords file and score, blank penalty,
      rule FSTs/FARs and a homophone replacer.
    quote: // Valid decoding method: greedy_search, modified_beam_search DecodingMethod string // Used only when DecodingMethod is modified_beam_search.
      MaxActivePaths int HotwordsFile string HotwordsScore float32 BlankPenalty float32 RuleFsts string RuleFars string Hr HomophoneReplacerConfig
    tier: PRIMARY
    contested: False
    source: sherpa-onnx Go bindings v1.13.8 (sherpa_onnx.go, Linux module)
  - cid: L1-C17
    claim: sherpa-onnx 1.13.8's Go homophone replacer config takes a lexicon and rule FSTs, and its dictionary-directory field is unused.
    quote: DictDir string // unused Lexicon string RuleFsts string
    tier: PRIMARY
    contested: False
    source: sherpa-onnx Go bindings v1.13.8 (sherpa_onnx.go, Linux module)

### id: 6160e68fcb79#d0b364ac7e

- **section:** 4.6 False alarms and over-correction
- **sentence:** A value of 100 nearly eliminated false alarms while missing about 8% of errors; the chosen 10 balanced the two [W4-C30].
- **cited:**
  - cid: W4-C30
    claim: On the threshold trade-off chart (Figure 3), a value of 100 could almost entirely eliminate false alarms while missing only about 8% of RWSEs,
      whereas the chosen value of 10 balances the two.
    quote: figure 3 shows the resulting trade-off. interestingly, our intuitive choice of 10 is already a sensible one striking a good balance between missing
      out on detection and producing too many false alarms. the chart also shows that e.g. with a value of 100, we could almost entirely eliminate false alarms
      and only miss about 8% of rwses.
    tier: PRIMARY
    contested: False
    source: Transformer-Based Real-Word Spelling Error Feedback with Configurable Confusion Sets

### id: 9e1d798305de#4767255160

- **section:** 4.6 False alarms and over-correction
- **sentence:** On learner text, the false-alarm rate rose about 100-fold over news, from .001 to .107 [W4-C31].
- **cited:**
  - cid: W4-C31
    claim: On learner text (EDUCATIONAL), the detector's false-alarm rate was about 100 times higher than on news, rising from .001 to .107.
    quote: Also on the EDUCATIONAL dataset, the false-alarm rate increases about 100-fold compared to the NEWS dataset (from .001 to .107).
    tier: PRIMARY
    contested: False
    source: Transformer-Based Real-Word Spelling Error Feedback with Configurable Confusion Sets

### id: f9b8e47e9f39#ff00dda724

- **section:** 4.6 False alarms and over-correction
- **sentence:** On documented Wikipedia errors, false alarms and misses rose by an order of magnitude [W4-C32].
- **cited:**
  - cid: W4-C32
    claim: False alarms and misses, very low on the news datasets, increased by one order of magnitude on datasets of documented real-word spelling errors from
      Wikipedia.
    quote: we generally see very low false-alarm and miss rates on the news datasets. false alarms and misses increase by one order of magnitude on the datasets
      of documented rwses from wikipedia.
    tier: PRIMARY
    contested: False
    source: Transformer-Based Real-Word Spelling Error Feedback with Configurable Confusion Sets

### id: df178e38b803#083733bf2f

- **section:** 4.6 False alarms and over-correction
- **sentence:** Names like Schengen were written as Shigen, Schingen and Shenzhen by greedy Parakeet decoding [L1-C23].
- **cited:**
  - cid: L1-C23
    claim: Greedy Parakeet decoding wrote Schengen as Shigen and Schingen in one FLEURS recording and as Shenzhen twice in another.
    quote: Greedy decoding wrote Schengen as Shigen and Schingen in fleurs-0073.wav and as Shenzhen twice in fleurs-0104.wav.
    tier: PRIMARY
    contested: False
    source: L1 local probes: installed model files and shipped sherpa-onnx decoder classes (_local/probes.md)

### id: 4140059a074b#245c9d2225

- **section:** 4.6 False alarms and over-correction
- **sentence:** A checker with Shenzhen in a set could "fix" a correct Shenzhen, or the reverse (inferred) [L1-C05, L1-C23].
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

### id: b1dda336199d#3a2c7131fc

- **section:** 4.6 False alarms and over-correction
- **sentence:** Hotword score 3 fixed one of four errors [L1-C24], and scores 5 and 8 emitted hundreds of repeated tokens [L1-C25].
- **cited:**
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

### id: 5f76761d6398#4bad72dde1

- **section:** 4.7 What this means for dictatr
- **sentence:** Exact homophones are 1.9% of dictation errors and 4.4% on FLEURS [L1-C02, L1-C03].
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

### id: f5994ac0e639#678c559722

- **section:** 4.7 What this means for dictatr
- **sentence:** Rare words are larger and belong to the vocabulary work (§ on lexicons) [L1-C02].
- **cited:**
  - cid: L1-C02
    claim: On the dictation set, rare/OOV reference words cause 34.9% of errors, near-homophone substitutions 17.0%, and homophones 1.9%.
    quote: On the dictation set, of 106 errors: rare/OOV 37 (34.9%), function/filler 19 (17.9%), near-homophone 18 (17.0%), other substitution 14 (13.2%), other
      insertion 10 (9.4%), other deletion 6 (5.7%), homophone 2 (1.9%).
    tier: PRIMARY
    contested: False
    source: L1 error census of the shipped recognizer (_local/census.md, generated by _local/census.py)

### id: bcc7d5d8b088#1af8675d09

- **section:** 4.7 What this means for dictatr
- **sentence:** Design: (a) confusion sets from the CMU homophone list plus pairs mined from asrlab census substitutions [W4-C26, W4-C27, W4-C25]; (b) trigger
  only when the 1-best text holds a set member; (c) score each candidate with an INT8 4-layer encoder over ±10 words, masking only that slot [W4-C10, W4-C19,
  W4-C20]; (d) replace only when the score ratio clears a high threshold [W4-C30].
- **cited:**
  - cid: W4-C26
    claim: The CMU AI Repository hosts a list of General American English homophones based on Townsend's 1975 Handbook of Homophones.
    quote: this directory contains a list of homophones in "general american english". homophones are words that "sound the same" but are spelled differently.
      for example, "bear" and "bare" are homophones, but "bear" (noun) and "bear" (verb) are not. this list is based on the book "handbook of homophones" by
      william cameron townsend, 1975.
    tier: PRIMARY
    contested: False
    source: HOMOPHONES: List of homophones in General American English
  - cid: W4-C27
    claim: CMUdict may be used for any research or commercial purpose without restriction.
    quote: Use of this dictionary for any research or commercial purpose is completely unrestricted.
    tier: PRIMARY
    contested: False
    source: cmusphinx/cmudict: CMU US English Dictionary
  - cid: W4-C25
    claim: Phonetic confusion (emission) and insertion probabilities for the phonetic search were learned by aligning phonetic hypotheses with ground-truth
      transcriptions and estimating the confusion probabilities directly from the alignment.
    quote: 2.1.2. phonetic confusion, deletion and insertion the emission probabilities p (o ∣ o ' ) with o,o ' ∈ p ̄ and insertion probability p ins are
      learned by aligning phonetic hypothesis and ground-truth transcriptions and estimating the confusion probabilities directly from the alignment [22].
    tier: PRIMARY
    contested: False
    source: Phonetically-Augmented Discriminative Rescoring for Voice Search Error Correction
  - cid: W4-C10
    claim: From context-size experiments on LLM rescoring, the authors observed competitive performance with shorter (×1/2) context size across all models and
      sizes and therefore expect that local context (nearby 20 words) has the highest impact on LLM rescoring.
    quote: while longer (×2) context size improved rescoring in the case of bert-base, we actually observed competitive performance with shorter (× 1 / 2 )
      context size across all models and sizes (base and large). therefore, we expect that local context (nearby 20 words) has the highest impact on llm
      rescoring.
    tier: PRIMARY
    contested: False
    source: Effect and Analysis of Large-scale Language Model Rescoring on Competitive ASR Systems
  - cid: W4-C19
    claim: In one 2026 CPU benchmark, TinyBERT-4L had 14.3M parameters, a 55 MB size and 18 ms CPU latency.
    quote: At 14.3M parameters, 55 MB, and 18 ms CPU latency, TinyBERT-4L achieves 87.8% F1 on C-MAPSS
    tier: PRIMARY
    contested: False
    source: Lightweight Transformer Models for On-Device Fault Detection: A Benchmark Study on Resource-Constrained Deployment
  - cid: W4-C20
    claim: INT8 quantization shrank TinyBERT-4L from 55 MB to 41 MB (25% size reduction) at 86.9% F1 with negligible latency change.
    quote: finding 3: int8 quantization preserves accuracy with meaningful size reduction. tinybert-4l + int8 achieves 86.9% f1 at 41 mb (25% size reduction
      from 55 mb) with negligible latency change.
    tier: PRIMARY
    contested: False
    source: Lightweight Transformer Models for On-Device Fault Detection: A Benchmark Study on Resource-Constrained Deployment
  - cid: W4-C30
    claim: On the threshold trade-off chart (Figure 3), a value of 100 could almost entirely eliminate false alarms while missing only about 8% of RWSEs,
      whereas the chosen value of 10 balances the two.
    quote: figure 3 shows the resulting trade-off. interestingly, our intuitive choice of 10 is already a sensible one striking a good balance between missing
      out on detection and producing too many false alarms. the chart also shows that e.g. with a value of 100, we could almost entirely eliminate false alarms
      and only miss about 8% of rwses.
    tier: PRIMARY
    contested: False
    source: Transformer-Based Real-Word Spelling Error Feedback with Configurable Confusion Sets

### id: afa399cc8936#ec62334512

- **section:** 4.7 What this means for dictatr
- **sentence:** Cost: about 41–55 MB and tens of ms per triggered slot on the cited hardware [W4-C19, W4-C20].
- **cited:**
  - cid: W4-C19
    claim: In one 2026 CPU benchmark, TinyBERT-4L had 14.3M parameters, a 55 MB size and 18 ms CPU latency.
    quote: At 14.3M parameters, 55 MB, and 18 ms CPU latency, TinyBERT-4L achieves 87.8% F1 on C-MAPSS
    tier: PRIMARY
    contested: False
    source: Lightweight Transformer Models for On-Device Fault Detection: A Benchmark Study on Resource-Constrained Deployment
  - cid: W4-C20
    claim: INT8 quantization shrank TinyBERT-4L from 55 MB to 41 MB (25% size reduction) at 86.9% F1 with negligible latency change.
    quote: finding 3: int8 quantization preserves accuracy with meaningful size reduction. tinybert-4l + int8 achieves 86.9% f1 at 41 mb (25% size reduction
      from 55 mb) with negligible latency change.
    tier: PRIMARY
    contested: False
    source: Lightweight Transformer Models for On-Device Fault Detection: A Benchmark Study on Resource-Constrained Deployment

### id: d20e1bd4b194#055f05d5ea

- **section:** 4.7 What this means for dictatr
- **sentence:** Risk: false alarms [W4-C31, W4-C32].
- **cited:**
  - cid: W4-C31
    claim: On learner text (EDUCATIONAL), the detector's false-alarm rate was about 100 times higher than on news, rising from .001 to .107.
    quote: Also on the EDUCATIONAL dataset, the false-alarm rate increases about 100-fold compared to the NEWS dataset (from .001 to .107).
    tier: PRIMARY
    contested: False
    source: Transformer-Based Real-Word Spelling Error Feedback with Configurable Confusion Sets
  - cid: W4-C32
    claim: False alarms and misses, very low on the news datasets, increased by one order of magnitude on datasets of documented real-word spelling errors from
      Wikipedia.
    quote: we generally see very low false-alarm and miss rates on the news datasets. false alarms and misses increase by one order of magnitude on the datasets
      of documented rwses from wikipedia.
    tier: PRIMARY
    contested: False
    source: Transformer-Based Real-Word Spelling Error Feedback with Configurable Confusion Sets

### id: 64f064424588#33d3b865fd

- **section:** 4.7 What this means for dictatr
- **sentence:** Skip tokens with high ASR log-probability; sherpa-onnx 1.13.8 returns one per token [L1-C20, L1-C21].
- **cited:**
  - cid: L1-C20
    claim: sherpa-onnx 1.13.8's Go offline result carries per-token log-probabilities alongside tokens, timestamps and durations.
    quote: Text string Tokens []string Timestamps []float32 Durations []float32 YsLogProbs []float32
    tier: PRIMARY
    contested: False
    source: sherpa-onnx Go bindings v1.13.8 (sherpa_onnx.go, Linux module)
  - cid: L1-C21
    claim: With the installed Parakeet model, sherpa-onnx 1.13.8 greedy decoding returned one log-probability per token on every probed file.
    quote: Greedy decoding returned one log-probability per token for every file (tokens=63/66/40, ys_log_probs=63/66/40).
    tier: PRIMARY
    contested: False
    source: L1 local probes: installed model files and shipped sherpa-onnx decoder classes (_local/probes.md)

### id: 5618a58429de#dfa3c20d16

- **section:** 4.7 What this means for dictatr
- **sentence:** Never touch words in the user's custom words or preferred spellings [L1-C12, L1-C14].
- **cited:**
  - cid: L1-C12
    claim: dictatr's ApplyCustomWords replaces whole-word, case-insensitive mishearings.
    quote: ApplyCustomWords replaces whole-word, case-insensitive mishearings.
    tier: PRIMARY
    contested: False
    source: dictatr internal/text/cleanup.go at f813a3c
  - cid: L1-C14
    claim: dictatr's polish prompt contains the primary transcript, an optional independent ASR hypothesis and the user's preferred spellings.
    quote: polishprompt returns messages containing the primary transcript, an optional // independent asr hypothesis and the user's preferred spellings.
    tier: PRIMARY
    contested: False
    source: dictatr internal/text/polish.go at f813a3c

### id: b22d0f0a7b7b#083733bf2f

- **section:** 4.7 What this means for dictatr
- **sentence:** Exclude capitalised tokens (inferred) [L1-C23].
- **cited:**
  - cid: L1-C23
    claim: Greedy Parakeet decoding wrote Schengen as Shigen and Schingen in one FLEURS recording and as Shenzhen twice in another.
    quote: Greedy decoding wrote Schengen as Shigen and Schingen in fleurs-0073.wav and as Shenzhen twice in fleurs-0104.wav.
    tier: PRIMARY
    contested: False
    source: L1 local probes: installed model files and shipped sherpa-onnx decoder classes (_local/probes.md)

### id: ed076ea8597a#ab65db769d

- **section:** 4.7 What this means for dictatr
- **sentence:** 4. **Test the built-in homophone replacer first, since it is free** (our recommendation) [L1-C15, L1-C17].
- **cited:**
  - cid: L1-C15
    claim: sherpa-onnx 1.13.8's Go offline recognizer config offers greedy_search or modified_beam_search decoding plus hotwords file and score, blank penalty,
      rule FSTs/FARs and a homophone replacer.
    quote: // Valid decoding method: greedy_search, modified_beam_search DecodingMethod string // Used only when DecodingMethod is modified_beam_search.
      MaxActivePaths int HotwordsFile string HotwordsScore float32 BlankPenalty float32 RuleFsts string RuleFars string Hr HomophoneReplacerConfig
    tier: PRIMARY
    contested: False
    source: sherpa-onnx Go bindings v1.13.8 (sherpa_onnx.go, Linux module)
  - cid: L1-C17
    claim: sherpa-onnx 1.13.8's Go homophone replacer config takes a lexicon and rule FSTs, and its dictionary-directory field is unused.
    quote: DictDir string // unused Lexicon string RuleFsts string
    tier: PRIMARY
    contested: False
    source: sherpa-onnx Go bindings v1.13.8 (sherpa_onnx.go, Linux module)

### id: e6afdb6490da#20e36dfe35

- **section:** 4.7 What this means for dictatr
- **sentence:** 5. **Evaluate** (our recommendation): run on the 24 dictations, FLEURS and AMI through asrlab/evaldaemon and score with wer_normalized.py
  [L1-C09].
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

### id: b1740ab8156d#d0b364ac7e

- **section:** 4.7 What this means for dictatr
- **sentence:** Report the number of edits that fixed errors and that broke correct words, separately per set [W4-C30].
- **cited:**
  - cid: W4-C30
    claim: On the threshold trade-off chart (Figure 3), a value of 100 could almost entirely eliminate false alarms while missing only about 8% of RWSEs,
      whereas the chosen value of 10 balances the two.
    quote: figure 3 shows the resulting trade-off. interestingly, our intuitive choice of 10 is already a sensible one striking a good balance between missing
      out on detection and producing too many false alarms. the chart also shows that e.g. with a value of 100, we could almost entirely eliminate false alarms
      and only miss about 8% of rwses.
    tier: PRIMARY
    contested: False
    source: Transformer-Based Real-Word Spelling Error Feedback with Configurable Confusion Sets

### id: bb250fcc66e2#d0b364ac7e

- **section:** 4.7 What this means for dictatr
- **sentence:** Sweep the threshold [W4-C30].
- **cited:**
  - cid: W4-C30
    claim: On the threshold trade-off chart (Figure 3), a value of 100 could almost entirely eliminate false alarms while missing only about 8% of RWSEs,
      whereas the chosen value of 10 balances the two.
    quote: figure 3 shows the resulting trade-off. interestingly, our intuitive choice of 10 is already a sensible one striking a good balance between missing
      out on detection and producing too many false alarms. the chart also shows that e.g. with a value of 100, we could almost entirely eliminate false alarms
      and only miss about 8% of rwses.
    tier: PRIMARY
    contested: False
    source: Transformer-Based Real-Word Spelling Error Feedback with Configurable Confusion Sets

### id: 174d0a818885#4767255160

- **section:** 4.7 What this means for dictatr
- **sentence:** Accept only zero net harm on AMI, given the domain sensitivity [W4-C31].
- **cited:**
  - cid: W4-C31
    claim: On learner text (EDUCATIONAL), the detector's false-alarm rate was about 100 times higher than on news, rising from .001 to .107.
    quote: Also on the EDUCATIONAL dataset, the false-alarm rate increases about 100-fold compared to the NEWS dataset (from .001 to .107).
    tier: PRIMARY
    contested: False
    source: Transformer-Based Real-Word Spelling Error Feedback with Configurable Confusion Sets

### id: 5ae6af9b8d10#f30e0b9ab1

- **section:** 4.7 What this means for dictatr
- **sentence:** 6. **Consider routing ambiguous slots to the existing guarded LLM polish** rather than a new model (our recommendation) [L1-C13, W4-C13].
- **cited:**
  - cid: L1-C13
    claim: dictatr's optional LLM polish output is shipped only when a guard judges it a plausible copy-edit.
    quote: PolishGuard ships polished only when it is a plausible copy-edit of
    tier: PRIMARY
    contested: False
    source: dictatr internal/text/polish.go at f813a3c
  - cid: W4-C13
    claim: In G-SPIN, selecting the correction with an LLM significantly outperformed selecting the highest masked-LM-probability candidate in WER.
    quote: to evaluate contextual candidate selection, we compare our llm-based selection against an mlm-based baseline, where the candidate with the highest
      masked language model probability is chosen. as shown in figure 2, the llm-based method significantly outperforms mlm-based selection in terms of wer
    tier: PRIMARY
    contested: False
    source: Graph-Based Phonetic Error Correction of Noisy ASR

### id: a4db60fa2304#2ee07d844e

- **section:** 4.8 Open questions / [NFD]
- **sentence:** [L1-C17]
- **cited:**
  - cid: L1-C17
    claim: sherpa-onnx 1.13.8's Go homophone replacer config takes a lexicon and rule FSTs, and its dictionary-directory field is unused.
    quote: DictDir string // unused Lexicon string RuleFsts string
    tier: PRIMARY
    contested: False
    source: sherpa-onnx Go bindings v1.13.8 (sherpa_onnx.go, Linux module)

### id: cb7c799bebc5#3a22d529ce

- **section:** 4.8 Open questions / [NFD]
- **sentence:** - How {its, it's} and multi-word sets would be handled [W4-C29].
- **cited:**
  - cid: W4-C29
    claim: The masked-LM confusion-set method covers only single-word errors and excludes multi-word sets such as {a life, alive} and apostrophe sets such as
      {its, it’s}.
    quote: Another limitation is that we only cover single word errors excluding confusion sets with multi-word tokens, like {a life, alive}, or with
      apostrophes, like {its, it’s}.
    tier: PRIMARY
    contested: False
    source: Transformer-Based Real-Word Spelling Error Feedback with Configurable Confusion Sets

### id: f1a60c9b8ed0#96469ba537

- **section:** 5.1 Where an LM could help on dictatr's errors
- **sentence:** The shipped stream makes 106 errors over 2,152 reference words on the 24 read dictations (4.93% WER): 76 substitutions, 17 deletions, 13
  insertions [L1-C01].
- **cited:**
  - cid: L1-C01
    claim: On the 24 read dictations, the production stream makes 106 errors over 2,152 reference words (4.93% WER): 76 substitutions, 17 deletions and 13
      insertions.
    quote: dictation, production stream (24 read dictations, levelled) source: experiments/results/gpu/stream0-dict-sherpa-unified-norm.jsonl.gz. 24 items, 2152
      reference words, 106 errors, wer 4.93% (substitutions 76, deletions 17, insertions 13).
    tier: PRIMARY
    contested: False
    source: L1 error census of the shipped recognizer (_local/census.md, generated by _local/census.py)

### id: e67b18ed0d66#7c06488239

- **section:** 5.1 Where an LM could help on dictatr's errors
- **sentence:** FLEURS shows a similar mix: 31.5% rare/OOV, 16.2% near-homophone, 4.4% homophone [L1-C03].
- **cited:**
  - cid: L1-C03
    claim: On FLEURS read sentences, rare or out-of-CMUdict words cause 31.5% of errors, near-homophones 16.2% and exact homophones 4.4%.
    quote: On FLEURS, of 591 errors: rare/OOV 186 (31.5%), function/filler 120 (20.3%), near-homophone 96 (16.2%), other substitution 81 (13.7%), other deletion
      44 (7.4%), other insertion 38 (6.4%), homophone 26 (4.4%).
    tier: PRIMARY
    contested: False
    source: L1 error census of the shipped recognizer (_local/census.md, generated by _local/census.py)

### id: acb39456fc9c#f63ada6066

- **section:** 5.1 Where an LM could help on dictatr's errors
- **sentence:** Typical misses are kundalini → kadali and schengen → shenzhen [L1-C05].
- **cited:**
  - cid: L1-C05
    claim: The dictation-set top substitutions include the → a (2), kundalini → kadali (2), schengen → shenzhen (1) and asus → asis (1).
    quote: Top substitutions on the dictation set (reference → hypothesis): the → a (2); kundalini → kadali (2); schengen → shenzhen (1); purposefully →
      purposely (1); rip → rib (1); pa → pay (1); amb → am (1); tunafish → tuna (1); etc → fish (1); year → years (1); asus → asis (1); eee → epc (1).
    tier: PRIMARY
    contested: False
    source: L1 error census of the shipped recognizer (_local/census.md, generated by _local/census.py)

### id: 7bb4fc8c7be2#3f7463fb2c

- **section:** 5.1 Where an LM could help on dictatr's errors
- **sentence:** AMI headset clips differ: function words and fillers cause 51.5% of errors and rare words only 5.1% [L1-C04].
- **cited:**
  - cid: L1-C04
    claim: On AMI headset meeting clips, function words and fillers cause 51.5% of errors, while rare words cause 5.1% and exact homophones 0.5%.
    quote: On AMI headset, of 9570 errors: function/filler 4925 (51.5%), other deletion 1870 (19.5%), other substitution 1079 (11.3%), near-homophone 657
      (6.9%), other insertion 505 (5.3%), rare/OOV 486 (5.1%), homophone 48 (0.5%).
    tier: PRIMARY
    contested: False
    source: L1 error census of the shipped recognizer (_local/census.md, generated by _local/census.py)

### id: 1b10c0b9ec65#a534f07594

- **section:** 5.1 Where an LM could help on dictatr's errors
- **sentence:** Many AMI substitutions are acronym convention (t → tv, l → lcd, x → xml) [L1-C06], because AMI spells acronyms as letters and Parakeet Unified
  writes them as words [L1-C08].
- **cited:**
  - cid: L1-C06
    claim: On AMI headset clips, the top substitutions include t → tv (84), l → lcd (39), a → the (31) and x → xml (21).
    quote: Top substitutions on AMI headset (reference → hypothesis): t → tv (84); l → lcd (39); a → the (31); yep → yeah (30); that → it (29); yeah → no (25);
      kay → okay (25); yeah → yep (21); x → xml (21);
    tier: PRIMARY
    contested: False
    source: L1 error census of the shipped recognizer (_local/census.md, generated by _local/census.py)
  - cid: L1-C08
    claim: dictatr's experiments found that AMI writes acronyms as spelled letters while Parakeet Unified writes them as words, which counts as errors.
    quote: **Scoring conventions:** AMI spells acronyms as letters ("T. V.", "L. C. D."). Unified writes "TV" and "LCD", which counts as errors
    tier: PRIMARY
    contested: False
    source: dictatr experiments/README.md at f813a3c

### id: d23a8cf00442#f2160a53d2

- **section:** 5.1 Where an LM could help on dictatr's errors
- **sentence:** So an LM's best target on dictation is rare and domain words; on AMI much of the "error" is scoring convention, not something an LM fixes
  (inferred) [L1-C04, L1-C08].
- **cited:**
  - cid: L1-C04
    claim: On AMI headset meeting clips, function words and fillers cause 51.5% of errors, while rare words cause 5.1% and exact homophones 0.5%.
    quote: On AMI headset, of 9570 errors: function/filler 4925 (51.5%), other deletion 1870 (19.5%), other substitution 1079 (11.3%), near-homophone 657
      (6.9%), other insertion 505 (5.3%), rare/OOV 486 (5.1%), homophone 48 (0.5%).
    tier: PRIMARY
    contested: False
    source: L1 error census of the shipped recognizer (_local/census.md, generated by _local/census.py)
  - cid: L1-C08
    claim: dictatr's experiments found that AMI writes acronyms as spelled letters while Parakeet Unified writes them as words, which counts as errors.
    quote: **Scoring conventions:** AMI spells acronyms as letters ("T. V.", "L. C. D."). Unified writes "TV" and "LCD", which counts as errors
    tier: PRIMARY
    contested: False
    source: dictatr experiments/README.md at f813a3c

### id: 732d443b8a87#8b948fc4b4

- **section:** 5.2 Shallow fusion, ILM estimation and LODR
- **sentence:** With 30K-hour RNN-T and AED models, internal LM estimation (ILME) gave up to 15.5% relative WER reduction over shallow fusion on out-of-domain
  LibriSpeech and 6.8% on in-domain Microsoft production sets [W2-C12].
- **cited:**
  - cid: W2-C12
    claim: With 30K-hour RNN-T and AED models, ILME gave up to 15.5% relative WER reduction over shallow fusion on out-of-domain LibriSpeech and 6.8% on
      in-domain Microsoft production test sets.
    quote: Experimented with 30K-hour trained RNN-T and AED models, ILME achieves up to 15.5% and 6.8% relative word error rate reductions from Shallow Fusion
      on out-of-domain LibriSpeech and in-domain Microsoft production test sets, respectively.
    tier: PRIMARY
    contested: False
    source: Internal Language Model Estimation for Domain-Adaptive End-to-End Speech Recognition

### id: 1e341e6b6ad0#f6d97c99c5

- **section:** 5.2 Shallow fusion, ILM estimation and LODR
- **sentence:** In an empirical study for transducers, LODR beat shallow fusion in every task, ran close to ILME, and beat density ratio in most tests [W2-C11].
- **cited:**
  - cid: W2-C11
    claim: LODR (low-order density ratio) consistently outperformed shallow fusion in all tasks, while performing generally close to ILME and better than DR in
      most tests.
    quote: It is shown that LODR consistently outperforms SF in all tasks, while performing generally close to ILME and better than DR in most tests.
    tier: PRIMARY
    contested: False
    source: An Empirical Study of Language Model Integration for Transducer based Speech Recognition (LODR)

### id: 016a80575101#a8542128e4

- **section:** 5.2 Shallow fusion, ILM estimation and LODR
- **sentence:** In icefall's tutorial, the best shallow-fusion WER at beam size 4 was 2.77/7.08, and LODR improved on it [W2-C13].
- **cited:**
  - cid: W2-C13
    claim: In icefall's LODR tutorial, the best shallow-fusion WER with beam size 4 was 2.77/7.08 and LODR further improved on it.
    quote: recall that the lowest wer we obtained in shallow fusion for transducer with beam size of 4 is 2.77/7.08, lodr indeed further improves the wer.
    tier: PRIMARY
    contested: False
    source: LODR for RNN Transducer - icefall documentation

### id: 9472ca2c4122#7f8275be9f

- **section:** 5.2 Shallow fusion, ILM estimation and LODR
- **sentence:** LODR needs an extra bigram LM estimated on the source domain, for example the ASR training corpus [W2-C14].
- **cited:**
  - cid: W2-C14
    claim: LODR requires an additional bigram LM estimated on the source domain, such as the ASR training corpus.
    quote: In LODR, an additional bi-gram LM estimated on the source domain (e.g training corpus) is required.
    tier: PRIMARY
    contested: False
    source: LODR for RNN Transducer - icefall documentation

### id: 16b07cf465b4#a8542128e4

- **section:** 5.2 Shallow fusion, ILM estimation and LODR
- **sentence:** All of these numbers come from beam search, not greedy decoding [W2-C13].
- **cited:**
  - cid: W2-C13
    claim: In icefall's LODR tutorial, the best shallow-fusion WER with beam size 4 was 2.77/7.08 and LODR further improved on it.
    quote: recall that the lowest wer we obtained in shallow fusion for transducer with beam size of 4 is 2.77/7.08, lodr indeed further improves the wer.
    tier: PRIMARY
    contested: False
    source: LODR for RNN Transducer - icefall documentation

### id: 0308527c4bed#560885b7da

- **section:** 5.2 Shallow fusion, ILM estimation and LODR
- **sentence:** Beam search by itself is no shortcut: in the NGPU-LM paper, beam search without an LM gave no significant gain over greedy and was about 11x
  slower [W2-C06].
- **cited:**
  - cid: W2-C06
    claim: In NGPU-LM experiments, beam search without an LM gave no significant accuracy improvement over greedy while being about 11x slower.
    quote: Notably, beam search without an LM fails to provide a significant accuracy improvement while causing a substantial 11x performance degradation.
    tier: PRIMARY
    contested: False
    source: NGPU-LM: GPU-Accelerated N-Gram Language Model for Context-Biasing in Greedy ASR Decoding

