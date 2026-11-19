package text

import (
	"strings"
	"unicode"
)

// Plain lowercases text and drops every bit of formatting: apostrophes go
// ("don't" becomes "dont"), any other punctuation or symbol becomes a
// space, and line breaks join into one line.
func Plain(s string) string {
	var b strings.Builder
	space := false
	for _, r := range strings.ToLower(s) {
		switch {
		case r == '\'' || r == '’':
			continue
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			if space && b.Len() > 0 {
				b.WriteByte(' ')
			}
			space = false
			b.WriteRune(r)
		default:
			space = true
		}
	}
	return b.String()
}
