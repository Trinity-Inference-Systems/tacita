package daemon

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"gitlab.com/integral-inference/tacita/internal/audio"
	"gitlab.com/integral-inference/tacita/internal/config"
	"gitlab.com/integral-inference/tacita/internal/insert"
	"gitlab.com/integral-inference/tacita/internal/llm"
	"gitlab.com/integral-inference/tacita/internal/meeting"
	"gitlab.com/integral-inference/tacita/internal/phonetic"
	"gitlab.com/integral-inference/tacita/internal/screenctx"
	"gitlab.com/integral-inference/tacita/internal/text"
	"gitlab.com/integral-inference/tacita/internal/transcript"
	"gitlab.com/integral-inference/tacita/internal/voice"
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

// finishDictation completes the session's transcript, drops words other
// people nearby said, cleans and polishes it once (a raw dictation only
// drops its wake and end phrases), saves the commit for recovery and
// queues a single paste. saved is the whole dictation's audio when the user
// opted into the test set, else nil.
func (d *Daemon) finishDictation(token int64, stream *transcript.Stream, tracker *voice.Tracker, wake bool,
	samples, saved []float32, mode string, submit bool) {
	toks, err := stream.Finish()
	if errors.Is(err, transcript.ErrCancelled) {
		return
	}
	if tracker != nil && err == nil {
		toks = d.dropBackground(toks, tracker.Wait())
	}
	d.mu.Lock()
	if d.token != token {
		d.mu.Unlock()
		return
	}
	alternate := strings.TrimSpace(strings.Join(d.alternates, " "))
	d.mu.Unlock()
	live, final := alternate, ""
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
	if err == nil {
		final = joined
	}
	result := joined
	if mode != rawMode {
		result = d.refine(token, joined, alternate)
	} else if d.cfg().Polish.SchizoPost {
		result = text.PlainForLang(joined, d.cfg().EffectiveLanguage())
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
		d.saveTestSample(saved, mode, final, live, result)
		return
	}
	d.mu.Unlock()
	d.saveTestSample(saved, mode, final, live, "")
	ev.label = "Didn't understand"
	d.opts.Overlay.Result(Result{Text: "Didn't catch that", Style: "error", AutoClose: 2})
	d.finishUI(token)
	d.printOutcome(ev)
}

// refine applies snippets, or custom words, phonetic known words (+ Words on
// Screen boost), filler/number/emoji/command cleanup, optional polish, and
// verbatim spoken clipboard splicing.
func (d *Daemon) refine(token int64, joined, alternate string) string {
	cfg := d.cfg()
	plain := cfg.Polish.SchizoPost // lowercase, no punctuation, no formatting
	known := d.knownWords(cfg)
	words := known.Vocabulary
	screenTerms := d.sessionScreenTerms(token)
	if !plain {
		snippets, err := text.LoadMap(cfg.SnippetsPath())
		if err != nil {
			d.log.Printf("snippets unavailable (%v)", err)
		}
		if snippet, ok := text.SnippetMatch(joined, snippets); ok {
			return snippet
		}
	}
	result := joined
	langSetting := cfg.EffectiveLanguage()
	if result != "" && cfg.Polish.Deterministic {
		opts := text.Options{Words: words, Filler: cfg.Polish.Filler, Lang: langSetting}
		if !plain {
			opts.Emoji, opts.Numbers, opts.Commands = cfg.Polish.Emoji, cfg.Polish.Numbers, cfg.Polish.Commands
		}
		if cfg.Polish.Phonetic {
			opts.Phonetic = d.sessionPhoneticMatcher(known, screenTerms)
		}
		if alternate != "" {
			alternate = text.Cleanup(alternate, opts)
		}
		opts.OnFix = func(f phonetic.Fix) {
			d.log.Printf("    phonetic: %q -> %q (distance %.2f)", f.From, f.To, f.Distance)
		}
		result = text.Cleanup(result, opts)
	}
	if plain {
		result = text.PlainForLang(result, langSetting)
	} else {
		if strings.EqualFold(result, alternate) {
			alternate = ""
		}
		if result != "" {
			terms := known.Terms()
			if len(screenTerms) > 0 {
				terms = append(append([]string(nil), terms...), screenTermNames(screenTerms)...)
			}
			result = d.polishText(token, result, alternate, preferredSpellings(words, terms))
		}
	}
	if result != "" && cfg.Polish.ClipboardPhrase {
		if spliced, ok := text.SpliceClipboardForLang(result, langSetting, d.readClipboard); ok {
			d.log.Printf("    clipboard phrase spliced verbatim")
			result = spliced
		}
	}
	return result
}

