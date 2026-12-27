package daemon

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"gitlab.com/integral-inference/tacita/internal/audio"
	"gitlab.com/integral-inference/tacita/internal/config"
	"gitlab.com/integral-inference/tacita/internal/history"
	"gitlab.com/integral-inference/tacita/internal/insert"
	"gitlab.com/integral-inference/tacita/internal/meeting"
	"gitlab.com/integral-inference/tacita/internal/paths"
	"gitlab.com/integral-inference/tacita/internal/recovery"
	"gitlab.com/integral-inference/tacita/internal/speech"
)

// ---- fakes ------------------------------------------------------------------

const (
	wakeMark = 0.0123
	sendMark = 0.0456
	idSlot   = 3 // sample carrying each script block's id (id/1000)
	runSlot  = 5 // sample carrying each loud block's run number (n/1000)
)

func loud(b []float32) bool {
	for _, s := range b {
		if s > 0.1 || s < -0.1 {
			return true
		}
	}
	return false
}

// fakeVAD reports speech while blocks are loud and pops one segment (its
// duration) after minSilence quiet blocks.
type fakeVAD struct {
	minSilence  int
	neverSpeech bool
	speaking    bool
	run         int
	quiet       int
	segs        []float64
}

func (v *fakeVAD) Accept(b []float32) {
	if v.neverSpeech {
		return
	}
	switch {
	case loud(b):
		v.speaking, v.quiet = true, 0
		v.run++
	case v.speaking:
		v.quiet++
		if v.quiet >= v.minSilence {
			v.segs = append(v.segs, float64(v.run)/10)
			v.speaking, v.run, v.quiet = false, 0, 0
		}
	}
}
func (v *fakeVAD) IsSpeech() bool { return v.speaking }
func (v *fakeVAD) PopSegments() []float64 {
	s := v.segs
	v.segs = nil
	return s
}
func (v *fakeVAD) Discard() { v.segs = nil }
func (v *fakeVAD) Clear()   { *v = fakeVAD{minSilence: v.minSilence} }

// fakeKWS spots marker blocks. Using it after its engines were closed
// fails the test, as a freed native spotter would crash the process.
type fakeKWS struct {
	t      *testing.T
	closed bool
}

func (k *fakeKWS) Accept(b []float32) ([]string, error) {
	if k.closed {
		k.t.Fatal("keyword spotter used after its engines were closed")
	}
	switch b[1] {
	case wakeMark:
		return []string{"WAKE"}, nil
	case sendMark:
		return []string{"SEND"}, nil
	}
	return nil, nil
}

type fakeStreaming struct{ final string }

func (s *fakeStreaming) NewStream() {}
func (s *fakeStreaming) Accept(b []float32) string {
	if loud(b) {
		return s.final
	}
	return ""
}
func (s *fakeStreaming) Finalize(float64) string { return s.final }

// fakeRefiner speaks texts[i] for the i-th loud run of the script, wherever
// a window contains it, spreading the words over the run like real token
// times. It records the script blocks of each decoded window; gate (when
// set) holds each call until closed.
type fakeRefiner struct {
	mu     sync.Mutex
	texts  []string
	unsure map[int]bool // runs whose words come with low confidence
	calls  int
	turns  [][]int
	gate   chan struct{}
}

func (r *fakeRefiner) Recognize(samples []float32) ([]speech.Token, error) {
	if r.gate != nil {
		<-r.gate
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.calls++
	var ids []int
	type span struct{ run, from, to int }
	var runs []span
	for at := 0; at+blockSamples <= len(samples); at += blockSamples {
		b := samples[at : at+blockSamples]
		ids = append(ids, int(math.Round(float64(b[idSlot])*1000)))
		if !loud(b) {
			continue
		}
		run := int(math.Round(float64(b[runSlot]) * 1000))
		if n := len(runs); n > 0 && runs[n-1].run == run && runs[n-1].to == at {
			runs[n-1].to = at + blockSamples
		} else {
			runs = append(runs, span{run, at, at + blockSamples})
		}
	}
	r.turns = append(r.turns, ids)
	var out []speech.Token
	for _, s := range runs {
		if s.run < 1 || s.run > len(r.texts) {
			continue
		}
		words := strings.Fields(r.texts[s.run-1])
		step := float64(s.to-s.from) / audio.SampleRate / float64(len(words))
		var lp float32
		if r.unsure[s.run] {
			lp = -2
		}
		for i, w := range words {
			at := float64(s.from)/audio.SampleRate + (float64(i)+0.5)*step
			body := strings.TrimRight(w, ".,?!")
			out = append(out, speech.Token{Text: " " + body, Start: at, LogProb: lp})
			for _, p := range w[len(body):] {
				out = append(out, speech.Token{Text: string(p), Start: at + 0.01})
			}
		}
	}
	return out, nil
}
func (r *fakeRefiner) Warm() error { return nil }
func (r *fakeRefiner) count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.calls
}

type fakeOverlay struct {
	mu     sync.Mutex
	events []string
}

func (o *fakeOverlay) add(format string, args ...any) {
	o.mu.Lock()
	o.events = append(o.events, fmt.Sprintf(format, args...))
	o.mu.Unlock()
}
func (o *fakeOverlay) State(s string)          { o.add("state:%s", s) }
func (o *fakeOverlay) SessionOpen(mode string) { o.add("open:%s", mode) }
func (o *fakeOverlay) SessionClose()           { o.add("close") }
func (o *fakeOverlay) Show(text, style string) { o.add("show:%s:%s", style, text) }
func (o *fakeOverlay) Processing(label string) { o.add("processing:%s", label) }
func (o *fakeOverlay) Preview(text string)     { o.add("preview:%s", text) }
func (o *fakeOverlay) Level(float64)           {}
func (o *fakeOverlay) Result(r Result) {
	if r.Permission != "" {
		o.add("result:%s:%s [allow %s]", r.Style, r.Text, r.Permission)
		return
	}
	o.add("result:%s:%s", r.Style, r.Text)
}
func (o *fakeOverlay) Ready(bool) {}
func (o *fakeOverlay) Clear()     { o.add("clear") }
func (o *fakeOverlay) has(event string) bool {
	o.mu.Lock()
	defer o.mu.Unlock()
	return slices.Contains(o.events, event)
}
func (o *fakeOverlay) count(event string) int {
	o.mu.Lock()
	defer o.mu.Unlock()
	n := 0
	for _, e := range o.events {
		if e == event {
			n++
		}
	}
	return n
}
func (o *fakeOverlay) last() string {
	o.mu.Lock()
	defer o.mu.Unlock()
	for i := len(o.events) - 1; i >= 0; i-- {
		if strings.HasPrefix(o.events[i], "state:") {
			return o.events[i]
		}
	}
	return ""
}

