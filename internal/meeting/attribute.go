package meeting

import (
	"math"
	"strings"

	"gitlab.com/integral-inference/dictatr/internal/speech"
	"gitlab.com/integral-inference/dictatr/internal/transcript"
)

// word is one recognized word: its pieces, attached punctuation and time.
type word struct {
	text       string
	start, end float64
	speaker    int
}

// words groups tokens into words. A word ends where the next begins, or a
// little after its last piece for the final word.
func words(toks []transcript.Token) []word {
	var out []word
	for _, t := range toks {
		if transcript.StartsWord(t.Text) || len(out) == 0 {
			out = append(out, word{text: t.Text, start: t.Start, speaker: -1})
			continue
		}
		out[len(out)-1].text += t.Text
	}
	for i := range out {
		if i+1 < len(out) {
			out[i].end = min(out[i+1].start, out[i].start+1)
		} else {
			out[i].end = out[i].start + 0.4
		}
	}
	return out
}

// speakerAt picks the region overlapping a word the most; a word in no
// region takes the nearest one within a second. Token times mark emission,
// which trails a word's onset, hence the lead.
func speakerAt(w word, regions []speech.Region) int {
	from, to := w.start-0.15, max(w.start+0.1, min(w.end, w.start+0.6))
	best, bestOverlap, nearest, nearestGap := -1, 0.0, -1, 1.0
	for _, r := range regions {
		if overlap := min(to, r.End) - max(from, r.Start); overlap > bestOverlap {
			best, bestOverlap = r.Speaker, overlap
		}
		gap := max(r.Start-to, from-r.End)
		if gap >= 0 && gap < nearestGap {
			nearest, nearestGap = r.Speaker, gap
		}
	}
	if best >= 0 {
		return best
	}
	return nearest
}

func endsSentence(text string) bool {
	text = strings.TrimSpace(text)
	return strings.HasSuffix(text, ".") || strings.HasSuffix(text, "?") || strings.HasSuffix(text, "!")
}

// maxLine bounds one transcript line so long monologues keep useful times.
const maxLine = 30.0

// Lines labels each recognized word with the speaker diarization heard at
// that moment and joins consecutive words of one speaker into lines.
// Diarization boundaries are rough, so a sentence keeps one speaker unless
// both sides of a change hold several words; regions may be nil when
// speakers are unknown.
func Lines(toks []transcript.Token, regions []speech.Region) []SpeechLine {
	return linesWithBreaks(toks, regions, nil)
}

// linesWithBreaks is Lines that also starts a new line at each of breaks
// (sorted times), where another channel's line begins.
func linesWithBreaks(toks []transcript.Token, regions []speech.Region, breaks []float64) []SpeechLine {
	regions = mergeMinorSpeakers(regions)
	ws := words(toks)
	for i := range ws {
		ws[i].speaker = speakerAt(ws[i], regions)
	}
	smoothSentences(ws)
	var lines []SpeechLine
	for i, w := range ws {
		n := len(lines)
		cut := false
		for len(breaks) > 0 && breaks[0] <= w.start {
			cut = cut || i > 0 && breaks[0] > ws[i-1].start
			breaks = breaks[1:]
		}
		if n == 0 || cut || lines[n-1].Speaker != w.speaker ||
			w.end-lines[n-1].Start > maxLine && endsSentence(ws[i-1].text) {
			lines = append(lines, SpeechLine{Start: w.start, Speaker: w.speaker})
			n++
		}
		lines[n-1].Text += w.text
		lines[n-1].End = w.end
	}
	for i := range lines {
		lines[i].Text = strings.TrimSpace(lines[i].Text)
	}
	return lines
}

// Clustering splits one voice into extra speakers when a stretch of it
// sounds different (a laugh, a cough, leaning away from the microphone).
// A speaker heard for under minorShare of the speech, and never longer than
// minorMax, is taken for such a fragment.
const (
	minorShare = 0.03
	minorMax   = 10.0 // seconds
)

// mergeMinorSpeakers relabels each fragment speaker's regions with the
// nearest region of a speaker who talks enough to be real.
func mergeMinorSpeakers(regions []speech.Region) []speech.Region {
	talk := map[int]float64{}
	total := 0.0
	for _, r := range regions {
		talk[r.Speaker] += r.End - r.Start
		total += r.End - r.Start
	}
	minor := func(spk int) bool { return talk[spk] < min(minorMax, minorShare*total) }
	out := make([]speech.Region, len(regions))
	copy(out, regions)
	for i, r := range regions {
		if !minor(r.Speaker) {
			continue
		}
		best, bestGap := -1, math.Inf(1)
		for _, o := range regions {
			if minor(o.Speaker) {
				continue
			}
			if gap := max(o.Start-r.End, r.Start-o.End, 0); gap < bestGap {
				best, bestGap = o.Speaker, gap
			}
		}
		if best >= 0 {
			out[i].Speaker = best
		}
	}
	return out
}

// minRun is the fewest words on each side of a speaker change inside a
// sentence for the change to stand.
const minRun = 3

// turnGap is a pause after which a speaker change always stands, even
// when the recognizer did not end the sentence.
const turnGap = 1.0

// smoothSentences relabels short speaker runs inside a sentence with the
// speaker around them, and fills unknown words from their neighbours.
func smoothSentences(ws []word) {
	for start := 0; start < len(ws); {
		end := start
		for end < len(ws)-1 && !endsSentence(ws[end].text) && ws[end+1].start-ws[end].start < turnGap {
			end++
		}
		sentence := ws[start : end+1]
		for changed := true; changed; {
			changed = false
			runs := speakerRuns(sentence)
			if len(runs) < 2 {
				break
			}
			for k, r := range runs {
				if r.n >= minRun && r.speaker >= 0 {
					continue
				}
				// Merge the short run into its longer neighbour.
				into := -1
				switch {
				case k == 0:
					into = runs[1].speaker
				case k == len(runs)-1:
					into = runs[k-1].speaker
				case runs[k-1].n >= runs[k+1].n:
					into = runs[k-1].speaker
				default:
					into = runs[k+1].speaker
				}
				if into < 0 && r.speaker >= 0 {
					continue
				}
				for i := r.from; i < r.from+r.n; i++ {
					sentence[i].speaker = into
				}
				changed = true
				break
			}
		}
		start = end + 1
	}
	for i := 1; i < len(ws); i++ {
		if ws[i].speaker < 0 {
			ws[i].speaker = ws[i-1].speaker
		}
	}
	for i := len(ws) - 2; i >= 0; i-- {
		if ws[i].speaker < 0 {
			ws[i].speaker = ws[i+1].speaker
		}
	}
}

type run struct{ speaker, from, n int }

func speakerRuns(ws []word) []run {
	var out []run
	for i, w := range ws {
		if n := len(out); n > 0 && out[n-1].speaker == w.speaker {
			out[n-1].n++
			continue
		}
		out = append(out, run{w.speaker, i, 1})
	}
	return out
}
