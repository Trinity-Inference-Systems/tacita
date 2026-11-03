package text

import (
	"strconv"
	"strings"
)

// FormatNumbers writes spoken numbers that the recognizer left as words in
// digits: multi-word cardinals ("fifty three" -> 53, "one hundred and
// twenty" -> 120), thousands ("ten thousand" -> 10,000) and years said as
// pairs after in/since/by/of ("in eighteen eighty nine" -> in 1889).
// Single number words ("seven ships", "ten agents") stay words unless
// to/and/or joins them to a rewritten number ("sixteen to forty five" ->
// 16 to 45). Capitalised number words ("Three Kingdoms") and any span a
// further number word touches ("nineteen eighty four" without a
// preposition) stay as they are, since those are as often names, counts or
// style choices as numbers. Measured in experiments/results/formatting.
func FormatNumbers(s string) string {
	toks := splitLetters(s)
	// word[k] indexes the k-th letter token in toks.
	var word []int
	for i, t := range toks {
		if isLetter(t[0]) {
			word = append(word, i)
		}
	}
	if len(word) < 2 {
		return s
	}
	// low[k] is word k when it is all lowercase, else "" (never a number).
	low := make([]string, len(word))
	for k, i := range word {
		if strings.ToLower(toks[i]) == toks[i] {
			low[k] = toks[i]
		}
	}
	sep := func(k int) string { return toks[word[k]+1] } // after word k
	lower := func(k int) string { return strings.ToLower(toks[word[k]]) }
	spaced := func(k int) bool { return sep(k) == " " || sep(k) == "-" }
	joined := func(a, b int) bool {
		for k := a; k < b-1; k++ {
			if !spaced(k) {
				return false
			}
		}
		return true
	}
	numberWord := func(k int) bool {
		w := lower(k)
		_, ok := numberValue(w)
		return ok || w == "hundred" || w == "thousand"
	}
	// touches: a number word (or "hundred and") right before word a, or a
	// number word right after word b-1.
	touches := func(a, b int) bool {
		if a > 0 && spaced(a-1) && (numberWord(a-1) ||
			lower(a-1) == "and" && a > 1 && sep(a-2) == " " && (lower(a-2) == "hundred" || lower(a-2) == "thousand")) {
			return true
		}
		return b < len(word) && spaced(b-1) && numberWord(b)
	}
	// lone: the value of a lowercase single number word at k that no other
	// number word touches.
	lone := func(k int) (int, bool) {
		v, e, _, ok := spokenCardinal(low, k)
		return v, ok && e == k+1 && !touches(k, k+1)
	}
	rangeWord := func(k int) bool { w := lower(k); return w == "to" || w == "and" || w == "or" }

	var out []string // toks with the rewrites, made at the first one
	yearEnd := -1    // word index just past the last year rewritten
	for k := 0; k < len(word); {
		prev := ""
		if k > 0 && sep(k-1) == " " {
			prev = lower(k - 1)
		}
		// A year joined by to/or/and to a year is one too: "in 1990 to 2000".
		yearRange := (prev == "to" || prev == "and" || prev == "or") && yearEnd == k-1
		digits, end, year := "", 0, false
		if prev == "in" || prev == "since" || prev == "by" || prev == "of" || yearRange {
			if v, e, ok := spokenYear(low, k); ok && joined(k, e) && !touches(k, e) {
				digits, end, year = strconv.Itoa(v), e, true
			}
		}
		if end == 0 {
			if v, e, thousand, ok := spokenCardinal(low, k); ok && joined(k, e) && !touches(k, e) {
				switch {
				case thousand && (prev == "in" || prev == "since" || prev == "by" || yearRange) && v >= 1900 && v <= 2099:
					digits, end, year = strconv.Itoa(v), e, true
				case thousand:
					digits, end = groupThousands(v), e
				case e-k >= 2:
					digits, end = formatInt(v), e
				}
			}
		}
		if end == 0 {
			k++
			continue
		}
		if out == nil {
			out = append([]string(nil), toks...)
		}
		out[word[k]] = digits
		for i := word[k] + 1; i <= word[end-1]; i++ {
			out[i] = ""
		}
		// A single number word joined by to/and/or follows the span, so a
		// range keeps one style: "sixteen to forty five" -> 16 to 45.
		if !year {
			if x := k - 2; x >= 0 && rangeWord(k-1) && sep(x) == " " && sep(k-1) == " " && out[word[x]] == toks[word[x]] {
				if v, ok := lone(x); ok {
					out[word[x]] = strconv.Itoa(v)
				}
			}
			if x := end + 1; x < len(word) && rangeWord(end) && sep(end-1) == " " && sep(end) == " " {
				if v, ok := lone(x); ok {
					out[word[x]] = strconv.Itoa(v)
					end = x + 1
				}
			}
		}
		if year {
			yearEnd = end
		}
		k = end
	}
	if out == nil {
		return s
	}
	return strings.Join(out, "")
}

