package text

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"gitlab.com/integral-inference/dictatr/internal/phonetic"
)

func TestSplitSoundsLike(t *testing.T) {
	got := SplitSoundsLike(" or thank, [AO1 R TH, AE2 NG K] ; orth ank | ")
	want := []string{"or thank", "[AO1 R TH, AE2 NG K]", "orth ank"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("SplitSoundsLike = %q, want %q", got, want)
	}
	if got := SplitSoundsLike(""); got != nil {
		t.Errorf("empty value gave %q", got)
	}
}

func TestKnownEntriesMergeWordsAndCustomWords(t *testing.T) {
	words := map[string]string{"Orthanc": "or thank", "Schengen": "", "  ": "x"}
	vocab := map[string]string{"hextee": "HexT", "hex tea": "HexT", "orthank": "orthanc", "!!": "?"}
	got := KnownEntries(words, vocab)
	want := []phonetic.Entry{
		{Written: "Orthanc", SoundsLike: []string{"or thank", "orthank"}},
		{Written: "Schengen"},
		{Written: "HexT", SoundsLike: []string{"hex tea", "hextee"}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("KnownEntries =\n %+v\nwant\n %+v", got, want)
	}
	k := NewKnown(words, vocab, phonetic.DefaultOptions())
	if terms := k.Terms(); !reflect.DeepEqual(terms, []string{"Orthanc", "Schengen", "HexT"}) {
		t.Errorf("Terms = %q", terms)
	}
	if NewKnown(nil, nil, phonetic.DefaultOptions()).Matcher() != nil {
		t.Error("no known words must give no matcher")
	}
	var nilKnown *Known
	if nilKnown.Matcher() != nil || nilKnown.Terms() != nil {
		t.Error("a nil Known must be empty")
	}
}

func TestKnownCacheReloadsOnlyWhenAFileChanges(t *testing.T) {
	dir := t.TempDir()
	wordsPath := filepath.Join(dir, "words.json")
	vocabPath := filepath.Join(dir, "vocabulary.json")
	var c KnownCache

	k, reloaded := c.Load(wordsPath, vocabPath)
	if !reloaded || len(k.Terms()) != 0 || k.WordsErr != nil || k.VocabularyErr != nil {
		t.Fatalf("missing files: reloaded %v, %+v", reloaded, k)
	}
	if k2, again := c.Load(wordsPath, vocabPath); again || k2 != k {
		t.Fatal("unchanged files must reuse the cached words")
	}

	write := func(path, body string, mtime time.Time) {
		t.Helper()
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(path, mtime, mtime); err != nil {
			t.Fatal(err)
		}
	}
	base := time.Now().Add(-time.Hour)
	write(wordsPath, `{"Schengen": ""}`, base)
	k, reloaded = c.Load(wordsPath, vocabPath)
	if !reloaded || !reflect.DeepEqual(k.Terms(), []string{"Schengen"}) {
		t.Fatalf("after adding words.json: reloaded %v, terms %q", reloaded, k.Terms())
	}
	m := k.Matcher()
	if got, _ := m.Apply("a Shingen visa"); got != "a Schengen visa" {
		t.Errorf("matcher gave %q", got)
	}
	if k.Matcher() != m {
		t.Error("the matcher must be built once")
	}
	if k2, again := c.Load(wordsPath, vocabPath); again || k2.Matcher() != m {
		t.Error("an unchanged file must keep the built matcher")
	}

	write(vocabPath, `{"hextee": "HexT", "HEXTEE": "Hext"}`, base)
	k, reloaded = c.Load(wordsPath, vocabPath)
	if !reloaded || !reflect.DeepEqual(k.Terms(), []string{"Schengen", "HexT"}) || len(k.Problems) != 1 {
		t.Fatalf("after adding vocabulary.json: reloaded %v, terms %q, problems %q", reloaded, k.Terms(), k.Problems)
	}

	write(wordsPath, `{"Schengen": "", "Orthanc": ""}`, base.Add(time.Minute))
	if k, reloaded = c.Load(wordsPath, vocabPath); !reloaded || len(k.Terms()) != 3 {
		t.Fatalf("after editing words.json: reloaded %v, terms %q", reloaded, k.Terms())
	}

	write(wordsPath, `{"Schengen": `, base.Add(2*time.Minute))
	if k, reloaded = c.Load(wordsPath, vocabPath); !reloaded || k.WordsErr == nil {
		t.Fatalf("a malformed words.json must be reported once: reloaded %v, err %v", reloaded, k.WordsErr)
	}
	if _, again := c.Load(wordsPath, vocabPath); again {
		t.Error("a malformed file must not be re-read until it changes")
	}
}

func TestCleanupAppliesPhoneticAfterCustomWords(t *testing.T) {
	k := NewKnown(map[string]string{"Schengen": ""}, map[string]string{"um visa": "visa"}, phonetic.DefaultOptions())
	var fixes []phonetic.Fix
	got := Cleanup("Um, a Shingen um visa.", Options{Words: k.Vocabulary, Phonetic: k.Matcher(), Filler: true,
		OnFix: func(f phonetic.Fix) { fixes = append(fixes, f) }})
	if got != "a Schengen visa." {
		t.Errorf("Cleanup = %q", got)
	}
	if len(fixes) != 1 || fixes[0].From != "Shingen" || fixes[0].To != "Schengen" {
		t.Errorf("fixes %+v", fixes)
	}
	if got := Cleanup("a Shingen visa", Options{}); got != "a Shingen visa" {
		t.Errorf("without a matcher Cleanup changed %q", got)
	}
}
