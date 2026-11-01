package daemon

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"gitlab.com/integral-inference/dictatr/internal/audio"
	"gitlab.com/integral-inference/dictatr/internal/config"
	"gitlab.com/integral-inference/dictatr/internal/insert"
	"gitlab.com/integral-inference/dictatr/internal/llm"
	"gitlab.com/integral-inference/dictatr/internal/meeting"
	"gitlab.com/integral-inference/dictatr/internal/text"
	"gitlab.com/integral-inference/dictatr/internal/transcript"
)

func stripLeading(t, phrase string) string { return text.StripLeadingPhrase(t, phrase) }

func stripEnd(t, phrase string, spoken bool) string {
	if spoken {
		return text.StripSpokenEndPhrase(t, phrase)
	}
	return text.StripEndPhrase(t, phrase)
}

// outcome records one dictation for the log.
type outcome struct {
	final      string
	inserted   bool
	unverified bool
	label      string
	result     insert.Result
}

// rawMode labels a raw dictation in history and recovery.
const rawMode = "raw"

type pasteItem struct {
	text      string
	ev        *outcome
	submit    insert.Submit
	recoverID int64
	samples   []float32 // dictation audio kept for a failed paste
	wav       string    // collaborative recording, deleted once text is safe
	mode      string
	token     int64
	again     bool // paste the last delivered text (paste_last)
}

// finishDictation completes the session's transcript, cleans and polishes
// it once (a raw dictation only drops its wake and end phrases), saves the
// commit for recovery and queues a single paste.
func (d *Daemon) finishDictation(token int64, stream *transcript.Stream, wake bool, samples []float32,
	mode string, submit bool) {
	toks, err := stream.Finish()
	if errors.Is(err, transcript.ErrCancelled) {
		return
	}
	d.mu.Lock()
	if d.token != token {
		d.mu.Unlock()
		return
	}
	alternate := strings.TrimSpace(strings.Join(d.alternates, " "))
	d.mu.Unlock()
	// The live text stands in only when the final decode failed: when it
	// heard no words, the live recognizer's text is a laugh or a cough
	// rendered as filler ("嘿嘿").
	joined := ""
	if err != nil {
		d.log.Printf("    final ASR failed (%v); live transcript fallback", err)
		joined, alternate = alternate, ""
	} else if joined = strings.TrimSpace(d.stripPhrases(transcript.Text(toks), wake, true, submit)); joined != "" {
		d.log.Printf("    final:    %q", joined)
	}
	result := joined
	if mode != rawMode {
		result = d.refine(token, joined, alternate)
	}
	ev := &outcome{final: joined}
	sub := insert.SubmitAuto
	if submit {
		sub = insert.SubmitEnter
	}
	d.mu.Lock()
	if d.token != token {
		d.mu.Unlock()
		return
	}
	if result != "" {
		id, err := d.opts.Recovery.Spool("commit", result, mode, "")
		if err != nil {
			d.log.Printf("    recovery storage unavailable (%v)", err)
			id = 0
			d.opts.Overlay.Show("Recovery unavailable — finishing paste", "warn")
		}
		if id != 0 && d.draftID != 0 {
			d.opts.Recovery.Drop(d.draftID)
			d.draftID = 0
		}
		d.pastes.put(&pasteItem{text: result, ev: ev, submit: sub, recoverID: id, samples: samples,
			mode: mode, token: token})
		d.mu.Unlock()
		return
	}
	d.mu.Unlock()
	ev.label = "Didn't understand"
	d.opts.Overlay.Result(Result{Text: "Didn't catch that", Style: "error", AutoClose: 2})
	d.finishUI(token)
	d.printOutcome(ev)
}

