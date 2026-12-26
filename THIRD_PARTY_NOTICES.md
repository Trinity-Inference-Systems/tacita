# Third-party rights and distribution notes

The source checkout contains **no model weights**. `tacita models install` downloads pinned model artifacts to each machine and checks their SHA-256 hashes (sources, revisions and hashes: [`internal/models/catalog.go`](internal/models/catalog.go)). The Apache-2.0 [LICENSE](LICENSE) covers Tacita's own code only; it does not change model or dependency terms.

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
| [CMUdict](https://github.com/cmusphinx/cmudict) (the Carnegie Mellon Pronouncing Dictionary) as packaged in PyPI [`cmudict`](https://pypi.org/project/cmudict/) 1.0.32 (`cmudict.dict`, SHA-256 `81917843…891c3d22`) | BSD-2-Clause-style, © 1993-2015 Carnegie Mellon University (text below) | Gzipped and embedded in the binary for phonetic known-word matching (`internal/phonetic/data/`, with the license file), together with a graphone G2P table trained from it. |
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
| English Parakeet Unified 0.6B | [NVIDIA original](https://huggingface.co/nvidia/parakeet-unified-en-0.6b): [NVIDIA Open Model License](https://www.nvidia.com/en-us/agreements/enterprise-software/nvidia-open-model-license/). Tacita downloads quantized derivatives: the [UD-MXFP4-Q6-GPTQ GGUF](https://huggingface.co/Trinity-Inference/parakeet-unified-en-0.6b-UD-MXFP4-Q6-GPTQ-GGUF) for `transcribe.cpp` or a per-channel int8 quantization of the [sherpa-onnx fp32 export](https://huggingface.co/csukuangfj2/sherpa-onnx-nemo-parakeet-unified-en-0.6b-non-streaming) (revision `e69c9fb5`) | Commercial and non-commercial use allowed under NVIDIA's model terms. As the license requires for redistribution, the model repos include the agreement (`LICENSE.md`) and a `NOTICE.txt` with "Licensed by NVIDIA Corporation under the NVIDIA Open Model License" and a description of the modification. |
| Multilingual Parakeet Ultra 0.6B (24 European Languages) | [NVIDIA Parakeet-TDT-0.6B-v3](https://huggingface.co/nvidia/parakeet-tdt-0.6b-v3) via [Moondream Parakeet Ultra](https://huggingface.co/moondream/parakeet-ultra): [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/). Tacita downloads a quantized GGUF derivative (`parakeet-ultra-UD-MXFP4-Q6-GPTQ-d10.gguf`) from [Trinity-Inference/parakeet-ultra-UD-MXFP4-Q6-GPTQ-GGUF](https://huggingface.co/Trinity-Inference/parakeet-ultra-UD-MXFP4-Q6-GPTQ-GGUF) | Commercial and non-commercial use allowed under Creative Commons Attribution 4.0 International with attribution to NVIDIA and Moondream and indication of quantization modifications. |
| Multilingual Language Packs (`<lang>.hextm`, `.capitals`, `.spellings`, `.valid`, `.pinyin`, `.kana`, `.readings` — 30 Languages) | [HuggingFaceFW/fineweb-2](https://huggingface.co/datasets/HuggingFaceFW/fineweb-2) ([ODC-By 1.0](https://opendatacommons.org/licenses/by/1-0/)), [Google Books Ngram v3](https://storage.googleapis.com/books/ngrams/books/datasetsv3.html) (CC BY 3.0), [Leipzig Corpora Collection](https://wortschatz.uni-leipzig.de/en/download) (CC BY 4.0), [ParlaMint 5.0](https://www.clarin.eu/parlamint) & [ParlaIbero v2](https://github.com/projecte-aina/ParlaIbero) (CC BY 4.0), [NKJP](http://nkjp.pl/) (CC BY), [PoliMorf](http://sgjp.pl/morfeusz/) (BSD-2-Clause), [RLA-ES Hunspell](https://github.com/sbosio/rla-es) (MPL 1.1; derived pack: [Trinity-Inference/tacita-eu24-langpacks](https://huggingface.co/Trinity-Inference/tacita-eu24-langpacks)), [Unicode Unihan](https://www.unicode.org/license.txt) (Unicode-3.0), [Google Mozc OSS](https://github.com/google/mozc/tree/master/src/data/dictionary_oss) (BSD-3-Clause / NAIST IPAdic / ICOT / Okinawa PD), [LDNOOBW](https://github.com/LDNOOBW/List-of-Dirty-Naughty-Obscene-and-Otherwise-Bad-Words) (CC BY 4.0) | Downloaded on demand; aggregate unigram/bigram frequency counts, capitalization priors, reading tables, and valid-word lists only (no raw text redistributed; zero GPL/CC-BY-SA/CC-BY-NC sources). |
| X-ASR low-latency preview | [Original model card](https://huggingface.co/GilgameshWind/X-ASR-zh-en): Apache-2.0; ONNX from the [sherpa-onnx release](https://github.com/k2-fsa/sherpa-onnx/releases/tag/asr-models) | Retain notices if repackaging. |
| Sherpa zh-en keyword spotter | [Author's clarification](https://github.com/k2-fsa/sherpa-onnx/issues/3802): ModelScope listing updated to Apache-2.0; the release archive itself lacks a LICENSE/README | Rights and provenance for its bundled `en.phone` lexicon and training data have not been established for redistribution. |
| Pyannote segmentation 3.0 ONNX | [Original model card](https://huggingface.co/pyannote/segmentation-3.0): MIT (gated at origin); the [ONNX release archive](https://github.com/k2-fsa/sherpa-onnx/releases/tag/speaker-segmentation-models) includes an MIT `LICENSE`, © 2022 CNRS | Optional, for meeting notes and collaborative drafts. |
| NeMo TitaNet-S speaker embedding | [NVIDIA model card](https://catalog.ngc.nvidia.com/orgs/nvidia/teams/nemo/models/titanet_small) points to the [NeMo Apache-2.0 license](https://github.com/NVIDIA/NeMo/blob/main/LICENSE) | Optional, for meeting notes and collaborative drafts. |
| DTLN-aec (128 units), ONNX export | [DTLN-aec](https://github.com/breizhn/DTLN-aec): MIT, © 2020 Nils L. Westhausen; ONNX export from [fastrepl/anarlog](https://github.com/fastrepl/anarlog) (MIT) at a pinned commit | Optional, removes a call's echo from the microphone in meeting notes with system audio. |

No copied product UI assets, personal recordings or model weights belong in the repository. Optional dictation-polish and meeting-summary endpoints have their **own** model and API terms; configuring one sends text to it. Each user downloads the models directly from their upstream sources. If you redistribute model files (for example in an installer that bundles them), first clear the two provenance gaps above and include the upstream notices.

### NVIDIA Open Model License Agreement

The following verbatim agreement applies to NVIDIA Parakeet Unified English 0.6B and its quantized GGUF / ONNX derivatives downloaded by `tacita models install`:

```text
NVIDIA Open Model License Agreement

IMPORTANT NOTICE - PLEASE READ AND AGREE BEFORE USING THE NVIDIA MODELS.

Last Modified: October 24, 2025

This NVIDIA Open Model License Agreement (the "Agreement") is a legal agreement between the Legal Entity You represent, or if no entity is identified, You and NVIDIA Corporation and its Affiliates ("NVIDIA") and governs Your use of the Models that NVIDIA provides to You under this Agreement. NVIDIA and You are each a "party" and collectively the "parties."

NVIDIA models released under this Agreement are intended to be used permissively and enable the further development of AI technologies. Subject to the terms of this Agreement, NVIDIA confirms that:

* Models are commercially usable.
* You are free to create and distribute Derivative Models.
* NVIDIA does not claim ownership to any outputs generated using the Models or Derivative Models.

By using, reproducing, modifying, distributing, performing or displaying any portion or element of the Model or Derivative Model, or otherwise accepting the terms of this Agreement, you agree to be bound by this Agreement.

1. Definitions. The following definitions apply to this Agreement:

   1. "Derivative Model" means all (a) modifications to the Model, (b) works based on the Model, and (c) any other derivative works of the Model. An output is not a Derivative Model.
   2. "Legal Entity" means the union of the acting entity and all other entities that control, are controlled by, or are under common control with that entity. For the purposes of this definition, "control" means (a) the power, direct or indirect, to cause the direction or management of such entity, whether by contract or otherwise, or (b) ownership of fifty percent (50%) or more of the outstanding shares, or (c) beneficial ownership of such entity.
   3. "Model" means the machine learning model, software, checkpoints, learnt weights, algorithms, parameters, configuration files and documentation shared under this Agreement.
   4. "NVIDIA Cosmos Model" means a multimodal Model shared under this Agreement
   5. "Special-Purpose Model" means a Model that is only competent in a narrow set of purpose-specific tasks and should not be used for unintended or general-purpose applications
   6. "You" or "Your" means an individual or Legal Entity exercising permissions granted by this Agreement.

2. Conditions for Use, License Grant, AI Ethics and IP Ownership.

   1. Conditions for Use. The Model and any Derivative Model are subject to additional terms as described in Section 2 and Section 3 of this Agreement and govern Your use. If You institute copyright or patent litigation against any entity (including a cross-claim or counterclaim in a lawsuit) alleging that the Model or a Derivative Model constitutes direct or contributory copyright or patent infringement, then any licenses granted to You under this Agreement for that Model or Derivative Model will terminate as of the date such litigation is filed. If You bypass, disable, reduce the efficacy of, or circumvent any technical limitation, safety guardrail or associated safety guardrail hyperparameter, encryption, security, digital rights management, or authentication mechanism (collectively "Guardrail") contained in the Model without a substantially similar Guardrail appropriate for your use case, your rights under this Agreement will automatically terminate. NVIDIA may indicate in relevant documentation that a Model is a Special-Purpose Model. NVIDIA may update this Agreement to comply with legal and regulatory requirements at any time and You agree to either comply with any updated license or cease Your copying, use, and distribution of the Model and any Derivative Model.
   2. License Grant. The rights granted herein are explicitly conditioned on Your full compliance with the terms of this Agreement. Subject to the terms and conditions of this Agreement, NVIDIA hereby grants to You a perpetual, worldwide, non-exclusive, no-charge, royalty-free, revocable (as stated in Section 2.1) license to publicly perform, publicly display, reproduce, use, create derivative works of, make, have made, sell, offer for sale, distribute (through multiple tiers of distribution) and import the Model.
   3. AI Ethics. Use of the Models under the Agreement must be consistent with NVIDIA's Trustworthy AI terms found at https://www.nvidia.com/en-us/agreements/trustworthy-ai/terms/.
   4. NVIDIA owns the Model and any Derivative Models created by NVIDIA. Subject to NVIDIA's underlying ownership rights in the Model or its Derivative Models, You are and will be the owner of Your Derivative Models. NVIDIA claims no ownership rights in outputs. You are responsible for outputs and their subsequent uses. Except as expressly granted in this Agreement, (a) NVIDIA reserves all rights, interests and remedies in connection with the Model and (b) no other license or right is granted to you by implication, estoppel or otherwise.

3. Redistribution. You may reproduce and distribute copies of the Model or Derivative Models thereof in any medium, with or without modifications, provided that You meet the following conditions:

   1. If you distribute the Model, You must give any other recipients of the Model a copy of this Agreement and include the following attribution notice within a "Notice" text file with such copies: "Licensed by NVIDIA Corporation under the NVIDIA Open Model License";
   2. If you distribute or make available a NVIDIA Cosmos Model, or a product or service (including an AI model) that contains or uses a NVIDIA Cosmos Model, use a NVIDIA Cosmos Model to create a Derivative Model, or use a NVIDIA Cosmos Model or its outputs to create, train, fine tune, or otherwise improve an AI model, you will include "Built on NVIDIA Cosmos" on a related website, user interface, blogpost, about page, or product documentation; and
   3. You may add Your own copyright statement to Your modifications and may provide additional or different license terms and conditions for use, reproduction, or distribution of Your modifications, or for any such Derivative Models as a whole, provided Your use, reproduction, and distribution of the Model otherwise complies with the conditions stated in this Agreement.

4. Separate Components. The Models may include or be distributed with components provided with separate legal notices or terms that accompany the components, such as an Open Source Software License or other third-party license. The components are subject to the applicable other licenses, including any proprietary notices, disclaimers, requirements and extended use rights; except that this Agreement will prevail regarding the use of third-party Open Source Software License, unless a third-party Open Source Software License requires its license terms to prevail. "Open Source Software License" means any software, data or documentation subject to any license identified as an open source license by the Open Source Initiative (https://opensource.org/), Free Software Foundation (https://www.fsf.org/) or other similar open source organization or listed by the Software Package Data Exchange (SPDX) Workgroup under the Linux Foundation (https://www.spdx.org/).

5. Trademarks. This Agreement does not grant permission to use the trade names, trademarks, service marks, or product names of NVIDIA, except as required for reasonable and customary use in describing the origin of the Model and reproducing the content of the "Notice" text file.

6. Disclaimer of Warranty. Unless required by applicable law or agreed to in writing, NVIDIA provides the Model on an "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied, including, without limitation, any warranties or conditions of TITLE, NON-INFRINGEMENT, MERCHANTABILITY, or FITNESS FOR A PARTICULAR PURPOSE. You are solely responsible for reviewing Model documentation, including any Special-Purpose Model limitations, and determining the appropriateness of using or redistributing the Model, Derivative Models and outputs. You assume any risks associated with Your exercise of permissions under this Agreement.

7. Limitation of Liability. In no event and under no legal theory, whether in tort (including negligence), contract, or otherwise, unless required by applicable law (such as deliberate and grossly negligent acts) or agreed to in writing, will NVIDIA be liable to You for damages, including any direct, indirect, special, incidental, or consequential damages of any character arising as a result of this Agreement or out of the use or inability to use the Model, Derivative Models or outputs (including but not limited to damages for loss of goodwill, work stoppage, computer failure or malfunction, or any and all other commercial damages or losses), even if NVIDIA has been advised of the possibility of such damages.

8. Indemnity. You will indemnify and hold harmless NVIDIA from and against any claim by any third party arising out of or related to your use or distribution of the Model, Derivative Models or outputs.

9. Feedback. NVIDIA appreciates your feedback, and You agree that NVIDIA may use it without restriction or compensation to You.

10. Governing Law. This Agreement will be governed in all respects by the laws of the United States and the laws of the State of Delaware, without regard to conflict of laws principles or the United Nations Convention on Contracts for the International Sale of Goods. The state and federal courts residing in Santa Clara County, California will have exclusive jurisdiction over any dispute or claim arising out of or related to this Agreement, and the parties irrevocably consent to personal jurisdiction and venue in those courts; except that, either party may apply for injunctive remedies or an equivalent type of urgent legal relief in any jurisdiction.

11. Trade and Compliance. You agree to comply with all applicable export, import, trade and economic sanctions laws and regulations, as amended, including without limitation U.S. Export Administration Regulations and Office of Foreign Assets Control regulations. These laws include restrictions on destinations, end-users and end-use.

Version Release Date: October 24, 2025
Source: https://www.nvidia.com/en-us/agreements/enterprise-software/nvidia-open-model-license/
```

---

### Cohere Transcribe 2.0 Nano & Asia/MENA Language Packs (Downloaded on Demand)

- **Cohere Transcribe 2.0 Nano (`cohere-transcribe-2.0-nano-UD-MXFP4-Q6-GPTQ.gguf`):** Quantized GGUF derivative of [CohereLabs/cohere-transcribe-03-2026](https://huggingface.co/CohereLabs/cohere-transcribe-03-2026) (GGUF conversion: [handy-computer/cohere-transcribe-2.0-nano-gguf](https://huggingface.co/handy-computer/cohere-transcribe-2.0-nano-gguf)), licensed under [Apache License, Version 2.0](https://www.apache.org/licenses/LICENSE-2.0). Modifications by Integral Inference: mixed-precision 4-bit/6-bit GGUF quantization for local speech recognition; weights were not retrained or fine-tuned.
- **FineWeb-2 Core-6 (`ar, el, ja, ko, vi, zh`):** [HuggingFaceFW/fineweb-2](https://huggingface.co/datasets/HuggingFaceFW/fineweb-2) — [Open Data Commons Attribution License v1.0 (ODC-By 1.0)](https://opendatacommons.org/licenses/by/1-0/). Aggregate unigram/bigram frequency counts and valid word lists extracted; no raw source text redistributed.

#### Unicode Unihan Database (`zh.unihan`, `zh.pinyin`, `ja.readings`)

```text
UNICODE LICENSE V3

COPYRIGHT AND PERMISSION NOTICE

Copyright © 1991-2026 Unicode, Inc.

NOTICE TO USER: Carefully read the following legal agreement. BY
DOWNLOADING, INSTALLING, COPYING OR OTHERWISE USING DATA FILES, AND/OR
SOFTWARE, YOU UNEQUIVOCALLY ACCEPT, AND AGREE TO BE BOUND BY, ALL OF THE
TERMS AND CONDITIONS OF THIS AGREEMENT. IF YOU DO NOT AGREE, DO NOT
DOWNLOAD, INSTALL, COPY, DISTRIBUTE OR USE THE DATA FILES OR SOFTWARE.

Permission is hereby granted, free of charge, to any person obtaining a
copy of data files and any associated documentation (the "Data Files") or
software and any associated documentation (the "Software") to deal in the
Data Files or Software without restriction, including without limitation
the rights to use, copy, modify, merge, publish, distribute, and/or sell
copies of the Data Files or Software, and to permit persons to whom the
Data Files or Software are furnished to do so, provided that either (a)
this copyright and permission notice appear with all copies of the Data
Files or Software, or (b) this copyright and permission notice appear in
associated Documentation.

THE DATA FILES AND SOFTWARE ARE PROVIDED "AS IS", WITHOUT WARRANTY OF ANY
KIND, EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF
MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT OF
THIRD PARTY RIGHTS.

IN NO EVENT SHALL THE COPYRIGHT HOLDER OR HOLDERS INCLUDED IN THIS NOTICE
BE LIABLE FOR ANY CLAIM, OR ANY SPECIAL INDIRECT OR CONSEQUENTIAL DAMAGES,
OR ANY DAMAGES WHATSOEVER RESULTING FROM LOSS OF USE, DATA OR PROFITS,
WHETHER IN AN ACTION OF CONTRACT, NEGLIGENCE OR OTHER TORTIOUS ACTION,
ARISING OUT OF OR IN CONNECTION WITH THE USE OR PERFORMANCE OF THE DATA
FILES OR SOFTWARE.

Except as contained in this notice, the name of a copyright holder shall
not be used in advertising or otherwise to promote the sale, use or other
dealings in these Data Files or Software without prior written
authorization of the copyright holder.
```

#### Google Mozc OSS Dictionary (`ja.kana`, `ja.readings`, `ja.valid`)

Derived from [google/mozc `src/data/dictionary_oss`](https://github.com/google/mozc/tree/master/src/data/dictionary_oss) (zero JMdict / zero CC-BY-SA):

```text
Copyright 2010-2018, Google Inc.
All rights reserved.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are
met:

  * Redistributions of source code must retain the above copyright
    notice, this list of conditions and the following disclaimer.
  * Redistributions in binary form must reproduce the above
    copyright notice, this list of conditions and the following disclaimer
    in the documentation and/or other materials provided with the
    distribution.
  * Neither the name of Google Inc. nor the names of its
    contributors may be used to endorse or promote products derived from
    this software without specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
"AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.

---

Copyright 2000, 2001, 2002, 2003 Nara Institute of Science
and Technology.  All Rights Reserved.

Use, reproduction, and distribution of this software is permitted.
Any copy of this software, whether in its original form or modified,
must include both the above copyright notice and the following
paragraphs.

Nara Institute of Science and Technology (NAIST),
the copyright holders, disclaims all warranties with regard to this
software, including all implied warranties of merchantability and
fitness, in no event shall NAIST be liable for
any special, indirect or consequential damages or any damages
whatsoever resulting from loss of use, data or profits, whether in an
action of contract, negligence or other tortuous action, arising out
of or in connection with the use or performance of this software.

A large portion of the dictionary entries
originate from ICOT Free Software.  The following conditions for ICOT
Free Software applies to the current dictionary as well.

Each User may also freely distribute the Program, whether in its
original form or modified, to any third party or parties, PROVIDED
that the provisions of Section 3 ("NO WARRANTY") will ALWAYS appear
on, or be attached to, the Program, which is distributed substantially
in the same form as set out herein and that such intended
distribution, if actually made, will neither violate or otherwise
contravene any of the laws and regulations of the countries having
jurisdiction over the User or the intended distribution itself.

NO WARRANTY

The program was produced on an experimental basis in the course of the
research and development conducted during the project and is provided
to users as so produced on an experimental basis.  Accordingly, the
program is provided without any warranty whatsoever, whether express,
implied, statutory or otherwise.  The term "warranty" used herein
includes, but is not limited to, any warranty of the quality,
performance, merchantability and fitness for a particular purpose of
the program and the nonexistence of any infringement or violation of
any right of any third party.

Each user of the program will agree and understand, and be deemed to
have agreed and understood, that there is no warranty whatsoever for
the program and, accordingly, the entire risk arising from or
otherwise connected with the program is assumed by the user.

Therefore, neither ICOT, the copyright holder, or any other
organization that participated in or was otherwise related to the
development of the program and their respective officials, directors,
officers and other employees shall be held liable for any and all
damages, including, without limitation, general, special, incidental
and consequential damages, arising out of or otherwise in connection
with the use or inability to use the program or any product, material
or result produced or otherwise obtained by using the program,
regardless of whether they have been advised of, or otherwise had
knowledge of, the possibility of such damages at any time during the
project or thereafter.  Each user will be deemed to have agreed to the
foregoing by his or her commencement of use of the program.  The term
"use" as used herein includes, but is not limited to, the use,
modification, copying and distribution of the program and the
production of secondary products from the program.

In the case where the program, whether in its original form or
modified, was distributed or delivered to or received by a user from
any person, organization or entity other than ICOT, unless it makes or
grants independently of ICOT any specific warranty to the user in
writing, such person, organization or entity, will also be exempted
from and not be held liable to the user for any such damages as noted
above as far as the program is concerned.

---

Okinawa Dictionary: Public Domain Data (unrestricted use, modification, and commercial distribution).
```

---

#### Epitran & PanPhon (Multilingual Phonetic Rules & Articulatory Features)

- **Sources:** [dmort27/epitran](https://github.com/dmort27/epitran) & [dmort27/panphon](https://github.com/dmort27/panphon)
- **License:** MIT License

```text
MIT License

Copyright (c) 2016-2024 David R. Mortensen (Carnegie Mellon University)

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