type paste struct {
	text   string
	submit insert.Submit
	copy   bool
}

type fakeInserter struct {
	mu     sync.Mutex
	pastes []paste
	fail   string
}

func (f *fakeInserter) Dictate(text string, r insert.Request) insert.Result {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.pastes = append(f.pastes, paste{text: text, submit: r.Submit})
	if f.fail != "" {
		return insert.Result{Message: f.fail}
	}
	return insert.Result{OK: true, Executed: true, Message: "inserted"}
}
func (f *fakeInserter) CopyOnly(text string) insert.Result {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.pastes = append(f.pastes, paste{text: text, copy: true})
	return insert.Result{OK: true, Message: "copied"}
}
func (f *fakeInserter) all() []paste {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.pastes)
}

type fakeFocus struct {
	focus   string
	blocked string // missing permission id
}

func (f fakeFocus) Probe() string       { return f.focus }
func (f fakeFocus) Chord(string) string { return "ctrl+v" }
func (f fakeFocus) PasteBlocked() (string, string) {
	if f.blocked == "" {
		return "", ""
	}
	return f.blocked, "allow Accessibility to paste"
}
func (f fakeFocus) PasteHint() string { return "⌘V" }

type fakeCues struct {
	mu    sync.Mutex
	names []string
}

func (c *fakeCues) Play(name string) {
	c.mu.Lock()
	c.names = append(c.names, name)
	c.mu.Unlock()
}

// script is a microphone that plays blocks and runs hooks between them on
// the capture goroutine.
type step struct {
	block []float32
	hook  func()
}

type script struct {
	steps  []step
	i      int
	closes int
}

func (s *script) Read(dst []float32) error {
	for s.i < len(s.steps) && s.steps[s.i].hook != nil {
		h := s.steps[s.i].hook
		s.i++
		h()
	}
	if s.i >= len(s.steps) {
		return io.EOF
	}
	copy(dst, s.steps[s.i].block)
	s.i++
	return nil
}
func (s *script) Close() error { s.closes++; return nil }

func blocks(n int, fill func([]float32)) []step {
	out := make([]step, n)
	for i := range out {
		b := make([]float32, blockSamples)
		if fill != nil {
			fill(b)
		}
		out[i].block = b
	}
	return out
}

func silence(n int) []step { return blocks(n, nil) }

// talk is speech louder than audio.Normalized's target, so the windows
// holding it reach the recognizer unscaled with their block ids intact.
func talk(n int) []step { return talkAt(n, 0.75) }

// talkAt is speech at amplitude amp; it reaches the recognizer unscaled
// only in windows that also hold louder talk.
func talkAt(n int, amp float32) []step {
	return blocks(n, func(b []float32) {
		for i := range b {
			b[i] = amp * float32(1-2*(i%2))
		}
	})
}

func marker(v float32) step {
	return blocks(1, func(b []float32) { b[1] = v })[0]
}

func hook(f func()) step { return step{hook: f} }

func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// ---- harness ----------------------------------------------------------------

type harness struct {
	t      *testing.T
	cfg    *config.Config
	ov     *fakeOverlay
	ins    *fakeInserter
	cues   *fakeCues
	rec    *recovery.Store
	hist   *history.Log
	asr    *fakeStreaming
	ref    *fakeRefiner
	vad    *fakeVAD
	meet   *meeting.Processor
	system *fakeSystem // system audio for meetings, when set
	focus  fakeFocus
	builds int
	d      *Daemon
}

