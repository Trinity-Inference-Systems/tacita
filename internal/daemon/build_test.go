package daemon

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"gitlab.com/integral-inference/tacita/internal/config"
	"gitlab.com/integral-inference/tacita/internal/speech"
)

type lines []string

func (l *lines) Printf(format string, args ...any) { *l = append(*l, fmt.Sprintf(format, args...)) }

// fakeRecognizer answers with its name, or fails with warmErr/recErr.
type fakeRecognizer struct {
	name            string
	warmErr, recErr error
	warms, recs     int
	closes          int
}

func (r *fakeRecognizer) Warm() error { r.warms++; return r.warmErr }
func (r *fakeRecognizer) Recognize([]float32) ([]speech.Token, error) {
	r.recs++
	if r.recErr != nil {
		return nil, r.recErr
	}
	return []speech.Token{{Text: " " + r.name}}, nil
}
func (r *fakeRecognizer) Close()          { r.closes++ }
func (r *fakeRecognizer) Backend() string { return r.name }

func recognizeName(t *testing.T, r Refiner) string {
	t.Helper()
	toks, err := r.Recognize(make([]float32, 160))
	if err != nil || len(toks) != 1 {
		t.Fatalf("recognize: %v %v", toks, err)
	}
	return strings.TrimSpace(toks[0].Text)
}

func TestFallbackRefinerUsesPrimaryWhileItWorks(t *testing.T) {
	var log lines
	gpu, cpu := &fakeRecognizer{name: "gpu"}, &fakeRecognizer{name: "cpu"}
	f := &fallbackRefiner{primary: gpu, backup: cpu, log: &log}
	if err := f.Warm(); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		if got := recognizeName(t, f); got != "gpu" {
			t.Fatalf("decoded by %s", got)
		}
	}
	if cpu.warms+cpu.recs != 0 {
		t.Fatalf("backup used: %+v", cpu)
	}
	if len(log) != 1 || !strings.Contains(log[0], "final ASR on gpu") {
		t.Fatalf("log %q", log)
	}
	f.Close()
	if gpu.closes != 1 || cpu.closes != 1 {
		t.Fatalf("close: gpu %d cpu %d", gpu.closes, cpu.closes)
	}
}

func TestFallbackRefinerSwitchesForGoodWhenWarmFails(t *testing.T) {
	var log lines
	gpu, cpu := &fakeRecognizer{name: "gpu", warmErr: errors.New("no Vulkan device available")}, &fakeRecognizer{name: "cpu"}
	f := &fallbackRefiner{primary: gpu, backup: cpu, log: &log}
	if err := f.Warm(); err != nil {
		t.Fatal(err)
	}
	if cpu.warms != 1 || gpu.closes != 1 {
		t.Fatalf("backup warms %d, primary closes %d", cpu.warms, gpu.closes)
	}
	if got := recognizeName(t, f); got != "cpu" || gpu.recs != 0 {
		t.Fatalf("decoded by %s after a failed warm (primary decodes %d)", got, gpu.recs)
	}
	if len(log) != 1 || !strings.Contains(log[0], "no Vulkan device available") {
		t.Fatalf("log %q", log)
	}
}

func TestFallbackRefinerRetriesAFailedDecodeOnBackup(t *testing.T) {
	var log lines
	gpu, cpu := &fakeRecognizer{name: "gpu"}, &fakeRecognizer{name: "cpu"}
	f := &fallbackRefiner{primary: gpu, backup: cpu, log: &log}
	if err := f.Warm(); err != nil {
		t.Fatal(err)
	}
	gpu.recErr = errors.New("transcribe.cpp decode: backend error")
	for range 2 {
		if got := recognizeName(t, f); got != "cpu" {
			t.Fatalf("decoded by %s", got)
		}
	}
	if gpu.recs != 1 || gpu.closes != 1 || cpu.recs != 2 {
		t.Fatalf("primary decodes %d closes %d, backup decodes %d", gpu.recs, gpu.closes, cpu.recs)
	}
	if len(log) != 2 || !strings.Contains(log[1], "backend error") {
		t.Fatalf("log %q", log)
	}
}

func TestFinalRefinerChoice(t *testing.T) {
	sherpa := &fakeRecognizer{name: "sherpa"}
	cfg := config.Default()
	cfg.ASR.Engine = config.EngineSherpa
	var log lines
	if r := finalRefiner(cfg, sherpa, &log); r != sherpa || len(log) != 0 {
		t.Fatalf("sherpa engine: %T, log %q", r, log)
	}
	// A missing GGUF file (or, without -tags tcpp, the build itself)
	// leaves sherpa in charge and says why.
	for _, engine := range []string{config.EngineAuto, config.EngineVulkan, config.EngineCPU} {
		log = nil
		cfg = config.Default()
		cfg.ASR.Engine = engine
		cfg.ASR.FinalGGUF = filepath.Join(t.TempDir(), "missing.gguf")
		if r := finalRefiner(cfg, sherpa, &log); r != sherpa {
			t.Fatalf("%s without a model: %T", engine, r)
		}
		if len(log) != 1 || !strings.Contains(log[0], "using sherpa-onnx") {
			t.Fatalf("%s log %q", engine, log)
		}
	}
}

func TestPreviousFinalModelServesUntilTheDefaultIsInstalled(t *testing.T) {
	cfg := config.Default()
	resolve := func(p string) (string, error) { return "/data/" + p, nil }
	dir, _ := resolve(cfg.ASR.FinalEN)
	prev, _ := resolve(cfg.FinalENFallback())
	have := map[string]bool{prev: true}
	installed := func(d string) bool { return have[d] }
	var log lines
	if got := installedFinalDir(cfg, dir, resolve, installed, &log); got != prev || len(log) != 1 {
		t.Fatalf("default not installed: %q, log %q", got, log)
	}
	have[dir] = true
	if got := installedFinalDir(cfg, dir, resolve, installed, &log); got != dir {
		t.Fatalf("default installed: %q", got)
	}
	// With neither installed the default stays, so the load error names it.
	have = map[string]bool{}
	if got := installedFinalDir(cfg, dir, resolve, installed, &log); got != dir {
		t.Fatalf("nothing installed: %q", got)
	}
	// A custom final model never falls back.
	cfg.ASR.FinalEN = "/opt/asr"
	have[prev] = true
	if got := installedFinalDir(cfg, "/opt/asr", resolve, installed, &log); got != "/opt/asr" {
		t.Fatalf("custom model: %q", got)
	}
}
