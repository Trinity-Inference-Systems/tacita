// Package transcript turns a growing recording into text with a bounded
// offline recognizer.
//
// Audio is appended as it is captured. At pauses the unfinalized region is
// decoded in the background together with a few seconds of already
// finalized audio, so every window starts with acoustic and linguistic
// context. A sentence is finalized only once speech after it appears in the
// same window, past a real pause (a second-long pause counts without a
// sentence end, which the recognizer often leaves out); the cut goes in
// that pause, so no word is ever split between windows. Only the audio a
// later window may still need is kept, so memory stays bounded for
// hour-long recordings. A pause before Finish usually leaves the last
// window already decoded, so finishing rarely waits for the recognizer.
package transcript

import (
	"errors"
	"math"
	"strings"
	"sync"
)

// SampleRate is the rate of appended audio.
const SampleRate = 16000

// Token is one recognized piece. Text starts with a space when it begins a
// word; Start is its emission time in seconds from the start of the audio.
// LogProb is the recognizer's log-probability of the piece (0 when the
// engine reports none).
type Token struct {
	Text    string
	Start   float64
	LogProb float32
}

// Decoder recognizes one window; token times are relative to samples[0].
type Decoder func(samples []float32) ([]Token, error)

// Options tunes windowing. Zero fields take the defaults; a negative
// Context or PauseCut turns it off.
type Options struct {
	Context    float64 // finalized audio decoded before each window (s)
	MaxWindow  float64 // a window this long finalizes at its best pause (s)
	MinGap     float64 // pause between sentences that allows a cut (s)
	PauseCut   float64 // a pause this long allows a cut without a sentence end (s)
	StableTail float64 // a cut must lie this far before the window end (s)
	IdleKeep   float64 // silence kept before speech resumes (s)
	// OnUpdate receives everything recognized so far, finalized and
	// tentative, after each decode. It runs on the decoding goroutine.
	OnUpdate func(text []Token)
}

// defaults were tuned with Parakeet Unified on 24 dictations (18 min of
// FLEURS read speech with pauses inserted mid-sentence), where they cut WER
// from 15.0% for decoding each VAD-delimited utterance on its own to 9.6%.
// Four seconds of context beat two, three or six; 15-second windows
// matched 20 and 25 with less to decode at the end; cutting at one-second
// pauses without a sentence end kept accuracy and decoded a quarter less
// audio, since the recognizer often leaves sentence ends unpunctuated.
var defaults = Options{Context: 4, MaxWindow: 15, MinGap: 0.6, PauseCut: 1, StableTail: 1, IdleKeep: 1}

// ErrCancelled is returned by Finish after Cancel.
var ErrCancelled = errors.New("transcript cancelled")

const frame = SampleRate / 50 // 20 ms energy frame

type request struct {
	end   int64 // absolute sample the window ends at
	long  bool  // after a long pause: everything decoded is final
	final bool
}

// Stream transcribes one recording. Append and Pause are called from the
// capture goroutine; decoding runs on the Stream's own goroutine.
type Stream struct {
	dec  Decoder
	opts Options

	mu         sync.Mutex
	cond       *sync.Cond
	audio      []float32 // samples from audioStart on
	audioStart int64
	base       int64      // first sample not yet covered by final tokens
	total      int64      // samples appended
	speechEnd  int64      // end of the newest block the VAD called speech
	activeEnd  int64      // end of the newest speech or voice-like sound
	speech     [][2]int64 // VAD speech runs since audioStart
	floor      float64    // room noise level (20 ms RMS)
	final      []Token
	tentative  []Token // newest decode's tokens after tentBase
	tentBase   int64   // -1: no reusable decode
	tentEnd    int64
	req        *request
	busy       bool
	done       bool // finished or cancelled; no more decodes
	cancelled  bool
	err        error
}

// New starts a stream.
func New(dec Decoder, opts Options) *Stream {
	for _, f := range []struct {
		v        *float64
		def      float64
		optional bool
	}{{&opts.Context, defaults.Context, true}, {&opts.MaxWindow, defaults.MaxWindow, false},
		{&opts.MinGap, defaults.MinGap, false}, {&opts.PauseCut, defaults.PauseCut, true},
		{&opts.StableTail, defaults.StableTail, false}, {&opts.IdleKeep, defaults.IdleKeep, false}} {
		switch {
		case *f.v == 0 || *f.v < 0 && !f.optional:
			*f.v = f.def
		case *f.v < 0:
			*f.v = 0
		}
	}
	s := &Stream{dec: dec, opts: opts, tentBase: -1}
	s.cond = sync.NewCond(&s.mu)
	go s.run()
	return s
}

// minVoice is the quietest 20 ms RMS (-70 dBFS) that counts as voice-like.
const minVoice = 3e-4

