//go:build linux

package main

import (
	"fmt"
	"os"
	"sync/atomic"
	"time"

	so "github.com/k2-fsa/sherpa-onnx-go/sherpa_onnx"

	"gitlab.com/integral-inference/dictatr/internal/audio"
	"gitlab.com/integral-inference/dictatr/internal/speech"
	"gitlab.com/integral-inference/dictatr/internal/transcript"
)

const rate = 16000

// clips reads every item's audio. A stop delay appends that many seconds
// of the recording's own end, as asrlab's stream mode does: Stop 0.3 s
// after the speech, in the room's tone.
func clips(items []item, stopDelay float64) [][]float32 {
	out := make([][]float32, len(items))
	for i, it := range items {
		s, _, err := audio.ReadWAV(it.Wav)
		if err != nil {
			panic(err)
		}
		n := int(stopDelay * rate)
		out[i] = append(s, s[len(s)-n:]...)
	}
	return out
}

// passes runs one(clip) over every item repeat times, round robin, and
// keeps each item's first hypothesis and median latency. busy and cpu are
// per pass.
func passes(items []item, audio [][]float32, repeat int, one func([]float32) (string, float64)) result {
	var res result
	lat := make([][]float64, len(items))
	hyps := make([]string, len(items))
	cpu0 := cpuTime()
	for r := range repeat {
		for i, s := range audio {
			h, l := one(s)
			lat[i] = append(lat[i], l)
			if r == 0 {
				hyps[i] = h
			}
		}
	}
	res.cpu = (cpuTime() - cpu0) / float64(repeat)
	for i, it := range items {
		res.records = append(res.records, record{Wav: it.Wav, Ref: it.ref(), Hyp: hyps[i],
			Seconds: float64(len(audio[i])) / rate, Latency: median(lat[i])})
	}
	return res
}

// oracle decodes each item whole, the way a non-streaming engine turns a
// recording into text after release. The run's first decode, on cold
// kernels and buffers, is timed apart.
func oracle(e engine, items []item, repeat int) result {
	audio := clips(items, 0)
	t0 := time.Now()
	if _, err := e.Recognize(audio[0]); err != nil {
		panic(err)
	}
	first := time.Since(t0).Seconds()
	res := passes(items, audio, repeat, func(s []float32) (string, float64) {
		t := time.Now()
		toks, err := e.Recognize(s)
		if err != nil {
			panic(err)
		}
		return transcript.Text(toks), time.Since(t).Seconds()
	})
	res.first = first
	for _, r := range res.records {
		res.busy += r.Latency
	}
	return res
}

// pace sleeps until block i of 100 ms is due at speed x real time (never
// at speed 0) and reports how late it is.
type pace struct {
	start time.Time
	speed float64
}

func (p pace) wait(i int) time.Duration {
	if p.speed <= 0 {
		return 0
	}
	due := p.start.Add(time.Duration(float64(i) * float64(100*time.Millisecond) / p.speed))
	time.Sleep(time.Until(due))
	return time.Since(due)
}

