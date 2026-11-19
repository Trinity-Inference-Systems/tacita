package app

import (
	"errors"
	"net/http"
	"os"
	"sync/atomic"
	"time"

	"gitlab.com/integral-inference/dictatr/internal/audio"
	"gitlab.com/integral-inference/dictatr/internal/paths"
	"gitlab.com/integral-inference/dictatr/internal/voice"
)

// enrolling is set while a voice setup records; cancelEnroll stops it
// without saving anything.
var enrolling, cancelEnroll atomic.Bool

type voiceInfo struct {
	Enrolled bool    `json:"enrolled"`
	Created  float64 `json:"created,omitempty"`
	Device   string  `json:"device,omitempty"`
	Error    string  `json:"error,omitempty"`
}

func (a *App) apiVoice(w http.ResponseWriter, r *http.Request) {
	p, err := voice.Load(paths.VoiceProfile())
	info := voiceInfo{Enrolled: p != nil}
	if err != nil {
		info.Error = err.Error()
	}
	if p != nil {
		info.Created, info.Device = float64(p.Created.Unix()), p.Device
	}
	writeJSON(w, 200, info)
}

func (a *App) apiDeleteVoice(w http.ResponseWriter, r *http.Request) {
	if err := os.Remove(paths.VoiceProfile()); err != nil && !errors.Is(err, os.ErrNotExist) {
		fail(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, 200, voiceInfo{})
}

// enrollSeconds is how long voice setup records: enough reading for 12 s
// of speech after pauses, with room to start late.
const enrollSeconds = 30

// apiEnrollVoice records the person reading for enrollSeconds, reporting
// levels as "voice" events, then saves their voice profile.
func (a *App) apiEnrollVoice(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Device string `json:"device"`
	}
	_ = decode(r, &req)
	if !enrolling.CompareAndSwap(false, true) {
		fail(w, http.StatusConflict, errors.New("voice setup is already recording"))
		return
	}
	cancelEnroll.Store(false)
	// Load the speaker model while the person reads.
	type loaded struct {
		emb voice.Embedder
		err error
	}
	model := make(chan loaded, 1)
	go func() {
		emb, err := a.daemon.VoiceEmbedder()
		model <- loaded{emb, err}
	}()
	mic, err := audio.OpenMic(req.Device)
	if err != nil {
		enrolling.Store(false)
		fail(w, http.StatusBadRequest, err)
		return
	}
	go func() {
		defer enrolling.Store(false)
		publish := func(data map[string]any) { a.events.publish(Event{Type: "voice", Data: data}) }
		samples := make([]float32, 0, enrollSeconds*audio.SampleRate)
		block := make([]float32, audio.SampleRate/20)
		start := time.Now()
		for len(samples) < enrollSeconds*audio.SampleRate {
			if cancelEnroll.Load() {
				mic.Close()
				publish(map[string]any{"cancelled": true})
				return
			}
			if err := mic.Read(block); err != nil {
				mic.Close()
				publish(map[string]any{"error": err.Error()})
				return
			}
			samples = append(samples, block...)
			publish(map[string]any{"level": audio.SpeechLevel(audio.RMS(block)),
				"progress": time.Since(start).Seconds() / enrollSeconds})
		}
		mic.Close()
		publish(map[string]any{"processing": true})
		m := <-model
		if m.err != nil {
			publish(map[string]any{"error": "speaker model unavailable: " + m.err.Error(), "models": true})
			return
		}
		p, err := voice.Enroll(m.emb, samples, a.cfg().Meeting.EmbeddingModel, micName(req.Device))
		if err == nil {
			err = p.Save(paths.VoiceProfile())
		}
		if err != nil {
			publish(map[string]any{"error": err.Error()})
			return
		}
		a.log.Printf("voice set up: %d clips, similarity %v", len(p.Self), p.Self)
		publish(map[string]any{"done": true, "created": float64(p.Created.Unix())})
	}()
	writeJSON(w, 200, map[string]any{"ok": true, "seconds": enrollSeconds})
}

func (a *App) apiCancelVoice(w http.ResponseWriter, r *http.Request) {
	cancelEnroll.Store(true)
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// micName names the microphone a recording used: the chosen device, or
// the system default at the time, so Settings can notice a later change.
func micName(device string) string {
	if device != "" {
		return device
	}
	devs, _ := audio.InputDevices()
	for _, d := range devs {
		if d.IsDefault {
			return d.Name
		}
	}
	return ""
}
