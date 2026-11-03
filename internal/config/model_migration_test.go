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

	const custom = "/opt/dictatr/custom-asr"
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
