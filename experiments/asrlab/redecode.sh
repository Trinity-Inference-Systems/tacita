#!/usr/bin/env bash
# Re-decode sweep of experiments/results/speed: transcript.Stream options
# (Context,MaxWindow,MinGap,PauseCut,StableTail; 0 = production default
# 4,15,0.6,1,1; a negative Context or PauseCut turns it off) on the 24
# dictations, finalists also on their whispered copies, each decode
# awaited (SPEED=0, deterministic). asrlab reports WER, decoded/audio and
# Finish latency; wer_normalized.py pairs each setting against the
# default. Also checks that ONNX Runtime settings leave the stream's text
# unchanged. Accuracy only: each run takes one data/bench-run slot.
# Finished runs are skipped, so the script can be restarted.
#
#   go build -o /tmp/asrlab ./experiments/asrlab && experiments/asrlab/redecode.sh
set -euo pipefail
A=${ASRLAB:-/tmp/asrlab}
R=experiments/results/speed
mkdir -p "$R"
declare -A SET=([dict]=data/dictation-bench/dict/manifest.json [whisper]=data/vad-bench/whisper/manifest.json)

run() { # name manifest opts [asrlab flags...]
    local name=$1 manifest=$2 opts=$3
    shift 3
    [[ -e $R/$name.txt ]] && return
    echo "$name"
    {
        echo "# $(date -Is) load $(cut -d' ' -f1-3 /proc/loadavg)"
        echo "# NORM=prod SPEED=0 asrlab -mode stream $* $manifest $opts"
        NORM=prod SPEED=0 data/bench-run "$A" -mode stream -hyp "$R/$name.jsonl" "$@" "$manifest" "$opts"
        echo "# done, load $(cut -d' ' -f1-3 /proc/loadavg)"
    } >"$R/$name.tmp" 2>&1
    gzip -f "$R/$name.jsonl"
    mv "$R/$name.tmp" "$R/$name.txt"
}

OPTS=(
    0,0,0,0,0
    # one option at a time
    3,0,0,0,0 2,0,0,0,0 -1,0,0,0,0
    0,10,0,0,0 0,8,0,0,0
    0,0,0.4,0,0
    0,0,0,0.7,0 0,0,0,0.8,0
    0,0,0,0,0.5 0,0,0,0,0.7
)
for o in "${OPTS[@]}"; do
    run "redecode-dict-${o//,/_}" "${SET[dict]}" "$o"
done
# The whispered copies: the default and the dictation sweep's finalists.
WOPTS=(0,0,0,0,0)
for o in "${WOPTS[@]}"; do
    run "redecode-whisper-${o//,/_}" "${SET[whisper]}" "$o"
done

# ONNX Runtime settings must not change the text: the default stream with
# each setting changed. decoder.sh's blank0-dict-stream is the same run as
# the default here, so it controls for run-to-run variation.
declare -A SAME=([spin0]="-spin=false" [mem0]="-mempattern=false" [t8]="-threads 8"
    [spin0-mem0]="-spin=false -mempattern=false")
for s in spin0 mem0 t8 spin0-mem0; do
    # shellcheck disable=SC2086
    run "same-dict-$s" "${SET[dict]}" 0,0,0,0,0 ${SAME[$s]}
done

{
    for f in experiments/results/decoder/blank0-dict-stream "$R"/same-dict-{spin0,mem0,t8,spin0-mem0}; do
        n=$(diff <(zcat "$R/redecode-dict-0_0_0_0_0.jsonl.gz" | jq -r .hyp) \
            <(zcat "$f.jsonl.gz" | jq -r .hyp) | grep -c '^>' || true)
        echo "$(basename "$f"): $n of 24 dictations differ from redecode-dict-0_0_0_0_0"
    done
} >"$R/same.txt"
{
    for o in "${OPTS[@]:1}"; do
        uv run --script experiments/eval/wer_normalized.py \
            "$R/redecode-dict-0_0_0_0_0.jsonl.gz" "$R/redecode-dict-${o//,/_}.jsonl.gz"
    done
    for o in "${WOPTS[@]:1}"; do
        uv run --script experiments/eval/wer_normalized.py \
            "$R/redecode-whisper-0_0_0_0_0.jsonl.gz" "$R/redecode-whisper-${o//,/_}.jsonl.gz"
    done
} >"$R/redecode-scores.tmp"
mv "$R/redecode-scores.tmp" "$R/redecode-scores.txt"
