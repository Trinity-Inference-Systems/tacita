package daemon

import (
	"fmt"
	"math"
	"os"
	"strings"
	"time"

	"gitlab.com/integral-inference/tacita/internal/audio"
	"gitlab.com/integral-inference/tacita/internal/config"
	"gitlab.com/integral-inference/tacita/internal/meeting"
	"gitlab.com/integral-inference/tacita/internal/speech"
	"gitlab.com/integral-inference/tacita/internal/transcript"
)

// shortTurn bounds turns that need recognized words to count (seconds).
const shortTurn = 1.2

// previewTail shows the latest tentative words in readable case. The
// streaming decoder emits capitals; the final text is properly cased.
func previewTail(text string) string {
	words := strings.Fields(text)
	if len(words) > 6 {
		words = words[len(words)-6:]
	}
	tail := strings.Join(words, " ")
	if tail == strings.ToUpper(tail) {
		tail = strings.ToLower(tail)
	}
	return tail
}

// wake opens a session in mode. keyword is "WAKE" for a spoken trigger.
// When raw is true, custom words, Words on Screen, and decoder boosting are skipped.
func (d *Daemon) wake(keyword, mode string, raw bool) {
	if mode != config.ModeDictation {
		if err := d.engines.Meeting.CheckModels(); err != nil {
			d.log.Printf("%s unavailable (%v)", mode, err)
			d.opts.Overlay.Result(Result{Text: "Download the speaker models in Settings", Style: "error", AutoClose: 3.5, ShowText: true})
			return
		}
		rec, err := meeting.NewRecorder("")
		if err != nil {
			d.log.Printf("%s storage unavailable (%v)", mode, err)
			d.opts.Overlay.Result(Result{Text: "Audio storage unavailable", Style: "error", AutoClose: 3, ShowText: true})
			return
		}
		d.recorder = rec
		if mode == config.ModeMeeting {
			d.openSystem(rec)
		}
	}
	d.mu.Lock()
	d.token++
	token := d.token
	d.alternates = nil
	d.screenTerms = nil
	d.draftID = 0
	d.draftWarned = false
	d.dictationCount = 0
	d.sessionMode = mode
	d.startedAt = time.Now()
	d.mu.Unlock()
	if !raw && mode == config.ModeDictation && d.cfg().Dictation.ScreenContext {
		d.captureScreenContext(token)
	}
	d.wakeKW = keyword
	// The trigger's own audio is a VAD segment; discard it so it cannot
	// close the session immediately.
	d.engines.VAD.PopSegments()
	d.opts.Overlay.SessionOpen(mode)
	d.opts.Overlay.State("listening")
	switch mode {
	case config.ModeMeeting:
		d.opts.Overlay.Show("Meeting recording", "info")
	case config.ModeCollaborative:
		d.opts.Overlay.Show("Collaborative recording", "info")
	}
	d.opts.Cues.Play("listening")
	d.smode, d.ptt, d.raw = mode, false, raw
	// A spoken trigger opens the turn empty so wake audio is never
	// transcribed. A key or click keeps a moment of pre-trigger audio so
	// speech that began with the press is not clipped. Either way the
	// stream opens at the first confirmed speech.
	d.turn.Open()
	d.tailing = false
	if keyword == "" {
		for _, p := range d.preroll {
			d.turn.Add(p)
		}
		d.turn.RetainLast(d.cfg().Audio.PreRoll)
	}
	d.startTranscript(token, mode, keyword == "WAKE", raw)
	d.streamOpen = false
	d.discardedTurn = false
	d.lastPreview = ""
	d.sessionT0 = time.Now()
	d.sessionWarned = false
	d.noiseFloor = roomFloor(d.preroll)
	if d.opts.RecordPath != "" && !d.recordDone && d.recBuf == nil {
		d.recBuf = append([][]float32{}, d.preroll...)
	}
	if keyword == "" {
		d.armSaveAudio(d.preroll)
	} else {
		d.armSaveAudio(nil)
	}
	d.setState(Listening)
}

// meterSamples is the audio behind each waveform level (20 ms).
const meterSamples = audio.SampleRate / 50

