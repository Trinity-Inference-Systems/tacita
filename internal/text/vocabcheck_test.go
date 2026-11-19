package text

import (
	"reflect"
	"strings"
	"testing"
)

func TestCustomWordReplacementsAreFinal(t *testing.T) {
	words := map[string]string{"vs code": "VS Code", "code": "Kode", "jason": "JSON"}
	got := ApplyCustomWords("open vs code, read the code and jason", words)
	if want := "open VS Code, read the Kode and JSON"; got != want {
		t.Errorf("got %q; want %q", got, want)
	}
	// A deletion leaves neighbors to the boundary check of what remains.
	got = ApplyCustomWords("well like basically yes", map[string]string{"basically": "", "like": "as"})
	if want := "well as  yes"; got != want {
		t.Errorf("got %q; want %q", got, want)
	}
	// Phrases match through the recognizer's commas and apostrophes.
	words = map[string]string{"oh ill go": "o algo", "dont stop": "keep going"}
	got = ApplyCustomWords("Oh, I'll go. Don’t stop; dont stop", words)
	if want := "o algo. keep going; keep going"; got != want {
		t.Errorf("got %q; want %q", got, want)
	}
}

func TestCheckVocabularyNamesDeadEntries(t *testing.T) {
	got := CheckVocabulary(map[string]string{
		"kubernetees": "Kubernetes",
		"Jason":       "JSON",
		"jason":       "Jason",
		"oh i'll go":  "x",
		"Oh, ill go":  "y",
		"  ":          "x",
		"--":          "x",
		" postgres":   "Postgres",
	})
	want := []string{
		`"oh i'll go" matches the same words as "Oh, ill go" (case, apostrophes and commas are ignored), so only "Oh, ill go" is used`,
		`" postgres" starts or ends with a space, so it only matches next to punctuation`,
		`"jason" matches the same words as "Jason" (case, apostrophes and commas are ignored), so only "Jason" is used`,
		"an entry with nothing to listen for is never applied",
		`"--" has no letters or digits, so it never matches`,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q\nwant %q", got, want)
	}
	if got := CheckVocabulary(map[string]string{"kubernetees": "Kubernetes", "hex tee": "HexT"}); got != nil {
		t.Errorf("valid vocabulary flagged: %q", got)
	}
}

func TestPolishKeepsPreferredSpellingsAndLines(t *testing.T) {
	terms := []string{"Kubernetes", "Dictatr"}
	cleaned := "Deploy Dictatr on Kubernetes today"
	cases := []struct {
		polished, want string
		ok             bool
	}{
		{"Deploy Dictatr on Kubernetes today.", "Deploy Dictatr on Kubernetes today.", true},
		// Case drift is restored in place.
		{"Deploy dictatr on kubernetes today.", "Deploy Dictatr on Kubernetes today.", true},
		// A "corrected" term rejects the polish.
		{"Deploy the dictator on Kubernetes today.", cleaned, false},
	}
	for _, c := range cases {
		got, ok := PolishKeeps(cleaned, c.polished, terms)
		if got != c.want || ok != c.ok {
			t.Errorf("PolishKeeps(%q) = %q, %v; want %q, %v", c.polished, got, ok, c.want, c.ok)
		}
	}
	lines := "First point.\nSecond point."
	if _, ok := PolishKeeps(lines, "First point. Second point.", nil); ok {
		t.Error("polish that joined spoken lines was accepted")
	}
	if got, ok := PolishKeeps("one two", "One, two.\nThree.", nil); !ok || got != "One, two.\nThree." {
		t.Errorf("text without spoken lines: %q, %v", got, ok)
	}
}

func TestPolishPromptListsSpellingOnlyEntriesAlone(t *testing.T) {
	_, user := PolishPrompt("ship it", "", map[string]string{"Orthanc": "Orthanc", "kubernetees": "Kubernetes"})
	want := "<PREFERRED_VOCABULARY>\nkubernetees -> Kubernetes\nOrthanc\n</PREFERRED_VOCABULARY>"
	if !strings.Contains(user, want) {
		t.Errorf("prompt %q lacks %q", user, want)
	}
}
