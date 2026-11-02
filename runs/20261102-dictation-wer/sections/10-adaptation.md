## 10. Making the same model better: adaptation and personalization

The model must keep its size and speed. That rules out larger models but not changes to the weights. This section covers updating a few parameters with small data, adapting from text or TTS, learning from user corrections, and getting the result through the sherpa-onnx export. None of the evidence below was measured on Parakeet Unified, which is RNN-T. The closest evidence is on the Parakeet TDT siblings or on older transducers.

### 10.1 Small-data adaptation and forgetting

Small updates can match full fine-tuning. Residual adapters in the encoder layers matched full fine-tuning on atypical and accented speech while updating under 0.5% of parameters [W12-C08]. In personalization for ALS and accented speech, personalized models cut WER by 62% and 35% relative [W12-C09]. In that work, fine-tuning a subset of layers often beat fine-tuning the whole model (contested) [W12-C10].

Small data overfits fast. In Majumdar et al., the UK and Ireland dialect groups had 28 minutes to 7.5 hours of audio each. The authors note that this little data lets any adaptation overfit quickly and damage accuracy on the original domain [W12-C03]. Unconstrained adaptation gave the best new-domain results but raised original-domain WER significantly [W12-C04]. Keeping adapters to about 0.25–0.5% of the original parameter count slowed adaptation enough to protect the original domain [W12-C02]. With those constraints, they got strong target-domain results with limited original-domain loss [W12-C01].

Where the adapter sits matters. Encoder adapters adapt acoustics. Decoder (prediction network) adapters adapt vocabulary. Joint adapters adapt both [W12-C05]. Decoder adapters helped little on dialect transfer; the authors offer the acoustic nature of that shift as a reasonable explanation, not a proven cause [W12-C06]. Very short utterances are hard. Models trained on 15–20 s segments lack context on single words of 1 s or less [W12-C07]. One report says updating only the encoder prevented catastrophic forgetting when adapting from LibriSpeech to AMI (secondary, contested) [W12-C40]. Another says on-device encoder fine-tuning helped speech-impaired users with about 1.5 h of data per user (secondary) [W12-C39].

Parakeet-TDT evidence on freezing measures a different thing. On dysarthric speech, freezing the TDT decoder and joint network lowered target-domain accuracy on Test1 compared with freezing nothing (contested) [W12-C12]. The encoder-only report above concerns forgetting on the original domain (secondary, contested) [W12-C40], so the two results need not contradict each other (inferred). That TDT system reached 5.97 WER on Test1 with beam width 40 and temperature 1.2 [W12-C11]. Fine-tuning only on audio with repetitions lowered Dev accuracy [W12-C13]. NVIDIA's v3 report says weight-scheduled fine-tuning beat fine-tuning on high-quality data alone by 1.5% absolute WER on CoVoST2, and credits less forgetting (secondary) [W12-C41].

### 10.2 Text-only and TTS-based adaptation

Text-only adaptation works on transducers. In a TTS-based system, text-only fine-tuning brought a NeMo Conformer-L transducer, pretrained on 24K hours that excluded the SLURP target domain, to 15.0% WER on that target, a 36.2% relative gain [W12-C15, W12-C16]. On WSJ eval-92 it gave 47% relative improvement from text alone [W12-C17]. It still trailed adaptation on real audio-text pairs, but the authors call the gap small [W12-C18].

Text mostly reaches the model's language side. In a transducer, decoder (prediction network) adapters adapt vocabulary [W12-C05], and they mainly affect the transducer's internal language modeling [W12-C06]. That is why text-only routes suit new words and phrasing rather than new voices or rooms (inferred) [W12-C05, W12-C06].

Internal LM adaptation (ILMA) is a second text-only route. On 30K-hour transformer transducers it cut WER by up to 34.9% relative [W12-C26]. It works best when only the joint network's last linear layer is updated, and it adds no run-time cost [W12-C27]. It needs a model trained with an internal-LM loss as well as the usual loss (contested) [W12-C28]. Whether Parakeet Unified was trained that way is [NFD].

### 10.3 Pitfalls of synthetic audio

Synthetic audio alone is weak. An ASR model trained on TTS-synthesized LibriSpeech text (training from synthetic speech, not fine-tuning) gave 45.5% WER on test-other, against 6.3% with real audio [W12-C19]. BatchNorm layers cause extra trouble when fine-tuning on synthetic audio, because their stored statistics do not match it [W12-C20].

### 10.4 Personalization from corrections and names

Names start out very poor on a purpose-built set. On the named-entity personalization dataset, baseline proper-name recall was 2.4% [W12-C30]. Data synthesis with no user speech raised recall to 48.6%. With user speech, correcting only the names gave 64.4%. Correcting all errors gave 73.5% [W12-C29].

Continuous personalization needs gates. Google fine-tunes while the device is idle and charging. A validation split decides whether to accept the new model [W12-C31]. Their simulations tuned only the joint layers, about 3.4M parameters [W12-C32]. If every model was accepted, 16.3% of 110 speaker models got worse after supervised learning, and all got worse after semi-supervised learning [W12-C36]. After about 11 minutes of data, more rounds raised WER sharply unless acceptance criteria rejected bad models [W12-C35]. Without gates, forgetting on voice search grew with longer training. Gates based on loss, WER and a regression eval suppressed it substantially [W12-C37].

Memorization is a real risk. ASR models were shown to memorize sped-up training examples [W12-C38]. Per-example gradient clipping reduced memorization of examples repeated up to 16 times [W12-C42].