// voiced reports a frame well above the room noise. The VAD misses soft
// speech and needs a quarter second of voicing before it reports any, so
// nothing is dropped or left undecoded on its word alone. Caller holds mu.
func (s *Stream) voiced(r float64) bool { return r > 4*s.floor && r > minVoice }

func secs(n int64) float64 { return float64(n) / SampleRate }

func samplesOf(seconds float64) int64 { return int64(math.Round(seconds * SampleRate)) }

func rms(x []float32) float64 {
	var e float64
	for _, v := range x {
		e += float64(v) * float64(v)
	}
	return math.Sqrt(e / float64(len(x)))
}

// Append adds captured audio; speech reports whether the VAD heard speech
// in it.
func (s *Stream) Append(samples []float32, speech bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.done || s.req != nil && s.req.final {
		return
	}
	start := s.total
	s.audio = append(s.audio, samples...)
	s.total += int64(len(samples))
	if speech {
		s.speechEnd = s.total
		s.activeEnd = s.total
		if n := len(s.speech); n > 0 && s.speech[n-1][1] == start {
			s.speech[n-1][1] = s.total
		} else {
			s.speech = append(s.speech, [2]int64{start, s.total})
		}
	}
	for i := 0; i+frame <= len(samples); i += frame {
		r := rms(samples[i : i+frame])
		if s.voiced(r) {
			s.activeEnd = max(s.activeEnd, start+int64(i+frame))
		}
		// Room noise: drop quickly to quieter frames, rise slowly through
		// speech. Digital silence (a muted device, padding) bottoms out at
		// a level any real sound clears.
		q := max(r, 1e-5)
		if s.floor == 0 || q < s.floor {
			s.floor = q
		} else {
			s.floor += 0.002 * (q - s.floor)
		}
	}
	if s.activeEnd <= s.base {
		// Nothing to transcribe since the last cut: keep only a lead-in so
		// long silences never reach the recognizer.
		s.base = max(s.base, s.total-samplesOf(s.opts.IdleKeep))
	}
	s.trim()
	if secs(s.total-s.base) >= s.opts.MaxWindow && s.req == nil && !s.busy {
		s.req = &request{end: s.total}
		s.cond.Broadcast()
	}
}

// trim drops audio no window can need again. Caller holds mu.
func (s *Stream) trim() {
	keep := s.base - samplesOf(s.opts.Context)
	if dead := keep - s.audioStart; dead > 10*SampleRate && dead >= int64(len(s.audio))/2 {
		s.audio = append([]float32(nil), s.audio[dead:]...)
		s.audioStart = keep
		k := 0
		for k < len(s.speech) && s.speech[k][1] <= keep {
			k++
		}
		s.speech = s.speech[k:]
	}
}

// dropped reports speech the window's tokens skip: a VAD run of at least
// a second after base with no token in it. Recognizers occasionally omit a
// whole phrase, more often when a window starts with the end of another
// sentence. Caller holds mu.
func (s *Stream) dropped(toks []Token, base, end int64) bool {
	for _, r := range s.speech {
		from, to := max(r[0], base), min(r[1], end)
		if to-from < SampleRate {
			continue
		}
		heard := false
		for _, t := range toks {
			if at := samplesOf(t.Start); at >= from-samplesOf(0.2) && at <= to+samplesOf(0.3) && !IsPunct(t.Text) {
				heard = true
				break
			}
		}
		if !heard {
			return true
		}
	}
	return false
}

// Pause marks a VAD endpoint: the window so far is decoded in the
// background. long means the VAD has heard nothing for long enough that
// everything said so far is complete; it is treated as an ordinary pause
// while soft sound the VAD ignored is still going on.
func (s *Stream) Pause(long bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.done || s.activeEnd <= s.base {
		return
	}
	if long && s.total-s.activeEnd < samplesOf(longQuiet) {
		long = false
	}
	if s.req != nil && (s.req.final || s.req.long && !long) {
		return // a pending long pause already covers the speech
	}
	s.req = &request{end: s.total, long: long}
	s.cond.Broadcast()
}

// longQuiet is the silence that must precede a long pause's cut.
const longQuiet = 1.0

