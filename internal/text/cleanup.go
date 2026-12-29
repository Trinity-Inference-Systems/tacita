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
	"gitlab.com/integral-inference/tacita/internal/phonetic/ipa"
	"golang.org/x/text/unicode/norm"
)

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
// longest key first, tolerating the recognizer's punctuation (vocabPattern)
// and normalizing Unicode to NFC so NFD macOS/iOS inputs match NFC keys.
// A replacement is final: a shorter key never rewrites part of an earlier
// replacement ({"vs code": "VS Code", "code": "Kode"} keeps "VS Code").
func ApplyCustomWords(text string, words map[string]string) string {
	text = norm.NFC.String(text)
	normWords := make(map[string]string, len(words))
	for k, v := range words {
		nk := norm.NFC.String(k)
		if strings.TrimSpace(nk) == "" {
			continue
		}
		normWords[nk] = norm.NFC.String(v)
	}
	if len(normWords) == 0 {
		return text
	}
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
	for _, wrong := range SortedKeys(normWords) {
		if strings.TrimSpace(wrong) == "" {
			continue
		}
		firstK, _ := utf8.DecodeRuneInString(wrong)
		lastK, _ := utf8.DecodeLastRuneInString(wrong)
		cjkStart := IsCJKWordRune(firstK)
		cjkEnd := IsCJKWordRune(lastK)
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
				if (isWordRune(firstK) && !cjkStart && isWordRune(before) && !IsCJKWordRune(before)) ||
					(isWordRune(lastK) && !cjkEnd && isWordRune(after) && !IsCJKWordRune(after)) {
					continue
				}
				if loc[0] > last {
					next = append(next, piece{s: p.s[last:loc[0]]})
				}
				next = append(next, piece{s: normWords[wrong], fixed: true})
				last = loc[1]
			}
			if last < len(p.s) {
				next = append(next, piece{s: p.s[last:]})
			}
		}
		pieces = next
	}
	// Punctuation-aware boundary tidy-up: when a user maps a spoken word to
	// punctuation (e.g. "quote" -> "“" or "\"", "bang" -> "!"), clean colliding
	// recognizer spaces/punctuation next to the replacement so it never produces
	// artifacts like `Hi, “.this is quote,”.`.
	hasPunctReplacement := false
	for _, p := range pieces {
		if p.fixed && isPurePunctReplacement(p.s) {
			hasPunctReplacement = true
			break
		}
	}
	if hasPunctReplacement {
		straightQuoteOpen := false
		for i := range pieces {
			if !pieces[i].fixed || !isPurePunctReplacement(pieces[i].s) {
				continue
			}
			rep := pieces[i].s
			kind := classifyPunctReplacement(rep, &straightQuoteOpen)
			prevIdx := i - 1
			for prevIdx >= 0 && pieces[prevIdx].s == "" {
				prevIdx--
			}
			nextIdx := i + 1
			for nextIdx < len(pieces) && pieces[nextIdx].s == "" {
				nextIdx++
			}
			switch kind {
			case punctRepOpening:
				if nextIdx < len(pieces) && !pieces[nextIdx].fixed {
					pieces[nextIdx].s = trimLeadingSpacesAndModelPunct(pieces[nextIdx].s)
				}
				if prevIdx >= 0 && !pieces[prevIdx].fixed {
					lastR, _ := utf8.DecodeLastRuneInString(pieces[prevIdx].s)
					if lastR != ' ' && lastR != '\n' && lastR != '\t' &&
						!strings.ContainsRune("([{\"“‘«", lastR) {
						pieces[prevIdx].s += " "
					}
				}
			case punctRepClosingDelim:
				hasSentenceAfter := false
				if nextIdx < len(pieces) {
					nr, _ := utf8.DecodeRuneInString(pieces[nextIdx].s)
					hasSentenceAfter = strings.ContainsRune(sentenceEndPunct, nr)
				}
				if prevIdx >= 0 && !pieces[prevIdx].fixed {
					pieces[prevIdx].s = trimTrailingSpacesAndDelimPunct(pieces[prevIdx].s, hasSentenceAfter)
				}
				if prevIdx >= 0 && pieces[prevIdx].s != "" && nextIdx < len(pieces) && !pieces[nextIdx].fixed {
					lastR, _ := utf8.DecodeLastRuneInString(pieces[prevIdx].s)
					if strings.ContainsRune(sentenceEndPunct, lastR) && strings.HasPrefix(pieces[nextIdx].s, ".") {
						pieces[nextIdx].s = pieces[nextIdx].s[1:]
					}
				}
			case punctRepClosingPunct:
				if prevIdx >= 0 && !pieces[prevIdx].fixed {
					pieces[prevIdx].s = trimTrailingSpacesAndModelPunct(pieces[prevIdx].s)
				}
				if nextIdx < len(pieces) && !pieces[nextIdx].fixed {
					pieces[nextIdx].s = trimLeadingModelPunct(pieces[nextIdx].s)
				}
			case punctRepTight:
				if prevIdx >= 0 && !pieces[prevIdx].fixed {
					pieces[prevIdx].s = strings.TrimRight(pieces[prevIdx].s, " ")
				}
				if nextIdx < len(pieces) && !pieces[nextIdx].fixed {
					pieces[nextIdx].s = strings.TrimLeft(pieces[nextIdx].s, " ")
				}
			case punctRepSpaced:
				if prevIdx >= 0 && !pieces[prevIdx].fixed {
					pieces[prevIdx].s = trimTrailingSpacesAndModelPunct(pieces[prevIdx].s)
					if pieces[prevIdx].s != "" && !strings.HasSuffix(pieces[prevIdx].s, "\n") {
						pieces[prevIdx].s += " "
					}
				}
				if nextIdx < len(pieces) && !pieces[nextIdx].fixed {
					pieces[nextIdx].s = trimLeadingSpacesAndModelPunct(pieces[nextIdx].s)
					if pieces[nextIdx].s != "" && !strings.HasPrefix(pieces[nextIdx].s, "\n") {
						pieces[nextIdx].s = " " + pieces[nextIdx].s
					}
				}
			}
		}
	}
	var b strings.Builder
	b.Grow(len(text))
	for _, p := range pieces {
		b.WriteString(p.s)
	}
	return b.String()
}

