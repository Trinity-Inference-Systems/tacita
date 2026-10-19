package config

import "testing"

func TestLegacyFinalModelMigratesWithoutChangingCustomPaths(t *testing.T) {
	cfg, err := Parse("[asr]\nfinal_en = \"" + legacyFinalENModel + "\"\n")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ASR.FinalEN != defaultFinalENModel {
		t.Fatalf("legacy final model migrated to %q; want %q", cfg.ASR.FinalEN, defaultFinalENModel)
	}

	const custom = "/opt/dictatr/custom-asr"
	cfg, err = Parse("[asr]\nfinal_en = \"" + custom + "\"\n")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ASR.FinalEN != custom {
		t.Fatalf("custom final model changed to %q", cfg.ASR.FinalEN)
	}
}
