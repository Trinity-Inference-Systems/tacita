// Package screenctx extracts uncommon technical terms, file names and proper
// nouns from the focused window's title/context so dictation boosts their exact
// spelling without touching ordinary English words.
package screenctx

import (
	"path/filepath"
	"strings"
	"unicode"

	"gitlab.com/integral-inference/tacita/internal/phonetic"
)

// DefaultMaxTerms caps how many terms a single window title can contribute to
// the per-session vocabulary boost.
const DefaultMaxTerms = 24

var codeExtensions = map[string]bool{
	".go": true, ".swift": true, ".kt": true, ".kts": true, ".py": true,
	".ts": true, ".tsx": true, ".js": true, ".jsx": true, ".rs": true,
	".c": true, ".cc": true, ".cpp": true, ".h": true, ".hpp": true, ".m": true,
	".md": true, ".json": true, ".toml": true, ".yaml": true, ".yml": true,
	".xml": true, ".html": true, ".css": true, ".sh": true, ".sql": true,
	".java": true, ".rb": true, ".php": true, ".txt": true, ".log": true,
}

// windowBoilerplate holds generic UI / browser / OS nouns that frequently
// appear in window titles and should never be boosted as special terms.
var windowBoilerplate = map[string]bool{
	"the": true, "and": true, "for": true, "with": true, "from": true,
	"this": true, "that": true, "your": true, "new": true, "tab": true,
	"window": true, "file": true, "edit": true, "view": true, "help": true,
	"settings": true, "preferences": true, "untitled": true, "document": true,
	"documents": true, "home": true, "desktop": true, "downloads": true,
	"terminal": true, "console": true, "shell": true, "bash": true, "zsh": true,
	"chrome": true, "google": true, "firefox": true, "safari": true, "edge": true,
	"brave": true, "arc": true, "chromium": true, "browser": true,
	"visual": true, "studio": true, "code": true, "cursor": true, "xcode": true,
	"android": true, "finder": true, "explorer": true, "notes": true,
	"messages": true, "mail": true, "inbox": true, "slack": true, "discord": true,
	"main": true, "master": true, "index": true, "readme": true, "test": true,
	"local": true, "localhost": true, "http": true, "https": true, "www": true,
	"com": true, "org": true, "net": true, "io": true, "dev": true, "app": true,
}

// Term is one extracted screen-context vocabulary entry with optional spoken
// expansions (e.g. "SpatialTypingEngine" -> ["spatial typing engine"]).
type Term struct {
	Written    string
	SoundsLike []string
}

// ExtractTerms parses a focused window title or short visible screen text into
// up to maxTerms high-signal technical/proper-noun terms (English CMUdict filter).
func ExtractTerms(raw string, maxTerms int) []Term {
	return ExtractTermsWithDict(raw, maxTerms, nil)
}

// ExtractTermsWithDict parses a focused window title or visible screen text into
// up to maxTerms uncommon technical/proper-noun terms, using dictContains (e.g.
// mmapped <lang>.hextm Reader.Contains) alongside CMUdict so ordinary European
// window-title words ("Einstellungen", "Paramètres", "Настройки") are skipped.
func ExtractTermsWithDict(raw string, maxTerms int, dictContains func(string) bool) []Term {
	if maxTerms <= 0 {
		maxTerms = DefaultMaxTerms
	}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	seen := map[string]bool{}
	var out []Term
	add := func(written string, hints ...string) {
		if len(out) >= maxTerms {
			return
		}
		written = strings.Trim(written, `"'()[]{}<>,.;:!?*`+"`")
		if len(written) < 3 || len(written) > 48 {
			return
		}
		low := strings.ToLower(written)
		if seen[low] || windowBoilerplate[low] {
			return
		}
		if isAllDigits(written) {
			return
		}
		// Require at least one letter.
		if !strings.ContainsFunc(written, unicode.IsLetter) {
			return
		}
		seen[low] = true
		var cleanHints []string
		for _, h := range hints {
			h = strings.TrimSpace(h)
			if h != "" && !strings.EqualFold(h, written) {
				cleanHints = append(cleanHints, h)
			}
		}
		out = append(out, Term{Written: written, SoundsLike: cleanHints})
	}

	// Split on whitespace and path/title separators while keeping hyphenated
	// and underscored identifiers intact.
	tokens := strings.FieldsFunc(raw, func(r rune) bool {
		switch r {
		case '/', '\\', '|', '—', '–', '·', '•', '(', ')', '[', ']', '{', '}', '<', '>', ',', ';', ':', '"', '\'', '`':
			return true
		}
		return unicode.IsSpace(r)
	})

	for _, tok := range tokens {
		tok = strings.Trim(tok, ".-_~@#")
		if len(tok) < 3 {
			continue
		}
		// Strip known source-code file extensions so "SpatialTypingEngine.swift"
		// contributes "SpatialTypingEngine".
		if ext := strings.ToLower(filepath.Ext(tok)); codeExtensions[ext] {
			stem := strings.TrimSuffix(tok, tok[len(tok)-len(ext):])
			if len(stem) >= 3 {
				tok = stem
			}
		}
		low := strings.ToLower(tok)
		if windowBoilerplate[low] {
			continue
		}
		switch {
		case isCamelOrMixed(tok):
			spoken := splitIdentifierWords(tok)
			if spoken != "" && strings.Contains(spoken, " ") {
				add(tok, spoken)
			} else {
				add(tok)
			}
		case strings.ContainsAny(tok, "_-"):
			// snake_case or kebab-case identifier (e.g. tacita-ios, release_tail).
			parts := strings.FieldsFunc(tok, func(r rune) bool { return r == '_' || r == '-' })
			if len(parts) >= 2 && hasSubstantivePart(parts) {
				spoken := strings.ToLower(strings.Join(parts, " "))
				add(tok, spoken)
			}
		case isAcronym(tok):
			// Technical acronyms like GGUF, AMX, WER, BM25, JSON.
			if len(tok) >= 3 && len(tok) <= 8 {
				add(tok)
			}
		case isUncommonWord(tok, dictContains):
			// Proper nouns or out-of-dictionary terms (e.g. "Tacita", "Vercel", "Parakeet").
			add(tok)
		}
	}
	return out
}

