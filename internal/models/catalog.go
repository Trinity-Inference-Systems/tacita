// Package models installs and verifies pinned offline model weights.
//
// Weights are never packaged. Install downloads each artifact from a pinned
// Hugging Face revision, GitHub release or commit, or this project's GitLab package
// registry, checks its SHA-256 while streaming, extracts only the required
// files from archives, and publishes a model directory atomically. Starting
// the daemon never downloads anything.
package models

import (
	"strings"
)

// Group selects which features a model serves.
type Group string

const (
	Core         Group = "core"         // dictation: VAD, wake words, live preview, final ASR
	Multilingual Group = "multilingual" // optional Parakeet European & Cohere Asia & MENA multilingual ASR
	Meeting      Group = "meeting"      // meeting and collaborative speaker labels
	// Vulkan is kept as an accepted CLI/API group alias; the unified GGUF final
	// model now installs in Core for Metal, Vulkan and CPU backends alike.
	Vulkan Group = "vulkan"
)

// Artifact is one downloaded object.
type Artifact struct {
	URL          string
	FallbackURLs []string
	SHA256       string
	Size         int64
	// Archive artifacts are .tar.bz2 files whose required members live in a
	// top-level directory named after the model. Others are saved as File.
	Archive bool
	File    string
}

// URLs returns the primary URL followed by any fallback mirror URLs.
func (a Artifact) URLs() []string {
	out := make([]string, 0, 1+len(a.FallbackURLs))
	out = append(out, a.URL)
	out = append(out, a.FallbackURLs...)
	return out
}

// Model is one installable unit under the models directory.
type Model struct {
	ID         string
	Title      string
	Detail     string
	Group      Group
	Relative   string   // directory or single file under the models root
	Required   []string // files that must be present and non-empty
	Artifacts  []Artifact
	License    string
	LicenseURL string
}

// Directory reports whether the model installs as a directory.
func (m Model) Directory() bool { return !strings.HasSuffix(m.Relative, ".onnx") }

// DownloadSize is the total bytes fetched for the model.
func (m Model) DownloadSize() int64 {
	var n int64
	for _, a := range m.Artifacts {
		n += a.Size
	}
	return n
}

const (
	kwsName    = "sherpa-onnx-kws-zipformer-zh-en-3M-2025-12-20"
	streamName = "sherpa-onnx-x-asr-480ms-streaming-zipformer-transducer-zh-en-int8-2026-06-05"
	finalName  = "parakeet-unified-en-0.6b-ud-mxfp4-q6-gptq"
	finalFile  = "parakeet-unified-en-0.6b-UD-MXFP4-Q6-GPTQ-d10.gguf"
	finalRepo  = "Trinity-Inference/parakeet-unified-en-0.6b-UD-MXFP4-Q6-GPTQ-GGUF"
	ultraName  = "parakeet-ultra-ud-mxfp4-q6-gptq"
	ultraFile  = "parakeet-ultra-UD-MXFP4-Q6-GPTQ-d10.gguf"
	ultraRepo  = "Trinity-Inference/parakeet-ultra-UD-MXFP4-Q6-GPTQ-GGUF"
	cohereName = "cohere-transcribe-2.0-nano-ud-mxfp4-q6-gptq"
	cohereFile = "cohere-transcribe-2.0-nano-UD-MXFP4-Q6-GPTQ.gguf"
	cohereRepo = "Trinity-Inference/cohere-transcribe-2.0-nano-UD-MXFP4-Q6-GPTQ-GGUF"
	tacitaCDN  = "https://cdn.tacita-stt.com/models/"
	segName    = "sherpa-onnx-pyannote-segmentation-3-0"
	embedName  = "nemo_en_titanet_small.onnx"
	// The echo canceller: DTLN-aec (128 units) as exported to ONNX by
	// Hyprnote, pinned to a commit of its repository.
	echoName     = "dtln-aec-128"
	echoGitHub   = "https://raw.githubusercontent.com/fastrepl/anarlog/35f1799e25526cdcdb26718cadb6040f42d8fa46/crates/aec/data/models/"
	vadRepo      = "csukuangfj/vad"
	vadRevision  = "fba88cd2e921609e7675c3aaf51e0b9b295da4bc"
	sherpaGitHub = "https://github.com/k2-fsa/sherpa-onnx/releases/download/"
	// Generic packages of this project on GitLab, public; a file that
	// changed there fails its SHA-256 check instead of installing.
	gitlabPackages = "https://gitlab.com/api/v4/projects/87593794/packages/generic/"
)

func hfURL(repo, rev, file string) string {
	return "https://huggingface.co/" + repo + "/resolve/" + rev + "/" + file
}

func gitlabURL(pkg, version, file string) string {
	return gitlabPackages + pkg + "/" + version + "/" + file
}