type punctRepKind int

const (
	punctRepNone punctRepKind = iota
	punctRepOpening
	punctRepClosingDelim
	punctRepClosingPunct
	punctRepTight
	punctRepSpaced
)

func isPurePunctReplacement(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsSpace(r) {
			return false
		}
	}
	return true
}

func classifyPunctReplacement(rep string, straightQuoteOpen *bool) punctRepKind {
	if rep == "\"" {
		if !*straightQuoteOpen {
			*straightQuoteOpen = true
			return punctRepOpening
		}
		*straightQuoteOpen = false
		return punctRepClosingDelim
	}
	if len([]rune(rep)) == 1 {
		r, _ := utf8.DecodeRuneInString(rep)
		switch {
		case strings.ContainsRune("([{\u201C\u2018«@#", r):
			return punctRepOpening
		case strings.ContainsRune(")]}\u201D\u2019»*", r):
			return punctRepClosingDelim
		case strings.ContainsRune(",.;:!?…，。！？；：、،؛؟", r):
			return punctRepClosingPunct
		case r == '/' || r == '\\' || r == '-' || r == '\u2013':
			return punctRepTight
		case r == '\u2014' || r == '&':
			return punctRepSpaced
		}
	}
	return punctRepNone
}

func trimLeadingSpacesAndModelPunct(s string) string {
	i := 0
	for i < len(s) {
		r, sz := utf8.DecodeRuneInString(s[i:])
		if r == ' ' || strings.ContainsRune(modelPunct, r) {
			i += sz
		} else {
			break
		}
	}
	return s[i:]
}

func trimLeadingModelPunct(s string) string {
	i := 0
	for i < len(s) {
		r, sz := utf8.DecodeRuneInString(s[i:])
		if strings.ContainsRune(modelPunct, r) {
			i += sz
		} else {
			break
		}
	}
	return s[i:]
}

func trimTrailingSpacesAndModelPunct(s string) string {
	for s != "" {
		r, sz := utf8.DecodeLastRuneInString(s)
		if r == ' ' || strings.ContainsRune(modelPunct, r) {
			s = s[:len(s)-sz]
		} else {
			break
		}
	}
	return s
}

