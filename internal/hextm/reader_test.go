package hextm

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
)

var all28HXTMAnchors = map[string][]string{
	"ar": {"العربية", "اليوم", "شكرا", "المشروع", "مدرسة"},
	"bg": {"българия", "среща", "вчера", "проект"},
	"cs": {"město", "česká", "příští", "včera"},
	"da": {"også", "vigtige", "detaljer", "sammen"},
	"de": {"straße", "für", "projekt", "münchen"},
	"el": {"ελλάδα", "σήμερα", "είναι", "ευχαριστώ", "λόγος"},
	"en": {"the", "project", "don't", "london"},
	"es": {"español", "informe", "año", "mañana"},
	"et": {"täna", "kõik", "eesti", "projekti"},
	"fi": {"tänään", "yhdessä", "suomen", "tärkeä"},
	"fr": {"français", "c'est", "projet", "demain"},
	"hr": {"hrvatska", "ćemo", "zagreba", "muzej"},
	"hu": {"magyar", "új", "budapest", "év"},
	"it": {"città", "perché", "mattina", "progetto"},
	"ko": {"한국", "오늘", "감사합니다", "서울", "시간"},
	"lt": {"šiandien", "lietuvos", "projekto", "visus"},
	"lv": {"šodien", "latvijas", "rīta", "projektu"},
	"mt": {"malta", "għal", "ġdid", "proġett"},
	"nl": {"nederlandse", "vandaag", "nieuwe", "voor"},
	"pl": {"się", "żeby", "warszawie", "łódź"},
	"pt": {"português", "não", "conferência", "novo"},
	"ro": {"românia", "pentru", "și", "țară"},
	"ru": {"россии", "сегодня", "проект", "утром"},
	"sk": {"slovensko", "včera", "starom", "meste"},
	"sl": {"slovenija", "ljubljane", "jutri", "človek"},
	"sv": {"sverige", "också", "tillsammans", "viktiga"},
	"uk": {"україни", "сьогодні", "новий", "деталі"},
	"vi": {"việt", "tiếng", "không", "ngày", "người"},
}

const defaultLangpacksDir = "/home/waffle/foundry/tacita-lab/data/parakeet-ultra/langpacks"

func TestOpenAll28HXTMLangpacksAndRaceSafety(t *testing.T) {
	if _, err := os.Stat(filepath.Join(defaultLangpacksDir, "manifest.json")); err != nil {
		t.Skipf("langpacks not built at %s: %v", defaultLangpacksDir, err)
	}

	readers := make(map[string]*Reader, len(all28HXTMAnchors))
	for lang, anchors := range all28HXTMAnchors {
		r, err := OpenDir(defaultLangpacksDir, lang)
		if err != nil {
			t.Fatalf("[%s] OpenDir failed: %v", lang, err)
		}
		if err := r.Validate(); err != nil {
			t.Fatalf("[%s] Validate failed: %v", lang, err)
		}
		if r.WordCount() < 20_000 {
			t.Fatalf("[%s] WordCount too small: %d", lang, r.WordCount())
		}
		if r.BigramCount() < 10_000 {
			t.Fatalf("[%s] BigramCount too small: %d", lang, r.BigramCount())
		}
		if r.ByteCount() > 5_500_000 {
			t.Fatalf("[%s] ByteCount exceeds 5.5 MB: %d", lang, r.ByteCount())
		}
		for _, w := range anchors {
			idx, ok := r.IndexOf(w)
			if !ok {
				t.Errorf("[%s] missing anchor %q in HXTM trie", lang, w)
				continue
			}
			if got := r.Word(idx); got != w {
				t.Errorf("[%s] Word(%d) = %q, want %q", lang, idx, got, w)
			}
			if !r.Contains(w) {
				t.Errorf("[%s] Contains(%q) = false", lang, w)
			}
		}
		readers[lang] = r
	}

	// Red-team canonicalization guards: Polish "i" must stay lowercase; EN "i" becomes "I".
	if got := readers["pl"].Canonical("i"); got != "i" {
		t.Errorf("pl.Canonical(\"i\") = %q, want \"i\"", got)
	}
	if got := readers["en"].Canonical("i"); got != "I" {
		t.Errorf("en.Canonical(\"i\") = %q, want \"I\"", got)
	}
	if pct, ok := readers["de"].CapitalizationPct("haus"); !ok || pct < 90 {
		t.Errorf("de.CapitalizationPct(\"haus\") = (%d, %v), want >=90", pct, ok)
	}
	if got := readers["de"].Canonical("haus"); got != "Haus" {
		t.Errorf("de.Canonical(\"haus\") = %q, want \"Haus\"", got)
	}
	if got := readers["de"].Canonical("und"); got != "und" {
		t.Errorf("de.Canonical(\"und\") = %q, want \"und\"", got)
	}

	// Concurrent -race stress across all 28 packs (including NFD-Jamo Korean).
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for lang, anchors := range all28HXTMAnchors {
				r := readers[lang]
				for _, w := range anchors {
					if !r.Contains(w) {
						t.Errorf("[%s] concurrent Contains(%q) failed", lang, w)
					}
					_ = r.NextWords(w, 3)
				}
			}
		}()
	}
	wg.Wait()

	// Verify Korean NFD-Jamo flag and bigram NextWords return recomposed NFC Hangul.
	if !readers["ko"].usesHangulJamo {
		t.Errorf("expected ko reader to auto-detect usesHangulJamo=true")
	}
	if nxt := readers["ko"].NextWords("오늘", 3); len(nxt) == 0 {
		t.Errorf("ko.NextWords(\"오늘\") returned empty")
	}

	// Verify idempotent Close().
	for lang, r := range readers {
		if err := r.Close(); err != nil {
			t.Errorf("[%s] first Close failed: %v", lang, err)
		}
		if err := r.Close(); err != nil {
			t.Errorf("[%s] second Close failed: %v", lang, err)
		}
		if r.Contains("test") {
			t.Errorf("[%s] closed reader still reported Contains=true", lang)
		}
	}
}

