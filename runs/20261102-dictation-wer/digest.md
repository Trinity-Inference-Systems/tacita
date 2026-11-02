# Digest: lowering dictatr's WER without changing the model (run 20261102-dictation-wer)

**Answer.** Nothing outside the model has a measured WER win on dictatr's pipeline yet, except the per-window level normalization it already ships (plain WER 9.21% → 5.65% on 24 read dictations). Those dictations are read FLEURS sentences, so build a personal dictation test set first. After that, the evidence supports cheap speed and capture fixes, and rare-word handling through a structured lexicon with phonetic matching. Rare/OOV words are 34.9% of read-dictation errors; exact homophones are 1.9%.

**Findings (report §§2–11).**
- **Error mix:** rare/OOV 34.9%, near-homophones 17.0% (mostly function-word and inflection swaps), exact homophones 1.9%. On AMI, 51.5% of errors are fillers and function words.
- **Hotwords:** stock sherpa-onnx hotwords need modified beam search, which scored 12.06% against 10.28% for greedy on dictatr's windows. In the local probe, plain words failed to encode while BPE pieces worked; score 3 fixed 1 of 4 errors; scores 5 and 8 looped hundreds of insertions, even on audio without the word.
- **Lexicons and G2P:** every vendor separates written form from spoken form (sounds-like, pronunciation, boost, find-and-replace). Phonetic correction gained 6.4–21.4% relative in one study, at 77–87% precision and with vocabularies drawn from the references. For G2P, use CMUdict plus Phonetisaurus (BSD) or g2p_en (Apache) offline at save time; even good G2P gets about a quarter of words wrong.
- **Homophones, LM fusion, correctors:**
  - Homophone checkers have a small ceiling here and documented false alarms.
  - n-gram fusion needs the beam path or a custom greedy decoder, with no CPU evidence for either.
  - Prompted LLM correction made strong models worse (contested).
  - The polish is an external call with a 12 s timeout.
- **Front-end:** enhancement mostly hurts modern ASR (contested). This machine's default mic runs WebRTC noise suppression, AGC and transient suppression, so A/B it against the raw mic.
- **Speed:** the Vulkan path (a GGUF Q8_0 export of Unified) is already measured on this 780M: p90 0.51→0.20 s, CPU 0.51→0.09 CPU-s/audio-s, lower total memory, WER tied. Turning ORT thread spinning off cut 662→107 ms on another host. Re-decoding costs 2.89 s of audio per audio-second. Unified's int8 vs fp32 gap is unmeasured; fp32 costs +1.32 GB.
- **Already shipping** (the red team caught the draft recommending these): custom words longest-first before the polish, filler removal, a 0.4 s pre-roll, the paired bootstrap.

**Next (§12, our recommendation).**
1. Personal test set with session-blocked bootstrap.
2. ORT config: spinning and memory pattern off.
3. PipeWire raw-vs-processed A/B, plus a key-offset replay; tune pre-roll and tail within the 100 ms bar.
4. Optional Vulkan decoder.
5. Then measure: phonetic matching over custom words, blank penalty 0–0.75, fp32-vs-int8 as a diagnostic, fewer re-decodes, boundary merging, ITN or formatting rules.
6. Later or only if triggered: greedy boosting/n-gram decoder fork, personal LM, joint-layer personalization, small corrector.
7. Don't: stock beam hotwords, neural denoisers, two-system voting, a local prompted LLM, CoreML/DirectML/ROCm, an fp32 encoder in production.

**Confidence:** high for local measurements, probes and code facts. Medium for transfer of external results from other models, GPUs and medical or meeting audio. Low for effect sizes on your own dictation, which nobody has measured.

**Gate:** green twice with `--require-entailment`.
- 549 PRIMARY claims supported; the 5 partial ones are uncited.
- All 859 citing sentences supported, density 0.865.
- Judge kappa 0.741 for claims and 0.725 for sentences.
- Red team: 100 findings (22 high), all applied or reasoned in `redteam/fixlog-*.md`.

**Top sources:** dictatr's experiments README and code (L1), "When De-noising Hurts" (W8), NGPU-LM (W2), SpellMapper (W3), sherpa-onnx code and issues (W1, W9, W11), Hex and TypeWhisper repos (W13), Wispr Flow docs (W14, W16).

**Unresolved:** Unified int8 vs fp32; spinning gains on the 8845H; CPU cost of greedy fusion; WebRTC NS effect on ASR; your own error mix; confidence calibration. The vault commit (A7) waits for dev1 and your review.
