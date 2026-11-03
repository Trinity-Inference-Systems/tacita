package daemon

import (
	"bufio"
	"encoding/json"
	"io"
	"log"
	"os"
	"path/filepath"
	"testing"

	"gitlab.com/integral-inference/dictatr/internal/audio"
	"gitlab.com/integral-inference/dictatr/internal/config"
	"gitlab.com/integral-inference/dictatr/internal/testset"
)

func testsetLines(t *testing.T, dir string) []testset.Record {
	t.Helper()
	f, err := os.Open(filepath.Join(dir, testset.Index))
	if err != nil {
		return nil
	}
	defer f.Close()
	var out []testset.Record
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var r testset.Record
		if err := json.Unmarshal(sc.Bytes(), &r); err != nil {
			t.Fatalf("bad line %q: %v", sc.Text(), err)
		}
		out = append(out, r)
	}
	return out
}

func TestSaveAudioKeepsTheWholeDictationAndItsTexts(t *testing.T) {
	h := newHarness(t, func(c *config.Config) { c.Dictation.SaveAudio = true })
	h.ref.texts = []string{"um first.", "second."}
	h.run(silence(3), []step{h.send("push")}, talk(8), silence(4), talk(8), silence(4), []step{h.send("push")}, silence(2))

	dir := h.cfg.TestsetPath()
	waitFor(t, "test-set line", func() bool { return len(testsetLines(t, dir)) == 1 })
	r := testsetLines(t, dir)[0]
	pasted := h.ins.all()
	if len(pasted) != 1 || r.Pasted != pasted[0].text || r.Final != "um first. second." ||
		r.Alternate != "SOME WORDS SOME WORDS" || r.Mode != config.ModeDictation || r.Reference != "" || r.Reviewed {
		t.Fatalf("record %+v pastes %+v", r, pasted)
	}
	samples, rate, err := audio.ReadWAV(filepath.Join(dir, r.WAV))
	if err != nil || rate != audio.SampleRate {
		t.Fatalf("wav: rate %d err %v", rate, err)
	}
	// The pre-roll, both turns and the silence between and after them, not
	// just the last turn the recognizer decoded.
	if len(samples) < 24*blockSamples || r.Seconds != float64(len(samples))/audio.SampleRate {
		t.Fatalf("saved %d samples (%.2fs); want the whole dictation (>= 24 blocks)", len(samples), r.Seconds)
	}
}

func TestSaveAudioCapDropsOverlongDictations(t *testing.T) {
	cfg := config.Default()
	cfg.Dictation.SaveAudio = true
	d := &Daemon{log: log.New(io.Discard, "", 0), smode: config.ModeDictation}
	d.conf.Store(cfg)
	d.armSaveAudio(nil)
	block := make([]float32, audio.SampleRate)
	for range maxSaveAudio / audio.SampleRate {
		d.keepSaveAudio(block)
	}
	if d.saveN != maxSaveAudio {
		t.Fatalf("kept %d samples before the cap", d.saveN)
	}
	d.keepSaveAudio(block)
	if got := d.takeSaveAudio(); got != nil || d.saveBuf != nil {
		t.Fatalf("over-cap dictation kept %d samples", len(got))
	}
	d.smode = config.ModeMeeting
	d.armSaveAudio(nil)
	if d.saveBuf != nil {
		t.Fatal("armed for a meeting")
	}
}

func TestSaveAudioOffWritesNothing(t *testing.T) {
	h := newHarness(t, nil)
	h.ref.texts = []string{"words"}
	h.run(silence(3), []step{h.send("push")}, talk(8), silence(4), []step{h.send("push")}, silence(2))
	if got := h.ins.all(); len(got) != 1 {
		t.Fatalf("pastes %+v", got)
	}
	if _, err := os.Stat(h.cfg.TestsetPath()); !os.IsNotExist(err) {
		t.Fatalf("test set created with save_audio off: %v", err)
	}
}

func TestSaveAudioSkipsCancelledDictations(t *testing.T) {
	h := newHarness(t, func(c *config.Config) { c.Dictation.SaveAudio = true })
	h.ref.texts = []string{"words"}
	h.run(silence(3), []step{h.send("push")}, talk(8), []step{h.send("cancel")}, silence(4))
	if _, err := os.Stat(h.cfg.TestsetPath()); !os.IsNotExist(err) {
		t.Fatalf("cancelled dictation saved: %v", err)
	}
}
