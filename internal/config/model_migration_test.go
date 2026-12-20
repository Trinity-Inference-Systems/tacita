package config

import "testing"

func TestBuiltInFinalModelsMigrateWithoutChangingCustomPaths(t *testing.T) {
	for _, old := range []string{legacyFinalENModel, previousFinalENModel} {
		cfg, err := Parse("[asr]\nfinal_en = \"" + old + "\"\n")
		if err != nil {
			t.Fatal(err)
		}
		if cfg.ASR.FinalEN != defaultFinalENModel {
			t.Fatalf("%s migrated to %q; want %q", old, cfg.ASR.FinalEN, defaultFinalENModel)
		}
		// Until the new default is installed the daemon may use the previous one.
		if got := cfg.FinalENFallback(); got != previousFinalENModel {
			t.Fatalf("fallback %q; want %q", got, previousFinalENModel)
		}
	}

	const custom = "/opt/tacita/custom-asr"
	cfg, err := Parse("[asr]\nfinal_en = \"" + custom + "\"\n")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ASR.FinalEN != custom {
		t.Fatalf("custom final model changed to %q", cfg.ASR.FinalEN)
	}
	if got := cfg.FinalENFallback(); got != "" {
		t.Fatalf("custom final model got fallback %q", got)
	}
}

func TestPreviousFinalGGUFMigratesWithoutChangingCustomPaths(t *testing.T) {
	cfg, err := Parse("[asr]\nfinal_gguf = \"" + previousFinalGGUF + "\"\n")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ASR.FinalGGUF != defaultFinalGGUF {
		t.Fatalf("%s migrated to %q; want %q", previousFinalGGUF, cfg.ASR.FinalGGUF, defaultFinalGGUF)
	}

	const custom = "/opt/tacita/custom.gguf"
	cfg, err = Parse("[asr]\nfinal_gguf = \"" + custom + "\"\n")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ASR.FinalGGUF != custom {
		t.Fatalf("custom final_gguf changed to %q", cfg.ASR.FinalGGUF)
	}
}
