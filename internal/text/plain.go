package text

import (
	"strings"
	"unicode"
)

// Plain lowercases text and drops sentence punctuation and layout: apostrophes
// go ("don't" becomes "dont"), sentence punctuation becomes a space, and line
// breaks join into one line. Spoken-word symbols produced by ASR ITN ("$99",
// "80%", "€50", "£20", "72°", "&", "+", "=") are spelled out as words so
// schizo mode never silently deletes "dollars" or "percent".
func Plain(s string) string {
	s = expandSpokenSymbols(strings.ToLower(s))

	runes := []rune(s)
	var b strings.Builder
	b.Grow(len(s))
	space := false
	for i, r := range runes {
		switch {
		case r == '\'' || r == '’':
			continue
		case r == ',' && i > 0 && i+1 < len(runes) && unicode.IsDigit(runes[i-1]) && unicode.IsDigit(runes[i+1]):
			// Join thousands separators ("1,200" -> "1200") instead of splitting into "1 200".
			continue
		case r == '.' && i > 0 && i+1 < len(runes) && unicode.IsDigit(runes[i-1]) && unicode.IsDigit(runes[i+1]):
			// Keep decimal points inside numbers ("99.5", "12.50") intact.
			b.WriteRune(r)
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

type currencyUnit struct {
	singular string
	plural   string
}

var currencyUnits = map[rune]currencyUnit{
	'$': {"dollar", "dollars"},
	'€': {"euro", "euros"},
	'£': {"pound", "pounds"},
	'¥': {"yen", "yen"},
	'¢': {"cent", "cents"},
}

var scaleWords = map[string]bool{
	"hundred":  true,
	"thousand": true,
	"million":  true,
	"billion":  true,
	"trillion": true,
}

func expandSpokenSymbols(s string) string {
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
			// Check if immediately followed by a number (optionally after spaces if none).
			j := i + 1
			numStart := j
			for j < len(runes) && (unicode.IsDigit(runes[j]) ||
				((runes[j] == ',' || runes[j] == '.') && j > numStart && j+1 < len(runes) && unicode.IsDigit(runes[j+1]))) {
				j++
			}
			if j > numStart {
				numRaw := string(runes[numStart:j])
				// Capture compact suffix like "$5k" or "$5m" if glued to the digits.
				sufStart := j
				for j < len(runes) && unicode.IsLetter(runes[j]) {
					j++
				}
				suffix := string(runes[sufStart:j])

				// Check for a following scale word like "$5 million" -> "5 million dollars".
				scale := ""
				k := j
				for k < len(runes) && runes[k] == ' ' {
					k++
				}
				wStart := k
				for k < len(runes) && unicode.IsLetter(runes[k]) {
					k++
				}
				if k > wStart && scaleWords[string(runes[wStart:k])] {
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
					b.WriteString(unit.singular)
				} else {
					b.WriteString(unit.plural)
				}
				b.WriteByte(' ')
				i = j
				continue
			}
			writeWord(unit.plural)
			i++
			continue
		}

		switch r {
		case '%':
			writeWord("percent")
			i++
		case '&':
			writeWord("and")
			i++
		case '+':
			writeWord("plus")
			i++
		case '=':
			writeWord("equals")
			i++
		case '°':
			writeWord("degrees")
			i++
		case '×':
			writeWord("times")
			i++
		case '÷':
			writeWord("divided by")
			i++
		case '#':
			if i+1 < len(runes) && unicode.IsDigit(runes[i+1]) {
				writeWord("number")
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
