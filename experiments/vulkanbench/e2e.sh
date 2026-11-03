#!/usr/bin/env bash
# The 24 dictations through the real daemon (experiments/evaldaemon, built
# with -tags vulkan by experiments/vulkanbench/build.sh) with the final
# recognizer on sherpa-onnx and on Vulkan (asr.engine = "vulkan" through
# EVAL_GGUF): unpaced for accuracy, in real time for Stop-to-paste latency.
# A truncated GGUF file checks the fallback to sherpa-onnx. Each run takes
# the machine to itself through data/bench-run -x when that local gate
# exists; finished runs are skipped. Daemon logs go to data/vulkan/.
#
#   experiments/vulkanbench/e2e.sh   # from the repository root
set -euo pipefail
R=experiments/results/vulkan
B=data/vulkan/bin/evaldaemon-vk
GGUF=$(realpath data/gpu/models/unified-en/parakeet-unified-en-0.6b-Q8_0.gguf)
BROKEN=$(realpath -m data/vulkan/broken.gguf)
gate=()
[[ -x data/bench-run ]] && gate=(data/bench-run -x)
mkdir -p "$R"
[[ -e $BROKEN ]] || head -c 1048576 "$GGUF" >"$BROKEN"

run() { # name speed gguf ("" = sherpa) evaldaemon-flags...
    local name=$1 speed=$2 gguf=$3
    shift 3
    [[ -e $R/$name.txt ]] && return
    echo "$name"
    "${gate[@]}" env EVAL_GGUF="$gguf" "$B" -speed "$speed" -out "$R/$name.jsonl" \
        -log "data/vulkan/$name.log" "$@" >"$R/$name.tmp" 2>&1
    gzip -f "$R/$name.jsonl"
    mv "$R/$name.tmp" "$R/$name.txt"
}

run e2e-dict-sherpa-speed0 0 ""
run e2e-dict-vk-speed0 0 "$GGUF"
run e2e-dict-fallback-speed0 0 "$BROKEN" -n 3
run e2e-dict-sherpa-speed1 1 ""
run e2e-dict-vk-speed1 1 "$GGUF"
