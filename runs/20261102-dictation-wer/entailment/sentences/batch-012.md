# Entailment batch batch-012: sentences mode, rubric v4
This view has 949 lines and 50 items. The file reader shows at most 300 lines per call: read every line, paging with ranges such as `:301-600`, before writing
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
Write one JSON row per item to verdicts/<JUDGE>/batch-012.jsonl, with the label under the key "verdict": {"id": "<item id>", "verdict": "<label>", "reason":
"<one sentence>"} plus any fields the rubric adds.

## Items

### id: a77f2f9775fb#6617b76feb

- **section:** 10.4 Personalization from corrections and names
- **sentence:** If every model was accepted, 16.3% of 110 speaker models got worse after supervised learning, and all got worse after semi-supervised learning
  [W12-C36].
- **cited:**
  - cid: W12-C36
    claim: Always accepting the personalized model made 16.3% of 110 speaker models worse after supervised learning and all of them worse after semi-supervised
      learning.
    quote: al- ways accepting the personalized model caused 16.3% of the 110 speaker models to get worse after supervised learning and all of them to get worse
      after semi-supervised learning.
    tier: PRIMARY
    contested: False
    source: Robust Continuous On-device Personalization for Automatic Speech Recognition

### id: a699fc20ca3d#669d8f0945

- **section:** 10.4 Personalization from corrections and names
- **sentence:** After about 11 minutes of data, more rounds raised WER sharply unless acceptance criteria rejected bad models [W12-C35].
- **cited:**
  - cid: W12-C35
    claim: On Librispeaker data, after about 11 minutes of training data, further personalization rounds substantially increased WER unless acceptance criteria
      rejected the bad models.
    quote: However, on the Librispeaker and Librispeaker TTS data sets, after about 11 minutes of training data (6 or 10 training rounds, respectively), we
      observe a sub- stantial WER increase with subsequent training rounds, which can be prevented by using the appropriate acceptance criteria.
    tier: PRIMARY
    contested: False
    source: Robust Continuous On-device Personalization for Automatic Speech Recognition

### id: afadebe6d425#2a7c702c4e

