# Entailment batch batch-006: sentences mode, rubric v4
This view has 799 lines and 50 items. The file reader shows at most 300 lines per call: read every line, paging with ranges such as `:301-600`, before writing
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
Write one JSON row per item to verdicts/<JUDGE>/batch-006.jsonl, with the label under the key "verdict": {"id": "<item id>", "verdict": "<label>", "reason":
"<one sentence>"} plus any fields the rubric adds.

## Items

### id: 0fdfa1908396#8b91f8ee81

- **section:** 6.2 N-best generative correction: when it helps
- **sentence:** | Setting | Result | cid |
- | HyPoradise H2T-LoRA, LLaMA-13B | −77.1% rel. WER on ATIS, −55.1% on WSJ (contested) | W5-C01, W5-C02 |
- **cited:**
  - cid: W5-C01
    claim: In HyPoradise, H2T-LoRA reduced relative WER by 77.1% on ATIS and 55.1% on WSJ.
    quote: from table 2, we observe that 1) correction techniques achieve significant performance gain in specific scenarios, where h2t-lora respectively
      reduces 77.1% and 55.1% relative wer on atis and wsj.
    tier: PRIMARY
    contested: True
    source: HyPoradise: An Open Baseline for Generative Speech Recognition with Large Language Models (full text v2)
  - cid: W5-C02
    claim: HyPoradise selected LLaMA-13B for LoRA adaptation in H2T-LoRA as one best setup under ablations.
    quote: We select LLaMA-13B for LoRA adaptation in H2T-*LoRA* method as one best setup under ablations.
    tier: PRIMARY
    contested: False
    source: HyPoradise: An Open Baseline for Generative Speech Recognition with Large Language Models (full text v2)

### id: 440956ce7b91#ab4f39e0f8

- **section:** 6.2 N-best generative correction: when it helps
- **sentence:** | Setting | Result | cid |
- | HyPoradise H2T-ft | no gain on CORAAL or SwitchBoard | W5-C03 |
- **cited:**
  - cid: W5-C03
    claim: HyPoradise's fully fine-tuned H2T-ft correctors failed to improve WER on CORAAL and SwitchBoard.
    quote: H2T-*ft* results on CORAAL (long-form speech) and SwitchBoard (large variance in length) both fail to enhance ASR performance.
    tier: PRIMARY
    contested: False
    source: HyPoradise: An Open Baseline for Generative Speech Recognition with Large Language Models (full text v2)

### id: 071940539db0#357b400e03

- **section:** 6.2 N-best generative correction: when it helps
- **sentence:** | Setting | Result | cid |
- | HyPoradise, LibriSpeech at 1.8% WER | little room to correct | W5-C04 |
- **cited:**
  - cid: W5-C04
    claim: HyPoradise reports little room for correction on LibriSpeech when the baseline WER is already low (1.8% with WavLM).
    quote: On LibriSpeech, when the WER is low (1.8% by WavLM), there is less room to correct recognition errors with proposed framework.
    tier: PRIMARY
    contested: False
    source: HyPoradise: An Open Baseline for Generative Speech Recognition with Large Language Models (full text v2)

### id: e7a9c84d0d78#30079b2988

- **section:** 6.2 N-best generative correction: when it helps
- **sentence:** | Setting | Result | cid |
- | T5 corrector on Transducer, 1-best | no gain | W5-C05 |
- **cited:**
  - cid: W5-C05
    claim: For the Transducer ASR, a T5 error-correction model trained on 1-best hypotheses did not improve performance, while 5-best and 10-best inputs gave
      6.0% and 7.7% relative gains on the test-other set.
    quote: training an ec model using the 1-best hypotheses from the transducer asr, as described in section ii, did not improve performance, highlighting the
      challenge of surpassing a strong baseline with limited input information. however, using 5-best and 10-best lists as model input, the t5 ec model can
      achieve relative performance gains of 6.0% and 7.7% on the test other set, respectively.
    tier: PRIMARY
    contested: False
    source: ASR Error Correction using Large Language Models (full text v2)

### id: 4f21d3c70212#30079b2988

- **section:** 6.2 N-best generative correction: when it helps
- **sentence:** | Setting | Result | cid |
- | T5 corrector on Transducer, 5-/10-best | 6.0% / 7.7% rel. on test-other | W5-C05 |
- **cited:**
  - cid: W5-C05
    claim: For the Transducer ASR, a T5 error-correction model trained on 1-best hypotheses did not improve performance, while 5-best and 10-best inputs gave
      6.0% and 7.7% relative gains on the test-other set.
    quote: training an ec model using the 1-best hypotheses from the transducer asr, as described in section ii, did not improve performance, highlighting the
      challenge of surpassing a strong baseline with limited input information. however, using 5-best and 10-best lists as model input, the t5 ec model can
      achieve relative performance gains of 6.0% and 7.7% on the test other set, respectively.
    tier: PRIMARY
    contested: False
    source: ASR Error Correction using Large Language Models (full text v2)

### id: f03a738aad04#9b7e819695

- **section:** 6.2 N-best generative correction: when it helps
- **sentence:** | Setting | Result | cid |
- | Zero-shot GPT-4, Transducer vs Whisper N-best | 25.2% vs 2.6% avg. rel. | W5-C06 |
- **cited:**
  - cid: W5-C06
    claim: Zero-shot GPT-4 correction averaged 25.2% relative WER reduction on Transducer outputs but only 2.6% on Whisper outputs across the three test sets,
      which the authors attribute to the nature of the N-best lists.
    quote: the ineffectiveness of zero-shot methods on ted-lium3 decoded by whisper will be discussed in section vi-c). specifically, gpt-4 achieves an average
      werr of 25.2% on the three test sets for transducer outputs, while only an average of 2.6% werr is achieved on the three sets for whisper outputs. this is
      likely due to the nature of the n-best lists
    tier: PRIMARY
    contested: False
    source: ASR Error Correction using Large Language Models (full text v2)