// roomFloor estimates the background level from the pre-roll: the quietest
// block, which is room noise even if speech began before the trigger.
func roomFloor(blocks [][]float32) float64 {
	floor := 0.0
	for i, b := range blocks {
		if r := audio.RMS(b); i == 0 || r < floor {
			floor = r
		}
	}
	return floor
}

// longPause is the silence after which everything said is complete.
const longPause = 1.5

// decoder decodes a transcript window with the offline recognizer.
func (d *Daemon) decoder() transcript.Decoder {
	return d.decoderFor(0, "", false)
}

// decoderFor decodes a transcript window for a session, passing active custom
// vocabulary and Words-on-Screen terms into native PhraseBoost decoders except
// during raw dictation.
func (d *Daemon) decoderFor(token int64, mode string, raw bool) transcript.Decoder {
	refiner := d.engines.Refiner
	vr, hasVocab := refiner.(vocabRefiner)
	return func(samples []float32) ([]transcript.Token, error) {
		norm := audio.Normalized(samples)
		var (
			toks []speech.Token
			err  error
		)
		if !raw && hasVocab {
			if vocab := d.sessionBoostTerms(token, mode); len(vocab) > 0 {
				toks, err = vr.RecognizeWithVocab(norm, vocab)
			} else {
				toks, err = refiner.Recognize(norm)
			}
		} else {
			toks, err = refiner.Recognize(norm)
		}
		out := make([]transcript.Token, len(toks))
		for i, t := range toks {
			out[i] = transcript.Token{Text: t.Text, Start: t.Start, LogProb: t.LogProb}
		}
		return out, err
	}
}

// startTranscript opens the session's incremental transcript. Dictation
// starts it with the turn's retained onset and keeps a recoverable draft;
// meeting transcripts start with the recording so word times match its
// audio.
func (d *Daemon) startTranscript(token int64, mode string, wake, raw bool) {
	var opts transcript.Options
	if mode == config.ModeDictation {
		opts.OnUpdate = func(toks []transcript.Token) { d.saveDraft(token, transcript.Text(toks), wake) }
		if !raw {
			// Building the phonetic matcher after a words change overlaps speech.
			go d.warmKnownWords()
		}
	}
	if d.stream != nil {
		d.stream.Cancel() // a session that ended without handing its transcript on
	}
	d.stream = transcript.New(d.decoderFor(token, mode, raw), opts)
	if mode == config.ModeDictation {
		onset := d.turn.Audio()
		d.stream.Append(onset, false)
		d.startTracker()
		if d.tracker != nil {
			d.tracker.Add(onset, false)
		}
	}
	d.wakeSession = wake
	d.quiet, d.longPaused = 0, false
}

