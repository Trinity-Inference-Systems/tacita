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

func installedCohereGGUF(t *testing.T) string {
	t.Helper()
	cfg := config.Default()
	cfg.ASR.Model = config.ModelCohere
	candidates := []string{
		os.Getenv("TACITA_TEST_COHERE_GGUF"),
		cfg.MustResolve(cfg.EffectiveFinalGGUF()),
		"/home/waffle/foundry/tacita-lab/data/cohere-nano/models/cohere-transcribe-2.0-nano-UD-MXFP4-Q6-GPTQ.gguf",
	}
	for _, p := range candidates {
		if p == "" {
			continue
		}
		if info, err := os.Stat(p); err == nil && info.Mode().IsRegular() && info.Size() > 0 {
			return p
		}
	}
	t.Skip("Cohere GGUF model not installed; set TACITA_TEST_COHERE_GGUF")
	return ""
}

func readPCM16WAV(t *testing.T, path string) []float32 {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Skipf("missing WAV fixture %s: %v", path, err)
	}
	// Find "data" chunk in standard RIFF/WAVE header.
	idx := -1
	for i := 12; i+8 <= len(data); {
		id := string(data[i : i+4])
		sz := int(uint32(data[i+4]) | uint32(data[i+5])<<8 | uint32(data[i+6])<<16 | uint32(data[i+7])<<24)
		if id == "data" {
			idx = i + 8
			if idx+sz <= len(data) {
				data = data[idx : idx+sz]
			} else {
				data = data[idx:]
			}
			break
		}
		if sz < 0 {
			break
		}
		i += 8 + sz
		if sz%2 == 1 {
			i++
		}
	}
	if idx < 0 || len(data) < 2 {
		t.Fatalf("invalid WAV fixture %s", path)
	}
	out := make([]float32, len(data)/2)
	for i := range out {
		s := int16(uint16(data[2*i]) | uint16(data[2*i+1])<<8)
		out[i] = float32(s) / 32768.0
	}
	return out
}

func joinTokens(toks []Token) string {
	var sb strings.Builder
	for _, tok := range toks {
		sb.WriteString(tok.Text)
	}
	return sb.String()
}

func TestVulkanCohereV2DecodeAndStreaming(t *testing.T) {
	modelPath := installedCohereGGUF(t)
	enWAV := "/home/waffle/foundry/dictatr/models/sherpa-onnx-nemo-parakeet-tdt-0.6b-v3-int8/test_wavs/en.wav"
	zhWAV := "/home/waffle/foundry/dictatr/models/sherpa-onnx-streaming-zipformer-bilingual-zh-en-2023-02-20/test_wavs/0.wav"
	enPCM := readPCM16WAV(t, enWAV)
	zhPCM := readPCM16WAV(t, zhWAV)

	for _, backend := range []string{"cpu", "vulkan"} {
		t.Run(backend, func(t *testing.T) {
			v, err := NewVulkan(VulkanConfig{
				Model:      modelPath,
				Backend:    backend,
				Threads:    4,
				Language:   "en",
				CleanStyle: true,
			})
			if err != nil {
				t.Fatal(err)
			}
			defer v.Close()
			if err := v.Warm(); err != nil {
				if backend == "vulkan" {
					t.Skipf("no usable Vulkan device: %v", err)
				}
				t.Fatal(err)
			}
			if !v.isCohere {
				t.Fatalf("expected isCohere=true for %s", modelPath)
			}
			if b := strings.ToLower(v.Backend()); !strings.Contains(b, backend) {
				t.Fatalf("expected backend containing %q, got %q", backend, b)
			}

			// 1. Digital silence must produce 0 tokens even with explicit language="en".
			silToks, err := v.Recognize(make([]float32, 2*sampleRate))
			if err != nil {
				t.Fatalf("silence decode failed: %v", err)
			}
			if len(silToks) != 0 {
				t.Fatalf("digital silence produced hallucination: %q", joinTokens(silToks))
			}

			// 2. Real English single-pass with word timestamps & PhraseBoost.
			enToks, err := v.RecognizeWithVocab(enPCM, []string{"Tacita", "Kubernetes", "<|endoftext|>"})
			if err != nil {
				t.Fatalf("en decode failed: %v", err)
			}
			enText := joinTokens(enToks)
			if len(enToks) < 3 || len(strings.TrimSpace(enText)) < 10 {
				t.Fatalf("unexpected short en decode: toks=%d text=%q", len(enToks), enText)
			}
			hasNonZeroTS := false
			for _, tok := range enToks {
				if tok.Start > 0 {
					hasNonZeroTS = true
					break
				}
			}
			if !hasNonZeroTS {
				t.Fatalf("expected non-zero word timestamps on single-pass cohere_v2, got %+v", enToks)
			}
			t.Logf("[%s] EN (%d words): %q", backend, len(enToks), enText)

			// 3. Long-form > 35 s clip triggers run_buffered_cohere (15 s / 5 s).
			var longPCM []float32
			padSil := make([]float32, sampleRate) // 1 s silence between repeats
			for len(longPCM) < 38*sampleRate {
				longPCM = append(longPCM, enPCM...)
				longPCM = append(longPCM, padSil...)
			}
			longToks, err := v.Recognize(longPCM)
			if err != nil {
				t.Fatalf("cohere buffered stream (>35s) failed: %v", err)
			}
			longText := joinTokens(longToks)
			if len(strings.TrimSpace(longText)) < len(strings.TrimSpace(enText)) {
				t.Fatalf("buffered stream output unexpectedly shorter than single clip: %q vs %q", longText, enText)
			}
			t.Logf("[%s] EN long-form (%.1fs, %d toks): %q", backend, float64(len(longPCM))/sampleRate, len(longToks), longText)

			// 4. Mandarin decode with CJK PhraseBoost & UTF-8 boundary verification.
			vZH, err := NewVulkan(VulkanConfig{
				Model:      modelPath,
				Backend:    backend,
				Threads:    4,
				Language:   "zh",
				CleanStyle: true,
			})
			if err != nil {
				t.Fatal(err)
			}
			defer vZH.Close()
			zhToks, err := vZH.RecognizeWithVocab(zhPCM, []string{"投票箱", "申根"})
			if err != nil {
				t.Fatalf("zh decode failed: %v", err)
			}
			zhText := joinTokens(zhToks)
			hasHan := false
			for _, r := range zhText {
				if r >= 0x4E00 && r <= 0x9FFF {
					hasHan = true
					break
				}
			}
			if !hasHan {
				t.Fatalf("expected Han characters in zh decode, got %q", zhText)
			}
			t.Logf("[%s] ZH (%d toks): %q", backend, len(zhToks), zhText)
		})
	}
}