// splitLetters cuts s into alternating runs of ASCII letters and of
// everything else.
func splitLetters(s string) []string {
	var toks []string
	start := 0
	for i := 1; i <= len(s); i++ {
		if i == len(s) || isLetter(s[i]) != isLetter(s[start]) {
			toks = append(toks, s[start:i])
			start = i
		}
	}
	return toks
}

func isLetter(c byte) bool { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }

var numberWords = map[string]int{
	"zero": 0, "one": 1, "two": 2, "three": 3, "four": 4, "five": 5, "six": 6, "seven": 7, "eight": 8, "nine": 9,
	"ten": 10, "eleven": 11, "twelve": 12, "thirteen": 13, "fourteen": 14, "fifteen": 15, "sixteen": 16,
	"seventeen": 17, "eighteen": 18, "nineteen": 19, "twenty": 20, "thirty": 30, "forty": 40, "fifty": 50,
	"sixty": 60, "seventy": 70, "eighty": 80, "ninety": 90,
}

func numberValue(w string) (int, bool) {
	v, ok := numberWords[w]
	return v, ok
}

func at(w []string, i int) string {
	if i < len(w) {
		return w[i]
	}
	return ""
}

// below100 reads a cardinal under 100 at w[i]: "fifty three", "seventeen", "six".
func below100(w []string, i int) (int, int, bool) {
	v, ok := numberValue(at(w, i))
	if !ok {
		return 0, 0, false
	}
	if v >= 20 {
		if u, ok := numberValue(at(w, i+1)); ok && u >= 1 && u <= 9 {
			return v + u, i + 2, true
		}
	}
	return v, i + 1, true
}

// below1000 adds "<1-9> hundred [and] [<1-99>]".
func below1000(w []string, i int) (int, int, bool) {
	v, j, ok := below100(w, i)
	if !ok || v < 1 || v > 9 || at(w, j) != "hundred" {
		return v, j, ok
	}
	v, j = v*100, j+1
	k := j
	if at(w, k) == "and" {
		k++
	}
	if r, e, ok := below100(w, k); ok && r > 0 {
		return v + r, e, true
	}
	return v, j, true
}

// spokenCardinal reads a cardinal under a million at w[i] and reports
// whether it used "thousand".
func spokenCardinal(w []string, i int) (int, int, bool, bool) {
	v, j, ok := below1000(w, i)
	if !ok || v == 0 || at(w, j) != "thousand" {
		return v, j, false, ok
	}
	v, j = v*1000, j+1
	k := j
	if at(w, k) == "and" {
		k++
	}
	if r, e, ok := below1000(w, k); ok && r > 0 {
		return v + r, e, true, true
	}
	return v, j, true, true
}

// spokenYear reads a year said as two pairs: "eighteen eighty nine",
// "nineteen oh five", "twenty twenty", "thirteen hundred".
func spokenYear(w []string, i int) (int, int, bool) {
	hi, ok := numberValue(at(w, i))
	if !ok || hi < 11 || hi > 20 {
		return 0, 0, false
	}
	switch next := at(w, i+1); {
	case next == "hundred":
		return hi * 100, i + 2, true
	case next == "oh":
		if u, ok := numberValue(at(w, i+2)); ok && u >= 1 && u <= 9 {
			return hi*100 + u, i + 3, true
		}
		return 0, 0, false
	}
	if lo, e, ok := below100(w, i+1); ok && lo >= 10 {
		return hi*100 + lo, e, true
	}
	return 0, 0, false
}

func formatInt(v int) string {
	if v >= 10000 {
		return groupThousands(v)
	}
	return strconv.Itoa(v)
}

// groupThousands writes v with comma thousands separators: 10,000.
func groupThousands(v int) string {
	s := strconv.Itoa(v)
	var b strings.Builder
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(c)
	}
	return b.String()
}
