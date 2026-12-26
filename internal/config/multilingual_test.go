package config

import (
	"strings"
	"testing"
)

func TestWO04MultilingualModelAndLanguageConfig(t *testing.T) {
	def := Default()
	if def.IsMultilingualModel() {
		t.Fatalf("default config should use English model")
	}
	if def.EffectiveLanguage() != "en" {
		t.Fatalf("default EffectiveLanguage = %q, want en", def.EffectiveLanguage())
	}

	ultraCfg, err := Parse("[asr]\nmodel = \"ultra\"\nlanguage = \"auto\"\n")
	if err != nil {
		t.Fatalf("parse ultra auto failed: %v", err)
	}
	if !ultraCfg.IsMultilingualModel() {
		t.Fatalf("ultraCfg.IsMultilingualModel() = false")
	}
	if !strings.Contains(ultraCfg.EffectiveFinalGGUF(), "parakeet-ultra-UD-MXFP4-Q6-GPTQ-d10.gguf") {
		t.Fatalf("unexpected ultra GGUF path: %q", ultraCfg.EffectiveFinalGGUF())
	}
	if ultraCfg.EffectiveLanguage() != "auto" {
		t.Fatalf("EffectiveLanguage = %q, want auto", ultraCfg.EffectiveLanguage())
	}

	pinnedDE, err := Parse("[asr]\nmodel = \"ultra\"\nlanguage = \"de\"\n")
	if err != nil {
		t.Fatalf("parse ultra de failed: %v", err)
	}
	if pinnedDE.EffectiveLanguage() != "de" {
		t.Fatalf("EffectiveLanguage = %q, want de", pinnedDE.EffectiveLanguage())
	}

	if _, err := Parse("[asr]\nmodel = \"bogus\"\n"); err == nil {
		t.Errorf("expected invalid asr.model to fail validation")
	}
	if _, err := Parse("[asr]\nmodel = \"ultra\"\nlanguage = \"zz\"\n"); err == nil {
		t.Errorf("expected invalid asr.language to fail validation")
	}

	// Language-first automatic model routing
	autoDE, err := Parse("[asr]\nlanguage = \"de\"\n")
	if err != nil {
		t.Fatalf("parse language=de failed: %v", err)
	}
	if !autoDE.IsMultilingualModel() || autoDE.EffectiveLanguage() != "de" {
		t.Fatalf("language=de should auto-route to ultra/de, got model=%q lang=%q", autoDE.ASR.Model, autoDE.EffectiveLanguage())
	}

	autoMulti, err := Parse("[asr]\nlanguage = \"auto\"\n")
	if err != nil {
		t.Fatalf("parse language=auto failed: %v", err)
	}
	if !autoMulti.IsMultilingualModel() || autoMulti.EffectiveLanguage() != "auto" {
		t.Fatalf("language=auto should auto-route to ultra/auto, got model=%q lang=%q", autoMulti.ASR.Model, autoMulti.EffectiveLanguage())
	}

	autoEN, err := Parse("[asr]\nlanguage = \"en\"\n")
	if err != nil {
		t.Fatalf("parse language=en failed: %v", err)
	}
	if autoEN.IsMultilingualModel() || autoEN.EffectiveLanguage() != "en" {
		t.Fatalf("language=en should auto-route to en/en, got model=%q lang=%q", autoEN.ASR.Model, autoEN.EffectiveLanguage())
	}
	if RecommendedModelForLanguage("en-GB") != ModelEN {
		t.Fatalf("en-GB should recommend ModelEN")
	}
	if RecommendedModelForLanguage("uk") != ModelUltra {
		t.Fatalf("uk should recommend ModelUltra")
	}
	for _, lang := range []string{"zh", "ja", "ko", "vi", "ar", "el", "zh-CN", "ja-JP"} {
		if got := RecommendedModelForLanguage(lang); got != ModelCohere {
			t.Fatalf("%s should recommend ModelCohere, got %q", lang, got)
		}
	}
	autoJA, err := Parse("[asr]\nlanguage = \"ja\"\n")
	if err != nil {
		t.Fatalf("parse language=ja failed: %v", err)
	}
	if !autoJA.IsCohereModel() || !autoJA.IsMultilingualModel() || autoJA.EffectiveLanguage() != "ja" {
		t.Fatalf("language=ja should auto-route to cohere/ja, got model=%q lang=%q", autoJA.ASR.Model, autoJA.EffectiveLanguage())
	}
	if !strings.Contains(autoJA.EffectiveFinalGGUF(), "cohere-transcribe-2.0-nano-UD-MXFP4-Q6-GPTQ.gguf") {
		t.Fatalf("unexpected cohere GGUF path: %q", autoJA.EffectiveFinalGGUF())
	}
}
