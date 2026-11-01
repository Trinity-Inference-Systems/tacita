// Command evaldaemon replays synthetic dictations through the real daemon
// and engines (manual start/stop, no paste) and reports WER, words dropped,
// latency and, for items without a reference, any session or text the
// daemon produced (see experiments/README.md).
package main

import (
	"bytes"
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
	"slices"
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

// event is what the harness observes of a session's end: a paste, an
// overlay result message, or the session closing.
type event struct {
	kind, text string
	at         time.Time
}

type nopOverlay struct{ ch chan event }

func (nopOverlay) State(string)        {}
func (nopOverlay) SessionOpen(string)  {}
func (o nopOverlay) SessionClose()     { o.ch <- event{"close", "", time.Now()} }
func (nopOverlay) Show(string, string) {}
func (nopOverlay) Processing(string)   {}
func (nopOverlay) Preview(string)      {}
func (nopOverlay) Level(float64)       {}
func (o nopOverlay) Result(r daemon.Result) {
	o.ch <- event{"result", r.Text, time.Now()}
}
func (nopOverlay) Ready(bool)                     {}
func (nopOverlay) Clear()                         {}
func (nopOverlay) Play(string)                    {}
func (nopOverlay) Probe() string                  { return "editor|1" }
func (nopOverlay) Chord(string) string            { return "ctrl+v" }
func (nopOverlay) PasteBlocked() (string, string) { return "", "" }
func (nopOverlay) PasteHint() string              { return "Ctrl+V" }

type inserter struct{ ch chan event }

func (i inserter) Dictate(text string, _ insert.Request) insert.Result {
	i.ch <- event{"paste", text, time.Now()}
	return insert.Result{OK: true, Executed: true}
}
func (i inserter) CopyOnly(text string) insert.Result {
	i.ch <- event{"paste", text, time.Now()}
	return insert.Result{OK: true}
}

// turnLog counts the daemon's committed and discarded turns per dictation.
type turnLog struct {
	w                io.Writer
	mu               sync.Mutex
	turns, discarded int
}

func (t *turnLog) Write(p []byte) (int, error) {
	t.mu.Lock()
	if bytes.Contains(p, []byte("turn capture=")) {
		t.turns++
	}
	if bytes.Contains(p, []byte("turn without words")) {
		t.discarded++
	}
	t.mu.Unlock()
	return t.w.Write(p)
}

func (t *turnLog) take() (turns, discarded int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	turns, discarded = t.turns, t.discarded
	t.turns, t.discarded = 0, 0
	return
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

// align returns the substitutions, deletions and insertions turning ref
// into hyp at minimum edit distance.
func align(ref, hyp []string) (sub, del, ins int) {
	type cell struct{ cost, sub, del, ins int }
	prev := make([]cell, len(hyp)+1)
	cur := make([]cell, len(hyp)+1)
	for j := range prev {
		prev[j] = cell{cost: j, ins: j}
	}
	for i := 1; i <= len(ref); i++ {
		cur[0] = cell{cost: i, del: i}
		for j := 1; j <= len(hyp); j++ {
			best := prev[j-1]
			if ref[i-1] != hyp[j-1] {
				best.cost++
				best.sub++
			}
			if d := prev[j]; d.cost+1 < best.cost {
				best = d
				best.cost++
				best.del++
			}
			if n := cur[j-1]; n.cost+1 < best.cost {
				best = n
				best.cost++
				best.ins++
			}
			cur[j] = best
		}
		prev, cur = cur, prev
	}
	c := prev[len(hyp)]
	return c.sub, c.del, c.ins
}

func loadavg() string {
	b, _ := os.ReadFile("/proc/loadavg")
	f := strings.Fields(string(b))
	if len(f) < 3 {
		return "?"
	}
	return strings.Join(f[:3], " ")
}

func main() {
	manifest := flag.String("manifest", "data/dictation-bench/dict/manifest.json", "")
	models := flag.String("models", os.ExpandEnv("$HOME/.local/share/dictatr/models"), "")
	speed := flag.Float64("speed", 0, "pace dictation audio at this multiple of real time (0 = unpaced)")
	limit := flag.Int("n", 0, "dictations (0 = all)")
	tail := flag.Float64("tail", 0.3, "seconds between the end of the audio and Stop")
	gap := flag.Float64("gap", 1, "seconds of digital silence between dictations (unpaced); Silero takes several seconds of quiet to forget a loud sound")
	out := flag.String("out", "", "write per-dictation JSON lines here")
	logPath := flag.String("log", "/tmp/evaldaemon.log", "")
	threshold := flag.Float64("threshold", 0, "vad.threshold (0 = the default)")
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
	if *threshold > 0 {
		cfg.VAD.Threshold = *threshold
	}
	cfg.Dictation.KeepHistory = false
	if v := os.Getenv("EVAL_VOCAB"); v != "" {
		cfg.Polish.CustomWords = v
	}

	logf, err := os.Create(*logPath)
	if err != nil {
		panic(err)
	}
	defer logf.Close()
	turns := &turnLog{w: logf}
	logger := log.New(turns, "", log.Lmicroseconds)
	rec, err := recovery.Open(filepath.Join(tmp, "recovery"), time.Hour)
	if err != nil {
		panic(err)
	}
	events := make(chan event, 16)
	ins := inserter{ch: events}
	ui := nopOverlay{ch: events}
	src := &source{hooks: map[int]func(){}, paced: map[int]bool{}, speed: *speed}
	var d *daemon.Daemon
	type result struct {
		Wav     string  `json:"wav"`
		Ref     string  `json:"ref"`
		Hyp     string  `json:"hyp"`
		Errors  int     `json:"errors"`
		Sub     int     `json:"sub"`
		Del     int     `json:"del"`
		Ins     int     `json:"ins"`
		Words   int     `json:"words"`
		Pasted  bool    `json:"pasted"`
		Message string  `json:"message,omitempty"` // overlay result after Stop, e.g. "Didn't catch that"
		Turns   int     `json:"turns"`             // turns the VAD committed
		Dropped int     `json:"dropped"`           // of those, short turns discarded without words
		Latency float64 `json:"latency"`           // Stop to paste
		Seconds float64 `json:"seconds"`
	}
	var results []result
	var stopAt time.Time
	silence := func(n int) {
		for range n {
			src.blocks = append(src.blocks, make([]float32, 1600))
		}
	}
	gapBlocks := int(math.Round(*gap * 10))
	silence(gapBlocks)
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
		src.hooks[len(src.blocks)] = func() {
			logger.Printf("=== %s", dc.Wav)
			turns.take()
			d.Send("push")
		}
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
			r := result{Wav: dc.Wav, Ref: dc.Reference, Seconds: dc.Seconds}
			timeout := time.After(120 * time.Second)
		wait:
			for {
				select {
				case ev := <-events:
					switch {
					case ev.at.Before(stopAt):
					case ev.kind == "paste":
						r.Hyp, r.Pasted, r.Latency = ev.text, true, ev.at.Sub(stopAt).Seconds()
					case ev.kind == "result":
						r.Message = ev.text
					case ev.kind == "close":
						break wait
					}
				case <-timeout:
					r.Hyp = "<TIMEOUT>"
					break wait
				}
			}
			r.Turns, r.Dropped = turns.take()
			ref, hyp := norm(dc.Reference), norm(r.Hyp)
			r.Sub, r.Del, r.Ins = align(ref, hyp)
			r.Errors, r.Words = r.Sub+r.Del+r.Ins, len(ref)
			results = append(results, r)
			if r.Words > 0 {
				fmt.Printf("%s wer=%5.1f%% del=%d pasted=%v latency=%.2fs\n", filepath.Base(dc.Wav),
					100*float64(r.Errors)/float64(r.Words), r.Del, r.Pasted, r.Latency)
			} else {
				fmt.Printf("%s turns=%d dropped=%d pasted=%q message=%q\n", filepath.Base(dc.Wav), r.Turns, r.Dropped, r.Hyp, r.Message)
			}
			time.Sleep(200 * time.Millisecond)
		}
		silence(gapBlocks)
	}
	d = daemon.New(daemon.Options{Config: cfg, Overlay: ui, Cues: ui, Focus: ui,
		Inserter: ins, Recovery: rec, History: &history.Log{Path: filepath.Join(tmp, "h.jsonl")}, Log: logger,
		BuildEngines: daemon.BuildEngines, PersistentSource: true,
		OpenSource: func(*config.Config) (audio.Source, error) { return src, nil }})
	t0, load0 := time.Now(), loadavg()
	if err := d.Run(context.Background()); err != nil {
		panic(err)
	}
	d.Close()
	var errs, words, del, missed, speech, falseSessions, pastedSilence, ghostWords int
	var lat []float64
	for _, r := range results {
		if r.Words == 0 {
			if r.Turns > r.Dropped {
				falseSessions++
			}
			if r.Pasted {
				pastedSilence++
				ghostWords += r.Ins
			}
			continue
		}
		speech++
		errs += r.Errors
		words += r.Words
		del += r.Del
		if !r.Pasted {
			missed++
			continue
		}
		lat = append(lat, r.Latency)
	}
	slices.Sort(lat)
	fmt.Printf("TOTAL threshold=%.2f load=%s..%s wall=%v\n", cfg.VAD.Threshold, load0, loadavg(), time.Since(t0).Round(time.Second))
	if speech > 0 {
		fmt.Printf("SPEECH n=%d WER=%.2f%% (%d/%d) deleted=%d nothing-pasted=%d", speech,
			100*float64(errs)/float64(words), errs, words, del, missed)
		if len(lat) > 0 {
			fmt.Printf(" latency p50=%.2fs p90=%.2fs max=%.2fs", lat[len(lat)/2], lat[len(lat)*9/10], lat[len(lat)-1])
		}
		fmt.Println()
	}
	if n := len(results) - speech; n > 0 {
		fmt.Printf("NONSPEECH n=%d sessions-with-turns=%d pasted=%d words=%d\n", n, falseSessions, pastedSilence, ghostWords)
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
