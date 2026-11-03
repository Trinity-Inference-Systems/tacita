package text

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Spoken commands (polish.commands, off by default) turn punctuation and
// layout said as words into symbols: "hello comma how are you question
// mark" -> "Hello, how are you?". The recognizer punctuates on its own, so
// its punctuation right after a command, and right before a punctuation
// command, yields to the command. "literal" before a command keeps its
// words ("literal comma").

type commandKind int

const (
	closing commandKind = iota // attaches to the word before: , . ? ! : ; ) ”
	opening                    // attaches to the word after: ( “
	newline
)

type command struct {
	words []string // lowercase, as recognized
	out   string
	kind  commandKind
	ends  bool // ends a sentence: the next word is capitalized
}

// Longer commands first, so "new paragraph" is not read as "new" + text.
var commands = []command{
	{[]string{"exclamation", "point"}, "!", closing, true},
	{[]string{"exclamation", "mark"}, "!", closing, true},
	{[]string{"question", "mark"}, "?", closing, true},
	{[]string{"new", "paragraph"}, "\n\n", newline, true},
	{[]string{"new", "line"}, "\n", newline, true},
	{[]string{"newline"}, "\n", newline, true},
	{[]string{"full", "stop"}, ".", closing, true},
	{[]string{"semi", "colon"}, ";", closing, false},
	{[]string{"open", "parenthesis"}, "(", opening, false},
	{[]string{"open", "paren"}, "(", opening, false},
	{[]string{"close", "parenthesis"}, ")", closing, false},
	{[]string{"close", "paren"}, ")", closing, false},
	{[]string{"open", "quote"}, "“", opening, false},
	{[]string{"close", "quote"}, "”", closing, false},
	{[]string{"end", "quote"}, "”", closing, false},
	{[]string{"unquote"}, "”", closing, false},
	{[]string{"semicolon"}, ";", closing, false},
	{[]string{"period"}, ".", closing, true},
	{[]string{"comma"}, ",", closing, false},
	{[]string{"colon"}, ":", closing, false},
}

// modelPunct is punctuation the recognizer adds around a command word.
const modelPunct = ",.;:!?"

// lowerAfterClause lists words the recognizer capitalizes only because it
// ended a sentence where the speaker said a mid-sentence command ("Hello
// comma. How are you"). Names are never in it, so they keep their capital.
var lowerAfterClause = map[string]bool{
	"a": true, "an": true, "and": true, "are": true, "as": true, "at": true, "be": true, "but": true,
	"can": true, "could": true, "did": true, "do": true, "does": true, "for": true, "from": true,
	"had": true, "has": true, "have": true, "he": true, "her": true, "here": true, "his": true,
	"how": true, "if": true, "in": true, "is": true, "it": true, "its": true, "it's": true, "let's": true,
	"my": true, "no": true, "not": true, "of": true, "on": true, "or": true, "our": true,
	"please": true, "she": true, "should": true, "so": true, "thanks": true, "thank": true, "that": true,
	"the": true, "their": true, "then": true, "there": true, "these": true, "they": true, "this": true,
	"those": true, "to": true, "was": true, "we": true, "were": true, "what": true, "when": true,
	"where": true, "which": true, "who": true, "why": true, "will": true, "with": true, "would": true,
	"yes": true, "you": true, "your": true,
}

// matchCommand returns the command spoken at word i and how many words it
// spans. Words of one command may be separated by spaces or a hyphen only,
// and a command hyphenated to a neighbor is part of a compound
// ("comma-separated").
func matchCommand(s string, spans [][]int, i int) (command, int) {
	for _, c := range commands {
		n := len(c.words)
		if i+n > len(spans) {
			continue
		}
		start, end := spans[i][0], spans[i+n-1][1]
		if strings.HasSuffix(s[:start], "-") || strings.HasPrefix(s[end:], "-") {
			continue
		}
		ok := true
		for k, w := range c.words {
			sp := spans[i+k]
			if !strings.EqualFold(s[sp[0]:sp[1]], w) {
				ok = false
				break
			}
			if k > 0 && strings.Trim(s[spans[i+k-1][1]:sp[0]], " -") != "" {
				ok = false
				break
			}
		}
		if ok {
			return c, n
		}
	}
	return command{}, 0
}

