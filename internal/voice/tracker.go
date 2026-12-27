package voice

import (
	"math"
	"sync"
)

const (
	sampleRate   = 16000
	frameSamples = sampleRate / 50 // 20 ms level frame
	// A voice check embeds the last 1.5 s every 0.5 s of speech: shorter
	// windows identify a voice poorly, longer ones blur turns. One check
	// costs about 15 ms on one core.
	windowSamples = sampleRate * 3 / 2
	hopSamples    = sampleRate / 2
	silenceDB     = -100
)

func dB(rms float64) float32 {
	if rms <= 1e-5 {
		return silenceDB
	}
	return float32(20 * math.Log10(rms))
}

func rms(x []float32) float64 {
	var s float64
	for _, v := range x {
		s += float64(v) * float64(v)
	}
	return math.Sqrt(s / float64(len(x)))
}

// frameLevels is the level of each whole 20 ms frame.
func frameLevels(samples []float32) []float32 {
	out := make([]float32, 0, len(samples)/frameSamples)
	for at := 0; at+frameSamples <= len(samples); at += frameSamples {
		out = append(out, dB(rms(samples[at:at+frameSamples])))
	}
	return out
}

// Window is one voice check: how much the audio from Start to End (seconds
// from the start of the session) sounds like the enrolled voice, and the
// share of it the VAD called speech. A check that is mostly pause says
// little about the voice.
type Window struct {
	Start, End float64
	Score      float32
	Speech     float32
}

// Session is what a Tracker measured over one dictation.
type Session struct {
	Levels  []float32 // dBFS of each 20 ms frame
	Windows []Window  // voice checks in time order; none without a profile
	Failed  int       // voice checks that could not be computed
}

// Tracker follows one dictation as it is captured. Add runs on the capture
// goroutine and never waits: voice checks run on the Tracker's own
// goroutine. Flush ends capture; Wait returns the measurements.
type Tracker struct {
	emb     Embedder
	profile *Profile

	levels     []float32
	speech     []bool    // VAD verdict for each level frame
	partial    []float32 // samples of an unfinished frame
	total      int64
	recent     []float32 // at least the last windowSamples samples
	sinceCheck int
	heard      bool // speech since the last check

	jobs    chan job
	done    chan struct{}
	inline  bool // Unpaced: checks run in Add
	mu      sync.Mutex
	windows []Window
	failed  int
}

type job struct {
	samples    []float32
	start, end float64
	speech     float32
}

// NewTracker starts tracking. Without an embedder or profile it measures
// levels only.
func NewTracker(emb Embedder, profile *Profile) *Tracker {
	t := &Tracker{emb: emb, profile: profile}
	if emb != nil && profile != nil {
		t.jobs = make(chan job, 8)
		t.done = make(chan struct{})
		go t.check(t.jobs)
	}
	return t
}

func (t *Tracker) check(jobs <-chan job) {
	defer close(t.done)
	for j := range jobs {
		t.run(j)
	}
}

func (t *Tracker) run(j job) {
	e, err := t.emb.Embed(j.samples)
	t.mu.Lock()
	defer t.mu.Unlock()
	if err != nil {
		t.failed++
		return
	}
	t.windows = append(t.windows, Window{Start: j.start, End: j.end, Score: t.profile.Similarity(e), Speech: j.speech})
}

// Unpaced makes Add run each check itself, for replaying recordings faster
// than real time: no check is skipped, as live none is when a check (about
// 15 ms) finishes well within a 100 ms block.
func (t *Tracker) Unpaced() { t.inline = true }

// Add records captured audio in the order the transcript receives it;
// speech is the VAD's verdict for it.
func (t *Tracker) Add(samples []float32, speech bool) {
	t.partial = append(t.partial, samples...)
	n := len(t.partial) / frameSamples * frameSamples
	for _, l := range frameLevels(t.partial[:n]) {
		t.levels = append(t.levels, l)
		t.speech = append(t.speech, speech)
	}
	t.partial = append(t.partial[:0], t.partial[n:]...)
	t.total += int64(len(samples))
	if t.jobs == nil {
		return
	}
	t.recent = append(t.recent, samples...)
	if len(t.recent) > 2*windowSamples {
		t.recent = append(t.recent[:0], t.recent[len(t.recent)-windowSamples:]...)
	}
	t.heard = t.heard || speech
	t.sinceCheck += len(samples)
	if t.sinceCheck >= hopSamples {
		if t.heard && len(t.recent) >= windowSamples {
			t.queue(windowSamples)
		}
		t.sinceCheck, t.heard = 0, speech
	}
}

// queue hands the last n samples to the checker; windows that are mostly
// pause are skipped (TitaNet embeddings on mostly-silence audio collapse
// toward room noise), and if the checker has fallen behind, the check is
// skipped rather than delaying capture.
func (t *Tracker) queue(n int) {
	end := float64(t.total) / sampleRate
	frames := min(len(t.speech), n/frameSamples)
	heard := 0
	for _, s := range t.speech[len(t.speech)-frames:] {
		if s {
			heard++
		}
	}
	speechFrac := float32(heard) / float32(max(frames, 1))
	if speechFrac < minWindowSpeech {
		return
	}
	j := job{samples: append([]float32(nil), t.recent[len(t.recent)-n:]...), start: end - float64(n)/sampleRate, end: end,
		speech: speechFrac}
	if t.inline {
		t.run(j)
		return
	}
	select {
	case t.jobs <- j:
	default:
	}
}

// Flush ends capture: speech since the last check gets a final check when
// enough audio has been captured for a reliable embedding. Call it once, on
// the capture goroutine.
func (t *Tracker) Flush() {
	if t.jobs == nil {
		return
	}
	if t.heard && len(t.recent) >= windowSamples {
		t.queue(windowSamples)
	}
	close(t.jobs)
	t.jobs = nil
}

// Wait returns the measurements once the last check is done (at most one
// check after Flush). Call it after Flush, from any goroutine.
func (t *Tracker) Wait() Session {
	if t.done != nil {
		<-t.done
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	return Session{Levels: t.levels, Windows: t.windows, Failed: t.failed}
}

// Close abandons the tracker; queued checks finish in the background.
func (t *Tracker) Close() {
	if t.jobs != nil {
		close(t.jobs)
		t.jobs = nil
	}
}
