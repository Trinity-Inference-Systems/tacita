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