func TestOpenFileRejectsCorruptInputs(t *testing.T) {
	tmp := t.TempDir()
	cases := []struct {
		name string
		data []byte
	}{
		{"empty", nil},
		{"truncated", []byte("HXTM\x03\x00\x00\x00")},
		{"bad_magic", make([]byte, 64)},
		{"bad_version", append([]byte("HXTM\x02\x00\x00\x00"), make([]byte, 56)...)},
	}
	for _, tc := range cases {
		p := filepath.Join(tmp, tc.name+".hextm")
		if err := os.WriteFile(p, tc.data, 0o600); err != nil {
			t.Fatal(err)
		}
		if r, err := OpenFile(p, "en"); err == nil {
			_ = r.Close()
			t.Errorf("%s: expected error opening corrupt hextm", tc.name)
		}
	}
}

func TestSortedLineIndexCJKPacks(t *testing.T) {
	zhPinyinPath := filepath.Join(defaultLangpacksDir, "zh", "zh.pinyin")
	jaKanaPath := filepath.Join(defaultLangpacksDir, "ja", "ja.kana")
	if _, err := os.Stat(zhPinyinPath); err != nil {
		t.Skipf("CJK packs not built yet: %v", err)
	}
	zhIdx, err := OpenSortedLineIndex(zhPinyinPath)
	if err != nil {
		t.Fatalf("OpenSortedLineIndex(zh.pinyin): %v", err)
	}
	defer zhIdx.Close()
	if val, ok := zhIdx.LookupValue("beijing"); !ok || val == "" {
		t.Fatalf("zh.pinyin LookupValue(\"beijing\") = (%q, %v)", val, ok)
	}
	if pref := zhIdx.PrefixEntries("beij", 5); len(pref) == 0 {
		t.Fatalf("zh.pinyin PrefixEntries(\"beij\") empty")
	}

	jaIdx, err := OpenSortedLineIndex(jaKanaPath)
	if err != nil {
		t.Fatalf("OpenSortedLineIndex(ja.kana): %v", err)
	}
	defer jaIdx.Close()
	if val, ok := jaIdx.LookupValue("とうきょう"); !ok || val == "" {
		t.Fatalf("ja.kana LookupValue(\"とうきょう\") = (%q, %v)", val, ok)
	}
	if pref := jaIdx.PrefixEntries("とうき", 5); len(pref) == 0 {
		t.Fatalf("ja.kana PrefixEntries(\"とうき\") empty")
	}
}
