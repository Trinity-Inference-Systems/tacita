#!/usr/bin/env bash
# Run every measurement in the GPU section of experiments/README.md and
# score it. Timing runs wait for a quiet machine (1-minute load average
# below MAXLOAD, default 3); every run records the load before, during
# (sampled every 10 s, gpubench's own threads included) and after.
# Finished runs are skipped, so the script can be restarted.
#
#   experiments/gpubench/build.sh && experiments/gpubench/run.sh
set -euo pipefail
B=data/gpu/bin
G=data/gpu/models
S=$HOME/.local/share/dictatr/models
R=experiments/results/gpu
FLEURS=data/dictation-bench/utt/manifest.json
DICT=data/dictation-bench/dict/manifest.json
mkdir -p "$R"

declare -A ENGINE=(
    [sherpa-unified]="$B/gpubench-sherpa -engine sherpa -model $S/sherpa-onnx-nemo-parakeet-unified-en-0.6b-int8-non-streaming"
    [sherpa-v2]="$B/gpubench-sherpa -engine sherpa -model $S/sherpa-onnx-nemo-parakeet-tdt-0.6b-v2-int8"
    [vk-unified]="$B/gpubench-vulkan -engine tcpp -backend vulkan -model $G/unified-en/parakeet-unified-en-0.6b-Q8_0.gguf"
    [vk-v2]="$B/gpubench-vulkan -engine tcpp -backend vulkan -model $G/tdt-v2/parakeet-tdt-0.6b-v2-Q8_0.gguf"
    [vk-v3]="$B/gpubench-vulkan -engine tcpp -backend vulkan -model $G/tdt-v3/parakeet-tdt-0.6b-v3-Q8_0.gguf"
    [cpu-unified]="$B/gpubench-cpu -engine tcpp -backend cpu -model $G/unified-en/parakeet-unified-en-0.6b-Q8_0.gguf"
    [cpu-v2]="$B/gpubench-cpu -engine tcpp -backend cpu -model $G/tdt-v2/parakeet-tdt-0.6b-v2-Q8_0.gguf"
    [sherpa-v2fp32]="$B/gpubench-sherpa -engine sherpa -model $G/sherpa-v2-fp32"
    [vk-unified-rotate]="$B/gpubench-vulkan -engine tcpp -backend vulkan -rotate -model $G/unified-en/parakeet-unified-en-0.6b-Q8_0.gguf"
    [vk-unified-cold]="env MESA_SHADER_CACHE_DISABLE=true $B/gpubench-vulkan -engine tcpp -backend vulkan -model $G/unified-en/parakeet-unified-en-0.6b-Q8_0.gguf"
)

load() { cut -d' ' -f1-3 /proc/loadavg; }

run() { # name engine gpubench-flags...
    local name=$1 engine=$2
    shift 2
    [[ -e $R/$name.txt ]] && return
    while awk -v m="${MAXLOAD:-3}" '{ exit !($1 > m) }' /proc/loadavg; do sleep 30; done
    echo "$name"
    (while sleep 10; do cut -d' ' -f1 /proc/loadavg; done) >"$R/$name.load" &
    local sampler=$!
    {
        echo "# $(date -Is) load $(load)"
        echo "# gpubench ${ENGINE[$engine]} $*"
        ${ENGINE[$engine]} -hyp "$R/$name.jsonl" "$@"
        echo "# done, load $(load)"
    } >"$R/$name.tmp" 2>&1
    kill $sampler
    awk '{ s += $1; if ($1 > m) m = $1 } END { if (NR) printf "# 1-minute load during the run: mean %.1f, max %.1f\n", s / NR, m }' \
        "$R/$name.load" >>"$R/$name.tmp"
    rm "$R/$name.load"
    gzip -f "$R/$name.jsonl"
    mv "$R/$name.tmp" "$R/$name.txt"
}

# FLEURS utterances, once each: accuracy, and latency for short dictations.
for e in sherpa-unified sherpa-v2 vk-unified vk-v2 vk-v3 cpu-unified cpu-v2; do
    run "oracle-fleurs-$e" "$e" -mode oracle -repeat 1 "$FLEURS"
done
# Whole-clip decodes of the dictations, three times each.
for e in sherpa-unified sherpa-v2 vk-unified vk-v2 vk-v3 cpu-unified cpu-v2; do
    run "oracle-dict-$e" "$e" -mode oracle -repeat 3 "$DICT"
done
# Dictatr's incremental transcript.Stream, each decode awaited (speed 0).
for e in sherpa-unified sherpa-v2 vk-unified vk-v2 cpu-unified; do
    run "stream0-dict-$e" "$e" -mode stream -speed 0 -repeat 3 "$DICT"
