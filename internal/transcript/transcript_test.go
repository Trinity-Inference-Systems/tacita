package transcript

import (
	"fmt"
	"math"
	"strings"
	"sync"
	"testing"
)

// Synthetic speech: word n is a 0.3 s burst whose amplitude encodes n, so
// the fake decoder recognizes the same words wherever a window starts. A
// period follows the words listed as sentence ends.
const wordLen = SampleRate * 3 / 10

func burst(n int) []float32 {
	out := make([]float32, wordLen)
	for i := range out {
		out[i] = float32(0.2+0.001*float64(n)) * float32(1-2*(i%2))
	}
	return out
}

func silence(seconds float64) []float32 { return make([]float32, int(seconds*SampleRate)) }

type fakeDecoder struct {
	mu        sync.Mutex
	sentences map[int]bool
	windows   [][2]int // first and last word of each decoded window
}

func (f *fakeDecoder) decode(samples []float32) ([]Token, error) {
	var out []Token
	first, last := -1, -1
	for i := 0; i < len(samples); {
		if math.Abs(float64(samples[i])) < 0.1 {
			i++
			continue
		}
		start := i
		for i < len(samples) && math.Abs(float64(samples[i])) >= 0.1 {
			i++
		}
		if i-start < wordLen/2 {
			continue // a clipped fragment of a word is not recognized
		}
		n := int(math.Round((math.Abs(float64(samples[start])) - 0.2) * 1000))
		at := float64(start+i) / 2 / SampleRate
		out = append(out, Token{Text: fmt.Sprintf(" w%d", n), Start: at})
		if f.sentences[n] {
			out = append(out, Token{Text: ".", Start: at + 0.08})
		}
		if first < 0 {
			first = n
		}
		last = n
	}
	f.mu.Lock()
	f.windows = append(f.windows, [2]int{first, last})
	f.mu.Unlock()
	return out, nil
}

func (f *fakeDecoder) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.windows)
}

// feed appends audio in 100 ms blocks the way the capture loop does.
func feed(s *Stream, audio []float32, speech bool) {
	for i := 0; i < len(audio); i += SampleRate / 10 {
		s.Append(audio[i:min(i+SampleRate/10, len(audio))], speech)
	}
}

// say appends words separated by gap seconds of silence.
func say(s *Stream, gap float64, words ...int) {
	for _, n := range words {
		feed(s, burst(n), true)
		feed(s, silence(gap), false)
	}
}

// settle waits until no window is queued or decoding, as a decoder that
// keeps up with real time would have finished by the next block.
func settle(s *Stream) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for s.req != nil || s.busy {
		s.cond.Wait()
	}
}

func finalized(s *Stream) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return Text(s.final)
}

