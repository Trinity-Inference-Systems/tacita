//go:build !vulkan

package speech

import "errors"

// ErrNoVulkan is NewVulkan's error in builds made without -tags vulkan.
var ErrNoVulkan = errors.New("built without Vulkan support (install with scripts/install --vulkan)")

// Vulkan is unavailable in this build; NewVulkan always fails.
type Vulkan struct{}

// NewVulkan reports that this build has no Vulkan recognizer.
func NewVulkan(VulkanConfig) (*Vulkan, error) { return nil, ErrNoVulkan }

func (*Vulkan) Backend() string                      { return "" }
func (*Vulkan) Warm() error                          { return ErrNoVulkan }
func (*Vulkan) Recognize([]float32) ([]Token, error) { return nil, ErrNoVulkan }
func (*Vulkan) Close()                               {}
func (*Vulkan) Trim()                                {}