### id: 0f06a97532f8#b1eaf21bc9

- **section:** 6.2 N-best generative correction: when it helps
- **sentence:** A 1-best input gave nothing for the Transducer corrector [W5-C05], and ChatGPT correction can lose accuracy with only the top hypothesis
  [W5-C09].
- **cited:**
  - cid: W5-C05
    claim: For the Transducer ASR, a T5 error-correction model trained on 1-best hypotheses did not improve performance, while 5-best and 10-best inputs gave
      6.0% and 7.7% relative gains on the test-other set.
    quote: training an ec model using the 1-best hypotheses from the transducer asr, as described in section ii, did not improve performance, highlighting the
      challenge of surpassing a strong baseline with limited input information. however, using 5-best and 10-best lists as model input, the t5 ec model can
      achieve relative performance gains of 6.0% and 7.7% on the test other set, respectively.
    tier: PRIMARY
    contested: False
    source: ASR Error Correction using Large Language Models (full text v2)
  - cid: W5-C09
    claim: ChatGPT-based correction can lower accuracy when given only the top-1 ASR hypothesis.
    quote: When only the top one ASR hypothesis is used as input, ChatGPT-based error correction may experience a degradation in performance.
    tier: PRIMARY
    contested: False
    source: ASR Error Correction using Large Language Models (full text v2)

### id: ad758997dddf#57e5215970

- **section:** 6.2 N-best generative correction: when it helps
- **sentence:** Whisper N-best lists often differ only in formatting, which starves the corrector of diversity [W5-C07].
- **cited:**
  - cid: W5-C07
    claim: Whisper N-best lists often differ only in formatting, which limits the diversity that N-best correction needs.
    quote: this occurs because whisper learns to generate sentences with inverse text normalisation (itn) to enhance readability, i.e. adding capitalisation,
      including punctuation, and removing disfluencies. as a result, multiple hypotheses in an n-best list often differ only in format rather than content. this
      limits the diversity of the n-best list which is crucial for our proposed methods to work well.
    tier: PRIMARY
    contested: False
    source: ASR Error Correction using Large Language Models (full text v2)

### id: 9fea47c4135b#91909b1fc6

- **section:** 6.2 N-best generative correction: when it helps
- **sentence:** Gains shrink as the base model gets stronger: zero-shot correction helped smaller Whisper models more, with 7.5–17.6% WERR on all but large-v2
  [W5-C08].
- **cited:**
  - cid: W5-C08
    claim: Zero-shot error correction yields higher relative WER reduction with smaller Whisper models; except for Whisper large-v2, it achieves 7.5% to 17.6%
      WERR.
    quote: specifically, error correction yields higher werr with smaller whisper models. except for whisper large-v2, our method achieves a werr ranging from
      7.5% to 17.6%, demonstrating the effectiveness of zero-shot error correction.
    tier: PRIMARY
    contested: False
    source: ASR Error Correction using Large Language Models (full text v2)

### id: 0aecbc843a55#be7e59cc18

- **section:** 6.2 N-best generative correction: when it helps
- **sentence:** In dictatr, modified beam search on windows scored 12.06% WER against 10.28% greedy [L1-C07].
- **cited:**
  - cid: L1-C07
    claim: In dictatr's experiments, modified beam search on decode windows scored 12.06% WER against 10.28% for greedy decoding with the same window options.
    quote: `pv-beam`: modified beam search on windows, 12.06% against 10.28% greedy in `pc-3,20,0.6,1.0`.
    tier: PRIMARY
    contested: False
    source: dictatr experiments/README.md at f813a3c

### id: e08b6465ce9a#d5939098f8

- **section:** 6.2 N-best generative correction: when it helps
- **sentence:** So the beams needed for an N-best are themselves currently worse than greedy on dictatr (inferred) [L1-C07, L1-C11].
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

### id: 64d0163e7598#2edb11e8fd

- **section:** 6.3 Counter-evidence on strong models and small LLMs
- **sentence:** In Gu et al.'s LibriSpeech test, every prompted generic LLM made the ASR worse; the best was Llama-70B zero-shot at 8.8%/13.0% WER (contested)
  [W5-C12].
- **cited:**
  - cid: W5-C12
    claim: In Gu et al.'s LibriSpeech comparison, every prompted generic LLM made the baseline ASR worse; the best, Llama-70B zero-shot, reached 8.8%/13.0% WER.
    quote: All LLMs degrade the baseline ASR, even the best result—Llama-70B zero-shot (8.8%/13.0%)
    tier: PRIMARY
    contested: True
    source: Revisiting ASR Error Correction with Specialized Models (Gu et al., Apple)

### id: e4433b1d823c#84db022697

- **section:** 6.3 Counter-evidence on strong models and small LLMs
- **sentence:** Those LLMs hallucinated 3–12% of words, while the specialized ECLM hallucinated none [W5-C13].
- **cited:**
  - cid: W5-C13
    claim: Prompted LLM correctors had 3-12% hallucinated words, whereas the specialized ECLM had none.
    quote: More critically, all LLMs exhibit high hallucination rates (3–12%), whereas our ECLM produces zero hallucinations.
    tier: PRIMARY
    contested: False
    source: Revisiting ASR Error Correction with Specialized Models (Gu et al., Apple)

