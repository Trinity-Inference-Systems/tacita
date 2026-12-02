package meeting

import (
	"os"
	"strings"
	"testing"

	"gitlab.com/integral-inference/tacita/internal/speech"
	"gitlab.com/integral-inference/tacita/internal/transcript"
)

// callRecordings writes a meeting's microphone and system recordings of the
// given length, each holding one constant sample value.
func callRecordings(t *testing.T, seconds int, micLevel, sysLevel float32) (mic, sys string) {
	t.Helper()
	rec, err := NewRecorder(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	sysRec, err := NewSystemRecorder(rec)
	if err != nil {
		t.Fatal(err)
	}
	var paths []string
	for _, r := range []struct {
		rec   *Recorder
		level float32
	}{{rec, micLevel}, {sysRec, sysLevel}} {
		samples := make([]float32, seconds*16000)
		for i := range samples {
			samples[i] = r.level
		}
		if err := r.rec.Append(samples); err != nil {
			t.Fatal(err)
		}
		path, err := r.rec.Close()
		if err != nil {
			t.Fatal(err)
		}
		paths = append(paths, path)
	}
	return paths[0], paths[1]
}

func TestMicrophoneWordsComeFromTheEchoCancelledAudio(t *testing.T) {
	mic, sys := callRecordings(t, 8, 0.5, 0.25)
	// Live, the microphone also caught the call's "Sure, go ahead." through
	// the speakers; after cancellation only the room's words remain.
	live := tokens("Shall we start? Sure, go ahead. Great.", 0.5, 0.7, 0.9, 2.3, 2.5, 2.7, 5.0)
	p := &Processor{RegionsFunc: regions(speech.Region{Start: 0, End: 8, Speaker: 0}),
		EchoFunc: func(m, s []float32, _ func() bool) ([]float32, error) {
			if m[0] != 0.5 || s[0] != 0.25 {
				t.Errorf("canceller got mic %v and system %v", m[0], s[0])
			}
			out := make([]float32, len(m))
			for i := range out {
				out[i] = 0.125
			}
			return out, nil
		},
		Transcribe: func(samples []float32, _ func() bool) ([]transcript.Token, error) {
			if samples[0] != 0.125 {
				t.Errorf("recognized audio still holds the echo: %v", samples[0])
			}
			return tokens("Shall we start? Great.", 0.5, 0.7, 0.9, 5.0), nil
		}}
	res, err := p.Process(Channel{mic, live}, &Channel{sys, tokens("Sure, go ahead.", 2.0, 2.2, 2.4)}, never)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(res.Document)
	doc := string(data)
	for _, want := range []string{"] Speaker 1: Shall we start?\n", "] Remote speaker 1: Sure, go ahead.\n",
		"] Speaker 1: Great.\n", "2 speakers · microphone and system audio"} {
		if !strings.Contains(doc, want) {
			t.Errorf("document lacks %q:\n%s", want, doc)
		}
	}
	if strings.Count(doc, "go ahead") != 1 {
		t.Errorf("call transcribed twice:\n%s", doc)
	}
	for _, path := range []string{mic, sys} {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("raw audio kept: %s", path)
		}
	}
}

func TestOneToOneCallReadsInTurnOrder(t *testing.T) {
	// One voice on each side taking turns; the call speaks first. Each
	// side's turns stay apart even though one speaker said them all.
	mic, sys := callRecordings(t, 10, 0, 0)
	micToks := append(tokens("Good, thanks.", 3.0, 3.2), tokens("And yourself?", 8.0, 8.2)...)
	p := &Processor{RegionsFunc: regions(speech.Region{Start: 0, End: 10, Speaker: 0}),
		EchoFunc:   func(m, _ []float32, _ func() bool) ([]float32, error) { return m, nil },
		Transcribe: func([]float32, func() bool) ([]transcript.Token, error) { return micToks, nil }}
	sysToks := append(tokens("Hi, how are you?", 0.5, 0.7, 0.9, 1.1), tokens("Great to hear.", 6.0, 6.2, 6.4)...)
	res, err := p.Process(Channel{Recording: mic}, &Channel{sys, sysToks}, never)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(res.Document)
	doc := string(data)
	at := -1
	for _, want := range []string{"] Remote speaker 1: Hi, how are you?\n", "] Speaker 1: Good, thanks.\n",
		"] Remote speaker 1: Great to hear.\n", "] Speaker 1: And yourself?"} {
		i := strings.Index(doc, want)
		if i <= at {
			t.Fatalf("%q missing or out of turn order:\n%s", want, doc)
		}
		at = i
	}
}
