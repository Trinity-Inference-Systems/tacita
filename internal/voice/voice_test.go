package voice

import (
	"math"
	"path/filepath"
	"strings"
	"testing"

	"gitlab.com/integral-inference/tacita/internal/transcript"
)

// levels builds a 20 ms level track: each span (start, end seconds) at its
// dB, silence elsewhere.
func levels(seconds float64, spans ...[3]float64) []float32 {
	out := make([]float32, int(seconds*50))
	for i := range out {
		out[i] = -70
	}
	for _, s := range spans {
		for i := int(s[0] * 50); i < int(s[1]*50) && i < len(out); i++ {
			out[i] = float32(s[2])
		}
	}
	return out
}

// toks makes one token per word, a word every 0.4 s from start, each with
// log-probability lp.
func toks(text string, start float64, lp float32) []transcript.Token {
	var out []transcript.Token
	for i, w := range strings.Fields(text) {
		out = append(out, transcript.Token{Text: " " + w, Start: start + 0.4*float64(i), LogProb: lp})
	}
	return out
}

func text(t []transcript.Token) string { return strings.TrimSpace(transcript.Text(t)) }

func TestQuietUnsureWordsFromSomeoneElseAreDropped(t *testing.T) {
	// The speaker talks at -20 dB; someone across the room at -38 dB is
	// transcribed with low confidence.
	mine := toks("please send the report today", 0.2, -0.05)
	theirs := toks("lunch is downstairs", 2.5, -1.5)
	all := append(append([]transcript.Token{}, mine...), theirs...)
	s := Session{Levels: levels(4, [3]float64{0, 2.2, -20}, [3]float64{2.3, 3.8, -38})}
	kept, _ := Filter(all, s, DefaultOptions)
	if got := text(kept); got != "please send the report today" {
		t.Fatalf("kept %q", got)
	}
}

func TestOneSignalAloneNeverDropsAWord(t *testing.T) {
	// A loud word the recognizer was unsure of, and a quiet word it was
	// sure of, are both the speaker's.
	all := append(toks("we ship on thursday", 0.2, -0.05), toks("kubernetes", 1.8, -1.5)...)
	all = append(all, toks("okay", 2.4, -0.05)...)
	s := Session{Levels: levels(3, [3]float64{0, 2.2, -20}, [3]float64{2.25, 2.9, -40})}
	kept, _ := Filter(all, s, DefaultOptions)
	if got := text(kept); got != "we ship on thursday kubernetes okay" {
		t.Fatalf("kept %q", got)
	}
}

func TestTheEnrolledVoiceIsAlwaysKept(t *testing.T) {
	// The speaker trails off, quiet and unsure; the voice check knows them.
	all := append(toks("so that is the plan", 0.2, -0.05), toks("i guess", 2.4, -1.5)...)
	s := Session{Levels: levels(3.4, [3]float64{0, 2.1, -20}, [3]float64{2.1, 3.4, -35}),
		Windows: []Window{{0, 2.1, 0.6, 1}, {2.1, 3.4, 0.55, 1}}}
	kept, _ := Filter(all, s, DefaultOptions)
	if got := text(kept); got != "so that is the plan i guess" {
		t.Fatalf("kept %q", got)
	}
	// The same quiet words in another voice go, and so does another voice
	// as loud as the speaker's.
	s.Windows[1].Score = 0.1
	if kept, _ := Filter(all, s, DefaultOptions); text(kept) != "so that is the plan" {
		t.Fatalf("kept %q", text(kept))
	}
	s.Levels = levels(3.4, [3]float64{0, 3.4, -20})
	if kept, _ := Filter(all, s, DefaultOptions); text(kept) != "so that is the plan" {
		t.Fatalf("equally loud other voice: kept %q", text(kept))
	}
}

type fakeEmbedder struct{}

// Embed returns a direction that encodes the window's loudness: loud audio
// is "the speaker", quiet audio another voice.
func (fakeEmbedder) Embed(x []float32) ([]float32, error) {
	if rms(x) > 0.05 {
		return []float32{1, 0}, nil
	}
	return []float32{0, 1}, nil
}

func tone(n int, amp float32) []float32 {
	out := make([]float32, n)
	for i := range out {
		out[i] = amp * float32(math.Sin(float64(i)*0.3))
	}
	return out
}

