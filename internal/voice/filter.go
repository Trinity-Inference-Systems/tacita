package voice

import (
	"math"
	"slices"
	"strings"

	"gitlab.com/integral-inference/tacita/internal/transcript"
)

// Options decide when a word counts as someone else's.
type Options struct {
	QuietDB       float32 // this far below the speaker's level, a word is quiet
	UnsureLogProb float64 // a word's mean piece log-probability below this is unsure
	NotYou        float32 // voice similarity below this: probably someone else
	SureNotYou    float32 // below this: someone else
	You           float32 // at or above this: the enrolled voice
}

// DefaultOptions are the thresholds that drop background speech without
// clipping the speaker's own short dictations or quiet trailing words.
var DefaultOptions = Options{QuietDB: 12, UnsureLogProb: -1,
	NotYou: 0.15, SureNotYou: 0.10, You: 0.45}

// Word is one recognized word and what was measured while it was said.
type Word struct {
	Text       string
	Start, End float64
	Level      float32 // dBFS
	LogProb    float64 // mean over its pieces
	Score      float32 // voice similarity; valid when Scored
	Scored     bool
	Drop       bool
	from, to   int // token range
}

// minLevelWords is the fewest words that make the speaker's level a
// reliable reference for "quiet".
const minLevelWords = 4

// minWindowSpeech is the smallest share of VAD-confirmed speech a voice check
// window must contain to be trusted. Mostly-silence 1.5 s windows (short 1-2
// word dictations or isolated trailing words after a pause) pull TitaNet
// embeddings toward room noise and cause false-positive rejections.
const minWindowSpeech = 0.55

// analyze groups tokens into words and measures each.
func analyze(toks []transcript.Token, s Session) []Word {
	var ws []Word
	for i, t := range toks {
		if transcript.StartsWord(t.Text) || len(ws) == 0 {
			ws = append(ws, Word{Start: t.Start, from: i})
		}
		w := &ws[len(ws)-1]
		w.Text += t.Text
		w.to = i + 1
	}
	for i := range ws {
		w := &ws[i]
		w.Text = strings.TrimSpace(w.Text)
		if i+1 < len(ws) {
			w.End = min(ws[i+1].Start, w.Start+1)
		} else {
			w.End = w.Start + 0.4
		}
		// Token times mark emission, which trails a word's onset, and
		// drift by a frame or two: the word's loudest moment near its
		// time is its level.
		from, to := w.Start-0.25, max(w.Start+0.25, min(w.End, w.Start+0.6))
		w.Level = spanLevel(s.Levels, from, to)
		var lp float64
		n := 0
		for _, t := range toks[w.from:w.to] {
			if !transcript.IsPunct(t.Text) {
				lp += float64(t.LogProb)
				n++
			}
		}
		if n > 0 {
			w.LogProb = lp / float64(n)
		}
		// Checks that were mostly pause say little about the voice and
		// count for less; windows below minWindowSpeech are skipped so a
		// silence-dominated embedding cannot masquerade as another speaker.
		var weight, sum float64
		for _, win := range s.Windows {
			if win.Speech < minWindowSpeech {
				continue
			}
			if o := min(to, win.End) - max(from, win.Start); o > 0 {
				weight += o * float64(win.Speech)
				sum += o * float64(win.Speech) * float64(win.Score)
			}
		}
		if weight > 0 {
			w.Score, w.Scored = float32(sum/weight), true
		}
	}
	return ws
}

// spanLevel is the loudest frame level between two times.
func spanLevel(levels []float32, from, to float64) float32 {
	a := max(0, int(math.Floor(from*50)))
	b := min(len(levels), int(math.Ceil(to*50)))
	if a >= b {
		return silenceDB
	}
	return slices.Max(levels[a:b])
}

// Filter drops the words someone else said and returns the rest with every
// analyzed word (Drop set on the removed ones). A word goes when the voice
// is clearly another one, at any loudness, or when two signals agree:
//   - quiet for the speaker and the recognizer was unsure of it;
//   - not the enrolled voice, and quiet or unsure.
//
// A word in the enrolled voice always stays, and so does every word when
// the signals are missing, so the speaker's own words are kept when in
// doubt.
func Filter(toks []transcript.Token, s Session, o Options) ([]transcript.Token, []Word) {
	ws := analyze(toks, s)
	if len(ws) == 0 {
		return toks, ws
	}
	levels := make([]float32, len(ws))
	for i, w := range ws {
		levels[i] = w.Level
	}
	ref := percentile(levels, 0.8)
	haveRef := len(ws) >= minLevelWords && ref > silenceDB
	dropped := false
	for i := range ws {
		w := &ws[i]
		below := ref - w.Level
		quiet := haveRef && below >= o.QuietDB
		unsure := w.LogProb < o.UnsureLogProb
		you := w.Scored && w.Score >= o.You
		notYou := w.Scored && w.Score < o.NotYou
		sureNot := w.Scored && w.Score < o.SureNotYou
		w.Drop = !you && (sureNot || quiet && unsure || notYou && (quiet || unsure))
		dropped = dropped || w.Drop
	}
	if !dropped {
		return toks, ws
	}
	kept := make([]transcript.Token, 0, len(toks))
	for _, w := range ws {
		if !w.Drop {
			kept = append(kept, toks[w.from:w.to]...)
		}
	}
	return kept, ws
}
