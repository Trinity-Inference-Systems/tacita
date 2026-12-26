package daemon

import (
	"strings"
	"testing"

	"gitlab.com/integral-inference/tacita/internal/config"
)

func TestWO04ParakeetUltraDesktopNoZipformerAndLivePreview(t *testing.T) {
	h := newHarness(t, func(c *config.Config) {
		c.ASR.Model = config.ModelUltra
		c.ASR.Language = "auto"
		c.UI.LivePreview = true
		c.Polish.Filler = true
		c.Dictation.FilterBackground = false
	})
	// Simulate noopStreaming (no zh-en Zipformer loaded): Accept and Finalize both return "".
	h.asr = &fakeStreaming{final: ""}
	h.ref.texts = []string{"Ähm, wir treffen uns um acht Uhr in Berlin."}

	previewReady := func() bool {
		h.ov.mu.Lock()
		defer h.ov.mu.Unlock()
		for _, ev := range h.ov.events {
			if strings.HasPrefix(ev, "preview:") && strings.Contains(ev, "Berlin") {
				return true
			}
		}
		return false
	}

	// Wait deterministically for transcript's background Parakeet Ultra decode -> saveDraft -> live preview
	// before stopping the turn (no Zipformer engine involved).
	h.run(silence(2), []step{h.send("push")}, talk(10), silence(4),
		[]step{hook(func() { waitFor(t, "parakeet ultra live preview", previewReady) }), h.send("push")}, silence(2))

	got := h.ins.all()
	if len(got) != 1 {
		t.Fatalf("expected 1 pasted dictation, got %d (%+v)", len(got), got)
	}
	want := "wir treffen uns um acht Uhr in Berlin."
	if got[0].text != want {
		t.Fatalf("pasted = %q, want %q", got[0].text, want)
	}
	// Verify live preview came directly from Parakeet Ultra without Zipformer.
	foundPreview := false
	for _, ev := range h.ov.events {
		if strings.HasPrefix(ev, "preview:") && strings.Contains(ev, "Berlin") {
			foundPreview = true
			break
		}
	}
	if !foundPreview {
		t.Errorf("expected Parakeet Ultra live preview in overlay, got events=%v", h.ov.events)
	}
	// Verify zero zh-en alternate ASR contamination.
	if len(h.d.alternates) != 0 {
		t.Errorf("expected empty alternates for Parakeet Ultra, got %v", h.d.alternates)
	}
}

func TestWO04ParakeetUltraDesktopFlowPreservesDecimalComma(t *testing.T) {
	h := newHarness(t, func(c *config.Config) {
		c.ASR.Model = config.ModelUltra
		c.ASR.Language = "de"
		c.Polish.SchizoPost = true
		c.Dictation.FilterBackground = false
	})
	h.asr = &fakeStreaming{final: ""}
	h.ref.texts = []string{"Es kostet 12,50 € heute."}

	h.run(silence(2), []step{h.send("push")}, talk(10), silence(4), []step{h.send("push")}, silence(2))

	got := h.ins.all()
	if len(got) != 1 {
		t.Fatalf("expected 1 pasted dictation, got %d (%+v)", len(got), got)
	}
	want := "es kostet 12,50 euro heute"
	if got[0].text != want {
		t.Fatalf("Flow pasted = %q, want %q", got[0].text, want)
	}
}

func TestWO04CohereDesktopNoZipformerAndChineseCleanup(t *testing.T) {
	h := newHarness(t, func(c *config.Config) {
		c.ASR.Model = config.ModelCohere
		c.ASR.Language = "zh"
		c.UI.LivePreview = true
		c.Polish.Filler = true
		c.Dictation.FilterBackground = false
	})
	h.asr = &fakeStreaming{final: ""}
	h.ref.texts = []string{"呃呃，今天天气真好。"}

	h.run(silence(2), []step{h.send("push")}, talk(10), silence(4), []step{h.send("push")}, silence(2))

	got := h.ins.all()
	if len(got) != 1 {
		t.Fatalf("expected 1 pasted dictation, got %d (%+v)", len(got), got)
	}
	want := "今天天气真好。"
	if got[0].text != want {
		t.Fatalf("Cohere zh pasted = %q, want %q", got[0].text, want)
	}
	if len(h.d.alternates) != 0 {
		t.Errorf("expected empty alternates for Cohere model, got %v", h.d.alternates)
	}
}