// refine applies snippets, or vocabulary/filler/emoji cleanup and the
// optional polish.
func (d *Daemon) refine(token int64, joined, alternate string) string {
	cfg := d.cfg()
	words, err := text.LoadMap(cfg.VocabularyPath())
	if err != nil {
		d.log.Printf("vocabulary unavailable (%v)", err)
	}
	snippets, err := text.LoadMap(cfg.SnippetsPath())
	if err != nil {
		d.log.Printf("snippets unavailable (%v)", err)
	}
	if snippet, ok := text.SnippetMatch(joined, snippets); ok {
		return snippet
	}
	result := joined
	if result != "" && cfg.Polish.Deterministic {
		opts := text.Options{Words: words, Filler: cfg.Polish.Filler, Emoji: cfg.Polish.Emoji}
		result = text.Cleanup(result, opts)
		alternate = text.Cleanup(alternate, opts)
	}
	if strings.EqualFold(result, alternate) {
		alternate = ""
	}
	if result != "" {
		result = d.polishText(token, result, alternate, words)
	}
	return result
}

// polishText runs the optional LLM copy-edit on short sessions only; a
// 600-token completion cannot cover an hour-long transcript. The streaming
// hypothesis gives the model independent evidence for contextual homophones.
func (d *Daemon) polishText(token int64, primary, alternate string, vocabulary map[string]string) string {
	cfg := d.cfg()
	if !cfg.Polish.Enabled || cfg.LLM.Endpoint == "" || len(primary) < 8 || len(primary) > 6000 {
		return primary
	}
	d.opts.Overlay.Processing("Polishing")
	system, user := text.PolishPrompt(primary, alternate, vocabulary)
	client := d.polish
	out, err := client.Complete(context.Background(), llm.Request{System: system, User: user,
		MaxTokens: 600, Temperature: 0.2, Timeout: 12 * time.Second})
	if err != nil {
		d.log.Printf("    polish unavailable (%v)", err)
		return primary
	}
	d.mu.Lock()
	stale := d.token != token
	d.mu.Unlock()
	if stale {
		return primary
	}
	return text.PolishGuard(primary, out)
}

func (d *Daemon) cancelledFunc(token int64) func() bool {
	return func() bool {
		d.mu.Lock()
		defer d.mu.Unlock()
		return d.token != token
	}
}

// sessionTokens finishes a meeting transcript; a failed last window still
// leaves everything decoded before it.
func (d *Daemon) sessionTokens(stream *transcript.Stream) ([]transcript.Token, error) {
	toks, err := stream.Finish()
	if err != nil && !errors.Is(err, transcript.ErrCancelled) {
		d.log.Printf("    final ASR window failed (%v)", err)
		err = nil
	}
	return toks, err
}

// processMeeting publishes the transcript (and summary) without pasting; a
// printing caller receives the notes path.
func (d *Daemon) processMeeting(token int64, recording string, stream *transcript.Stream) {
	cancelled := d.cancelledFunc(token)
	proc := d.meetingProcessor()
	toks, err := d.sessionTokens(stream)
	res := meeting.Result{}
	if err == nil {
		res, err = proc.Process(recording, toks, cancelled)
	}
	switch {
	case errors.Is(err, meeting.ErrCancelled), errors.Is(err, transcript.ErrCancelled):
		_ = os.Remove(recording)
		return
	case err != nil:
		if !cancelled() {
			d.log.Printf("meeting processing failed (%v); audio: %s", err, recording)
			d.opts.Overlay.Result(Result{Text: "Meeting processing failed — audio kept", Style: "error", AutoClose: 4})
			d.opts.Cues.Play("error")
			d.failPrint(token, fmt.Errorf("meeting processing failed; audio kept at %s", recording))
		}
	default:
		if cancelled() {
			_ = os.Remove(res.Document)
			return
		}
		d.log.Printf("meeting transcript saved: %s", res.Document)
		if res.SummaryErr != nil {
			d.log.Printf("meeting summary unavailable (%v)", res.SummaryErr)
			d.opts.Overlay.Result(Result{Text: "Transcript saved; summary unavailable", Style: "warn",
				AutoClose: 4, ShowText: true, Reveal: res.Document})
			d.opts.Cues.Play("error")
		} else {
			d.opts.Overlay.Result(Result{Text: "Meeting notes saved", Style: "ok", AutoClose: 4,
				ShowText: true, Reveal: res.Document})
			d.opts.Cues.Play("executed")
		}
		if r := d.takePrint(token); r != nil {
			r.deliver(Printed{Text: res.Document})
		}
	}
	if !cancelled() {
		d.mu.Lock()
		d.processingPath = ""
		d.mu.Unlock()
		d.finishUI(token)
	}
}

