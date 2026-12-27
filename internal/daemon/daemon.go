// Package daemon is the capture state machine for dictation, meeting and
// collaborative sessions.
//
// The microphone feeds VAD and the wake/end keyword spotter. Streaming ASR
// supplies tentative previews; every session also feeds an incremental
// transcript (package transcript) that the offline recognizer decodes at
// pauses, and dictation keeps its text so far as a recoverable draft.
// Closing the session finishes the transcript, cleans, optionally polishes
// and pastes once at the focused cursor. Meeting and collaborative
// captures label each transcribed word with a speaker after Stop.
package daemon

import (
	"context"
	"errors"
	"io"
	"sync"
	"sync/atomic"
	"time"

	"gitlab.com/integral-inference/tacita/internal/audio"
	"gitlab.com/integral-inference/tacita/internal/config"
	"gitlab.com/integral-inference/tacita/internal/history"
	"gitlab.com/integral-inference/tacita/internal/llm"
	"gitlab.com/integral-inference/tacita/internal/meeting"
	"gitlab.com/integral-inference/tacita/internal/phonetic"
	"gitlab.com/integral-inference/tacita/internal/recovery"
	"gitlab.com/integral-inference/tacita/internal/screenctx"
	"gitlab.com/integral-inference/tacita/internal/text"
	"gitlab.com/integral-inference/tacita/internal/transcript"
	"gitlab.com/integral-inference/tacita/internal/voice"
)

// blockSamples is the capture block (100 ms).
const blockSamples = audio.SampleRate / 10

// Engines are the loaded speech models.
type Engines struct {
	VAD       VAD
	KWS       Spotter
	Streaming Streaming
	Refiner   Refiner
	Meeting   *meeting.Processor
	// SystemVAD returns the voice detector for a meeting's system audio,
	// loaded on first use and freed with the engines; nil when unavailable.
	SystemVAD func() (VAD, error)
	// RecordingVAD returns a new voice detector, and its release, for
	// transcribing a finished recording.
	RecordingVAD func() (VAD, func(), error)
	close        func()
}

// Close frees the engines.
func (e *Engines) Close() {
	if e != nil && e.close != nil {
		e.close()
	}
}

// Options wires the daemon's collaborators.
type Options struct {
	Config   *config.Config
	Overlay  Overlay
	Cues     Cues
	Focus    Focus
	Inserter Inserter
	Recovery *recovery.Store
	History  *history.Log
	Log      Logger
	// BuildEngines loads models for a configuration.
	BuildEngines func(cfg *config.Config) (*Engines, error)
	// OpenSource opens the microphone (or a file in headless runs).
	OpenSource func(cfg *config.Config) (audio.Source, error)
	// Persistent sources stay open while idle even without wake listening
	// (files, tests); the microphone otherwise opens only when needed.
	PersistentSource bool
	// OpenSystem opens the computer's audio output for a meeting with
	// meeting.system_audio on; nil where it cannot be recorded.
	OpenSystem func(cfg *config.Config) (SystemSource, error)
	// OpenVoiceModel loads the speaker model for voice checks (default:
	// speech.NewSpeakerEmbedder; tests replace it).
	OpenVoiceModel func(model string) (voice.Embedder, error)
	// RecordPath records the next session's audio to a WAV (diagnostics).
	RecordPath string
	// OnStatus is called after state changes (may be nil).
	OnStatus func()
}

type command struct {
	name  string
	cfg   *config.Config
	done  chan struct{}
	print *PrintRequest // set by Print
}

