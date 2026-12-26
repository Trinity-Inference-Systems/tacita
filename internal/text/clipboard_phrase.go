package text

import (
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// maxClipboardSpliceBytes bounds how much clipboard text a spoken trigger will
// splice into a dictation so an accidentally copied multi-megabyte blob cannot
// freeze the receiving editor.
const maxClipboardSpliceBytes = 32 << 10

// SpliceClipboard replaces spoken clipboard triggers (English and localized EU
// phrases from Multilingual().Clipboard) with verbatim clipboard text returned
// by read. read is called lazily at most once, only when a trigger is present.
func SpliceClipboard(s string, read func() string) (string, bool) {
	return SpliceClipboardForLang(s, "auto", read)
}

// SpliceClipboardForLang replaces spoken clipboard triggers for the given
// language (plus English fallback) using Unicode word boundaries.
func SpliceClipboardForLang(s, lang string, read func() string) (string, bool) {
	if read == nil {
		return s, false
	}
	ns := norm.NFC.String(s)
	bBundle := Multilingual()
	var phrases []string
	seen := map[string]bool{}
	addList := func(list []string) {
		for _, p := range list {
			if !seen[p] {
				seen[p] = true
				phrases = append(phrases, p)
			}
		}
	}
	if lang == "" || lang == "auto" {
		resolved := DetectLanguage(ns)
		if resolved != "unknown" {
			addList(bBundle.Clipboard[resolved])
		} else {
			for _, list := range bBundle.Clipboard {
				addList(list)
			}
		}
		addList(bBundle.Clipboard["en"])
	} else {
		addList(bBundle.Clipboard[lang])
		addList(bBundle.Clipboard["en"])
	}
	sort.Slice(phrases, func(i, j int) bool {
		if len(phrases[i]) != len(phrases[j]) {
			return len(phrases[i]) > len(phrases[j])
		}
		return phrases[i] < phrases[j]
	})

	// Build flexible whitespace regex per phrase and check for any whole-phrase match before calling read().
	type compiled struct {
		re *regexp.Regexp
	}
	var res []compiled
	hasMatch := false
	for _, p := range phrases {
		ws := strings.Fields(p)
		if len(ws) == 0 {
			continue
		}
		parts := make([]string, len(ws))
		for i, w := range ws {
			parts[i] = regexp.QuoteMeta(w)
		}
		re := regexp.MustCompile(`(?i)` + strings.Join(parts, `\s+`))
		for _, loc := range re.FindAllStringIndex(ns, -1) {
			if isWholeWordSpan(ns, loc[0], loc[1]) {
				hasMatch = true
				break
			}
		}
		res = append(res, compiled{re: re})
	}
	if !hasMatch {
		return s, false
	}
	clip := strings.TrimSpace(read())
	if clip == "" || len(clip) > maxClipboardSpliceBytes {
		return s, false
	}
	out := ns
	for _, c := range res {
		locs := c.re.FindAllStringIndex(out, -1)
		if len(locs) == 0 {
			continue
		}
		var sb strings.Builder
		sb.Grow(len(out))
		last := 0
		changed := false
		for _, loc := range locs {
			if !isWholeWordSpan(out, loc[0], loc[1]) {
				continue
			}
			sb.WriteString(out[last:loc[0]])
			sb.WriteString(clip)
			last = loc[1]
			changed = true
		}
		if changed {
			sb.WriteString(out[last:])
			out = sb.String()
		}
	}
	return out, out != ns
}

func isWholeWordSpan(s string, start, end int) bool {
	firstM, _ := utf8.DecodeRuneInString(s[start:end])
	lastM, _ := utf8.DecodeLastRuneInString(s[start:end])
	cjkStart := IsCJKWordRune(firstM)
	cjkEnd := IsCJKWordRune(lastM)
	if !cjkStart && start > 0 {
		before, _ := utf8.DecodeLastRuneInString(s[:start])
		if isWordRune(before) && !IsCJKWordRune(before) {
			return false
		}
	}
	if !cjkEnd && end < len(s) {
		after, _ := utf8.DecodeRuneInString(s[end:])
		if isWordRune(after) && !IsCJKWordRune(after) {
			return false
		}
	}
	return true
}