### id: 4f8a3d3b3440#a259acea19

- **section:** 6.3 Counter-evidence on strong models and small LLMs
- **sentence:** GPT-3.5 correction moved Whisper Large V3 on dev-clean from 3.11 to 3.34 WER, +7.4% relative [W6-C29].
- **cited:**
  - cid: W6-C29
    claim: In Naderi et al.'s Table 3 (GPT-3.5-turbo correction of Whisper output), the Whisper Large V3 row on dev-clean shows WER 3.11 for the ASR output and
      3.34 after LLM correction, a +7.4% relative change.
    quote: wer and cer of the original asr output and llm corrections with gpt-3.5-turbo-1106 for different whisper models (relative change in parentheses).
      whisper wer cer --------- ----- --------------- ------- ---- --------------- ------- model asr +llm (rel. (%)) asr +llm (rel. (%)) dev-clean tiny 8.51
      6.65 (-21.9) 3.49 3.08 (-11.7) medium 4.12 3.50 (-15.0) 1.79 1.42 (-20.7) large v3 3.11 3.34 (+7.4)
    tier: PRIMARY
    contested: False
    source: Towards interfacing large language models with ASR systems using confidence measures and prompting

### id: 87374c7b9063#57f0743e2d

- **section:** 6.3 Counter-evidence on strong models and small LLMs
- **sentence:** GPT-4 correction underperformed even the mean WER on Sawyer in Imai et al. [W6-C30].
- **cited:**
  - cid: W6-C30
    claim: In Imai et al., GPT-4 error correction had a higher WER, particularly on more complex datasets like Sawyer, where it underperformed even the mean
      WER.
    quote: Conversely, GPT-4 exhibits a higher WER, particularly for more complex datasets like Sawyer, where it even underper- forms compared to the mean WER.
    tier: PRIMARY
    contested: False
    source: Evaluating Open-Source ASR Systems: Performance Across Diverse Audio Conditions and Error Correction Methods

### id: 4f890403b88a#f58b2d16d3

- **section:** 6.3 Counter-evidence on strong models and small LLMs
- **sentence:** Unconstrained GPT-3.5 also truncated some outputs, adding deletions [W5-C10].
- **cited:**
  - cid: W5-C10
    claim: Unconstrained GPT-3.5 correction increased deletion errors because some outputs were truncated to the first few words.
    quote: GPT-3.5 with unconstrained decoding shows improvement, however, further analysis reveals an increase in deletion errors on the test sets. This is due
      to the fact that some sentences are truncated in the ChatGPT output, displaying only the initial few words instead of complete sentences.
    tier: PRIMARY
    contested: False
    source: ASR Error Correction using Large Language Models (full text v2)

### id: 31426ea340df#ba03fd934c

- **section:** 6.3 Counter-evidence on strong models and small LLMs
- **sentence:** Over-correction appears even in a fine-tuned streaming corrector, which slightly hurt accuracy at chunk 2 [W5-C25].
- **cited:**
  - cid: W5-C25
    claim: Over the first 1.5 s of audio, StreamCorrect's corrector made only minor edits and slightly hurt accuracy at chunk 2 through over-correction.
    quote: Figure 4 shows that during the first three chunks (0–1.5s), the error corrector makes only minor ed- its, with a slight degradation in accuracy at
      chunk 2 due to over-correction.
    tier: PRIMARY
    contested: False
    source: StreamCorrect: Self-Supervised Error Correction for Real-Time ASR with Offline Recognizers

### id: 1b5fe9eae409#b95b48daf3

- **section:** 6.4 Small correctors: sizes and latency
- **sentence:** | Corrector | Size / cost | Result | cid |
- | ECLM (Gu et al.) on Parakeet output | 69M–1B params; WER falls with size; 44 ms | −24% CHiME-6, −13% CallHome, −7% Switchboard (rel.) | W5-C14, W5-C16,
  W5-C17 |
- **cited:**
  - cid: W5-C14
    claim: An ECLM correcting Parakeet outputs cut relative WER by 24% on CHiME-6, 13% on CallHome and 7% on Switchboard.
    quote: On conversational and noisy datasets (CHiME-6, CallHome, Switchboard), where Parakeet produces frequent errors due to overlapping speech,
      disfluencies, and background noise, the ECLM provides substantial improvements: 24% relative reduction on CHiME-6, 13% on CallHome, and 7% on Switchboard.
    tier: PRIMARY
    contested: False
    source: Revisiting ASR Error Correction with Specialized Models (Gu et al., Apple)
  - cid: W5-C16
    claim: ECLM WER fell steadily as model size grew from 69M to 1B parameters, under both greedy and correction-first decoding.
    quote: WER decreases consistently as model size increases from 69M to 1B for both greedy and correction-first decoding
    tier: PRIMARY
    contested: False
    source: Revisiting ASR Error Correction with Specialized Models (Gu et al., Apple)
  - cid: W5-C17
    claim: Gu et al. report their ECLM's latency as 44 ms.
    quote: Our ECLM runs at 44 ms
    tier: PRIMARY
    contested: False
    source: Revisiting ASR Error Correction with Specialized Models (Gu et al., Apple)

### id: 3689521f30a5#5414c29030

