package text

import (
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// Spoken commands turn punctuation and layout said as words into symbols:
// "hello comma how are you question mark" -> "Hello, how are you?".
// The recognizer punctuates on its own, so colliding recognizer punctuation
// around a command yields to the command. "literal <cmd>" consumes "literal"
// and keeps the words verbatim; "the word <cmd>" keeps "the word <cmd>" literal.
//
// English spoken commands are organized into 3 disambiguation tiers:
//   - Tier 1 (unambiguous explicit / multi-word commands): execute unless escaped
//     or preceded fluently by an article ("a/an/the" for non-opening symbols).
//   - Tier 2 (ambiguous single words: period, comma, colon, hyphen, dash):
//     guarded by syntactic/lexical frames, Parakeet boundary cues, and optional
//     hextm bigram collocation priors.
//   - Tier 3 (paired bare "quote"): converts to “ ... ” only when paired with a
//     matching closer later in the utterance and outside nominal/verb frames.

type commandKind int

const (
	closing commandKind = iota // attaches to the word before: , . ? ! : ; … ) ] } ” *
	opening                    // attaches to the word after: ( [ { “ @ #
	newline                    // line/paragraph break: \n \n\n
	tight                      // attaches tightly on both sides: / \ - –
	spaced                     // spaced on both sides: — - &
)

type commandTier int

const (
	tier1Explicit commandTier = iota
	tier2Contextual
)

type command struct {
	words []string // lowercase, as recognized
	out   string
	kind  commandKind
	ends  bool // ends a sentence: the next word is capitalized
	tier  commandTier
}

// enExtendedCommands is the canonical English spoken-command list, ordered
// longest-first so multi-word phrases always win over single-word commands.
var enExtendedCommands = []command{
	{[]string{"open", "curly", "brace"}, "{", opening, false, tier1Explicit},
	{[]string{"close", "curly", "brace"}, "}", closing, false, tier1Explicit},
	{[]string{"end", "curly", "brace"}, "}", closing, false, tier1Explicit},
	{[]string{"dot", "dot", "dot"}, "…", closing, false, tier1Explicit},
	{[]string{"exclamation", "point"}, "!", closing, true, tier1Explicit},
	{[]string{"exclamation", "mark"}, "!", closing, true, tier1Explicit},
	{[]string{"question", "mark"}, "?", closing, true, tier1Explicit},
	{[]string{"new", "paragraph"}, "\n\n", newline, true, tier1Explicit},
	{[]string{"new", "line"}, "\n", newline, true, tier1Explicit},
	{[]string{"newline"}, "\n", newline, true, tier1Explicit},
	{[]string{"full", "stop"}, ".", closing, true, tier1Explicit},
	{[]string{"semi", "colon"}, ";", closing, false, tier1Explicit},
	{[]string{"semicolon"}, ";", closing, false, tier1Explicit},
	{[]string{"open", "parenthesis"}, "(", opening, false, tier1Explicit},
	{[]string{"open", "paren"}, "(", opening, false, tier1Explicit},
	{[]string{"begin", "parenthesis"}, "(", opening, false, tier1Explicit},
	{[]string{"begin", "paren"}, "(", opening, false, tier1Explicit},
	{[]string{"close", "parenthesis"}, ")", closing, false, tier1Explicit},
	{[]string{"close", "paren"}, ")", closing, false, tier1Explicit},
	{[]string{"end", "parenthesis"}, ")", closing, false, tier1Explicit},
	{[]string{"end", "paren"}, ")", closing, false, tier1Explicit},
	{[]string{"open", "bracket"}, "[", opening, false, tier1Explicit},
	{[]string{"begin", "bracket"}, "[", opening, false, tier1Explicit},
	{[]string{"close", "bracket"}, "]", closing, false, tier1Explicit},
	{[]string{"end", "bracket"}, "]", closing, false, tier1Explicit},
	{[]string{"open", "brace"}, "{", opening, false, tier1Explicit},
	{[]string{"close", "brace"}, "}", closing, false, tier1Explicit},
	{[]string{"end", "brace"}, "}", closing, false, tier1Explicit},
	{[]string{"open", "quote"}, "“", opening, false, tier1Explicit},
	{[]string{"begin", "quote"}, "“", opening, false, tier1Explicit},
	{[]string{"close", "quote"}, "”", closing, false, tier1Explicit},
	{[]string{"end", "quote"}, "”", closing, false, tier1Explicit},
	{[]string{"unquote"}, "”", closing, false, tier1Explicit},
	{[]string{"forward", "slash"}, "/", tight, false, tier1Explicit},
	{[]string{"back", "slash"}, `\`, tight, false, tier1Explicit},
	{[]string{"backslash"}, `\`, tight, false, tier1Explicit},
	{[]string{"em", "dash"}, "—", spaced, false, tier1Explicit},
	{[]string{"en", "dash"}, "–", tight, false, tier1Explicit},
	{[]string{"at", "sign"}, "@", opening, false, tier1Explicit},
	{[]string{"pound", "sign"}, "#", opening, false, tier1Explicit},
	{[]string{"hashtag"}, "#", opening, false, tier1Explicit},
	{[]string{"ellipsis"}, "…", closing, false, tier1Explicit},
	{[]string{"ampersand"}, "&", spaced, false, tier1Explicit},
	{[]string{"asterisk"}, "*", closing, false, tier1Explicit},
	// Tier 2: ambiguous single-word English punctuation commands
	{[]string{"period"}, ".", closing, true, tier2Contextual},
	{[]string{"comma"}, ",", closing, false, tier2Contextual},
	{[]string{"colon"}, ":", closing, false, tier2Contextual},
	{[]string{"hyphen"}, "-", tight, false, tier2Contextual},
	{[]string{"dash"}, "-", spaced, false, tier2Contextual},
}

// modelPunct is punctuation the recognizer adds around a command word.
const modelPunct = ",.;:!?，。！？；：、،؛؟\u037E"
const sentenceEndPunct = ".!?。！？؟\u037E"
const clauseOnlyPunct = ",;:，；：、،؛"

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

// --- English Tier 2 & Tier 3 Syntactic / Lexical Disambiguation Tables ---

var enArticles = map[string]bool{
	"a": true, "an": true, "the": true,
}

var enClauseStarters = map[string]bool{
	"a": true, "after": true, "although": true, "an": true, "and": true, "are": true, "as": true,
	"at": true, "because": true, "before": true, "but": true, "for": true, "from": true, "he": true,
	"however": true, "i": true, "if": true, "in": true, "is": true, "it": true, "on": true, "or": true,
	"she": true, "so": true, "that": true, "the": true, "then": true, "they": true, "this": true,
	"to": true, "was": true, "we": true, "were": true, "when": true, "where": true, "while": true,
	"you": true,
}

var enPeriodLiteralBefore = map[string]bool{
	"a": true, "an": true, "the": true, "this": true, "that": true, "these": true, "those": true,
	"my": true, "your": true, "his": true, "her": true, "its": true, "our": true, "their": true,
	"one": true, "two": true, "three": true, "four": true, "five": true, "six": true, "seven": true,
	"eight": true, "nine": true, "ten": true, "first": true, "second": true, "third": true, "fourth": true,
	"fifth": true, "sixth": true, "seventh": true, "eighth": true, "ninth": true, "tenth": true,
	"last": true, "next": true, "same": true, "whole": true, "entire": true, "full": true,
	"brief": true, "short": true, "long": true, "extended": true, "grace": true, "trial": true,
	"waiting": true, "probation": true, "probationary": true, "billing": true, "pay": true, "notice": true,
	"cooling": true, "gestation": true, "incubation": true, "recovery": true, "transition": true,
	"transitional": true, "vesting": true, "lockup": true, "holding": true, "review": true,
	"enrollment": true, "comment": true, "quiet": true, "blackout": true, "retention": true,
	"warranty": true, "return": true, "refund": true, "time": true, "study": true, "class": true,
	"lunch": true, "free": true, "homeroom": true, "heavy": true, "late": true, "missed": true,
	"irregular": true, "monthly": true, "menstrual": true, "historical": true, "medieval": true,
	"victorian": true, "modern": true, "classical": true, "jurassic": true, "cretaceous": true,
	"triassic": true, "paleozoic": true, "stone": true, "bronze": true, "iron": true, "ice": true,
	"dark": true, "golden": true, "renaissance": true, "baroque": true, "romantic": true, "colonial": true,
	"postwar": true, "war": true, "interwar": true, "recession": true, "growth": true, "peak": true,
	"specific": true, "certain": true, "given": true, "particular": true, "definite": true,
	"indefinite": true, "fixed": true, "initial": true, "final": true, "current": true, "previous": true,
	"prior": true, "subsequent": true, "following": true, "corresponding": true, "reporting": true,
	"accounting": true, "fiscal": true, "tax": true, "assessment": true, "evaluation": true,
	"testing": true, "training": true, "onboarding": true, "warmup": true, "cooldown": true,
	"sleep": true, "rest": true, "active": true, "inactive": true, "silent": true, "busy": true,
	"refractory": true, "dormant": true, "breeding": true, "mating": true, "nesting": true,
	"flowering": true, "growing": true, "harvest": true, "rainy": true, "dry": true, "wet": true,
	"cold": true, "warm": true, "hot": true, "winter": true, "summer": true, "spring": true,
	"autumn": true, "fall": true, "morning": true, "afternoon": true, "evening": true, "night": true,
	"daytime": true, "nighttime": true, "holiday": true, "vacation": true, "school": true,
	"exam": true, "recess": true, "budget": true, "audit": true, "contract": true, "lease": true,
	"rental": true, "loan": true, "credit": true, "payment": true, "payback": true, "repayment": true,
	"deferment": true, "forbearance": true, "amortization": true, "depreciation": true,
	"maintenance": true, "outage": true, "downtime": true, "uptime": true,
	"word": true, "every": true, "each": true, "any": true, "no": true, "some": true, "such": true,
	"another": true, "other": true, "different": true, "similar": true, "what": true, "which": true,
	"during": true, "over": true, "for": true, "per": true, "in": true, "within": true, "throughout": true,
	"beyond": true, "until": true,
	// Time-unit nouns ("30 day period", "six month period", "two year period")
	"second's": true, "minute": true, "hour": true, "day": true, "week": true, "month": true,
	"year": true, "decade": true, "century": true, "quarter": true, "semester": true, "term": true,
}

var enPeriodLiteralAfter = map[string]bool{
	"of": true, "in": true, "between": true, "from": true, "to": true, "for": true, "during": true,
	"after": true, "before": true, "when": true, "where": true, "that": true, "which": true,
	"ended": true, "ends": true, "ending": true, "began": true, "begins": true, "beginning": true,
	"started": true, "starts": true, "starting": true, "lasted": true, "lasts": true, "lasting": true,
	"was": true, "is": true, "were": true, "are": true, "will": true, "has": true, "had": true,
	"can": true, "may": true, "might": true, "should": true, "would": true, "could": true,
	"pain": true, "cramps": true, "cycle": true, "piece": true, "drama": true, "film": true,
	"costume": true, "furniture": true, "style": true, "table": true, "system": true, "poverty": true,
	"products": true, "care": true, "tracker": true, "symptoms": true, "blood": true, "flow": true,
}

var enCommaLiteralBefore = map[string]bool{
	"a": true, "an": true, "the": true, "this": true, "that": true, "one": true, "no": true,
	"any": true, "every": true, "each": true, "another": true, "oxford": true, "serial": true,
	"decimal": true, "inverted": true, "missing": true, "extra": true, "trailing": true,
	"leading": true, "floating": true, "optional": true, "wrong": true, "single": true,
	"double": true, "word": true, "called": true, "named": true,
}

var enCommaLiteralAfter = map[string]bool{
	"splice": true, "splices": true, "separated": true, "delimited": true, "rule": true,
	"rules": true, "usage": true, "mistake": true, "error": true, "butterfly": true,
	"shape": true, "shaped": true,
}

var enColonLiteralBefore = map[string]bool{
	"a": true, "an": true, "the": true, "my": true, "your": true, "his": true, "her": true,
	"its": true, "our": true, "their": true, "this": true, "that": true, "no": true, "any": true,
	"every": true, "each": true, "another": true, "upper": true, "lower": true, "ascending": true,
	"descending": true, "transverse": true, "sigmoid": true, "distal": true, "proximal": true,
	"spastic": true, "irritable": true, "inflamed": true, "ruptured": true, "perforated": true,
	"blocked": true, "healthy": true, "human": true, "entire": true, "whole": true, "double": true,
	"single": true, "semi": true, "missing": true, "extra": true, "word": true,
	"in": true, "of": true, "on": true, "near": true, "from": true,
}

var enColonLiteralAfter = map[string]bool{
	"cancer": true, "cancers": true, "carcinoma": true, "polyps": true, "polyp": true,
	"surgery": true, "screening": true, "screenings": true, "cleanse": true, "cleansing": true,
	"health": true, "disease": true, "infection": true, "inflammation": true, "wall": true,
	"lining": true, "tumor": true, "tumors": true, "biopsy": true, "exam": true, "check": true,
	"specialist": true, "doctor": true, "resection": true, "obstruction": true, "perforation": true,
	"bleeding": true, "pain": true, "issues": true, "problems": true, "rectum": true, "panama": true,
	"rule": true, "rules": true, "usage": true,
}

var enHyphenLiteralBefore = map[string]bool{
	"a": true, "an": true, "the": true, "this": true, "that": true, "my": true, "your": true,
	"one": true, "no": true, "any": true, "every": true, "each": true, "another": true,
	"extra": true, "missing": true, "double": true, "single": true, "soft": true, "hard": true,
	"nonbreaking": true, "optional": true, "word": true,
}

var enHyphenLiteralAfter = map[string]bool{
	"rule": true, "rules": true, "usage": true, "between": true, "goes": true, "belongs": true,
}

var enDashLiteralBefore = map[string]bool{
	"a": true, "an": true, "the": true, "this": true, "that": true, "my": true, "your": true,
	"his": true, "her": true, "our": true, "their": true, "one": true, "no": true, "any": true,
	"mad": true, "final": true, "quick": true, "short": true, "long": true, "sprinting": true,
	"meter": true, "yard": true, "yarder": true, "door": true, "geometry": true, "rainbow": true,
	"dine": true, "and": true, "to": true, "will": true, "would": true, "can": true, "could": true,
	"should": true, "must": true, "might": true, "may": true, "did": true, "do": true, "does": true,
	"don't": true, "didn't": true, "won't": true, "i": true, "you": true, "we": true, "they": true,
	"he": true, "she": true, "in": true, "on": true, "onto": true, "off": true, "from": true,
	"over": true, "under": true, "behind": true, "above": true, "below": true, "of": true,
	"with": true, "without": true, "for": true, "like": true, "word": true, "morse": true,
	"dot": true, "slap": true, "em": true, "en": true,
}

var enDashLiteralAfter = map[string]bool{
	"of": true, "cam": true, "cams": true, "camera": true, "board": true, "boards": true,
	"light": true, "lights": true, "off": true, "out": true, "in": true, "into": true,
	"back": true, "away": true, "over": true, "through": true, "across": true, "down": true,
	"up": true, "around": true, "past": true, "toward": true, "towards": true, "home": true,
	"for": true, "to": true, "hopes": true, "dreams": true, "my": true, "your": true,
	"his": true, "her": true, "their": true, "our": true,
}

var enQuoteOpenBlockedBefore = map[string]bool{
	"a": true, "an": true, "the": true, "this": true, "that": true, "these": true, "those": true,
	"my": true, "your": true, "his": true, "her": true, "its": true, "our": true, "their": true,
	"one": true, "two": true, "three": true, "another": true, "other": true, "each": true,
	"every": true, "any": true, "some": true, "no": true, "same": true, "next": true, "last": true,
	"first": true, "second": true, "third": true, "new": true, "old": true, "good": true,
	"great": true, "best": true, "exact": true, "actual": true, "real": true, "favorite": true,
	"famous": true, "direct": true, "full": true, "short": true, "long": true, "pull": true,
	"block": true, "single": true, "double": true, "smart": true, "curly": true, "price": true,
	"insurance": true, "repair": true, "shipping": true, "written": true, "verbal": true,
	"formal": true, "rough": true, "initial": true, "final": true, "contractor": true,
	"opening": true, "closing": true, "open": true, "close": true, "end": true, "begin": true,
	"word": true,
	// Verb / infinitive / auxiliary frames ("to quote", "don't quote", "I quote", "can you quote")
	"to": true, "don't": true, "didn't": true, "doesn't": true, "won't": true, "can't": true,
	"cannot": true, "couldn't": true, "shouldn't": true, "wouldn't": true, "never": true,
	"always": true, "often": true, "will": true, "would": true, "can": true, "could": true,
	"should": true, "must": true, "might": true, "may": true, "did": true, "do": true, "does": true,
	"i": true, "you": true, "we": true, "they": true, "he": true, "she": true, "please": true,
}

var enQuoteOpenBlockedAfter = map[string]bool{
	"unquote": true, "marks": true, "mark": true, "tweet": true, "tweets": true,
	"price": true, "prices": true, "estimate": true, "estimates": true, "number": true,
	"request": true, "requests": true, "from": true, "me": true, "him": true, "her": true,
	"us": true, "them": true, "directly": true, "verbatim": true, "accurately": true,
	"of": true, "for": true,
}

var enQuoteSpeechIntroducers = map[string]bool{
	"said": true, "says": true, "say": true, "saying": true, "asked": true, "asks": true,
	"wrote": true, "writes": true, "write": true, "replied": true, "answered": true,
	"whispered": true, "shouted": true, "yelled": true, "called": true, "means": true,
	"reads": true, "read": true, "titled": true, "labeled": true, "named": true,
	"is": true, "was": true, "were": true, "are": true, "be": true, "hi": true, "hey": true,
	"hello": true, "like": true, "literally": true, "just": true, "simply": true,
}

var enQuoteCloseBlockedBefore = map[string]bool{
	"a": true, "an": true, "the": true, "my": true, "your": true, "his": true, "her": true,
	"its": true, "our": true, "their": true, "this": true, "that": true, "these": true,
	"those": true, "another": true, "each": true, "every": true, "any": true, "some": true,
	"no": true, "to": true, "don't": true, "didn't": true, "won't": true, "can't": true,
	"price": true, "insurance": true, "repair": true, "shipping": true, "favorite": true,
	"famous": true, "direct": true, "word": true, "block": true, "pull": true,
	"single": true, "double": true, "open": true, "opening": true, "close": true,
	"closing": true, "end": true, "begin": true,
}

var enQuoteCloseBlockedAfter = map[string]bool{
	"marks": true, "mark": true, "tweet": true, "tweets": true, "price": true, "prices": true,
	"estimate": true, "number": true, "request": true, "unquote": true,
}

func isOrdinalToken(w string) bool {
	if len(w) < 3 {
		return false
	}
	suf := w[len(w)-2:]
	if suf != "st" && suf != "nd" && suf != "rd" && suf != "th" {
		return false
	}
	for i := 0; i < len(w)-2; i++ {
		if w[i] < '0' || w[i] > '9' {
			return false
		}
	}
	return true
}

func hasAnyPunct(s, set string) bool {
	return strings.ContainsAny(s, set)
}

func isLiteralWordEscape(s string, spans [][]int, i int) bool {
	// Checks if spans[i-2..i-1] are "the word" (fluently connected).
	if i < 2 {
		return false
	}
	if !strings.EqualFold(s[spans[i-2][0]:spans[i-2][1]], "the") ||
		!strings.EqualFold(s[spans[i-1][0]:spans[i-1][1]], "word") {
		return false
	}
	if strings.Trim(s[spans[i-2][1]:spans[i-1][0]], " ") != "" {
		return false
	}
	if hasAnyPunct(s[spans[i-1][1]:spans[i][0]], modelPunct) {
		return false
	}
	return true
}

// shouldFireEnglishCommand decides whether a matched English command at span i
// should execute as punctuation/layout or remain literal prose.
func shouldFireEnglishCommand(
	s string,
	spans [][]int,
	i int,
	c command,
	n int,
	cmds []command,
	bigramCost func(prev, next string) (float64, bool),
) bool {
	if isLiteralWordEscape(s, spans, i) {
		return false
	}

	var prevWord, nextWord string
	var gapBefore, gapAfter string
	hasPunctBefore := false
	hasPunctAfter := false
	if i > 0 {
		prevWord = strings.ToLower(s[spans[i-1][0]:spans[i-1][1]])
		gapBefore = s[spans[i-1][1]:spans[i][0]]
		hasPunctBefore = hasAnyPunct(gapBefore, modelPunct)
	}
	endIdx := i + n
	if endIdx < len(spans) {
		nextWord = strings.ToLower(s[spans[endIdx][0]:spans[endIdx][1]])
		gapAfter = s[spans[endIdx-1][1]:spans[endIdx][0]]
		hasPunctAfter = hasAnyPunct(gapAfter, modelPunct)
	} else {
		gapAfter = s[spans[endIdx-1][1]:]
		hasPunctAfter = hasAnyPunct(gapAfter, modelPunct)
	}

	// Tier 1 explicit commands:
	// - Never convert "quote unquote" idiom into "quote”"
	// - Guard non-delimiter symbols directly after fluent articles ("put an asterisk",
	//   "add a hashtag", "use a semicolon", "put a question mark", "type an at sign").
	if c.tier == tier1Explicit {
		if len(c.words) == 1 && c.words[0] == "unquote" && i > 0 && !hasPunctBefore && prevWord == "quote" {
			return false
		}
		isOpenDelim := c.kind == opening && (c.out == "(" || c.out == "[" || c.out == "{" || c.out == "“")
		if !isOpenDelim && i > 0 && !hasPunctBefore && enArticles[prevWord] {
			return false
		}
		return true
	}

	// Tier 2 contextual single-word commands ("period", "comma", "colon", "hyphen", "dash")
	word := c.words[0]
	isStart := i == 0
	isEnd := endIdx == len(spans)

	// Standalone single-word utterance ("period", "comma", "colon", "hyphen", "dash") -> command
	if len(spans) == 1 {
		return true
	}

	// Check if immediately followed by a Tier 1 command (e.g. "period new paragraph")
	nextIsExplicitCmd := false
	if endIdx < len(spans) {
		if nc, _ := matchCommandIn(s, spans, endIdx, cmds); len(nc.words) > 0 && nc.tier == tier1Explicit {
			nextIsExplicitCmd = true
		}
	}

	// Optional zero-copy hextm bigram collocation check (Signal 3)
	isStrongLeftCollocation := func() bool {
		if bigramCost == nil || i == 0 || hasPunctBefore {
			return false
		}
		if cost, ok := bigramCost(prevWord, word); ok && cost <= 6.0 {
			return true
		}
		return false
	}
	isStrongRightCollocation := func() bool {
		if bigramCost == nil || isEnd || hasPunctAfter || enClauseStarters[nextWord] {
			return false
		}
		if cost, ok := bigramCost(word, nextWord); ok && cost <= 5.5 {
			return true
		}
		return false
	}

	switch word {
	case "period":
		if i > 0 && !hasPunctBefore {
			if enPeriodLiteralBefore[prevWord] || isOrdinalToken(prevWord) {
				return false
			}
			if isStrongLeftCollocation() {
				return false
			}
		}
		if !isEnd && !hasPunctAfter && !nextIsExplicitCmd {
			if enPeriodLiteralAfter[nextWord] || isStrongRightCollocation() {
				return false
			}
		}
		if isStart && !hasPunctAfter && !nextIsExplicitCmd {
			return false
		}
		return true

	case "comma":
		if i > 0 && !hasPunctBefore {
			if enCommaLiteralBefore[prevWord] || isStrongLeftCollocation() {
				return false
			}
		}
		if !isEnd && !hasPunctAfter && !nextIsExplicitCmd {
			if enCommaLiteralAfter[nextWord] || isStrongRightCollocation() {
				return false
			}
		}
		if isStart && !hasPunctAfter && !nextIsExplicitCmd {
			return false
		}
		return true

	case "colon":
		if i > 0 && !hasPunctBefore {
			if enColonLiteralBefore[prevWord] || isStrongLeftCollocation() {
				return false
			}
		}
		if !isEnd && !hasPunctAfter && !nextIsExplicitCmd {
			if enColonLiteralAfter[nextWord] || isStrongRightCollocation() {
				return false
			}
		}
		if isStart && !hasPunctAfter && !nextIsExplicitCmd {
			return false
		}
		return true

	case "hyphen":
		inHyphenChain := i >= 2 && strings.EqualFold(s[spans[i-2][0]:spans[i-2][1]], "hyphen")
		if !inHyphenChain && i > 0 && !hasPunctBefore && enHyphenLiteralBefore[prevWord] {
			return false
		}
		if !isEnd && !hasPunctAfter && enHyphenLiteralAfter[nextWord] {
			return false
		}
		if isStart || isEnd {
			return false
		}
		return true

	case "dash":
		if i > 0 && !hasPunctBefore {
			if enDashLiteralBefore[prevWord] || isStrongLeftCollocation() {
				return false
			}
		}
		if !isEnd && !hasPunctAfter {
			if enDashLiteralAfter[nextWord] || isStrongRightCollocation() {
				return false
			}
		}
		if isStart || (isEnd && !hasPunctBefore) {
			return false
		}
		return true
	}

	return true
}

type bareQuoteRole int

const (
	bareQuoteNone bareQuoteRole = iota
	bareQuoteOpen
	bareQuoteClose
)

// resolveEnglishBareQuotes performs a linear pre-scan over English spans to pair
// bare spoken "quote ... quote" (and cross-pair with explicit open/close quote)
// while keeping nominal/verb/idiom uses ("a quote", "price quote", "don't quote me",
// "quote unquote") strictly literal.
func resolveEnglishBareQuotes(s string, spans [][]int, cmds []command, literalWords []string) map[int]bareQuoteRole {
	type qEvent struct {
		idx      int
		isBare   bool
		isOpen   bool
		isClose  bool
		isNewPar bool
	}

	// Track which span indices are consumed by explicit escapes or multi-word commands
	var events []qEvent
	for i := 0; i < len(spans); {
		// Check "literal <cmd>" or "literal quote"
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
				nextIdx := i + len(literalWords)
				if _, m := matchCommandIn(s, spans, nextIdx, cmds); m > 0 {
					i = nextIdx + m
					continue
				}
				if strings.EqualFold(s[spans[nextIdx][0]:spans[nextIdx][1]], "quote") {
					i = nextIdx + 1
					continue
				}
			}
		}

		// Explicit command?
		if c, m := matchCommandIn(s, spans, i, cmds); m > 0 {
			if c.out == "“" {
				events = append(events, qEvent{idx: i, isOpen: true})
			} else if c.out == "”" {
				events = append(events, qEvent{idx: i, isClose: true})
			} else if c.out == "\n\n" {
				events = append(events, qEvent{idx: i, isNewPar: true})
			}
			i += m
			continue
		}

		// Bare "quote" (not hyphenated, not preceded by "the word")
		sp := spans[i]
		if strings.EqualFold(s[sp[0]:sp[1]], "quote") &&
			!strings.HasSuffix(s[:sp[0]], "-") &&
			!strings.HasPrefix(s[sp[1]:], "-") &&
			!isLiteralWordEscape(s, spans, i) {
			events = append(events, qEvent{idx: i, isBare: true})
		}
		i++
	}

	if len(events) == 0 {
		return nil
	}

	canOpenBare := func(idx int) bool {
		if idx+1 >= len(spans) {
			return false
		}
		nextWord := strings.ToLower(s[spans[idx+1][0]:spans[idx+1][1]])
		// Never open immediately before "unquote", "quote", "close quote", "end quote"
		if nextWord == "unquote" || nextWord == "quote" {
			return false
		}
		if idx+2 < len(spans) && (nextWord == "close" || nextWord == "end") &&
			strings.EqualFold(s[spans[idx+2][0]:spans[idx+2][1]], "quote") {
			return false
		}
		var prevWord string
		hasPunctBefore := false
		if idx > 0 {
			prevWord = strings.ToLower(s[spans[idx-1][0]:spans[idx-1][1]])
			hasPunctBefore = hasAnyPunct(s[spans[idx-1][1]:spans[idx][0]], modelPunct)
		}
		hasPunctAfter := hasAnyPunct(s[spans[idx][1]:spans[idx+1][0]], modelPunct)

		if idx > 0 && !hasPunctBefore && enQuoteOpenBlockedBefore[prevWord] {
			return false
		}
		if !hasPunctAfter && enQuoteOpenBlockedAfter[nextWord] {
			// Allow "He said quote from now on quote" after explicit speech introducers
			// (except "unquote" which is always blocked above, and nominal "quote marks"/"quote price").
			if nextWord == "from" || nextWord == "for" || nextWord == "of" || nextWord == "me" ||
				nextWord == "him" || nextWord == "her" || nextWord == "us" || nextWord == "them" {
				if idx == 0 || !enQuoteSpeechIntroducers[prevWord] {
					return false
				}
			} else {
				return false
			}
		}
		return true
	}

	canCloseBare := func(idx int) bool {
		if idx == 0 {
			return false
		}
		prevWord := strings.ToLower(s[spans[idx-1][0]:spans[idx-1][1]])
		hasPunctBefore := hasAnyPunct(s[spans[idx-1][1]:spans[idx][0]], modelPunct)
		if !hasPunctBefore && enQuoteCloseBlockedBefore[prevWord] {
			return false
		}
		if idx+1 < len(spans) {
			nextWord := strings.ToLower(s[spans[idx+1][0]:spans[idx+1][1]])
			hasPunctAfter := hasAnyPunct(s[spans[idx][1]:spans[idx+1][0]], modelPunct)
			if !hasPunctAfter && enQuoteCloseBlockedAfter[nextWord] {
				return false
			}
		}
		return true
	}

	roles := map[int]bareQuoteRole{}
	openDepth := 0
	for ei, ev := range events {
		if ev.isNewPar {
			openDepth = 0
			continue
		}
		if ev.isOpen {
			openDepth++
			continue
		}
		if ev.isClose {
			if openDepth > 0 {
				openDepth--
			}
			continue
		}
		// Bare "quote"
		if openDepth > 0 {
			if canCloseBare(ev.idx) {
				roles[ev.idx] = bareQuoteClose
				openDepth--
			}
			continue
		}
		if !canOpenBare(ev.idx) {
			continue
		}
		// Look ahead for a valid closing partner within 60 words and same paragraph
		foundCloser := false
		for ej := ei + 1; ej < len(events); ej++ {
			cand := events[ej]
			if cand.isNewPar || cand.isOpen {
				break
			}
			if cand.idx-ev.idx > 60 {
				break
			}
			if cand.idx <= ev.idx+1 {
				// Adjacent ("quote unquote" or "quote quote") -> never emit empty “”
				break
			}
			if cand.isClose {
				foundCloser = true
				break
			}
			if cand.isBare && canCloseBare(cand.idx) {
				foundCloser = true
				break
			}
		}
		if foundCloser {
			roles[ev.idx] = bareQuoteOpen
			openDepth++
		}
	}
	return roles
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
func ApplyCommands(s string) string { return ApplyCommandsWithOptions(s, "en", nil) }

// ApplyCommandsForLang replaces localized spoken punctuation and layout commands
// for the resolved language. For "unknown" (short ambiguous auto utterances),
// only unambiguous multi-word newline commands are matched.
func ApplyCommandsForLang(s, lang string) string {
	return ApplyCommandsWithOptions(s, lang, nil)
}

// ApplyCommandsWithOptions extends ApplyCommandsForLang with an optional bigram
// cost lookup (e.g. from hextm) used to disambiguate English Tier 2 punctuation words.
func ApplyCommandsWithOptions(s, lang string, bigramCost func(prev, next string) (float64, bool)) string {
	s = norm.NFC.String(s)
	if lang == "" {
		lang = "en"
	} else if lang == "auto" {
		lang = DetectLanguage(s)
	}

	bBundle := Multilingual()
	var cmds []command
	literalWord := ""
	isEnglish := false
	if lang == "unknown" {
		for _, spec := range bBundle.Commands {
			for _, item := range spec.Items {
				if item.kind == newline && len(item.words) >= 2 {
					cmds = append(cmds, item)
				}
			}
		}
	} else if lang == "en" {
		cmds = enExtendedCommands
		literalWord = "literal"
		isEnglish = true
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

	var bareQuotes map[int]bareQuoteRole
	if isEnglish {
		bareQuotes = resolveEnglishBareQuotes(s, spans, cmds, literalWords)
	}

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
				nextIdx := i + len(literalWords)
				if _, m := matchCommandIn(s, spans, nextIdx, cmds); m > 0 {
					literal, litLen, n = true, len(literalWords), m
				} else if isEnglish && strings.EqualFold(s[spans[nextIdx][0]:spans[nextIdx][1]], "quote") {
					literal, litLen, n = true, len(literalWords), 1
				}
			}
		}
		if !literal {
			c, n = matchCommandIn(s, spans, i, cmds)
			if n > 0 && isEnglish && !shouldFireEnglishCommand(s, spans, i, c, n, cmds, bigramCost) {
				c, n = command{}, 0
			}
			if n == 0 && bareQuotes != nil {
				switch bareQuotes[i] {
				case bareQuoteOpen:
					c, n = command{words: []string{"quote"}, out: "“", kind: opening, ends: false, tier: tier1Explicit}, 1
				case bareQuoteClose:
					c, n = command{words: []string{"quote"}, out: "”", kind: closing, ends: false, tier: tier1Explicit}, 1
				}
			}
		}
		if n == 0 || literal {
			first := i
			if literal {
				first = i + litLen
			}
			end := spans[first+max(n, 1)-1][1]
			gap := s[last:spans[i][0]]
			switch {
			case prev == int(newline) || prev == int(opening) || prev == int(tight):
				gap = strings.TrimLeft(gap, " ")
			case (prev == int(closing) || prev == int(spaced)) && !strings.HasPrefix(gap, " "):
				gap = " " + gap
			}
			b.WriteString(gap)
			b.WriteString(caseWordForLang(s[spans[first][0]:end], capNext, lowerNext, lang))
			last, prev, capNext, lowerNext = end, -1, false, false
			i = first + max(n, 1)
			continue
		}

		gap := s[last:spans[i][0]]
		end := spans[i+n-1][1]
		isClosingDelimiter := c.kind == closing && !strings.ContainsAny(c.out, modelPunct) && c.out != "…"

		switch c.kind {
		case opening:
			b.WriteString(gap)
			if out := b.String(); out != "" && !strings.HasSuffix(out, " ") && !strings.HasSuffix(out, "\n") &&
				!strings.HasSuffix(out, "(") && !strings.HasSuffix(out, "[") && !strings.HasSuffix(out, "{") && !strings.HasSuffix(out, "“") {
				b.WriteByte(' ')
			}
		case newline:
			trimmed := strings.TrimRight(b.String()+gap, " ")
			b.Reset()
			b.WriteString(trimmed)
		case tight:
			kept := strings.Map(func(r rune) rune {
				if strings.ContainsRune(modelPunct, r) {
					return -1
				}
				return r
			}, gap)
			trimmed := strings.TrimRight(b.String(), " ") + strings.TrimSpace(kept)
			b.Reset()
			b.WriteString(trimmed)
		case spaced:
			kept := strings.Map(func(r rune) rune {
				if strings.ContainsRune(modelPunct, r) {
					return -1
				}
				return r
			}, gap)
			trimmed := strings.TrimRight(b.String(), " ") + strings.TrimSpace(kept)
			b.Reset()
			b.WriteString(trimmed)
			if cur := b.String(); cur != "" && !strings.HasSuffix(cur, " ") && !strings.HasSuffix(cur, "\n") &&
				!strings.HasSuffix(cur, "(") && !strings.HasSuffix(cur, "[") && !strings.HasSuffix(cur, "{") && !strings.HasSuffix(cur, "“") {
				b.WriteByte(' ')
			}
		default: // closing
			if isClosingDelimiter {
				// Look ahead immediately after the closing delimiter for sentence punctuation
				nextAfterDelim := utf8.RuneError
				if end < len(s) {
					nextAfterDelim, _ = utf8.DecodeRuneInString(s[end:])
				}
				hasSentenceAfter := strings.ContainsRune(sentenceEndPunct, nextAfterDelim)
				// Strip colliding pause punctuation (, ; :) before closing quote/paren/bracket,
				// and drop a duplicate period before it when sentence punctuation also follows it;
				// preserve ? and ! (and lone .) inside quotes cleanly.
				kept := strings.Map(func(r rune) rune {
					if strings.ContainsRune(clauseOnlyPunct, r) {
						return -1
					}
					if r == '.' && hasSentenceAfter {
						return -1
					}
					return r
				}, gap)
				trimmed := strings.TrimRight(b.String(), " ") + strings.TrimSpace(kept)
				b.Reset()
				b.WriteString(trimmed)
			} else {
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
		}

		// Record whether the char immediately before a closing delimiter is already sentence-ending
		prevEndedSentence := false
		if isClosingDelimiter {
			if cur := b.String(); cur != "" {
				lastR, _ := utf8.DecodeLastRuneInString(cur)
				prevEndedSentence = strings.ContainsRune(sentenceEndPunct, lastR)
			}
		}

		b.WriteString(c.out)
		if isClosingDelimiter {
			// A closing bracket or quote keeps sentence punctuation after it ("(maybe)."),
			// except drop a redundant trailing '.' when the quote already ends with '.', '?', or '!'.
			after := end
			if prevEndedSentence && after < len(s) && s[after] == '.' {
				after++
			}
			last, prev, capNext, lowerNext = after, -1, false, false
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
		lowerNext = !c.ends && c.kind != opening && c.kind != tight && sentence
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
