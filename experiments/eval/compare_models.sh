#!/usr/bin/env bash
# Decode the same test sets with Parakeet Unified and Parakeet TDT v2 (the
# int8 sherpa-onnx exports dictatr installs) and keep every hypothesis for
# eval/wer_normalized.py. Each pair runs side by side, four threads each.
# Qwen3-ASR 1.7B, when downloaded to data/english-bench/models, is decoded
# on the subsets only: it is about ten times slower.
#
#   go build -o /tmp/asrlab ./experiments/asrlab
#   experiments/eval/compare_models.sh /tmp/asrlab
set -euo pipefail
LAB=${1:?usage: compare_models.sh ASRLAB_BINARY}
M="$HOME/.local/share/dictatr/models"
declare -A MODEL=(
    [unified]="$M/sherpa-onnx-nemo-parakeet-unified-en-0.6b-int8-non-streaming"
    [v2]="$M/sherpa-onnx-nemo-parakeet-tdt-0.6b-v2-int8"
)
QWEN=data/english-bench/models/sherpa-onnx-qwen3-asr-1.7B-int8
R=data/english-bench/compare
python3 experiments/eval/compare_sets.py

pair() { # name mode manifest [stream options]
    local name=$1 mode=$2 manifest=$3 opts=${4:-}
    for m in unified v2; do
        SPEED=0 "$LAB" -mode "$mode" -count 0 -model "${MODEL[$m]}" -hyp "$R/$name-$m.jsonl" \
            "$manifest" $opts >"$R/$name-$m.txt" 2>&1 &
    done
    wait
}

pair fleurs oracle data/dictation-bench/utt/manifest.json
pair ami-ihm oracle data/english-bench/open-asr/ami-wav/manifest.json
pair gigaspeech oracle data/english-bench/open-asr/gigaspeech_cleaned-wav/manifest.json
pair dictation stream data/dictation-bench/dict/manifest.json 4,15,0.6,1,1
pair meetings-sdm stream "$R/meetings-sdm.json" 4,15,0.6,1,1

if [[ -d $QWEN ]]; then
    for set in fleurs-sub ami-sub; do
        "$LAB" -mode oracle -count 0 -model "$QWEN" -hyp "$R/$set-qwen17.jsonl" "$R/$set.json" >"$R/$set-qwen17.txt" 2>&1
    done
fi