// Daemon is safe to control from any goroutine via Send/Reconfigure.
type Daemon struct {
	opts Options
	conf atomic.Pointer[config.Config]
	log  Logger

	ctl     chan command
	pending *config.Config

	// Loop-owned engine and capture state.
	engines       *Engines
	engineErr     error
	source        audio.Source
	sourceErr     error
	nextSourceTry time.Time
	turn          Turn
	streamOpen    bool
	discardedTurn bool // a short wordless mid-session turn was discarded in this session
	lastPreview   string
	wakeKW        string
	preroll       [][]float32
	noiseFloor    float64
	sessionT0     time.Time
	sessionWarned bool
	smode         string              // this session's mode: dictation | meeting | collaborative
	raw           bool                // started by "raw": no snippets, cleanup or polish
	ptt           bool                // started by "ptt"; "ptt_stop" finishes it
	tailing       bool                // a release was heard; capturing the release tail
	tail          *audio.AdaptiveTail // adaptive release tail state
	recBuf        [][]float32
	recordDone    bool
	saveBuf       [][]float32 // whole dictation for the opt-in test set
	saveN         int
	saveOver      bool // past maxSaveAudio; this dictation is not saved
	recorder      *meeting.Recorder
	system        *systemChannel     // a meeting's system audio, when recorded
	stream        *transcript.Stream // the session's incremental transcript
	wakeSession   bool               // started by the wake phrase
	quiet         int                // blocks since the VAD last heard speech
	longPaused    bool               // this silence already finalized the transcript
	quit          bool
	tracker       *voice.Tracker // this dictation's background-voice measurements
	profile       cachedProfile

	voiceModel *voiceModel // speaker model for voice checks; shared with Settings

	// Shared with workers; guarded by mu.
	mu             sync.Mutex
	state          State
	enabled        bool
	token          int64
	alternates     []string // live recognizer's text per committed turn
	draftID        int64
	draftWarned    bool
	dictationCount int
	processing     []string // recordings being processed; deleted on cancel
	sessionMode    string
	startedAt      time.Time
	printReq       *PrintRequest // the caller waiting for this session's result
	printToken     int64
	lastText       string           // the last text delivered this run (paste_last)
	screenTerms    []screenctx.Term // Words-on-Screen terms snapped at session wake
	screenCacheKey string
	screenCacheK   *text.Known
	screenCacheM   *phonetic.Matcher
	yoloCancel     chan struct{} // closes on cancel/Escape during a pending YOLO delay

	jobs   *queue[func()]
	pastes *queue[*pasteItem]
	wg     sync.WaitGroup
	polish *llm.Client
}

// New creates a daemon; call Run to start capturing.
func New(o Options) *Daemon {
	d := &Daemon{opts: o, log: o.Log, ctl: make(chan command, 64), state: Idle, enabled: true,
		smode: config.ModeDictation, jobs: newQueue[func()](), pastes: newQueue[*pasteItem]()}
	if d.log == nil {
		d.log = nopLogger{}
	}
	d.setConfig(o.Config)
	d.voiceModel = newVoiceModel(o.OpenVoiceModel, d.log)
	d.wg.Add(2)
	go d.worker()
	go d.pasteLoop()
	return d
}

type nopLogger struct{}

func (nopLogger) Printf(string, ...any) {}

func (d *Daemon) cfg() *config.Config { return d.conf.Load() }

func (d *Daemon) setConfig(c *config.Config) {
	d.conf.Store(c)
	d.polish = &llm.Client{Endpoint: c.LLM.Endpoint, Model: c.LLM.Model, APIKeyEnv: c.LLM.APIKeyEnv}
}

// Send queues a control command: push, dictate, meeting, collaborative,
// raw, start, stop, toggle, cancel, ptt, ptt_stop, paste_last, identify,
// quit. It never blocks the caller.
func (d *Daemon) Send(name string) {
	select {
	case d.ctl <- command{name: name}:
	default:
		d.log.Printf("control queue full; dropped %s", name)
	}
}

// Reconfigure applies a new configuration as soon as the daemon is idle.
func (d *Daemon) Reconfigure(c *config.Config) {
	d.ctl <- command{name: "reload", cfg: c}
}

func (d *Daemon) getState() State {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.state
}

func (d *Daemon) setState(s State) {
	d.mu.Lock()
	d.state = s
	d.mu.Unlock()
	d.notify()
}

func (d *Daemon) notify() {
	if d.opts.OnStatus != nil {
		d.opts.OnStatus()
	}
}

// Status snapshots the daemon for the control socket and Settings.
func (d *Daemon) Status() Status {
	d.mu.Lock()
	defer d.mu.Unlock()
	s := Status{State: d.state, Mode: d.cfg().Meeting.Mode, Enabled: d.enabled}
	if d.state != Idle && !d.startedAt.IsZero() {
		s.SessionStart = float64(d.startedAt.UnixMilli()) / 1000
		s.Mode = d.sessionMode
	}
	return s
}