- **section:** 10.4 Personalization from corrections and names
- **sentence:** Gates based on loss, WER and a regression eval suppressed it substantially [W12-C37].
- **cited:**
  - cid: W12-C37
    claim: Without acceptance criteria, catastrophic forgetting on voice search got worse with a longer training horizon; acceptance criteria based on loss, WER
      and a regression eval suppressed it substantially.
    quote: the baseline model, which was trained with data from multi- ple domains including voice search [24], achieved 6.7% wer on the voice search test sets.
      without any acceptance criterion ("always accept"), the forgetting effect is worse with a longer training horizon. with acceptance criteria ("loss + wer +
      regression eval"), the effect is suppressed substantially.
    tier: PRIMARY
    contested: False
    source: Robust Continuous On-device Personalization for Automatic Speech Recognition

### id: bab260b6f1c2#4a27686232

- **section:** 10.4 Personalization from corrections and names
- **sentence:** ASR models were shown to memorize sped-up training examples [W12-C38].
- **cited:**
  - cid: W12-C38
    claim: Using a method in which accurate predictions only for sped-up training examples serve as evidence of memorization, the authors showcased memorization
      in state-of-the-art ASR models.
    quote: hence, accurate predictions only for sped-up training examples can serve as clear evidence for memorization, and the corresponding accuracy can be
      used to measure memorization. using the proposed method, we showcase memorization in the state-of-the-art asr models.
    tier: PRIMARY
    contested: False
    source: Unintended Memorization in Large ASR Models, and How to Mitigate It

### id: ea1c2b743226#c8c0e26809

- **section:** 10.4 Personalization from corrections and names
- **sentence:** Per-example gradient clipping reduced memorization of examples repeated up to 16 times [W12-C42].
- **cited:**
  - cid: W12-C42
    claim: Clipping each example's gradient mitigated memorization for sped-up training examples repeated up to 16 times in the training set.
    quote: We empirically show that clipping each example's gradient can mitigate memorization for sped-up training examples with up to 16 repetitions in the
      training set.
    tier: PRIMARY
    contested: False
    source: Unintended Memorization in Large ASR Models, and How to Mitigate It

### id: 1421f85c24ca#6e1f098cea

- **section:** 10.5 Deployment through sherpa-onnx and int8
- **sentence:** A NeMo adapter is LayerNorm, a linear down-projection, Swish and a linear up-projection [W12-C21].
- **cited:**
  - cid: W12-C21
    claim: The NeMo-style transducer adapter is a LayerNorm, a linear projection to a hidden dimension, a Swish activation and a linear projection back to the
      input dimension.
    quote: Adapter modules comprise an initial Layer Normalization layer, followed by a linear projection to hidden dimension, Swish activation [17] and finally
      a linear projection to the input channel dimension.
    tier: PRIMARY
    contested: False
    source: Damage Control During Domain Adaptation for Transducer Based Automatic Speech Recognition

### id: 506bfd36b9b9#2624266699

- **section:** 10.5 Deployment through sherpa-onnx and int8
- **sentence:** It is added to its input by residual addition [W12-C22].
- **cited:**
  - cid: W12-C22
    claim: NeMo composes adapters by residual addition of the adapter output to its input, with optional stochastic depth.
    quote: we discuss a simple residual additional connection strategy below - that accepts an input to the adapter and an adapters output and simply adds them
      together. it also supports stochasticdepth which enables adapters to be dynamically switched off during training, making training more robust.
    tier: PRIMARY
    contested: False
    source: Adapter Components — NVIDIA NeMo Framework User Guide

### id: 39a76414ed92#c3ec228a4e

- **section:** 10.5 Deployment through sherpa-onnx and int8
- **sentence:** That adds compute per layer (inferred) [W12-C21, W12-C22].
- **cited:**
  - cid: W12-C21
    claim: The NeMo-style transducer adapter is a LayerNorm, a linear projection to a hidden dimension, a Swish activation and a linear projection back to the
      input dimension.
    quote: Adapter modules comprise an initial Layer Normalization layer, followed by a linear projection to hidden dimension, Swish activation [17] and finally
      a linear projection to the input channel dimension.
    tier: PRIMARY
    contested: False
    source: Damage Control During Domain Adaptation for Transducer Based Automatic Speech Recognition
  - cid: W12-C22
    claim: NeMo composes adapters by residual addition of the adapter output to its input, with optional stochastic depth.
    quote: we discuss a simple residual additional connection strategy below - that accepts an input to the adapter and an adapters output and simply adds them
      together. it also supports stochasticdepth which enables adapters to be dynamically switched off during training, making training more robust.
    tier: PRIMARY
    contested: False
    source: Adapter Components — NVIDIA NeMo Framework User Guide

### id: 4813487dedc4#1abf691b4d

- **section:** 10.5 Deployment through sherpa-onnx and int8
- **sentence:** ILMA-style or partial fine-tuning changes existing weights, so the graph keeps its shape [W12-C27].
- **cited:**
  - cid: W12-C27
    claim: ILMA works best when only the last linear layer of the joint network is updated, and it adds no run-time computational cost.
    quote: ILMA is the most effective when we update only the last linear layer of the joint network. ILMA enables a fast text-only adaptation of the E2E model
      without increasing the run-time computational cost.
    tier: PRIMARY
    contested: False
    source: Internal Language Model Adaptation with Text-Only Data for End-to-End Speech Recognition

### id: bd367ebd8357#b590e135a3

- **section:** 10.5 Deployment through sherpa-onnx and int8
- **sentence:** TTS-based text-only adaptation runs only the standard speech front-end at inference [W12-C25], so it adds no inference parts (inferred)
  [W12-C25].
- **cited:**
  - cid: W12-C25
    claim: In the TTS-based text-only adaptation system, only the standard speech front-end is used at inference time.
    quote: At inference time, only the standard speech front-end is used.
    tier: PRIMARY
    contested: False
    source: Text-only domain adaptation for end-to-end ASR using integrated text-to-mel-spectrogram generator

### id: 174da8ca2347#5214a71d59

- **section:** 10.5 Deployment through sherpa-onnx and int8
- **sentence:** The export path fits. sherpa-onnx's Parakeet-TDT v3 script loads a local `.nemo` checkpoint if one is present [W12-C23].
- **cited:**
  - cid: W12-C23
    claim: sherpa-onnx's Parakeet-TDT export script loads a local parakeet-tdt-0.6b-v3.nemo checkpoint when that file is present.
    quote: if path("./parakeet-tdt-0.6b-v3.nemo").isfile(): asrmodel = nemoasr.models.asrmodel.restorefrom( restorepath="./parakeet-tdt-0.6b-v3.nemo" )
    tier: PRIMARY
    contested: False
    source: sherpa-onnx scripts/nemo/parakeet-tdt-0.6b-v3/export_onnx.py

### id: ae0202c92fcc#f2ff031f3a

- **section:** 10.5 Deployment through sherpa-onnx and int8
- **sentence:** When quantizing, it uses QUInt8 for the encoder and QInt8 for the decoder and joiner [W12-C24].
- **cited:**
  - cid: W12-C24
    claim: When quantizing, the sherpa-onnx Parakeet-TDT export script uses the QUInt8 weight type for the encoder and QInt8 for the other components (decoder
      and joiner).
    quote: for m in ["encoder", "decoder", "joiner"]: quantizedynamic( modelinput=f"./{m}.onnx", modeloutput=f"./{m}.int8.onnx", weighttype=quanttype.quint8 if
      m == "encoder" else quanttype.qint8, )
    tier: PRIMARY
    contested: False
    source: sherpa-onnx scripts/nemo/parakeet-tdt-0.6b-v3/export_onnx.py

### id: 1797e7ee7fb7#66f2adc1e6

- **section:** 10.5 Deployment through sherpa-onnx and int8
- **sentence:** The average relative weight change was 0.2%, against 5.6% and 30.9%→25.2% WER without re-quantization [W12-C34, W12-C33].
- **cited:**
  - cid: W12-C34
    claim: With model weights quantized between training rounds, the personalized model achieved no improvement over the baseline, and the average relative
      weight change was only 0.2% (vs 5.6% without quantization, where WER improved to 25.2% after 5 rounds).
    quote: if the model weights are not quantized between training rounds, the wer performance improves to 25.2% after 5 training rounds. however, with
      quantization, the personalized model achieves no improvement over the baseline. the average relative weight change between the initial and personalized
      models was only 0.2% (compared to 5.6% for the case without quantization).
    tier: PRIMARY
    contested: False
    source: Robust Continuous On-device Personalization for Automatic Speech Recognition
  - cid: W12-C33
    claim: Personalization lowered WER from a 30.9% baseline to 25.2% after 5 training rounds when weights were not re-quantized between rounds.
    quote: The WER of the baseline model is 30.9%. If the model weights are not quantized between training rounds, the WER performance improves to 25.2% after 5
      training rounds.
    tier: PRIMARY
    contested: False
    source: Robust Continuous On-device Personalization for Automatic Speech Recognition

### id: 0e8f14e65416#9cd9086a8b

- **section:** 10.6 What this means for dictatr
- **sentence:** | Action (our recommendation) | Cost / risk | Evaluate | Claims |
- | Fine-tune a small part of the model (encoder adapters ≤0.5% of params, or the joint layers) on the user's own corrected dictations. Do not do unconstrained
  full fine-tuning. | GPU training offline; overfitting with under ~1 h of data. | asrlab: WER through wer_normalized.py on the user set **and** on a fixed
  general regression set. | W12-C02, W12-C03, W12-C04, W12-C08, W12-C32 |
- **cited:**
  - cid: W12-C02
    claim: Under constrained domain adaptation, keeping adapter size to roughly 0.25-0.5% of the original parameter count helped prevent too-rapid adaptation
      that impairs original-domain accuracy.
    quote: Under the constrained domain adaptation scenario, we find that limiting the adapter size to roughly 0*:* 25 0*:* 5% of the original parameter count
      helps to prevent too rapid adaptation to the new domain, which impairs the model’s accuracy on the original domain.
    tier: PRIMARY
    contested: False
    source: Damage Control During Domain Adaptation for Transducer Based Automatic Speech Recognition
  - cid: W12-C03
    claim: The UK and Ireland dialect groups had between 28 minutes and 7.5 hours of audio each, and the authors note that so little data lets any adaptation
      process rapidly overfit and damage original-domain accuracy.
    quote: The total audio duration for each group within the dataset ranges from 28 minutes to 7.5 hours. It is a partic- ularly challenging dataset for the
      purpose of domain adaptation, as the minute amount of data per group allows any adaptation process to rapidly overfit to the new domain, significantly
      damaging accuracy in the original domain.
    tier: PRIMARY
    contested: False
    source: Damage Control During Domain Adaptation for Transducer Based Automatic Speech Recognition
  - cid: W12-C04
    claim: Unconstrained domain adaptation showed increased degradation on the original domain, significantly increasing WER, while also attaining the best
      results on the new domain.
    quote: as can be seen from the result in table 1, even after we select candidates that limit degradation on the original domain by a maximum value of,
      unconstrained domain adaptation shows increased degradation on the original domain, significantly increasing the wer, while also attaining the best
      results on the new domain.
    tier: PRIMARY
    contested: False
    source: Damage Control During Domain Adaptation for Transducer Based Automatic Speech Recognition
  - cid: W12-C08
    claim: Residual adapters added to encoder layers achieved adaptation gains similar to full fine-tuning on atypical and accented speech while updating less
      than 0.5% of model parameters.
    quote: we show that by adding a relatively small number of extra parameters to the encoder layers via so-called residual adapter, we can achieve similar
      adaptation gains compared to model fine-tuning, while only updating a tiny fraction (less than 0.5%) of the model parameters. we demonstrate this on two
      speech adaptation tasks (atypical and accented speech)
    tier: PRIMARY
    contested: False
    source: Residual Adapters for Parameter-Efficient ASR Adaptation to Atypical and Accented Speech
  - cid: W12-C32
    claim: For the simulation experiments, only the joint layers, about 3.4 million parameters, were fine-tuned.
    quote: for the simulation experiments, we fine-tune only the joint layers, which amount to about 3.4 million parameters.
    tier: PRIMARY
    contested: False
    source: Robust Continuous On-device Personalization for Automatic Speech Recognition

### id: dc325a1dd84c#a7c357ff6b

- **section:** 10.6 What this means for dictatr
- **sentence:** | Action (our recommendation) | Cost / risk | Evaluate | Claims |
- | Run an A/B that freezes vs unfreezes the decoder/joint. TDT evidence and older work disagree. | Extra training runs. | Same two-set WER. | W12-C10, W12-C12,
  W12-C40 |
- **cited:**
  - cid: W12-C10
    claim: In Shor et al.'s work on personalizing ASR for dysarthric and accented speech, fine-tuning a particular subset of layers (with many fewer parameters)
      often gave better results than fine-tuning the entire model.
    quote: we show that 71% of the improvement comes from only 5 minutes of training data. finetuning a particular subset of layers (with many fewer parameters)
      often gives better results than finetuning the entire model.
    tier: PRIMARY
    contested: True
    source: Personalizing ASR for Dysarthric and Accented Speech with Limited Data
  - cid: W12-C12
    claim: When fine-tuning Parakeet-TDT, freezing the decoder and joint network led to a decline in recognition performance on the Test1 set compared with a
      model in which no components were frozen.
    quote: one in which the joint network and decoder of parakeet-tdt were frozen during fine-tuning, and one in which no components were frozen. the
      comparative results of these two models are presented in table 2. our results show that freezing the decoder and joint network during fine-tuning led to a
      decline in recognition performance on the test1 set.
    tier: PRIMARY
    contested: True
    source: Fine-tuning Parakeet-TDT for Dysarthric Speech Recognition in the Speech Accessibility Project Challenge
  - cid: W12-C40
    claim: In incremental adaptation from LibriSpeech to AMI, updating only the encoder prevented catastrophic forgetting of end-to-end ASR models
      (search-snippet report).
    quote:
    tier: SECONDARY
    contested: True
    source: Updating Only Encoders Prevents Catastrophic Forgetting of End-to-End ASR Models

### id: 66d40a15336b#be2d2c1535

- **section:** 10.6 What this means for dictatr
- **sentence:** | Action (our recommendation) | Cost / risk | Evaluate | Claims |
- | Run text-only adaptation for vocabulary (TTS fine-tuning) from the user's documents. Freeze or recalibrate BatchNorm. | Needs a TTS pipeline offline.
  Synthetic audio alone performs poorly. | WER plus rare-word recall on held-out real audio. | W12-C15, W12-C16, W12-C18, W12-C19, W12-C20, W12-C25 |
- **cited:**
  - cid: W12-C15
    claim: Text-only adaptation helped even a Conformer-L (from a public NeMo Conformer transducer large checkpoint) pretrained on a 24K-hour corpus of read and
      conversational speech (not including SLURP).
    quote: text-only adaptation helps even when the asr model has been trained on a large amount of speech data. for this scenario we finetuned conformer-l
      pretrained on a large corpus of 24k hours of read and conversational speech data (not including slurp) starting from a publicly available checkpoint44 4
      <https://catalog.ngc.nvidia.com/orgs/nvidia/teams/nemo/models/sttenconformertransducerlarge.
    tier: PRIMARY
    contested: False
    source: Text-only domain adaptation for end-to-end ASR using integrated text-to-mel-spectrogram generator
  - cid: W12-C16
    claim: In the large-pretrained-model experiment, text-only finetuning reached 15.0% WER, a 36.2% relative improvement.
    quote: for this scenario we finetuned conformer-l pretrained on a large corpus of 24k hours of read and conversational speech data (not including slurp)
      starting from a publicly available checkpoint44 4 <https://catalog.ngc.nvidia.com/orgs/nvidia/teams/nemo/models/sttenconformertransducerlarge. with
      text-only finetuning the system is able to achieve 15.0% wer (36.2% relative improvement)
    tier: PRIMARY
    contested: False
    source: Text-only domain adaptation for end-to-end ASR using integrated text-to-mel-spectrogram generator
  - cid: W12-C18
    claim: Text-only adaptation remained below adaptation on real audio-text pairs, though the authors call the difference small.
    quote: The quality of text-only adaptation is still below than the quality of training on real data, but the difference is small.
    tier: PRIMARY
    contested: False
    source: Text-only domain adaptation for end-to-end ASR using integrated text-to-mel-spectrogram generator
  - cid: W12-C19
    claim: ASR trained on TTS-synthesized LibriSpeech text still showed a considerable gap to real audio: 45.5% vs 6.3% WER on test-other.
    quote: text from the librispeech [42] audio-text paired dataset to generate spectrograms with random speakers, to train a conformer-m model with layernorm.
      we can see that using more data for tts model leads to a significantly lower wer on both "clean" and "other" parts of the dataset (see table 2), but the
      difference compared to real audio (6.3% vs 45.5% wer on test-other) is still considerable.
    tier: PRIMARY
    contested: False
    source: Text-only domain adaptation for end-to-end ASR using integrated text-to-mel-spectrogram generator
  - cid: W12-C20
    claim: BatchNorm layers cause extra problems when fine-tuning on synthetic audio because their inference statistics come from training-time data and
      mismatch synthetic audio.
    quote: Since BN layers in inference mode use statistics accumulated at training time, due to the mismatch between synthetic and real audio additional issues
      are introduced when using synthetic audio for finetuning.
    tier: PRIMARY
    contested: False
    source: Text-only domain adaptation for end-to-end ASR using integrated text-to-mel-spectrogram generator
  - cid: W12-C25
    claim: In the TTS-based text-only adaptation system, only the standard speech front-end is used at inference time.
    quote: At inference time, only the standard speech front-end is used.
    tier: PRIMARY
    contested: False
    source: Text-only domain adaptation for end-to-end ASR using integrated text-to-mel-spectrogram generator

### id: 0f48e507879e#a5e21e641b

- **section:** 10.6 What this means for dictatr
- **sentence:** | Action (our recommendation) | Cost / risk | Evaluate | Claims |
- | Add name personalization: synthesize data for contact names, then fold in corrected real utterances. | Privacy of names and audio. | Name recall on held-out
  dictations. | W12-C29, W12-C30 |
- **cited:**
  - cid: W12-C29
    claim: For proper-name personalization, a data synthesis approach with no user speech input raised name recall to 48.6%; with speech input, correcting only
      the names raised it to 64.4%, and correcting all recognition errors gave the best recall of 73.5%.
    quote: A data synthesis approach we developed brings it to 48.6%, with no need for speech input from the user. With speech input, if the user corrects only
      the names, the name recall rate improves to 64.4%. If the user corrects all the recognition errors, we achieve the best recall of 73.5%.
    tier: PRIMARY
    contested: False
    source: Personalization of End-to-end Speech Recognition On Mobile Devices For Named Entities
  - cid: W12-C30
    claim: In the named-entity personalization dataset the baseline recall for proper names was 2.4%.
    quote: Therefore, the baseline recall rate for proper names in this dataset is very low: 2.4%.
    tier: PRIMARY
    contested: False
    source: Personalization of End-to-end Speech Recognition On Mobile Devices For Named Entities

### id: 8765c39cdb36#030ad84d27

- **section:** 10.6 What this means for dictatr
- **sentence:** | Action (our recommendation) | Cost / risk | Evaluate | Claims |
- | Gate every update in evaldaemon: accept a model only if loss, user-set WER and regression WER do not get worse. Keep the previous model to fall back to. |
  Low. Needs a stored validation split. | Acceptance log; count of rejected models. | W12-C31, W12-C35, W12-C36, W12-C37 |
- **cited:**
  - cid: W12-C31
    claim: In Google's continuous on-device personalization workflow, fine-tuning runs when the device is idle and charging, and a validation split decides
      whether the personalized model is accepted or rejected.
    quote: When the device is idle and charging, the training data set is used to fine-tune the model for personalization while the validation data set is used
      to determine whether the personalized model should be accepted or rejected.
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
  - cid: W12-C36
    claim: Always accepting the personalized model made 16.3% of 110 speaker models worse after supervised learning and all of them worse after semi-supervised
      learning.
    quote: al- ways accepting the personalized model caused 16.3% of the 110 speaker models to get worse after supervised learning and all of them to get worse
      after semi-supervised learning.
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

### id: 2fc585738df9#d9caf4707f

- **section:** 10.6 What this means for dictatr
- **sentence:** | Action (our recommendation) | Cost / risk | Evaluate | Claims |
- | Measure WER after the int8 export, not on float weights. Train in float and quantize once. | Gains may vanish at int8. | Compare float vs exported int8 WER
  in asrlab. | W12-C24, W12-C33, W12-C34 |
- **cited:**
  - cid: W12-C24
    claim: When quantizing, the sherpa-onnx Parakeet-TDT export script uses the QUInt8 weight type for the encoder and QInt8 for the other components (decoder
      and joiner).
    quote: for m in ["encoder", "decoder", "joiner"]: quantizedynamic( modelinput=f"./{m}.onnx", modeloutput=f"./{m}.int8.onnx", weighttype=quanttype.quint8 if
      m == "encoder" else quanttype.qint8, )
    tier: PRIMARY
    contested: False
    source: sherpa-onnx scripts/nemo/parakeet-tdt-0.6b-v3/export_onnx.py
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

### id: 66e12dc4aee0#0989abc0de

- **section:** 10.6 What this means for dictatr
- **sentence:** | Action (our recommendation) | Cost / risk | Evaluate | Claims |
- | Prefer changes that keep the graph's shape, such as joint or encoder weight updates. Benchmark any added adapter against the 100 ms p90 budget. | Adapters
  add per-layer ops. | evaldaemon latency p90. | W12-C21, W12-C22, W12-C27 |
- **cited:**
  - cid: W12-C21
    claim: The NeMo-style transducer adapter is a LayerNorm, a linear projection to a hidden dimension, a Swish activation and a linear projection back to the
      input dimension.
    quote: Adapter modules comprise an initial Layer Normalization layer, followed by a linear projection to hidden dimension, Swish activation [17] and finally
      a linear projection to the input channel dimension.
    tier: PRIMARY
    contested: False
    source: Damage Control During Domain Adaptation for Transducer Based Automatic Speech Recognition
  - cid: W12-C22
    claim: NeMo composes adapters by residual addition of the adapter output to its input, with optional stochastic depth.
    quote: we discuss a simple residual additional connection strategy below - that accepts an input to the adapter and an adapters output and simply adds them
      together. it also supports stochasticdepth which enables adapters to be dynamically switched off during training, making training more robust.
    tier: PRIMARY
    contested: False
    source: Adapter Components — NVIDIA NeMo Framework User Guide
  - cid: W12-C27
    claim: ILMA works best when only the last linear layer of the joint network is updated, and it adds no run-time computational cost.
    quote: ILMA is the most effective when we update only the last linear layer of the joint network. ILMA enables a fast text-only adaptation of the E2E model
      without increasing the run-time computational cost.
    tier: PRIMARY
    contested: False
    source: Internal Language Model Adaptation with Text-Only Data for End-to-End Speech Recognition

### id: 9973ea92c121#e0d75fd729

- **section:** 10.6 What this means for dictatr
- **sentence:** | Action (our recommendation) | Cost / risk | Evaluate | Claims |
- | Clip per-example gradients, and do not repeat user clips many times. | Small training slowdown. | Memorization test on sped-up clips. | W12-C38, W12-C42 |
- **cited:**
  - cid: W12-C38
    claim: Using a method in which accurate predictions only for sped-up training examples serve as evidence of memorization, the authors showcased memorization
      in state-of-the-art ASR models.
    quote: hence, accurate predictions only for sped-up training examples can serve as clear evidence for memorization, and the corresponding accuracy can be
      used to measure memorization. using the proposed method, we showcase memorization in the state-of-the-art asr models.
    tier: PRIMARY
    contested: False
    source: Unintended Memorization in Large ASR Models, and How to Mitigate It
  - cid: W12-C42
    claim: Clipping each example's gradient mitigated memorization for sped-up training examples repeated up to 16 times in the training set.
    quote: We empirically show that clipping each example's gradient can mitigate memorization for sped-up training examples with up to 16 repetitions in the
      training set.
    tier: PRIMARY
    contested: False
    source: Unintended Memorization in Large ASR Models, and How to Mitigate It

### id: f8904c186e3e#36f023f947

- **section:** 11.1 Custom words and replacements
- **sentence:** Handy's fuzzy Custom Words match similar spellings and sounds, so ordinary words can become names [W13-C04] (contested).
- **cited:**
  - cid: W13-C04
    claim: A Handy setup guide describes Handy's Parakeet-side vocabulary correction as matching similar spellings and sounds over short phrases and warns that
      it is not an exact replacement dictionary, so similar ordinary words can become names.
    quote: parakeet instead uses correction after transcription, matching similar spellings and sounds over short phrases. this is not model training or an
      exact replacement dictionary: similar ordinary words can become names.
    tier: PRIMARY
    contested: True
    source: Global Dictation with Speech-to-Text

### id: 27c1dc415c37#c1221676b0

- **section:** 11.1 Custom words and replacements
- **sentence:** A contributor reports they never reliably fixed names the model kept mishearing, and a lower threshold that caught one term broke other words
  [W13-C02] (contested).
- **cited:**
  - cid: W13-C02
    claim: A Handy contributor reports that Handy's fuzzy Custom Words never reliably fixed names the model consistently mishears, and that lowering the
      matching threshold to catch one term mis-corrected other words.
    quote: i dictate a lot and a few names always come out wrong no matter what - for me, "kortix" always gets transcribed as "cortex", even with it added as a
      custom word. custom words is fuzzy, so it never reliably fixes them, and lowering the threshold to catch one term just mis-corrects others.
    tier: PRIMARY
    contested: True
    source: feat: add deterministic Word Replacements (exact find & replace) for transcripts #1533

### id: 07a7ddb58e9f#d1c32fdfc9

- **section:** 11.1 Custom words and replacements
- **sentence:** Setting the Word Correction Threshold to 0.06 instead of 0.18 stopped unwanted substitutions but left more mistakes uncorrected [W13-C05].
- **cited:**
  - cid: W13-C05
    claim: In the guide author's text-correction checks, lowering Handy's Word Correction Threshold from 0.18 to 0.06 prevented unwanted substitutions in
      ordinary sentences while keeping useful corrections, but the conservative setting also leaves more mistakes unchanged.
    quote: In text-correction checks, reducing Word Correction Threshold from 0.18 to 0.06 prevented unwanted substitutions in ordinary sentences while
      preserving useful corrections. This conservative setting also leaves more mistakes unchanged; it is a starting point to test with your own vocabulary.
    tier: PRIMARY
    contested: False
    source: Global Dictation with Speech-to-Text

### id: 28556cb81f03#4a2cf1ee37

- **section:** 11.1 Custom words and replacements
- **sentence:** The proposed fix is exact, case-insensitive, whole-word replacements, run after fuzzy matching and before filler filtering [W13-C03].
- **cited:**
  - cid: W13-C03
    claim: A proposed Handy Word Replacements feature applies exact, case-insensitive, whole-word from-to substitutions to every transcription, treats an empty
      target as deletion, and runs after fuzzy Custom Words and before filler filtering.
    quote: Word Replacements adds explicit from->to rules: exact, case-insensitive, whole-word substitution applied to every transcription (an empty target
      removes a word). Runs after fuzzy Custom Words and before filler filtering so the output stays clean.
    tier: PRIMARY
    contested: False
    source: feat: add deterministic Word Replacements (exact find & replace) for transcripts #1533

### id: c1e40422995f#07eda05dba

- **section:** 11.1 Custom words and replacements
- **sentence:** Wispr Flow's replacements are also literal; the longer phrase wins on overlap [W13-C27, W16-C04].
- **cited:**
  - cid: W13-C27
    claim: Wispr Flow prefers the longer phrase when correction rules overlap, and its replacements are literal and not language-aware.
    quote: Flow prefers the longer phrase when rules overlap, and replacements are literal and not language-aware, so avoid mapping phrases you want left alone.
    tier: PRIMARY
    contested: False
    source: Teach Flow your words with the dictionary | Wispr Flow Help Center
  - cid: W16-C04
    claim: Wispr Flow documents that its dictionary replacements are literal and not language-aware (longer phrase wins on overlap) and warns users not to map
      phrases they want left alone.
    quote: Flow prefers the longer phrase when rules overlap, and replacements are literal and not language-aware, so avoid mapping phrases you want left alone.
    tier: PRIMARY
    contested: False
    source: Teach Flow your words with the dictionary (Wispr Flow Help Center)

### id: 9c19f2917ee5#6788430335

- **section:** 11.1 Custom words and replacements
- **sentence:** TypeWhisper applied corrections alphabetically, so a shorter prefix entry blocked a longer one [W13-C25].
- **cited:**
  - cid: W13-C25
    claim: TypeWhisper applied corrections in alphabetical order of the original text, so a shorter entry that is a prefix of a longer one won and blocked the
      longer correction.
    quote: Corrections are applied in alphabetical order of the original text, so a shorter entry that is a prefix of a longer one wins: with `clawed` →
      `Claude` and `clawed code` → `Claude Code`, "clawed code" becomes "Claude code" because `clawed` is applied first and the longer entry can no longer
      match.
    tier: PRIMARY
    contested: False
    source: Dictionary corrections run after LLM post-processing, so the LLM rewrites misrecognitions before corrections can match #1418

### id: 6d438b1d2680#e3c52f8cfa

- **section:** 11.1 Custom words and replacements
- **sentence:** It also ran corrections after LLM post-processing, which rewrote misrecognitions beyond exact match [W13-C22].
- **cited:**
  - cid: W13-C22
    claim: A TypeWhisper user reported that dictionary corrections run after LLM post-processing, so when a workflow is active the model sees the raw
      misrecognition first and often rewrites it into a form the exact-match correction no longer recognizes.
    quote: Dictionary corrections run after LLM post-processing, so when a workflow is active the model sees the raw misrecognition first and often rewrites it
      into a form the exact-match correction no longer recognizes.
    tier: PRIMARY
    contested: False
    source: Dictionary corrections run after LLM post-processing, so the LLM rewrites misrecognitions before corrections can match #1418

### id: c0885b3886b9#6fae3c5a08

- **section:** 11.1 Custom words and replacements
- **sentence:** This missed 3 of about 40 dictations that should have been corrected [W13-C23].
- **cited:**
  - cid: W13-C23
    claim: In the reporter's history from late August to mid-September, 3 of about 40 dictations where a correction should have applied were missed through this
      LLM-before-correction ordering.
    quote: In my history from late August to mid-September, 3 of about 40 dictations where a correction should have applied were missed this way.
    tier: PRIMARY
    contested: False
    source: Dictionary corrections run after LLM post-processing, so the LLM rewrites misrecognitions before corrections can match #1418

### id: 2335ebbb004a#7d3df2b60b

- **section:** 11.1 Custom words and replacements
- **sentence:** The LLM also pushed real names toward common words [W13-C24].
- **cited:**
  - cid: W13-C24
    claim: The same report notes that workflow prompts carried no information about the user's terms, so the LLM changed legitimate product and personal names
      toward more common words.
    quote: Workflow prompts carry no information about the user's terms or correction targets, so the model "corrects" legitimate spellings (product and
      personal names) toward more common words.
    tier: PRIMARY
    contested: False
    source: Dictionary corrections run after LLM post-processing, so the LLM rewrites misrecognitions before corrections can match #1418