- **section:** 6.4 Small correctors: sizes and latency
- **sentence:** | Corrector | Size / cost | Result | cid |
- | FastCorrect (non-autoregressive) | 6–9× faster than AR at equal accuracy | 8–14% WER reduction, AISHELL-1 + internal | W5-C19 |
- **cited:**
  - cid: W5-C19
    claim: On AISHELL-1 and an internal industrial dataset, the non-autoregressive FastCorrect ran inference 6-9 times faster than an autoregressive corrector
      with the same accuracy (8-14% WER reduction).
    quote: Experiments on the public AISHELL-1 dataset and an internal industrial-scale ASR dataset show the effectiveness of FastCorrect for ASR error
      correction: 1) it speeds up the inference by 6-9 times and maintains the accuracy (8-14% WER reduction) compared with the autoregressive correction model
    tier: PRIMARY
    contested: False
    source: FastCorrect: Fast Error Correction with Edit Alignment for Automatic Speech Recognition

### id: 3729c7c9805e#58ac4e3fac

- **section:** 6.4 Small correctors: sizes and latency
- **sentence:** | Corrector | Size / cost | Result | cid |
- | FastCorrect 2 (multi-candidate) | — | further 3.2% / 2.6% over single-candidate | W5-C20 |
- **cited:**
  - cid: W5-C20
    claim: FastCorrect 2, which takes multiple ASR candidates, further reduced WER over the previous single-candidate correction model by 3.2% (in-house
      dataset) and 2.6% (AISHELL-1).
    quote: Experiments on our inhouse dataset and AISHELL-1 show that FastCorrect 2 can further reduce the WER over the previous correction model with single
      candidate by 3.2% and 2.6%, demonstrating the effectiveness of leveraging multiple candidates in ASR error correction.
    tier: PRIMARY
    contested: False
    source: FastCorrect 2: Fast Error Correction on Multiple Candidates for Automatic Speech Recognition

### id: 124701e72a38#00de0ac238

- **section:** 6.4 Small correctors: sizes and latency
- **sentence:** | Corrector | Size / cost | Result | cid |
- | SoftCorrect | parallel generation | −26.1% / −9.4% CER, Mandarin sets | W5-C21 |
- **cited:**
  - cid: W5-C21
    claim: SoftCorrect reduced CER by 26.1% on AISHELL-1 and 9.4% on Aidatatang while keeping parallel (non-autoregressive) generation speed.
    quote: Experiments on AISHELL-1 and Aidatatang datasets show that SoftCorrect achieves 26.1% and 9.4% CER reduction respectively, outperforming previous
      works by a large margin, while still enjoying fast speed of parallel generation.
    tier: PRIMARY
    contested: False
    source: SoftCorrect: Error Correction with Soft Detection for Automatic Speech Recognition

### id: 09a2d0d65f40#74776c7fe7

- **section:** 6.4 Small correctors: sizes and latency
- **sentence:** | Corrector | Size / cost | Result | cid |
- | StreamCorrect, Ultravox-1B | 1.92B params, ~3.8 GB; +96 ms avg last-token latency | — | W5-C22, W5-C23, W5-C24 |
- **cited:**
  - cid: W5-C22
    claim: StreamCorrect adopted Ultravox-v0.5-Llama-3.2-1B as its primary SpeechLM error corrector and fine-tuned it.
    quote: For the error corrector, Ultravox-v0.5-Llama-3.2-1B (Fixie AI, 2024) is adopted as the primary SpeechLM and fine-tuned accordingly.
    tier: PRIMARY
    contested: False
    source: StreamCorrect: Self-Supervised Error Correction for Real-Time ASR with Offline Recognizers
  - cid: W5-C23
    claim: The Ultravox-1B corrector has 1.92B parameters and needs about 3.8 GB.
    quote: the Ultravox-1B SpeechLM corrector (1.92B parameters) requires approximately 3.8 GB.
    tier: PRIMARY
    contested: False
    source: StreamCorrect: Self-Supervised Error Correction for Real-Time ASR with Offline Recognizers
  - cid: W5-C24
    claim: Across chunk sizes, StreamCorrect's last-token latency increases by an average of 96 ms and remains below 300 ms for chunk sizes up to 500 ms.
    quote: when reducing the chunk size from 500ms to beam sizesimulstreamingstreamcorrect --------- cer(%)↓cer(%)↓ 123.411.9 214.410.0 416.39.8 817.210.6
      100ms, streamcorrect incurs only a 1.9% cer increase, whereas simulstreaming exhibits an 11.0% increase. across chunk sizes, the ltl increases by an
      average of 96ms and remains below 300ms for chunk sizes up to 500ms.
    tier: PRIMARY
    contested: False
    source: StreamCorrect: Self-Supervised Error Correction for Real-Time ASR with Offline Recognizers

### id: fd6335811f73#0c2057e170

- **section:** 6.4 Small correctors: sizes and latency
- **sentence:** The ECLM gains were on conversational, noisy sets, not read dictation [W5-C14].
- **cited:**
  - cid: W5-C14
    claim: An ECLM correcting Parakeet outputs cut relative WER by 24% on CHiME-6, 13% on CallHome and 7% on Switchboard.
    quote: On conversational and noisy datasets (CHiME-6, CallHome, Switchboard), where Parakeet produces frequent errors due to overlapping speech,
      disfluencies, and background noise, the ECLM provides substantial improvements: 24% relative reduction on CHiME-6, 13% on CallHome, and 7% on Switchboard.
    tier: PRIMARY
    contested: False
    source: Revisiting ASR Error Correction with Specialized Models (Gu et al., Apple)

### id: aee1b1eb4077#85624fe4af

