//go:build !windows

package paths

import (
	"os"
	"path/filepath"
	"testing"
)

func writeFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func scratchHome(t *testing.T) string {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, ".local", "share"))
	t.Setenv("TACITA_CONFIG", "")
	return home
}

func TestMigrateLegacyMovesDictatrFiles(t *testing.T) {
	scratchHome(t)
	oldConfig := filepath.Join(filepath.Dir(ConfigDir()), "dictatr")
	oldData := filepath.Join(filepath.Dir(DataDir()), "dictatr")
	writeFile(t, filepath.Join(oldConfig, "config.toml"), "old config")
	writeFile(t, filepath.Join(oldData, "models", "asr.onnx"), "weights")

	if err := MigrateLegacy(); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(ConfigFile()); err != nil || string(b) != "old config" {
		t.Fatalf("config not moved: %q, %v", b, err)
	}
	if b, err := os.ReadFile(filepath.Join(ModelsDir(), "asr.onnx")); err != nil || string(b) != "weights" {
		t.Fatalf("models not moved: %q, %v", b, err)
	}
	for _, dir := range []string{oldConfig, oldData} {
		if _, err := os.Lstat(dir); !os.IsNotExist(err) {
			t.Fatalf("%s still exists: %v", dir, err)
		}
	}
}

func TestMigrateLegacyKeepsExistingTacitaFiles(t *testing.T) {
	scratchHome(t)
	oldConfig := filepath.Join(filepath.Dir(ConfigDir()), "dictatr")
	writeFile(t, filepath.Join(oldConfig, "config.toml"), "old config")
	writeFile(t, ConfigFile(), "new config")

	if err := MigrateLegacy(); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(ConfigFile()); string(b) != "new config" {
		t.Fatalf("existing config overwritten: %q", b)
	}
	if _, err := os.Stat(filepath.Join(oldConfig, "config.toml")); err != nil {
		t.Fatalf("legacy config should be left in place: %v", err)
	}
}