### id: bcdb2f11a6f5#cab7dbfeda

- **section:** 11.2 Context, warm-up, pre-roll and finalize latency
- **sentence:** Wispr Flow uses names visible on screen, such as email recipients, to recognize proper nouns [W13-C28].
- **cited:**
  - cid: W13-C28
    claim: Wispr Flow's Context Awareness uses names and context visible on screen, such as email recipients, to recognize proper nouns and preserve
      capitalization.
    quote: Flow uses names and context visible on screen, such as email recipients, to recognize proper nouns and preserve capitalization.
    tier: PRIMARY
    contested: False
    source: Context Awareness | Wispr Flow Help Center

### id: 136872a3963e#75b569ef37

- **section:** 11.2 Context, warm-up, pre-roll and finalize latency
- **sentence:** It skips context when reading it cannot finish quickly [W13-C29].
- **cited:**
  - cid: W13-C29
    claim: Wispr Flow skips context reading for any dictation where it cannot complete quickly, so dictation is not slowed down.
    quote: Context reading is skipped for any dictation where it cannot complete quickly, so dictation is never slowed down.
    tier: PRIMARY
    contested: False
    source: Context Awareness | Wispr Flow Help Center

### id: 1efa9a052a80#832b23bd72

- **section:** 11.2 Context, warm-up, pre-roll and finalize latency
- **sentence:** It also skips formatting for command mode and AI apps, and returns the raw transcript if formatting fails [W13-C30].
- **cited:**
  - cid: W13-C30
    claim: Wispr Flow skips formatting for command-mode dictations and for apps it recognizes as AI apps, and returns the raw transcript when formatting fails.
    quote: Command-mode dictations and dictations into apps Flow recognizes as AI apps skip formatting by design, and Flow returns the raw transcript when
      formatting fails.
    tier: PRIMARY
    contested: False
    source: Auto Cleanup: control how much Flow edits your dictation | Wispr Flow Help Center

