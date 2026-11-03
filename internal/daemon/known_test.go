package daemon

import (
	"os"
	"testing"

	"gitlab.com/integral-inference/dictatr/internal/config"
	"gitlab.com/integral-inference/dictatr/internal/paths"
)

func TestDictationCorrectsKnownWordsBySound(t *testing.T) {
	for _, c := range []struct {
		name     string
		words    string
		phonetic bool
		want     string
	}{
		{"known word", `{"Schengen": ""}`, true, "Get a Schengen visa."},
		{"phonetic off", `{"Schengen": ""}`, false, "Get a Shingen visa."},
		{"no known words", "", true, "Get a Shingen visa."},
	} {
		t.Run(c.name, func(t *testing.T) {
			h := newHarness(t, func(cfg *config.Config) { cfg.Polish.Phonetic = c.phonetic })
			if c.words != "" {
				if err := os.MkdirAll(paths.ConfigDir(), 0o700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(h.cfg.WordsPath(), []byte(c.words), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			h.ref.texts = []string{"Get a Shingen visa."}
			h.run(silence(3), []step{h.send("push")}, talk(8), silence(4), []step{h.send("push")}, silence(2))
			if got := h.ins.all(); len(got) != 1 || got[0].text != c.want {
				t.Fatalf("pastes %+v, want %q", got, c.want)
			}
		})
	}
}
