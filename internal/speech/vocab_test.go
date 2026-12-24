package speech

import (
	"fmt"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

func TestSanitizeVocabFiltersDedupsAndCaps(t *testing.T) {
	in := []string{
		"",
		"   ",
		"  Tacita  ",
		"tacita",
		"TACITA",
		"has\x00nul",
		"ctrl\x1besc",
		"bad\xffutf8",
		"<blank>",
		"foo<blank>",
		"<|endoftext|>",
		"[PAD]",
		strings.Repeat("a", maxVocabTermBytes+1),
		"Kubernetes",
		"SpatialTypingEngine",
		"kubernetes",
	}
	got := SanitizeVocab(in, 10)
	want := []string{"Tacita", "Kubernetes", "SpatialTypingEngine"}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got[%d]=%q, want %q", i, got[i], want[i])
		}
	}

	many := make([]string, 200)
	for i := range many {
		many[i] = fmt.Sprintf("Term%03d", i)
	}
	capped := SanitizeVocab(many, DefaultMaxVocabTerms)
	if len(capped) != DefaultMaxVocabTerms {
		t.Fatalf("capped len = %d, want %d", len(capped), DefaultMaxVocabTerms)
	}
	if capped[0] != "Term000" || capped[DefaultMaxVocabTerms-1] != fmt.Sprintf("Term%03d", DefaultMaxVocabTerms-1) {
		t.Fatalf("unexpected cap order: first=%q last=%q", capped[0], capped[len(capped)-1])
	}
	if SanitizeVocab(nil, 10) != nil || SanitizeVocab([]string{"a"}, 0) != nil {
		t.Fatal("expected nil for empty or zero cap")
	}
}

func FuzzSanitizeVocab(f *testing.F) {
	f.Add("Tacita", "<blank>", "has\x00nul", 8)
	f.Add("  foo  ", "FOO", "\xff\xfe", 128)
	f.Add("[PAD]", "a\nb", strings.Repeat("x", 100), 1)
	f.Add("", "   ", "normal-word_1", 0)
	f.Fuzz(func(t *testing.T, a, b, c string, capN int) {
		got := SanitizeVocab([]string{a, b, c, strings.ToUpper(a)}, capN)
		if capN <= 0 {
			if got != nil {
				t.Fatalf("cap=%d returned %v", capN, got)
			}
			return
		}
		if len(got) > capN {
			t.Fatalf("len %d > cap %d", len(got), capN)
		}
		seen := make(map[string]struct{}, len(got))
		for _, s := range got {
			if s == "" || len(s) > maxVocabTermBytes || !utf8.ValidString(s) ||
				strings.ContainsFunc(s, unicode.IsControl) || strings.ContainsAny(s, "<>[]") ||
				strings.TrimSpace(s) != s {
				t.Fatalf("invalid sanitized term: %q", s)
			}
			k := strings.ToLower(s)
			if _, dup := seen[k]; dup {
				t.Fatalf("duplicate sanitized term: %q", s)
			}
			seen[k] = struct{}{}
		}
	})
}