// processCollaborative labels speakers after Stop and pastes one editable,
// speaker-labelled draft. The private WAV is kept until the text is safe.
func (d *Daemon) processCollaborative(token int64, recording string, stream *transcript.Stream) {
	cancelled := d.cancelledFunc(token)
	queued := false
	defer func() {
		if !queued && !cancelled() {
			d.mu.Lock()
			d.processingPath = ""
			d.mu.Unlock()
			d.finishUI(token)
		}
	}()
	err := func() error {
		toks, err := d.sessionTokens(stream)
		if err != nil {
			return err
		}
		if cancelled() {
			return meeting.ErrCancelled
		}
		samples, rate, err := audio.ReadWAV(recording)
		if err != nil {
			return err
		}
		if rate != audio.SampleRate {
			return errors.New("unexpected sample rate in collaborative recording")
		}
		lines, err := d.meetingProcessor().Label(samples, toks, cancelled)
		if err != nil {
			return err
		}
		if cancelled() {
			return meeting.ErrCancelled
		}
		cfg := d.cfg()
		opts := text.Options{}
		if cfg.Polish.Deterministic {
			words, _ := text.LoadMap(cfg.VocabularyPath())
			opts = text.Options{Words: words, Filler: cfg.Polish.Filler, Emoji: cfg.Polish.Emoji}
		}
		draft := meeting.CollaborativeText(lines, opts)
		if draft == "" {
			return errors.New("no intelligible speech found")
		}
		d.mu.Lock()
		defer d.mu.Unlock()
		if d.token != token {
			return meeting.ErrCancelled
		}
		id, err := d.opts.Recovery.Spool("commit", draft, config.ModeCollaborative, "")
		if err != nil {
			d.log.Printf("    collaborative recovery unavailable (%v)", err)
			id = 0
			d.opts.Overlay.Show("Recovery unavailable — finishing paste", "warn")
		}
		d.pastes.put(&pasteItem{text: draft, ev: &outcome{}, submit: insert.SubmitNever, recoverID: id,
			wav: recording, mode: config.ModeCollaborative, token: token})
		queued = true
		return nil
	}()
	switch {
	case errors.Is(err, meeting.ErrCancelled), errors.Is(err, transcript.ErrCancelled):
		_ = os.Remove(recording)
	case err != nil && !cancelled():
		d.log.Printf("collaborative processing failed (%v); audio: %s", err, recording)
		d.opts.Overlay.Result(Result{Text: "Transcription failed — audio kept", Style: "error", AutoClose: 4})
		d.opts.Cues.Play("error")
		d.failPrint(token, fmt.Errorf("transcription failed; audio kept at %s", recording))
	}
}

// meetingProcessor returns the speaker pipeline with the current summary
// endpoint (summary settings apply without reloading models). Worker only.
func (d *Daemon) meetingProcessor() *meeting.Processor {
	p := d.engines.Meeting
	cfg := d.cfg()
	p.Summarizer = &meeting.Summarizer{Client: &llm.Client{Endpoint: cfg.Meeting.SummaryEndpoint,
		Model: cfg.Meeting.SummaryModel, APIKeyEnv: cfg.Meeting.SummaryAPIKeyEnv}}
	return p
}

// pasteLoop inserts each finished session once, off the capture thread.
func (d *Daemon) pasteLoop() {
	defer d.wg.Done()
	for {
		item, ok := d.pastes.get()
		if !ok {
			return
		}
		d.pasteOne(item)
	}
}

