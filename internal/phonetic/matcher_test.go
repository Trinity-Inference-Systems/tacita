package phonetic

import (
	"fmt"
	"strings"
	"testing"
)

func apply(t *testing.T, entries []Entry, text string) (string, []Fix) {
	t.Helper()
	return New(entries, DefaultOptions()).Apply(text)
}

func TestMatcherFixesSoundAlikes(t *testing.T) {
	schengen := []Entry{{Written: "Schengen"}}
	hinted := []Entry{{Written: "Schengen", SoundsLike: []string{"Shigen", "Schingen"}}}
	probe := "Similarly, by having a Shigen visa, you do not need to apply for visas to each of the Schingen member countries separately."
	cases := []struct {
		entries  []Entry
		in, want string
	}{
		// The probe: greedy Parakeet wrote Schengen as Shigen, Schingen and
		// (in the stream) Shingen. Only Shingen is close enough by sound
		// alone; hints fix the other two.
		{schengen, probe, probe},
		{hinted, probe,
			"Similarly, by having a Schengen visa, you do not need to apply for visas to each of the Schengen member countries separately."},
		{schengen, "Get a Shingen visa.", "Get a Schengen visa."},
		// Possessives and sentence-initial capitals survive.
		{schengen, "the Shingen's rules", "the Schengen's rules"},
		{[]Entry{{Written: "dictatr"}}, "I use dictater daily. Dictater works.", "I use dictatr daily. Dictatr works."},
		// A hint makes a common-word mishearing fixable.
		{[]Entry{{Written: "Orthanc", SoundsLike: []string{"or thank"}}}, "We rode to or thank at dawn.", "We rode to Orthanc at dawn."},
		{[]Entry{{Written: "Orthanc", SoundsLike: []string{"[AO1 R TH AE2 NG K]"}}}, "We rode to Orthank at dawn.", "We rode to Orthanc at dawn."},
		// A hint whose pronunciation the spelling already has (G2P reads
		// "Dictatr" as "dictator") still lets the dictionary word be replaced.
		{[]Entry{{Written: "Dictatr", SoundsLike: []string{"dictator"}}}, "Dictator slaps. I use the dictator app.", "Dictatr slaps. I use the Dictatr app."},
		// Surrounding punctuation is kept.
		{schengen, "(Shingen)", "(Schengen)"},
		{schengen, "Shingen, then home.", "Schengen, then home."},
	}
	for _, c := range cases {
		got, fixes := apply(t, c.entries, c.in)
		if got != c.want {
			t.Errorf("Apply(%q)\n got %q\nwant %q (fixes %+v)", c.in, got, c.want, fixes)
		}
	}
}

func TestMatcherRefusals(t *testing.T) {
	entries := []Entry{{Written: "Schengen"}, {Written: "Orthanc"}, {Written: "Kubernetes"}, {Written: "Redis"},
		{Written: "Grafana"}, {Written: "Rust"}}
	cases := []string{
		// Common words are left alone without a hint.
		"I will email or thank them later.",
		"The readers liked the governments plan.",
		"Visit Shenzhen in the spring.",
		"They rest and trust the process.",
		// Already correct, in any case.
		"Schengen schengen SCHENGEN Kubernetes.",
		// Never across punctuation.
		"Shi. Gen.",
		// Numbers are not words to match.
		"Version 2 of 3.",
	}
	for _, in := range cases {
		if got, fixes := apply(t, entries, in); got != in || fixes != nil {
			t.Errorf("Apply(%q) = %q, fixes %+v; want unchanged", in, got, fixes)
		}
	}
	if got, _ := New(nil, DefaultOptions()).Apply("Shigen visa"); got != "Shigen visa" {
		t.Errorf("an empty matcher changed the text: %q", got)
	}
	var nilMatcher *Matcher
	if got, _ := nilMatcher.Apply("Shigen visa"); got != "Shigen visa" {
		t.Errorf("a nil matcher changed the text: %q", got)
	}
}