// Finish decodes whatever is left and returns every token. A decode that
// already covers the last speech is reused rather than repeated; otherwise
// its words up to their last clear pause are kept and only the rest is
// decoded, with context, so finishing waits for a short window.
func (s *Stream) Finish() ([]Token, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.req != nil && !s.req.final {
		s.req = nil // superseded by the final window
	}
	for s.busy {
		s.cond.Wait()
	}
	if !s.done {
		switch {
		case s.activeEnd <= s.base:
			s.done = true // nothing new since the last cut
		case s.tentBase == s.base && s.tentEnd >= s.speechEnd && !s.voicedAfter(s.tentEnd):
			s.final = append(s.final, s.tentative...)
			s.done = true
		default:
			if s.tentBase == s.base {
				// Words well inside the newest decode, before a pause.
				limit := secs(s.tentEnd) - finishTail
				if n, cut := s.boundary(s.tentative, limit, finishGap, finishGap, false); n > 0 {
					s.final = append(s.final, s.tentative[:n]...)
					s.base = cut
				}
			}
			s.req = &request{end: s.total, final: true}
			s.cond.Broadcast()
			for !s.done {
				s.cond.Wait()
			}
		}
	}
	if s.cancelled {
		return nil, ErrCancelled
	}
	return append([]Token(nil), s.final...), s.err
}

// voicedAfter reports at least 60 ms of continuous voice-like sound after
// from, the shortest a word lasts; a click or a breath is shorter or
// quieter. The final 200 ms are ignored because the key press that stops a
// recording is loud too. Caller holds mu.
func (s *Stream) voicedAfter(from int64) bool {
	end := s.total - samplesOf(0.2)
	run := 0
	for i := max(from, s.audioStart); i+frame <= end; i += frame {
		if !s.voiced(rms(s.audio[i-s.audioStart : i-s.audioStart+frame])) {
			run = 0
		} else if run++; run == 3 {
			return true
		}
	}
	return false
}

// HasVoiced reports whether the stream has heard speech or voice-like energy
// above the room noise floor since the last finalized cut.
func (s *Stream) HasVoiced() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.activeEnd > s.base
}

// Idle waits until no decode is pending or running. Feeding a finished
// recording, a caller waits after each block so the windows come out as
// they would with a recognizer that keeps up in real time.
func (s *Stream) Idle() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for (s.req != nil || s.busy) && !s.done {
		s.cond.Wait()
	}
}

// Cancel stops the stream; a decode in flight finishes and is discarded.
func (s *Stream) Cancel() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cancelled, s.done = true, true
	s.req = nil
	s.audio = nil
	s.cond.Broadcast()
}

func (s *Stream) run() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for {
		for s.req == nil && !s.done {
			s.cond.Wait()
		}
		if s.done {
			return
		}
		req := *s.req
		s.req = nil
		if req.end <= s.base {
			if req.final { // nothing left to decode: Finish must not wait
				s.done = true
				s.cond.Broadcast()
			}
			continue
		}
		from := max(s.audioStart, s.base-samplesOf(s.opts.Context))
		window := append([]float32(nil), s.audio[from-s.audioStart:req.end-s.audioStart]...)
		base := s.base
		s.busy = true
		s.mu.Unlock()
		toks, err := s.dec(window)
		s.mu.Lock()
		if err == nil && !s.cancelled {
			for i := range toks {
				toks[i].Start += secs(from)
			}
			if from < base && s.dropped(toks, base, req.end) {
				retry := append([]float32(nil), s.audio[base-s.audioStart:req.end-s.audioStart]...)
				s.mu.Unlock()
				again, err := s.dec(retry)
				s.mu.Lock()
				if err == nil {
					for i := range again {
						again[i].Start += secs(base)
					}
					toks = again
				}
			}
		}
		if s.cancelled {
			s.busy = false
			s.cond.Broadcast()
			return
		}
		decoded := false
		switch {
		case err != nil && req.final:
			s.err = err
		case err == nil:
			s.apply(toks, base, req)
			decoded = true
		}
		// The final text goes to Finish's caller, not to OnUpdate. Finish
		// waits while busy, so no update can land after it returns.
		if decoded && !req.final && s.opts.OnUpdate != nil {
			snapshot := append([]Token(nil), s.final...)
			if s.tentBase == s.base {
				snapshot = append(snapshot, s.tentative...)
			}
			s.mu.Unlock()
			s.opts.OnUpdate(snapshot)
			s.mu.Lock()
		}
		s.busy = false
		if req.final {
			s.done = true
		}
		s.cond.Broadcast()
	}
}

// apply merges one window's tokens. Caller holds mu.
func (s *Stream) apply(toks []Token, base int64, req request) {
	fresh := s.joinBoundary(toks, secs(base))
	if req.final || req.long {
		s.final = append(s.final, fresh...)
		s.base = max(s.base, req.end)
		s.tentBase = -1
		s.trim()
		return
	}
	limit := secs(req.end) - s.opts.StableTail
	n, cut := s.boundary(fresh, limit, s.opts.MinGap, s.opts.PauseCut, false)
	if n < 0 && secs(req.end-base) >= s.opts.MaxWindow {
		if n, cut = s.boundary(fresh, limit, 0, 0, true); n < 0 {
			n, cut = len(fresh), req.end // not one pause in the whole window
		}
	}
	if n < 0 {
		s.tentative, s.tentBase, s.tentEnd = fresh, base, req.end
		return
	}
	s.final = append(s.final, fresh[:n]...)
	s.base = cut
	s.tentative, s.tentBase, s.tentEnd = fresh[n:], cut, req.end
	s.trim()
}

