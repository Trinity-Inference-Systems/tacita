package daemon

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"gitlab.com/integral-inference/tacita/internal/config"
	"gitlab.com/integral-inference/tacita/internal/insert"
	"gitlab.com/integral-inference/tacita/internal/screenctx"
	"gitlab.com/integral-inference/tacita/internal/speech"
)

type clipInserter struct {
	clip string
}

func (c clipInserter) Dictate(text string, r insert.Request) insert.Result {
	return insert.Result{OK: true, Executed: true}
}
func (c clipInserter) CopyOnly(text string) insert.Result { return insert.Result{OK: true} }
func (c clipInserter) ReadText() (string, error)          { return c.clip, nil }

func TestDaemonScreenContextAndClipboardSplice(t *testing.T) {
	cfg := config.Default()
	cfg.Polish.Enabled = false // deterministic only
	cfg.Polish.Phonetic = true
	cfg.Polish.ClipboardPhrase = true
	cfg.Dictation.ScreenContext = true

	d := &Daemon{
		opts: Options{
			Inserter: clipInserter{clip: "https://example.com/FOO_Bar?x=1"},
		},
		log: nopLogger{},
	}
	d.setConfig(cfg)
	d.token = 42
	d.screenTerms = screenctx.ExtractTerms("SpatialTypingEngine.swift — Vercel", screenctx.DefaultMaxTerms)

	got := d.refine(42, "open spatial typing engine and send my clipboard to versell", "")
	want := "open SpatialTypingEngine and send https://example.com/FOO_Bar?x=1 to Vercel"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}

	// Verify SchizoPost still splices clipboard 100% verbatim (no lowercasing or punctuation strip on URL!).
	cfg2 := cfg.Clone()
	cfg2.Polish.SchizoPost = true
	d.setConfig(cfg2)
	gotSchizo := d.refine(42, "Check out my clipboard!", "")
	wantSchizo := "check out https://example.com/FOO_Bar?x=1"
	if gotSchizo != wantSchizo {
		t.Fatalf("schizo clipboard splice got %q, want %q", gotSchizo, wantSchizo)
	}
}

func TestConfigUpdateSupportsYoloAppsAndNewFields(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.toml")
	cfg, err := config.Update(p, config.Updates{
		"audio":     {"adaptive_release_tail": true, "max_release_tail": 0.4},
		"exec":      {"yolo_apps": []string{"ghostty", "cursor"}, "yolo_delay_ms": 450},
		"dictation": {"screen_context": true},
		"polish":    {"clipboard_phrase": true},
	})
	if err != nil {
		t.Fatalf("config.Update failed: %v", err)
	}
	if len(cfg.Exec.YoloApps) != 2 || cfg.Exec.YoloApps[0] != "ghostty" || cfg.Exec.YoloDelayMS != 450 {
		t.Fatalf("unexpected yolo config: %+v", cfg.Exec)
	}
	if !cfg.Audio.AdaptiveReleaseTail || cfg.Audio.MaxReleaseTail != 0.4 {
		t.Fatalf("unexpected adaptive tail config: %+v", cfg.Audio)
	}
	// Reload from disk to verify TOML round-trip.
	reloaded, err := config.Load(p)
	if err != nil {
		t.Fatalf("reload failed: %v", err)
	}
	if len(reloaded.Exec.YoloApps) != 2 || reloaded.Exec.YoloApps[1] != "cursor" {
		t.Fatalf("reloaded yolo_apps = %v", reloaded.Exec.YoloApps)
	}
}

type spyVocabRefiner struct {
	fail       bool
	closed     bool
	plainCalls int
	vocabCalls int
	lastVocab  []string
}

func (s *spyVocabRefiner) Warm() error { return nil }
func (s *spyVocabRefiner) Close()      { s.closed = true }
func (s *spyVocabRefiner) Recognize([]float32) ([]speech.Token, error) {
	s.plainCalls++
	if s.fail {
		return nil, errors.New("boom")
	}
	return []speech.Token{{Text: "plain"}}, nil
}
func (s *spyVocabRefiner) RecognizeWithVocab(_ []float32, vocab []string) ([]speech.Token, error) {
	s.vocabCalls++
	s.lastVocab = append([]string(nil), vocab...)
	if s.fail {
		return nil, errors.New("vocab boom")
	}
	return []speech.Token{{Text: "boosted"}}, nil
}

func TestDaemonDecoderBoostsVocabExceptInRawMode(t *testing.T) {
	dir := t.TempDir()
	cfg := config.Default()
	cfg.Polish.Words = filepath.Join(dir, "words.json")
	cfg.Polish.CustomWords = filepath.Join(dir, "vocabulary.json")
	if err := os.WriteFile(cfg.WordsPath(), []byte(`{"Tacita": "dictator"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cfg.VocabularyPath(), []byte(`{"kubernetees": "Kubernetes"}`), 0o600); err != nil {
		t.Fatal(err)
	}

	spy := &spyVocabRefiner{}
	d := &Daemon{
		engines: &Engines{Refiner: spy},
		log:     nopLogger{},
	}
	d.setConfig(cfg)
	d.token = 7
	d.screenTerms = screenctx.ExtractTerms("SpatialTypingEngine.swift", screenctx.DefaultMaxTerms)

	dec := d.decoderFor(7, config.ModeDictation, false)
	toks, err := dec(make([]float32, 160))
	if err != nil || len(toks) != 1 || toks[0].Text != "boosted" {
		t.Fatalf("dictation decode got (%v, %v)", toks, err)
	}
	if spy.vocabCalls != 1 {
		t.Fatalf("vocabCalls = %d, want 1", spy.vocabCalls)
	}
	for _, want := range []string{"SpatialTypingEngine", "Tacita", "Kubernetes"} {
		if !slices.Contains(spy.lastVocab, want) {
			t.Fatalf("vocab %v missing %q", spy.lastVocab, want)
		}
	}

	// Raw dictation must never send boost terms, even if the session token is superseded mid-flight.
	rawDec := d.decoderFor(7, config.ModeDictation, true)
	d.mu.Lock()
	d.token = 8
	d.mu.Unlock()
	toks, err = rawDec(make([]float32, 160))
	if err != nil || len(toks) != 1 || toks[0].Text != "plain" {
		t.Fatalf("raw decode got (%v, %v)", toks, err)
	}
	if spy.plainCalls != 1 || spy.vocabCalls != 1 {
		t.Fatalf("expected raw mode to skip vocab: plain=%d vocab=%d", spy.plainCalls, spy.vocabCalls)
	}
}

func TestFallbackRefinerForwardsVocabAndDegrades(t *testing.T) {
	primary := &spyVocabRefiner{}
	backup := &spyVocabRefiner{}
	fb := &fallbackRefiner{primary: primary, backup: backup, log: nopLogger{}}

	toks, err := fb.RecognizeWithVocab(make([]float32, 160), []string{"Tacita"})
	if err != nil || len(toks) != 1 || toks[0].Text != "boosted" || len(primary.lastVocab) != 1 {
		t.Fatalf("primary vocab forward failed: toks=%v err=%v vocab=%v", toks, err, primary.lastVocab)
	}

	primary.fail = true
	toks, err = fb.RecognizeWithVocab(make([]float32, 160), []string{"Tacita"})
	if err != nil || len(toks) != 1 || toks[0].Text != "plain" || !primary.closed || backup.plainCalls != 1 {
		t.Fatalf("fallback failed: toks=%v err=%v closed=%v backup=%d", toks, err, primary.closed, backup.plainCalls)
	}
}
