package phonetic

import "testing"

func TestLookupCMUdict(t *testing.T) {
	cases := map[string]string{
		"thank":    "TH AE NG K",
		"Thank":    "TH AE NG K",
		"SHENZHEN": "SH EH N ZH EH N",
		"github":   "G IH T HH AH B",
	}
	for word, want := range cases {
		got := Lookup(word)
		if len(got) == 0 || String(got[0]) != want {
			t.Errorf("Lookup(%q) = %v, want first %q", word, got, want)
		}
	}
	or := Lookup("or")
	if len(or) != 2 || String(or[0]) != "AO R" || String(or[1]) != "ER" {
		t.Errorf("Lookup(or) variants = %d, want AO R and ER", len(or))
	}
	if Lookup("schengen") != nil || Lookup("") != nil {
		t.Error("words outside CMUdict must return nil")
	}
}

func TestG2PPredictsWordsOutsideCMUdict(t *testing.T) {
	g := EmbeddedG2P()
	// Hand-written references; the prediction must be close enough for matching.
	cases := map[string]string{
		"schengen":   "SH EH NG G AH N",
		"orthanc":    "AO R TH AE NG K",
		"kundalini":  "K UW N D AH L IY N IY",
		"kubernetes": "K UW B ER N EH T IY Z",
	}
	for word, want := range cases {
		got := g.Pronounce(word)
		ref := mustPhones(want)
		row := make([]float32, 2*(len(ref)+1))
		if d := distance(got, ref, 99, row); d > 1 {
			t.Errorf("Pronounce(%q) = %q, %.1f from %q", word, String(got), d, want)
		}
	}
	if g.Pronounce("123") != nil {
		t.Error("a word without letters has no pronunciation")
	}
}

func TestParseARPAbet(t *testing.T) {
	p, err := ParseARPAbet("[AO1 R TH AE2 NG K]")
	if err != nil || String(p) != "AO R TH AE NG K" {
		t.Fatalf("ParseARPAbet = %q, %v", String(p), err)
	}
	if _, err := ParseARPAbet("[AO1 XX]"); err == nil {
		t.Error("unknown symbols must be rejected")
	}
	if _, err := ParseARPAbet("[]"); err == nil {
		t.Error("an empty pronunciation must be rejected")
	}
}

func BenchmarkG2P(b *testing.B) {
	g := EmbeddedG2P()
	words := []string{"schengen", "orthanc", "kundalini", "kubernetes", "shigen", "grafana", "dictatr", "nginx"}
	b.ResetTimer()
	for i := range b.N {
		g.Pronounce(words[i%len(words)])
	}
}
