package config

import (
	"fmt"
	"strings"
	"testing"

	"gitlab.com/integral-inference/tacita/internal/text"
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

func TestExhaustive30LanguageAutoRoutingAndBCP47(t *testing.T) {
	cohereSet := map[string]bool{"zh": true, "ja": true, "ko": true, "vi": true, "ar": true, "el": true}
	langs := text.Multilingual().Languages
	if len(langs) != 30 {
		t.Fatalf("expected 30 languages, got %d", len(langs))
	}
	for _, info := range langs {
		cfg, err := Parse(fmt.Sprintf("[asr]\nlanguage = %q\n", info.Code))
		if err != nil {
			t.Fatalf("Parse(lang=%s) failed: %v", info.Code, err)
		}
		wantModel := ModelUltra
		if info.Code == "en" {
			wantModel = ModelEN
		} else if cohereSet[info.Code] {
			wantModel = ModelCohere
		}
		if cfg.ASR.Model != wantModel {
			t.Errorf("lang=%s: routed model = %q, want %q", info.Code, cfg.ASR.Model, wantModel)
		}
		if cfg.EffectiveLanguage() != info.Code {
			t.Errorf("lang=%s: EffectiveLanguage = %q, want %q", info.Code, cfg.EffectiveLanguage(), info.Code)
		}
		if got := RecommendedModelForLanguage(info.Code); got != wantModel {
			t.Errorf("RecommendedModelForLanguage(%s) = %q, want %q", info.Code, got, wantModel)
		}
	}

	// BCP-47 tags must parse, validate, normalize, and route identically
	for _, tc := range []struct {
		raw       string
		wantModel string
		wantLang  string
	}{
		{"en-US", ModelEN, "en"},
		{"en-GB", ModelEN, "en"},
		{"de-DE", ModelUltra, "de"},
		{"pt_BR", ModelUltra, "pt"},
		{"zh-Hans", ModelCohere, "zh"},
		{"zh-Hans-CN", ModelCohere, "zh"},
		{"ja-JP", ModelCohere, "ja"},
		{"ko_KR", ModelCohere, "ko"},
		{"ar-SA", ModelCohere, "ar"},
		{"vi-VN", ModelCohere, "vi"},
		{"el-GR", ModelCohere, "el"},
		{"auto", ModelUltra, "auto"},
	} {
		cfg, err := Parse(fmt.Sprintf("[asr]\nlanguage = %q\n", tc.raw))
		if err != nil {
			t.Fatalf("Parse(lang=%s) failed: %v", tc.raw, err)
		}
		if cfg.ASR.Model != tc.wantModel || cfg.EffectiveLanguage() != tc.wantLang {
			t.Errorf("lang=%s: got model=%q eff=%q, want %q/%q",
				tc.raw, cfg.ASR.Model, cfg.EffectiveLanguage(), tc.wantModel, tc.wantLang)
		}
	}
}
