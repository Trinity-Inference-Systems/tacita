// Package text holds deterministic dictation cleanup and the guarded
// optional LLM polish prompt.
//
// Order: joined turn transcripts -> custom words -> phonetic known words ->
// filler removal -> joined-word respacing -> numbers as digits -> spoken
// emoji -> spoken commands -> optional LLM polish -> guard.
package text

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"regexp"
	"sort"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"gitlab.com/integral-inference/tacita/internal/phonetic"
)

// Standalone English fillers; never substrings of real words.
var fillerRe = regexp.MustCompile(`(?i)\b(?:um|uh|mm|hmm|erm)\b`)

// Spoken emoji phrases mapped to glyphs.
var emoji = []struct{ phrase, glyph string }{
	{"thumbs up emoji", "\U0001F44D"},
	{"thumbs down emoji", "\U0001F44E"},
	{"smiley emoji", "\U0001F600"},
	{"smiling emoji", "\U0001F60A"},
	{"laughing emoji", "\U0001F602"},
	{"heart emoji", "\u2764\ufe0f"},
	{"fire emoji", "\U0001F525"},
	{"checkmark emoji", "\u2705"},
	{"x emoji", "\u274c"},
	{"star emoji", "\u2b50"},
	{"waving emoji", "\U0001F44B"},
	{"crying emoji", "\U0001F622"},
	{"thinking emoji", "\U0001F914"},
	{"party emoji", "\U0001F389"},
	{"clapping emoji", "\U0001F44F"},
	{"warning emoji", "\u26a0\ufe0f"},
	{"question emoji", "\u2753"},
}

var emojiRes = func() []*regexp.Regexp {
	out := make([]*regexp.Regexp, len(emoji))
	for i, e := range emoji {
		out[i] = regexp.MustCompile(`(?i)\b` + regexp.QuoteMeta(e.phrase) + `\b`)
	}
	return out
}()

// LoadMap reads a {"key": "value"} JSON object. A missing file yields an
// empty map; malformed content is reported so Settings can show it.
func LoadMap(path string) (map[string]string, error) {
	if path == "" {
		return map[string]string{}, nil
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return map[string]string{}, nil
	}
	if err != nil {
		return map[string]string{}, err
	}
	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		return map[string]string{}, err
	}
	out := make(map[string]string, len(raw))
	for k, v := range raw {
		if s, ok := v.(string); ok {
			out[k] = s
		}
	}
	return out, nil
}

// SortedKeys returns map keys longest first, then alphabetically, so longer
// phrases win over their prefixes deterministically.
func SortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if len(keys[i]) != len(keys[j]) {
			return len(keys[i]) > len(keys[j])
		}
		return keys[i] < keys[j]
	})
	return keys
}

func isWordRune(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) }

func isApostrophe(r rune) bool { return r == '\'' || r == '’' }

// isWordGap reports runes the recognizer puts between spoken words.
func isWordGap(r rune) bool { return unicode.IsSpace(r) || r == ',' || r == ';' || r == ':' }

// vocabPattern matches a custom-word key the way the recognizer may punctuate
// it: any run of spaces and commas, semicolons or colons in the key matches any
// other such run, and an apostrophe is optional between letters, so "oh ill go"
// matches "Oh, I'll go".
func vocabPattern(key string) *regexp.Regexp {
	var b strings.Builder
	b.WriteString(`(?i)`)
	prev := utf8.RuneError // last key rune written: a word rune, apostrophe or gap
	for _, r := range key {
		switch {
		case isWordGap(r):
			if !isWordGap(prev) {
				b.WriteString(`[\s,;:]+`)
			}
		case isApostrophe(r):
			if !isApostrophe(prev) {
				b.WriteString(`['’]?`)
			}
		default:
			if isWordRune(r) && isWordRune(prev) {
				b.WriteString(`['’]?`)
			}
			b.WriteString(regexp.QuoteMeta(string(r)))
		}
		prev = r
	}
	return regexp.MustCompile(b.String())
}

// vocabKey folds what vocabPattern ignores, so keys matching the same text
// compare equal.
func vocabKey(key string) string {
	var b strings.Builder
	gap := false
	for _, r := range strings.ToLower(key) {
		switch {
		case isWordGap(r):
			gap = true
		case isApostrophe(r):
		default:
			if gap {
				b.WriteByte(' ')
				gap = false
			}
			b.WriteRune(r)
		}
	}
	if gap {
		b.WriteByte(' ')
	}
	return b.String()
}