func newHarness(t *testing.T, mutate func(*config.Config)) *harness {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("XDG_DATA_HOME", "")
	t.Setenv("TACITA_CONFIG", "")
	t.Setenv("APPDATA", filepath.Join(home, "AppData", "Roaming"))
	t.Setenv("LOCALAPPDATA", filepath.Join(home, "AppData", "Local"))
	cfg := config.Default()
	cfg.KWS.Enabled = false
	cfg.Polish.Enabled = false
	if mutate != nil {
		mutate(cfg)
	}
	rec, err := recovery.Open(filepath.Join(home, "recovery"), 24*time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	return &harness{t: t, cfg: cfg, ov: &fakeOverlay{}, ins: &fakeInserter{}, cues: &fakeCues{}, rec: rec,
		hist: &history.Log{Path: cfg.HistoryPath()}, asr: &fakeStreaming{final: "SOME WORDS"},
		ref: &fakeRefiner{}, vad: &fakeVAD{minSilence: 3}, meet: &meeting.Processor{},
		focus: fakeFocus{focus: "editor|1"}}
}

// run plays steps through a fresh daemon until the script ends and every
// queued transcription and paste has finished.
func (h *harness) run(steps ...[]step) {
	h.t.Helper()
	src := &script{}
	id, run, loudRun := 0, 0, false
	for _, s := range steps {
		for _, st := range s {
			if st.block != nil {
				st.block[idSlot] = float32(id) / 1000
				id++
				if loud(st.block) {
					if !loudRun {
						run++
					}
					st.block[runSlot] = float32(run) / 1000
				}
				loudRun = loud(st.block)
			}
			src.steps = append(src.steps, st)
		}
	}
	h.d = New(Options{Config: h.cfg, Overlay: h.ov, Cues: h.cues, Focus: h.focus, Inserter: h.ins,
		Recovery: h.rec, History: h.hist, PersistentSource: true,
		BuildEngines: func(*config.Config) (*Engines, error) {
			h.builds++
			kws := &fakeKWS{t: h.t}
			return &Engines{VAD: h.vad, KWS: kws, Streaming: h.asr, Refiner: h.ref, Meeting: h.meet,
				SystemVAD:    func() (VAD, error) { return &fakeVAD{minSilence: 3}, nil },
				RecordingVAD: func() (VAD, func(), error) { return &fakeVAD{minSilence: 3}, func() {}, nil },
				close:        func() { kws.closed = true }}, nil
		},
		OpenSource: func(*config.Config) (audio.Source, error) { return src, nil },
		OpenSystem: func(*config.Config) (SystemSource, error) {
			if h.system == nil {
				return nil, errors.New("no system audio")
			}
			return h.system, nil
		},
	})
	if err := h.d.Run(context.Background()); err != nil {
		h.t.Fatal(err)
	}
	h.d.Close()
}

func (h *harness) send(cmd string) step { return hook(func() { h.d.Send(cmd) }) }

func (h *harness) recovery() []recovery.Entry { return h.rec.List() }

func (h *harness) historyTexts() []string {
	entries, err := h.hist.List(100)
	if err != nil {
		h.t.Fatal(err)
	}
	var out []string
	for _, e := range entries {
		out = append(out, e.Text)
	}
	return out
}

// ---- dictation ----------------------------------------------------------------

func TestWakePhraseTurnsAndSpokenEndPasteOnceAndPressEnter(t *testing.T) {
	h := newHarness(t, func(c *config.Config) { c.KWS.Enabled = true })
	h.ref.texts = []string{"Hey voice, ship the report.", "And email the team. Voice send."}
	h.run(silence(3), []step{marker(wakeMark)}, talk(8), silence(4), talk(6), []step{marker(sendMark)}, silence(3))

	got := h.ins.all()
	if len(got) != 1 || got[0].text != "ship the report. And email the team" || got[0].submit != insert.SubmitEnter {
		t.Fatalf("pastes %+v", got)
	}
	if hist := h.historyTexts(); len(hist) != 1 || hist[0] != got[0].text {
		t.Errorf("history %q", hist)
	}
	if left := h.recovery(); len(left) != 0 {
		t.Errorf("recovery after a verified paste: %+v", left)
	}
	if !h.ov.has("open:dictation") || !h.ov.has("result:ok:Inserted") || h.ov.last() != "state:idle" {
		t.Errorf("overlay %q", h.ov.events)
	}
	if h.ov.has("preview:SOME WORDS") {
		t.Error("preview shown in capitals")
	}
}

func TestManualStopPastesOnceWithoutEnterAfterCleanup(t *testing.T) {
	h := newHarness(t, nil)
	if err := os.MkdirAll(paths.ConfigDir(), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(h.cfg.VocabularyPath(), []byte(`{"hextee": "HexT"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	h.ref.texts = []string{"um hextee first.", "uh second."}
	h.run(silence(3), []step{h.send("push")}, talk(8), silence(4), talk(8), silence(4), []step{h.send("push")}, silence(2))

	got := h.ins.all()
	if len(got) != 1 || got[0].text != "HexT first. second." || got[0].submit != insert.SubmitAuto {
		t.Fatalf("pastes %+v", got)
	}
	if hist := h.historyTexts(); len(hist) != 1 || hist[0] != "HexT first. second." {
		t.Errorf("history %q", hist)
	}
}

func TestSchizoPostPastesLowercaseWithoutPunctuation(t *testing.T) {
	h := newHarness(t, func(c *config.Config) { c.Polish.SchizoPost = true })
	if err := os.MkdirAll(paths.ConfigDir(), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(h.cfg.VocabularyPath(), []byte(`{"hextee": "HexT"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	h.ref.texts = []string{"Um, hextee isn't done.", "Twenty five tests, new line, failed!"}
	h.run(silence(3), []step{h.send("push")}, talk(8), silence(4), talk(8), silence(4), []step{h.send("push")}, silence(2))

	if got := h.ins.all(); len(got) != 1 || got[0].text != "hext isnt done twenty five tests new line failed" {
		t.Fatalf("pastes %+v", got)
	}
}

func TestQuietUnsureBackgroundTalkIsLeftOut(t *testing.T) {
	h := newHarness(t, nil)
	h.ref.texts = []string{"ship the report today.", "lunch is downstairs."}
	h.ref.unsure = map[int]bool{2: true}
	// Someone across the room speaks 16 dB below the speaker.
	h.run(silence(3), []step{h.send("push")}, talk(10), silence(4), talkAt(6, 0.12), silence(3),
		[]step{h.send("push")}, silence(2))

	if got := h.ins.all(); len(got) != 1 || got[0].text != "ship the report today." {
		t.Fatalf("pastes %+v", got)
	}

	h = newHarness(t, func(c *config.Config) { c.Dictation.FilterBackground = false })
	h.ref.texts = []string{"ship the report today.", "lunch is downstairs."}
	h.ref.unsure = map[int]bool{2: true}
	h.run(silence(3), []step{h.send("push")}, talk(10), silence(4), talkAt(6, 0.12), silence(3),
		[]step{h.send("push")}, silence(2))
	if got := h.ins.all(); len(got) != 1 || got[0].text != "ship the report today. lunch is downstairs." {
		t.Fatalf("filter off: pastes %+v", got)
	}
}

func TestManualStartKeepsPrerollWithoutDuplicatingAudio(t *testing.T) {
	h := newHarness(t, nil)
	h.ref.texts = []string{"words"}
	h.run(silence(5), []step{h.send("push")}, talk(8), silence(4), []step{h.send("push")}, silence(2))

	// Blocks 0-4 precede the press: the last 0.4 s of them is kept so a
	// word started with the press is not clipped, then every block once
	// through the end of the speech (block 12).
	if len(h.ref.turns) == 0 {
		t.Fatal("nothing decoded")
	}
	last := h.ref.turns[len(h.ref.turns)-1]
	for i, id := range last {
		if id != i+1 || len(last) < 12 {
			t.Fatalf("decoded blocks %v; want 1, 2, ... through at least 12", last)
		}
	}
	if got := h.ins.all(); len(got) != 1 || got[0].text != "words" {
		t.Fatalf("pastes %+v", got)
	}
}

func TestSpeechHeardWhileIdleIsNotKept(t *testing.T) {
	h := newHarness(t, func(c *config.Config) { c.KWS.Enabled = true })
	var held int
	var steps [][]step
	for range 20 { // twenty utterances near the microphone, no session
		steps = append(steps, talk(5), silence(4))
	}
	steps = append(steps, []step{hook(func() { held = len(h.vad.segs) })})
	h.run(steps...)

	if held > 1 {
		t.Fatalf("idle daemon held %d speech segments", held)
	}
	if got := h.ins.all(); len(got) != 0 {
		t.Fatalf("pasted %+v", got)
	}
}

func TestEngineReloadNeverUsesFreedModels(t *testing.T) {
	h := newHarness(t, func(c *config.Config) { c.KWS.Enabled = true })
	next := h.cfg.Clone()
	next.KWS.WakePhrase = "hey computer"
	h.run(silence(3), []step{hook(func() { h.d.Reconfigure(next) })}, silence(5))

	if h.builds != 2 || h.d.cfg().KWS.WakePhrase != "hey computer" {
		t.Fatalf("builds %d, wake phrase %q", h.builds, h.d.cfg().KWS.WakePhrase)
	}
}

func TestShortTurnWithoutWordsIsDiscarded(t *testing.T) {
	h := newHarness(t, nil)
	h.vad.minSilence = 2
	h.asr.final = "" // breath or a click: the live decoder heard nothing
	h.run(silence(3), []step{h.send("push")}, talk(5), silence(3), []step{h.send("push")}, silence(2))

	if h.ref.count() != 0 {
		t.Errorf("offline decoder ran %d times on a wordless turn", h.ref.count())
	}
	if got := h.ins.all(); len(got) != 0 {
		t.Fatalf("pasted %+v", got)
	}
	if !h.ov.has("clear") || h.ov.last() != "state:idle" {
		t.Errorf("overlay %q", h.ov.events)
	}
}

func TestLiveTextIsNotPastedWhenTheFinalDecodeHearsNoWords(t *testing.T) {
	h := newHarness(t, nil)
	h.vad.minSilence = 2
	h.asr.final = "嘿嘿" // a laugh, as the live decoder renders it
	h.run(silence(3), []step{h.send("push")}, talk(20), silence(3), []step{h.send("push")}, silence(2))

	waitFor(t, "the session to end", func() bool { return h.ov.last() == "state:idle" })
	if h.ref.count() == 0 {
		t.Fatal("the final decoder never ran; the turn was discarded before the gate")
	}
	if got := h.ins.all(); len(got) != 0 {
		t.Fatalf("pasted %+v", got)
	}
	if !h.ov.has("result:error:Didn't catch that") {
		t.Errorf("overlay %q", h.ov.events)
	}
}

func TestCancelDiscardsTheDraftButKeepsEarlierRecovery(t *testing.T) {
	h := newHarness(t, nil)
	if _, err := h.rec.Spool("failed", "Previous text I still need.", "dictation", ""); err != nil {
		t.Fatal(err)
	}
	h.ref.texts = []string{"Draft release notes."}
	draftSaved := func() bool {
		for _, e := range h.rec.List() {
			if e.Kind == "draft" && e.Text == "Draft release notes." {
				return true
			}
		}
		return false
	}
	h.run(silence(3), []step{h.send("push")}, talk(8), silence(4),
		[]step{hook(func() { waitFor(t, "draft", draftSaved) }), h.send("cancel")}, silence(3))

	if got := h.ins.all(); len(got) != 0 {
		t.Fatalf("cancelled session pasted %+v", got)
	}
	left := h.recovery()
	if len(left) != 1 || left[0].Text != "Previous text I still need." {
		t.Fatalf("recovery after cancel %+v", left)
	}
	if !slices.Contains(h.cues.names, "idle") || h.ov.last() != "state:idle" {
		t.Errorf("cues %q overlay %q", h.cues.names, h.ov.events)
	}
}

func TestStaleRefinementAfterCancelCannotRestoreTheDraft(t *testing.T) {
	h := newHarness(t, nil)
	h.ref.texts = []string{"late words"}
	h.ref.gate = make(chan struct{})
	h.run(silence(3), []step{h.send("push")}, talk(8), silence(4), []step{h.send("cancel")}, silence(1),
		[]step{hook(func() { close(h.ref.gate) })}, silence(2))

	if h.ref.count() > 1 {
		t.Fatalf("refiner calls %d", h.ref.count())
	}
	if left := h.recovery(); len(left) != 0 {
		t.Fatalf("stale refinement saved %+v", left)
	}
	if got := h.ins.all(); len(got) != 0 {
		t.Fatalf("stale refinement pasted %+v", got)
	}
}

func TestUnidentifiedFocusStillPastesButNeverSubmits(t *testing.T) {
	h := newHarness(t, func(c *config.Config) { c.KWS.Enabled = true })
	h.focus = fakeFocus{focus: ""}
	h.ref.texts = []string{"Ship it. Voice send."}
	h.run(silence(3), []step{h.send("push")}, talk(8), []step{marker(sendMark)}, silence(3))

	got := h.ins.all()
	if len(got) != 1 || got[0].copy || got[0].text != "Ship it" || got[0].submit != insert.SubmitNever {
		t.Fatalf("pastes %+v", got)
	}
	if left := h.recovery(); len(left) != 1 || left[0].Kind != "commit" {
		t.Fatalf("unverified paste dropped its recovery copy: %+v", left)
	}
	if !h.ov.has("result:ok:Paste sent") {
		t.Errorf("overlay %q", h.ov.events)
	}
	if hist := h.historyTexts(); len(hist) != 1 {
		t.Errorf("history %q", hist)
	}
}

func TestMissingPermissionCopiesAndOffersToAllow(t *testing.T) {
	h := newHarness(t, nil)
	h.focus = fakeFocus{focus: "editor|1", blocked: "accessibility"}
	h.ref.texts = []string{"Final cleaned draft."}
	h.run(silence(3), []step{h.send("push")}, talk(8), silence(4), []step{h.send("push")}, silence(2))

	got := h.ins.all()
	if len(got) != 1 || !got[0].copy || got[0].text != "Final cleaned draft." {
		t.Fatalf("pastes %+v", got)
	}
	if !h.ov.has("result:warn:Copied — allow Accessibility to paste [allow accessibility]") {
		t.Errorf("overlay %q", h.ov.events)
	}
	left := h.recovery()
	if len(left) != 1 || left[0].Kind != "failed" || left[0].Text != "Final cleaned draft." {
		t.Fatalf("recovery %+v", left)
	}
	if hist := h.historyTexts(); len(hist) != 0 {
		t.Errorf("copy counted as inserted: %q", hist)
	}
}

func TestCopyOnlySettingLeavesTextOnTheClipboard(t *testing.T) {
	h := newHarness(t, func(c *config.Config) { c.Exec.AutoPaste = false })
	h.ref.texts = []string{"Final cleaned draft."}
	h.run(silence(3), []step{h.send("push")}, talk(8), silence(4), []step{h.send("push")}, silence(2))

	got := h.ins.all()
	if len(got) != 1 || !got[0].copy {
		t.Fatalf("pastes %+v", got)
	}
	if !h.ov.has("result:ok:Copied — paste with ⌘V") {
		t.Errorf("overlay %q", h.ov.events)
	}
	if hist := h.historyTexts(); len(hist) != 1 || hist[0] != "Final cleaned draft." {
		t.Errorf("history %q", hist)
	}
	if left := h.recovery(); len(left) != 1 || left[0].Kind != "commit" {
		t.Fatalf("copied text lost its recovery copy: %+v", left)
	}
	if slices.Contains(h.cues.names, "error") {
		t.Errorf("cues %q", h.cues.names)
	}
}

func TestFailedPasteIsSavedAndNotCountedAsInserted(t *testing.T) {
	h := newHarness(t, nil)
	h.ins.fail = "key sender unavailable"
	h.ref.texts = []string{"Final cleaned draft."}
	h.run(silence(3), []step{h.send("push")}, talk(8), silence(4), []step{h.send("push")}, silence(2))

	left := h.recovery()
	if len(left) != 1 || left[0].Kind != "failed" || left[0].Text != "Final cleaned draft." {
		t.Fatalf("recovery %+v", left)
	}
	if hist := h.historyTexts(); len(hist) != 0 {
		t.Errorf("history %q", hist)
	}
	if !slices.Contains(h.cues.names, "error") {
		t.Errorf("cues %q", h.cues.names)
	}
}

func TestSessionCeilingWarnsOnceThenFinishesWithOnePaste(t *testing.T) {
	h := newHarness(t, func(c *config.Config) { c.Dictation.SessionMaxS = 100 })
	h.ref.texts = []string{"captured words"}
	at := func(s float64) step {
		return hook(func() { h.d.checkSessionLimit(h.d.sessionT0.Add(time.Duration(s * float64(time.Second)))) })
	}
	h.run(silence(3), []step{h.send("push")}, talk(8), []step{at(91), at(95)}, silence(1), []step{at(100)}, silence(3))

	if n := h.ov.count("show:warn:Session ending soon — press Stop to finish"); n != 1 {
		t.Errorf("%d warnings", n)
	}
	if !h.ov.has("show:warn:Session limit reached — finishing dictation") {
		t.Errorf("overlay %q", h.ov.events)
	}
	if got := h.ins.all(); len(got) != 1 || got[0].text != "captured words" {
		t.Fatalf("pastes %+v", got)
	}
}

func TestToggleOffCancelsAndIgnoresShortcutsUntilOn(t *testing.T) {
	h := newHarness(t, nil)
	h.ref.texts = []string{"never pasted"}
	h.run(silence(3), []step{h.send("push")}, talk(4), []step{h.send("toggle")}, silence(2),
		[]step{h.send("push")}, talk(8), silence(4), []step{h.send("toggle")}, silence(2))

	if got := h.ins.all(); len(got) != 0 {
		t.Fatalf("pasted while off: %+v", got)
	}
	if !h.ov.has("state:off") || h.ov.last() != "state:idle" || h.ov.count("open:dictation") != 1 {
		t.Errorf("overlay %q", h.ov.events)
	}
}

func TestConfigurationWaitsForTheSessionToEnd(t *testing.T) {
	h := newHarness(t, nil)
	h.ref.texts = []string{"one"}
	next := h.cfg.Clone()
	next.UI.LivePreview = false
	var during, after bool
	h.run(silence(3), []step{h.send("push")}, talk(8),
		[]step{hook(func() { h.d.Reconfigure(next) })}, silence(2),
		[]step{hook(func() { during = h.d.cfg() == next })}, silence(2), []step{h.send("push")}, silence(2),
		[]step{hook(func() { waitFor(t, "idle", func() bool { return h.d.getState() == Idle }) })}, silence(2),
		[]step{hook(func() { after = h.d.cfg() == next })}, silence(1))

	if during || !after {
		t.Fatalf("applied during session=%v, after=%v", during, after)
	}
}

// ---- meetings -----------------------------------------------------------------

func regions(rs ...speech.Region) func([]float32, func() bool) ([]speech.Region, error) {
	return func([]float32, func() bool) ([]speech.Region, error) { return rs, nil }
}

func TestMeetingStopWritesNotesWithoutPasting(t *testing.T) {
	h := newHarness(t, nil)
	h.ref.texts = []string{"Team decided to review the design."}
	h.meet.RegionsFunc = regions(speech.Region{Start: 0, End: 1.2, Speaker: 0})
	h.run(silence(3), []step{h.send("meeting")}, talk(10), silence(10), []step{h.send("push")}, silence(2))

	if got := h.ins.all(); len(got) != 0 {
		t.Fatalf("meeting pasted %+v", got)
	}
	notes, _ := filepath.Glob(filepath.Join(paths.MeetingsDir(), "*.md"))
	wavs, _ := filepath.Glob(filepath.Join(paths.MeetingsDir(), "*.wav"))
	if len(notes) != 1 || len(wavs) != 0 {
		t.Fatalf("notes %v wavs %v", notes, wavs)
	}
	doc, _ := os.ReadFile(notes[0])
	if !strings.Contains(string(doc), "Speaker 1: Team decided to review the design.") {
		t.Fatalf("notes:\n%s", doc)
	}
	if !h.ov.has("open:meeting") || !h.ov.has("result:ok:Meeting notes saved") || h.ov.last() != "state:idle" {
		t.Errorf("overlay %q", h.ov.events)
	}
}

func TestMeetingNeedsSpeakerModels(t *testing.T) {
	h := newHarness(t, nil)
	h.meet.Segmentation = filepath.Join(t.TempDir(), "missing.onnx")
	h.run(silence(3), []step{h.send("meeting")}, talk(5), silence(3))

	if !h.ov.has("result:error:Download the speaker models in Settings") || h.ov.has("open:meeting") {
		t.Fatalf("overlay %q", h.ov.events)
	}
}

// fakeSystem plays scripted system audio, one block per Pull, then silence.
type fakeSystem struct {
	blocks [][]float32
	closed bool
}

func (s *fakeSystem) Pull(dst []float32) {
	clear(dst)
	if len(s.blocks) > 0 {
		copy(dst, s.blocks[0])
		s.blocks = s.blocks[1:]
	}
}
func (s *fakeSystem) Stopped() bool { return false }
func (s *fakeSystem) Close() error  { s.closed = true; return nil }

func TestMeetingTranscribesSystemAudioAsRemoteSpeaker(t *testing.T) {
	h := newHarness(t, func(c *config.Config) { c.Meeting.SystemAudio = true })
	h.ref.texts = []string{"Team decided to review the design.", "Sounds good to me."}
	h.meet.RegionsFunc = regions(speech.Region{Start: 0, End: 10, Speaker: 0})
	h.meet.EchoFunc = func(mic, _ []float32, _ func() bool) ([]float32, error) { return mic, nil }
	// The call speaks while the microphone is quiet; its blocks carry the
	// second loud run's marker for fakeRefiner.
	sys := &fakeSystem{}
	for _, st := range append(silence(14), talk(8)...) {
		if loud(st.block) {
			st.block[runSlot] = 2.0 / 1000
		}
		sys.blocks = append(sys.blocks, st.block)
	}
	h.system = sys
	h.run(silence(3), []step{h.send("meeting")}, talk(10), silence(16), []step{h.send("push")}, silence(2))

	notes, _ := filepath.Glob(filepath.Join(paths.MeetingsDir(), "*.md"))
	wavs, _ := filepath.Glob(filepath.Join(paths.MeetingsDir(), "*.wav"))
	if len(notes) != 1 || len(wavs) != 0 {
		t.Fatalf("notes %v wavs %v", notes, wavs)
	}
	doc, _ := os.ReadFile(notes[0])
	for _, want := range []string{"Speaker 1: Team decided to review the design.",
		"Remote speaker 1: Sounds good to me.", "2 speakers · microphone and system audio"} {
		if !strings.Contains(string(doc), want) {
			t.Errorf("notes lack %q:\n%s", want, doc)
		}
	}
	if !sys.closed {
		t.Error("system audio left open")
	}
}

// Two people take turns at one microphone: run one is speaker 4, run two
// speaker 1, and the draft numbers them by first appearance.
var collaborativeTurns = []speech.Region{{Start: 0, End: 0.6, Speaker: 4}, {Start: 0.85, End: 1.5, Speaker: 1}}

func TestCollaborativeStopPastesLabelledDraftWithoutEnter(t *testing.T) {
	h := newHarness(t, func(c *config.Config) { c.KWS.Enabled = true })
	h.ref.texts = []string{"let's design the tool.", "I will test it."}
	h.meet.RegionsFunc = regions(collaborativeTurns...)
	h.run(silence(3), []step{h.send("collaborative")}, talk(5), silence(4), talk(5), []step{marker(sendMark)},
		silence(5), []step{h.send("push")}, silence(2))

	got := h.ins.all()
	want := "Speaker 1: let's design the tool.\nSpeaker 2: I will test it."
	if len(got) != 1 || got[0].text != want || got[0].submit != insert.SubmitNever {
		t.Fatalf("pastes %+v", got)
	}
	if left := h.recovery(); len(left) != 0 {
		t.Errorf("recovery %+v", left)
	}
	if wavs, _ := filepath.Glob(filepath.Join(paths.MeetingsDir(), "*.wav")); len(wavs) != 0 {
		t.Errorf("recording kept: %v", wavs)
	}
}

func TestCollaborativePasteFailureKeepsTheEditableDraft(t *testing.T) {
	h := newHarness(t, nil)
	h.ins.fail = "paste blocked"
	h.ref.texts = []string{"let's design the tool.", "I will test it."}
	h.meet.RegionsFunc = regions(collaborativeTurns...)
	h.run(silence(3), []step{h.send("collaborative")}, talk(5), silence(4), talk(5), silence(3),
		[]step{h.send("push")}, silence(2))

	left := h.recovery()
	if len(left) != 1 || left[0].Kind != "failed" || left[0].Text != "Speaker 1: let's design the tool.\nSpeaker 2: I will test it." {
		t.Fatalf("recovery %+v", left)
	}
	if wavs, _ := filepath.Glob(filepath.Join(paths.MeetingsDir(), "*.wav")); len(wavs) != 0 {
		t.Errorf("recording kept after the draft was saved: %v", wavs)
	}
}

func TestCollaborativeDiarizerFailureKeepsPrivateAudio(t *testing.T) {
	h := newHarness(t, nil)
	h.ref.texts = []string{"let's design the tool."}
	h.meet.RegionsFunc = func([]float32, func() bool) ([]speech.Region, error) {
		return nil, fmt.Errorf("decode failed")
	}
	h.run(silence(3), []step{h.send("collaborative")}, talk(10), silence(3), []step{h.send("push")}, silence(2))

	if wavs, _ := filepath.Glob(filepath.Join(paths.MeetingsDir(), "*.wav")); len(wavs) != 1 {
		t.Fatalf("recording not kept: %v", wavs)
	}
	if got := h.ins.all(); len(got) != 0 || h.ov.last() != "state:idle" {
		t.Fatalf("pastes %+v overlay %q", got, h.ov.events)
	}
}

func TestCollaborativeCancelDiscardsRecording(t *testing.T) {
	h := newHarness(t, nil)
	h.ref.texts = []string{"too late"}
	started := make(chan struct{})
	release := make(chan struct{})
	h.meet.RegionsFunc = func(_ []float32, cancelled func() bool) ([]speech.Region, error) {
		close(started)
		<-release
		if cancelled() {
			return nil, meeting.ErrCancelled
		}
		return []speech.Region{{Start: 0, End: 1, Speaker: 0}}, nil
	}
	h.run(silence(3), []step{h.send("collaborative")}, talk(10), silence(3), []step{h.send("push")}, silence(1),
		[]step{hook(func() { <-started }), h.send("cancel")}, silence(1), []step{hook(func() { close(release) })}, silence(2))

	if got := h.ins.all(); len(got) != 0 {
		t.Fatalf("cancelled draft pasted %+v", got)
	}
	if wavs, _ := filepath.Glob(filepath.Join(paths.MeetingsDir(), "*.wav")); len(wavs) != 0 {
		t.Fatalf("cancelled recording kept: %v", wavs)
	}
}

// ---- printing, raw dictation and paste last -------------------------------------

// printed finishes the session with a printing command from the capture
// goroutine; the caller waits elsewhere and reports delivered.
func (h *harness) printed(cmd string, delivered bool, out *Printed, finished *bool, done chan struct{}) step {
	return hook(func() {
		r := h.d.Print(cmd)
		go func() {
			*out, *finished = r.Wait(5 * time.Second)
			r.Delivered(delivered)
			close(done)
		}()
	})
}

func TestPrintReturnsTheTextInsteadOfPastingAndRecordsHistory(t *testing.T) {
	h := newHarness(t, nil)
	h.ref.texts = []string{"Ship the report."}
	var res Printed
	var finished bool
	done := make(chan struct{})
	h.run(silence(3), []step{h.send("push")}, talk(8), silence(4), []step{h.printed("stop", true, &res, &finished, done)}, silence(2))
	<-done

	if !finished || res.Err != nil || res.Text != "Ship the report." {
		t.Fatalf("printed %+v finished=%v", res, finished)
	}
	if got := h.ins.all(); len(got) != 0 {
		t.Fatalf("printed session was also pasted: %+v", got)
	}
	if hist := h.historyTexts(); len(hist) != 1 || hist[0] != "Ship the report." {
		t.Errorf("history %q", hist)
	}
	if left := h.recovery(); len(left) != 0 {
		t.Errorf("recovery after delivery %+v", left)
	}
}

func TestPrintToAVanishedCallerKeepsTheTextRecoverable(t *testing.T) {
	h := newHarness(t, nil)
	h.ref.texts = []string{"Ship the report."}
	var res Printed
	var finished bool
	done := make(chan struct{})
	h.run(silence(3), []step{h.send("push")}, talk(8), silence(4), []step{h.printed("stop", false, &res, &finished, done)}, silence(2))
	<-done

	left := h.recovery()
	if len(left) != 1 || left[0].Kind != "failed" || left[0].Text != "Ship the report." {
		t.Fatalf("recovery %+v", left)
	}
	if hist := h.historyTexts(); len(hist) != 0 {
		t.Errorf("undelivered text in history %q", hist)
	}
	if got := h.ins.all(); len(got) != 0 {
		t.Fatalf("pasted %+v", got)
	}
}

func TestPrintThatFinishesNoSessionReturnsNothing(t *testing.T) {
	h := newHarness(t, nil)
	var idle, start Printed
	var idleDone, startDone bool
	d1, d2 := make(chan struct{}), make(chan struct{})
	h.run(silence(3), []step{h.printed("stop", true, &idle, &idleDone, d1)}, silence(2),
		[]step{h.printed("start", true, &start, &startDone, d2)}, silence(2),
		[]step{hook(func() { <-d2 }), h.send("cancel")}, silence(2))
	<-d1

	if idleDone || idle != (Printed{}) {
		t.Errorf("stop while idle: %+v finished=%v", idle, idleDone)
	}
	if startDone || start != (Printed{}) || !h.ov.has("open:dictation") {
		t.Errorf("start: %+v finished=%v overlay %q", start, startDone, h.ov.events)
	}
}

func TestPrintReportsSilenceAndCancellation(t *testing.T) {
	h := newHarness(t, nil)
	var res Printed
	var finished bool
	done := make(chan struct{})
	h.run(silence(3), []step{h.send("push")}, silence(5), []step{h.printed("stop", true, &res, &finished, done)}, silence(2))
	<-done
	if !finished || !errors.Is(res.Err, ErrNothingHeard) {
		t.Errorf("silent session printed %+v finished=%v", res, finished)
	}

	h = newHarness(t, nil)
	h.ref.texts = []string{"late words"}
	h.ref.gate = make(chan struct{})
	done = make(chan struct{})
	h.run(silence(3), []step{h.send("push")}, talk(8), silence(4), []step{h.printed("stop", true, &res, &finished, done)},
		silence(1), []step{h.send("cancel")}, silence(1), []step{hook(func() { <-done; close(h.ref.gate) })}, silence(2))
	if !finished || !errors.Is(res.Err, ErrCancelled) {
		t.Errorf("cancelled session printed %+v finished=%v", res, finished)
	}
	if got := h.ins.all(); len(got) != 0 {
		t.Fatalf("pasted %+v", got)
	}
}

// polishServer answers every chat completion with reply and counts calls.
func polishServer(t *testing.T, reply string) (*httptest.Server, *atomic.Int32) {
	calls := &atomic.Int32{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		fmt.Fprintf(w, `{"choices":[{"message":{"content":%q}}]}`, reply)
	}))
	t.Cleanup(srv.Close)
	return srv, calls
}

func TestRawDictationSkipsCleanupAndPolishButStripsTheEndPhrase(t *testing.T) {
	for _, c := range []struct {
		cmd, want, mode string
		polished        int32
	}{
		{"push", "HexT, first.", "dictation", 1},
		{"raw", "um hextee first", "raw", 0},
	} {
		srv, calls := polishServer(t, "HexT, first.")
		h := newHarness(t, func(cfg *config.Config) {
			cfg.KWS.Enabled = true
			cfg.Polish.Enabled = true
			cfg.LLM.Endpoint, cfg.LLM.Model = srv.URL, "test"
		})
		if err := os.MkdirAll(paths.ConfigDir(), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(h.cfg.VocabularyPath(), []byte(`{"hextee": "HexT"}`), 0o600); err != nil {
			t.Fatal(err)
		}
		h.ref.texts = []string{"um hextee first. Voice send."}
		h.run(silence(3), []step{h.send(c.cmd)}, talk(8), []step{marker(sendMark)}, silence(3))

		got := h.ins.all()
		if len(got) != 1 || got[0].text != c.want || got[0].submit != insert.SubmitEnter {
			t.Fatalf("%s pastes %+v", c.cmd, got)
		}
		if n := calls.Load(); n != c.polished {
			t.Errorf("%s polished %d times", c.cmd, n)
		}
		entries, err := h.hist.List(1)
		if err != nil || len(entries) != 1 || entries[0].Mode != c.mode {
			t.Errorf("%s history %+v %v", c.cmd, entries, err)
		}
	}
}

func TestPasteLastRepastesTheLastDeliveredTextWithoutEnter(t *testing.T) {
	h := newHarness(t, func(c *config.Config) { c.KWS.Enabled = true })
	h.ref.texts = []string{"Ship it. Voice send."}
	h.run(silence(3), []step{h.send("push")}, talk(8), []step{marker(sendMark)}, silence(3),
		[]step{hook(func() { waitFor(t, "idle", func() bool { return h.d.getState() == Idle }) }), h.send("paste_last")}, silence(2))

	got := h.ins.all()
	if len(got) != 2 || got[1].text != "Ship it" || got[1].submit != insert.SubmitNever || got[0].submit != insert.SubmitEnter {
		t.Fatalf("pastes %+v", got)
	}
	if hist := h.historyTexts(); len(hist) != 1 {
		t.Errorf("paste last added history %q", hist)
	}
}

func TestPasteLastFallsBackToHistoryAndSaysWhenThereIsNothing(t *testing.T) {
	h := newHarness(t, nil)
	if err := h.hist.Append("Yesterday's note.", "dictation"); err != nil {
		t.Fatal(err)
	}
	h.run(silence(3), []step{h.send("paste_last")}, silence(2))
	if got := h.ins.all(); len(got) != 1 || got[0].text != "Yesterday's note." || got[0].submit != insert.SubmitNever {
		t.Fatalf("pastes %+v", got)
	}

	h = newHarness(t, func(c *config.Config) { c.Dictation.KeepHistory = false })
	if err := h.hist.Append("Not consulted.", "dictation"); err != nil {
		t.Fatal(err)
	}
	h.run(silence(3), []step{h.send("paste_last")}, silence(2))
	if got := h.ins.all(); len(got) != 0 || !h.ov.has("result:warn:Nothing to paste yet") {
		t.Fatalf("pastes %+v overlay %q", got, h.ov.events)
	}
}

func TestPrintedMeetingReturnsItsNotesPath(t *testing.T) {
	h := newHarness(t, nil)
	h.ref.texts = []string{"Team decided to review the design."}
	h.meet.RegionsFunc = regions(speech.Region{Start: 0, End: 1.2, Speaker: 0})
	var res Printed
	var finished bool
	done := make(chan struct{})
	h.run(silence(3), []step{h.send("meeting")}, talk(10), silence(10), []step{h.printed("stop", true, &res, &finished, done)}, silence(2))
	<-done

	notes, _ := filepath.Glob(filepath.Join(paths.MeetingsDir(), "*.md"))
	if !finished || res.Err != nil || len(notes) != 1 || res.Text != notes[0] {
		t.Fatalf("printed %+v finished=%v notes %v", res, finished, notes)
	}
}

func TestQuickManualPushSayPushIsNotDiscardedWhenStreamingMissesIt(t *testing.T) {
	// User pushes hotkey, quickly says 1-2 words (< 1.2 s) and pushes Stop
	// before VAD times out. Even if the streaming Zipformer emits "", the
	// authoritative offline recognizer must still decode and paste it.
	h := newHarness(t, func(c *config.Config) {
		c.Audio.PreRoll = 0.2
		c.Audio.ReleaseTail = 0.1
		c.Audio.AdaptiveReleaseTail = false
	})
	h.asr.final = ""
	h.ref.texts = []string{"Option six."}
	h.run(silence(3), []step{h.send("push")}, talk(4), []step{h.send("push")}, silence(3))

	if h.ref.count() == 0 {
		t.Fatal("offline recognizer was skipped on quick manual push-say-push")
	}
	if got := h.ins.all(); len(got) != 1 || got[0].text != "Option six." {
		t.Fatalf("pastes %+v", got)
	}
}

func TestUltraShortManualPushSayPushFasterThanVADStillDecodes(t *testing.T) {
	// A crisp 1-word dictation shorter than Silero VAD's min_speech_duration
	// never opens the streaming turn, but voice-like energy in the stream
	// still lets the offline recognizer decode it on manual Stop.
	h := newHarness(t, func(c *config.Config) {
		c.Audio.PreRoll = 0.2
		c.Audio.ReleaseTail = 0.1
		c.Audio.AdaptiveReleaseTail = false
	})
	h.vad.neverSpeech = true
	h.ref.texts = []string{"Yes."}
	// VAD never confirms speech (simulating a crisp 1-word utterance shorter
	// than Silero VAD's 250 ms trigger), yet voice-like energy in the stream
	// still lets the offline recognizer decode it on manual Stop.
	h.run(silence(3), []step{h.send("push")}, talk(2), []step{h.send("push")}, silence(3))

	if h.ref.count() == 0 {
		t.Fatal("offline recognizer was skipped on fast voiced manual dictation")
	}
	if got := h.ins.all(); len(got) != 1 || got[0].text != "Yes." {
		t.Fatalf("pastes %+v", got)
	}
}
