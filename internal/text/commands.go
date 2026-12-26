package text

import (
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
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
const modelPunct = ",.;:!?，。！？；：、،؛؟\u037E"
const sentenceEndPunct = ".!?。！？؟\u037E"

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

// German closed-class non-noun words safe to lowercase mid-sentence (protects
// German capitalized nouns from ever being erroneously lowercased!).
var deLowercaseNonNouns = map[string]bool{
	"aber": true, "als": true, "am": true, "an": true, "auch": true, "auf": true, "aus": true,
	"bei": true, "bitte": true, "da": true, "danke": true, "dann": true, "das": true, "dass": true,
	"dem": true, "den": true, "der": true, "des": true, "die": true, "dir": true, "doch": true,
	"dort": true, "du": true, "ein": true, "eine": true, "einem": true, "einen": true, "einer": true,
	"er": true, "es": true, "für": true, "gestern": true, "haben": true, "hat": true, "heute": true,
	"hier": true, "ich": true, "ihr": true, "im": true, "immer": true, "in": true, "ist": true,
	"ja": true, "jetzt": true, "kann": true, "können": true, "mit": true, "morgen": true, "muss": true,
	"müssen": true, "nach": true, "nein": true, "nicht": true, "noch": true, "nur": true, "oder": true,
	"schon": true, "sehr": true, "sie": true, "sind": true, "so": true, "soll": true, "sollen": true,
	"und": true, "unter": true, "von": true, "vor": true, "wann": true, "war": true, "warum": true,
	"was": true, "weil": true, "wenn": true, "wer": true, "werden": true, "wie": true, "wieder": true,
	"will": true, "wir": true, "wird": true, "wo": true, "wollen": true, "zu": true, "zum": true,
	"zur": true, "über": true,
}

// IsSafeLowercaseGerman reports whether a German word is a closed-class non-noun
// safe to lowercase mid-sentence (leaving nouns and proper names capitalized).
func IsSafeLowercaseGerman(word string) bool {
	return deLowercaseNonNouns[strings.ToLower(norm.NFC.String(word))]
}

var localizedLowerAfterClause = map[string]map[string]bool{
	"en": lowerAfterClause,
	"de": deLowercaseNonNouns,
	"fr": {"et": true, "ou": true, "mais": true, "comment": true, "pourquoi": true, "quand": true, "qui": true, "que": true, "quoi": true, "je": true, "tu": true, "il": true, "elle": true, "nous": true, "vous": true, "ils": true, "elles": true, "le": true, "la": true, "les": true, "un": true, "une": true, "des": true, "ce": true, "cette": true, "oui": true, "non": true, "merci": true, "pour": true, "avec": true, "dans": true, "sur": true, "pas": true, "ne": true},
	"es": {"y": true, "o": true, "pero": true, "cómo": true, "como": true, "qué": true, "que": true, "quién": true, "cuándo": true, "dónde": true, "por": true, "para": true, "con": true, "sin": true, "el": true, "la": true, "los": true, "las": true, "un": true, "una": true, "sí": true, "no": true, "gracias": true, "hola": true, "yo": true, "tú": true, "él": true, "ella": true, "nosotros": true, "en": true, "de": true, "es": true, "son": true},
	"it": {"e": true, "o": true, "ma": true, "come": true, "cosa": true, "chi": true, "quando": true, "dove": true, "perché": true, "il": true, "lo": true, "la": true, "i": true, "gli": true, "le": true, "un": true, "una": true, "sì": true, "no": true, "grazie": true, "per": true, "con": true, "in": true, "di": true, "che": true, "non": true, "io": true, "tu": true, "noi": true, "voi": true},
	"pt": {"e": true, "ou": true, "mas": true, "como": true, "que": true, "quem": true, "quando": true, "onde": true, "porque": true, "o": true, "a": true, "os": true, "as": true, "um": true, "uma": true, "sim": true, "não": true, "obrigado": true, "obrigada": true, "por": true, "para": true, "com": true, "em": true, "de": true, "eu": true, "você": true, "nós": true},
	"nl": {"en": true, "of": true, "maar": true, "hoe": true, "wat": true, "wie": true, "waar": true, "wanneer": true, "waarom": true, "ik": true, "jij": true, "je": true, "hij": true, "zij": true, "we": true, "wij": true, "de": true, "het": true, "een": true, "ja": true, "nee": true, "niet": true, "met": true, "voor": true, "van": true, "in": true, "op": true, "dat": true, "is": true, "zijn": true},
	"pl": {"i": true, "lub": true, "ale": true, "jak": true, "co": true, "kto": true, "gdzie": true, "kiedy": true, "dlaczego": true, "ja": true, "ty": true, "on": true, "ona": true, "my": true, "wy": true, "tak": true, "nie": true, "to": true, "że": true, "w": true, "na": true, "z": true, "do": true, "jest": true, "są": true, "dziękuję": true},
	"ru": {"и": true, "или": true, "но": true, "а": true, "как": true, "что": true, "кто": true, "где": true, "когда": true, "почему": true, "я": true, "ты": true, "он": true, "она": true, "мы": true, "вы": true, "они": true, "да": true, "нет": true, "не": true, "это": true, "в": true, "на": true, "с": true, "для": true, "спасибо": true},
	"uk": {"і": true, "та": true, "або": true, "але": true, "як": true, "що": true, "хто": true, "де": true, "коли": true, "чому": true, "я": true, "ти": true, "він": true, "вона": true, "ми": true, "ви": true, "вони": true, "так": true, "ні": true, "не": true, "це": true, "в": true, "у": true, "на": true, "з": true, "для": true, "дякую": true},
	"vi": {"và": true, "hoặc": true, "nhưng": true, "tôi": true, "bạn": true, "anh": true, "chị": true, "em": true, "là": true, "của": true, "trong": true, "với": true, "cho": true, "không": true, "có": true, "này": true, "đó": true, "khi": true, "vì": true, "nếu": true, "cảm": true},
	"el": {"και": true, "ή": true, "αλλά": true, "όμως": true, "εγώ": true, "εσύ": true, "αυτός": true, "αυτή": true, "εμείς": true, "εσείς": true, "είναι": true, "να": true, "θα": true, "με": true, "σε": true, "για": true, "από": true, "στο": true, "στη": true, "ότι": true, "πως": true, "ναι": true, "όχι": true, "δεν": true},
}

// matchCommandIn returns the command spoken at word i from cmds and how many
// words it spans. Words of one command may be separated by spaces or a hyphen
// only, and a command hyphenated to a neighbor is part of a compound.
func matchCommandIn(s string, spans [][]int, i int, cmds []command) (command, int) {
	for _, c := range cmds {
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

// ApplyCommands replaces spoken English punctuation and layout commands.
func ApplyCommands(s string) string { return ApplyCommandsForLang(s, "en") }

// ApplyCommandsForLang replaces localized spoken punctuation and layout commands
// for the resolved language. For "unknown" (short ambiguous auto utterances),
// only unambiguous multi-word newline commands are matched.
func ApplyCommandsForLang(s, lang string) string {
	s = norm.NFC.String(s)
	if lang == "" {
		lang = "en"
	} else if lang == "auto" {
		lang = DetectLanguage(s)
	}

	bBundle := Multilingual()
	var cmds []command
	literalWord := ""
	if lang == "unknown" {
		for _, spec := range bBundle.Commands {
			for _, item := range spec.Items {
				if item.kind == newline && len(item.words) >= 2 {
					cmds = append(cmds, item)
				}
			}
		}
	} else if spec, ok := bBundle.Commands[lang]; ok {
		cmds = spec.Items
		literalWord = spec.Literal
	} else {
		return s
	}
	if len(cmds) == 0 {
		return s
	}
	if lang == "zh" || lang == "ja" {
		return applyCJKCommands(s, cmds, literalWord)
	}

	literalWords := strings.Fields(literalWord)
	spans := wordSpan.FindAllStringIndex(s, -1)
	var b strings.Builder
	b.Grow(len(s))
	last := 0
	prev := -1         // kind of the last command written; -1 after a word
	capNext := false   // a sentence ended before the next word
	lowerNext := false // the recognizer ended a sentence the speaker did not
	for i := 0; i < len(spans); {
		literal := false
		litLen := 0
		c, n := command{}, 0
		if len(literalWords) > 0 && i+len(literalWords) < len(spans) {
			litOK := true
			for k, lw := range literalWords {
				sp := spans[i+k]
				if !strings.EqualFold(s[sp[0]:sp[1]], lw) {
					litOK = false
					break
				}
				if k > 0 && strings.Trim(s[spans[i+k-1][1]:sp[0]], " -") != "" {
					litOK = false
					break
				}
			}
			if litOK {
				if _, m := matchCommandIn(s, spans, i+len(literalWords), cmds); m > 0 {
					literal, litLen, n = true, len(literalWords), m
				}
			}
		}
		if !literal {
			c, n = matchCommandIn(s, spans, i, cmds)
		}
		if n == 0 || literal {
			first := i
			if literal {
				first = i + litLen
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
			b.WriteString(caseWordForLang(s[spans[first][0]:end], capNext, lowerNext, lang))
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
			if strings.ContainsRune(sentenceEndPunct, r) {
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

// applyCJKCommands replaces spoken punctuation/layout commands inside unspaced
// Chinese and Japanese dictation without requiring spaces around command tokens.
func applyCJKCommands(s string, cmds []command, literalWord string) string {
	type cjkCmd struct {
		phrase string
		cmd    command
	}
	var list []cjkCmd
	for _, c := range cmds {
		if len(c.words) == 1 && c.words[0] != "" {
			list = append(list, cjkCmd{phrase: c.words[0], cmd: c})
		}
	}
	sort.Slice(list, func(i, j int) bool {
		if len(list[i].phrase) != len(list[j].phrase) {
			return len(list[i].phrase) > len(list[j].phrase)
		}
		return list[i].phrase < list[j].phrase
	})

	trimTrailing := func(cur string, stripPunct bool) string {
		for cur != "" {
			r, sz := utf8.DecodeLastRuneInString(cur)
			if r == ' ' || (stripPunct && strings.ContainsRune(modelPunct, r)) {
				cur = cur[:len(cur)-sz]
			} else {
				break
			}
		}
		return cur
	}
	skipLeading := func(pos int, skipPunct bool) int {
		for pos < len(s) {
			r, sz := utf8.DecodeRuneInString(s[pos:])
			if r == ' ' || (skipPunct && strings.ContainsRune(modelPunct, r)) {
				pos += sz
			} else {
				break
			}
		}
		return pos
	}

	var b strings.Builder
	b.Grow(len(s))
	pos := 0
	for pos < len(s) {
		if literalWord != "" && strings.HasPrefix(s[pos:], literalWord) {
			afterLit := skipLeading(pos+len(literalWord), false)
			matchedLit := false
			for _, item := range list {
				if strings.HasPrefix(s[afterLit:], item.phrase) {
					b.WriteString(item.phrase)
					pos = afterLit + len(item.phrase)
					matchedLit = true
					break
				}
			}
			if matchedLit {
				continue
			}
		}
		matched := false
		for _, item := range list {
			if !strings.HasPrefix(s[pos:], item.phrase) {
				continue
			}
			c := item.cmd
			after := pos + len(item.phrase)
			switch c.kind {
			case opening:
				trimmed := trimTrailing(b.String(), false)
				b.Reset()
				b.WriteString(trimmed)
				b.WriteString(c.out)
				pos = skipLeading(after, false)
			case newline:
				trimmed := trimTrailing(b.String(), false)
				b.Reset()
				b.WriteString(trimmed)
				b.WriteString(c.out)
				pos = skipLeading(after, true)
			default:
				isBracket := !strings.ContainsAny(c.out, modelPunct)
				trimmed := trimTrailing(b.String(), !isBracket)
				b.Reset()
				b.WriteString(trimmed)
				b.WriteString(c.out)
				if isBracket {
					pos = after
				} else {
					pos = skipLeading(after, true)
				}
			}
			matched = true
			break
		}
		if !matched {
			r, sz := utf8.DecodeRuneInString(s[pos:])
			b.WriteRune(r)
			pos += sz
		}
	}
	out := strings.ReplaceAll(b.String(), " \n", "\n")
	for strings.Contains(out, "\n ") {
		out = strings.ReplaceAll(out, "\n ", "\n")
	}
	return multiSpace.ReplaceAllString(out, " ")
}

// caseWordForLang capitalizes a word that starts a sentence, or lowercases a
// common closed-class word the recognizer capitalized after a sentence it ended itself.
func caseWordForLang(w string, capNext, lowerNext bool, lang string) string {
	r, size := utf8.DecodeRuneInString(w)
	switch {
	case capNext && unicode.IsLower(r):
		return string(unicode.ToUpper(r)) + w[size:]
	case lowerNext && unicode.IsUpper(r):
		if table := localizedLowerAfterClause[lang]; table != nil && table[strings.ToLower(w)] {
			return string(unicode.ToLower(r)) + w[size:]
		}
	}
	return w
}
