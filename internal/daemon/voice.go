package daemon

import (
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"gitlab.com/integral-inference/dictatr/internal/paths"
	"gitlab.com/integral-inference/dictatr/internal/speech"
	"gitlab.com/integral-inference/dictatr/internal/transcript"
	"gitlab.com/integral-inference/dictatr/internal/voice"
)

// voiceModel holds the speaker model behind voice checks. It loads off the
// capture goroutine, only while a voice profile exists (about 100 MB), so a
// dictation never waits for it: the first one after setup may run on
// loudness and confidence alone.
type voiceModel struct {
	open func(model string) (voice.Embedder, error)
	log  Logger

	mu     sync.Mutex
	path   string
	emb    voice.Embedder
	err    error
	ready  chan struct{} // closed when the load of path finishes
	closed bool
}

func newVoiceModel(open func(string) (voice.Embedder, error), log Logger) *voiceModel {
	if open == nil {
		open = func(model string) (voice.Embedder, error) {
			e, err := speech.NewSpeakerEmbedder(model)
			if err != nil {
				return nil, err
			}
			return e, nil
		}
	}
	return &voiceModel{open: open, log: log}
}

// start begins loading model unless it is loaded or loading. Caller holds mu.
func (m *voiceModel) start(model string) chan struct{} {
	if m.path == model && m.ready != nil {
		return m.ready
	}
	m.releaseLocked()
	m.path, m.err = model, nil
	ready := make(chan struct{})
	m.ready = ready
	go func() {
		e, err := m.open(model)
		m.mu.Lock()
		defer m.mu.Unlock()
		defer close(ready)
		if m.closed || m.ready != ready {
			closeEmbedder(e)
			return
		}
		m.emb, m.err = e, err
		if err != nil {
			m.log.Printf("speaker model unavailable for voice checks (%v)", err)
		}
	}()
	return ready
}

// get returns the loaded model, or nil while it loads (starting the load).
func (m *voiceModel) get(model string) voice.Embedder {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return nil
	}
	m.start(model)
	if m.path == model && m.emb != nil {
		return m.emb
	}
	return nil
}

// wait loads model if needed and returns it.
func (m *voiceModel) wait(model string) (voice.Embedder, error) {
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return nil, errors.New("shutting down")
	}
	ready := m.start(model)
	m.mu.Unlock()
	<-ready
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.path != model {
		return nil, errors.New("speaker model changed while loading")
	}
	return m.emb, m.err
}

// release frees the model.
func (m *voiceModel) release() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.releaseLocked()
}

func (m *voiceModel) releaseLocked() {
	closeEmbedder(m.emb)
	m.emb, m.err, m.path, m.ready = nil, nil, "", nil
}

func (m *voiceModel) close() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.closed = true
	m.releaseLocked()
}

func closeEmbedder(e voice.Embedder) {
	if c, ok := e.(interface{ Close() }); ok {
		c.Close()
	}
}

// cachedProfile is the voice profile as last read from disk.
type cachedProfile struct {
	mod     time.Time
	size    int64
	profile *voice.Profile
	warned  bool // logged that it belongs to another speaker model
}

// voiceProfile returns the enrolled voice, rereading the file only when it
// changed. Loop only.
func (d *Daemon) voiceProfile() *voice.Profile {
	path := paths.VoiceProfile()
	info, err := os.Stat(path)
	if err != nil {
		d.profile = cachedProfile{}
		return nil
	}
	if info.ModTime().Equal(d.profile.mod) && info.Size() == d.profile.size {
		return d.profile.profile
	}
	p, err := voice.Load(path)
	if err != nil {
		d.log.Printf("voice profile ignored (%v)", err)
	}
	d.profile = cachedProfile{mod: info.ModTime(), size: info.Size(), profile: p}
	return p
}

// voiceModelPath is the speaker model voice checks use: the meeting
// embedding model.
func (d *Daemon) voiceModelPath() (string, error) {
	cfg := d.cfg()
	return cfg.Resolve(cfg.Meeting.EmbeddingModel)
}

// VoiceEmbedder loads the speaker model and returns it, for setting up a
// voice in Settings; the dictations after setup use the same model.
func (d *Daemon) VoiceEmbedder() (voice.Embedder, error) {
	path, err := d.voiceModelPath()
	if err != nil {
		return nil, err
	}
	return d.voiceModel.wait(path)
}

// startTracker begins measuring a dictation for the background filter.
// Loop only.
func (d *Daemon) startTracker() {
	if d.tracker != nil {
		d.tracker.Close()
		d.tracker = nil
	}
	if !d.cfg().Dictation.FilterBackground {
		return
	}
	p := d.voiceProfile()
	var emb voice.Embedder
	if path, err := d.voiceModelPath(); p != nil && err == nil {
		if p.Model != filepath.Base(path) {
			// Embeddings of different models are not comparable.
			if !d.profile.warned {
				d.log.Printf("voice profile was made with %s, not %s; set up your voice again", p.Model, filepath.Base(path))
				d.profile.warned = true
			}
			p = nil
		} else if emb = d.voiceModel.get(path); emb == nil {
			d.log.Printf("    background: speaker model still loading; this dictation has no voice checks")
		}
	}
	if p == nil {
		d.voiceModel.release() // no usable voice: free the model
	}
	d.tracker = voice.NewTracker(emb, p)
}

// warmVoice starts loading the speaker model when a voice is set up, so the
// first dictation after starting has voice checks too. Loop only.
func (d *Daemon) warmVoice() {
	if !d.cfg().Dictation.FilterBackground || d.voiceProfile() == nil {
		return
	}
	if path, err := d.voiceModelPath(); err == nil {
		d.voiceModel.get(path)
	}
}

// dropBackground removes the words other people said and logs what was
// measured: how many voice checks ran, how your words scored, the words
// least like your voice and what was dropped.
func (d *Daemon) dropBackground(toks []transcript.Token, s voice.Session) []transcript.Token {
	kept, words := voice.Filter(toks, s, voice.DefaultOptions)
	describe := func(w voice.Word) string {
		note := "no voice check"
		if w.Scored {
			note = fmt.Sprintf("voice %.2f", w.Score)
		}
		return fmt.Sprintf("%q (%.0f dB, p=%.2f, %s)", w.Text, w.Level, math.Exp(w.LogProb), note)
	}
	var dropped []string
	var scored []voice.Word
	for _, w := range words {
		if w.Drop {
			dropped = append(dropped, describe(w))
		}
		if w.Scored {
			scored = append(scored, w)
		}
	}
	if len(s.Windows) > 0 {
		sort.Slice(scored, func(i, j int) bool { return scored[i].Score < scored[j].Score })
		var lowest []string
		for _, w := range scored[:min(4, len(scored))] {
			lowest = append(lowest, describe(w))
		}
		median := float32(0)
		if len(scored) > 0 {
			median = scored[len(scored)/2].Score
		}
		d.log.Printf("    background: %d voice checks, median word %.2f; least like you: %s", len(s.Windows), median,
			strings.Join(lowest, ", "))
	}
	if len(dropped) > 0 {
		d.log.Printf("    background: dropped %s", strings.Join(dropped, ", "))
	} else {
		d.log.Printf("    background: nothing dropped")
	}
	if s.Failed > 0 {
		d.log.Printf("    background: %d voice checks failed", s.Failed)
	}
	return kept
}
