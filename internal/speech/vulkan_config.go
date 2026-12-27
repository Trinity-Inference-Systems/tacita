package speech

import "time"

// VulkanConfig describes the transcribe.cpp final recognizer (see Vulkan).
type VulkanConfig struct {
	Model   string // GGUF file
	Backend string // "auto" (default), "metal", "vulkan", or "cpu"
	Threads int    // CPU threads for the parts that stay on the CPU
	// Language hints the target ISO-639-1 language for models that support it
	// (e.g. cohere_v2); empty or "auto" enables automatic detection.
	Language string
	// CleanStyle selects Cohere's CLEAN transcript style (vs VERBATIM for Raw mode).
	CleanStyle bool
	// RotateEvery replaces the session after this many decodes (0 = never),
	// as Hex does. It did not bound memory (experiments/results/vulkan).
	RotateEvery int
	// TrimIdle returns the heap pages decodes freed to the system once no
	// decode has run for this long (0 = never).
	TrimIdle time.Duration
}

// parakeetAlignSamples appends trailing silence for Parakeet FastConformer
// single-pass decodes so that:
//  1. At least 80 ms (one 8x-subsampled encoder frame) of trailing silence
//     gives speech that runs right up to Stop clean right-context frames.
//  2. The mel frame count (len/160) satisfies mf%8 == 1, keeping the spatial
//     time dimension odd through all three stride-2 pre-encode convolutions
//     (conv0, conv2, conv5). When mf%8 == 0 (every 0.40 s multiple of Tacita's
//     100 ms audio blocks), all three convs have even heights and read zero
//     right-padding, suppressing Parakeet Unified's end-of-utterance boundary
//     cue and truncating the final 1-2 words.
func parakeetAlignSamples(samples []float32) []float32 {
	if len(samples) == 0 {
		return nil
	}
	const (
		hopSamples = 160            // 10 ms at 16 kHz
		minPad     = 8 * hopSamples // 80 ms minimum trailing silence
	)
	target := len(samples) + minPad
	mf := (target + hopSamples - 1) / hopSamples
	if rem := mf % 8; rem != 1 {
		mf += (1 - rem + 8) % 8
	}
	padded := make([]float32, mf*hopSamples)
	copy(padded, samples)
	return padded
}