- **section:** 6.4 Small correctors: sizes and latency
- **sentence:** Training data must match the structure of real ASR errors more than it needs realistic synthetic speech [W5-C18].
- **cited:**
  - cid: W5-C18
    claim: Matching the diversity and structure of real ASR errors mattered more for training ECLMs than the perceptual quality of the synthetic speech.
    quote: Through systematic ablations, we find that the effectiveness of ECLMs depends less on the perceptual quality of synthetic speech and more on matching
      the diversity and structure of realistic ASR error distributions.
    tier: PRIMARY
    contested: False
    source: Revisiting ASR Error Correction with Specialized Models (Gu et al., Apple)

### id: 4ee965780d1a#e74c4c76fa

- **section:** 6.4 Small correctors: sizes and latency
- **sentence:** A strong Transducer's own decodes can be too clean to train on; Ma et al. had to synthesize errors by augmentation [W5-C11].
- **cited:**
  - cid: W5-C11
    claim: Ma et al.'s Transducer fit its training set so well that its own decodes were unusable for training a corrector, so they generated errorful
      transcripts with data augmentation.
    quote: The Transducer model fit the ASR training set so well that it achieved an extremely low WER, making the development of an ASR error correction model
      impractical. To address this, we employed data augmentation methods to generate erroneous transcriptions for training the correction model.
    tier: PRIMARY
    contested: False
    source: ASR Error Correction using Large Language Models (full text v2)

### id: 0327233d1a11#bdc29157b0

- **section:** 6.4 Small correctors: sizes and latency
- **sentence:** StreamCorrect caps edits at 8 new tokens per 500 ms chunk to prevent aberrant output [W5-C26].
- **cited:**
  - cid: W5-C26
    claim: StreamCorrect caps correction at 8 newly generated tokens per 500 ms chunk to bound work and prevent aberrant corrections.
    quote: the correction stage is constrained to at most 8 newly generated tokens per 500ms streaming chunk. this bounds the decoding workload at each step and
      prevents aberrant corrections, such as repetitive or overly destructive outputs from con- suming excessive computation and accumulating into subsequent
      chunks.
    tier: PRIMARY
    contested: False
    source: StreamCorrect: Self-Supervised Error Correction for Real-Time ASR with Offline Recognizers

### id: f72092257a67#3aeff30924

- **section:** 6.4 Small correctors: sizes and latency
- **sentence:** At ~3.8 GB, a 1B-class SpeechLM breaks dictatr's ~300 MB budget (inferred) [W5-C23].
- **cited:**
  - cid: W5-C23
    claim: The Ultravox-1B corrector has 1.92B parameters and needs about 3.8 GB.
    quote: the Ultravox-1B SpeechLM corrector (1.92B parameters) requires approximately 3.8 GB.
    tier: PRIMARY
    contested: False
    source: StreamCorrect: Self-Supervised Error Correction for Real-Time ASR with Offline Recognizers

### id: 54cb6b26c5df#50557c330f

- **section:** 6.5 What vendors document
- **sentence:** Apple Dictation in macOS 27 uses an on-device model for spelling, punctuation and capitalization, in English, on M3+ Macs with ≥12 GB memory
  [W5-C27].
- **cited:**
  - cid: W5-C27
    claim: With Apple Intelligence in macOS 27, Apple Dictation uses an on-device model to improve spelling, punctuation and capitalization; this is available
      in English on M3-or-later Macs with at least 12GB of unified memory.
    quote: With Apple Intelligence* in macOS 27, dictation uses an on-device model to improve spelling, punctuation, and capitalization. Available in English on
      Mac models with M3 and later and at least 12GB of unified memory.
    tier: PRIMARY
    contested: False
    source: Dictate messages and documents on Mac - Apple Support (macOS 27)

### id: 5972c5d104cd#a2526aa8ab

- **section:** 6.5 What vendors document
- **sentence:** Wispr Flow budgets under 200 ms each for ASR and LLM inference [W5-C28].
- **cited:**
  - cid: W5-C28
    claim: Wispr Flow targets under 200 ms each for end-to-end ASR inference and LLM inference, plus a 200 ms network budget.
    quote: We need to optimize model inference so we can run E2E ASR inference in <200ms, E2E LLM inference in <200ms, and have a maximum networking budget of
      200ms from anywhere around the world with spotty internet connections.
    tier: PRIMARY
    contested: False
    source: Technical challenges and breakthroughs behind Flow (Wispr Flow engineering blog)

### id: 8130aa3c2d2f#10ce68b4f8

- **section:** 6.5 What vendors document
- **sentence:** Wispr says LLMs for personalized formatting have high recall but very low precision [W5-C29].
- **cited:**
  - cid: W5-C29
    claim: Wispr states that LLMs used for personalized formatting have high recall but very low precision.
    quote: personalized llm formatting. every person types differently - and communication styles are key to how we convey our tone in writing. often, these
      differences in style are at the token level (rewrite in this way, prefer dashes or commas, skip capitalization but only in certain contexts etc). the key
      challenge with deploying this: llms are phenomenal at recall, but very low precision.
    tier: PRIMARY
    contested: False
    source: Technical challenges and breakthroughs behind Flow (Wispr Flow engineering blog)

### id: c676cd5feeb7#891c63db04

- **section:** 6.5 What vendors document
- **sentence:** Dragon adapts to words, phrasing and word order from the user's own documents [W5-C30].
- **cited:**
  - cid: W5-C30
    claim: Dragon's document-learning step adapts recognition to the words, phrasing and word order in the user's own documents.
    quote: This process modifies Dragon to better recognize the words, phrasing, and word order that you typically use in the selected documents.
    tier: PRIMARY
    contested: False
    source: Learn from specific documents (Dragon 15 Professional Individual help)