func cdnArtifact(cdnPath, file, sha string, size int64, fallbacks ...string) Artifact {
	return Artifact{
		URL:          tacitaCDN + cdnPath,
		FallbackURLs: fallbacks,
		SHA256:       sha,
		Size:         size,
		File:         file,
	}
}

func cdnArchive(cdnPath, sha string, size int64, fallbacks ...string) Artifact {
	return Artifact{
		URL:          tacitaCDN + cdnPath,
		FallbackURLs: fallbacks,
		SHA256:       sha,
		Size:         size,
		Archive:      true,
	}
}

// Catalog lists every model in install order.
var Catalog = []Model{
	{
		ID: "vad", Title: "Voice activity", Detail: "Silero VAD v5", Group: Core,
		Relative: "silero_vad_v5.onnx", Required: []string{"silero_vad_v5.onnx"},
		Artifacts: []Artifact{
			cdnArtifact("silero_vad_v5.onnx", "silero_vad_v5.onnx",
				"6b99cbfd39246b6706f98ec13c7c50c6b299181f2474fa05cbc8046acc274396", 2313101,
				hfURL(vadRepo, vadRevision, "silero_vad_v5.onnx")),
		},
		License: "MIT (Silero); mirror artifact license undeclared", LicenseURL: "https://github.com/snakers4/silero-vad/blob/master/LICENSE",
	},
	{
		ID: "kws", Title: "Wake and end phrases", Detail: "Zipformer keyword spotter (3M)", Group: Core,
		Relative: kwsName,
		Required: []string{"tokens.txt", "en.phone",
			"encoder-epoch-13-avg-2-chunk-16-left-64.int8.onnx",
			"decoder-epoch-13-avg-2-chunk-16-left-64.onnx",
			"joiner-epoch-13-avg-2-chunk-16-left-64.int8.onnx",
			"encoder-epoch-13-avg-2-chunk-8-left-64.int8.onnx",
			"decoder-epoch-13-avg-2-chunk-8-left-64.onnx",
			"joiner-epoch-13-avg-2-chunk-8-left-64.int8.onnx"},
		Artifacts: []Artifact{
			cdnArchive(kwsName+".tar.bz2",
				"68447f4fbc67e70eee3a93961f36e81e98f47aef73ce7e7ca00885c6cd3616a6", 32885699,
				sherpaGitHub+"kws-models/"+kwsName+".tar.bz2"),
		},
		License: "Apache-2.0 (per author)", LicenseURL: "https://github.com/k2-fsa/sherpa-onnx/issues/3802",
	},
	{
		ID: "streaming", Title: "Live preview", Detail: "X-ASR 480 ms streaming transducer", Group: Core,
		Relative: streamName,
		Required: []string{"tokens.txt", "bpe.model", "encoder.int8.onnx", "decoder.onnx", "joiner.int8.onnx"},
		Artifacts: []Artifact{
			cdnArchive(streamName+".tar.bz2",
				"14919f03b74d9001fc8f2689c2ab1ea42c436db269e8c809144492f41612bfff", 134369642,
				sherpaGitHub+"asr-models/"+streamName+".tar.bz2"),
		},
		License: "Apache-2.0", LicenseURL: "https://huggingface.co/GilgameshWind/X-ASR-zh-en",
	},
	// Unified English 0.6B quantized with sensitivity-guided mixed precision
	// (Q8_0 on pred/joint/pre_encode, Q6_K on 83 outlier projections, and
	// regularized 2nd-order float64 Cholesky H^-1 Hessian GPTQ MXFP4 with
	// --damp 0.10 on the 182 bulk layers; experiments/results/quant-mxfp4).
	// Runs via transcribe.cpp v0.6.0 on Metal (macOS), Vulkan (Linux) and
	// CPU_REPACK SIMD (AVX2 / ARM64 NEON dotprod), replacing both the 688 MB
	// ONNX int8 export and the 731 MB Q8_0 GGUF at 356 MB with better accuracy
	// on FLEURS, Dictation, AMI and quiet speech.
	{
		ID: "final_en", Title: "Transcription", Detail: "NVIDIA Parakeet Unified English 0.6B (UD-MXFP4-Q6 Hessian GPTQ, GGUF)", Group: Core,
		Relative: finalName,
		Required: []string{finalFile, "NOTICE.txt", "LICENSE.md"},
		Artifacts: []Artifact{
			cdnArtifact(finalFile, finalFile, "79a4ecc013e23b5666976285086ff01738b558dcc9e50d9b8c414e15d1da8e6d", 373661696,
				hfURL(finalRepo, "main", finalFile),
				gitlabURL(finalName, "1.0.0", finalFile)),
			cdnArtifact("parakeet-unified-en-0.6b-UD-MXFP4-Q6-GPTQ/NOTICE.txt", "NOTICE.txt", "4744c0589f0156e1779731c3a0cd6bf7c79021bb843470b566ae9b9c9bd0bac7", 822,
				gitlabURL(finalName, "1.0.0", "NOTICE.txt")),
			cdnArtifact("parakeet-unified-en-0.6b-UD-MXFP4-Q6-GPTQ/LICENSE.md", "LICENSE.md", "d2b4c8dcdd492235d0de45cef37669cca59115af07e38757b5cecfd9fb546b5e", 10526,
				gitlabURL(finalName, "1.0.0", "LICENSE.md")),
		},
		License: "NVIDIA Open Model License (Hessian-GPTQ quantized derivative)", LicenseURL: "https://www.nvidia.com/en-us/agreements/enterprise-software/nvidia-open-model-license/",
	},
	{
		ID: "final_ultra", Title: "Parakeet European (24 languages)", Detail: "Parakeet European 0.6B (GGUF)", Group: Multilingual,
		Relative: ultraName,
		Required: []string{ultraFile},
		Artifacts: []Artifact{
			cdnArtifact(ultraFile, ultraFile, "4d67d1b0792be03b5f538daf4c29c159bc8252315abcb59e333cbeea33363dd9", 386198048,
				hfURL(ultraRepo, "main", ultraFile)),
		},
		License: "CC-BY-4.0 (quantized derivative of moondream/parakeet-ultra, derived from nvidia/parakeet-tdt-0.6b-v3)", LicenseURL: "https://creativecommons.org/licenses/by/4.0/",
	},
	{
		ID: "final_cohere", Title: "Cohere Asia & MENA (14 languages)", Detail: "Cohere Transcribe 2.0 Nano (GGUF)", Group: Multilingual,
		Relative: cohereName,
		Required: []string{cohereFile},
		Artifacts: []Artifact{
			cdnArtifact(cohereFile, cohereFile, "8e7e78c3399fcd399d4a2fed7edfdd0501557a8ee62907adc085db276c8e1948", 369259552,
				hfURL(cohereRepo, "main", cohereFile)),
		},
		License: "Apache-2.0 (quantized derivative of CohereLabs/cohere-transcribe-2.0-nano)", LicenseURL: "https://www.apache.org/licenses/LICENSE-2.0",
	},
	{
		ID: "segmentation", Title: "Speaker turns", Detail: "pyannote segmentation 3.0", Group: Meeting,
		Relative: segName, Required: []string{"model.int8.onnx", "LICENSE"},
		Artifacts: []Artifact{
			cdnArchive(segName+".tar.bz2",
				"24615ee884c897d9d2ba09bb4d30da6bb1b15e685065962db5b02e76e4996488", 6958444,
				sherpaGitHub+"speaker-segmentation-models/"+segName+".tar.bz2"),
		},
		License: "MIT", LicenseURL: "https://huggingface.co/pyannote/segmentation-3.0",
	},
	{
		ID: "speaker_embedding", Title: "Speaker voices", Detail: "NVIDIA NeMo TitaNet-S", Group: Meeting,
		Relative: embedName, Required: []string{embedName},
		Artifacts: []Artifact{
			cdnArtifact(embedName, embedName, "ad4a1802485d8b34c722d2a9d04249662f2ece5d28a7a039063ca22f515a789e", 40257283,
				sherpaGitHub+"speaker-recongition-models/"+embedName),
		},
		License: "Apache-2.0 (NeMo)", LicenseURL: "https://catalog.ngc.nvidia.com/orgs/nvidia/teams/nemo/models/titanet_small",
	},
	{
		ID: "echo", Title: "Call echo removal", Detail: "DTLN-aec (128 units)", Group: Meeting,
		Relative: echoName, Required: []string{"model_128_1.onnx", "model_128_2.onnx"},
		Artifacts: []Artifact{
			cdnArtifact(echoName+"/model_128_1.onnx", "model_128_1.onnx",
				"a060e46a6bebed03d6360262d814851dc6c2806cec7c1b6a388e617cae7c082c", 2004506,
				echoGitHub+"model_128_1.onnx"),
			cdnArtifact(echoName+"/model_128_2.onnx", "model_128_2.onnx",
				"6b6e312f701a3fad2aac2981ca1ed978d25dffa0bc8da9f33235a2e91f56705a", 5285219,
				echoGitHub+"model_128_2.onnx"),
		},
		License: "MIT", LicenseURL: "https://github.com/breizhn/DTLN-aec/blob/main/LICENSE",
	},
}

// Select returns catalog models in the given groups (all when none given).
func Select(groups ...Group) []Model {
	if len(groups) == 0 {
		return Catalog
	}
	var out []Model
	for _, m := range Catalog {
		for _, g := range groups {
			if m.Group == g {
				out = append(out, m)
				break
			}
		}
	}
	return out
}
