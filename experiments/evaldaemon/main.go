// Command evaldaemon replays synthetic dictations through the real daemon
// and engines (manual start/stop, no paste) and reports WER, words dropped,
// latency and, for items without a reference, any session or text the
// daemon produced (see experiments/README.md).
//
// With -press-offset or -release-offset it places the press and release
// relative to each recording's speech onset and end instead, the way a
// key is pressed a little late or let go a little early, and also reports
// how often the first and last two reference words survive.
package main

import (
	"bufio"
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

// dictation is a manifest item: the dictation sets name the transcript
// "reference", the FLEURS utterance set "raw".
type dictation struct {
	Wav       string  `json:"wav"`
	Reference string  `json:"reference"`
	Raw       string  `json:"raw"`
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

// at is the wall time a paced block boundary plus offset seconds of audio
// would be captured: blocks are delivered once fully recorded, so a
// release inside block k arrives while block k is still being recorded.
func (s *source) at(offset float64) time.Time {
	if s.start.IsZero() || s.speed <= 0 {
		return time.Now()
	}
	return s.start.Add(time.Duration(offset / s.speed * float64(time.Second)))
}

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
// into hyp at minimum edit distance, and which reference words were
// recognized exactly.
func align(ref, hyp []string) (sub, del, ins int, hit []bool) {
	n, m := len(ref), len(hyp)
	cost := make([][]int, n+1)
	for i := range cost {
		cost[i] = make([]int, m+1)
		cost[i][0] = i
	}
	for j := 0; j <= m; j++ {
		cost[0][j] = j
	}
	for i := 1; i <= n; i++ {
		for j := 1; j <= m; j++ {
			c := cost[i-1][j-1]
			if ref[i-1] != hyp[j-1] {
				c++
			}
			cost[i][j] = min(c, cost[i-1][j]+1, cost[i][j-1]+1)
		}
	}
	hit = make([]bool, n)
	for i, j := n, m; i > 0 || j > 0; {
		switch {
		case i > 0 && j > 0 && ref[i-1] == hyp[j-1] && cost[i][j] == cost[i-1][j-1]:
			hit[i-1] = true
			i, j = i-1, j-1
		case i > 0 && j > 0 && cost[i][j] == cost[i-1][j-1]+1:
			sub++
			i, j = i-1, j-1
		case i > 0 && cost[i][j] == cost[i-1][j]+1:
			del++
			i--
		default:
			ins++
			j--
		}
	}
	return
}

// edgeHits counts the recognized words among the first and the last two
// reference words (one each for a one-word reference).
func edgeHits(hit []bool) (first, last, n int) {
	n = min(2, len(hit))
	for i := range n {
		if hit[i] {
			first++
		}
		if hit[len(hit)-1-i] {
			last++
		}
	}
	return
}

// speechSpan finds the first and last speech in a recording: 10 ms frames
// at least a quarter of the way (in dB) from the room floor (10th
// percentile) to the loud speech (99th percentile), in runs of 30 ms or
// more.
func speechSpan(samples []float32) (onset, end float64) {
	const frame = audio.SampleRate / 100
	var db []float64
	for i := 0; i+frame <= len(samples); i += frame {
		db = append(db, 20*math.Log10(audio.RMS(samples[i:i+frame])+1e-9))
	}
	sorted := slices.Clone(db)
	slices.Sort(sorted)
	floor, peak := sorted[len(sorted)/10], sorted[len(sorted)*99/100]
	thr := floor + math.Max(6, (peak-floor)/4)
	first, last, run := -1, -1, 0
	for i, v := range db {
		if v < thr {
			run = 0
			continue
		}
		if run++; run >= 3 {
			if first < 0 {
				first = i - 2
			}
			last = i
		}
	}
	if first < 0 {
		return 0, float64(len(samples)) / audio.SampleRate
	}
	return float64(first) / 100, float64(last+1) / 100
}

// roomTone is the recording's quietest 100 ms, repeated as the room a
// microphone hears before the press and after the recording.
func roomTone(samples []float32, n int) []float32 {
	quiet, best := samples[:min(1600, len(samples))], math.Inf(1)
	for i := 0; i+1600 <= len(samples); i += 800 {
		if r := audio.RMS(samples[i : i+1600]); r < best {
			quiet, best = samples[i:i+1600], r
		}
	}
	out := make([]float32, n)
	for i := range out {
		out[i] = quiet[i%len(quiet)]
	}
	return out
}

func loadavg() string {
	b, _ := os.ReadFile("/proc/loadavg")
	f := strings.Fields(string(b))
	if len(f) < 3 {
		return "?"
	}
	return strings.Join(f[:3], " ")
}

func pct(xs []float64, p int) float64 {
	if len(xs) == 0 {
		return math.NaN()
	}
	s := slices.Clone(xs)
	slices.Sort(s)
	return s[min(len(s)-1, len(s)*p/100)]
}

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
	Latency float64 `json:"latency"`           // Stop (release) to paste
	Seconds float64 `json:"seconds"`
	// Edge mode: speech onset and end in the recording, press and release
	// relative to the recording, and recognized words among the first and
	// last two of the reference (of EdgeN each).
	Onset    float64 `json:"onset,omitempty"`
	End      float64 `json:"end,omitempty"`
	Press    float64 `json:"press,omitempty"`
	Release  float64 `json:"release,omitempty"`
	FirstHit int     `json:"first_hit"`
	LastHit  int     `json:"last_hit"`
	EdgeN    int     `json:"edge_n"`
}

// compare prints paired differences against an earlier run's results.
func compare(path string, results []result) {
	f, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	base := map[string]result{}
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		var r result
		if err := json.Unmarshal(sc.Bytes(), &r); err != nil {
			panic(err)
		}
		base[r.Wav] = r
	}
	var dLat []float64
	dErr, n := 0, 0
	for _, r := range results {
		b, ok := base[r.Wav]
		if !ok || r.Words == 0 {
			continue
		}
		n++
		dErr += r.Errors - b.Errors
		if r.Pasted && b.Pasted {
			dLat = append(dLat, r.Latency-b.Latency)
		}
	}
	fmt.Printf("VS %s n=%d errors%+d latency-delta p50=%+.3fs p90=%+.3fs\n", path, n, dErr, pct(dLat, 50), pct(dLat, 90))
}

