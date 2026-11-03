// Package models installs and verifies pinned offline model weights.
//
// Weights are never packaged. Install downloads each artifact from a pinned
// Hugging Face revision or GitHub release, checks its SHA-256 while
// streaming, extracts only the required files from archives, and publishes a
// model directory atomically. Starting the daemon never downloads anything.
package models

import (
	"strings"
)

// Group selects which features a model serves.
type Group string

const (
	Core    Group = "core"    // dictation: VAD, wake words, live preview, final ASR
	Meeting Group = "meeting" // meeting and collaborative speaker labels
	Vulkan  Group = "vulkan"  // optional GPU final ASR (asr.engine = "vulkan")
)

// Artifact is one downloaded object.
type Artifact struct {
	URL    string
	SHA256 string
	Size   int64
	// Archive artifacts are .tar.bz2 files whose required members live in a
	// top-level directory named after the model. Others are saved as File.
	Archive bool
	File    string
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
	kwsName      = "sherpa-onnx-kws-zipformer-zh-en-3M-2025-12-20"
	streamName   = "sherpa-onnx-x-asr-480ms-streaming-zipformer-transducer-zh-en-int8-2026-06-05"
	finalName    = "sherpa-onnx-nemo-parakeet-unified-en-0.6b-int8-non-streaming"
	segName      = "sherpa-onnx-pyannote-segmentation-3-0"
	embedName    = "nemo_en_titanet_small.onnx"
	vadRepo      = "csukuangfj/vad"
	vadRevision  = "fba88cd2e921609e7675c3aaf51e0b9b295da4bc"
	finalRepo    = "csukuangfj2/sherpa-onnx-nemo-parakeet-unified-en-0.6b-int8-non-streaming"
	finalRev     = "8c3a10fb13408c7a7054f6898958bf1c64a8d6c7"
	ggufName     = "parakeet-unified-en-0.6b-gguf"
	ggufRepo     = "handy-computer/parakeet-unified-en-0.6b-gguf"
	ggufRev      = "7e948f21b7bdbac698d3318db9d350f1096f3b6c" // Hex's pin
	sherpaGitHub = "https://github.com/k2-fsa/sherpa-onnx/releases/download/"
)

func hf(repo, rev, file, sha string, size int64) Artifact {
	return Artifact{URL: "https://huggingface.co/" + repo + "/resolve/" + rev + "/" + file,
		SHA256: sha, Size: size, File: file}
}

// Catalog lists every model in install order.
var Catalog = []Model{
	{
		ID: "vad", Title: "Voice activity", Detail: "Silero VAD v5", Group: Core,
		Relative: "silero_vad_v5.onnx", Required: []string{"silero_vad_v5.onnx"},
		Artifacts: []Artifact{hf(vadRepo, vadRevision, "silero_vad_v5.onnx",
			"6b99cbfd39246b6706f98ec13c7c50c6b299181f2474fa05cbc8046acc274396", 2313101)},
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
		Artifacts: []Artifact{{URL: sherpaGitHub + "kws-models/" + kwsName + ".tar.bz2",
			SHA256: "68447f4fbc67e70eee3a93961f36e81e98f47aef73ce7e7ca00885c6cd3616a6",
			Size:   32885699, Archive: true}},
		License: "Apache-2.0 (per author)", LicenseURL: "https://github.com/k2-fsa/sherpa-onnx/issues/3802",
	},
	{
		ID: "streaming", Title: "Live preview", Detail: "X-ASR 480 ms streaming transducer", Group: Core,
		Relative: streamName,
		Required: []string{"tokens.txt", "bpe.model", "encoder.int8.onnx", "decoder.onnx", "joiner.int8.onnx"},
		Artifacts: []Artifact{{URL: sherpaGitHub + "asr-models/" + streamName + ".tar.bz2",
			SHA256: "14919f03b74d9001fc8f2689c2ab1ea42c436db269e8c809144492f41612bfff",
			Size:   134369642, Archive: true}},
		License: "Apache-2.0", LicenseURL: "https://huggingface.co/GilgameshWind/X-ASR-zh-en",
	},
	// Sherpa's current Unified export exposes only its offline graph, so X-ASR
	// remains the independent low-latency preview model.
	{
		ID: "final_en", Title: "Transcription", Detail: "NVIDIA Parakeet Unified English 0.6B (int8)", Group: Core,
		Relative: finalName,
		Required: []string{"tokens.txt", "encoder.int8.onnx", "decoder.int8.onnx", "joiner.int8.onnx"},
		Artifacts: []Artifact{
			hf(finalRepo, finalRev, "tokens.txt", "dc0b4584ab2e4ddbf888425c076c61b736e7356a015250db7d307e6f1a8188ff", 8952),
			hf(finalRepo, finalRev, "encoder.int8.onnx", "6716910b7a0833997fec7a410494c995d70124001a0e9b66d6370d6aced577e0", 654040552),
			hf(finalRepo, finalRev, "decoder.int8.onnx", "a5e223392c90e75f8144cdb5eb95af7625db389e39edef2bd1a9c872b3298fe6", 7257753),
			hf(finalRepo, finalRev, "joiner.int8.onnx", "869f43f7d24595c55581ad3bf249a935fb8a71389fbdaa7504b9f46f93140f8a", 1735860),
		},
		License: "NVIDIA Open Model License", LicenseURL: "https://huggingface.co/nvidia/parakeet-unified-en-0.6b",
	},
	{
		ID: "segmentation", Title: "Speaker turns", Detail: "pyannote segmentation 3.0", Group: Meeting,
		Relative: segName, Required: []string{"model.int8.onnx", "LICENSE"},
		Artifacts: []Artifact{{URL: sherpaGitHub + "speaker-segmentation-models/" + segName + ".tar.bz2",
			SHA256: "24615ee884c897d9d2ba09bb4d30da6bb1b15e685065962db5b02e76e4996488",
			Size:   6958444, Archive: true}},
		License: "MIT", LicenseURL: "https://huggingface.co/pyannote/segmentation-3.0",
	},
	{
		ID: "speaker_embedding", Title: "Speaker voices", Detail: "NVIDIA NeMo TitaNet-S", Group: Meeting,
		Relative: embedName, Required: []string{embedName},
		Artifacts: []Artifact{{URL: sherpaGitHub + "speaker-recongition-models/" + embedName,
			SHA256: "ad4a1802485d8b34c722d2a9d04249662f2ece5d28a7a039063ca22f515a789e",
			Size:   40257283, File: embedName}},
		License: "Apache-2.0 (NeMo)", LicenseURL: "https://catalog.ngc.nvidia.com/orgs/nvidia/teams/nemo/models/titanet_small",
	},
	// The same Unified English model as final_en, exported for transcribe.cpp
	// (Q8_0). Only builds made with -tags vulkan use it.
	{
		ID: "final_en_vulkan", Title: "GPU transcription", Detail: "NVIDIA Parakeet Unified English 0.6B (GGUF Q8_0, Vulkan)",
		Group: Vulkan, Relative: ggufName, Required: []string{"parakeet-unified-en-0.6b-Q8_0.gguf"},
		Artifacts: []Artifact{hf(ggufRepo, ggufRev, "parakeet-unified-en-0.6b-Q8_0.gguf",
			"4b50b6dd862bf6e346929aaf4f5eaacec003bfa3f56462d6c874b41ef2f38795", 731357568)},
		License: "NVIDIA Open Model License (model); CC-BY-4.0 (GGUF export)", LicenseURL: "https://huggingface.co/" + ggufRepo,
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
