package meeting

import (
	"os"
	"strings"
	"testing"

	"gitlab.com/integral-inference/dictatr/internal/speech"
	"gitlab.com/integral-inference/dictatr/internal/transcript"
)

func said(toks []transcript.Token) string { return strings.TrimSpace(transcript.Text(toks)) }

func TestEchoOfTheCallIsDroppedFromTheMicrophone(t *testing.T) {
	// The call says a sentence; the microphone hears it 0.3 s later through
	// the speakers, mishearing one word, then the local speaker answers.
	system := tokens("Can you send the report by Friday?", 1.0, 1.2, 1.4, 1.6, 1.8, 2.0, 2.2)
	mic := tokens("Can you send a report by Friday? Yes, I will.", 1.3, 1.5, 1.7, 1.9, 2.1, 2.3, 2.5, 4.0, 4.2, 4.4)
	if got := said(RemoveEcho(mic, system)); got != "Yes, I will." {
		t.Fatalf("microphone after echo removal: %q", got)
	}
}

func TestCrossTalkSurvivesEchoRemoval(t *testing.T) {
	// Both sides talk at once with different words; one shared common word
	// is not an echo.
	system := tokens("the numbers look fine to me", 1.0, 1.2, 1.4, 1.6, 1.8, 2.0)
	mic := tokens("wait the chart is wrong", 1.1, 1.3, 1.5, 1.7, 1.9)
	if got := said(RemoveEcho(mic, system)); got != "wait the chart is wrong" {
		t.Fatalf("microphone after echo removal: %q", got)
	}
	// The same words long after the call said them are the local speaker.
	late := tokens("fine to me", 6.0, 6.2, 6.4)
	if got := said(RemoveEcho(late, system)); got != "fine to me" {
		t.Fatalf("late reply removed: %q", got)
	}
}

func TestSystemAudioIsLabelledRemoteAndEchoIsNotTranscribedTwice(t *testing.T) {
	dir := t.TempDir()
	rec, err := NewRecorder(dir)
	if err != nil {
		t.Fatal(err)
	}
	sysRec, err := NewSystemRecorder(rec)
	if err != nil {
		t.Fatal(err)
	}
	var paths []string
	for _, r := range []*Recorder{rec, sysRec} {
		if err := r.Append(make([]float32, 8*16000)); err != nil {
			t.Fatal(err)
		}
		path, err := r.Close()
		if err != nil {
			t.Fatal(err)
		}
		paths = append(paths, path)
	}
	mic, sysPath := paths[0], paths[1]
	p := &Processor{RegionsFunc: regions(speech.Region{Start: 0, End: 8, Speaker: 0})}
	micToks := tokens("Shall we start? Sure, go ahead. Great.", 0.5, 0.7, 0.9, 2.3, 2.5, 2.7, 5.0)
	sysToks := tokens("Sure, go ahead.", 2.0, 2.2, 2.4)
	res, err := p.Process(Channel{mic, micToks}, &Channel{sysPath, sysToks}, never)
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
	for _, path := range []string{mic, sysPath} {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("raw audio kept: %s", path)
		}
	}
}
