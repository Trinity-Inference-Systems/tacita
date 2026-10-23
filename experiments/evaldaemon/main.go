// Command evaldaemon replays synthetic dictations through the real daemon
// and engines (manual start/stop, no paste) and reports WER and latency
// (see experiments/README.md).
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"gitlab.com/integral-inference/dictatr/internal/audio"
	"gitlab.com/integral-inference/dictatr/internal/config"
	"gitlab.com/integral-inference/dictatr/internal/daemon"
	"gitlab.com/integral-inference/dictatr/internal/history"
	"gitlab.com/integral-inference/dictatr/internal/insert"
	"gitlab.com/integral-inference/dictatr/internal/recovery"
)

type nopOverlay struct{}

func (nopOverlay) State(string)                   {}
func (nopOverlay) SessionOpen(string)             {}
func (nopOverlay) SessionClose()                  {}
func (nopOverlay) Show(string, string)            {}
func (nopOverlay) Processing(string)              {}
func (nopOverlay) Preview(string)                 {}
func (nopOverlay) Level(float64)                  {}
func (nopOverlay) Result(daemon.Result)           {}
func (nopOverlay) Ready(bool)                     {}
func (nopOverlay) Clear()                         {}
func (nopOverlay) Play(string)                    {}
func (nopOverlay) Probe() string                  { return "editor|1" }
func (nopOverlay) Chord(string) string            { return "ctrl+v" }
func (nopOverlay) PasteBlocked() (string, string) { return "", "" }
func (nopOverlay) PasteHint() string              { return "Ctrl+V" }

type pasted struct {
	text string
	at   time.Time
}

type inserter struct{ ch chan pasted }

func (i inserter) Dictate(text string, _ insert.Request) insert.Result {
	i.ch <- pasted{text, time.Now()}
	return insert.Result{OK: true, Executed: true}
}
func (i inserter) CopyOnly(text string) insert.Result {
	i.ch <- pasted{text, time.Now()}
	return insert.Result{OK: true}
}

type dictation struct {
	Wav       string  `json:"wav"`
	Reference string  `json:"reference"`
	Seconds   float64 `json:"seconds"`
}

// step is one source block, optionally preceded by a hook.
type source struct {
	mu     sync.Mutex
	blocks [][]float32
	hooks  map[int]func()
	i      int
	paced  map[int]bool
	speed  float64
	start  time.Time
}

func (s *source) Read(dst []float32) error {
	if h := s.hooks[s.i]; h != nil {
		h()
	}
	if s.i >= len(s.blocks) {
		return io.EOF
	}
	if s.paced[s.i] && s.speed > 0 {
		if s.start.IsZero() {
			s.start = time.Now()
		}
		step := time.Duration(float64(100*time.Millisecond) / s.speed)
		time.Sleep(time.Until(s.start.Add(step)))
		s.start = s.start.Add(step)
	} else {
		s.start = time.Time{}
	}
	copy(dst, s.blocks[s.i])
	s.i++
	return nil
}
func (s *source) Close() error { return nil }

var punct = regexp.MustCompile(`[^\p{L}\p{N}' ]+`)

func norm(s string) []string {
	s = strings.ToLower(strings.ReplaceAll(s, "-", " "))
	s = punct.ReplaceAllString(s, " ")
	var out []string
	for _, w := range strings.Fields(s) {
		w = strings.Trim(w, "'")
		if w != "" {
			out = append(out, w)
		}
	}
	return out
}

func editDistance(a, b []string) int {
	prev := make([]int, len(b)+1)
	cur := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			c := 1
			if a[i-1] == b[j-1] {
				c = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+c)
		}
		prev, cur = cur, prev
	}
	return prev[len(b)]
}