// saveDraft keeps the session's text so far recoverable. Called from the
// transcript's decoding goroutine.
func (d *Daemon) saveDraft(token int64, draft string, wake bool) {
	if wake {
		draft = stripLeading(draft, d.cfg().KWS.WakePhrase)
	}
	if draft == "" {
		return
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.token != token {
		return
	}
	cfg := d.cfg()
	if cfg.IsMultilingualModel() && cfg.UI.LivePreview && draft != d.lastPreview {
		d.lastPreview = draft
		d.opts.Overlay.Preview(previewTail(draft))
	}
	id, err := d.opts.Recovery.Spool("draft", draft, d.sessionMode, "")
	if err != nil {
		d.log.Printf("    live draft recovery unavailable (%v)", err)
		if !d.draftWarned {
			d.draftWarned = true
			d.opts.Overlay.Show("Draft recovery unavailable", "warn")
		}
		return
	}
	if d.draftID != 0 {
		d.opts.Recovery.Drop(d.draftID)
	}
	d.draftID = id
}

// listen consumes one block of an open session.
func (d *Daemon) listen(samples []float32) {
	cfg := d.cfg()
	e := d.engines
	if d.smode != config.ModeDictation && d.recorder != nil {
		if err := d.recorder.Append(samples); err != nil {
			d.log.Printf("meeting recording interrupted (%v)", err)
			d.opts.Overlay.Show("Audio storage failed — saving captured portion", "warn")
			d.finishSession(nil, false)
			return
		}
	}
	var sys []float32
	if c := d.system; c != nil {
		var err error
		if sys, err = c.listen(len(samples)); err != nil {
			d.log.Printf("meeting recording interrupted (%v)", err)
			d.opts.Overlay.Show("Audio storage failed — saving captured portion", "warn")
			d.finishSession(nil, false)
			return
		}
		if !c.warned && c.src.Stopped() {
			c.warned = true
			d.log.Printf("system audio stopped")
			d.opts.Overlay.Show("System audio stopped — microphone only", "warn")
		}
	}
	if d.recBuf != nil {
		d.recBuf = append(d.recBuf, samples)
	}
	d.keepSaveAudio(samples)
	speech := e.VAD.IsSpeech()
	if d.stream != nil {
		d.stream.Append(samples, speech)
		if d.tracker != nil {
			d.tracker.Add(samples, speech)
		}
		if speech {
			d.quiet, d.longPaused = 0, false
		} else if d.quiet++; !d.longPaused && float64(d.quiet*blockSamples)/audio.SampleRate >= longPause {
			d.stream.Pause(true)
			d.longPaused = true
		}
	}
	if !speech && !d.streamOpen {
		// Track the room: drop quickly to a quieter floor, rise slowly.
		rms := audio.RMS(samples)
		k := 0.05
		if rms < d.noiseFloor {
			k = 0.5
		}
		d.noiseFloor += k * (rms - d.noiseFloor)
	}
	// The waveform shows each 20 ms above the room's noise floor without
	// waiting for the VAD, so quiet syllables move it as they are spoken.
	// System audio has no room noise; the call moves it while you listen.
	for k := 0; k < len(samples); k += meterSamples {
		end := min(k+meterSamples, len(samples))
		level := math.Max(0, audio.RMS(samples[k:end])-1.5*d.noiseFloor)
		if sys != nil {
			level = math.Max(level, audio.RMS(sys[k:end]))
		}
		d.opts.Overlay.Level(level)
	}
	d.turn.Add(samples)
	if !d.streamOpen && !speech {
		d.turn.RetainLast(prerollRing(cfg))
	}
	partial := ""
	if !d.streamOpen {
		if !(d.turn.IsOpen() && speech) {
			if len(e.VAD.PopSegments()) > 0 {
				d.keepListening() // blip: discard its buffered audio
			}
			return
		}
		// VAD-gated open: the buffered onset seeds the stream once; only a
		// wake-triggered turn can contain wake-tail overlap to drop.
		e.Streaming.NewStream()
		d.streamOpen = true
		seed := d.turn.Audio()
		drop := 0
		if d.wakeKW != "" {
			drop = int(cfg.Turn.FrontDrop * audio.SampleRate)
		}
		if len(seed) > drop {
			partial = e.Streaming.Accept(seed[drop:])
		}
	} else {
		partial = e.Streaming.Accept(samples)
	}
	if partial != "" && cfg.UI.LivePreview && partial != d.lastPreview {
		d.lastPreview = partial
		d.opts.Overlay.Preview(previewTail(partial))
	}
	// Turn authority: a VAD endpoint (min_silence_duration) or the per-turn
	// cap commits the turn. Neither closes the session.
	segs := e.VAD.PopSegments()
	long := false
	for _, s := range segs {
		long = long || s >= 0.5
	}
	switch {
	case long:
		d.log.Printf("    segpop dur=%.2fs", segs[len(segs)-1])
		d.commitTurn(false, false)
	case len(segs) > 0:
		d.keepListening() // blip: do not seed the next turn with it
	case d.turn.IsOpen() && d.turn.Seconds() >= cfg.Turn.MaxSec:
		d.log.Printf("    turn cap %.1fs", d.turn.Seconds())
		d.commitTurn(false, false)
	}
}

// keepListening starts a fresh turn within the open session.
func (d *Daemon) keepListening() {
	d.turn.Open()
	d.engines.VAD.Clear()
	d.streamOpen = false
	d.setState(Listening)
	d.opts.Overlay.State("listening")
	d.preroll = nil
	d.lastPreview = ""
	d.wakeKW = ""
}

// commitTurn ends a VAD-ended turn, or the whole session when closeSession.
func (d *Daemon) commitTurn(closeSession, submit bool) {
	if !d.turn.IsOpen() || !d.streamOpen {
		// No stream means VAD never confirmed speech in this turn;
		// finalizing the previous stream would paste its text twice.
		// On an explicit manual Stop with no prior turns yet, still let the
		// offline recognizer inspect audio that had voice-like energy so a
		// crisp 1-word push-say-push faster than Silero VAD's 250 ms trigger
		// is not dropped as nothing heard.
		if closeSession {
			var turnAudio []float32
			if d.smode == config.ModeDictation && !d.wakeSession && !d.discardedTurn && d.stream != nil && d.stream.HasVoiced() {
				d.mu.Lock()
				if d.dictationCount == 0 {
					d.dictationCount = 1
					turnAudio = d.turn.Audio()
				}
				d.mu.Unlock()
			}
			d.afterTurn(true, turnAudio, submit)
		} else if d.turn.IsOpen() {
			d.keepListening()
		}
		return
	}
	turnAudio := d.turn.Audio()
	d.turn.Close()
	d.streamOpen = false
	d.setState(Parsing)
	if closeSession {
		d.opts.Overlay.State("processing")
	}
	manualClose := closeSession && d.wakeKW == ""
	minTurnSec := 0.5
	if manualClose {
		minTurnSec = 0.25
	}
	if float64(len(turnAudio))/audio.SampleRate < minTurnSec {
		if closeSession {
			d.afterTurn(true, nil, submit)
		} else {
			d.keepListening() // blip
		}
		return
	}
	cfg := d.cfg()
	if d.smode != config.ModeDictation {
		d.wakeKW = ""
		if !closeSession {
			d.stream.Pause(false)
		}
		d.afterTurn(closeSession, nil, false)
		return
	}
	// The live recognizer's text backs up the transcript and gives the
	// optional polish an independent hypothesis (disabled for multilingual
	// Parakeet Ultra so zh-en Zipformer never discards EU turns or pollutes <ALTERNATE_ASR>).
	kw := d.wakeKW
	d.wakeKW = ""
	seconds := float64(len(turnAudio)) / audio.SampleRate
	if cfg.IsMultilingualModel() {
		d.log.Printf("turn capture=%.1fs close=%v (multilingual direct)", seconds, closeSession)
		d.discardedTurn = false
		d.mu.Lock()
		d.dictationCount++
		d.mu.Unlock()
		if !closeSession {
			d.stream.Pause(false)
		}
		d.afterTurn(closeSession, turnAudio, submit)
		return
	}
	final := d.engines.Streaming.Finalize(cfg.Turn.TailS)
	final = strings.TrimSpace(d.stripPhrases(final, kw == "WAKE", closeSession, submit))
	d.log.Printf("turn capture=%.1fs close=%v final=%q", seconds, closeSession, final)
	// A short mid-session or wake-triggered turn in which the streaming
	// decoder heard no words is breath, a click or the wake phrase's tail.
	// An explicit manual Stop (push-say-push) skips this gate so quick 1-2
	// word utterances are still decoded by the offline Parakeet model even
	// when the streaming Zipformer misses them.
	if final == "" && seconds < shortTurn && (!closeSession || kw == "WAKE") {
		d.log.Printf("    discarded %.1fs turn without words", seconds)
		d.discardedTurn = true
		if closeSession {
			d.afterTurn(true, nil, submit)
		} else {
			d.keepListening()
		}
		return
	}
	d.discardedTurn = false
	d.mu.Lock()
	d.dictationCount++
	if final != "" {
		d.alternates = append(d.alternates, final)
	}
	d.mu.Unlock()
	if !closeSession {
		d.stream.Pause(false)
	}
	d.afterTurn(closeSession, turnAudio, submit)
}

func (d *Daemon) stripPhrases(text string, wake, closing, spokenEnd bool) string {
	cfg := d.cfg()
	if wake {
		text = stripLeading(text, cfg.KWS.WakePhrase)
	}
	if closing {
		text = stripEnd(text, cfg.KWS.EndPhrase, spokenEnd)
	}
	return text
}

func (d *Daemon) afterTurn(closeSession bool, turnAudio []float32, submit bool) {
	if closeSession {
		d.finishSession(turnAudio, submit)
	} else {
		d.keepListening()
	}
}

// finishCapture stops the active session (Stop / spoken end phrase).
func (d *Daemon) finishCapture(submit bool) {
	d.tailing = false
	d.tail = nil
	if d.smode != config.ModeDictation {
		d.finishSession(nil, false)
		return
	}
	d.commitTurn(true, submit)
}

// prerollRing is how much audio is kept from before a start (and, during a
// session, before speech is confirmed): at least the configured pre-roll.
func prerollRing(cfg *config.Config) float64 {
	return math.Max(0.6, cfg.Audio.PreRoll)
}

// release finishes the session for a key or click (Stop, push-to-talk
// release). A dictation first keeps capturing at least audio.release_tail
// seconds; with audio.adaptive_release_tail enabled, quiet releases end right
// away while active trailing speech extends up to audio.max_release_tail so
// final syllables are not clipped. A second release ends the tail immediately.
func (d *Daemon) release() {
	cfg := d.cfg()
	if d.smode != config.ModeDictation || cfg.Audio.ReleaseTail <= 0 || d.tailing {
		d.finishCapture(false)
		return
	}
	d.tail = audio.NewAdaptiveTail(cfg.Audio.ReleaseTail, cfg.Audio.MaxReleaseTail, cfg.Audio.AdaptiveReleaseTail, d.noiseFloor)
	d.tailing = true
}

// listenTail consumes one block of the release tail, then finishes once the
// adaptive tail controller sees quiet (or reaches max_release_tail).
func (d *Daemon) listenTail(samples []float32) {
	d.listen(samples)
	if d.tailing && d.getState() == Listening && d.tail.Consume(samples) {
		d.finishCapture(false)
	}
}

func (d *Daemon) finishSession(turnAudio []float32, submit bool) {
	if d.smode != config.ModeDictation {
		d.finishMeetingSession()
		return
	}
	d.mu.Lock()
	count := d.dictationCount
	token := d.token
	d.mu.Unlock()
	if count == 0 {
		d.failPrint(token, ErrNothingHeard)
		d.cancelCapture()
		return
	}
	d.turn.Close()
	d.stopRecording()
	d.setState(Parsing)
	d.opts.Overlay.State("processing")
	d.opts.Overlay.Processing("Transcribing")
	mode, stream, wake := d.smode, d.stream, d.wakeSession
	if d.raw {
		mode = rawMode
	}
	d.stream = nil
	tracker := d.tracker
	d.tracker = nil
	if tracker != nil {
		tracker.Flush()
	}
	saved := d.takeSaveAudio()
	d.submit(func() { d.finishDictation(token, stream, tracker, wake, turnAudio, saved, mode, submit) })
}

func (d *Daemon) finishMeetingSession() {
	rec := d.recorder
	d.recorder = nil
	if rec == nil {
		return
	}
	d.mu.Lock()
	token := d.token
	d.mu.Unlock()
	if rec.Samples() < audio.SampleRate/2 {
		_ = rec.Discard()
		d.failPrint(token, ErrNothingHeard)
		d.cancelCapture()
		return
	}
	path, err := rec.Close()
	var system *systemTake
	if c := d.system; c != nil {
		d.system = nil
		system = c.finish(d.log)
	}
	if err != nil {
		d.log.Printf("%s audio close failed (%v); kept %s", d.smode, err, path)
		d.opts.Overlay.Result(Result{Text: "Audio not finalized — recording kept", Style: "error", AutoClose: 4, ShowText: true})
		d.failPrint(token, fmt.Errorf("audio not finalized; recording kept at %s", path))
		d.stream.Cancel()
		d.stream = nil
		if system != nil {
			system.stream.Cancel()
		}
		d.finishUI(token)
		return
	}
	d.mu.Lock()
	d.processing = []string{path}
	if system != nil {
		d.processing = append(d.processing, system.path)
	}
	d.mu.Unlock()
	d.turn.Close()
	d.stopRecording()
	d.setState(Parsing)
	d.opts.Overlay.State("processing")
	d.opts.Overlay.Processing("Identifying speakers")
	stream := d.stream
	d.stream = nil
	if d.smode == config.ModeCollaborative {
		d.submit(func() { d.processCollaborative(token, path, stream) })
	} else {
		d.submit(func() { d.processMeeting(token, path, stream, system) })
	}
}

// cancelCapture discards the active session without saving cancelled speech.
func (d *Daemon) cancelCapture() {
	d.saveBuf, d.saveN, d.saveOver = nil, 0, false
	d.tailing = false
	d.tail = nil
	if rec := d.recorder; rec != nil {
		d.recorder = nil
		if err := rec.Discard(); err != nil {
			d.log.Printf("meeting discard failed (%v)", err)
		}
	}
	if c := d.system; c != nil {
		d.system = nil
		c.discard(d.log)
	}
	if d.tracker != nil {
		d.tracker.Close()
		d.tracker = nil
	}
	d.mu.Lock()
	for _, p := range d.processing {
		_ = os.Remove(p)
	}
	d.processing = nil
	waiting := d.takePrintLocked(d.token)
	d.token++
	d.alternates = nil
	if d.draftID != 0 {
		d.opts.Recovery.Drop(d.draftID)
		d.draftID = 0
	}
	d.dictationCount = 0
	d.startedAt = time.Time{}
	d.mu.Unlock()
	if waiting != nil {
		waiting.deliver(Printed{Err: ErrCancelled})
	}
	d.opts.Overlay.Clear()
	if d.stream != nil {
		d.stream.Cancel()
		d.stream = nil
	}
	d.turn.Close()
	d.streamOpen = false
	d.stopRecording()
	d.opts.Overlay.SessionClose()
	d.opts.Overlay.State("idle")
	d.setState(Idle)
}

// finishUI returns to idle once the session identified by token completes.
func (d *Daemon) finishUI(token int64) {
	d.mu.Lock()
	if d.token != token {
		d.mu.Unlock()
		return
	}
	waiting := d.takePrintLocked(token)
	d.alternates = nil
	d.draftID = 0
	d.dictationCount = 0
	d.startedAt = time.Time{}
	d.state = Idle
	d.mu.Unlock()
	if waiting != nil {
		waiting.deliver(Printed{Err: ErrNothingHeard})
	}
	d.opts.Overlay.State("idle")
	d.opts.Overlay.SessionClose()
	d.notify()
	// A configuration change that arrived mid-session applies now.
	select {
	case d.ctl <- command{name: "noop"}:
	default:
	}
}

// checkSessionLimit warns once before the ceiling, then finishes.
func (d *Daemon) checkSessionLimit(now time.Time) {
	if d.getState() != Listening {
		return
	}
	elapsed := now.Sub(d.sessionT0).Seconds()
	maxS := d.cfg().Dictation.SessionMaxS
	switch {
	case elapsed >= maxS:
		d.log.Printf("session max reached — finalizing")
		d.opts.Overlay.Show("Session limit reached — finishing "+d.smode, "warn")
		d.finishCapture(false)
		d.opts.Cues.Play("idle")
	case !d.sessionWarned && elapsed >= maxS-math.Min(60, maxS*0.1):
		d.sessionWarned = true
		d.opts.Overlay.Show("Session ending soon — press Stop to finish", "warn")
		d.opts.Cues.Play("input")
	}
}

// stopRecording writes the one-shot diagnostic recording, if armed.
func (d *Daemon) stopRecording() {
	if d.recBuf == nil {
		return
	}
	buf := d.recBuf
	d.recBuf = nil
	d.recordDone = true
	if d.opts.RecordPath == "" || len(buf) == 0 {
		return
	}
	var all []float32
	for _, b := range buf {
		all = append(all, b...)
	}
	if err := audio.WriteWAV(d.opts.RecordPath, all, audio.SampleRate); err != nil {
		d.log.Printf("record failed: %v", err)
		return
	}
	d.log.Printf("recorded: %s (%.1fs)", d.opts.RecordPath, float64(len(all))/audio.SampleRate)
}