// ApplyCommands replaces spoken punctuation and layout commands.
func ApplyCommands(s string) string {
	spans := wordSpan.FindAllStringIndex(s, -1)
	var b strings.Builder
	b.Grow(len(s))
	last := 0
	prev := -1         // kind of the last command written; -1 after a word
	capNext := false   // a sentence ended before the next word
	lowerNext := false // the recognizer ended a sentence the speaker did not
	for i := 0; i < len(spans); {
		literal := false
		c, n := command{}, 0
		if strings.EqualFold(s[spans[i][0]:spans[i][1]], "literal") && i+1 < len(spans) {
			if _, m := matchCommand(s, spans, i+1); m > 0 {
				literal, n = true, m
			}
		}
		if !literal {
			c, n = matchCommand(s, spans, i)
		}
		if n == 0 || literal {
			first := i
			if literal {
				first = i + 1
			}
			end := spans[first+max(n, 1)-1][1]
			gap := s[last:spans[i][0]]
			switch {
			case prev == int(newline) || prev == int(opening):
				gap = strings.TrimLeft(gap, " ")
			case prev == int(closing) && !strings.HasPrefix(gap, " "):
				gap = " " + gap
			}
			b.WriteString(gap)
			b.WriteString(caseWord(s[spans[first][0]:end], capNext, lowerNext))
			last, prev, capNext, lowerNext = end, -1, false, false
			i = first + max(n, 1)
			continue
		}
		gap := s[last:spans[i][0]]
		switch c.kind {
		case opening:
			b.WriteString(gap)
			if out := b.String(); out != "" && !strings.HasSuffix(out, " ") && !strings.HasSuffix(out, "\n") {
				b.WriteByte(' ')
			}
		case newline:
			trimmed := strings.TrimRight(b.String()+gap, " ")
			b.Reset()
			b.WriteString(trimmed)
		default:
			// The recognizer's own punctuation before a punctuation command
			// yields to it ("Hello, comma" -> "Hello,").
			kept := strings.Map(func(r rune) rune {
				if strings.ContainsRune(modelPunct, r) {
					return -1
				}
				return r
			}, gap)
			trimmed := strings.TrimRight(b.String(), " ") + strings.TrimSpace(kept)
			b.Reset()
			b.WriteString(trimmed)
		}
		b.WriteString(c.out)
		end := spans[i+n-1][1]
		if c.kind == closing && !strings.ContainsAny(c.out, modelPunct) {
			// A closing bracket or quote keeps the sentence punctuation
			// after it ("(maybe)."), written like text after a word.
			last, prev, capNext, lowerNext = end, -1, false, false
			i += n
			continue
		}
		// The recognizer's punctuation after the command yields to it.
		after := end
		sentence := false
		for after < len(s) {
			r, size := utf8.DecodeRuneInString(s[after:])
			if r != ' ' && !strings.ContainsRune(modelPunct, r) {
				break
			}
			if strings.ContainsRune(".!?", r) {
				sentence = true
			}
			after += size
		}
		last, prev = after, int(c.kind)
		capNext = c.ends || (capNext && c.kind == opening)
		lowerNext = !c.ends && c.kind != opening && sentence
		i += n
	}
	b.WriteString(s[last:])
	out := strings.ReplaceAll(b.String(), " \n", "\n")
	for strings.Contains(out, "\n ") {
		out = strings.ReplaceAll(out, "\n ", "\n")
	}
	return multiSpace.ReplaceAllString(out, " ")
}

// caseWord capitalizes a word that starts a sentence, or lowercases a
// common word the recognizer capitalized after a sentence it ended itself.
func caseWord(w string, capNext, lowerNext bool) string {
	r, size := utf8.DecodeRuneInString(w)
	switch {
	case capNext && unicode.IsLower(r):
		return string(unicode.ToUpper(r)) + w[size:]
	case lowerNext && unicode.IsUpper(r) && lowerAfterClause[strings.ToLower(w)]:
		return string(unicode.ToLower(r)) + w[size:]
	}
	return w
}
