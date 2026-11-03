#!/usr/bin/env bash
# Memory of the Vulkan recognizer over long runs under each session policy
# (experiments/results/vulkan/README.md). Needs data/vulkan/bin/vulkanbench,
# built by experiments/vulkanbench/build.sh, and the FLEURS manifest. Each
# run takes the machine to itself through data/bench-run -x when that local
# gate exists; finished runs are skipped.
#
#   experiments/vulkanbench/run.sh   # from the repository root
set -euo pipefail
R=experiments/results/vulkan
FLEURS=data/dictation-bench/utt/manifest.json
gate=()
[[ -x data/bench-run ]] && gate=(data/bench-run -x)
mkdir -p "$R"

# Transcripts are kept for the first run only: every policy's first pass
# gave the same 647 transcripts (README).
run() { # name vulkanbench-flags...
    local name=$1
    shift
    [[ -e $R/$name.txt ]] && return
    echo "$name"
    "${gate[@]}" data/vulkan/bin/vulkanbench -passes 4 "$@" "$FLEURS" >"$R/$name.tmp" 2>&1
    mv "$R/$name.tmp" "$R/$name.txt"
}

run mem-fleurs-keep -hyp "$R/mem-fleurs-keep.jsonl"
[[ -e $R/mem-fleurs-keep.jsonl ]] && gzip -f "$R/mem-fleurs-keep.jsonl"
run mem-fleurs-rotate -rotate 1
run mem-fleurs-trim -trim
run mem-fleurs-rotate-trim -rotate 1 -trim
# Dictation-like use: idle 1.5 s every 50 decodes; the trimmed runs trim
# after 1 s without a decode (the daemon's policy). Two interleaved pairs.
for r in a b; do
    run "mem-fleurs-pause-keep-$r" -passes 2 -pause 1.5s
    run "mem-fleurs-pause-idletrim-$r" -passes 2 -pause 1.5s -trim-idle 1s
done