// ApplyCustomWords replaces whole-word, case-insensitive mishearings,
// longest key first, tolerating the recognizer's punctuation (vocabPattern).
// A replacement is final: a shorter key never rewrites part of an earlier
// replacement ({"vs code": "VS Code", "code": "Kode"} keeps "VS Code").
func ApplyCustomWords(text string, words map[string]string) string {
	type piece struct {
		s     string
		fixed bool // a replacement, never matched again
	}
	pieces := []piece{{s: text}}
	// edge returns the rune next to piece i, looking left or right past
	// empty pieces; utf8.RuneError at the ends of the text.
	edge := func(i, dir int) rune {
		for j := i + dir; j >= 0 && j < len(pieces); j += dir {
			if s := pieces[j].s; s != "" {
				if dir < 0 {
					r, _ := utf8.DecodeLastRuneInString(s)
					return r
				}
				r, _ := utf8.DecodeRuneInString(s)
				return r
			}
		}
		return utf8.RuneError
	}
	for _, wrong := range SortedKeys(words) {
		if strings.TrimSpace(wrong) == "" {
			continue
		}
		re := vocabPattern(wrong)
		next := make([]piece, 0, len(pieces)+2)
		for i, p := range pieces {
			if p.fixed {
				next = append(next, p)
				continue
			}
			last := 0
			for _, loc := range re.FindAllStringIndex(p.s, -1) {
				before, after := edge(i, -1), edge(i, 1)
				if loc[0] > 0 {
					before, _ = utf8.DecodeLastRuneInString(p.s[:loc[0]])
				}
				if loc[1] < len(p.s) {
					after, _ = utf8.DecodeRuneInString(p.s[loc[1]:])
				}
				if isWordRune(before) || isWordRune(after) {
					continue
				}
				if loc[0] > last {
					next = append(next, piece{s: p.s[last:loc[0]]})
				}
				next = append(next, piece{s: words[wrong], fixed: true})
				last = loc[1]
			}
			if last < len(p.s) {
				next = append(next, piece{s: p.s[last:]})
			}
		}
		pieces = next
	}
	var b strings.Builder
	b.Grow(len(text))
	for _, p := range pieces {
		b.WriteString(p.s)
	}
	return b.String()
}

// RemoveFillers drops standalone English filler words.
func RemoveFillers(text string) string { return fillerRe.ReplaceAllString(text, "") }

// ApplyEmoji turns spoken emoji names into glyphs.
func ApplyEmoji(text string) string {
	for i, re := range emojiRes {
		text = re.ReplaceAllLiteralString(text, emoji[i].glyph)
	}
	return text
}

var (
	wordlistOnce sync.Once
	wordlist     map[string]bool
)

// systemWords loads the system English dictionary (words of 3+ letters).
func systemWords() map[string]bool {
	wordlistOnce.Do(func() {
		wordlist = map[string]bool{}
		for _, p := range []string{"/usr/share/dict/words", "/usr/share/dict/american-english"} {
			f, err := os.Open(p)
			if err != nil {
				continue
			}
			sc := bufio.NewScanner(f)
			for sc.Scan() {
				if w := strings.ToLower(strings.TrimSpace(sc.Text())); len(w) >= 3 {
					wordlist[w] = true
				}
			}
			f.Close()
			if len(wordlist) > 0 {
				break
			}
		}
	})
	return wordlist
}

// segment splits a joined lowercase run into the fewest known words. Among
// splits with that many words it keeps the one with the largest sum of
// squared piece lengths: one long ordinary word plus a short one
// ("ten second") beats two mid-length pieces where one is an obscure
// dictionary entry ("tense cond"). It returns nil when the run is not a
// clean join of two or more words.
func segment(low string, known func(string) bool) []string {
	n := len(low)
	const inf = 1 << 30
	cnt := make([]int, n+1)
	score := make([]int, n+1)
	next := make([]int, n+1)
	for i := range cnt {
		cnt[i] = inf
	}
	cnt[n] = 0
	for i := n - 1; i >= 0; i-- {
		for j := i + 1; j <= n; j++ {
			if cnt[j] == inf || !known(low[i:j]) {
				continue
			}
			c, s := cnt[j]+1, score[j]+(j-i)*(j-i)
			if c < cnt[i] || (c == cnt[i] && s > score[i]) {
				cnt[i], score[i], next[i] = c, s, j
			}
		}
	}
	if cnt[0] == inf || cnt[0] < 2 {
		return nil
	}
	var pieces []string
	for i := 0; i < n; i = next[i] {
		pieces = append(pieces, low[i:next[i]])
	}
	return pieces
}