// EngineError reports why models could not be loaded (nil when ready).
func (d *Daemon) EngineError() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.engineErr
}

// SourceError reports why the microphone is unavailable (nil when fine).
func (d *Daemon) SourceError() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.sourceErr
}

// Run captures until ctx ends, a quit command arrives, or a file source is
// exhausted (after its session finishes processing).
func (d *Daemon) Run(ctx context.Context) error {
	defer d.closeSource()
	d.loadEngines()
	d.warmVoice()
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for !d.quit {
		if ctx.Err() != nil {
			return nil
		}
		if !d.wantSource() {
			d.closeSource()
			select {
			case <-ctx.Done():
				return nil
			case c := <-d.ctl:
				d.handle(c)
			case <-ticker.C:
			}
			continue
		}
		if d.source == nil && !d.openSource() {
			select {
			case <-ctx.Done():
				return nil
			case c := <-d.ctl:
				d.handle(c)
			case <-ticker.C:
			}
			continue
		}
		samples := make([]float32, blockSamples)
		if err := d.source.Read(samples); err != nil {
			if errors.Is(err, io.EOF) {
				d.finishInput()
				return nil
			}
			d.log.Printf("microphone error: %v", err)
			d.closeSource()
			d.mu.Lock()
			d.sourceErr = err
			d.mu.Unlock()
			if d.getState() == Listening {
				d.opts.Overlay.Show("Microphone stopped — finishing", "warn")
				d.finishCapture(false)
			}
			d.notify()
			continue
		}
		d.process(samples)
	}
	return nil
}

// process handles one 100 ms block. Commands are applied first: a reload
// may replace the engines or close the microphone, and a manual start must
// take its pre-roll from the blocks before this one (listen adds this one).
func (d *Daemon) process(samples []float32) {
	d.drainControl()
	e := d.engines
	if d.quit || e == nil || d.source == nil {
		return
	}
	e.VAD.Accept(samples)
	d.preroll = append(d.preroll, samples)
	total := 0
	for _, p := range d.preroll {
		total += len(p)
	}
	for total > int(prerollRing(d.cfg())*audio.SampleRate) && len(d.preroll) > 0 {
		total -= len(d.preroll[0])
		d.preroll = d.preroll[1:]
	}
	cfg := d.cfg()
	switch d.getState() {
	case Idle:
		// Nothing reads segments while idle; queued ones would hold every
		// utterance heard near the microphone in memory until the next session.
		e.VAD.Discard()
		d.mu.Lock()
		enabled := d.enabled
		d.mu.Unlock()
		if !enabled || !cfg.KWS.Enabled {
			return
		}
		labels, err := e.KWS.Accept(samples)
		if err != nil {
			d.log.Printf("keyword spotter: %v", err)
		}
		for _, kw := range labels {
			if kw == "SEND" {
				d.log.Printf("SEND ignored (idle)")
				continue
			}
			d.log.Printf("WAKE detected")
			d.wake("WAKE", cfg.Meeting.Mode, false)
			break
		}
	case Listening:
		if d.tailing {
			d.listenTail(samples)
		} else if d.smode != config.ModeDictation {
			d.listen(samples)
		} else {
			labels, err := e.KWS.Accept(samples)
			if err != nil {
				d.log.Printf("keyword spotter: %v", err)
			}
			switch {
			case contains(labels, "SEND"):
				d.log.Printf("SEND detected")
				d.finishCapture(true)
			case len(labels) > 0:
				d.log.Printf("WAKE ignored (in session)")
			default:
				d.listen(samples)
			}
		}
		d.checkSessionLimit(time.Now())
	}
}

func contains(xs []string, x string) bool {
	for _, v := range xs {
		if v == x {
			return true
		}
	}
	return false
}

// wantSource reports whether the microphone must be open.
func (d *Daemon) wantSource() bool {
	if d.engines == nil {
		return false
	}
	if d.opts.PersistentSource {
		return true
	}
	d.mu.Lock()
	state, enabled := d.state, d.enabled
	d.mu.Unlock()
	if state != Idle {
		return true
	}
	return enabled && d.cfg().KWS.Enabled
}

