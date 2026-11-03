#!/usr/bin/env bash
# Timing runs of experiments/results/speed: ONNX Runtime thread-pool
# spinning on/off x 4/8 threads, and the memory pattern on/off, for the
# final recognizer (whole FLEURS sentences; the production stream at real
# time on the 24 dictations with the live preview recognizer fed alongside,
# as in the daemon) and the live preview recognizer alone (100 ms blocks at
# real time). Each run has the machine to itself (data/bench-run -x), waits for a
# quiet machine (1-minute load below MAXLOAD, default 3) and records the
# load before, during (every 10 s) and after. Finished runs are skipped.
#
#   go build -o /tmp/gpubench ./experiments/gpubench && experiments/gpubench/speed.sh
set -euo pipefail
G=${GPUBENCH:-/tmp/gpubench}
S=$HOME/.local/share/dictatr/models
R=experiments/results/speed
FLEURS=data/dictation-bench/utt/manifest.json
DICT=data/dictation-bench/dict/manifest.json
FINAL=$S/sherpa-onnx-nemo-parakeet-unified-en-0.6b-int8-non-streaming
LIVE=$S/sherpa-onnx-x-asr-480ms-streaming-zipformer-transducer-zh-en-int8-2026-06-05
mkdir -p "$R"

load() { cut -d' ' -f1-3 /proc/loadavg; }

measure() { # name gpubench-flags...
    local name=$1
    shift
    while awk -v m="${MAXLOAD:-3}" '{ exit !($1 > m) }' /proc/loadavg; do sleep 30; done
    (while sleep 10; do cut -d' ' -f1 /proc/loadavg; done) >"$R/$name.load" &
    local sampler=$!
    {
        echo "# $(date -Is) load $(load)"
        echo "# gpubench $*"
        "$G" "$@"
        echo "# done, load $(load)"
    } >"$R/$name.tmp" 2>&1
    kill $sampler
    awk '{ s += $1; if ($1 > m) m = $1 } END { if (NR) printf "# 1-minute load during the run: mean %.1f, max %.1f\n", s / NR, m }' \
        "$R/$name.load" >>"$R/$name.tmp"
    rm "$R/$name.load"
}

run() { # name gpubench-flags...
    local name=$1
    [[ -e $R/$name.txt ]] && return
    echo "$name"
    export -f measure load
    export G R
    data/bench-run -x bash -c 'measure "$@"' _ "$@"
    [[ -e $R/$name.jsonl ]] && gzip -f "$R/$name.jsonl"
    mv "$R/$name.tmp" "$R/$name.txt"
}

# setting name -> gpubench flags
declare -A SET=(
    [t4-spin1]="-threads 4"
    [t4-spin0]="-threads 4 -spin=false"
    [t8-spin1]="-threads 8"
    [t8-spin0]="-threads 8 -spin=false"
    [t4-spin1-mem0]="-threads 4 -mempattern=false"
    [t4-spin0-mem0]="-threads 4 -spin=false -mempattern=false"
)
for s in t4-spin1 t4-spin0 t8-spin1 t8-spin0 t4-spin1-mem0 t4-spin0-mem0; do
    # shellcheck disable=SC2086
    run "oracle-fleurs-$s" ${SET[$s]} -model "$FINAL" -norm -mode oracle -repeat 1 \
        -hyp "$R/oracle-fleurs-$s.jsonl" "$FLEURS"
done
for s in t4-spin1 t4-spin0; do
    # shellcheck disable=SC2086
    run "live-dict-$s" ${SET[$s]} -model "$LIVE" -mode live -speed 1 -repeat 1 -count 6 "$DICT"
done
for s in t4-spin1 t4-spin0 t8-spin1 t8-spin0 t4-spin0-mem0; do
    # shellcheck disable=SC2086
    run "stream1-dict-$s" ${SET[$s]} -model "$FINAL" -live "$LIVE" -norm -mode stream -speed 1 -repeat 1 \
        -hyp "$R/stream1-dict-$s.jsonl" "$DICT"
done
# Without the preview, as experiments/results/gpu measured the stream.
run stream1-dict-nolive-t4-spin1 -threads 4 -model "$FINAL" -norm -mode stream -speed 1 -repeat 1 \
    -hyp "$R/stream1-dict-nolive-t4-spin1.jsonl" "$DICT"

# Same transcripts as the default (4 threads, spinning, memory pattern)?
# Whole-clip decodes are deterministic; at real time the stream's windows
# follow decode timing, so its differences need not come from the setting
# (redecode.sh's SPEED=0 runs check the stream deterministically).
{
    for set in stream1-dict oracle-fleurs; do
        for f in "$R/$set"-*.jsonl.gz; do
            [[ $f == "$R/$set-t4-spin1.jsonl.gz" ]] && continue
            n=$(diff <(zcat "$R/$set-t4-spin1.jsonl.gz" | jq -r .hyp) <(zcat "$f" | jq -r .hyp) | grep -c '^>' || true)
            echo "$(basename "$f" .jsonl.gz): $n items differ from $set-t4-spin1"
        done
    done
} >"$R/identical.txt"