func TestTranscriptPronunciations(t *testing.T) {
	cases := map[string]string{
		"remotes": "R IH M OW T S", // inflection of a CMUdict word
		"zoomed":  "Z UW M D",
		"boxes":   "B AA K S AH Z",
		"analyse": "AE N AH L AY Z", // British spelling
		"TMZ":     "T IY EH M Z IY", // spelled letters
	}
	for word, want := range cases {
		p, dict := transcriptPhones(word)
		if !dict || len(p) == 0 || String(p[0]) != want {
			t.Errorf("transcriptPhones(%q) = %v %v, want %q from the dictionary", word, p, dict, want)
		}
	}
	if p, dict := transcriptPhones("um'cause"); p != nil || dict {
		t.Errorf("a glued fragment must not be pronounced: %v", p)
	}
	if p, dict := transcriptPhones("Shigen"); p == nil || dict {
		t.Errorf("a word outside CMUdict must get a G2P pronunciation: %v %v", p, dict)
	}
}

func TestMatcherFixOffsets(t *testing.T) {
	in := "a Shingen visa"
	got, fixes := apply(t, []Entry{{Written: "Schengen"}}, in)
	if got != "a Schengen visa" || len(fixes) != 1 {
		t.Fatalf("got %q, %+v", got, fixes)
	}
	f := fixes[0]
	if in[f.Start:f.End] != "Shingen" || f.From != "Shingen" || f.To != "Schengen" || f.Distance <= 0 {
		t.Errorf("fix = %+v", f)
	}
}

func TestMatcherIsDeterministic(t *testing.T) {
	entries := benchEntries(200)
	text := benchText()
	m := New(entries, DefaultOptions())
	want, _ := m.Apply(text)
	for range 5 {
		if got, _ := New(entries, DefaultOptions()).Apply(text); got != want {
			t.Fatal("two matchers built from the same entries disagree")
		}
	}
}

func benchEntries(n int) []Entry {
	base := strings.Fields(`Schengen Orthanc kundalini Kubernetes Grafana Prometheus PostgreSQL Redis nginx
		Terraform Ansible Jenkins GitHub GitLab Parakeet sherpa dictatr Hyprland Wayland PipeWire Vulkan
		Radeon Ryzen ONNX Zipformer Mistral Llama Qwen Whisper Anthropic Claude Gemini Ollama Tailscale
		Syncthing Obsidian Logseq Neovim tmux Zellij Alacritty WezTerm Ghostty Kitty Fedora Debian Ubuntu`)
	entries := make([]Entry, 0, n)
	for i := range n {
		w := base[i%len(base)]
		if i >= len(base) {
			w = fmt.Sprintf("%s%c", w, 'a'+rune(i/len(base)))
		}
		entries = append(entries, Entry{Written: w})
	}
	return entries
}

func benchText() string {
	sentence := "Similarly, by having a Shigen visa you do not need to apply for visas to each of the member " +
		"countries separately, hence saving time, money and paperwork while the cooper netties cluster runs. "
	var b strings.Builder
	for b.Len() < 1800 {
		b.WriteString(sentence)
	}
	return b.String()
}

func BenchmarkApply(b *testing.B) {
	m := New(benchEntries(500), DefaultOptions())
	text := benchText()
	if n := len(strings.Fields(text)); n < 300 {
		b.Fatalf("bench text has %d words", n)
	}
	m.Apply(text)
	b.ResetTimer()
	for range b.N {
		m.Apply(text)
	}
}

// BenchmarkApplyColdG2P empties the G2P cache before every call, so each
// word outside CMUdict is predicted again: the first dictation that uses them.
func BenchmarkApplyColdG2P(b *testing.B) {
	m := New(benchEntries(500), DefaultOptions())
	text := benchText() + " Kandilwal met Tugdulkar and Sepulvida near Nairagongo with Leolofi."
	b.ResetTimer()
	for range b.N {
		g2pCacheMu.Lock()
		clear(g2pCache)
		g2pCacheMu.Unlock()
		m.Apply(text)
	}
}

// BenchmarkNew builds a matcher for 500 known words, most outside CMUdict;
// the daemon does this once per change of the word files.
func BenchmarkNew(b *testing.B) {
	entries := benchEntries(500)
	New(entries, DefaultOptions())
	b.ResetTimer()
	for range b.N {
		New(entries, DefaultOptions())
	}
}