type screenReader interface {
	ContextTitle() string
}

type clipboardReader interface {
	ReadText() (string, error)
}

func (d *Daemon) captureScreenContext(token int64) {
	sr, ok := d.opts.Focus.(screenReader)
	if !ok {
		return
	}
	go func() {
		title := sr.ContextTitle()
		terms := screenctx.ExtractTerms(title, screenctx.DefaultMaxTerms)
		if len(terms) == 0 {
			return
		}
		d.mu.Lock()
		if d.token == token {
			d.screenTerms = terms
		}
		d.mu.Unlock()
	}()
}

func (d *Daemon) sessionScreenTerms(token int64) []screenctx.Term {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.token != token || len(d.screenTerms) == 0 {
		return nil
	}
	return append([]screenctx.Term(nil), d.screenTerms...)
}

// sessionBoostTerms collects native decoder boost terms (Words-on-Screen first,
// followed by custom Words and Vocabulary spellings).
func (d *Daemon) sessionBoostTerms(token int64, mode string) []string {
	var screen []screenctx.Term
	if token != 0 && mode == config.ModeDictation {
		screen = d.sessionScreenTerms(token)
	}
	cfg := d.cfg()
	if cfg == nil {
		return nil
	}
	var out []string
	if len(screen) > 0 {
		out = append(out, screenTermNames(screen)...)
	}
	if known := d.knownWords(cfg); known != nil {
		out = append(out, known.Terms()...)
	}
	return out
}

func (d *Daemon) sessionPhoneticMatcher(known *text.Known, screenTerms []screenctx.Term) *phonetic.Matcher {
	if len(screenTerms) == 0 {
		return known.Matcher()
	}
	key := screenctx.Key(screenTerms)
	d.mu.Lock()
	if d.screenCacheK == known && d.screenCacheKey == key && d.screenCacheM != nil {
		m := d.screenCacheM
		d.mu.Unlock()
		return m
	}
	d.mu.Unlock()

	base := known.Entries()
	extra := screenctx.ToPhoneticEntries(screenTerms)
	seen := make(map[string]bool, len(base))
	merged := make([]phonetic.Entry, 0, len(base)+len(extra))
	for _, e := range base {
		seen[strings.ToLower(e.Written)] = true
		merged = append(merged, e)
	}
	for _, e := range extra {
		if !seen[strings.ToLower(e.Written)] {
			seen[strings.ToLower(e.Written)] = true
			merged = append(merged, e)
		}
	}
	m := phonetic.New(merged, phonetic.DefaultOptions())
	d.mu.Lock()
	d.screenCacheK, d.screenCacheKey, d.screenCacheM = known, key, m
	d.mu.Unlock()
	return m
}

func screenTermNames(terms []screenctx.Term) []string {
	out := make([]string, len(terms))
	for i, t := range terms {
		out[i] = t.Written
	}
	return out
}

func (d *Daemon) readClipboard() string {
	cr, ok := d.opts.Inserter.(clipboardReader)
	if !ok {
		return ""
	}
	s, err := cr.ReadText()
	if err != nil {
		d.log.Printf("    clipboard read unavailable (%v)", err)
		return ""
	}
	return s
}

func (d *Daemon) cancelPendingYolo() bool {
	d.mu.Lock()
	ch := d.yoloCancel
	d.yoloCancel = nil
	d.mu.Unlock()
	if ch == nil {
		return false
	}
	close(ch)
	return true
}

// knownWordsCache holds the Words list and custom words between dictations;
// it re-reads them only when either file changes.
var knownWordsCache text.KnownCache

// warmKnownWords loads the known words and builds their phonetic matcher
// ahead of the first refine, which would otherwise pay for reading CMUdict
// and running G2P on every new word. Safe to call from any goroutine.
func (d *Daemon) warmKnownWords() {
	cfg := d.cfg()
	known := d.knownWords(cfg)
	if cfg.Polish.Deterministic && cfg.Polish.Phonetic {
		known.Matcher()
	}
}

