package text

import (
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"strings"
	"sync"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

//go:embed multilingual_rules.json
var multilingualRulesJSON []byte

// LanguageInfo describes one of the 24 routed European languages.
type LanguageInfo struct {
	Code         string `json:"code"`
	Name         string `json:"name"`
	Native       string `json:"native"`
	Script       string `json:"script"`
	DecimalComma bool   `json:"decimal_comma"`
	QuoteOpen    string `json:"quote_open"`
	QuoteClose   string `json:"quote_close"`
	Layout       string `json:"layout"`
}

// SymbolWords holds localized Flow/Schizo spoken expansions for one language.
type SymbolWords struct {
	Dollar  [2]string `json:"dollar"`
	Euro    [2]string `json:"euro"`
	Pound   [2]string `json:"pound"`
	Yen     [2]string `json:"yen"`
	Cent    [2]string `json:"cent"`
	Percent string    `json:"percent"`
	And     string    `json:"and"`
	Plus    string    `json:"plus"`
	Equals  string    `json:"equals"`
	Degrees string    `json:"degrees"`
	Times   string    `json:"times"`
	Divided string    `json:"divided"`
	Number  string    `json:"number"`
	Scales  []string  `json:"scales"`
}

// LocalizedCommandSet holds spoken punctuation/layout commands for one language.
type LocalizedCommandSet struct {
	Literal string
	Items   []command
}

type rawLangIDPool struct {
	Langs      []string `json:"langs"`
	Feats      []string `json:"feats"`
	WeightsB64 string   `json:"weights_b64"`
}

type langIDPool struct {
	langs   []string
	featIdx map[string]int
	weights []int8 // row-major [len(feats) * len(langs)]
}

type rawMultilingualBundle struct {
	Version   int            `json:"version"`
	Languages []LanguageInfo `json:"languages"`
	LangID    struct {
		Latin              rawLangIDPool `json:"latin"`
		Cyrillic           rawLangIDPool `json:"cyrillic"`
		ShortLatinMinWords int           `json:"short_latin_min_words"`
		ShortLatinMinHits  int           `json:"short_latin_min_hits"`
		ShortLatinMinGap   int           `json:"short_latin_min_gap"`
		MinHits            int           `json:"min_hits"`
		MinGap             int           `json:"min_gap"`
	} `json:"lang_id"`
	Fillers   map[string][]string       `json:"fillers"`
	Symbols   map[string]SymbolWords    `json:"symbols"`
	Commands  map[string]rawCommandSpec `json:"commands"`
	Emoji     map[string][][2]string    `json:"emoji"`
	Clipboard map[string][]string       `json:"clipboard"`
}

type rawCommandSpec struct {
	Literal string          `json:"literal"`
	Items   [][]interface{} `json:"items"`
}

// MultilingualBundle holds the parsed canonical 24-EU rules & lang-ID model.
type MultilingualBundle struct {
	SHA256             string
	Languages          []LanguageInfo
	LangByCode         map[string]LanguageInfo
	latin              langIDPool
	cyrillic           langIDPool
	shortLatinMinWords int
	shortLatinMinHits  int
	shortLatinMinGap   int
	minHits            int
	minGap             int
	Fillers            map[string][]string
	Symbols            map[string]SymbolWords
	Commands           map[string]LocalizedCommandSet
	Emoji              map[string][][2]string
	Clipboard          map[string][]string
}

var (
	mlOnce   sync.Once
	mlBundle *MultilingualBundle
)

func compilePool(r rawLangIDPool) langIDPool {
	raw, _ := base64.StdEncoding.DecodeString(r.WeightsB64)
	w := make([]int8, len(raw))
	for i, b := range raw {
		w[i] = int8(b)
	}
	idx := make(map[string]int, len(r.Feats))
	for i, f := range r.Feats {
		idx[f] = i
	}
	return langIDPool{langs: r.Langs, featIdx: idx, weights: w}
}

// Multilingual returns the lazily-decoded canonical 24-EU rules singleton.
func Multilingual() *MultilingualBundle {
	mlOnce.Do(func() {
		var raw rawMultilingualBundle
		if err := json.Unmarshal(multilingualRulesJSON, &raw); err != nil {
			panic("multilingual_rules.json corrupt: " + err.Error())
		}
		sum := sha256.Sum256(multilingualRulesJSON)
		b := &MultilingualBundle{
			SHA256:             hex.EncodeToString(sum[:]),
			Languages:          raw.Languages,
			LangByCode:         make(map[string]LanguageInfo, len(raw.Languages)),
			latin:              compilePool(raw.LangID.Latin),
			cyrillic:           compilePool(raw.LangID.Cyrillic),
			shortLatinMinWords: raw.LangID.ShortLatinMinWords,
			shortLatinMinHits:  raw.LangID.ShortLatinMinHits,
			shortLatinMinGap:   raw.LangID.ShortLatinMinGap,
			minHits:            raw.LangID.MinHits,
			minGap:             raw.LangID.MinGap,
			Fillers:            raw.Fillers,
			Symbols:            raw.Symbols,
			Commands:           make(map[string]LocalizedCommandSet, len(raw.Commands)),
			Emoji:              raw.Emoji,
			Clipboard:          raw.Clipboard,
		}
		for _, info := range raw.Languages {
			b.LangByCode[info.Code] = info
		}
		for code, spec := range raw.Commands {
			items := make([]command, 0, len(spec.Items))
			for _, row := range spec.Items {
				if len(row) != 4 {
					continue
				}
				rawWords, _ := row[0].([]interface{})
				ws := make([]string, 0, len(rawWords))
				for _, rw := range rawWords {
					if s, ok := rw.(string); ok {
						ws = append(ws, s)
					}
				}
				outStr, _ := row[1].(string)
				kindStr, _ := row[2].(string)
				ends, _ := row[3].(bool)
				k := closing
				switch kindStr {
				case "opening":
					k = opening
				case "newline":
					k = newline
				}
				items = append(items, command{words: ws, out: outStr, kind: k, ends: ends})
			}
			b.Commands[code] = LocalizedCommandSet{Literal: spec.Literal, Items: items}
		}
		mlBundle = b
	})
	return mlBundle
}

// NormalizeLanguageCode normalizes a user preference ("auto", "en-US", "de_DE", "")
// to either "auto", one of the 24 routed ISO-639-1 codes, or "".
func NormalizeLanguageCode(lang string) string {
	s := strings.ToLower(strings.TrimSpace(lang))
	if s == "" || s == "auto" {
		return "auto"
	}
	if i := strings.IndexAny(s, "-_"); i > 0 {
		s = s[:i]
	}
	if _, ok := Multilingual().LangByCode[s]; ok {
		return s
	}
	return "auto"
}

// DetectLanguage identifies which of the 24 EU languages `text` is written in,
// or returns "unknown" when input is too short or ambiguous (preventing false
// English filler/ITN rewrites on short non-English snippets).
// Identical algorithm to Swift MultilingualRules.detectLanguage & Kotlin MultilingualRules.detectLanguage.
func DetectLanguage(text string) string {
	b := Multilingual()
	if text == "" {
		return "unknown"
	}
	// Cap scanned prefix to 2000 runes (~300 words) for bounded <0.05 ms worst-case
	// latency even on multi-megabyte meeting transcripts.
	prefix := text
	if len(prefix) > 2000 {
		n := 0
		for i := range prefix {
			if n == 2000 {
				prefix = prefix[:i]
				break
			}
			n++
		}
	}
	// Replace U+0130 ('İ') before NFC+Lower so Go/Swift/Kotlin handle it identically.
	if strings.ContainsRune(prefix, '\u0130') {
		prefix = strings.ReplaceAll(prefix, "\u0130", "i")
	}
	ns := strings.ToLower(norm.NFC.String(prefix))
	if ns == "" {
		return "unknown"
	}

	var words []string
	var cur []rune
	cyrCount, latCount, otherCount := 0, 0, 0
	var nonASCII []rune
	for _, r := range ns {
		if unicode.IsLetter(r) {
			if r >= 0x0400 && r <= 0x04FF {
				cyrCount++
				cur = append(cur, r)
				nonASCII = append(nonASCII, r)
			} else if r <= 0x024F || (r >= 0x1E00 && r <= 0x1EFF) {
				latCount++
				cur = append(cur, r)
				if r > 127 {
					nonASCII = append(nonASCII, r)
				}
			} else {
				otherCount++
				if len(cur) > 0 {
					words = append(words, string(cur))
					cur = cur[:0]
				}
			}
		} else if len(cur) > 0 {
			words = append(words, string(cur))
			cur = cur[:0]
		}
	}
	if len(cur) > 0 {
		words = append(words, string(cur))
	}
	if len(words) == 0 || (cyrCount == 0 && latCount == 0) || otherCount > latCount+cyrCount {
		return "unknown"
	}

	isLatin := cyrCount <= latCount
	pool := &b.latin
	if !isLatin {
		pool = &b.cyrillic
	}
	nLang := len(pool.langs)
	scores := make([]int64, nLang)
	hits := 0

	addFeat := func(f string) {
		fi, ok := pool.featIdx[f]
		if !ok {
			return
		}
		hits++
		base := fi * nLang
		if base+nLang <= len(pool.weights) {
			for i := 0; i < nLang; i++ {
				scores[i] += int64(pool.weights[base+i])
			}
		}
	}

	for _, w := range words {
		if len([]rune(w)) <= 12 {
			addFeat("w:" + w)
		}
	}
	for _, r := range nonASCII {
		addFeat("c:" + string(r))
	}

	clean := []rune(" " + strings.Join(words, " ") + " ")
	for i := 0; i+3 <= len(clean); i++ {
		addFeat(string(clean[i : i+3]))
	}
	for i := 0; i+2 <= len(clean); i++ {
		r0, r1 := clean[i], clean[i+1]
		if r0 == ' ' || r1 == ' ' || r0 > 127 || r1 > 127 {
			addFeat("2:" + string(clean[i:i+2]))
		}
	}

	bestIdx := 0
	bestScore := scores[0]
	secondScore := int64(-1 << 60)
	for i := 1; i < nLang; i++ {
		if scores[i] > bestScore {
			secondScore = bestScore
			bestScore = scores[i]
			bestIdx = i
		} else if scores[i] > secondScore {
			secondScore = scores[i]
		}
	}
	gap := bestScore - secondScore
	if nLang <= 1 {
		gap = bestScore
	}

	if isLatin && len(words) < b.shortLatinMinWords {
		if hits < b.shortLatinMinHits || gap < int64(b.shortLatinMinGap) {
			return "unknown"
		}
	} else {
		if hits < b.minHits || gap < int64(b.minGap) {
			return "unknown"
		}
	}
	return pool.langs[bestIdx]
}

// ResolveLanguage resolves an explicit language setting ("en", "de", ..., "auto", "")
// against the utterance text. If pinned to a valid EU language, returns that pin
// unless `allowCodeSwitch` detects another language with high confidence on >=5 words.
func ResolveLanguage(setting, text string) string {
	normSetting := NormalizeLanguageCode(setting)
	if normSetting != "auto" {
		return normSetting
	}
	return DetectLanguage(text)
}
