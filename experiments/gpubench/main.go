//go:build linux

// Command gpubench measures transcribe.cpp (ggml on Vulkan or the CPU)
// against dictatr's sherpa-onnx int8 Parakeet recognizers on the dictation
// benchmark: accuracy, latency, CPU time and memory (see the GPU section of
// experiments/README.md). The transcribe.cpp engine needs -tags tcpp and a
// built libtranscribe; without the tag only the sherpa engine exists.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	"gitlab.com/integral-inference/dictatr/internal/audio"
	"gitlab.com/integral-inference/dictatr/internal/speech"
	"gitlab.com/integral-inference/dictatr/internal/transcript"
)

// engine decodes one window into timed tokens, as transcript.Stream's
// Decoder does.
type engine interface {
	Recognize(samples []float32) ([]transcript.Token, error)
	Close()
}

// streamer is an engine with its own incremental decoder: feed audio as it
// arrives, then finish once it ends.
type streamer interface {
	Begin() error
	Feed(samples []float32) error
	Finish() (string, error)
}

// openers builds an engine from a model path; tcpp.go adds "tcpp".
var openers = map[string]func(model, backend string, threads int) (engine, error){
	"sherpa": func(dir, _ string, threads int) (engine, error) {
		o, err := speech.NewOffline(dir, threads)
		if err != nil {
			return nil, err
		}
		return sherpa{o}, nil
	},
}

type sherpa struct{ *speech.Offline }

func (s sherpa) Recognize(samples []float32) ([]transcript.Token, error) {
	toks, err := s.Offline.Recognize(samples)
	out := make([]transcript.Token, len(toks))
	for i, t := range toks {
		out[i] = transcript.Token{Text: t.Text, Start: t.Start}
	}
	return out, err
}

// leveled applies the daemon's decode-window normalization
// (audio.Normalized) to everything the engine decodes.
type leveled struct{ engine }

func (l leveled) Recognize(samples []float32) ([]transcript.Token, error) {
	return l.engine.Recognize(audio.Normalized(samples))
}

type item struct {
	Wav       string `json:"wav"`
	Reference string `json:"reference"`
	Norm      string `json:"norm"` // FLEURS, as in asrlab's oracle mode
}

func (it item) ref() string {
	if it.Reference != "" {
		return it.Reference
	}
	return it.Norm
}

func loadManifest(path string, limit int) []item {
	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	var items []item
	if err := json.Unmarshal(data, &items); err != nil {
		panic(err)
	}
	if limit > 0 && limit < len(items) {
		items = items[:limit]
	}
	return items
}

// record is one decoded item; the files are read by eval/wer_normalized.py,
// which ignores the timing fields.
type record struct {
	Wav     string  `json:"wav"`
	Ref     string  `json:"ref"`
	Hyp     string  `json:"hyp"`
	Seconds float64 `json:"seconds"`
	// Latency is the median whole-clip decode (oracle) or the time from the
	// end of input to the final text (stream, native).
	Latency float64 `json:"latency"`
}

func quantiles(v []float64) string {
	if len(v) == 0 {
		return "n/a"
	}
	s := append([]float64(nil), v...)
	sort.Float64s(s)
	return fmt.Sprintf("p50=%.3fs p90=%.3fs max=%.3fs", s[len(s)/2], s[len(s)*9/10], s[len(s)-1])
}

func median(v []float64) float64 {
	s := append([]float64(nil), v...)
	sort.Float64s(s)
	return s[len(s)/2]
}