done
# transcribe.cpp's own buffered stream for Unified English, Hex's
# 5.6 s / 1.04 s / 1.04 s, fed as fast as it decodes.
run native0-dict-vk-unified vk-unified -mode native -speed 0 -repeat 3 "$DICT"
run native0-dict-cpu-unified cpu-unified -mode native -speed 0 -repeat 1 "$DICT"
# Real time, once each.
run stream1-dict-sherpa-unified sherpa-unified -mode stream -speed 1 -repeat 1 "$DICT"
run stream1-dict-vk-unified vk-unified -mode stream -speed 1 -repeat 1 "$DICT"
run stream1-dict-cpu-unified cpu-unified -mode stream -speed 1 -repeat 1 "$DICT"
run native1-dict-vk-unified vk-unified -mode native -speed 1 -repeat 1 "$DICT"
run native1-dict-cpu-unified cpu-unified -mode native -speed 1 -repeat 1 "$DICT"

# Controls: sherpa-onnx's fp32 TDT v2 (is the accuracy gap int8
# quantization?), Hex's session rotation (memory), and Mesa's shader cache
# off (the first run after a driver update or a fresh install).
run oracle-fleurs-sherpa-v2fp32 sherpa-v2fp32 -mode oracle -repeat 1 "$FLEURS"
run oracle-dict-sherpa-v2fp32 sherpa-v2fp32 -mode oracle -repeat 3 "$DICT"
run oracle-fleurs-vk-unified-rotate vk-unified-rotate -mode oracle -repeat 1 "$FLEURS"
run oracle-dict-vk-unified-rotate vk-unified-rotate -mode oracle -repeat 3 "$DICT"
run oracle-dict-vk-unified-cold vk-unified-cold -mode oracle -repeat 1 -count 3 "$DICT"

# Accuracy with the daemon's decode-window level normalization
# (audio.Normalized, -norm) on both engines; timings not needed.
for e in sherpa-unified vk-unified; do
    MAXLOAD=1000 run "oracle-fleurs-$e-norm" "$e" -norm -mode oracle -repeat 1 "$FLEURS"
    MAXLOAD=1000 run "oracle-dict-$e-norm" "$e" -norm -mode oracle -repeat 1 "$DICT"
    MAXLOAD=1000 run "stream0-dict-$e-norm" "$e" -norm -mode stream -speed 0 -repeat 1 "$DICT"
done

# Whisper-normalized WER, transcribe.cpp (A) against sherpa-onnx (B).
pairs=()
for set in oracle-fleurs oracle-dict; do
    pairs+=("$R/$set-vk-unified.jsonl.gz" "$R/$set-sherpa-unified.jsonl.gz"
        "$R/$set-cpu-unified.jsonl.gz" "$R/$set-sherpa-unified.jsonl.gz"
        "$R/$set-vk-v2.jsonl.gz" "$R/$set-sherpa-v2.jsonl.gz"
        "$R/$set-cpu-v2.jsonl.gz" "$R/$set-sherpa-v2.jsonl.gz"
        "$R/$set-vk-v3.jsonl.gz" "$R/$set-sherpa-v2.jsonl.gz"
        "$R/$set-sherpa-v2fp32.jsonl.gz" "$R/$set-sherpa-v2.jsonl.gz"
        "$R/$set-vk-v2.jsonl.gz" "$R/$set-sherpa-v2fp32.jsonl.gz")
done
pairs+=("$R/stream0-dict-vk-unified.jsonl.gz" "$R/stream0-dict-sherpa-unified.jsonl.gz"
    "$R/stream0-dict-vk-v2.jsonl.gz" "$R/stream0-dict-sherpa-v2.jsonl.gz"
    "$R/native0-dict-vk-unified.jsonl.gz" "$R/stream0-dict-sherpa-unified.jsonl.gz"
    "$R/native0-dict-cpu-unified.jsonl.gz" "$R/native0-dict-vk-unified.jsonl.gz"
    "$R/stream1-dict-vk-unified.jsonl.gz" "$R/stream1-dict-sherpa-unified.jsonl.gz"
    "$R/stream0-dict-cpu-unified.jsonl.gz" "$R/stream0-dict-sherpa-unified.jsonl.gz"
    "$R/native1-dict-vk-unified.jsonl.gz" "$R/stream1-dict-sherpa-unified.jsonl.gz"
    "$R/native0-dict-vk-unified.jsonl.gz" "$R/stream0-dict-vk-unified.jsonl.gz")
for set in oracle-fleurs oracle-dict stream0-dict; do
    pairs+=("$R/$set-vk-unified-norm.jsonl.gz" "$R/$set-sherpa-unified-norm.jsonl.gz"
        "$R/$set-sherpa-unified-norm.jsonl.gz" "$R/$set-sherpa-unified.jsonl.gz"
        "$R/$set-vk-unified-norm.jsonl.gz" "$R/$set-vk-unified.jsonl.gz")
done
pairs+=("$R/native0-dict-vk-unified.jsonl.gz" "$R/stream0-dict-vk-unified-norm.jsonl.gz")
uv run --script experiments/eval/wer_normalized.py "${pairs[@]}" >"$R/scores.txt"