func trimTrailingSpacesAndDelimPunct(s string, dropPeriod bool) string {
	for s != "" {
		r, sz := utf8.DecodeLastRuneInString(s)
		if r == ' ' || strings.ContainsRune(clauseOnlyPunct, r) || (dropPeriod && r == '.') {
			s = s[:len(s)-sz]
		} else {
			break
		}
	}
	return s
}

// replaceWholePhraseUnicode replaces every case-insensitive, Unicode-word-boundary
// occurrence of phrase in s with rep (avoiding ASCII-only \b bugs on non-ASCII letters,
// while allowing CJK/Kana phrases inside unspaced Chinese/Japanese text).
func replaceWholePhraseUnicode(s, phrase, rep string) string {
	phrase = norm.NFC.String(phrase)
	if phrase == "" {
		return s
	}
	firstP, _ := utf8.DecodeRuneInString(phrase)
	lastP, _ := utf8.DecodeLastRuneInString(phrase)
	cjkStart := IsCJKWordRune(firstP)
	cjkEnd := IsCJKWordRune(lastP)
	re := regexp.MustCompile(`(?i)` + regexp.QuoteMeta(phrase))
	locs := re.FindAllStringIndex(s, -1)
	if len(locs) == 0 {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	last := 0
	for _, loc := range locs {
		if !cjkStart && loc[0] > 0 {
			before, _ := utf8.DecodeLastRuneInString(s[:loc[0]])
			if isWordRune(before) && !IsCJKWordRune(before) {
				continue
			}
		}
		if !cjkEnd && loc[1] < len(s) {
			after, _ := utf8.DecodeRuneInString(s[loc[1]:])
			if isWordRune(after) && !IsCJKWordRune(after) {
				continue
			}
		}
		b.WriteString(s[last:loc[0]])
		b.WriteString(rep)
		last = loc[1]
	}
	if last == 0 {
		return s
	}
	b.WriteString(s[last:])
	return b.String()
}

// RemoveFillers drops standalone English filler words.
func RemoveFillers(text string) string { return RemoveFillersForLang(text, "en") }

// RemoveFillersForLang drops standalone spoken hesitation fillers for the
// resolved language using Unicode word boundaries. Returns text unchanged when
// lang is "unknown" so short ambiguous non-English utterances are never mangled.
func RemoveFillersForLang(text, lang string) string {
	if lang == "" {
		lang = "en"
	}
	if lang == "unknown" {
		return text
	}
	list := Multilingual().Fillers[lang]
	if len(list) == 0 {
		return text
	}
	s := norm.NFC.String(text)
	// Replace longest fillers first so multi-letter variants win cleanly.
	sorted := append([]string(nil), list...)
	sort.Slice(sorted, func(i, j int) bool {
		if len(sorted[i]) != len(sorted[j]) {
			return len(sorted[i]) > len(sorted[j])
		}
		return sorted[i] < sorted[j]
	})
	for _, f := range sorted {
		s = replaceWholePhraseUnicode(s, f, "")
	}
	return s
}

// ApplyEmoji turns spoken English emoji names into glyphs.
func ApplyEmoji(text string) string { return ApplyEmojiForLang(text, "en") }

// ApplyEmojiForLang turns localized (and English) spoken emoji phrases into
// glyphs using Unicode word boundaries.
func ApplyEmojiForLang(text, lang string) string {
	if lang == "" {
		lang = "en"
	}
	s := norm.NFC.String(text)
	b := Multilingual()
	type pair struct{ phrase, glyph string }
	var pairs []pair
	if lang != "en" && lang != "unknown" {
		for _, p := range b.Emoji[lang] {
			pairs = append(pairs, pair{p[0], p[1]})
		}
	}
	for _, p := range b.Emoji["en"] {
		pairs = append(pairs, pair{p[0], p[1]})
	}
	sort.Slice(pairs, func(i, j int) bool {
		if len(pairs[i].phrase) != len(pairs[j].phrase) {
			return len(pairs[i].phrase) > len(pairs[j].phrase)
		}
		return pairs[i].phrase < pairs[j].phrase
	})
	for _, p := range pairs {
		s = replaceWholePhraseUnicode(s, p.phrase, p.glyph)
	}
	return s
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
	doubled    = regexp.MustCompile(`[,;:，；：、،؛]([.!?,。！？，、،؟])`)
)

const clausePunct = ",.;:!?-–—，。！？；：、،؛؟"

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
		if len(out) == 0 {
			continue
		}
		if strings.ContainsAny(f, "-–—") {
			// Keep clean standalone dashes ("Wait — deploy") when the previous
			// token does not already end a clause; drop dangling filler dashes
			// ("ok. - fine", "so -. we").
			prev := out[len(out)-1]
			if last, _ := utf8.DecodeLastRuneInString(prev); (f == "-" || f == "–" || f == "—") && !strings.ContainsRune(clausePunct, last) {
				out = append(out, f)
			}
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
	// Phonetic replaces words that sound like a known word in English; nil skips it.
	Phonetic *phonetic.Matcher
	// IPAPhonetic replaces words that sound like a known word in non-EN EU languages
	// via Epitran-IPA + PanPhon (strictly guarded by <lang>.hextm when available).
	IPAPhonetic *ipa.Matcher
	OnFix       func(phonetic.Fix) // called for each phonetic replacement
	Filler      bool
	Emoji       bool
	Numbers     bool // multi-word spoken numbers and years as digits (English only)
	Commands    bool // spoken punctuation and layout; last, as fillers' tidy-up joins lines
	// Lang selects language-specific rules: "" defaults to "en" (backwards-compatible),
	// "auto" runs DetectLanguage(text), or any of the 24 routed EU ISO-639-1 codes.
	Lang string
	// BigramCost optionally provides -ln(P(next|prev)) from hextm for English
	// Tier 2 spoken punctuation disambiguation. Nil skips LM collocation lookup.
	BigramCost func(prev, next string) (float64, bool)
}

// Cleanup applies custom words, phonetic known words, filler removal,
// spacing repair, number formatting, spoken emoji, then spoken commands.
func Cleanup(text string, o Options) string {
	text = norm.NFC.String(text)
	lang := "en"
	if o.Lang != "" {
		lang = ResolveLanguage(o.Lang, text)
	}
	if len(o.Words) > 0 {
		text = ApplyCustomWords(text, o.Words)
	}
	if o.Phonetic != nil && lang == "en" {
		var fixes []phonetic.Fix
		text, fixes = o.Phonetic.Apply(text)
		if o.OnFix != nil {
			for _, f := range fixes {
				o.OnFix(f)
			}
		}
	} else if o.IPAPhonetic != nil && lang != "en" && lang != "unknown" {
		var fixes []ipa.Fix
		text, fixes = o.IPAPhonetic.Apply(text)
		if o.OnFix != nil {
			for _, f := range fixes {
				o.OnFix(phonetic.Fix{
					From:     f.From,
					To:       f.To,
					Start:    f.Start,
					End:      f.End,
					Distance: f.Distance,
				})
			}
		}
	}
	if o.Filler {
		text = tidyAfterFillers(RemoveFillersForLang(text, lang))
	}
	if lang == "en" {
		text = RespaceJoins(text, o.Words)
		if o.Numbers {
			text = FormatNumbers(text)
		}
	}
	if o.Emoji {
		text = ApplyEmojiForLang(text, lang)
	}
	if o.Commands {
		text = ApplyCommandsWithOptions(text, lang, o.BigramCost)
	}
	return strings.TrimSpace(multiSpace.ReplaceAllString(text, " "))
}

// SnippetMatch returns the exact snippet when text starts with a snippet
// keyword followed by at most two more words; longer dictation is never
// replaced by a snippet. Normalizes both text and keywords to Unicode NFC.
func SnippetMatch(text string, snippets map[string]string) (string, bool) {
	stripped := strings.TrimSpace(norm.NFC.String(text))
	low := strings.ToLower(stripped)
	normSnips := make(map[string]string, len(snippets))
	for kw, exp := range snippets {
		normSnips[norm.NFC.String(kw)] = exp
	}
	for _, kw := range SortedKeys(normSnips) {
		k := strings.ToLower(strings.TrimSpace(kw))
		if k == "" || !strings.HasPrefix(low, k) {
			continue
		}
		tail := low[len(k):]
		if tail != "" {
			r, _ := utf8.DecodeRuneInString(tail)
			if isWordRune(r) {
				continue
			}
		}
		rest := strings.TrimSpace(strings.TrimLeft(tail, ".,!?;:。！？，、؛؟"))
		if len(strings.Fields(rest)) <= 2 {
			return normSnips[kw], true
		}
	}
	return "", false
}