// stream drives dictatr's transcript.Stream with the engine as its decoder,
// as asrlab's stream mode does (VAD endpoints, long pauses, Stop 0.3 s
// after the audio, paced at speed x real time), and times Finish: the
// production release-to-text. A non-nil preview is fed every block, as the
// daemon feeds its live recognizer, and flushed at Stop before Finish
// (inside the timed span), so the two recognizers' thread pools compete
// as they do in the daemon.
func stream(e engine, items []item, speed float64, repeat int, opts transcript.Options, preview *speech.Streaming) result {
	vadModel := os.ExpandEnv("$HOME/.local/share/dictatr/models/silero_vad_v5.onnx")
	var decoded, busyNs atomic.Int64
	var inflight atomic.Int32
	dec := func(s []float32) ([]transcript.Token, error) {
		inflight.Add(1)
		defer inflight.Add(-1)
		decoded.Add(int64(len(s)))
		t := time.Now()
		defer func() { busyNs.Add(int64(time.Since(t))) }()
		return e.Recognize(s)
	}
	audio := clips(items, 0.3)
	t0 := time.Now()
	if _, err := e.Recognize(audio[0][:min(len(audio[0]), 5*rate)]); err != nil {
		panic(err)
	}
	first := time.Since(t0).Seconds()
	// settle waits for any decode a block triggered, as if the recognizer
	// were infinitely fast (speed 0).
	settle := func() {
		if speed > 0 {
			return
		}
		time.Sleep(300 * time.Microsecond)
		for inflight.Load() > 0 {
			time.Sleep(200 * time.Microsecond)
		}
	}
	res := passes(items, audio, repeat, func(all []float32) (string, float64) {
		cfg := so.VadModelConfig{SileroVad: so.SileroVadModelConfig{Model: vadModel, Threshold: 0.5,
			MinSilenceDuration: 0.5, MinSpeechDuration: 0.25, WindowSize: 512, MaxSpeechDuration: 20},
			SampleRate: rate, NumThreads: 1, Provider: "cpu"}
		vad := so.NewVoiceActivityDetector(&cfg, 30)
		defer so.DeleteVoiceActivityDetector(vad)
		s := transcript.New(dec, opts)
		quiet, long := 0, false
		if preview != nil {
			preview.NewStream()
		}
		p := pace{time.Now(), speed}
		for pos := 0; pos+1600 <= len(all); pos += 1600 {
			p.wait(pos / 1600)
			blk := all[pos : pos+1600]
			for i := 0; i < len(blk); i += 512 {
				vad.AcceptWaveform(blk[i:min(i+512, len(blk))])
			}
			sp := vad.IsSpeech()
			s.Append(blk, sp)
			if preview != nil {
				preview.Accept(blk)
			}
			settle()
			if sp {
				quiet, long = 0, false
			} else if quiet++; !long && quiet >= 15 {
				s.Pause(true)
				long = true
			}
			popped := false
			for !vad.IsEmpty() {
				popped = popped || len(vad.Front().Samples) >= 8000
				vad.Pop()
			}
			if popped {
				s.Pause(false)
			}
			settle()
		}
		t := time.Now()
		if preview != nil {
			preview.Finalize(1.0) // the daemon's turn.tail_s
		}
		toks, err := s.Finish()
		if err != nil {
			panic(err)
		}
		return transcript.Text(toks), time.Since(t).Seconds()
	})
	res.first = first
	res.busy = time.Duration(busyNs.Load()).Seconds() / float64(repeat)
	var sec float64
	for _, r := range res.records {
		sec += r.Seconds
	}
	res.note = fmt.Sprintf("decoded/audio=%.2f", float64(decoded.Load())/rate/sec/float64(repeat))
	return res
}

// native feeds each item to the engine's own stream in 100 ms blocks,
// paced at speed x real time, then times Finish from the end of input. A
// stream that cannot keep up shows as lag: how late a block went in.
func native(st streamer, items []item, speed float64, repeat int) result {
	// Warm up the way Hex probes a stream: one second of silence.
	t0 := time.Now()
	if err := st.Begin(); err != nil {
		panic(err)
	}
	if err := st.Feed(make([]float32, rate)); err != nil {
		panic(err)
	}
	if _, err := st.Finish(); err != nil {
		panic(err)
	}
	first := time.Since(t0).Seconds()
	var busy float64
	var lags []float64
	res := passes(items, clips(items, 0.3), repeat, func(all []float32) (string, float64) {
		if err := st.Begin(); err != nil {
			panic(err)
		}
		p := pace{time.Now(), speed}
		var lag time.Duration
		for pos := 0; pos < len(all); pos += 1600 {
			lag = max(lag, p.wait(pos/1600))
			t := time.Now()
			if err := st.Feed(all[pos:min(pos+1600, len(all))]); err != nil {
				panic(err)
			}
			busy += time.Since(t).Seconds()
		}
		t := time.Now()
		text, err := st.Finish()
		if err != nil {
			panic(err)
		}
		lat := time.Since(t).Seconds()
		busy += lat
		lags = append(lags, lag.Seconds())
		return text, lat
	})
	res.first = first
	res.busy = busy / float64(repeat)
	if speed > 0 {
		res.note = "feed lag behind real time " + quantiles(lags)
	}
	return res
}