### id: 49367aeb80c5#4a9d1f66b2

- **section:** 11.2 Context, warm-up, pre-roll and finalize latency
- **sentence:** Superwhisper uses app, selected-text and clipboard context [W13-C34] (secondary).
- **cited:**
  - cid: W13-C34
    claim: Superwhisper's Super mode uses application, selected-text and clipboard context, including text copied within 3 seconds of dictation or during it.
    quote:
    tier: SECONDARY
    contested: False
    source: Super - Superwhisper

### id: 8c9ab40a2ff0#764f04f053

- **section:** 11.2 Context, warm-up, pre-roll and finalize latency
- **sentence:** Dragon can adapt to the user's Sent email [W13-C31].
- **cited:**
  - cid: W13-C31
    claim: Dragon's Learn from sent e-mails option adapts its language model from the user's Sent email to recognize their typical phrasing and word order, and
      Dragon advises not to use it if Sent email is in more than one language.
    quote: If selected, Dragon adapts the Language Model from your Sent email to better recognize the phrasing and word order you typically use. If deselected,
      Dragon only adds contact names to your vocabulary. Do not select this option if you have Sent email in more than one language.
    tier: PRIMARY
    contested: False
    source: Learn from sent e-mails (Dragon Professional Individual help)

### id: d9ad5fd8466f#4ded1f8900

