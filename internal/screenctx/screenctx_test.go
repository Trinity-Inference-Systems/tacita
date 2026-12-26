package screenctx

import (
	"testing"

	"gitlab.com/integral-inference/tacita/internal/phonetic"
)

func TestExtractTermsFromEditorAndBrowserTitles(t *testing.T) {
	title := "SpatialTypingEngine.swift — tacita-ios — Visual Studio Code (GGUF WER Benchmark | Vercel)"
	terms := ExtractTerms(title, DefaultMaxTerms)

	got := map[string][]string{}
	for _, term := range terms {
		got[term.Written] = term.SoundsLike
	}

	if hints, ok := got["SpatialTypingEngine"]; !ok {
		t.Fatalf("missing SpatialTypingEngine in %+v", terms)
	} else if len(hints) == 0 || hints[0] != "spatial typing engine" {
		t.Fatalf("expected spoken hint 'spatial typing engine', got %v", hints)
	}

	if _, ok := got["tacita-ios"]; !ok {
		t.Fatalf("missing tacita-ios in %+v", terms)
	}
	if _, ok := got["GGUF"]; !ok {
		t.Fatalf("missing GGUF in %+v", terms)
	}
	if _, ok := got["Vercel"]; !ok {
		t.Fatalf("missing Vercel in %+v", terms)
	}
	for _, skip := range []string{"Visual", "Studio", "Code"} {
		if _, ok := got[skip]; ok {
			t.Fatalf("boilerplate word %q should not be boosted", skip)
		}
	}
}

func TestScreenTermsBoostPhoneticMatcher(t *testing.T) {
	terms := ExtractTerms("SpatialTypingEngine.swift — Vercel deploy", DefaultMaxTerms)
	m := phonetic.New(ToPhoneticEntries(terms), phonetic.DefaultOptions())
	out, fixes := m.Apply("open spatial typing engine and push to versell")
	if out != "open SpatialTypingEngine and push to Vercel" {
		t.Fatalf("got %q (fixes=%+v)", out, fixes)
	}
}

func TestExtractTermsRespectsMaxCap(t *testing.T) {
	raw := "AlphaOne BetaTwo GammaThree DeltaFour EpsilonFive ZetaSix"
	terms := ExtractTerms(raw, 3)
	if len(terms) != 3 {
		t.Fatalf("len = %d, want 3", len(terms))
	}
}

func TestExtractTermsWithDictFiltersCommonEUWords(t *testing.T) {
	common := map[string]bool{
		"einstellungen": true,
		"dokumente":     true,
		"paramètres":    true,
		"настройки":     true,
	}
	title := "Einstellungen — Dokumente — Paramètres — Настройки — TacitaUltra — Szczecin"
	terms := ExtractTermsWithDict(title, DefaultMaxTerms, func(w string) bool { return common[w] })
	got := map[string]bool{}
	for _, term := range terms {
		got[term.Written] = true
	}
	for _, skip := range []string{"Einstellungen", "Dokumente", "Paramètres", "Настройки"} {
		if got[skip] {
			t.Errorf("common EU dictionary word %q should be filtered out", skip)
		}
	}
	for _, keep := range []string{"TacitaUltra", "Szczecin"} {
		if !got[keep] {
			t.Errorf("rare term %q should be extracted, got %+v", keep, terms)
		}
	}
}