// ToPhoneticEntries converts extracted screen terms into phonetic.Entry items
// suitable for merging into a session phonetic matcher.
func ToPhoneticEntries(terms []Term) []phonetic.Entry {
	if len(terms) == 0 {
		return nil
	}
	out := make([]phonetic.Entry, 0, len(terms))
	for _, t := range terms {
		out = append(out, phonetic.Entry{
			Written:    t.Written,
			SoundsLike: append([]string(nil), t.SoundsLike...),
		})
	}
	return out
}

// Key returns a stable deduplication key for caching session matchers across
// repeated dictations in the same window.
func Key(terms []Term) string {
	if len(terms) == 0 {
		return ""
	}
	parts := make([]string, len(terms))
	for i, t := range terms {
		parts[i] = t.Written
	}
	return strings.Join(parts, "\x00")
}

func isAllDigits(s string) bool {
	for _, r := range s {
		if !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}

func isAcronym(s string) bool {
	letters := 0
	for _, r := range s {
		if unicode.IsLetter(r) {
			if !unicode.IsUpper(r) {
				return false
			}
			letters++
		} else if !unicode.IsDigit(r) {
			return false
		}
	}
	return letters >= 2
}

// isCamelOrMixed reports identifiers with an internal uppercase transition
// (e.g. "SpatialTypingEngine", "macOS", "iPhone", "FastAPI").
func isCamelOrMixed(s string) bool {
	var hasLower, hasInternalUpper bool
	for i, r := range s {
		if unicode.IsLower(r) {
			hasLower = true
		} else if unicode.IsUpper(r) && i > 0 {
			hasInternalUpper = true
		}
	}
	return hasLower && hasInternalUpper
}

// isUncommonWord reports tokens absent from CMUdict and the optional active
// language dictionary (proper names, brand names, domain jargon like "Tacita",
// "Vercel", "Hyprland", "Parakeet").
func isUncommonWord(s string, dictContains func(string) bool) bool {
	if len([]rune(s)) < 4 {
		return false
	}
	for _, r := range s {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			return false
		}
	}
	low := strings.ToLower(s)
	if phonetic.Lookup(low) != nil {
		return false
	}
	if dictContains != nil && dictContains(low) {
		return false
	}
	return true
}

func hasSubstantivePart(parts []string) bool {
	good := 0
	for _, p := range parts {
		if len(p) >= 2 && strings.ContainsFunc(p, unicode.IsLetter) {
			good++
		}
	}
	return good >= 2
}

// splitIdentifierWords splits CamelCase into space-separated lowercase words:
// "SpatialTypingEngine" -> "spatial typing engine", "HTTPServer" -> "http server".
func splitIdentifierWords(s string) string {
	rs := []rune(s)
	var b strings.Builder
	for i, r := range rs {
		if i > 0 && unicode.IsUpper(r) {
			prev := rs[i-1]
			nextLower := i+1 < len(rs) && unicode.IsLower(rs[i+1])
			if unicode.IsLower(prev) || (unicode.IsUpper(prev) && nextLower) {
				b.WriteByte(' ')
			}
		}
		b.WriteRune(unicode.ToLower(r))
	}
	return b.String()
}