- **section:** 11.2 Context, warm-up, pre-roll and finalize latency
- **sentence:** | Product | Mechanism | Reported result | cids |
- | Hex | Primed AVAudioRecorder | ~500 ms less latency on successive recordings | W13-C08 |
- **cited:**
  - cid: W13-C08
    claim: Hex's changelog says keeping AVAudioRecorder primed between sessions eliminated about 500 ms of latency for successive recordings.
    quote: Optimize recorder startup by keeping AVAudioRecorder primed between sessions, eliminating ~500ms latency for successive recordings
    tier: PRIMARY
    contested: False
    source: kitlangton/Hex CHANGELOG.md

### id: 78b847a1daa8#3ecb545a0a

- **section:** 11.2 Context, warm-up, pre-roll and finalize latency
- **sentence:** | Product | Mechanism | Reported result | cids |
- | Hex | 1 s silent probe on model load | Prewarms stream graph | W13-C14 |
- **cited:**
  - cid: W13-C14
    claim: When a model is loaded or switched, Hex probes a one-second silent stream, which also prewarms the stream graph.
    quote: Load or switch model -> Probe a one-second silent stream (also prewarms the stream graph)
    tier: PRIMARY
    contested: False
    source: Hex (Rust) docs/features/dictation.md

### id: 12c3a4f2809a#dde9374a00