func TestSentencesFinalizeAcrossWindowsWithoutLosingOrRepeatingWords(t *testing.T) {
	f := &fakeDecoder{sentences: map[int]bool{4: true, 8: true}}
	var updates []string
	var mu sync.Mutex
	s := New(f.decode, Options{OnUpdate: func(toks []Token) {
		mu.Lock()
		updates = append(updates, Text(toks))
		mu.Unlock()
	}})
	say(s, 0.1, 1, 2, 3, 4)
	feed(s, silence(1), false)
	say(s, 0.1, 5, 6)
	s.Pause(false)
	settle(s)
	if got := finalized(s); got != "" {
		t.Fatalf("finalized %q before the next sentence was confirmed", got)
	}
	say(s, 0.1, 7, 8)
	feed(s, silence(1.5), false)
	say(s, 0.1, 9, 10)
	feed(s, silence(1), false)
	s.Pause(false)
	settle(s)
	if got := finalized(s); got != "w1 w2 w3 w4. w5 w6 w7 w8." {
		t.Fatalf("finalized %q", got)
	}
	say(s, 0.1, 11)
	toks, err := s.Finish()
	if err != nil {
		t.Fatal(err)
	}
	if got := Text(toks); got != "w1 w2 w3 w4. w5 w6 w7 w8. w9 w10 w11" {
		t.Fatalf("transcript %q", got)
	}
	if w := f.windows[len(f.windows)-1]; w[0] > 8 {
		t.Errorf("final window %v decoded without the finalized context", w)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(updates) != 2 || updates[1] != "w1 w2 w3 w4. w5 w6 w7 w8. w9 w10" {
		t.Errorf("updates %q", updates)
	}
}

func TestFinishReusesTheDecodeOfTheLastSpeech(t *testing.T) {
	f := &fakeDecoder{}
	s := New(f.decode, Options{})
	say(s, 0.1, 1, 2, 3)
	s.Pause(false)
	settle(s)
	feed(s, silence(2), false)
	toks, err := s.Finish()
	if err != nil || Text(toks) != "w1 w2 w3" {
		t.Fatalf("transcript %q, %v", Text(toks), err)
	}
	if f.count() != 1 {
		t.Fatalf("%d decodes; the pause decode already covered the speech", f.count())
	}
}

func TestFinishDecodesSpeechAfterThePause(t *testing.T) {
	f := &fakeDecoder{}
	s := New(f.decode, Options{})
	say(s, 0.1, 1, 2)
	s.Pause(false)
	settle(s)
	// A short word the VAD never confirmed, followed by silence.
	feed(s, silence(0.5), false)
	feed(s, burst(3), false)
	feed(s, silence(1), false)
	toks, err := s.Finish()
	if err != nil || Text(toks) != "w1 w2 w3" {
		t.Fatalf("transcript %q, %v", Text(toks), err)
	}
}

func TestFinishDecodesOnlyPastTheLastPause(t *testing.T) {
	f := &fakeDecoder{}
	s := New(f.decode, Options{Context: 0.5})
	say(s, 0.1, 1, 2, 3)
	feed(s, silence(0.6), true) // a pause the VAD still calls speech
	say(s, 0.1, 4, 5, 6)
	s.Pause(false)
	settle(s)
	say(s, 0.1, 7) // spoken right before Stop: no pause decode covers it
	toks, err := s.Finish()
	if err != nil || Text(toks) != "w1 w2 w3 w4 w5 w6 w7" {
		t.Fatalf("transcript %q, %v", Text(toks), err)
	}
	if w := f.windows[len(f.windows)-1]; w[0] < 3 || w[1] != 7 {
		t.Fatalf("final window covered words %d..%d; the pause decode had settled up to w3", w[0], w[1])
	}
}

func TestLongPauseFinalizesAndSilenceIsNotKept(t *testing.T) {
	f := &fakeDecoder{}
	s := New(f.decode, Options{})
	say(s, 0.1, 1, 2)
	feed(s, silence(1.5), false)
	s.Pause(true)
	settle(s)
	feed(s, silence(120), false)
	s.mu.Lock()
	kept := len(s.audio)
	s.mu.Unlock()
	if kept > 20*SampleRate {
		t.Errorf("kept %.0f s of audio through two minutes of silence", float64(kept)/SampleRate)
	}
	say(s, 0.1, 3)
	toks, err := s.Finish()
	if err != nil || Text(toks) != "w1 w2 w3" {
		t.Fatalf("transcript %q, %v", Text(toks), err)
	}
	if w := f.windows[len(f.windows)-1]; w[0] < 1 || w[1] != 3 {
		t.Errorf("final window %v", w)
	}
}

func TestLongSpeechIsCutInAPauseNotInAWord(t *testing.T) {
	f := &fakeDecoder{}
	s := New(f.decode, Options{MaxWindow: 6})
	var want []string
	for n := 1; n <= 40; n++ {
		feed(s, burst(n), true)
		gap := 0.05
		if n%7 == 0 {
			gap = 0.6 // a breath, but no sentence end
		}
		feed(s, silence(gap), true)
		settle(s)
		want = append(want, fmt.Sprintf("w%d", n))
	}
	toks, err := s.Finish()
	if err != nil {
		t.Fatal(err)
	}
	if got := Text(toks); got != strings.Join(want, " ") {
		t.Fatalf("transcript %q", got)
	}
	if f.count() < 3 {
		t.Errorf("%d windows for %.0f s of speech with a %v s limit", f.count(), 40*0.35, 6)
	}
}

func TestCancelDiscardsTheTranscript(t *testing.T) {
	f := &fakeDecoder{}
	s := New(f.decode, Options{})
	say(s, 0.1, 1, 2)
	s.Cancel()
	if _, err := s.Finish(); err != ErrCancelled {
		t.Fatalf("Finish after Cancel: %v", err)
	}
}

func TestContextRepunctuatesTheCut(t *testing.T) {
	// A window that ends at a pause sees no continuation and closes the
	// sentence; the next window's context shows it went on.
	toks := []Token{{Text: " w1", Start: 0.2}, {Text: " w2", Start: 0.5}, {Text: ",", Start: 0.6}, {Text: " w3", Start: 1.4}}
	s := &Stream{final: []Token{{Text: " w1", Start: 0.2}, {Text: " w2", Start: 0.5}, {Text: ".", Start: 0.6}}}
	if got := Text(s.joinBoundary(toks, 1.0)); got != "w3" {
		t.Fatalf("fresh tokens %q", got)
	}
	if got := Text(s.final); got != "w1 w2," {
		t.Fatalf("finalized %q", got)
	}
}

func TestIsPunctEuropeanMarks(t *testing.T) {
	for _, p := range []string{".", ",", "?", "!", "…", "¿", "¡", "«", "»", " ¿ "} {
		if !IsPunct(p) {
			t.Errorf("IsPunct(%q) = false, want true", p)
		}
	}
	for _, w := range []string{"", " ", "Hola", "¿Cómo", "»a"} {
		if IsPunct(w) {
			t.Errorf("IsPunct(%q) = true, want false", w)
		}
	}
}
