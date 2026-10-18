//go:build !linux

package app

import (
	"gitlab.com/integral-inference/dictatr/internal/config"
	"gitlab.com/integral-inference/dictatr/internal/platform"
)

func applyGNOME(config.ParsedHotkeys, string) error { return platform.ErrUnsupported }
