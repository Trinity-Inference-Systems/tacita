package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	so "github.com/k2-fsa/sherpa-onnx-go/sherpa_onnx"

	"gitlab.com/integral-inference/dictatr/internal/audio"
)

// vadEval runs Silero with the daemon's settings over each WAV at each
// threshold and reports the speech it flags: the items in which it flags
// any, the items with a segment long enough to commit a turn (0.5 s), and
// the flagged seconds.
func vadEval(manifest, thresholds string) {
	var items []struct {
		Wav string `json:"wav"`
	}
	data, err := os.ReadFile(manifest)
	if err != nil {
		panic(err)
	}
	if err := json.Unmarshal(data, &items); err != nil {
		panic(err)
	}
	model := os.ExpandEnv("$HOME/.local/share/dictatr/models/silero_vad_v5.onnx")
	verbose := os.Getenv("VERBOSE") != ""
	for _, f := range strings.Split(thresholds, ",") {
		th, err := strconv.ParseFloat(f, 64)
		if err != nil {
			panic(err)
		}
		flagged, committing := 0, 0
		var seconds float64
		for _, it := range items {
			all, _, err := audio.ReadWAV(it.Wav)
			if err != nil {
				panic(err)
			}
			cfg := so.VadModelConfig{SileroVad: so.SileroVadModelConfig{Model: model, Threshold: float32(th),
				MinSilenceDuration: 0.5, MinSpeechDuration: 0.25, WindowSize: 512, MaxSpeechDuration: 20},
				SampleRate: 16000, NumThreads: 1, Provider: "cpu"}
			vad := so.NewVoiceActivityDetector(&cfg, 30)
			blocks, run, long := 0, 0, false
			// The daemon reads 0.1 s blocks and samples IsSpeech after each.
			for pos := 0; pos+1600 <= len(all); pos += 1600 {
				for i := 0; i < 1600; i += 512 {
					vad.AcceptWaveform(all[pos+i : min(pos+i+512, pos+1600)])
				}
				if vad.IsSpeech() {
					blocks++
					run++
				} else {
					run = 0
				}
				for !vad.IsEmpty() {
					long = long || len(vad.Front().Samples) >= 8000
					vad.Pop()
				}
			}
			long = long || run >= 5 // still speaking at Stop
			so.DeleteVoiceActivityDetector(vad)
			if blocks > 0 {
				flagged++
			}
			if long {
				committing++
			}
			seconds += float64(blocks) / 10
			if verbose && blocks > 0 {
				fmt.Printf("  %.2f %s speech=%.1fs commit=%v\n", th, filepath.Base(it.Wav), float64(blocks)/10, long)
			}
		}
		fmt.Printf("vad threshold=%.2f n=%d flagged=%d committing=%d speech=%.1fs\n", th, len(items), flagged, committing, seconds)
	}
}

// applyGain scales an oracle item in place by GAIN dB, if set.
func applyGain(s []float32) {
	v := os.Getenv("GAIN")
	if v == "" {
		return
	}
	db, err := strconv.ParseFloat(v, 64)
	if err != nil {
		panic(err)
	}
	g := float32(math.Pow(10, db/20))
	for i := range s {
		s[i] *= g
	}
}

// leveler returns the decode-window level normalization NORM selects:
// "prod" is the daemon's audio.Normalized; MODE:TARGET:CAP scales the
// statistic MODE (peak; p999, the 99.9th percentile of |x|; rms95, the 95th
// percentile of 20 ms RMS) to TARGET dBFS with at most CAP dB of gain and
// never attenuates; samples past full scale clip. Unset, windows are
// decoded as recorded.
func leveler() func([]float32) []float32 {
	v := os.Getenv("NORM")
	switch v {
	case "":
		return func(s []float32) []float32 { return s }
	case "prod":
		return audio.Normalized
	}
	var mode string
	var target, maxGain float64
	parts := strings.Split(v, ":")
	if len(parts) != 3 {
		panic("NORM=MODE:TARGET:CAP")
	}
	mode = parts[0]
	if _, err := fmt.Sscanf(parts[1]+" "+parts[2], "%g %g", &target, &maxGain); err != nil {
		panic(err)
	}
	return func(s []float32) []float32 {
		var level float64
		switch mode {
		case "peak":
			for _, x := range s {
				level = max(level, math.Abs(float64(x)))
			}
		case "p999":
			a := make([]float64, len(s))
			for i, x := range s {
				a[i] = math.Abs(float64(x))
			}
			slices.Sort(a)
			if len(a) > 0 {
				level = a[len(a)*999/1000]
			}
		case "rms95":
			var r []float64
			for i := 0; i+320 <= len(s); i += 320 {
				r = append(r, audio.RMS(s[i:i+320]))
			}
			slices.Sort(r)
			if len(r) > 0 {
				level = r[len(r)*95/100]
			}
		default:
			panic("unknown NORM mode " + mode)
		}
		gain := 1.0
		if level > 0 {
			gain = math.Min(math.Max(math.Pow(10, target/20)/level, 1), math.Pow(10, maxGain/20))
		}
		out := make([]float32, len(s))
		for i, x := range s {
			out[i] = float32(math.Max(-1, math.Min(1, float64(x)*gain)))
		}
		return out
	}
}