func (d *Daemon) openSource() bool {
	if time.Now().Before(d.nextSourceTry) {
		return false
	}
	src, err := d.opts.OpenSource(d.cfg())
	d.mu.Lock()
	repeated := err != nil && d.sourceErr != nil && d.sourceErr.Error() == err.Error()
	d.sourceErr = err
	d.mu.Unlock()
	if err != nil {
		if !repeated { // a machine without a microphone retries all day
			d.log.Printf("microphone unavailable: %v (retrying every 2 s)", err)
		}
		d.nextSourceTry = time.Now().Add(2 * time.Second)
		if d.getState() == Listening {
			d.opts.Overlay.Result(Result{Text: "Microphone unavailable", Style: "error", AutoClose: 3})
			d.cancelCapture()
		}
		d.notify()
		return false
	}
	d.source = src
	d.notify()
	return true
}

func (d *Daemon) closeSource() {
	if d.source != nil {
		_ = d.source.Close()
		d.source = nil
		d.preroll = nil
		if d.engines != nil {
			d.engines.VAD.Clear()
		}
	}
}

// finishInput ends a file-driven run: an open session finishes like Stop,
// then every queued turn, cleanup and paste completes.
func (d *Daemon) finishInput() {
	if d.getState() == Listening {
		d.finishCapture(false)
	}
	d.jobs.wait()
	d.pastes.wait()
	d.jobs.wait()
}

func (d *Daemon) loadEngines() {
	if d.opts.BuildEngines == nil {
		return
	}
	e, err := d.opts.BuildEngines(d.cfg())
	d.mu.Lock()
	d.engineErr = err
	d.mu.Unlock()
	if err != nil {
		d.log.Printf("speech models unavailable: %v", err)
		d.notify()
		return
	}
	d.engines = e
	d.submit(func() {
		if err := e.Refiner.Warm(); err != nil {
			d.log.Printf("final ASR unavailable: %v", err)
		}
	})
	d.log.Printf("tacita daemon ready")
	d.opts.Overlay.State("idle")
	d.opts.Overlay.Ready(true)
	d.notify()
}

// SetEngines installs pre-built engines (tests and headless tools).
func (d *Daemon) SetEngines(e *Engines) { d.engines = e }

func (d *Daemon) drainControl() {
	for {
		select {
		case c := <-d.ctl:
			d.handle(c)
		default:
			return
		}
	}
}

func (d *Daemon) handle(c command) {
	defer func() {
		if c.print != nil {
			close(c.print.result) // the command finished no session
		}
		d.applyPending()
		if c.done != nil {
			close(c.done)
		}
	}()
	switch c.name {
	case "reload":
		d.pending = c.cfg
		return
	case "quit":
		d.quit = true
		return
	case "identify":
		if d.getState() == Idle {
			d.mu.Lock()
			enabled := d.enabled
			d.mu.Unlock()
			d.opts.Overlay.Ready(enabled)
		}
		return
	case "toggle":
		d.mu.Lock()
		d.enabled = !d.enabled
		enabled := d.enabled
		state := d.state
		d.mu.Unlock()
		if !enabled && (state == Listening || state == Parsing) {
			d.cancelCapture()
		}
		if enabled {
			d.opts.Overlay.State("idle")
		} else {
			d.opts.Overlay.State("off")
		}
		d.log.Printf("tacita %s", map[bool]string{true: "on", false: "off"}[enabled])
		d.notify()
		return
	case "paste_last":
		// Pasting while a session is open would land in the middle of it.
		if d.getState() != Idle {
			d.opts.Overlay.Show("Finish the current session first", "warn")
			return
		}
		d.pastes.put(&pasteItem{again: true})
		return
	}
	d.mu.Lock()
	enabled := d.enabled
	d.mu.Unlock()
	if !enabled {
		return
	}
	if d.engines == nil {
		switch c.name {
		case "push", "ptt", "dictate", "meeting", "collaborative", "raw", "start":
			d.opts.Overlay.Result(Result{Text: "Finish setup in Settings", Style: "warn", AutoClose: 3, ShowText: true})
		}
		return
	}
	state := d.getState()
	// finish closes the open session; a printing command takes its result.
	finish := func() {
		if c.print != nil {
			d.attachPrint(c.print)
			c.print = nil
		}
		d.release()
	}
	switch c.name {
	case "push", "dictate", "meeting", "collaborative", "raw":
		// push uses the default mode; the others pick the session's mode.
		// While recording, any of them finishes the session.
		mode := d.cfg().Meeting.Mode
		if c.name != "push" {
			mode = map[string]string{"dictate": config.ModeDictation, "raw": config.ModeDictation,
				"meeting": config.ModeMeeting, "collaborative": config.ModeCollaborative}[c.name]
		}
		switch state {
		case Idle:
			if d.ensureSource() {
				raw := c.name == "raw"
				d.wake("", mode, raw)
				if raw {
					d.opts.Overlay.Show("Raw dictation", "info")
				}
			}
		case Listening:
			finish()
		}
	case "start":
		if state == Idle && d.ensureSource() {
			d.wake("", d.cfg().Meeting.Mode, false)
		}
	case "stop":
		if state == Listening {
			finish()
		}
	case "ptt":
		if state == Idle && d.ensureSource() {
			d.wake("", d.cfg().Meeting.Mode, false)
			d.ptt = true
		}
	case "ptt_stop":
		if d.ptt && state == Listening {
			finish()
		}
	case "cancel":
		if d.cancelPendingYolo() {
			d.opts.Overlay.Show("Auto-send cancelled", "info")
			d.log.Printf("tacita auto-send cancelled")
			return
		}
		if state == Listening || state == Parsing {
			d.cancelCapture()
			d.opts.Cues.Play("idle")
			d.log.Printf("tacita session cancelled")
		}
	}
}

