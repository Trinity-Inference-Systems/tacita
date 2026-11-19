package meeting

import (
	"sort"
	"strings"
	"unicode"

	"gitlab.com/integral-inference/dictatr/internal/transcript"
)

// A microphone near speakers hears the other side of a call a moment after
// the system audio carries it: playback buffering, the room, and the two
// devices' capture latencies. Token times mark emission and jitter between
// decode windows, so the match window reaches a little the other way too.
const (
	echoLag  = 1.5 // seconds the microphone's copy may trail
	echoLead = 0.7 // seconds it may lead
)

// echoFill is the longest run of unmatched microphone words between echoes
// still taken for echo: the recognizer mishearing the quieter copy.
const echoFill = 2

type span struct {
	from, to int // token indices [from, to)
	key      string
	start    float64
}

// spans splits tokens into words keyed by their lowercase letters and
// digits, the way words groups them.
func spans(toks []transcript.Token) []span {
	var out []span
	for i, t := range toks {
		if transcript.StartsWord(t.Text) || len(out) == 0 {
			out = append(out, span{from: i, to: i + 1, start: t.Start})
		} else {
			out[len(out)-1].to = i + 1
		}
		out[len(out)-1].key += strings.Map(func(r rune) rune {
			if unicode.IsLetter(r) || unicode.IsDigit(r) {
				return unicode.ToLower(r)
			}
			return -1
		}, t.Text)
	}
	return out
}

// RemoveEcho drops the words the microphone picked up from the speakers,
// so the other side of a call is not transcribed twice. A microphone word
// is an echo when the system audio said the same word at about the same
// time and so did a neighbouring word (a lone common word may be the local
// speaker talking over the call), unless the word stands alone. Short
// unmatched runs between echoes go with them. Real cross-talk survives:
// different words are never removed.
func RemoveEcho(mic, system []transcript.Token) []transcript.Token {
	if len(mic) == 0 || len(system) == 0 {
		return mic
	}
	ms, ss := spans(mic), spans(system)
	matched := make([]bool, len(ms))
	for i, w := range ms {
		if w.key == "" {
			continue
		}
		j := sort.Search(len(ss), func(k int) bool { return ss[k].start >= w.start-echoLag })
		for ; j < len(ss) && ss[j].start <= w.start+echoLead; j++ {
			if ss[j].key == w.key {
				matched[i] = true
				break
			}
		}
	}
	near := func(a, b int) bool { return ms[b].start-ms[a].start < turnGap }
	echo := make([]bool, len(ms))
	for i := range ms {
		if !matched[i] {
			continue
		}
		prev, next := i > 0 && near(i-1, i), i+1 < len(ms) && near(i, i+1)
		echo[i] = prev && matched[i-1] || next && matched[i+1] || !prev && !next
	}
	for i := 0; i < len(ms); {
		if echo[i] {
			i++
			continue
		}
		j := i
		for j < len(ms) && !echo[j] {
			j++
		}
		if i > 0 && j < len(ms) && j-i <= echoFill {
			fill := true
			for k := i; k <= j; k++ {
				fill = fill && near(k-1, k)
			}
			for k := i; fill && k < j; k++ {
				echo[k] = true
			}
		}
		i = j
	}
	out := make([]transcript.Token, 0, len(mic))
	for i, w := range ms {
		if !echo[i] {
			out = append(out, mic[w.from:w.to]...)
		}
	}
	return out
}
