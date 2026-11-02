# L1 probes (2026-11-02)

## Installed final-recognizer model files

Command: ls /home/waffle/.local/share/dictatr/models/sherpa-onnx-nemo-parakeet-unified-en-0.6b-int8-non-streaming

The installed Parakeet Unified model directory contains exactly these files: decoder.int8.onnx encoder.int8.onnx joiner.int8.onnx tokens.txt 

## NeMo beam-search decoder in the shipped sherpa-onnx library

Command: strings libsherpa-onnx-c-api.so (sherpa-onnx-go-linux v1.13.8) | grep ModifiedBeamSearchNeMo

The shipped sherpa-onnx 1.13.8 C API library contains the class OfflineTransducerModifiedBeamSearchNeMoDecoder.

## Per-token log-probs and hotwords for the installed Parakeet model

Command: go run ./runs/20261102-dictation-wer/_local/probe data/dictation-bench/utt/fleurs-0073.wav data/dictation-bench/utt/fleurs-0104.wav data/dictation-bench/utt/fleurs-0000.wav (sherpa-onnx 1.13.8, 4 threads, hotwords file containing the lines Schengen and Shenzhen, score 1.5). Output:

    greedy_search hotwords=false fleurs-0073.wav: tokens=63 ys_log_probs=63 min_token_prob=0.564 text="Similarly, by having a Shigen visa, you do not need to apply for visas to each of the Schingen member countries separately, hence saving time, money, and paperwork."
    greedy_search hotwords=false fleurs-0104.wav: tokens=66 ys_log_probs=66 min_token_prob=0.634 text="Similarly, by having a Shenzhen visa, you do not need to apply for visas to each of the Shenzhen member countries separately, hence saving time, money, and paperwork."
    greedy_search hotwords=false fleurs-0000.wav: tokens=40 ys_log_probs=40 min_token_prob=0.538 text="However, due to the slow communication channels, styles in the West could lag behind by 25 to 30 years"
    /workspace/sherpa-onnx/csrc/utils.cc:EncodeBase:65 Cannot find ID for token Schengen at line: Schengen. (Hint: Check the tokens.txt see if Schengen in it)
    /workspace/sherpa-onnx/csrc/utils.cc:EncodeBase:65 Cannot find ID for token Shenzhen at line: Shenzhen. (Hint: Check the tokens.txt see if Shenzhen in it)
    /workspace/sherpa-onnx/csrc/offline-recognizer-transducer-nemo-impl.h:InitHotwords:291 Some hotwords failed to encode and were skipped. See above for details.
    modified_beam_search hotwords=true fleurs-0073.wav: tokens=63 ys_log_probs=63 min_token_prob=0.564 text="Similarly, by having a Shigen visa, you do not need to apply for visas to each of the Schingen member countries separately, hence saving time, money, and paperwork."
    modified_beam_search hotwords=true fleurs-0104.wav: tokens=66 ys_log_probs=66 min_token_prob=0.634 text="Similarly, by having a Shenzhen visa, you do not need to apply for visas to each of the Shenzhen member countries separately, hence saving time, money, and paperwork."
    modified_beam_search hotwords=true fleurs-0000.wav: tokens=41 ys_log_probs=41 min_token_prob=0.297 text="However, due to the slow communication channels, styles in the West could lag behind by 25 to 30 years."

## Pre-tokenized hotword, score sweep

