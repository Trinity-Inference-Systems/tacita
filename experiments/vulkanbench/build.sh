#!/usr/bin/env bash
# Build data/vulkan/bin/{vulkanbench,evaldaemon-vk} with -tags vulkan
# against the Vulkan libtranscribe that experiments/gpubench/build.sh builds
# under data/gpu (transcribe.cpp v0.4.1, as scripts/install --vulkan does).
#
#   experiments/vulkanbench/build.sh   # from the repository root
set -euo pipefail
TC=$(realpath -m data/gpu/transcribe.cpp)
L=$TC/build-hex-vulkan/src
[[ -e $L/libtranscribe.so ]] || { echo "run experiments/gpubench/build.sh first" >&2; exit 1; }
mkdir -p data/vulkan/bin
export CGO_CFLAGS="-g -O2 -I$TC/include" CGO_LDFLAGS="-g -O2 -L$L -Wl,-rpath,$L"
go build -tags vulkan -o data/vulkan/bin/vulkanbench ./experiments/vulkanbench
go build -tags vulkan -o data/vulkan/bin/evaldaemon-vk ./experiments/evaldaemon
