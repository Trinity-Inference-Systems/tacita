package daemon

import (
	"path/filepath"
	"testing"

	"gitlab.com/integral-inference/tacita/internal/config"
	"gitlab.com/integral-inference/tacita/internal/insert"
	"gitlab.com/integral-inference/tacita/internal/screenctx"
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