### 10.5 Deployment through sherpa-onnx and int8

Adapters can sit in the graph as small residual blocks. A NeMo adapter is LayerNorm, a linear down-projection, Swish and a linear up-projection [W12-C21]. It is added to its input by residual addition [W12-C22]. That adds compute per layer (inferred) [W12-C21, W12-C22]. Whether a merged adapter would keep speed identical is [NFD]. ILMA updates only the joint network's last linear layer and adds no run-time cost [W12-C27]; by extension, updating existing joint or encoder weights should leave the graph's shape unchanged (inferred). TTS-based text-only adaptation runs only the standard speech front-end at inference [W12-C25], so it adds no inference parts (inferred) [W12-C25].

The only export script in the evidence is for the TDT sibling: sherpa-onnx's Parakeet-TDT v3 script loads a local `.nemo` checkpoint if one is present [W12-C23]. When quantizing, it uses QUInt8 for the encoder and QInt8 for the decoder and joiner [W12-C24]. The installed model is an RNN-T Unified export, not TDT [L1-C26]; whether its export uses the same script and handles an RNN-T joiner is [NFD]. Any re-export should follow §9's quantization findings (our recommendation). The risk is quantization erasing the gain. With weights re-quantized between training rounds, personalization gave no gain. The average relative weight change was 0.2%, against 5.6% and 30.9%→25.2% WER without re-quantization [W12-C34, W12-C33]. Keeping the full model in fp32 is not an escape: an fp32 control cost +1.32 GB RSS over int8 (3.39 vs 2.07 GB, TDT v2) [L1-C42], far over the run brief's ~300 MB added-memory bar [L1-C48], so we treat fp32 as a diagnostic only (our recommendation).

### 10.6 What this means for dictatr

| Action (our recommendation) | Cost / risk | Evaluate | Claims |
|---|---|---|---|
| Fine-tune the joint layers first (shape-preserving; the continuous-personalization simulations tuned only the joint layers, ~3.4M params). Use encoder adapters ≤0.5% of params only if they can be merged or pass the brief's 100 ms added-p90 bar. Do not do unconstrained full fine-tuning. Train on the user's own corrected dictations: the 24-dictation benchmark (2,152 reference words) is read FLEURS sentences, so it likely does not reflect the user's own vocabulary (inferred). | GPU training offline. Degradation was seen after ~11 min of data without acceptance gates; dialect data that overfit ranged 28 min–7.5 h. | asrlab: WER through wer_normalized.py (state which mode; "whisper" mode uses Whisper's English normalizer) on the user set **and** on a fixed general regression set; its paired bootstrap already gives the interval. | W12-C02, W12-C03, W12-C04, W12-C08, W12-C27, W12-C32, W12-C35, L1-C01, L1-C43, L1-C44, L1-C48, L1-C49 |
| A/B freeze vs unfreeze of the decoder/joint, scoring both the user set and the regression set (contested evidence: freezing hurt target accuracy on TDT; encoder-only updates limited forgetting (secondary)). | Extra training runs. | Same two-set WER. | W12-C12, W12-C40 (secondary) |
| Run text-only adaptation for vocabulary (TTS fine-tuning) from the user's documents. Freeze or recalibrate BatchNorm. | Needs a TTS pipeline offline. Synthetic audio alone performs poorly. | WER plus rare-word recall on held-out real audio. | W12-C15, W12-C16, W12-C18, W12-C19, W12-C20, W12-C25 |
| Add name personalization: synthesize data for contact names, then fold in corrected real utterances. | Privacy of names and audio. | Name recall on held-out dictations. | W12-C29, W12-C30 |
| Gate every update in evaldaemon: accept a model only if loss, user-set WER and regression WER do not get worse. Keep the previous model to fall back to. | Low. Needs a stored validation split. | Acceptance log; count of rejected models. | W12-C31, W12-C35, W12-C36, W12-C37 |
| Measure WER after the int8 export, not on float weights. Train in float and quantize once. fp32 runtime is not shippable (+1.32 GB RSS vs the brief's ~300 MB bar) (our recommendation). | Gains may vanish at int8; Unified export script [NFD]. | Compare float vs exported int8 WER in asrlab. | W12-C24, W12-C33, W12-C34, L1-C26, L1-C42, L1-C48 |
| Prefer changes that keep the graph's shape (inferred), such as joint or encoder weight updates. Benchmark any added adapter against the brief's 100 ms added-p90 bar. | Adapters add per-layer ops. | evaldaemon latency p90. | W12-C21, W12-C22, W12-C27, L1-C48 |
| Clip per-example gradients, and do not repeat user clips many times (clipping held up to 16 repetitions). | Training-time cost of clipping not measured [NFD]. | Memorization test on sped-up clips. | W12-C38, W12-C42 |

### 10.7 Open questions / [NFD]

- No result measures adaptation on Parakeet Unified (RNN-T) itself, or on English dictation.
- [NFD] whether Parakeet Unified was trained with an internal-LM loss, which ILMA needs (W12-C28).
- [NFD] whether adapters can be merged into base weights before ONNX export with no speed cost.
- [NFD] how much of a float-model gain survives sherpa-onnx QUInt8/QInt8 export. Only the re-quantization-between-rounds result exists (W12-C34).
- [NFD] the minimum user data for a net gain on dictation. The evidence spans about 11 min to 7.5 h, on other tasks.
- How the internal LM cleans up repetitions in Parakeet-TDT remains unresolved (W12-C14 is only partially supported, so it is not used above).
