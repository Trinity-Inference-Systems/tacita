//go:build tcpp || vulkan

package speech

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gitlab.com/integral-inference/tacita/internal/config"
)

func TestVulkanNamesTheInstallCommandForAMissingModel(t *testing.T) {
	_, err := NewVulkan(VulkanConfig{Model: filepath.Join(t.TempDir(), "missing.gguf")})
	if err == nil || !strings.Contains(err.Error(), "tacita models install") {
		t.Fatalf("missing model: %v", err)
	}
}

// installedGGUF is TACITA_TEST_GGUF or the installed GGUF model.
func installedGGUF(t *testing.T) string {
	t.Helper()
	path := os.Getenv("TACITA_TEST_GGUF")
	if path == "" {
		path = config.Default().MustResolve(config.Default().ASR.FinalGGUF)
	}
	if _, err := os.Stat(path); err != nil {
		t.Skip("GGUF model not installed; run tacita models install or set TACITA_TEST_GGUF")
	}
	return path
}

func TestVulkanLoadsProbesAndTrimsWhenIdle(t *testing.T) {
	v, err := NewVulkan(VulkanConfig{Model: installedGGUF(t), Backend: "vulkan", Threads: 2, TrimIdle: 10 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	defer v.Close()
	if err := v.Warm(); err != nil {
		t.Skipf("no usable Vulkan device: %v", err)
	}
	if b := v.Backend(); !strings.Contains(strings.ToLower(b), "vulkan") {
		t.Fatalf("backend %q", b)
	}
	toks, err := v.Recognize(make([]float32, 2*sampleRate))
	if err != nil {
		t.Fatal(err)
	}
	if len(toks) != 0 {
		t.Errorf("silence decoded as %v", toks)
	}
	time.Sleep(50 * time.Millisecond) // the idle trim runs meanwhile
	if _, err := v.RecognizeWithVocab(make([]float32, sampleRate), []string{"Tacita", "Vulkan"}); err != nil {
		t.Fatalf("decode with vocab after an idle trim: %v", err)
	}
}

func TestTranscribeCPULoadsAndDecodesSilence(t *testing.T) {
	v, err := NewVulkan(VulkanConfig{Model: installedGGUF(t), Backend: "cpu", Threads: 2})
	if err != nil {
		t.Fatal(err)
	}
	defer v.Close()
	if err := v.Warm(); err != nil {
		t.Fatal(err)
	}
	if b := v.Backend(); !strings.Contains(strings.ToLower(b), "cpu") {
		t.Fatalf("backend %q", b)
	}
	toks, err := v.Recognize(make([]float32, 2*sampleRate))
	if err != nil {
		t.Fatal(err)
	}
	if len(toks) != 0 {
		t.Errorf("silence decoded as %v", toks)
	}
	// Verify native vocabulary boosting path (C string alloc/free + PhraseBoost) on CPU,
	// including control-token literals (<blank> is token id 1024 in Parakeet GGUF).
	toks, err = v.RecognizeWithVocab(make([]float32, sampleRate), []string{"Tacita", "Kubernetes", "  Tacita  ", "", "<blank>"})
	if err != nil {
		t.Fatalf("RecognizeWithVocab on CPU: %v", err)
	}
	if len(toks) != 0 {
		t.Errorf("silence with vocab decoded as %v", toks)
	}
	// Exercise Layer 2 retry in run() directly (bypassing SanitizeVocab) to prove
	// a rejected control token never fails the decode or trips permanent fallback.
	v.mu.Lock()
	toks, err = v.run(make([]float32, sampleRate), []string{"<blank>"})
	v.mu.Unlock()
	if err != nil {
		t.Fatalf("run() control-token retry failed: %v", err)
	}
	if len(toks) != 0 {
		t.Errorf("silence after control-token retry decoded as %v", toks)
	}
}