The hotwords file holds one line with Schengen split into the model's BPE pieces by greedy longest match over tokens.txt: ▁S ch eng en. Command: PROBE_SCORE=<s> PROBE_HOTWORDS=runs/20261102-dictation-wer/_local/probe/hotwords-schengen.txt go run ./runs/20261102-dictation-wer/_local/probe <the same three files>. Output for modified_beam_search, text cut to 140 characters:

    score 1.5: modified_beam_search hotwords=true fleurs-0073.wav: tokens=63 ys_log_probs=63 text="Similarly, by having a Shigen visa, you do not need to apply for visas to each of the Xingen member countries separately, hence saving time, money, and paperwork
    score 1.5: modified_beam_search hotwords=true fleurs-0104.wav: tokens=66 ys_log_probs=66 text="Similarly, by having a Shenzhen visa, you do not need to apply for visas to each of the Shenzhen member countries separately, hence saving time, money, and paper
    score 1.5: modified_beam_search hotwords=true fleurs-0000.wav: tokens=41 ys_log_probs=41 text="However, due to the slow communication channels, styles in the West could lag behind by 25 to 30 years."
    score 3: modified_beam_search hotwords=true fleurs-0073.wav: tokens=64 ys_log_probs=64 text="Similarly, by having a Shigen visa, you do not need to apply for visas to each of the Schengen member countries separately, hence saving time, money, and paperwork
    score 3: modified_beam_search hotwords=true fleurs-0104.wav: tokens=66 ys_log_probs=66 text="Similarly, by having a Shenzhen visa, you do not need to apply for visas to each of the Shenzhen member countries separately, hence saving time, money, and paperwo
    score 3: modified_beam_search hotwords=true fleurs-0000.wav: tokens=41 ys_log_probs=41 text="However, due to the slow communication channels, styles in the West could lag behind by 25 to 30 years."
    score 5: modified_beam_search hotwords=true fleurs-0073.wav: tokens=1084 ys_log_probs=1084 text="Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen Scheng
    score 5: modified_beam_search hotwords=true fleurs-0104.wav: tokens=620 ys_log_probs=620 text="Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen
    score 5: modified_beam_search hotwords=true fleurs-0000.wav: tokens=511 ys_log_probs=511 text="Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen
    score 8: modified_beam_search hotwords=true fleurs-0073.wav: tokens=1725 ys_log_probs=1725 text="Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen Scheng
    score 8: modified_beam_search hotwords=true fleurs-0104.wav: tokens=1736 ys_log_probs=1736 text="Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen Scheng
    score 8: modified_beam_search hotwords=true fleurs-0000.wav: tokens=1197 ys_log_probs=1197 text="Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen Schengen Scheng

## References and observations

FLEURS reference of fleurs-0073.wav: Similarly, by having a Schengen visa, you do not need to apply for visas to each of the Schengen member countries separately, hence saving time, money and paperwork.

FLEURS reference of fleurs-0104.wav: Similarly, by having a Schengen visa, you do not need to apply for visas to each of the Schengen member countries separately, hence saving time, money and paperwork.

FLEURS reference of fleurs-0000.wav: However, due to the slow communication channels, styles in the west could lag behind by 25 to 30 year.

Observations from the outputs above:

- Greedy decoding returned one log-probability per token for every file (tokens=63/66/40, ys_log_probs=63/66/40).
- Hotwords written as plain words (Schengen, Shenzhen) failed to encode for the installed model and were skipped; the same word written as BPE pieces encoded without error.
- Greedy decoding wrote Schengen as Shigen and Schingen in fleurs-0073.wav and as Shenzhen twice in fleurs-0104.wav.
- At hotword score 3, modified beam search corrected the second Schengen in fleurs-0073.wav but not the first, and left both Shenzhen errors in fleurs-0104.wav.
- At hotword score 5 and 8, modified beam search emitted hundreds of repeated Schengen tokens on all three files, including fleurs-0000.wav, whose reference does not contain Schengen (511 and 1197 tokens against 41).

## Model type of the installed Parakeet Unified export

Command: onnx.load on joiner.int8.onnx and encoder.int8.onnx (metadata and graph outputs). Output:

    joiner output outputs ['Addoutputs_dim_0', 'Addoutputs_dim_1', 'Addoutputs_dim_2', 1025]
    encoder metadata model_type = EncDecRNNTBPEModel ; vocab_size = 1024 ; feat_dim = 128 ; subsampling_factor = 8

- The installed Parakeet Unified export is an RNN-T model (encoder metadata model_type EncDecRNNTBPEModel) whose joiner outputs 1025 classes, the 1024-token vocabulary plus blank, with no duration outputs, so it is not a TDT model.
