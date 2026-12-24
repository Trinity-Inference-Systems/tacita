package speech

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// DefaultMaxVocabTerms caps how many boost terms are passed to the native
// Parakeet PhraseBoost decoder per run.
const DefaultMaxVocabTerms = 128

const maxVocabTermBytes = 80

// SanitizeVocab trims, filters, deduplicates (case-insensitively while keeping
// first-seen priority order), and caps vocabulary terms before handing them to
// a native decoder. Terms with invalid UTF-8, control characters, or bracket
// delimiters used by model control tokens (<...>, [...]) are dropped.
func SanitizeVocab(vocab []string, maxTerms int) []string {
	if len(vocab) == 0 || maxTerms <= 0 {
		return nil
	}
	out := make([]string, 0, min(len(vocab), maxTerms))
	seen := make(map[string]struct{}, min(len(vocab), maxTerms))
	for _, raw := range vocab {
		t := strings.TrimSpace(raw)
		if t == "" || len(t) > maxVocabTermBytes || !utf8.ValidString(t) ||
			strings.ContainsFunc(t, unicode.IsControl) || strings.ContainsAny(t, "<>[]") {
			continue
		}
		key := strings.ToLower(t)
		if _, dup := seen[key]; dup {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, t)
		if len(out) >= maxTerms {
			break
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}