// knownWords returns the current known words, logging load errors and
// ineffective custom words once per change of the files.
func (d *Daemon) knownWords(cfg *config.Config) *text.Known {
	known, reloaded := knownWordsCache.Load(cfg.WordsPath(), cfg.VocabularyPath())
	if reloaded {
		if known.VocabularyErr != nil {
			d.log.Printf("vocabulary unavailable (%v)", known.VocabularyErr)
		}
		if known.WordsErr != nil {
			d.log.Printf("words unavailable (%v)", known.WordsErr)
		}
		for _, p := range known.Problems {
			d.log.Printf("vocabulary: %s", p)
		}
	}
	return known
}

// preferredSpellings adds each known term that custom words do not already
// produce as an identity entry, so the polish keeps it as spelled.
func preferredSpellings(vocabulary map[string]string, terms []string) map[string]string {
	out := make(map[string]string, len(vocabulary)+len(terms))
	values := make(map[string]bool, len(vocabulary))
	for k, v := range vocabulary {
		out[k] = v
		values[v] = true
	}
	for _, t := range terms {
		if !values[t] {
			out[t] = t
		}
	}
	return out
}

// polishText runs the optional LLM copy-edit on short sessions only; a
// 600-token completion cannot cover an hour-long transcript. The streaming
// hypothesis gives the model independent evidence for contextual homophones.
// vocabulary maps misheard forms (or a known word itself) to preferred
// spellings; a polish that loses one of them is discarded.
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
	terms := make([]string, 0, len(vocabulary))
	for _, t := range vocabulary {
		terms = append(terms, t)
	}
	polished, ok := text.PolishKeeps(strings.TrimSpace(primary), text.PolishGuard(primary, out), terms)
	if !ok {
		d.log.Printf("    polish dropped a preferred spelling or line break; kept the cleaned text")
	}
	return polished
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
// printing caller receives the notes path. system is the meeting's system
// audio channel, or nil.
func (d *Daemon) processMeeting(token int64, recording string, stream *transcript.Stream, system *systemTake) {
	cancelled := d.cancelledFunc(token)
	proc := d.meetingProcessor()
	mic := meeting.Channel{Recording: recording}
	var sys *meeting.Channel
	var err error
	if system != nil {
		// The live microphone transcript holds the call's echo; processing
		// recognizes the microphone again once the echo is removed.
		stream.Cancel()
		sys = &meeting.Channel{Recording: system.path}
		sys.Tokens, err = d.sessionTokens(system.stream)
	} else {
		mic.Tokens, err = d.sessionTokens(stream)
	}
	res := meeting.Result{}
	if err == nil {
		res, err = proc.Process(mic, sys, cancelled)
	}
	switch {
	case errors.Is(err, meeting.ErrCancelled), errors.Is(err, transcript.ErrCancelled):
		_ = os.Remove(recording)
		if system != nil {
			_ = os.Remove(system.path)
		}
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
		d.processing = nil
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
			d.processing = nil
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
	p.Transcribe = d.transcribeRecording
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
			d.processing = nil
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
	cfg := d.cfg()
	var yoloCh chan struct{}
	if req.Submit == insert.SubmitAuto && cfg.Exec.AutoSubmit == "" && focus != "" &&
		insert.MatchesApp(focus, cfg.Exec.YoloApps) {
		delay := max(time.Millisecond, time.Duration(cfg.Exec.YoloDelayMS)*time.Millisecond)
		yoloCh = make(chan struct{})
		d.mu.Lock()
		d.yoloCancel = yoloCh
		d.mu.Unlock()
		req.YoloDelay = delay
		req.Cancel = yoloCh
		if delay >= 100*time.Millisecond {
			d.opts.Overlay.Show("Sending… (Esc to cancel)", "info")
		}
	}
	res := d.opts.Inserter.Dictate(t, req)
	if yoloCh != nil {
		d.mu.Lock()
		if d.yoloCancel == yoloCh {
			d.yoloCancel = nil
		}
		d.mu.Unlock()
	}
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