- **section:** 11.2 Context, warm-up, pre-roll and finalize latency
- **sentence:** | Product | Mechanism | Reported result | cids |
- | Hex replay | 450 ms warm pre-roll vs 0 ms cold | Pre-roll kept the first word with speech 300 ms before key press; cold capture lost syllables at 150–300 ms
  | W13-C10 |
- **cited:**
  - cid: W13-C10
    claim: In Hex's replay harness, a warm 450 ms pre-roll kept the initial word even when speech began 300 ms before the key press, whereas cold capture with 0
      ms pre-roll lost initial syllables when speech preceded microphone readiness by 150-300 ms.
    quote: Warm 450 ms pre-roll kept the initial word even when speech began `-300 ms` before press, whereas cold 0 ms pre-roll lost initial syllables when
      speech preceded readiness by `150–300 ms`.
    tier: PRIMARY
    contested: False
    source: Hex (Rust) docs/features/dictation.md

### id: 748486ba0dfb#edcd7ca8f6

- **section:** 11.2 Context, warm-up, pre-roll and finalize latency
- **sentence:** | Product | Mechanism | Reported result | cids |
- | TypeWhisper | 500 ms ring buffer, non-Bluetooth only | ~130 ms to first buffer without it; word overlap 67–92% without vs 100% with | W13-C19, W13-C20,
  W13-C21 |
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
  - cid: W13-C20
    claim: Without pre-roll, the TypeWhisper author measured about 130 ms from recording request to first audio buffer, and the first word is lost whenever
      speech starts earlier than that.
    quote: built-in and usb inputs only call engine.prepare() in the prewarm and start the engine after the press, and clearrecordingbuffer discards anything
      captured before the request. request to first buffer was about 130 ms in my runs, and the first word is lost whenever speech starts earlier than that.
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