func main() {
	manifest := flag.String("manifest", "data/dictation-bench/dict/manifest.json", "")
	models := flag.String("models", os.ExpandEnv("$HOME/.local/share/dictatr/models"), "")
	speed := flag.Float64("speed", 0, "pace dictation audio at this multiple of real time (0 = unpaced)")
	limit := flag.Int("n", 0, "dictations (0 = all)")
	tail := flag.Float64("tail", 0.3, "seconds between the end of the audio and Stop")
	out := flag.String("out", "", "write per-dictation JSON lines here")
	logPath := flag.String("log", "/tmp/evaldaemon.log", "")
	flag.Parse()

	tmp, err := os.MkdirTemp("", "evaldaemon-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(tmp)
	for _, k := range []string{"XDG_CONFIG_HOME", "XDG_DATA_HOME", "XDG_STATE_HOME", "XDG_CACHE_HOME", "XDG_RUNTIME_DIR"} {
		os.Setenv(k, filepath.Join(tmp, k))
	}
	var dicts []dictation
	data, err := os.ReadFile(*manifest)
	if err != nil {
		panic(err)
	}
	if err := json.Unmarshal(data, &dicts); err != nil {
		panic(err)
	}
	if *limit > 0 && *limit < len(dicts) {
		dicts = dicts[:*limit]
	}
	cfg := config.Default()
	abs := func(p string) string { return filepath.Join(*models, strings.TrimPrefix(p, "models/")) }
	cfg.VAD.Model = abs(cfg.VAD.Model)
	cfg.KWS.ModelDir = abs(cfg.KWS.ModelDir)
	cfg.ASR.Streaming = abs(cfg.ASR.Streaming)
	cfg.ASR.FinalEN = abs(cfg.ASR.FinalEN)
	cfg.Meeting.SegmentationModel = abs(cfg.Meeting.SegmentationModel)
	cfg.Meeting.EmbeddingModel = abs(cfg.Meeting.EmbeddingModel)
	cfg.KWS.Enabled = false
	cfg.Dictation.KeepHistory = false
	if v := os.Getenv("EVAL_VOCAB"); v != "" {
		cfg.Polish.CustomWords = v
	}

	logf, err := os.Create(*logPath)
	if err != nil {
		panic(err)
	}
	defer logf.Close()
	logger := log.New(logf, "", log.Lmicroseconds)
	rec, err := recovery.Open(filepath.Join(tmp, "recovery"), time.Hour)
	if err != nil {
		panic(err)
	}
	ins := inserter{ch: make(chan pasted, 4)}
	src := &source{hooks: map[int]func(){}, paced: map[int]bool{}, speed: *speed}
	var d *daemon.Daemon
	type result struct {
		Wav     string  `json:"wav"`
		Ref     string  `json:"ref"`
		Hyp     string  `json:"hyp"`
		Errors  int     `json:"errors"`
		Words   int     `json:"words"`
		Latency float64 `json:"latency"`
		Seconds float64 `json:"seconds"`
	}
	var results []result
	var stopAt time.Time
	silence := func(n int) {
		for range n {
			src.blocks = append(src.blocks, make([]float32, 1600))
		}
	}
	silence(10)
	for _, dc := range dicts {
		samples, _, err := audio.ReadWAV(dc.Wav)
		if err != nil {
			panic(err)
		}
		dc := dc
		// The room before the press and after the last word is the
		// recording's own tone, as a microphone would deliver it.
		lead, trail := samples[:1600], samples[len(samples)-1600:]
		for range 6 {
			src.blocks = append(src.blocks, append([]float32(nil), lead...))
		}
		src.hooks[len(src.blocks)] = func() { logger.Printf("=== %s", dc.Wav); d.Send("push") }
		for i := 0; i < len(samples); i += 1600 {
			b := make([]float32, 1600)
			copy(b, samples[i:min(i+1600, len(samples))])
			src.paced[len(src.blocks)] = true
			src.blocks = append(src.blocks, b)
		}
		for range int(math.Round(*tail * 10)) {
			src.paced[len(src.blocks)] = true
			src.blocks = append(src.blocks, append([]float32(nil), trail...))
		}
		src.hooks[len(src.blocks)] = func() {
			stopAt = time.Now()
			d.Send("push")
		}
		silence(1)
		src.hooks[len(src.blocks)] = func() {
			var p pasted
			select {
			case p = <-ins.ch:
			case <-time.After(120 * time.Second):
				p = pasted{text: "<TIMEOUT>", at: time.Now()}
			}
			ref, hyp := norm(dc.Reference), norm(p.text)
			r := result{Wav: dc.Wav, Ref: dc.Reference, Hyp: p.text, Errors: editDistance(ref, hyp),
				Words: len(ref), Latency: p.at.Sub(stopAt).Seconds(), Seconds: dc.Seconds}
			results = append(results, r)
			fmt.Printf("%s wer=%5.1f%% latency=%.2fs\n", filepath.Base(dc.Wav), 100*float64(r.Errors)/float64(r.Words), r.Latency)
			time.Sleep(200 * time.Millisecond)
		}
		silence(10)
	}
	d = daemon.New(daemon.Options{Config: cfg, Overlay: nopOverlay{}, Cues: nopOverlay{}, Focus: nopOverlay{},
		Inserter: ins, Recovery: rec, History: &history.Log{Path: filepath.Join(tmp, "h.jsonl")}, Log: logger,
		BuildEngines: daemon.BuildEngines, PersistentSource: true,
		OpenSource: func(*config.Config) (audio.Source, error) { return src, nil }})
	t0 := time.Now()
	if err := d.Run(context.Background()); err != nil {
		panic(err)
	}
	d.Close()
	var errs, words int
	var lat []float64
	for _, r := range results {
		errs += r.Errors
		words += r.Words
		lat = append(lat, r.Latency)
	}
	for i := range lat {
		for j := i; j > 0 && lat[j] < lat[j-1]; j-- {
			lat[j], lat[j-1] = lat[j-1], lat[j]
		}
	}
	if len(lat) > 0 {
		fmt.Printf("TOTAL n=%d WER=%.2f%% (%d/%d) latency p50=%.2fs p90=%.2fs max=%.2fs wall=%v\n", len(results),
			100*float64(errs)/float64(words), errs, words, lat[len(lat)/2], lat[len(lat)*9/10], lat[len(lat)-1],
			time.Since(t0).Round(time.Second))
	}
	if *out != "" {
		f, err := os.Create(*out)
		if err != nil {
			panic(err)
		}
		enc := json.NewEncoder(f)
		for _, r := range results {
			_ = enc.Encode(r)
		}
		f.Close()
	}
}