### id: d15961f16f23#b9195e70c6

- **section:** 6.6 Combining two unequal systems
- **sentence:** ROVER aligns system outputs into one word transition network and votes [W6-C01].
- **cited:**
  - cid: W6-C01
    claim: ROVER combines the outputs of multiple ASR systems into a single, minimal-cost word transition network (WTN) via iterative applications of
      dynamic-programming alignments.
    quote: the outputs of multiple of ASR systems are combined into a single, minimal cost word transition network (WTN) via iterative applications of dynamic
      programming (DP) alignments.
    tier: PRIMARY
    contested: False
    source: A post-processing system to yield reduced word error rates: Recognizer Output Voting Error Reduction (ROVER)

### id: 2c4ed8b68c40#5a47bb09a2

- **section:** 6.6 Combining two unequal systems
- **sentence:** Its gain in Fiscus's evaluation was 11.8% relative (contested) [W6-C02].
- **cited:**
  - cid: W6-C02
    claim: In Fiscus's ROVER evaluation (Table 1), Nist1 gave 39.7% WER, an incremental word error reduction of 5.3%, or 11.8% relative.
    quote: From Table 1, note that the word error rate for Nist1 is 39.7%. This represents an incremental word error (WE) rate reduction of 5.3%, or an 11.8%
      relative reduction in word error rate.
    tier: PRIMARY
    contested: True
    source: A post-processing system to yield reduced word error rates: Recognizer Output Voting Error Reduction (ROVER)

### id: 273e6b729d0f#da224036b8

- **section:** 6.6 Combining two unequal systems
- **sentence:** Voting ties were frequent: 5,320 in about 30,000 words [W6-C03].
- **cited:**
  - cid: W6-C03
    claim: In Fiscus's ROVER, the NIST1 voting scheme has a major drawback: ties frequently occur in the word occurrence array and were arbitrarily broken, 5320
      ties out of roughly 30000 development-set words.
    quote: the nist1 system yields a word error rate of 43.5%, which is a 1.0% absolute reduction in word error, or 2.2% percent relative reduction. this voting
      scheme has a major drawback - ties frequently occur in the word occurrence array, n(w,i). the ties were arbitrarily broken. in fact, 5320 ties out of
      roughly 30000 words in the development test set were broken in this manner.
    tier: PRIMARY
    contested: False
    source: A post-processing system to yield reduced word error rates: Recognizer Output Voting Error Reduction (ROVER)

### id: 2b50276fdc65#df5bf525d8

- **section:** 6.6 Combining two unequal systems
- **sentence:** A correct lone system can be outvoted [W6-C25].
- **cited:**
  - cid: W6-C25
    claim: ROVER sometimes outvotes the only system that had the correct hypothesis with more errorful systems.
    quote: In some cases, only one of the systems has the correct hypothesis, and its hypothesis is *out voted* by more errorful systems.
    tier: PRIMARY
    contested: False
    source: A post-processing system to yield reduced word error rates: Recognizer Output Voting Error Reduction (ROVER)

### id: 32606a348e6f#08967929f1

- **section:** 6.6 Combining two unequal systems
- **sentence:** ROVER needs diverse errors [W6-C04]; its approximate WER is the members' average minus their diversity [W6-C05].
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

### id: e065882d57c3#35c381e44f

- **section:** 6.6 Combining two unequal systems
- **sentence:** Frequency-based ROVER may not beat the best single system [W6-C26].
- **cited:**
  - cid: W6-C26
    claim: Audhkhasi et al. conclude that word-frequency-based ROVER may not always reduce the WER beyond that of the best component ASR system.
    quote: This leads us to conclude that the word frequency-based ROVER algorithm may not always reduce the WER beyond the WER of the best component ASR
      system.
    tier: PRIMARY
    contested: False
    source: Theoretical Analysis of Diversity in an Ensemble of Automatic Speech Recognition Systems

### id: 4817542421b1#8ad7ea67f6

- **section:** 6.6 Combining two unequal systems
- **sentence:** Ensembles were worse than a single teacher in Doutre et al.'s Spanish (18.1 vs 16.4) and French (20.2 vs 18.8) results [W6-C27, W6-C28].
- **cited:**
  - cid: W6-C27
    claim: In Doutre et al.'s Spanish results, the teacher ensemble had a teacher WER of 18.1, worse than the 16.4 of the single MD-RNNT teacher.
    quote: table 3: wers of a streaming conformer student model trained on yt-segments, distilled from non-streaming teacher models. teacher model teacher wer
      on yt-long student wer on yt-long ---------- ---------------- ---------------------- ---------------------- spanish md-rnnt 16.4 33.4 yt-rnnt 18.6 23.4
      yt-ctc 20.2 16.9 teacher ensemble 18.1 16.4
    tier: PRIMARY
    contested: False
    source: Bridging the gap between streaming and non-streaming ASR systems by distilling ensembles of CTC and RNN-T models
  - cid: W6-C28
    claim: In Doutre et al.'s French results, the teacher ensemble's WER of 20.2 was worse than the 18.8 of the single YT-RNNT teacher.
    quote: teacher model teacher wer on yt-long student wer on yt-long ---------- ---------------- ---------------------- ---------------------- spanish md-rnnt
      16.4 33.4 yt-rnnt 18.6 23.4 yt-ctc 20.2 16.9 teacher ensemble 18.1 16.4 portuguese md-rnnt 29.1 31.9 yt-rnnt 22.8 26.7 yt-ctc 24.8 23.0 teacher ensemble
      21.9 20.5 french md-rnnt 31.9 42.8 yt-rnnt 18.8 23.6 yt-ctc 21.0 16.6 teacher ensemble 20.2 16.7
    tier: PRIMARY
    contested: False
    source: Bridging the gap between streaming and non-streaming ASR systems by distilling ensembles of CTC and RNN-T models

