package audio

import (
	"fmt"
	"runtime"
	"strings"
	"sync"
	"unsafe"

	"github.com/gen2brain/malgo"
)

// System records the computer's own sound output at 16 kHz mono. Output
// is often silent with no stream at all (WASAPI loopback and
// ScreenCaptureKit deliver nothing while nothing plays), so it never
// blocks: Pull returns what arrived and fills the rest with silence,
// keeping it in step with the microphone.
type System struct {
	mu      sync.Mutex
	buf     []float32
	primed  bool
	stopped bool
	release func()
}

// systemJitter is the audio held back before Pull starts handing out
// sound, so device periods arriving a little late do not punch silence
// into speech.
const systemJitter = SampleRate / 10

// systemMaxLag bounds the backlog when the output's clock runs faster than
// the microphone's.
const systemMaxLag = SampleRate / 2

// OpenSystem starts capturing system audio. device "" means the default
// output; otherwise it names an entry of SystemDevices.
func OpenSystem(device string) (*System, error) {
	if device == "" {
		return openDefaultSystem()
	}
	return openSystemDevice(device)
}

// push appends captured audio; called from the device's thread.
func (s *System) push(samples []float32) {
	s.mu.Lock()
	s.buf = append(s.buf, samples...)
	if over := len(s.buf) - ringSeconds*SampleRate; over > 0 { // nobody pulling
		s.buf = append(s.buf[:0], s.buf[over:]...)
	}
	s.mu.Unlock()
}

func (s *System) stop() {
	s.mu.Lock()
	s.stopped = true
	s.mu.Unlock()
}

// Pull fills dst with the oldest captured audio, padding with silence.
func (s *System) Pull(dst []float32) {
	s.mu.Lock()
	defer s.mu.Unlock()
	pullFrom(&s.buf, &s.primed, dst)
}

// pullFrom moves len(dst) samples out of buf. Output starts once a jitter
// margin has built up and pauses again after an underrun; a backlog past
// systemMaxLag is dropped so system audio stays in step with the
// microphone.
func pullFrom(buf *[]float32, primed *bool, dst []float32) {
	b := *buf
	if !*primed && len(b) >= len(dst)+systemJitter {
		*primed = true
	}
	if over := len(b) - len(dst) - systemMaxLag; over > 0 {
		b = b[over:]
	}
	n := 0
	if *primed {
		n = copy(dst, b)
		if n < len(dst) {
			*primed = false
		}
	}
	clear(dst[n:])
	*buf = append((*buf)[:0], b[n:]...)
}

// Stopped reports whether capture stopped (device removed, access revoked).
func (s *System) Stopped() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.stopped
}

// Close stops and releases the capture.
func (s *System) Close() error {
	if s.release != nil {
		s.release()
		s.release = nil
	}
	return nil
}

// SystemDevices lists devices that can be recorded as system audio besides
// the default output: output monitors on Linux, outputs on Windows (WASAPI
// loopback) and inputs on macOS, where a virtual device such as BlackHole
// can carry the computer's sound.
func SystemDevices() ([]Device, error) {
	ctx, err := systemContext()
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = ctx.Uninit()
		ctx.Free()
	}()
	infos, err := ctx.Devices(systemEnumKind())
	if err != nil {
		return nil, err
	}
	out := []Device{}
	for _, info := range infos {
		if runtime.GOOS == "linux" && !strings.HasPrefix(info.Name(), "Monitor of ") {
			continue
		}
		out = append(out, Device{Name: info.Name(), IsDefault: info.IsDefault != 0})
	}
	return out, nil
}

// systemContext opens the backend that can capture system audio.
func systemContext() (*malgo.AllocatedContext, error) {
	var backends []malgo.Backend
	switch runtime.GOOS {
	case "linux":
		backends = []malgo.Backend{malgo.BackendPulseaudio}
	case "windows":
		backends = []malgo.Backend{malgo.BackendWasapi}
	}
	ctx, err := malgo.InitContext(backends, malgo.ContextConfig{}, nil)
	if err != nil {
		if runtime.GOOS == "linux" {
			return nil, fmt.Errorf("system audio needs PulseAudio or PipeWire: %w", err)
		}
		return nil, fmt.Errorf("audio system unavailable: %w", err)
	}
	return ctx, nil
}

// systemEnumKind is where SystemDevices finds its devices: Windows records
// an output in loopback mode, other systems record an input.
func systemEnumKind() malgo.DeviceType {
	if runtime.GOOS == "windows" {
		return malgo.Playback
	}
	return malgo.Capture
}

// openSystemDevice records the named SystemDevices entry.
func openSystemDevice(device string) (*System, error) {
	ctx, err := systemContext()
	if err != nil {
		return nil, err
	}
	infos, err := ctx.Devices(systemEnumKind())
	if err != nil {
		_ = ctx.Uninit()
		ctx.Free()
		return nil, err
	}
	for i := range infos {
		if strings.EqualFold(infos[i].Name(), device) {
			return startMalgoSystem(ctx, &infos[i].ID)
		}
	}
	_ = ctx.Uninit()
	ctx.Free()
	return nil, fmt.Errorf("system audio device %q not found", device)
}

// startMalgoSystem starts capture on ctx (owned by the result from here
// on); id nil means the backend's default.
func startMalgoSystem(ctx *malgo.AllocatedContext, id *malgo.DeviceID) (*System, error) {
	s := &System{}
	kind := malgo.Capture
	if runtime.GOOS == "windows" {
		kind = malgo.Loopback
	}
	cfg := malgo.DefaultDeviceConfig(kind)
	cfg.Capture.Format = malgo.FormatF32
	cfg.Capture.Channels = 1
	cfg.SampleRate = SampleRate
	cfg.PeriodSizeInMilliseconds = 20
	if id != nil {
		cfg.Capture.DeviceID = id.Pointer()
	}
	var dev *malgo.Device
	s.release = func() {
		if dev != nil {
			dev.Uninit()
		}
		_ = ctx.Uninit()
		ctx.Free()
	}
	dev, err := malgo.InitDevice(ctx.Context, cfg, malgo.DeviceCallbacks{
		Data: func(_, input []byte, frames uint32) {
			if frames == 0 || len(input) < int(frames)*4 {
				return
			}
			s.push(unsafe.Slice((*float32)(unsafe.Pointer(&input[0])), frames))
		},
		Stop: s.stop,
	})
	if err != nil {
		dev = nil
		s.Close()
		return nil, fmt.Errorf("cannot open system audio: %w", err)
	}
	if err := dev.Start(); err != nil {
		s.Close()
		return nil, fmt.Errorf("cannot start system audio: %w", err)
	}
	return s, nil
}