// RespaceJoins re-segments runs of letters the streaming model glued
// together ("TENSECOND" -> "ten second"). Only upper-case runs of eight or
// more letters that are not themselves words are considered: that is the
// streaming decoder's failure mode, and mixed-case names and terms are left
// exactly as dictated.
func RespaceJoins(text string, vocab map[string]string) string {
	words := systemWords()
	extra := map[string]bool{}
	for w := range vocab {
		extra[strings.ToLower(w)] = true
	}
	known := func(w string) bool {
		if extra[w] {
			return true
		}
		if len(words) > 0 {
			return words[w]
		}
		// Mobile (iOS/Android) and Windows lack /usr/share/dict/words;
		// fall back to the embedded 135k-word CMUdict lexicon.
		return len(w) >= 3 && phonetic.Lookup(w) != nil
	}
	var b strings.Builder
	start := -1
	flush := func(end int) {
		run := text[start:end]
		low := strings.ToLower(run)
		if len(run) >= 8 && run == strings.ToUpper(run) && !known(low) {
			if pieces := segment(low, known); pieces != nil {
				b.WriteString(strings.Join(pieces, " "))
				return
			}
		}
		b.WriteString(run)
	}
	for i, r := range text {
		if r < utf8.RuneSelf && unicode.IsLetter(r) {
			if start < 0 {
				start = i
			}
			continue
		}
		if start >= 0 {
			flush(i)
			start = -1
		}
		b.WriteRune(r)
	}
	if start >= 0 {
		flush(len(text))
	}
	return b.String()
}

var (
	multiSpace = regexp.MustCompile(` {2,}`)
	doubled    = regexp.MustCompile(`[,;:]([.!?,])`)
)

const clausePunct = ",.;:!?-–—"

// tidyAfterFillers repairs punctuation orphaned by removed fillers: a
// punctuation-only token is dropped at the start, after a word that already
// ends a clause, or when it holds a dangling dash; otherwise it rejoins the
// word before it. "um, so -. we" -> "so we", "Yes um, ok" -> "Yes, ok".
func tidyAfterFillers(text string) string {
	fields := strings.Fields(text)
	out := fields[:0]
	for _, f := range fields {
		if strings.Trim(f, clausePunct) != "" {
			out = append(out, f)
			continue
		}
		if len(out) == 0 || strings.ContainsAny(f, "-–—") {
			continue
		}
		prev := out[len(out)-1]
		if last, _ := utf8.DecodeLastRuneInString(prev); strings.ContainsRune(clausePunct, last) {
			continue
		}
		out[len(out)-1] = prev + f
	}
	text = doubled.ReplaceAllString(strings.Join(out, " "), "$1")
	return strings.TrimLeft(text, clausePunct+" ")
}

// Options selects deterministic cleanup steps.
type Options struct {
	Words map[string]string
	// Phonetic replaces words that sound like a known word; nil skips it.
	Phonetic *phonetic.Matcher
	OnFix    func(phonetic.Fix) // called for each phonetic replacement
	Filler   bool
	Emoji    bool
	Numbers  bool // multi-word spoken numbers and years as digits
	Commands bool // spoken punctuation and layout; last, as fillers' tidy-up joins lines
}

// Cleanup applies custom words, phonetic known words, filler removal,
// spacing repair, number formatting, spoken emoji, then spoken commands.
func Cleanup(text string, o Options) string {
	if len(o.Words) > 0 {
		text = ApplyCustomWords(text, o.Words)
	}
	if o.Phonetic != nil {
		var fixes []phonetic.Fix
		text, fixes = o.Phonetic.Apply(text)
		if o.OnFix != nil {
			for _, f := range fixes {
				o.OnFix(f)
			}
		}
	}
	if o.Filler {
		text = tidyAfterFillers(RemoveFillers(text))
	}
	text = RespaceJoins(text, o.Words)
	if o.Numbers {
		text = FormatNumbers(text)
	}
	if o.Emoji {
		text = ApplyEmoji(text)
	}
	if o.Commands {
		text = ApplyCommands(text)
	}
	return strings.TrimSpace(multiSpace.ReplaceAllString(text, " "))
}

// SnippetMatch returns the exact snippet when text starts with a snippet
// keyword followed by at most two more words; longer dictation is never
// replaced by a snippet.
func SnippetMatch(text string, snippets map[string]string) (string, bool) {
	stripped := strings.TrimSpace(text)
	low := strings.ToLower(stripped)
	for _, kw := range SortedKeys(snippets) {
		k := strings.ToLower(kw)
		if k == "" || !strings.HasPrefix(low, k) {
			continue
		}
		rest := strings.TrimSpace(stripped[len(k):])
		if len(strings.Fields(rest)) <= 2 {
			return snippets[kw], true
		}
	}
	return "", false
}
