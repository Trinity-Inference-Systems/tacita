//go:build !darwin

package audio

import (
	"runtime"
	"time"

	"github.com/gen2brain/malgo"
)

// pulseDefaultMonitor is the PulseAudio (and pipewire-pulse) name for the
// monitor of whichever output is the default when the stream connects.
const pulseDefaultMonitor = "@DEFAULT_MONITOR@"

// followCheck is how often the Linux capture checks that it still records
// the default output.
const followCheck = time.Second

// openDefaultSystem records the default output: its monitor on Linux,
// WASAPI loopback of the default output on Windows, which miniaudio moves
// along itself when the default output changes.
func openDefaultSystem() (*System, error) {
	ctx, err := systemContext()
	if err != nil {
		return nil, err
	}
	if runtime.GOOS == "linux" {
		return followDefaultMonitor(ctx)
	}
	return startMalgoSystem(ctx, nil)
}

// followDefaultMonitor records the default output's monitor on Linux.
// miniaudio pins a stream that names its device, so the sound server
// neither moves it when the default output changes (headphones plugged in,
// a headset connecting) nor keeps it when that output goes away. Every
// followCheck the capture reopens on the current default when the default
// changed or no audio arrived; a monitor delivers silence while nothing
// plays, so a quiet stream has been cut off.
func followDefaultMonitor(ctx *malgo.AllocatedContext) (*System, error) {
	var monitor malgo.DeviceID
	copy(monitor[:], pulseDefaultMonitor)
	s := &System{}
	output, _ := defaultOutput(ctx)
	dev, err := s.startDevice(ctx, &monitor, nil)
	if err != nil {
		_ = ctx.Uninit()
		ctx.Free()
		return nil, err
	}
	done, finished := make(chan struct{}), make(chan struct{})
	stuck := false // a device that would not close holds ctx
	go func() {
		defer close(finished)
		tick := time.NewTicker(followCheck)
		defer tick.Stop()
		seen := s.periodCount()
		for {
			select {
			case <-done:
				return
			case <-tick.C:
			}
			now, known := defaultOutput(ctx)
			n := s.periodCount()
			if dev != nil && n != seen && (!known || now == output) {
				seen = n
				continue
			}
			if dev != nil && !uninitDevice(dev) {
				stuck = true
			}
			var err error
			dev, err = s.startDevice(ctx, &monitor, nil)
			s.setStopped(err != nil)
			if known {
				output = now
			}
			seen = s.periodCount()
		}
	}()
	s.release = func() {
		close(done)
		<-finished
		if dev != nil && !uninitDevice(dev) {
			stuck = true
		}
		if !stuck {
			_ = ctx.Uninit()
			ctx.Free()
		}
	}
	return s, nil
}

// defaultOutput returns the default output's ID; known is false when the
// outputs cannot be listed.
func defaultOutput(ctx *malgo.AllocatedContext) (id malgo.DeviceID, known bool) {
	infos, err := ctx.Devices(malgo.Playback)
	if err != nil {
		return id, false
	}
	for _, info := range infos {
		if info.IsDefault != 0 {
			return info.ID, true
		}
	}
	return id, true
}

func (s *System) periodCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.periods
}

func (s *System) setStopped(stopped bool) {
	s.mu.Lock()
	s.stopped = stopped
	s.mu.Unlock()
}
