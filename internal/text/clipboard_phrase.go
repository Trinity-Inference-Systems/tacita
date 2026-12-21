package text

import (
	"regexp"
	"strings"
)

// maxClipboardSpliceBytes bounds how much clipboard text a spoken trigger will
// splice into a dictation so an accidentally copied multi-megabyte blob cannot
// freeze the receiving editor.
const maxClipboardSpliceBytes = 32 << 10

// clipboardPhraseRe matches standalone spoken triggers ("my clipboard",
// "paste my clipboard", "insert my clipboard"). Longer forms appear first so
// the full trigger is consumed rather than leaving "paste " behind.
var clipboardPhraseRe = regexp.MustCompile(`(?i)\b(?:paste\s+my\s+clipboard|insert\s+my\s+clipboard|my\s+clipboard)\b`)

// SpliceClipboard replaces spoken clipboard triggers ("my clipboard",
// "paste my clipboard", "insert my clipboard") with the verbatim clipboard
// text returned by read. read is called lazily at most once, only when a
// trigger is present. If read returns empty/whitespace text (or exceeds the
// safety cap), the input is returned unchanged.
func SpliceClipboard(s string, read func() string) (string, bool) {
	if read == nil || !clipboardPhraseRe.MatchString(s) {
		return s, false
	}
	clip := strings.TrimSpace(read())
	if clip == "" || len(clip) > maxClipboardSpliceBytes {
		return s, false
	}
	out := clipboardPhraseRe.ReplaceAllStringFunc(s, func(string) string {
		return clip
	})
	return out, out != s
}
