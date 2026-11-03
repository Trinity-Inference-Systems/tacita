package speech

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gitlab.com/integral-inference/dictatr/internal/audio"
)

func TestDefaultOptionsNeedNoConfigFile(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	got, err := DefaultEngineOptions(4).Provider()
	if err != nil || got != "cpu" {
		t.Fatalf("provider = %q, %v; want plain cpu", got, err)
	}
}

func TestProviderConfigFile(t *testing.T) {
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)
	t.Setenv("HOME", cache) // macOS caches live under ~/Library/Caches
	opts := EngineOptions{Threads: 4}
	p, err := opts.Provider()
	if err != nil {
		t.Fatal(err)
	}
	path, ok := strings.CutPrefix(p, "cpu:")
	if !ok {
		t.Fatalf("provider = %q, want cpu:<file>", p)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{
		"SessionConfig.session.intra_op.allow_spinning=0",
		"SessionConfig.session.inter_op.allow_spinning=0",
		"EnableMemPattern=0",
	} {
		if !strings.Contains(string(data), line+"\n") {
			t.Errorf("config lacks %q:\n%s", line, data)
		}
	}
	info, _ := os.Stat(path)
	again, err := opts.Provider()
	if err != nil || again != p {
		t.Fatalf("second provider = %q, %v; want %q", again, err, p)
	}
	if info2, _ := os.Stat(path); !info2.ModTime().Equal(info.ModTime()) {
		t.Error("an unchanged config file was rewritten")
	}

	spinOnly, err := EngineOptions{Threads: 4, MemPattern: true}.Provider()
	if err != nil || spinOnly == p {
		t.Fatalf("spinning-only provider = %q, %v; want its own file", spinOnly, err)
	}
	data, _ = os.ReadFile(strings.TrimPrefix(spinOnly, "cpu:"))
	if strings.Contains(string(data), "EnableMemPattern") {
		t.Errorf("spinning-only config sets the memory pattern:\n%s", data)
	}
	if left, _ := filepath.Glob(filepath.Join(filepath.Dir(path), "*.tmp")); len(left) != 0 {
		t.Errorf("temporary files left behind: %v", left)
	}
}

// benchClip is a FLEURS sentence from the local dictation benchmark
// (experiments/README.md), which is not committed.
func benchClip(t *testing.T) []float32 {
	t.Helper()
	samples, rate, err := audio.ReadWAV("../../data/dictation-bench/utt/fleurs-0000.wav")
	if err != nil || rate != audio.SampleRate {
		t.Skip("dictation benchmark audio not present")
	}
	return samples
}

func TestOfflineOptionsKeepTranscript(t *testing.T) {
	cfg := installedModels(t)
	samples := benchClip(t)
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	dir := cfg.MustResolve(cfg.ASR.FinalEN)
	text := func(opts EngineOptions) ([]Token, string) {
		o, err := NewOfflineWith(dir, opts)
		if err != nil {
			t.Fatal(err)
		}
		defer o.Close()
		toks, err := o.Recognize(samples)
		if err != nil {
			t.Fatal(err)
		}
		var b strings.Builder
		for _, tok := range toks {
			b.WriteString(tok.Text)
		}
		return toks, b.String()
	}
	toks, base := text(DefaultEngineOptions(4))
	if !strings.Contains(strings.ToLower(base), "communication channels") {
		t.Fatalf("default transcript %q lacks the spoken words", base)
	}
	for _, tok := range toks {
		if tok.LogProb > 0 || tok.LogProb < -50 {
			t.Errorf("token %q log-probability %v out of range", tok.Text, tok.LogProb)
		}
	}
	if toks[0].LogProb == 0 && toks[len(toks)-1].LogProb == 0 {
		t.Error("no token log-probabilities reported")
	}
	if _, quiet := text(EngineOptions{Threads: 4}); quiet != base {
		t.Errorf("spinning and memory pattern off changed the transcript:\n%q\n%q", base, quiet)
	}
	if _, pen := text(EngineOptions{Threads: 4, Spinning: true, MemPattern: true, BlankPenalty: 0.5}); pen == "" {
		t.Error("blank penalty 0.5 produced no text")
	}
}
