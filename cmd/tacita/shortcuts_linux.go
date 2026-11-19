//go:build linux

package main

import (
	"errors"

	"gitlab.com/integral-inference/tacita/internal/config"
	"gitlab.com/integral-inference/tacita/internal/platform"
)

// applyShortcuts writes GNOME keybindings, unless the desktop's global
// shortcuts portal takes them: the running app registers them there, and
// keybindings on top would fire every action twice.
func applyShortcuts(keys config.ParsedHotkeys, exe string) error {
	if platform.HotkeysNeedRegistration() {
		return errors.New("this desktop takes shortcuts through its global shortcuts portal; Tacita registers them while it runs (Settings › Shortcuts)")
	}
	return platform.ApplyGNOMEShortcuts(keys, exe)
}

func removeShortcuts() error { return platform.RemoveGNOMEShortcuts() }