### id: 7741df751719#44033f0cfd

- **section:** 6.6 Combining two unequal systems
- **sentence:** With only two systems, combining multiple hypotheses per system beats 1-best ROVER [W6-C07].
- **cited:**
  - cid: W6-C07
    claim: With only two systems, lattice/confusion-network combinations that use multiple hypotheses per system beat 1-best ROVER; ROVER only wins with three
      or more systems.
    quote: CNC and and fWER combination only out-perform ROVER when just two systems are available for combination. With only two systems, combination
      approaches that include multiple hypotheses from each system can obtain better results.
    tier: PRIMARY
    contested: False
    source: Cross-site and intra-site ASR system combination: comparisons on lattice and 1-best methods

### id: 9502c67bf0b6#18cd16a739

- **section:** 6.6 Combining two unequal systems
- **sentence:** Confidence weighting beat unweighted ROVER in 40 of 48 cases by 0.1–1.5 points [W6-C06].
- **cited:**
  - cid: W6-C06
    claim: CRF confidence-weighted ROVER beat unweighted ROVER in 40 of 48 cases, by 0.1 to 1.5 absolute WER points.
    quote: We observe that the CRF confidence weighted ROVER reduces WER beyond the unweighted ROVER in 40 out of all 48 cases. This reduction in WER ranges
      from 0.1% to 1.5% (absolute).
    tier: PRIMARY
    contested: False
    source: Theoretical Analysis of Diversity in an Ensemble of Automatic Speech Recognition Systems

### id: a81b0470858d#f804e7f1a5

- **section:** 6.6 Combining two unequal systems
- **sentence:** Alignment is order-dependent and not guaranteed optimal [W6-C22].
- **cited:**
  - cid: W6-C22
    claim: Iterative ROVER alignment is not guaranteed optimal and depends on the order in which hypotheses are merged.
    quote: Iteratively combining WTNs does not guarantee an optimal composite WTN. The composite WTN is to some extent affected by the order in which the WTNs
      are combined.
    tier: PRIMARY
    contested: False
    source: A post-processing system to yield reduced word error rates: Recognizer Output Voting Error Reduction (ROVER)

### id: 2175a6ac7894#7000c87e37

- **section:** 6.6 Combining two unequal systems
- **sentence:** [W6-C23].
- **cited:**
  - cid: W6-C23
    claim: Before combining systems, Hoffmeister et al. normalized compounds and abbreviations by splitting them into chunks, e.g. EU into E. U.
    quote: For compound words and abbreviations we split them into the largest possible sequence of chunks, e.g. “EU” to “E. U.”.
    tier: PRIMARY
    contested: False
    source: Cross-site and intra-site ASR system combination: comparisons on lattice and 1-best methods

### id: b2c590a32dba#5c363f78ab

- **section:** 6.6 Combining two unequal systems
- **sentence:** AMI-vs-Parakeet acronym spelling already counts as errors in dictatr [L1-C08].
- **cited:**
  - cid: L1-C08
    claim: dictatr's experiments found that AMI writes acronyms as spelled letters while Parakeet Unified writes them as words, which counts as errors.
    quote: **Scoring conventions:** AMI spells acronyms as letters ("T. V.", "L. C. D."). Unified writes "TV" and "LCD", which counts as errors
    tier: PRIMARY
    contested: False
    source: dictatr experiments/README.md at f813a3c

### id: 5c6031cf351e#24c6201162

- **section:** 6.6 Combining two unequal systems
- **sentence:** Deliberation, a second pass over acoustics plus first-pass hypotheses, gave 12% relative over LAS rescoring and 23% on proper nouns [W6-C19], at
  extra compute [W6-C20].
- **cited:**
  - cid: W6-C19
    claim: A deliberation second pass that attends to acoustics and first-pass hypotheses gave 12% relative WER reduction over LAS rescoring on Google Voice
      Search and 23% on a proper-noun set.
    quote: in this work, we propose to attend to both acoustics and first-pass hypotheses using a deliberation network. a bidirectional encoder is used to
      extract context information from first-pass hypotheses. the proposed deliberation model achieves 12% relative wer reduction compared to las rescoring in
      google voice search (vs) tasks, and 23% reduction on a proper noun test set.
    tier: PRIMARY
    contested: False
    source: Deliberation Model Based Two-Pass End-to-End Speech Recognition
  - cid: W6-C20
    claim: The deliberation decoder is larger than the LAS decoder and needs more second-pass computation.
    quote: In terms of computational complexity, the deliberation decoder has a larger size than the LAS decoder, and hence requires more computations in
      second-pass decoding.
    tier: PRIMARY
    contested: False
    source: Deliberation Model Based Two-Pass End-to-End Speech Recognition

### id: 64f6715f25e2#75da0f68d4

- **section:** 6.6 Combining two unequal systems
- **sentence:** Two-pass RNN-T + LAS rescoring cut WER 17–22% (secondary) [W6-C21].
- **cited:**
  - cid: W6-C21
    claim: Two-pass E2E recognition (streaming RNN-T first pass, LAS rescoring) reduced WER 17-22% relative to RNN-T alone with a small latency increase.
    quote:
    tier: SECONDARY
    contested: False
    source: Two-Pass End-to-End Speech Recognition

