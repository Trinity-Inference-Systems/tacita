package app

import (
	"errors"

	"gitlab.com/integral-inference/dictatr/internal/config"
	"gitlab.com/integral-inference/dictatr/internal/daemon"
	"gitlab.com/integral-inference/dictatr/internal/platform"
)

// escapeWanted reports whether the bare Escape key should cancel: only
// while a dictation records or transcribes, so Escape stays with the
// focused app the rest of the time and during hour-long meetings.
func (a *App) escapeWanted() bool {
	if !a.cfg().Hotkeys.EscapeCancels || a.keys.isPaused() {
		return false
	}
	st := a.daemon.Status()
	return st.Enabled && st.Mode == config.ModeDictation &&
		(st.State == daemon.Listening || st.State == daemon.Parsing)
}

// syncEscape asks escapeLoop to grab or release Escape. It never blocks:
// status changes arrive from daemon goroutines while the UI thread may be
// waiting for the daemon to stop.
func (a *App) syncEscape() {
	select {
	case a.escapeKick <- struct{}{}:
	default:
	}
}

// escapeLoop applies the wanted Escape grab after every change, in order.
func (a *App) escapeLoop() {
	lastErr := ""
	for {
		select {
		case <-a.ctx.Done():
			return
		case <-a.escapeKick:
		}
		msg := ""
		if err := platform.SetEscapeHotkey(a.escapeWanted()); err != nil && !errors.Is(err, platform.ErrUnsupported) {
			msg = err.Error()
		}
		if msg != "" && msg != lastErr {
			a.log.Printf("shortcuts: Escape: %s", msg)
		}
		lastErr = msg
	}
}
