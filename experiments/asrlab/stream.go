package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sync/atomic"
	"time"

	so "github.com/k2-fsa/sherpa-onnx-go/sherpa_onnx"

	"gitlab.com/integral-inference/dictatr/internal/audio"
	"gitlab.com/integral-inference/dictatr/internal/speech"
	"gitlab.com/integral-inference/dictatr/internal/transcript"
)

// streamEval drives the production transcript.Stream the way the daemon
// does (VAD endpoints, long pauses, Stop 0.3 s after the audio), paced at
// speed x real time, and reports WER, decode volume and Finish latency.
func streamEval(dir, manifest string, speed float64, limit int, opts transcript.Options) {
	var items []struct {
		Wav       string `json:"wav"`
		Reference string `json:"reference"`
	}
	data, err := os.ReadFile(manifest)
	if err != nil {
		panic(err)
	}
	if err := json.Unmarshal(data, &items); err != nil {
		panic(err)
	}
	if limit > 0 && limit < len(items) {
		items = items[:limit]
	}
	rec, err := speech.NewOfflineWith(dir, engineOpts)
	if err != nil {
		panic(err)
	}
	vadModel := os.ExpandEnv("$HOME/.local/share/dictatr/models/silero_vad_v5.onnx")
	var decoded atomic.Int64
	var inflight atomic.Int32
	level := leveler()
	dec := func(s []float32) ([]transcript.Token, error) {
		inflight.Add(1)
		defer inflight.Add(-1)
		decoded.Add(int64(len(s)))
		toks, err := rec.Recognize(level(s))
		out := make([]transcript.Token, len(toks))
		for i, t := range toks {
			out[i] = transcript.Token{Text: t.Text, Start: t.Start}
		}
		if os.Getenv("DEBUG") != "" {
			fmt.Printf("    window %.2fs: %s\n", float64(len(s))/16000, transcript.Text(out))
		}
		return out, err
	}
	threshold := 0.5
	if v := os.Getenv("THRESHOLD"); v != "" {
		fmt.Sscanf(v, "%g", &threshold)
	}
	var errs, words, gated int
	var audioSec float64
	var lat []float64
	for _, it := range items {
		all, _, err := audio.ReadWAV(it.Wav)
		if err != nil {
			panic(err)
		}
		all = append(all, all[len(all)-4800:]...) // Stop 0.3 s later, in the room's own tone
		cfg := so.VadModelConfig{SileroVad: so.SileroVadModelConfig{Model: vadModel, Threshold: float32(threshold),
			MinSilenceDuration: 0.5, MinSpeechDuration: 0.25, WindowSize: 512, MaxSpeechDuration: 20},
			SampleRate: 16000, NumThreads: 1, Provider: "cpu"}
		vad := so.NewVoiceActivityDetector(&cfg, 30)
		s := transcript.New(dec, opts)
		quiet, long := 0, false
		// turns counts what the daemon would commit: VAD segments of at
		// least 0.5 s, and speech still open at Stop.
		turns, open := 0, false
		step := time.Duration(0)
		if speed > 0 {
			step = time.Duration(float64(100*time.Millisecond) / speed)
		}
		next := time.Now()
		// settle waits for any decode a block triggered, as if the
		// recognizer were infinitely fast (speed 0).
		settle := func() {
			if speed > 0 {
				return
			}
			time.Sleep(2 * time.Millisecond) // under load the decode may not have started yet
			for inflight.Load() > 0 {
				time.Sleep(200 * time.Microsecond)
			}
		}
		for pos := 0; pos+1600 <= len(all); pos += 1600 {
			time.Sleep(time.Until(next))
			next = next.Add(step)
			blk := all[pos : pos+1600]
			for i := 0; i < len(blk); i += 512 {
				vad.AcceptWaveform(blk[i:min(i+512, len(blk))])
			}
			sp := vad.IsSpeech()
			open = open || sp
			s.Append(blk, sp)
			settle()
			if sp {
				quiet, long = 0, false
			} else if quiet++; !long && quiet >= 15 {
				s.Pause(true)
				long = true
			}
			popped, ended := false, false
			for !vad.IsEmpty() {
				popped = popped || len(vad.Front().Samples) >= 8000
				ended = true
				vad.Pop()
			}
			if popped {
				s.Pause(false)
				turns++
			}
			if ended && !vad.IsSpeech() {
				open = false
			}
			settle()
		}
		t0 := time.Now()
		before := decoded.Load()
		toks, err := s.Finish()
		if err != nil {
			panic(err)
		}
		lat = append(lat, time.Since(t0).Seconds())
		finalWin := float64(decoded.Load()-before) / 16000
		so.DeleteVoiceActivityDetector(vad)
		hyp := transcript.Text(toks)
		if open {
			turns++
		}
		if turns == 0 {
			// The daemon cancels a session without a committed turn.
			hyp = ""
			gated++
		}
		writeHyp(it.Wav, it.Reference, hyp)
		e := editDistance(norm(it.Reference), norm(hyp))
		errs += e
		words += len(norm(it.Reference))
		audioSec += float64(len(all)) / 16000
		if os.Getenv("VERBOSE") != "" {
			fmt.Printf("%s %d/%d finish=%.2fs final-window=%.1fs\n  REF %s\n  HYP %s\n", it.Wav, e, len(norm(it.Reference)),
				lat[len(lat)-1], finalWin, it.Reference, hyp)
		}
	}
	for i := range lat {
		for j := i; j > 0 && lat[j] < lat[j-1]; j-- {
			lat[j], lat[j-1] = lat[j-1], lat[j]
		}
	}
	fmt.Printf("stream %+v threshold=%.2f n=%d WER=%.2f%% (%d/%d) no-turn=%d decoded/audio=%.2f finish p50=%.2fs p90=%.2fs max=%.2fs\n",
		opts, threshold, len(items), 100*float64(errs)/float64(words), errs, words, gated, float64(decoded.Load())/16000/audioSec,
		lat[len(lat)/2], lat[len(lat)*9/10], lat[len(lat)-1])
	_ = strings.TrimSpace
}