// ensureSource opens the microphone on demand for a manual start.
func (d *Daemon) ensureSource() bool {
	if d.source != nil {
		return true
	}
	d.nextSourceTry = time.Time{}
	if !d.openSource() {
		d.opts.Overlay.Result(Result{Text: "Microphone unavailable", Style: "error", AutoClose: 3})
		d.opts.Cues.Play("error")
		return false
	}
	return true
}

// applyPending installs a queued configuration once idle.
func (d *Daemon) applyPending() {
	if d.pending == nil || d.getState() != Idle {
		return
	}
	next := d.pending
	d.pending = nil
	prev := d.cfg()
	d.setConfig(next)
	if engineConfigChanged(prev, next) || d.engines == nil {
		d.closeSource()
		if d.engines != nil {
			// A cancelled session's worker may still be inside a decoder;
			// let it return before the models are freed.
			d.jobs.wait()
			d.engines.Close()
			d.engines = nil
		}
		d.loadEngines()
	} else if prev.Audio.Device != next.Audio.Device {
		d.closeSource()
	}
	d.log.Printf("configuration applied")
	d.notify()
}

func engineConfigChanged(a, b *config.Config) bool {
	return a.VAD != b.VAD || a.KWS.ModelDir != b.KWS.ModelDir || a.KWS.Chunk != b.KWS.Chunk ||
		a.KWS.Score != b.KWS.Score || a.KWS.Threshold != b.KWS.Threshold ||
		a.KWS.WakePhrase != b.KWS.WakePhrase || a.KWS.EndPhrase != b.KWS.EndPhrase ||
		a.ASR != b.ASR || a.Meeting.SegmentationModel != b.Meeting.SegmentationModel ||
		a.Meeting.EmbeddingModel != b.Meeting.EmbeddingModel || a.Meeting.EchoModel != b.Meeting.EchoModel
}

// submit queues an ordered background job.
func (d *Daemon) submit(job func()) { d.jobs.put(job) }

func (d *Daemon) worker() {
	defer d.wg.Done()
	for {
		job, ok := d.jobs.get()
		if !ok {
			return
		}
		job()
	}
}

// Close cancels an active capture, finishes accepted work and stops workers.
func (d *Daemon) Close() {
	if d.getState() == Listening {
		d.cancelCapture()
	}
	d.stopRecording()
	d.jobs.wait()
	d.jobs.close()
	d.pastes.wait()
	d.pastes.close()
	d.wg.Wait()
	if d.engines != nil {
		d.engines.Close()
	}
	d.voiceModel.close()
}