func main() {
	eng := flag.String("engine", "sherpa", "sherpa | tcpp")
	model := flag.String("model", os.ExpandEnv("$HOME/.local/share/dictatr/models/sherpa-onnx-nemo-parakeet-unified-en-0.6b-int8-non-streaming"), "sherpa model directory or GGUF file")
	backend := flag.String("backend", "vulkan", "tcpp: vulkan | cpu | auto")
	mode := flag.String("mode", "oracle", "oracle | stream | native")
	threads := flag.Int("threads", 4, "CPU threads (dictatr's default asr.threads is 4)")
	count := flag.Int("count", 0, "items to decode (0 = all)")
	repeat := flag.Int("repeat", 3, "passes over the items, round robin; each item's latency is the median")
	speed := flag.Float64("speed", 1, "stream, native: pace audio at this multiple of real time (0 = wait for each decode)")
	opts := flag.String("opts", "0,0,0,0,0", "stream: Context,MaxWindow,MinGap,PauseCut,StableTail as in asrlab (0 = production default)")
	left := flag.Int("left", 5600, "native: left context (ms)")
	chunk := flag.Int("chunk", 1040, "native: chunk (ms)")
	right := flag.Int("right", 1040, "native: right context (ms)")
	hyp := flag.String("hyp", "", "write each item's reference, hypothesis and latency here (JSON lines)")
	normalize := flag.Bool("norm", false, "oracle, stream: normalize each decode window's level as the daemon does (audio.Normalized)")
	flag.Parse()
	if flag.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: gpubench [flags] MANIFEST")
		os.Exit(2)
	}
	open, ok := openers[*eng]
	if !ok {
		fmt.Fprintf(os.Stderr, "engine %q not built in (tcpp needs -tags tcpp)\n", *eng)
		os.Exit(2)
	}
	var out *json.Encoder
	if *hyp != "" {
		f, err := os.Create(*hyp)
		if err != nil {
			panic(err)
		}
		defer f.Close()
		out = json.NewEncoder(f)
	}
	items := loadManifest(flag.Arg(0), *count)

	gpu := watchGPU()
	cpu0 := cpuTime()
	t0 := time.Now()
	e, err := open(*model, *backend, *threads)
	if err != nil {
		panic(err)
	}
	load := time.Since(t0)
	fmt.Printf("engine=%s model=%s threads=%d load=%.2fs rss-after-load=%s\n",
		*eng, *model, *threads, load.Seconds(), memStatus())

	raw := e // native streaming feeds its own stream, unnormalized
	if *normalize {
		e = leveled{e}
	}
	var res result
	switch *mode {
	case "oracle":
		res = oracle(e, items, *repeat)
	case "stream":
		var o transcript.Options
		if _, err := fmt.Sscanf(*opts, "%g,%g,%g,%g,%g", &o.Context, &o.MaxWindow, &o.MinGap, &o.PauseCut, &o.StableTail); err != nil {
			panic(err)
		}
		res = stream(e, items, *speed, *repeat, o)
	case "native":
		s, ok := raw.(interface {
			Streamer(left, chunk, right int) (streamer, error)
		})
		if !ok {
			panic(*eng + " has no native streaming")
		}
		st, err := s.Streamer(*left, *chunk, *right)
		if err != nil {
			panic(err)
		}
		res = native(st, items, *speed, *repeat)
	default:
		panic("unknown mode " + *mode)
	}
	cpu := cpuTime() - cpu0
	for _, r := range res.records {
		if out != nil {
			if err := out.Encode(r); err != nil {
				panic(err)
			}
		}
	}
	errs, words, audio := 0, 0, 0.0
	lat := make([]float64, len(res.records))
	for i, r := range res.records {
		ref := norm(r.Ref)
		errs += editDistance(ref, norm(r.Hyp))
		words += len(ref)
		audio += r.Seconds
		lat[i] = r.Latency
	}
	fmt.Printf("%s n=%d plainWER=%.2f%% (%d/%d) audio=%.1fs first=%.3fs latency %s rtf=%.4f\n",
		*mode, len(res.records), 100*float64(errs)/float64(words), errs, words, audio, res.first, quantiles(lat), res.busy/audio)
	fmt.Printf("cpu: %.1fs total, %.3f CPU-s per audio-s while decoding; %s; gpu peak %s\n",
		cpu, res.cpu/audio, memStatus(), gpu.peak())
	if res.note != "" {
		fmt.Println(strings.TrimSpace(res.note))
	}
	e.Close()
}

// result is one mode's outcome. busy is the wall time spent decoding (the
// RTF numerator), cpu the CPU time over the same span, first the first
// decode (cold graph and kernels).
type result struct {
	records []record
	first   float64
	busy    float64
	cpu     float64
	note    string
}
