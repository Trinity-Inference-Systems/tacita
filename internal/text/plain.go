package text

import (
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// Plain lowercases text and drops sentence punctuation and layout using English
// symbol/decimal conventions (backwards-compatible default).
func Plain(s string) string {
	return PlainForLang(s, "en")
}

// PlainForLang lowercases text and drops sentence punctuation and layout while
// preserving decimal commas in European languages (and never corrupting "3,5"
// into "35") and spelling out spoken symbols ("$99", "80%", "12,50 €", "72°",
// "&", "+", "=") in the resolved language.
func PlainForLang(s, lang string) string {
	s = norm.NFC.String(s)
	resolved := "en"
	if lang != "" {
		resolved = ResolveLanguage(lang, s)
	}
	bBundle := Multilingual()
	info, hasInfo := bBundle.LangByCode[resolved]
	decimalComma := hasInfo && info.DecimalComma
	sym, hasSym := bBundle.Symbols[resolved]
	if !hasSym {
		sym = bBundle.Symbols["en"]
	}

	s = expandSpokenSymbolsForLang(strings.ToLower(s), sym)

	runes := []rune(s)
	var b strings.Builder
	b.Grow(len(s))
	space := false
	var lastOut rune
	for i, r := range runes {
		switch {
		case r == '\'' || r == '’':
			continue
		case r == ',' && i > 0 && i+1 < len(runes) && unicode.IsDigit(runes[i-1]) && unicode.IsDigit(runes[i+1]):
			if decimalComma {
				// European decimal comma ("3,5", "12,50"): always preserve.
				b.WriteRune(r)
				lastOut = r
			} else if isEnglishThousandsComma(runes, i) {
				// Join thousands separators ("1,200" -> "1200") instead of splitting.
				continue
			} else {
				// Non-3-digit comma like "3,5" in auto/unknown or EN: preserve so "3,5" never becomes "35".
				b.WriteRune(r)
				lastOut = r
			}
		case r == '.' && i > 0 && i+1 < len(runes) && unicode.IsDigit(runes[i-1]) && unicode.IsDigit(runes[i+1]):
			// Keep decimal points / grouped numbers ("99.5", "12.50", "1.000,50") intact.
			b.WriteRune(r)
			lastOut = r
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			if space && b.Len() > 0 && !(IsCJKNoSpaceRune(lastOut) && IsCJKNoSpaceRune(r)) {
				b.WriteByte(' ')
			}
			space = false
			b.WriteRune(r)
			lastOut = r
		case unicode.Is(unicode.Mn, r):
			// Preserve combining marks (e.g. Arabic tanween/harakat U+064B..U+065F)
			// attached directly to the preceding letter.
			if !space && b.Len() > 0 {
				b.WriteRune(r)
			}
		default:
			space = true
		}
	}
	return b.String()
}

// isEnglishThousandsComma reports whether runes[i] (',') sits inside an English
// thousands-grouped integer like "1,200" or "1,000,000" (followed by exact 3-digit groups).
func isEnglishThousandsComma(runes []rune, i int) bool {
	if i+3 >= len(runes) {
		return false
	}
	if !unicode.IsDigit(runes[i+1]) || !unicode.IsDigit(runes[i+2]) || !unicode.IsDigit(runes[i+3]) {
		return false
	}
	if i+4 < len(runes) && unicode.IsDigit(runes[i+4]) {
		return false
	}
	return true
}

func prevNumericIsOne(out string) bool {
	trimmed := strings.TrimRight(out, " ")
	if trimmed == "" {
		return false
	}
	i := len(trimmed)
	for i > 0 {
		c := trimmed[i-1]
		if (c >= '0' && c <= '9') || c == ',' || c == '.' {
			i--
		} else {
			break
		}
	}
	tok := trimmed[i:]
	if tok != "1" {
		return false
	}
	if i > 0 {
		prev := trimmed[i-1]
		if prev != ' ' && prev != '\t' && prev != '\n' {
			return false
		}
	}
	return true
}

func expandSpokenSymbolsForLang(s string, sym SymbolWords) string {
	currencyUnits := map[rune][2]string{
		'$':      sym.Dollar,
		'€':      sym.Euro,
		'£':      sym.Pound,
		'¥':      sym.Yen,
		'\uFFE5': sym.Yen, // fullwidth ￥
		'¢':      sym.Cent,
		'₩':      {"원", "원"},
		'₫':      {"đồng", "đồng"},
	}
	scaleSet := make(map[string]bool, len(sym.Scales))
	for _, sc := range sym.Scales {
		scaleSet[sc] = true
	}

	runes := []rune(s)
	var b strings.Builder
	b.Grow(len(s) + 16)

	writeWord := func(w string) {
		if b.Len() > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(w)
		b.WriteByte(' ')
	}

	for i := 0; i < len(runes); {
		r := runes[i]
		if unit, ok := currencyUnits[r]; ok {
			// Prefix currency ("$99", "€50", "€12,50"):
			j := i + 1
			numStart := j
			for j < len(runes) && (unicode.IsDigit(runes[j]) ||
				((runes[j] == ',' || runes[j] == '.') && j > numStart && j+1 < len(runes) && unicode.IsDigit(runes[j+1]))) {
				j++
			}
			if j > numStart {
				numRaw := string(runes[numStart:j])
				sufStart := j
				for j < len(runes) && runes[j] >= 'a' && runes[j] <= 'z' {
					j++
				}
				suffix := string(runes[sufStart:j])

				scale := ""
				k := j
				for k < len(runes) && runes[k] == ' ' {
					k++
				}
				wStart := k
				for k < len(runes) && unicode.IsLetter(runes[k]) {
					k++
				}
				if k > wStart && scaleSet[string(runes[wStart:k])] {
					scale = string(runes[wStart:k])
					j = k
				}

				if b.Len() > 0 {
					b.WriteByte(' ')
				}
				b.WriteString(numRaw)
				if suffix != "" {
					b.WriteString(suffix)
				}
				if scale != "" {
					b.WriteByte(' ')
					b.WriteString(scale)
				}
				b.WriteByte(' ')
				if numRaw == "1" && suffix == "" && scale == "" {
					b.WriteString(unit[0])
				} else {
					b.WriteString(unit[1])
				}
				b.WriteByte(' ')
				i = j
				continue
			}
			// Postfix or standalone currency ("12,50 €", "1 €", "50€"):
			if prevNumericIsOne(b.String()) {
				writeWord(unit[0])
			} else {
				writeWord(unit[1])
			}
			i++
			continue
		}

		switch r {
		case '%', '\uFF05':
			writeWord(sym.Percent)
			i++
		case '&':
			writeWord(sym.And)
			i++
		case '+', '\uFF0B':
			writeWord(sym.Plus)
			i++
		case '=', '\uFF1D':
			writeWord(sym.Equals)
			i++
		case '°':
			writeWord(sym.Degrees)
			i++
		case '×':
			writeWord(sym.Times)
			i++
		case '÷':
			writeWord(sym.Divided)
			i++
		case '#':
			if i+1 < len(runes) && unicode.IsDigit(runes[i+1]) {
				writeWord(sym.Number)
				i++
			} else {
				b.WriteRune(r)
				i++
			}
		default:
			b.WriteRune(r)
			i++
		}
	}
	return b.String()
}
