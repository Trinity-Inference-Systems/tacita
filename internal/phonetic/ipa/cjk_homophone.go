package ipa

import (
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

func isHanRune(r rune) bool {
	return (r >= 0x4E00 && r <= 0x9FFF) || (r >= 0x3400 && r <= 0x4DBF)
}

func isHiraganaRune(r rune) bool {
	return r >= 0x3041 && r <= 0x3096
}

func isKatakanaRune(r rune) bool {
	return (r >= 0x30A1 && r <= 0x30FA) || r == 0x30FC
}

func isJapaneseScriptRune(r rune) bool {
	return isHanRune(r) || isHiraganaRune(r) || isKatakanaRune(r) || r == 0x3005
}

func normalizePinyinHint(s string) string {
	s = strings.ToLower(norm.NFC.String(strings.TrimSpace(s)))
	repl := strings.NewReplacer(
		"ā", "a", "á", "a", "ǎ", "a", "à", "a",
		"ē", "e", "é", "e", "ě", "e", "è", "e",
		"ī", "i", "í", "i", "ǐ", "i", "ì", "i",
		"ō", "o", "ó", "o", "ǒ", "o", "ò", "o",
		"ū", "u", "ú", "u", "ǔ", "u", "ù", "u",
		"ǖ", "v", "ǘ", "v", "ǚ", "v", "ǜ", "v", "ü", "v",
		"u:", "v",
	)
	s = repl.Replace(s)
	var b strings.Builder
	for _, r := range s {
		if r >= 'a' && r <= 'z' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// --- Chinese (zh) Unihan Pinyin Homophone Matcher ---

type zhTarget struct {
	written      string
	runes        []rune
	charReadings [][]string // per-character Pinyin options (length == len(runes))
	hintPinyins  []string   // concatenated Pinyin hints from SoundsLike
	hintHanzi    []string   // literal Hanzi hints from SoundsLike
	hintOnly     bool
}

type zhHomophoneMatcher struct {
	dictLookup    func(string) bool
	readingLookup func(string) []string
	targets       []zhTarget
	known         map[string]bool
	byHintHanzi   map[string]int
	byHintPinyin  map[string]int
	byLenFirstPy  map[int]map[string][]int // len -> first-char pinyin -> target indices
	maxLen        int
}

func newZhHomophoneMatcher(entries []Entry, opts Options) *zhHomophoneMatcher {
	zm := &zhHomophoneMatcher{
		dictLookup:    opts.DictLookup,
		readingLookup: opts.ReadingLookup,
		known:         map[string]bool{},
		byHintHanzi:   map[string]int{},
		byHintPinyin:  map[string]int{},
		byLenFirstPy:  map[int]map[string][]int{},
	}
	for _, ent := range entries {
		written := strings.TrimSpace(norm.NFC.String(ent.Written))
		if written == "" {
			continue
		}
		zm.known[written] = true
		runes := []rune(written)
		allHan := len(runes) >= 2 && len(runes) <= 8
		if allHan {
			for _, r := range runes {
				if !isHanRune(r) {
					allHan = false
					break
				}
			}
		}

		var charR [][]string
		if allHan && opts.ReadingLookup != nil {
			ok := true
			charR = make([][]string, len(runes))
			for i, r := range runes {
				rs := opts.ReadingLookup(string(r))
				if len(rs) == 0 {
					ok = false
					break
				}
				charR[i] = rs
			}
			if !ok {
				charR = nil
			}
		}

		var hintPy []string
		var hintHz []string
		for _, rawHint := range ent.SoundsLike {
			h := strings.TrimSpace(norm.NFC.String(rawHint))
			if h == "" || strings.HasPrefix(h, "[") {
				continue
			}
			hRunes := []rune(h)
			isAllHan := len(hRunes) >= 2 && len(hRunes) <= 8
			for _, r := range hRunes {
				if !isHanRune(r) {
					isAllHan = false
					break
				}
			}
			if isAllHan {
				hintHz = append(hintHz, h)
				if opts.ReadingLookup != nil {
					var sb strings.Builder
					ok := true
					for _, r := range hRunes {
						rs := opts.ReadingLookup(string(r))
						if len(rs) == 0 {
							ok = false
							break
						}
						sb.WriteString(rs[0])
					}
					if ok {
						hintPy = append(hintPy, sb.String())
					}
				}
			} else if py := normalizePinyinHint(h); len(py) >= 4 {
				hintPy = append(hintPy, py)
			}
		}

		if charR == nil && len(hintPy) == 0 && len(hintHz) == 0 {
			continue
		}
		if len(runes) > zm.maxLen && allHan {
			zm.maxLen = len(runes)
		}
		for _, hh := range hintHz {
			if n := utf8.RuneCountInString(hh); n > zm.maxLen {
				zm.maxLen = n
			}
		}
		zm.targets = append(zm.targets, zhTarget{
			written:      written,
			runes:        runes,
			charReadings: charR,
			hintPinyins:  hintPy,
			hintHanzi:    hintHz,
			hintOnly:     charR == nil,
		})
	}
	if zm.maxLen < 2 {
		zm.maxLen = 8
	}
	// Prefer longer written targets first (stable).
	sort.SliceStable(zm.targets, func(i, j int) bool {
		return len(zm.targets[i].runes) > len(zm.targets[j].runes)
	})
	// Build O(1) hash indices for instant matching even with thousands of entries.
	for idx, t := range zm.targets {
		for _, hh := range t.hintHanzi {
			if _, exists := zm.byHintHanzi[hh]; !exists {
				zm.byHintHanzi[hh] = idx
			}
		}
		for _, hp := range t.hintPinyins {
			if _, exists := zm.byHintPinyin[hp]; !exists {
				zm.byHintPinyin[hp] = idx
			}
		}
		if !t.hintOnly && len(t.charReadings) >= 2 {
			L := len(t.charReadings)
			bm := zm.byLenFirstPy[L]
			if bm == nil {
				bm = map[string][]int{}
				zm.byLenFirstPy[L] = bm
			}
			seenPy := map[string]bool{}
			for _, py := range t.charReadings[0] {
				if !seenPy[py] {
					seenPy[py] = true
					bm[py] = append(bm[py], idx)
				}
			}
		}
	}
	return zm
}

func shareReading(a, b []string) bool {
	for _, x := range a {
		for _, y := range b {
			if x == y {
				return true
			}
		}
	}
	return false
}

func (zm *zhHomophoneMatcher) matchWindow(win string, winRunes []rune, winReadings [][]string, inDict bool, straddlesBoundary bool) (string, bool) {
	if zm.known[win] {
		return "", false
	}
	L := len(winRunes)

	// Pass 1: Explicit SoundsLike hints (O(1) hash lookup, allowed even if inDict).
	if idx, ok := zm.byHintHanzi[win]; ok {
		return zm.targets[idx].written, true
	}
	if len(zm.byHintPinyin) > 0 && len(winReadings) == L {
		var sb strings.Builder
		ok := true
		for i := 0; i < L; i++ {
			if len(winReadings[i]) == 0 {
				ok = false
				break
			}
			sb.WriteString(winReadings[i][0])
		}
		if ok {
			if idx, exists := zm.byHintPinyin[sb.String()]; exists {
				return zm.targets[idx].written, true
			}
		}
	}

	// Pass 2: Unhinted exact Pinyin homophone match (O(1) bucketed by len + first-char Pinyin,
	// strictly OOV + min 2-Hanzi + boundary guard!).
	if inDict || len(winReadings) != L || L < 2 || len(winReadings[0]) == 0 {
		return "", false
	}
	if L == 2 && straddlesBoundary {
		return "", false
	}
	bm := zm.byLenFirstPy[L]
	if bm == nil {
		return "", false
	}
	for _, firstPy := range winReadings[0] {
		for _, idx := range bm[firstPy] {
			t := &zm.targets[idx]
			if t.written == win {
				continue
			}
			matched := true
			sharedChars := 0
			for k := 0; k < L; k++ {
				if winRunes[k] == t.runes[k] {
					sharedChars++
					continue
				}
				if len(winReadings[k]) == 0 || !shareReading(winReadings[k], t.charReadings[k]) {
					matched = false
					break
				}
			}
			if !matched {
				continue
			}
			// Require at least 1 shared Hanzi on 2-char terms (e.g. 深根->申根) and guard 3-char
			// windows from swallowing an embedded common 2-char word that disagrees with target (e.g. 镜都是 vs 京都市).
			if L == 2 && sharedChars < 1 {
				continue
			}
			if L >= 3 && zm.dictLookup != nil {
				// If a 2-char subspan at start or end of win is a real dictionary word AND differs from target, reject!
				wPrefix := string(winRunes[:2])
				if wPrefix != string(t.runes[:2]) && zm.dictLookup(wPrefix) {
					continue
				}
				wSuffix := string(winRunes[L-2:])
				if wSuffix != string(t.runes[L-2:]) && zm.dictLookup(wSuffix) {
					continue
				}
			}
			return t.written, true
		}
	}
	return "", false
}

func (zm *zhHomophoneMatcher) apply(text string) (string, []Fix) {
	if len(zm.targets) == 0 {
		return text, nil
	}
	var out strings.Builder
	var fixes []Fix
	i := 0
	for i < len(text) {
		r, sz := utf8.DecodeRuneInString(text[i:])
		if !isHanRune(r) {
			out.WriteString(text[i : i+sz])
			i += sz
			continue
		}
		// Extract contiguous Hanzi run.
		runStart := i
		var runRunes []rune
		var runeByteOff []int
		for i < len(text) {
			rr, s := utf8.DecodeRuneInString(text[i:])
			if !isHanRune(rr) {
				break
			}
			runeByteOff = append(runeByteOff, i)
			runRunes = append(runRunes, rr)
			i += s
		}
		runeByteOff = append(runeByteOff, i)
		n := len(runRunes)
		if n < 2 {
			out.WriteString(text[runStart:i])
			continue
		}

		var runReadings [][]string
		if zm.readingLookup != nil {
			runReadings = make([][]string, n)
			for k, rr := range runRunes {
				runReadings[k] = zm.readingLookup(string(rr))
			}
		}

		pos := 0
		for pos < n {
			replaced := false
			maxL := zm.maxLen
			if n-pos < maxL {
				maxL = n - pos
			}
			for L := maxL; L >= 2; L-- {
				bStart := runeByteOff[pos]
				bEnd := runeByteOff[pos+L]
				win := text[bStart:bEnd]
				inDict := zm.dictLookup == nil || zm.dictLookup(win)
				straddles := false
				if L == 2 && zm.dictLookup != nil {
					if pos > 0 && zm.dictLookup(text[runeByteOff[pos-1]:runeByteOff[pos+1]]) {
						straddles = true
					}
					if !straddles && pos+L < n && zm.dictLookup(text[runeByteOff[pos+L-1]:runeByteOff[pos+L+1]]) {
						straddles = true
					}
				}
				var wRead [][]string
				if runReadings != nil {
					wRead = runReadings[pos : pos+L]
				}
				if to, ok := zm.matchWindow(win, runRunes[pos:pos+L], wRead, inDict, straddles); ok && to != win {
					out.WriteString(to)
					fixes = append(fixes, Fix{From: win, To: to, Start: bStart, End: bEnd, Distance: 0})
					pos += L
					replaced = true
					break
				}
			}
			if !replaced {
				out.WriteRune(runRunes[pos])
				pos++
			}
		}
	}
	if len(fixes) == 0 {
		return text, nil
	}
	return out.String(), fixes
}

// --- Japanese (ja) Hiragana/Katakana + Romaji + ja.readings Homophone Matcher ---

// KataToHira converts Katakana (U+30A1..U+30F6) to Hiragana (U+3041..U+3096).
func KataToHira(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r >= 0x30A1 && r <= 0x30F6 {
			b.WriteRune(r - 0x60)
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

var romajiTable = []struct {
	rom  string
	hira string
}{
	// 3-char Hepburn / Kunrei digraphs
	{"sha", "しゃ"}, {"shi", "し"}, {"shu", "しゅ"}, {"sho", "しょ"},
	{"chi", "ち"}, {"cha", "ちゃ"}, {"chu", "ちゅ"}, {"cho", "ちょ"},
	{"tsu", "つ"},
	{"kya", "きゃ"}, {"kyu", "きゅ"}, {"kyo", "きょ"},
	{"gya", "ぎゃ"}, {"gyu", "ぎゅ"}, {"gyo", "ぎょ"},
	{"sya", "しゃ"}, {"syu", "しゅ"}, {"syo", "しょ"},
	{"zya", "じゃ"}, {"zyu", "じゅ"}, {"zyo", "じょ"},
	{"jya", "じゃ"}, {"jyu", "じゅ"}, {"jyo", "じょ"},
	{"tya", "ちゃ"}, {"tyu", "ちゅ"}, {"tyo", "ちょ"},
	{"nya", "にゃ"}, {"nyu", "にゅ"}, {"nyo", "にょ"},
	{"hya", "ひゃ"}, {"hyu", "ひゅ"}, {"hyo", "ひょ"},
	{"bya", "びゃ"}, {"byu", "びゅ"}, {"byo", "びょ"},
	{"pya", "ぴゃ"}, {"pyu", "ぴゅ"}, {"pyo", "ぴょ"},
	{"mya", "みゃ"}, {"myu", "みゅ"}, {"myo", "みょ"},
	{"rya", "りゃ"}, {"ryu", "りゅ"}, {"ryo", "りょ"},
	// 2-char syllables
	{"ka", "か"}, {"ki", "き"}, {"ku", "く"}, {"ke", "け"}, {"ko", "こ"},
	{"ga", "が"}, {"gi", "ぎ"}, {"gu", "ぐ"}, {"ge", "げ"}, {"go", "ご"},
	{"sa", "さ"}, {"si", "し"}, {"su", "す"}, {"se", "せ"}, {"so", "そ"},
	{"za", "ざ"}, {"zi", "じ"}, {"zu", "ず"}, {"ze", "ぜ"}, {"zo", "ぞ"},
	{"ja", "じゃ"}, {"ji", "じ"}, {"ju", "じゅ"}, {"je", "じぇ"}, {"jo", "じょ"},
	{"ta", "た"}, {"ti", "ち"}, {"tu", "つ"}, {"te", "て"}, {"to", "と"},
	{"da", "だ"}, {"di", "ぢ"}, {"du", "づ"}, {"de", "で"}, {"do", "ど"},
	{"na", "な"}, {"ni", "に"}, {"nu", "ぬ"}, {"ne", "ね"}, {"no", "の"},
	{"ha", "は"}, {"hi", "ひ"}, {"hu", "ふ"}, {"fu", "ふ"}, {"he", "へ"}, {"ho", "ほ"},
	{"fa", "ふぁ"}, {"fi", "ふぃ"}, {"fe", "ふぇ"}, {"fo", "ふぉ"},
	{"ba", "ば"}, {"bi", "び"}, {"bu", "ぶ"}, {"be", "べ"}, {"bo", "ぼ"},
	{"pa", "ぱ"}, {"pi", "ぴ"}, {"pu", "ぷ"}, {"pe", "ぺ"}, {"po", "ぽ"},
	{"ma", "ま"}, {"mi", "み"}, {"mu", "む"}, {"me", "め"}, {"mo", "も"},
	{"ya", "や"}, {"yu", "ゆ"}, {"yo", "よ"},
	{"ra", "ら"}, {"ri", "り"}, {"ru", "る"}, {"re", "れ"}, {"ro", "ろ"},
	{"la", "ら"}, {"li", "り"}, {"lu", "る"}, {"le", "れ"}, {"lo", "ろ"},
	{"wa", "わ"}, {"wi", "うぃ"}, {"we", "うぇ"}, {"wo", "を"},
	{"va", "ゔぁ"}, {"vi", "ゔぃ"}, {"vu", "ゔ"}, {"ve", "ゔぇ"}, {"vo", "ゔぉ"},
	{"nn", "ん"}, {"n'", "ん"},
	// 1-char vowels & dash
	{"a", "あ"}, {"i", "い"}, {"u", "う"}, {"e", "え"}, {"o", "お"},
	{"-", "ー"},
}

// RomajiToHira converts ASCII Hepburn/Kunrei Romaji to Hiragana.
func RomajiToHira(s string) string {
	low := strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	i := 0
	for i < len(low) {
		ch := low[i]
		if ch == ' ' || ch == '\'' {
			i++
			continue
		}
		// Geminate consonant (e.g. "kk", "tt", "pp", "ss", "tch") -> っ
		if i+1 < len(low) && ch >= 'a' && ch <= 'z' && ch != 'a' && ch != 'e' && ch != 'i' && ch != 'o' && ch != 'u' && ch != 'n' {
			if low[i+1] == ch || (ch == 't' && i+2 < len(low) && low[i+1] == 'c' && low[i+2] == 'h') {
				b.WriteString("っ")
				i++
				continue
			}
		}
		matched := false
		for _, ent := range romajiTable {
			if strings.HasPrefix(low[i:], ent.rom) {
				b.WriteString(ent.hira)
				i += len(ent.rom)
				matched = true
				break
			}
		}
		if matched {
			continue
		}
		// Standalone 'n' before consonant or end-of-word -> ん
		if ch == 'n' {
			b.WriteString("ん")
			i++
			continue
		}
		return "" // non-romaji character -> fail cleanly
	}
	return b.String()
}

var jaBoundaryParticles = runeSet("のをにはがでともへかや")

type jaTarget struct {
	written      string
	readings     map[string]bool // unhinted Hiragana readings (>= 3 morae)
	hintReadings map[string]bool // explicit SoundsLike Hiragana readings (>= 3 morae)
}

type jaHomophoneMatcher struct {
	dictLookup    func(string) bool
	readingLookup func(string) []string
	targets       []jaTarget
	known         map[string]bool
	byReading     map[string][]int // reading -> target indices (unhinted)
	byHintReading map[string][]int // reading -> target indices (hinted)
	minRunes      int
	maxRunes      int
}

func isPureKana(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !isHiraganaRune(r) && !isKatakanaRune(r) {
			return false
		}
	}
	return true
}

func isPureASCIIAlpha(s string) bool {
	hasLetter := false
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
			hasLetter = true
		} else if r != ' ' && r != '-' && r != '\'' {
			return false
		}
	}
	return hasLetter
}

func surfaceToHiraganaReadings(s string, readingLookup func(string) []string) []string {
	if isPureKana(s) {
		return []string{KataToHira(s)}
	}
	if isPureASCIIAlpha(s) {
		if h := RomajiToHira(s); h != "" {
			return []string{h}
		}
		return nil
	}
	if readingLookup == nil {
		return nil
	}
	if whole := readingLookup(s); len(whole) > 0 {
		out := make([]string, 0, len(whole))
		for _, w := range whole {
			h := KataToHira(strings.TrimSpace(w))
			if h != "" {
				out = append(out, h)
			}
		}
		if len(out) > 0 {
			return out
		}
	}
	// Fallback: character-by-character reading concatenation for OOV proper nouns.
	var sb strings.Builder
	for _, r := range s {
		if isHiraganaRune(r) || isKatakanaRune(r) {
			sb.WriteString(KataToHira(string(r)))
			continue
		}
		if isHanRune(r) {
			rs := readingLookup(string(r))
			if len(rs) == 0 {
				return nil
			}
			sb.WriteString(KataToHira(rs[0]))
			continue
		}
		return nil
	}
	if sb.Len() == 0 {
		return nil
	}
	return []string{sb.String()}
}

func newJaHomophoneMatcher(entries []Entry, opts Options) *jaHomophoneMatcher {
	jm := &jaHomophoneMatcher{
		dictLookup:    opts.DictLookup,
		readingLookup: opts.ReadingLookup,
		known:         map[string]bool{},
		byReading:     map[string][]int{},
		byHintReading: map[string][]int{},
		minRunes:      2,
		maxRunes:      10,
	}
	for _, ent := range entries {
		written := strings.TrimSpace(norm.NFC.String(ent.Written))
		if written == "" {
			continue
		}
		jm.known[written] = true
		t := jaTarget{
			written:      written,
			readings:     map[string]bool{},
			hintReadings: map[string]bool{},
		}
		// Unhinted readings of written (only if Japanese script; Latin brands require explicit SoundsLike hints or Romaji!).
		hasJP := false
		for _, r := range written {
			if isJapaneseScriptRune(r) {
				hasJP = true
				break
			}
		}
		if hasJP {
			for _, rd := range surfaceToHiraganaReadings(written, opts.ReadingLookup) {
				if utf8.RuneCountInString(rd) >= 3 { // strict min 3-Kana guard!
					t.readings[rd] = true
				}
			}
		}
		for _, rawHint := range ent.SoundsLike {
			h := strings.TrimSpace(norm.NFC.String(rawHint))
			if h == "" || strings.HasPrefix(h, "[") {
				continue
			}
			for _, rd := range surfaceToHiraganaReadings(h, opts.ReadingLookup) {
				if utf8.RuneCountInString(rd) >= 3 {
					t.hintReadings[rd] = true
				}
			}
		}
		if len(t.readings) == 0 && len(t.hintReadings) == 0 {
			continue
		}
		idx := len(jm.targets)
		jm.targets = append(jm.targets, t)
		for rd := range t.readings {
			jm.byReading[rd] = append(jm.byReading[rd], idx)
		}
		for rd := range t.hintReadings {
			jm.byHintReading[rd] = append(jm.byHintReading[rd], idx)
		}
	}
	return jm
}

func (jm *jaHomophoneMatcher) apply(text string) (string, []Fix) {
	if len(jm.targets) == 0 {
		return text, nil
	}
	var out strings.Builder
	var fixes []Fix
	i := 0
	for i < len(text) {
		r, sz := utf8.DecodeRuneInString(text[i:])
		if !isJapaneseScriptRune(r) {
			out.WriteString(text[i : i+sz])
			i += sz
			continue
		}
		var runRunes []rune
		var runeByteOff []int
		for i < len(text) {
			rr, s := utf8.DecodeRuneInString(text[i:])
			if !isJapaneseScriptRune(rr) {
				break
			}
			runeByteOff = append(runeByteOff, i)
			runRunes = append(runRunes, rr)
			i += s
		}
		runeByteOff = append(runeByteOff, i)
		n := len(runRunes)

		pos := 0
		for pos < n {
			replaced := false
			maxL := jm.maxRunes
			if n-pos < maxL {
				maxL = n - pos
			}
			for L := maxL; L >= jm.minRunes; L-- {
				bStart := runeByteOff[pos]
				bEnd := runeByteOff[pos+L]
				win := text[bStart:bEnd]
				if jm.known[win] {
					continue
				}
				rds := surfaceToHiraganaReadings(win, jm.readingLookup)
				if len(rds) == 0 {
					continue
				}
				// Pass 1: Explicit SoundsLike hints.
				var hitTo string
				for _, rd := range rds {
					if utf8.RuneCountInString(rd) < 3 {
						continue
					}
					if idxs, ok := jm.byHintReading[rd]; ok && len(idxs) > 0 {
						cand := jm.targets[idxs[0]].written
						if cand != win {
							hitTo = cand
							break
						}
					}
				}
				// Pass 2: Unhinted homophone match (strictly OOV + not inside valid dict word + particle edge guard!).
				if hitTo == "" && jm.dictLookup != nil && !jm.dictLookup(win) {
					// Skip if window starts or ends with a standalone Japanese case particle (unless exact target).
					if !jaBoundaryParticles[runRunes[pos]] && !jaBoundaryParticles[runRunes[pos+L-1]] {
						enclosed := false
						if pos > 0 && jm.dictLookup(text[runeByteOff[pos-1]:bEnd]) {
							enclosed = true
						}
						if !enclosed && pos+L < n && jm.dictLookup(text[bStart:runeByteOff[pos+L+1]]) {
							enclosed = true
						}
						// Also avoid tearing an adjacent 2-char Kanji word on either edge.
						if !enclosed && pos > 0 && isHanRune(runRunes[pos-1]) && isHanRune(runRunes[pos]) && jm.dictLookup(text[runeByteOff[pos-1]:runeByteOff[pos+1]]) {
							enclosed = true
						}
						if !enclosed && pos+L < n && isHanRune(runRunes[pos+L-1]) && isHanRune(runRunes[pos+L]) && jm.dictLookup(text[runeByteOff[pos+L-1]:runeByteOff[pos+L+1]]) {
							enclosed = true
						}
						if !enclosed {
							for _, rd := range rds {
								if utf8.RuneCountInString(rd) < 3 {
									continue
								}
								if idxs, ok := jm.byReading[rd]; ok && len(idxs) > 0 {
									cand := jm.targets[idxs[0]].written
									if cand != win {
										hitTo = cand
										break
									}
								}
							}
						}
					}
				}
				if hitTo != "" {
					out.WriteString(hitTo)
					fixes = append(fixes, Fix{From: win, To: hitTo, Start: bStart, End: bEnd, Distance: 0})
					pos += L
					replaced = true
					break
				}
			}
			if !replaced {
				out.WriteRune(runRunes[pos])
				pos++
			}
		}
	}
	if len(fixes) == 0 {
		return text, nil
	}
	return out.String(), fixes
}

// Unused helper guard if unicode package needed for future extensions.
var _ = unicode.IsLetter