func (d *Daemon) pasteOne(item *pasteItem) {
	if item.again {
		d.pasteLast()
		return
	}
	d.mu.Lock()
	current := d.token == item.token
	d.mu.Unlock()
	if !current {
		d.opts.Recovery.Drop(item.recoverID)
		if item.wav != "" {
			_ = os.Remove(item.wav)
		}
		return
	}
	var inserted bool
	if r := d.takePrint(item.token); r != nil {
		// The command that finished the session receives the text instead
		// of the focused window; it is delivered once the reply is written.
		inserted = r.deliver(Printed{Text: item.text})
		item.ev.inserted = inserted
		if inserted {
			item.ev.result.Message = "returned to the command"
			d.opts.Overlay.Result(Result{Text: "Transcript returned", Style: "ok", AutoClose: 1.4, ShowText: true})
		} else {
			item.ev.label = "the command stopped waiting"
			d.opts.Overlay.Result(Result{Text: "Not delivered — transcript saved for recovery", Style: "error", AutoClose: 3})
		}
	} else {
		d.opts.Overlay.Processing("Inserting")
		res := d.pasteAtFocus(item.text, item.ev, item.submit)
		inserted = res.OK && item.ev.inserted
	}
	if inserted {
		d.opts.Cues.Play("executed")
		d.mu.Lock()
		d.lastText = item.text
		d.mu.Unlock()
	} else {
		d.opts.Cues.Play("error")
	}
	persisted := inserted || item.recoverID != 0
	if inserted {
		// An unverified paste can be delivered without anything confirming
		// the target accepted it; keep its recovery copy quietly.
		if item.recoverID != 0 && !item.ev.unverified {
			d.opts.Recovery.Drop(item.recoverID)
		}
		d.appendHistory(item.text, item.mode)
	} else {
		audioPath := ""
		if item.wav == "" && len(item.samples) > 0 {
			if p, err := d.opts.Recovery.SaveAudio(item.samples); err != nil {
				d.log.Printf("    recovery audio unavailable (%v)", err)
			} else {
				audioPath = p
			}
		}
		if _, err := d.opts.Recovery.Spool("failed", item.text, item.mode, audioPath); err != nil {
			d.log.Printf("    recovery transcript unavailable (%v)", err)
			if item.recoverID == 0 {
				copied := d.opts.Inserter.CopyOnly(item.text)
				if copied.OK {
					d.opts.Overlay.Result(Result{Text: "Paste failed — text copied; paste manually", Style: "warn", AutoClose: 4})
				} else {
					d.opts.Overlay.Result(Result{Text: "Paste failed — cannot save text", Style: "error", AutoClose: 4})
				}
			}
		} else {
			persisted = true
			d.opts.Recovery.Drop(item.recoverID)
		}
	}
	if item.wav != "" {
		if persisted {
			_ = os.Remove(item.wav)
		} else {
			d.log.Printf("    collaborative audio retained: %s", item.wav)
		}
		d.mu.Lock()
		if d.token == item.token {
			d.processingPath = ""
		}
		d.mu.Unlock()
	}
	if persisted {
		d.mu.Lock()
		if d.token == item.token && d.draftID != 0 {
			d.opts.Recovery.Drop(d.draftID)
			d.draftID = 0
		}
		d.mu.Unlock()
	}
	d.finishUI(item.token)
	d.printOutcome(item.ev)
}

// pasteLast pastes the last delivered text again at the current focus,
// without pressing Return. After a restart it falls back to the newest
// history entry.
func (d *Daemon) pasteLast() {
	d.mu.Lock()
	t := d.lastText
	d.mu.Unlock()
	if t == "" {
		t = d.newestHistory()
	}
	if t == "" {
		d.opts.Overlay.Result(Result{Text: "Nothing to paste yet", Style: "warn", AutoClose: 2, ShowText: true})
		return
	}
	ev := &outcome{final: t}
	if res := d.pasteAtFocus(t, ev, insert.SubmitNever); res.OK && ev.inserted {
		d.opts.Cues.Play("executed")
	} else {
		d.opts.Cues.Play("error")
	}
	d.printOutcome(ev)
}