### id: a959d2132db6#4e5663854e

- **section:** 11.2 Context, warm-up, pre-roll and finalize latency
- **sentence:** | Product | Mechanism | Reported result | cids |
- | Hex | Pads Parakeet clips < 1.5 s | Needed by FluidAudio runtime | W13-C09 |
- **cited:**
  - cid: W13-C09
    claim: Hex pads Parakeet recordings shorter than 1.5 s so that the FluidAudio runtime accepts them.
    quote: Pad sub-1.5s Parakeet recordings so FluidAudio accepts them
    tier: PRIMARY
    contested: False
    source: kitlangton/Hex CHANGELOG.md

### id: d989b7c867c6#106889b3d9

- **section:** 11.2 Context, warm-up, pre-roll and finalize latency
- **sentence:** Before Hex added a release tail, the final word survived 10/10 real clips at 0 to +200 ms release, but only 4/10 at −150 ms and 2/10 at −200 ms
  (Unified English) [W13-C11].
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

### id: 17d118b2fb74#6b6db0d008

- **section:** 11.2 Context, warm-up, pre-roll and finalize latency
- **sentence:** Hex now waits a 200 ms tail (300 ms if stalled) [W13-C12] and feeds 400 ms of silence at finalize [W13-C13].
- **cited:**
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

