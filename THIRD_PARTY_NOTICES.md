# Third-party rights and distribution notes

The source checkout contains **no model weights**. `tacita models install` downloads pinned model artifacts to each machine and checks their SHA-256 hashes (sources, revisions and hashes: [`internal/models/catalog.go`](internal/models/catalog.go)). The MIT [LICENSE](LICENSE) covers Tacita's own code only; it does not change model or dependency terms.

## Bundled with the app

`scripts/build-macos-app`, `scripts/install` and `scripts/build-windows` copy the license file of every linked Go module into the installed bundle (`Tacita.app/Contents/Resources/Licenses/`, `~/.local/lib/tacita/licenses/` on Linux, or the `licenses` folder of the Windows zip) together with this file.

| Component | License | How it ships |
| --- | --- | --- |
| [sherpa-onnx](https://github.com/k2-fsa/sherpa-onnx) runtime (`libsherpa-onnx-c-api`) and Go bindings ([sherpa-onnx-go](https://github.com/k2-fsa/sherpa-onnx-go)) | Apache-2.0 | Shared library in `Contents/Frameworks` (macOS), `~/.local/lib/tacita/lib` (Linux) or beside `tacita.exe` (Windows); Go bindings linked into the binary. |
| [transcribe.cpp](https://github.com/handy-computer/transcribe.cpp) & [ggml](https://github.com/ggml-org/ggml) | MIT | Native GGUF CPU/Vulkan/Metal speech runtime (`libtranscribe`, `libggml*`). |
| [ONNX Runtime](https://github.com/microsoft/onnxruntime) (`libonnxruntime`) | MIT, © Microsoft Corporation (text below) | Shared library next to sherpa-onnx. |
| [malgo](https://github.com/gen2brain/malgo) with [miniaudio](https://miniaud.io) | Unlicense / public domain (miniaudio: public domain or MIT No Attribution) | Linked into the binary. |
| [onnxruntime_go](https://github.com/yalue/onnxruntime_go) | MIT | Linked into the binary; runs the echo canceller on the ONNX Runtime above. |
| [BurntSushi/toml](https://github.com/BurntSushi/toml) | MIT | Linked into the binary. |
| [godbus/dbus](https://github.com/godbus/dbus) (Linux) | BSD-2-Clause | Linked into the Linux binary. |
| [golang.org/x/sys](https://pkg.go.dev/golang.org/x/sys), [x/image](https://pkg.go.dev/golang.org/x/image), [x/text](https://pkg.go.dev/golang.org/x/text) (Windows) | BSD-3-Clause | Linked into the Windows binary; x/image draws its overlay. |
| GTK 3, cairo, Pango (Linux) | LGPL-2.1+ / LGPL-2.1 or MPL-1.1 | Dynamically linked from the system; not shipped. |
| Segoe UI (Windows) | Microsoft, part of Windows | Read from `%WINDIR%\Fonts` at run time; not shipped. |
| [CMUdict](https://github.com/cmusphinx/cmudict) (the Carnegie Mellon Pronouncing Dictionary) as packaged in PyPI [`cmudict`](https://pypi.org/project/cmudict/) 1.0.32 (`cmudict.dict`, SHA-256 `81917843…891c3d22`) | BSD-2-Clause-style, © 1993-2015 Carnegie Mellon University (text below) | Gzipped and embedded in the binary for phonetic known-word matching (`internal/phonetic/data/`, with the license file), together with a graphone G2P table trained from it by `experiments/phonetic/train_g2p.py`. |
| App icon | Generated for this project with OpenAI `gpt-image-2` (Codex image generation); source SHA-256 `017d5029…842bbd` | `packaging/macos/Tacita.icns`, `packaging/linux/tacita.png`, `packaging/windows/tacita.ico`. |

### ONNX Runtime license

```
MIT License

Copyright (c) Microsoft Corporation

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```

### CMUdict license

```
Copyright (C) 1993-2015 Carnegie Mellon University. All rights reserved.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions
are met:

1. Redistributions of source code must retain the above copyright
   notice, this list of conditions and the following disclaimer.
   The contents of this file are deemed to be source code.

2. Redistributions in binary form must reproduce the above copyright
   notice, this list of conditions and the following disclaimer in
   the documentation and/or other materials provided with the
   distribution.

This work was supported in part by funding from the Defense Advanced
Research Projects Agency, the Office of Naval Research and the National
Science Foundation of the United States of America, and by member
companies of the Carnegie Mellon Sphinx Speech Consortium. We acknowledge
the contributions of many volunteers to the expansion and improvement of
this dictionary.

THIS SOFTWARE IS PROVIDED BY CARNEGIE MELLON UNIVERSITY ``AS IS'' AND
ANY EXPRESSED OR IMPLIED WARRANTIES, INCLUDING, BUT NOT LIMITED TO,
THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR A PARTICULAR
PURPOSE ARE DISCLAIMED.  IN NO EVENT SHALL CARNEGIE MELLON UNIVERSITY
NOR ITS EMPLOYEES BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
```

## Downloaded models (never bundled)

| Model | Upstream rights | Notes |
| --- | --- | --- |
| Silero VAD v5 | [Silero project](https://github.com/snakers4/silero-vad/blob/master/LICENSE): MIT; the downloaded [ONNX mirror](https://huggingface.co/csukuangfj/vad) does not declare a separate artifact license | Confirm the mirror's artifact provenance and license before repackaging it. |
| English Parakeet Unified 0.6B | [NVIDIA original](https://huggingface.co/nvidia/parakeet-unified-en-0.6b): [NVIDIA Open Model License](https://www.nvidia.com/en-us/agreements/enterprise-software/nvidia-open-model-license/). Tacita downloads quantized derivatives: the [UD-MXFP4-Q6-GPTQ GGUF](https://huggingface.co/Integral-Inference/parakeet-unified-en-0.6b-UD-MXFP4-Q6-GPTQ-GGUF) for `transcribe.cpp` or the [sherpa-onnx fp32 export](https://huggingface.co/csukuangfj2/sherpa-onnx-nemo-parakeet-unified-en-0.6b-non-streaming) (revision `e69c9fb5`) re-quantized to per-channel int8 by `experiments/quant/requant.py --pointwise-matmul` | Commercial and non-commercial use allowed under NVIDIA's model terms. As the license requires for redistribution, the model repos include the agreement (`LICENSE.md`) and a `NOTICE.txt` with "Licensed by NVIDIA Corporation under the NVIDIA Open Model License" and a description of the modification. |
| X-ASR low-latency preview | [Original model card](https://huggingface.co/GilgameshWind/X-ASR-zh-en): Apache-2.0; ONNX from the [sherpa-onnx release](https://github.com/k2-fsa/sherpa-onnx/releases/tag/asr-models) | Retain notices if repackaging. |
| Sherpa zh-en keyword spotter | [Author's clarification](https://github.com/k2-fsa/sherpa-onnx/issues/3802): ModelScope listing updated to Apache-2.0; the release archive itself lacks a LICENSE/README | Rights and provenance for its bundled `en.phone` lexicon and training data have not been established for redistribution. |
| Pyannote segmentation 3.0 ONNX | [Original model card](https://huggingface.co/pyannote/segmentation-3.0): MIT (gated at origin); the [ONNX release archive](https://github.com/k2-fsa/sherpa-onnx/releases/tag/speaker-segmentation-models) includes an MIT `LICENSE`, © 2022 CNRS | Optional, for meeting notes and collaborative drafts. |
| NeMo TitaNet-S speaker embedding | [NVIDIA model card](https://catalog.ngc.nvidia.com/orgs/nvidia/teams/nemo/models/titanet_small) points to the [NeMo Apache-2.0 license](https://github.com/NVIDIA/NeMo/blob/main/LICENSE) | Optional, for meeting notes and collaborative drafts. |
| DTLN-aec (128 units), ONNX export | [DTLN-aec](https://github.com/breizhn/DTLN-aec): MIT, © 2020 Nils L. Westhausen; ONNX export from [fastrepl/anarlog](https://github.com/fastrepl/anarlog) (MIT) at a pinned commit | Optional, removes a call's echo from the microphone in meeting notes with system audio. |

No copied product UI assets, personal recordings or model weights belong in the repository. Optional dictation-polish and meeting-summary endpoints have their **own** model and API terms; configuring one sends text to it. Each user downloads the models directly from their upstream sources. If you redistribute model files (for example in an installer that bundles them), first clear the two provenance gaps above and include the upstream notices.
