#!/usr/bin/env bash
# Build transcribe.cpp v0.4.1 under data/gpu the way Hex's Linux release
# does (scripts/build-linux.sh there: GGML_NATIVE=OFF, so x86-64-v3 CPU
# kernels, and no system BLAS), once with Vulkan and once CPU-only, both as
# shared libraries; fetch the GGUF models Hex pins; and build gpubench
# against each library plus a sherpa-only gpubench. Needs cmake, gcc, the
# Vulkan loader headers and glslc.
#
#   experiments/gpubench/build.sh   # from the repository root
set -euo pipefail
G=$(realpath -m data/gpu) # data/ may be a symlink into another checkout
TC=$G/transcribe.cpp
mkdir -p "$G/bin" "$G/models"

if [[ ! -d $TC ]]; then
    git clone --depth 1 --branch v0.4.1 https://github.com/handy-computer/transcribe.cpp "$TC"
fi
[[ $(git -C "$TC" rev-parse HEAD) == 4d7c1ccefd39e5a9ea36cca5f8fefc6dcc14b99b ]]

for v in vulkan cpu; do
    vk=OFF
    [[ $v == vulkan ]] && vk=ON
    cmake -S "$TC" -B "$TC/build-hex-$v" -DCMAKE_BUILD_TYPE=Release -DTRANSCRIBE_VULKAN=$vk \
        -DTRANSCRIBE_BUILD_SHARED=ON -DTRANSCRIBE_BUILD_TESTS=OFF -DTRANSCRIBE_BUILD_EXAMPLES=OFF \
        -DGGML_NATIVE=OFF -DTRANSCRIBE_USE_SYSTEM_BLAS=OFF
    cmake --build "$TC/build-hex-$v" -j8
    CGO_CFLAGS="-I$TC/include" CGO_LDFLAGS="-L$TC/build-hex-$v/src -Wl,-rpath,$TC/build-hex-$v/src" \
        go build -tags tcpp -o "$G/bin/gpubench-$v" ./experiments/gpubench
done
# The sherpa baselines run without transcribe.cpp in the process.
go build -o "$G/bin/gpubench-sherpa" ./experiments/gpubench

# The Q8_0 files and revisions Hex pins (src/transcription/models.rs).
fetch() { # repo revision file dir sha256
    if [[ ! -e $G/models/$4/$3 ]]; then
        uvx --from huggingface_hub hf download "handy-computer/$1" "$3" README.md --revision "$2" --local-dir "$G/models/$4"
    fi
    echo "$5  $G/models/$4/$3" | sha256sum -c -
}
fetch parakeet-unified-en-0.6b-gguf 7e948f21b7bdbac698d3318db9d350f1096f3b6c parakeet-unified-en-0.6b-Q8_0.gguf unified-en \
    4b50b6dd862bf6e346929aaf4f5eaacec003bfa3f56462d6c874b41ef2f38795
fetch parakeet-tdt-0.6b-v2-gguf 07cee0616125a08ef619729bb47f40ef747e4bc4 parakeet-tdt-0.6b-v2-Q8_0.gguf tdt-v2 \
    f0d0e99cebb6d3b83f1f7069b82b5d3c2e39a54545b0da039cb4bafd9c4e5caa
fetch parakeet-tdt-0.6b-v3-gguf 85ac09ea12fc4b1112fa76810059364bc6adc9de parakeet-tdt-0.6b-v3-Q8_0.gguf tdt-v3 \
    5859f77944efcd8eafa23a6350731960b2b55b2203df51f319665c807d802cc7

# Control: sherpa-onnx's unquantized (fp32) export of TDT v2, linked under
# the int8 file names dictatr's loader expects.
F=$G/models/sherpa-v2-fp32
if [[ ! -e $F/encoder.weights ]]; then
    uvx --from huggingface_hub hf download csukuangfj/sherpa-onnx-nemo-parakeet-tdt-0.6b-v2 \
        encoder.onnx encoder.weights decoder.onnx joiner.onnx tokens.txt \
        --revision 86891485dd8ad7cb28cb1aade45c3e23d0197c30 --local-dir "$F"
fi
for p in encoder decoder joiner; do ln -sf $p.onnx "$F/$p.int8.onnx"; done
