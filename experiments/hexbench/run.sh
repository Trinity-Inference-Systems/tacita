#!/usr/bin/env bash
# Tacita against Hex end to end on the first 8 dictations (6.1 min of audio)
# in real time, about 22 minutes for the three runs (see
# run.py and the "Tacita against Hex" section of experiments/README.md).
# Each run takes the machine to itself through data/bench-run -x; finished
# runs are skipped.
#
#   experiments/gpubench/build.sh && experiments/vulkanbench/build.sh
#   experiments/hexbench/run.sh   # from the repository root
set -euo pipefail
R=experiments/results/hexbench
H=data/hexbench
GGUF=data/gpu/models/unified-en/parakeet-unified-en-0.6b-Q8_0.gguf
mkdir -p "$H/bin" "$H/models"

# Hex 3.5.2, the release Linux binary, and the models it pins.
if [[ ! -x $H/bin/hex-3.5.2-linux-x64 ]]; then
    curl -sSL -o "$H/bin/hex-3.5.2-linux-x64" \
        https://github.com/anomalyco/hex/releases/download/v3.5.2/hex-3.5.2-linux-x64
    chmod +x "$H/bin/hex-3.5.2-linux-x64"
fi
[[ -e $H/models/silero-vad-v6.2-F32.gguf ]] ||
    uvx --from huggingface_hub hf download handy-computer/silero-vad-v6.2-gguf silero-vad-v6.2-F32.gguf \
        --revision a9b2d61c20ae4ddf3644edb34969e8185a485448 --local-dir "$H/models"
[[ -e $H/models/parakeet-unified-en-0.6b-Q8_0.gguf ]] || ln "$GGUF" "$H/models/"
sha256sum -c <<EOF
4e066beb87f2bcd91252243749662ec9c9e92d7826147289bd2efc2f3836731a  $H/bin/hex-3.5.2-linux-x64
4b50b6dd862bf6e346929aaf4f5eaacec003bfa3f56462d6c874b41ef2f38795  $H/models/parakeet-unified-en-0.6b-Q8_0.gguf
0d871a800c420fdd5d1b17a3aea4296d1c39608f0ff4a9295eb76457eb1c88e6  $H/models/silero-vad-v6.2-F32.gguf
EOF

run() { # name run.py-args...
    local name=$1
    shift
    [[ -e $R/$name.txt ]] && return
    echo "== $name"
    data/bench-run -x python3 experiments/hexbench/run.py "$@" "$name"
}

run hex-vulkan hex -n 8
run tacita-sherpa tacita -n 8
run tacita-vulkan tacita -n 8 --gguf "$GGUF"

# Whisper-normalized WER, Hex (A) against Tacita (B).
uv run --script experiments/eval/wer_normalized.py \
    "$R/hex-vulkan.jsonl.gz" "$R/tacita-sherpa.jsonl.gz" \
    "$R/hex-vulkan.jsonl.gz" "$R/tacita-vulkan.jsonl.gz" \
    "$R/tacita-sherpa.jsonl.gz" "$R/tacita-vulkan.jsonl.gz" >"$R/scores.txt"