func (d *Daemon) newestHistory() string {
	cfg := d.cfg()
	if !cfg.Dictation.KeepHistory || d.opts.History == nil {
		return ""
	}
	d.opts.History.SetPath(cfg.HistoryPath())
	entries, err := d.opts.History.List(1)
	if err != nil {
		d.log.Printf("    history unavailable (%v)", err)
	}
	if len(entries) == 0 {
		return ""
	}
	return entries[0].Text
}

// pasteAtFocus pastes into the focus present at completion, not at the
// start. A window that can be identified is re-checked right before the
// paste chord; when none can be, the paste still goes to the current
// keyboard focus but never presses Return.
func (d *Daemon) pasteAtFocus(t string, ev *outcome, submit insert.Submit) insert.Result {
	if !d.cfg().Exec.AutoPaste {
		// Copy-only by choice: delivered, but the clipboard can be
		// overwritten, so the recovery copy stays.
		res := d.opts.Inserter.CopyOnly(t)
		if res.OK {
			d.opts.Overlay.Result(Result{Text: "Copied — paste with " + d.opts.Focus.PasteHint(), Style: "ok",
				AutoClose: 2.5, ShowText: true})
		} else {
			d.opts.Overlay.Result(Result{Text: "Copy failed — transcript saved for recovery", Style: "error", AutoClose: 3.5})
		}
		ev.inserted, ev.unverified, ev.result = res.OK, res.OK, res
		return res
	}
	if perm, why := d.opts.Focus.PasteBlocked(); perm != "" {
		res := d.opts.Inserter.CopyOnly(t)
		text := "Copied — " + why
		if !res.OK {
			text = "Paste unavailable — transcript saved for recovery"
		}
		d.opts.Overlay.Result(Result{Text: text, Style: "warn", AutoClose: 6, ShowText: true, Permission: perm})
		ev.inserted, ev.result = false, res
		return res
	}
	focus := d.opts.Focus.Probe()
	req := insert.Request{Chord: d.opts.Focus.Chord(focus), Submit: submit, Expected: focus}
	if focus != "" {
		req.Probe = d.opts.Focus.Probe
	} else {
		req.Submit = insert.SubmitNever // cannot verify the receiving window
	}
	res := d.opts.Inserter.Dictate(t, req)
	switch {
	case !res.OK:
		d.opts.Overlay.Result(Result{Text: "Paste failed — transcript saved for recovery", Style: "error", AutoClose: 3})
	case focus != "":
		d.opts.Overlay.Result(Result{Text: "Inserted", Style: "ok", AutoClose: 1.4})
	default:
		d.opts.Overlay.Result(Result{Text: "Paste sent", Style: "ok", AutoClose: 1.4})
	}
	ev.inserted = res.OK
	ev.unverified = res.OK && focus == ""
	ev.result = res
	return res
}

func (d *Daemon) appendHistory(t, mode string) {
	cfg := d.cfg()
	if !cfg.Dictation.KeepHistory || d.opts.History == nil {
		return
	}
	d.opts.History.SetPath(cfg.HistoryPath())
	if err := d.opts.History.Append(t, mode); err != nil {
		d.log.Printf("    history unavailable (%v)", err)
	}
}

func (d *Daemon) printOutcome(ev *outcome) {
	if ev == nil {
		return
	}
	switch {
	case !ev.inserted && ev.label != "":
		d.log.Printf("    inserted: false (%s)", ev.label)
	case !ev.inserted:
		d.log.Printf("    inserted: false (%s)", ev.result.Message)
	default:
		d.log.Printf("    inserted: %s", firstLine(ev.result.Message))
	}
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i] + "…"
	}
	return s
}