// IsPunct reports whether a token is punctuation only.
func IsPunct(t string) bool {
	t = strings.TrimSpace(t)
	return t != "" && strings.Trim(t, ".,?!;:…¿¡«»") == ""
}

// StartsWord reports whether a token begins a new word.
func StartsWord(t string) bool { return strings.HasPrefix(t, " ") && !IsPunct(t) }

func endsSentence(t string) bool { return IsPunct(t) && strings.ContainsAny(t, ".?!…") }

// joinBoundary returns the window's tokens after base. The context decode
// saw both sides of the cut while the window that finalized the previous
// sentence did not, so its punctuation at the cut replaces the finalized
// text's. Caller holds mu.
func (s *Stream) joinBoundary(toks []Token, base float64) []Token {
	first := len(toks)
	for i, t := range toks {
		if t.Start >= base {
			first = i
			break
		}
	}
	contextWords := 0
	for _, t := range toks[:first] {
		if !IsPunct(t.Text) {
			contextWords++
		}
	}
	var punct []Token
	for i := first - 1; i >= 0 && IsPunct(toks[i].Text); i-- {
		punct = append([]Token{toks[i]}, punct...)
	}
	k := first
	for ; k < len(toks); k++ {
		t := toks[k].Text
		if IsPunct(t) {
			punct = append(punct, toks[k])
			continue
		}
		// A piece without a leading space continues the previous word.
		if strings.HasPrefix(t, " ") || contextWords == 0 && len(s.final) == 0 {
			break
		}
	}
	if len(s.final) > 0 && (contextWords > 0 || len(punct) > 0) {
		n := len(s.final)
		for n > 0 && IsPunct(s.final[n-1].Text) {
			n--
		}
		s.final = append(s.final[:n], punct...)
	}
	return toks[k:]
}

// finishGap and finishTail let Finish keep the newest decode's words up to
// any half-second pause at least finishTail before that decode's end.
const (
	finishGap  = 0.5
	finishTail = 0.5
)

// boundary finds where to finalize toks: the last word that starts by
// limit after a sentence end and a pause of at least sentenceGap, or after
// any pause of at least anyGap (0: none qualifies). Forced, it takes the
// widest pause instead, preferring sentence ends. It returns the number of
// tokens to finalize and the cut sample, or -1. Caller holds mu.
func (s *Stream) boundary(toks []Token, limit, sentenceGap, anyGap float64, forced bool) (int, int64) {
	// Token times mark emission, which can trail a word's onset and
	// precede its end, so a cut keeps clear of both neighbours.
	after, before := 0.3, 0.15
	if forced {
		after, before = 0.12, 0.08
	}
	bestN, bestCut, bestScore := -1, int64(-1), 0.0
	for j := 1; j < len(toks); j++ {
		if !StartsWord(toks[j].Text) {
			continue
		}
		if toks[j].Start > limit {
			break
		}
		k, sentence := j-1, false
		for k >= 0 && IsPunct(toks[k].Text) {
			sentence = sentence || endsSentence(toks[k].Text)
			k--
		}
		if k < 0 {
			continue
		}
		gap := toks[j].Start - toks[k].Start
		lo, hi := samplesOf(toks[k].Start+after), samplesOf(toks[j].Start-before)
		if hi-lo < frame {
			continue
		}
		score := gap
		if sentence {
			score++
		}
		if forced && score > bestScore || !forced && (sentence && gap >= sentenceGap || anyGap > 0 && gap >= anyGap) {
			if cut := s.quietest(lo, hi); cut >= 0 {
				bestN, bestCut, bestScore = j, cut, score
			}
		}
	}
	return bestN, bestCut
}

// quietest returns the centre of the lowest-energy 20 ms in [lo, hi).
// Caller holds mu.
func (s *Stream) quietest(lo, hi int64) int64 {
	lo, hi = max(lo, s.audioStart), min(hi, s.audioStart+int64(len(s.audio)))
	best, bestE := int64(-1), math.MaxFloat64
	for i := lo; i+frame <= hi; i += frame / 2 {
		if e := rms(s.audio[i-s.audioStart : i-s.audioStart+frame]); e < bestE {
			best, bestE = i+frame/2, e
		}
	}
	return best
}

// Text joins tokens into display text.
func Text(toks []Token) string {
	var b strings.Builder
	for _, t := range toks {
		b.WriteString(t.Text)
	}
	return strings.TrimSpace(b.String())
}
