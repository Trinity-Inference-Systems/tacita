//go:build !darwin

package audio

import (
	"runtime"

	"github.com/gen2brain/malgo"
)

// pulseDefaultMonitor is the PulseAudio (and pipewire-pulse) name for the
// monitor of whichever output is the default when the stream connects.
const pulseDefaultMonitor = "@DEFAULT_MONITOR@"

// openDefaultSystem records the default output: its monitor on Linux,
// WASAPI loopback of the default output on Windows.
func openDefaultSystem() (*System, error) {
	ctx, err := systemContext()
	if err != nil {
		return nil, err
	}
	if runtime.GOOS == "linux" {
		var id malgo.DeviceID
		copy(id[:], pulseDefaultMonitor)
		return startMalgoSystem(ctx, &id)
	}
	return startMalgoSystem(ctx, nil)
}