func TestTrackedSessionLetsTheFilterDropAnotherVoice(t *testing.T) {
	tr := NewTracker(fakeEmbedder{}, &Profile{Embedding: []float32{1, 0}})
	tr.Unpaced()
	block := sampleRate / 10
	add := func(n int, amp float32, speech bool) {
		for range n {
			tr.Add(tone(block, amp), speech)
		}
	}
	add(30, 0.3, true)  // 0-3 s: the speaker
	add(20, 0.02, true) // 3-5 s: someone quieter, confidently transcribed
	add(20, 0, false)   // 5-7 s: silence, never checked
	tr.Flush()
	s := tr.Wait()
	for _, w := range s.Windows {
		if w.End > 5.6 {
			t.Fatalf("checked silence: %+v", w)
		}
	}
	if len(s.Levels) != 350 {
		t.Fatalf("%d levels for 7 s", len(s.Levels))
	}
	// The other voice's words, clear of the change of voice: a word right
	// at it falls in checks of both voices and may stay.
	all := append(toks("we ship on friday morning", 0.4, -0.05), toks("is lunch ready", 4.0, -0.05)...)
	kept, _ := Filter(all, s, DefaultOptions)
	if got := text(kept); got != "we ship on friday morning" {
		t.Fatalf("kept %q", got)
	}
}

func TestTrackerWithoutProfileMeasuresLevelsOnly(t *testing.T) {
	tr := NewTracker(nil, nil)
	tr.Add(tone(sampleRate, 0.3), true)
	tr.Flush()
	if s := tr.Wait(); len(s.Levels) != 50 || len(s.Windows) != 0 {
		t.Fatalf("levels %d windows %d", len(s.Levels), len(s.Windows))
	}
}

func TestEnrollNeedsEnoughSpeechAndSavesPrivately(t *testing.T) {
	short := append(tone(5*sampleRate, 0.3), make([]float32, sampleRate)...)
	if _, err := Enroll(fakeEmbedder{}, short, "m.onnx", ""); err == nil {
		t.Fatal("enrolled from 5 s of speech")
	}
	long := tone(20*sampleRate, 0.3)
	for i := range long { // a quiet room under the speech
		if i%sampleRate < sampleRate/5 {
			long[i] = 0.0005
		}
	}
	p, err := Enroll(fakeEmbedder{}, long, "dir/m.onnx", "USB mic")
	if err != nil {
		t.Fatal(err)
	}
	if p.Similarity([]float32{2, 0}) < 0.99 || p.Model != "m.onnx" || len(p.Self) < 4 {
		t.Fatalf("profile %+v", p)
	}
	path := filepath.Join(t.TempDir(), "voice.json")
	if err := p.Save(path); err != nil {
		t.Fatal(err)
	}
	back, err := Load(path)
	if err != nil || back == nil || back.Device != "USB mic" {
		t.Fatalf("load %+v %v", back, err)
	}
	if missing, err := Load(filepath.Join(t.TempDir(), "none.json")); missing != nil || err != nil {
		t.Fatalf("missing profile %v %v", missing, err)
	}
}

func TestSparseWindowsAndNormalTrailingDropKeepSpeakersWords(t *testing.T) {
	// A quick 2-word dictation inside a 1.5 s window that is mostly silence
	// (Speech < minWindowSpeech) must not be wiped even when TitaNet's
	// silence-diluted embedding scores low.
	short := toks("Yeah, cool.", 0.4, -0.01)
	sparse := Session{
		Levels:  levels(1.8, [3]float64{0.3, 1.1, -18}),
		Windows: []Window{{Start: 0, End: 1.5, Score: 0.08, Speech: 0.33}},
	}
	if kept, _ := Filter(short, sparse, DefaultOptions); text(kept) != "Yeah, cool." {
		t.Fatalf("sparse short dictation dropped: kept %q", text(kept))
	}

	// A speaker naturally dropping ~10 dB on the final word with high ASR
	// confidence and a moderate TitaNet dip (0.16) keeps the final word.
	phrase := toks("feature complete in every language again six options", 0.2, -0.01)
	s := Session{
		Levels:  levels(4.0, [3]float64{0, 2.8, -22}, [3]float64{2.8, 3.6, -32}),
		Windows: []Window{{0, 2.8, 0.42, 0.9}, {2.4, 3.9, 0.16, 0.6}},
	}
	if kept, _ := Filter(phrase, s, DefaultOptions); text(kept) != "feature complete in every language again six options" {
		t.Fatalf("trailing word dropped: kept %q", text(kept))
	}
}