func main() {
	manifest := flag.String("manifest", "data/dictation-bench/dict/manifest.json", "")
	models := flag.String("models", os.ExpandEnv("$HOME/.local/share/dictatr/models"), "")
	speed := flag.Float64("speed", 0, "pace dictation audio at this multiple of real time (0 = unpaced)")
	limit := flag.Int("n", 0, "dictations (0 = all)")
	tail := flag.Float64("tail", 0.3, "seconds between the end of the audio and Stop (without edge offsets)")
	gap := flag.Float64("gap", 1, "seconds of digital silence between dictations (unpaced); Silero takes several seconds of quiet to forget a loud sound")
	out := flag.String("out", "", "write per-dictation JSON lines here")
	logPath := flag.String("log", "/tmp/evaldaemon.log", "")
	threshold := flag.Float64("threshold", 0, "vad.threshold (0 = the default)")
	pressOffset := flag.Float64("press-offset", 0.5, "edge mode: seconds the press comes before speech onset (negative = after speech started)")
	releaseOffset := flag.Float64("release-offset", 0.5, "edge mode: seconds the release comes after speech end (negative = before speech ended)")
	preRoll := flag.Float64("pre-roll", -1, "audio.pre_roll in seconds (negative = the default)")
	releaseTail := flag.Float64("release-tail", -1, "audio.release_tail in seconds (negative = the default)")
	baseline := flag.String("baseline", "", "an earlier -out file: print paired error and latency differences")
	flag.Parse()
	edges := false
	flag.Visit(func(f *flag.Flag) { edges = edges || f.Name == "press-offset" || f.Name == "release-offset" })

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
	if *preRoll >= 0 {
		cfg.Audio.PreRoll = *preRoll
	}
	if *releaseTail >= 0 {
		cfg.Audio.ReleaseTail = *releaseTail
	}
	cfg.Dictation.KeepHistory = false
	if v := os.Getenv("EVAL_VOCAB"); v != "" {
		cfg.Polish.CustomWords = v
	}
	if v := os.Getenv("EVAL_WORDS"); v != "" {
		cfg.Polish.Words = v // known words matched by sound (words.json format)
	}
	if g := os.Getenv("EVAL_GGUF"); g != "" {
		cfg.ASR.Engine = config.EngineVulkan
		cfg.ASR.FinalGGUF = g
	}
	if err := cfg.Validate(); err != nil {
		panic(err)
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
	var results []result
	var stopAt time.Time
	silence := func(n int) {
		for range n {
			src.blocks = append(src.blocks, make([]float32, 1600))
		}
	}
	gapBlocks := int(math.Round(*gap * 10))
	silence(gapBlocks)
	for i, dc := range dicts {
		samples, _, err := audio.ReadWAV(dc.Wav)
		if err != nil {
			panic(err)
		}
		dc := dc
		if dc.Reference == "" {
			dc.Reference = dc.Raw
		}
		r0 := result{Wav: dc.Wav, Ref: dc.Reference, Seconds: dc.Seconds}
		if !edges {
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
		} else {
			// The track is room tone, the recording and room tone again. The
			// press and release land inside the blocks that contain them, at
			// a phase that varies by item but not with the offsets, so
			// every condition sees the same audio around each edge.
			onset, end := speechSpan(samples)
			lead := 1.5 + math.Mod(float64(i)*0.0371, 0.1)
			press := lead + onset - *pressOffset
			release := lead + end + *releaseOffset
			trackEnd := math.Max(lead+float64(len(samples))/audio.SampleRate, release) + 0.8
			track := roomTone(samples, int(trackEnd*audio.SampleRate))
			copy(track[int(lead*audio.SampleRate):], samples)
			pk, rk := int(press*10), int(release*10)
			if pk < 7 || rk <= pk {
				panic(fmt.Sprintf("%s: press %.2fs release %.2fs leave no session", dc.Wav, press, release))
			}
			r0.Onset, r0.End, r0.Press, r0.Release = onset, end, press-lead, release-lead
			base := len(src.blocks)
			for k := 0; k*1600 < len(track); k++ {
				b := make([]float32, 1600)
				copy(b, track[k*1600:min((k+1)*1600, len(track))])
				src.paced[base+k] = k >= pk-1
				src.blocks = append(src.blocks, b)
			}
			src.hooks[base+pk] = func() {
				logger.Printf("=== %s", dc.Wav)
				turns.take()
				d.Send("push")
			}
			phase := release - float64(rk)/10
			src.hooks[base+rk] = func() {
				stopAt = src.at(phase)
				d.Send("push")
			}
		}
		src.hooks[len(src.blocks)] = func() {
			r := r0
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
			var hit []bool
			r.Sub, r.Del, r.Ins, hit = align(ref, hyp)
			r.Errors, r.Words = r.Sub+r.Del+r.Ins, len(ref)
			r.FirstHit, r.LastHit, r.EdgeN = edgeHits(hit)
			results = append(results, r)
			if r.Words > 0 {
				fmt.Printf("%s wer=%5.1f%% del=%d first=%d/%d last=%d/%d pasted=%v latency=%.2fs\n", filepath.Base(dc.Wav),
					100*float64(r.Errors)/float64(r.Words), r.Del, r.FirstHit, r.EdgeN, r.LastHit, r.EdgeN, r.Pasted, r.Latency)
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
	var errs, words, del, missed, speech, falseSessions, pastedSilence, ghostWords, first, last, edgeN int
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
		first += r.FirstHit
		last += r.LastHit
		edgeN += r.EdgeN
		if !r.Pasted {
			missed++
			continue
		}
		lat = append(lat, r.Latency)
	}
	fmt.Printf("TOTAL threshold=%.2f pre_roll=%.2f release_tail=%.2f load=%s..%s wall=%v\n", cfg.VAD.Threshold,
		cfg.Audio.PreRoll, cfg.Audio.ReleaseTail, load0, loadavg(), time.Since(t0).Round(time.Second))
	if edges {
		fmt.Printf("EDGES press-offset=%.2f release-offset=%.2f\n", *pressOffset, *releaseOffset)
	}
	if speech > 0 {
		fmt.Printf("SPEECH n=%d WER=%.2f%% (%d/%d) deleted=%d nothing-pasted=%d first2=%.1f%% (%d/%d) last2=%.1f%% (%d/%d)", speech,
			100*float64(errs)/float64(words), errs, words, del, missed,
			100*float64(first)/float64(edgeN), first, edgeN, 100*float64(last)/float64(edgeN), last, edgeN)
		if len(lat) > 0 {
			fmt.Printf(" latency p50=%.2fs p90=%.2fs max=%.2fs", pct(lat, 50), pct(lat, 90), pct(lat, 100))
		}
		fmt.Println()
	}
	if n := len(results) - speech; n > 0 {
		fmt.Printf("NONSPEECH n=%d sessions-with-turns=%d pasted=%d words=%d\n", n, falseSessions, pastedSilence, ghostWords)
	}
	if *baseline != "" {
		compare(*baseline, results)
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
