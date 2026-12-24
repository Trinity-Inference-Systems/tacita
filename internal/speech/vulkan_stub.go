//go:build !(tcpp || vulkan)

package speech

import "errors"

// ErrNoVulkan is NewVulkan's error in builds made without -tags tcpp.
var ErrNoVulkan = errors.New("built without transcribe.cpp support (build with -tags tcpp)")

// Vulkan is unavailable in this build; NewVulkan always fails.
type Vulkan struct{}

// NewVulkan reports that this build has no Vulkan recognizer.
func NewVulkan(VulkanConfig) (*Vulkan, error) { return nil, ErrNoVulkan }

func (*Vulkan) Backend() string                                         { return "" }
func (*Vulkan) Warm() error                                             { return ErrNoVulkan }
func (*Vulkan) Recognize([]float32) ([]Token, error)                    { return nil, ErrNoVulkan }
func (*Vulkan) RecognizeWithVocab([]float32, []string) ([]Token, error) { return nil, ErrNoVulkan }
func (*Vulkan) Close()                                                  {}
func (*Vulkan) Trim()                                                   {}
