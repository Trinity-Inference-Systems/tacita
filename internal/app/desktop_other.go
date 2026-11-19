//go:build !linux

package app

import (
	"gitlab.com/integral-inference/tacita/internal/config"
	"gitlab.com/integral-inference/tacita/internal/platform"
)

// desktop is Linux-only Settings information.
func (a *App) desktop() any { return nil }

func (a *App) watchDesktop() {}

func (a *App) applyDesktopShortcuts(config.ParsedHotkeys) error { return platform.ErrUnsupported }