### id: 6b2dc92b8e12#3210464a15

- **section:** 6.7 Word-level confidence for transducers
- **sentence:** The Go offline result has `YsLogProbs` beside tokens, timestamps and durations [L1-C20, W6-C14].
- **cited:**
  - cid: L1-C20
    claim: sherpa-onnx 1.13.8's Go offline result carries per-token log-probabilities alongside tokens, timestamps and durations.
    quote: Text string Tokens []string Timestamps []float32 Durations []float32 YsLogProbs []float32
    tier: PRIMARY
    contested: False
    source: sherpa-onnx Go bindings v1.13.8 (sherpa_onnx.go, Linux module)
  - cid: W6-C14
    claim: The sherpa-onnx-go v1.13.8 OfflineRecognizerResult struct (recognition result of an offline stream) has a YsLogProbs []float32 field alongside Tokens
      []string, Timestamps and Durations.
    quote: // it contains recognition result of an offline stream. type offlinerecognizerresult struct { text string tokens []string timestamps []float32
      durations []float32 yslogprobs []float32 lang string emotion string event string }
    tier: PRIMARY
    contested: False
    source: sherpa-onnx-go-linux v1.13.8 sherpa_onnx.go (Go binding used by dictatr)

### id: 3d6b7e9c63a6#1afd4fe711

- **section:** 6.7 Word-level confidence for transducers
- **sentence:** Values are log-probabilities ≤ 0 [W6-C15].
- **cited:**
  - cid: W6-C15
    claim: The sherpa-onnx per-token scores are log-probabilities, always at most zero.
    quote: Values are log probabilities (always ≤ 0)
    tier: PRIMARY
    contested: False
    source: Add token-level confidence scores (ys_probs) for offline transducer models (sherpa-onnx PR #2843)

### id: ab2774dba5a1#723aade9c6

- **section:** 6.7 Word-level confidence for transducers
- **sentence:** Locally, greedy decoding with the installed Parakeet returned one log-prob per token on every probed file (63/66/40) [L1-C21].
- **cited:**
  - cid: L1-C21
    claim: With the installed Parakeet model, sherpa-onnx 1.13.8 greedy decoding returned one log-probability per token on every probed file.
    quote: Greedy decoding returned one log-probability per token for every file (tokens=63/66/40, ys_log_probs=63/66/40).
    tier: PRIMARY
    contested: False
    source: L1 local probes: installed model files and shipped sherpa-onnx decoder classes (_local/probes.md)

### id: 00973336c8a4#2eada50155

- **section:** 6.7 Word-level confidence for transducers
- **sentence:** The installed model is RNN-T, not TDT [L1-C26]; the TDT greedy code path keeps the selected token's LogSoftmax value [W6-C13], and NeMo's
  duration confidence is TDT-only [W6-C31].
- **cited:**
  - cid: L1-C26
    claim: The installed Parakeet Unified export is an RNN-T model (EncDecRNNTBPEModel) whose joiner outputs 1025 classes (1024 tokens plus blank) with no
      duration outputs, so it is not a TDT model.
    quote: The installed Parakeet Unified export is an RNN-T model (encoder metadata model_type EncDecRNNTBPEModel) whose joiner outputs 1025 classes, the
      1024-token vocabulary plus blank, with no duration outputs, so it is not a TDT model.
    tier: PRIMARY
    contested: False
    source: L1 local probes: installed model files and shipped sherpa-onnx decoder classes (_local/probes.md)
  - cid: W6-C13
    claim: In sherpa-onnx v1.13.8, the NeMo TDT greedy decoder applies LogSoftmax to the token logits and keeps the log-probability of the selected token.
    quote: auto y = staticcast (std::distance( tokenlogits, std::maxelement(tokenlogits, tokenlogits + vocabsize))); // apply logsoftmax to token logits and get
      log probability std::copy(tokenlogits, tokenlogits + vocabsize, tokenlogitscopy.begin()); logsoftmax(tokenlogitscopy.data(), vocabsize); float logprob =
      tokenlogitscopy[y];
    tier: PRIMARY
    contested: False
    source: sherpa-onnx v1.13.8 offline-transducer-greedy-search-nemo-decoder.cc
  - cid: W6-C31
    claim: NeMo's confidence configuration supports a TDT-specific option to include duration-prediction confidence.
    quote: For TDT models, set `tdt_include_duration_confidence: true` to include duration prediction confidence.
    tier: PRIMARY
    contested: False
    source: ASR Language Modeling and Customization (NeMo-Speech docs, Confidence Estimation section)

### id: 1f0a811dbfef#a67a41960c

- **section:** 6.7 Word-level confidence for transducers
- **sentence:** Results pass through ITN and homophone replacement after decoding [W6-C16], so text and tokens may diverge (inferred) [W6-C16].
- **cited:**
  - cid: W6-C16
    claim: The sherpa-onnx v1.13.8 NeMo transducer recognizer passes each decoding result through Convert, then applies inverse text normalization and homophone
      replacement before setting it as the stream's result.
    quote: auto r = convert(results[i], symboltable, frameshiftms, model-subsamplingfactor()); // remove leading space from bpe tokenization if (!r.text.empty()
      && r.text.front() == ' ') { r.text.erase(0, 1); } r.text = applyinversetextnormalization(std::move(r.text)); r.text =
      applyhomophonereplacer(std::move(r.text)); ss[i]-setresult(r);
    tier: PRIMARY
    contested: False
    source: sherpa-onnx v1.13.8 offline-recognizer-transducer-nemo-impl.h