### id: a4a91a22e6e5#c6a31e3244

- **section:** 11.2 Context, warm-up, pre-roll and finalize latency
- **sentence:** Whole-clip transcription of 10.6–54.6 s clips took 168–889 ms [W13-C15].
- **cited:**
  - cid: W13-C15
    claim: In a Hex replay of FLEURS clips at 1x into its production engine, every clip finished from the live stream 34-40 ms after the release tail (163 ms
      for the first, cold clip), against 168-889 ms for whole-clip transcription of 10.6-54.6 s clips.
    quote: FLEURS clips replayed at 1× into the production engine with live text:** the stream qualified and every clip finished from it in 34–40 ms after the
      release tail (163 ms for the first, cold), against 168–889 ms whole-clip for 10.6–54.6 s.
    tier: PRIMARY
    contested: False
    source: Hex (Rust) docs/features/dictation.md

### id: 9f8b29257ad8#ae3f84ab53

- **section:** 11.2 Context, warm-up, pre-roll and finalize latency
- **sentence:** - Hex's stream can drop words after 6–13 s pauses, and the loss reaches the pasted text [W13-C16] (contested).
- **cited:**
  - cid: W13-C16
    claim: Hex documents that its live stream can drop the first words spoken after a pause, and because a stream with text is never retranscribed the loss
      reaches the pasted text; in real dictation, words resuming after 6 s and 13 s pauses were lost or garbled.
    quote: the stream can drop the first words spoken after a pause, and the paste carries the loss because a stream with text is never retranscribed. In real
      dictation the words that resumed after 6 s and 13 s pauses were lost or garbled.
    tier: PRIMARY
    contested: True
    source: Hex (Rust) docs/features/dictation.md

### id: 681e8887afcb#a5eb29bb8d

- **section:** 11.2 Context, warm-up, pre-roll and finalize latency
- **sentence:** Feeding only the first 2.5 s and last 0.3 s of each pause [W13-C17] cut lost words from 18/36 to 0/36 in replays, not re-measured on a real
  model [W13-C18].
- **cited:**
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

### id: d528fbee55b1#aa9bd9155b

- **section:** 11.2 Context, warm-up, pre-roll and finalize latency
- **sentence:** - In Handy, Silero VAD discarded most speech from a Bluetooth mic [W13-C06].
- **cited:**
  - cid: W13-C06
    claim: The guide author found that Silero VAD in Handy discarded most speech from a DJI Mic 3 Bluetooth input, and disabling VAD restored full sentences.
    quote: Silero VAD discarded most speech from my DJI Mic 3 Bluetooth input; disabling it restored full sentences.
    tier: PRIMARY
    contested: False
    source: Global Dictation with Speech-to-Text

### id: e7b903bfb279#3f47802983

- **section:** 11.2 Context, warm-up, pre-roll and finalize latency
- **sentence:** - An INT8 encoder dropped passages from a ~70 s recording; an FP32 encoder restored them [W13-C07] (contested).
- **cited:**
  - cid: W13-C07
    claim: In the guide author's tests, an older ONNX INT8 encoder omitted passages from a roughly 70-second recording, and replacing only that encoder with
      FP32 restored them.
    quote: In my tests, the older ONNX INT8 encoder also omitted passages from a roughly 70-second recording; replacing only that encoder with FP32 restored
      them.
    tier: PRIMARY
    contested: True
    source: Global Dictation with Speech-to-Text

### id: 6d270417f193#baa26771c1

- **section:** 11.3 Learning from corrections
- **sentence:** Wispr Flow auto-learns only when the user edits dictated text, and not every edit becomes an entry [W16-C01].
- **cited:**
  - cid: W16-C01
    claim: Wispr Flow on Mac and Windows auto-adds corrected words to the personal dictionary only when the auto-learn setting is on and the user changes the
      dictated text; not every correction becomes an entry, and learned words are announced in batched notifications.
    quote: On Mac and Windows, Flow adds corrected words to your personal dictionary automatically only when “auto-learn words” is on and you change the
      dictated text; with the setting off, nothing is learned. Not every correction becomes an entry, and Flow announces batches of learned words in a
      notification.
    tier: PRIMARY
    contested: False
    source: Teach Flow your words with the dictionary (Wispr Flow Help Center)

### id: 7f6df9083a0a#d2232dbda6

- **section:** 11.3 Learning from corrections
- **sentence:** It skips paths, URLs, code, IDs, numbers, dates, everyday words and common names [W16-C02], and never re-adds deleted words [W16-C03].
- **cited:**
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

### id: 45efdb9594e1#c31fa44152

- **section:** 11.3 Learning from corrections
- **sentence:** VoiceInk suggests replacements from corrections offline [W13-C33] (secondary).
- **cited:**
  - cid: W13-C33
    claim: VoiceInk's documentation says Dictionary Auto Learn suggests Word Replacements when the user corrects dictated text and runs on the Mac without an AI
      provider or internet connection.
    quote:
    tier: SECONDARY
    contested: False
    source: Dictionary Auto Learn - VoiceInk Docs

