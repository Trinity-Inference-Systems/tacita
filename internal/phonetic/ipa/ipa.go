// Package ipa implements Tacita's deterministic 24-EU MIT Epitran-IPA G2P +
// 21-bit PanPhon articulatory feature phonetic matcher.
//
// Zero GPL / zero LGPL / zero CC-BY-SA: all phonological feature tables and
// context-sensitive orthographic G2P rules come from the embedded canonical
// eu_ipa_spec.json shared byte-for-byte with Swift and Kotlin.
package ipa

import (
	_ "embed"
	"encoding/json"
	"math"
	"math/bits"
	"sort"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

//go:embed eu_ipa_spec.json
var specJSON []byte

// Entry is one known custom term and its optional Sounds-Like hints.
type Entry struct {
	Written    string
	SoundsLike []string
}

// Options tunes IPA phonetic replacement thresholds and dictionary guards.
type Options struct {
	// Threshold applies to spans containing at least one OOV (non-dictionary) word.
	Threshold float64
	// DictThreshold applies to spans of dictionary words only (0 = never rewrite real words by sound alone).
	DictThreshold float64
	// HintThreshold applies to dictionary-word spans matched against explicit user SoundsLike hints.
	HintThreshold float64
	// MinPhones skips very short words that would collide too frequently.
	MinPhones int
	// DictLookup checks whether a lowercased NFC word is a real dictionary word
	// (wired to <lang>.hextm + <lang>.valid + <lang>.capitals).
	// When nil (language pack not downloaded yet), Matcher runs in conservative
	// fallback mode: only explicit SoundsLike hints match (at conservativeHintThreshold).
	DictLookup func(word string) bool
	// ReadingLookup maps a Chinese Hanzi char (zh.unihan) or Japanese surface/Kanji
	// (ja.readings) to its readings (tone-stripped Pinyin for zh, Hiragana for ja).
	ReadingLookup func(key string) []string
}

// DefaultOptions returns the calibrated thresholds verified on 18,849 non-EN EU FLEURS utterances.
func DefaultOptions() Options {
	return Options{
		Threshold:     0.10,
		DictThreshold: 0,
		HintThreshold: 0.10,
		MinPhones:     4,
	}
}

// Fix records one phonetic replacement applied to text.
type Fix struct {
	From, To   string
	Start, End int
	Distance   float64
}

type rawPhone struct {
	Sym   string  `json:"s"`
	Vowel bool    `json:"v"`
	Del   float64 `json:"d"`
	Pos   uint32  `json:"p"`
	Neg   uint32  `json:"n"`
}

type rawRule struct {
	Match  string `json:"m"`
	Phones []byte `json:"p"`
	Before string `json:"b"`
	After  string `json:"a"`
	Init   bool   `json:"i"`
	Final  bool   `json:"f"`
}

type compiledRule struct {
	match  []rune
	phones []byte
	before string
	after  string
	init   bool
	final  bool
}

type rawSpec struct {
	Version       int                  `json:"version"`
	Phones        []rawPhone           `json:"phones"`
	Languages     map[string][]rawRule `json:"languages"`
	FunctionWords map[string][]string  `json:"function_words"`
}

type engineData struct {
	numPhones       int
	phoneSym        []string
	isVowel         []bool
	delCost         []float32
	subCost         [][]float32
	onsetCompatible [][]byte
	rules           map[string][]compiledRule
	funcWords       map[string]map[string]bool
}

const (
	maxSpan                   = 3
	minRatio                  = 0.75
	maxOnset                  = float32(0.50)
	conservativeHintThreshold = 0.10
	featureMask21             = uint32((1 << 21) - 1)
)

var (
	vowelRunes = runeSet("aeiouyáàâäåāăąæéèêëēėęěíìîïīįóòôöøőõœúùûüűūůųýаеёєиіїоуюяыэъαεηιουωάέήίόύώϊϋΐΰảãạăằắẳẵặầấẩẫậẻẽẹềếểễệỉĩịỏõọồốổỗộơờớởỡợủũụưừứửữựỳỷỹỵ")
	frontRunes = runeSet("eiyéèêëēėęěíìîïīįýäöüæøеиіїєεηιυέήίύϊϋΐΰ")
	backRunes  = runeSet("aouáàâāăąóòôúùûūůųаоуыαοωάόώ")
)

func stripArabicMarks(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if (r >= 0x064B && r <= 0x065F) || r == 0x0640 || r == 0x0670 {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

func decomposeHangul(s string) string {
	var b strings.Builder
	b.Grow(len(s) * 2)
	for _, r := range s {
		if r >= 0xAC00 && r <= 0xD7A3 {
			idx := r - 0xAC00
			b.WriteRune(0x1100 + idx/588)
			b.WriteRune(0x1161 + (idx%588)/28)
			if t := idx % 28; t != 0 {
				b.WriteRune(0x11A7 + t)
			}
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func runeSet(s string) map[rune]bool {
	m := make(map[rune]bool, utf8.RuneCountInString(s))
	for _, r := range s {
		m[r] = true
	}
	return m
}

var (
	loadOnce sync.Once
	eng      *engineData
)

func data() *engineData {
	loadOnce.Do(func() {
		var rs rawSpec
		if err := json.Unmarshal(specJSON, &rs); err != nil {
			panic("ipa: invalid embedded eu_ipa_spec.json: " + err.Error())
		}
		n := len(rs.Phones)
		e := &engineData{
			numPhones:       n + 1,
			phoneSym:        make([]string, n+1),
			isVowel:         make([]bool, n+1),
			delCost:         make([]float32, n+1),
			subCost:         make([][]float32, n+1),
			onsetCompatible: make([][]byte, n+1),
			rules:           make(map[string][]compiledRule, len(rs.Languages)),
			funcWords:       make(map[string]map[string]bool, len(rs.FunctionWords)),
		}
		for i := 0; i <= n; i++ {
			e.subCost[i] = make([]float32, n+1)
		}
		for i, p := range rs.Phones {
			id := i + 1
			e.phoneSym[id] = p.Sym
			e.isVowel[id] = p.Vowel
			e.delCost[id] = float32(p.Del)
		}
		for i := 0; i < n; i++ {
			pa := rs.Phones[i]
			for j := 0; j < n; j++ {
				if i == j {
					continue
				}
				pb := rs.Phones[j]
				e.subCost[i+1][j+1] = float32(panphonSubCost(pa, pb))
			}
		}
		for p := 1; p <= n; p++ {
			for q := 1; q <= n; q++ {
				if e.subCost[p][q] <= maxOnset {
					e.onsetCompatible[p] = append(e.onsetCompatible[p], byte(q))
				}
			}
		}
		for lang, rlist := range rs.Languages {
			cr := make([]compiledRule, len(rlist))
			for idx, r := range rlist {
				cr[idx] = compiledRule{
					match:  []rune(r.Match),
					phones: append([]byte(nil), r.Phones...),
					before: r.Before,
					after:  r.After,
					init:   r.Init,
					final:  r.Final,
				}
			}
			e.rules[lang] = cr
		}
		for lang, ws := range rs.FunctionWords {
			m := make(map[string]bool, len(ws))
			for _, w := range ws {
				m[w] = true
			}
			e.funcWords[lang] = m
		}
		eng = e
	})
	return eng
}

func panphonSubCost(a, b rawPhone) float64 {
	if a.Vowel != b.Vowel {
		if isGlideVowelPair(a.Sym, b.Sym) {
			return 0.40
		}
		return 1.30
	}
	// Exact 21-bit PanPhon ternary mismatch:
	// opposite (+/-) = 1.0, unspecified (0 vs +/-) = 0.5.
	opp := (a.Pos & b.Neg) | (a.Neg & b.Pos)
	aSpec := a.Pos | a.Neg
	bSpec := b.Pos | b.Neg
	half := (aSpec ^ bSpec) & featureMask21
	diff := float64(bits.OnesCount32(opp&featureMask21)) + 0.5*float64(bits.OnesCount32(half))
	if a.Vowel && b.Vowel {
		v := math.Min(0.65, math.Max(0.20, 0.15+diff*0.10))
		return math.Round(v*1000) / 1000
	}
	v := math.Min(1.00, math.Max(0.25, 0.15+diff*0.15))
	return math.Round(v*1000) / 1000
}

func isGlideVowelPair(a, b string) bool {
	if a > b {
		a, b = b, a
	}
	switch a + "|" + b {
	case "i|j", "j|y", "j|ɪ", "u|w", "w|ʊ":
		return true
	}
	return false
}

func matchClass(r rune, hasRune bool, cls string) bool {
	switch cls {
	case "":
		return true
	case "#":
		return !hasRune
	case "!V":
		return !hasRune || !vowelRunes[r]
	}
	if !hasRune {
		return false
	}
	switch cls {
	case "V":
		return vowelRunes[r]
	case "C":
		return !vowelRunes[r]
	case "F":
		return frontRunes[r]
	case "B":
		return backRunes[r]
	default:
		return strings.ContainsRune(cls, r)
	}
}

// PronounceWord returns the deterministic IPA segment IDs for word in lang.
func PronounceWord(lang, word string) []byte {
	e := data()
	w := strings.ToLower(norm.NFC.String(word))
	switch lang {
	case "ro":
		w = strings.NewReplacer("\u015f", "\u0219", "\u0163", "\u021b").Replace(w)
	case "ar":
		w = stripArabicMarks(w)
	case "ko":
		w = decomposeHangul(w)
	}
	rules, ok := e.rules[lang]
	if !ok {
		rules = e.rules["de"]
	}
	runes := []rune(w)
	n := len(runes)
	out := make([]byte, 0, n)
	for i := 0; i < n; {
		matched := false
		for _, r := range rules {
			mlen := len(r.match)
			if i+mlen > n {
				continue
			}
			same := true
			for k := 0; k < mlen; k++ {
				if runes[i+k] != r.match[k] {
					same = false
					break
				}
			}
			if !same {
				continue
			}
			if r.init && i != 0 {
				continue
			}
			if r.final && i+mlen != n {
				continue
			}
			if r.before != "" {
				var prev rune
				hasPrev := i > 0
				if hasPrev {
					prev = runes[i-1]
				}
				if !matchClass(prev, hasPrev, r.before) {
					continue
				}
			}
			if r.after != "" {
				var next rune
				hasNext := i+mlen < n
				if hasNext {
					next = runes[i+mlen]
				}
				if !matchClass(next, hasNext, r.after) {
					continue
				}
			}
			if r.final && len(r.phones) == 0 && n <= 2 {
				continue
			}
			for _, pid := range r.phones {
				if len(out) == 0 || out[len(out)-1] != pid {
					out = append(out, pid)
				}
			}
			i += mlen
			matched = true
			break
		}
		if !matched {
			i++
		}
	}
	return out
}

// PronounceText concatenates IPA pronunciations across all words in text.
func PronounceText(lang, text string) []byte {
	toks := tokenize(norm.NFC.String(text))
	if len(toks) == 0 {
		return nil
	}
	var out []byte
	for _, tok := range toks {
		p := PronounceWord(lang, tok.lower)
		if len(p) == 0 {
			return nil
		}
		out = append(out, p...)
	}
	return out
}

// RenderIPA formats a phone ID slice as space-separated IPA symbols.
func RenderIPA(ids []byte) string {
	e := data()
	parts := make([]string, len(ids))
	for i, id := range ids {
		if int(id) > 0 && int(id) < e.numPhones {
			parts[i] = e.phoneSym[id]
		} else {
			parts[i] = "?"
		}
	}
	return strings.Join(parts, " ")
}

// NormalizedDistance returns the PanPhon articulatory edit distance divided by max(len(a), len(b)).
func NormalizedDistance(a, b []byte) float64 {
	if len(a) == 0 && len(b) == 0 {
		return 0
	}
	longer := len(a)
	if len(b) > longer {
		longer = len(b)
	}
	row := make([]float32, 2*(longer+1))
	d := distance(a, b, float32(longer*2), row)
	return float64(d) / float64(longer)
}

func distance(a, b []byte, limit float32, row []float32) float32 {
	e := data()
	n := len(b)
	prev := row[:n+1]
	cur := row[n+1 : 2*(n+1)]
	prev[0] = 0
	for j := 1; j <= n; j++ {
		prev[j] = prev[j-1] + e.delCost[b[j-1]]
	}
	for i := 1; i <= len(a); i++ {
		ca := a[i-1]
		cur[0] = prev[0] + e.delCost[ca]
		best := cur[0]
		subRow := e.subCost[ca]
		delA := e.delCost[ca]
		for j := 1; j <= n; j++ {
			cb := b[j-1]
			v := prev[j-1] + subRow[cb]
			if d := prev[j] + delA; d < v {
				v = d
			}
			if d := cur[j-1] + e.delCost[cb]; d < v {
				v = d
			}
			cur[j] = v
			if v < best {
				best = v
			}
		}
		if best > limit {
			return best
		}
		prev, cur = cur, prev
	}
	return prev[n]
}

type target struct {
	entry   int
	written string
	phones  []byte
	hint    bool
	letters string
	script  uint8 // 1 = latin, 2 = cyrillic, 0 = mixed/other
}

func wordScript(s string) uint8 {
	var script uint8
	for _, r := range s {
		var cur uint8
		switch {
		case unicode.In(r, unicode.Cyrillic):
			cur = 2
		case unicode.In(r, unicode.Greek):
			cur = 3
		case unicode.In(r, unicode.Arabic):
			cur = 4
		case (r >= 0xAC00 && r <= 0xD7A3) || (r >= 0x1100 && r <= 0x11FF):
			cur = 5
		case (r >= 0x3040 && r <= 0x30FF) || (r >= 0x4E00 && r <= 0x9FFF):
			cur = 6
		case unicode.In(r, unicode.Latin):
			cur = 1
		default:
			continue
		}
		if script == 0 {
			script = cur
		} else if script != cur {
			return 0
		}
	}
	return script
}

// Matcher replaces transcript spans in an EU or Core-6 language that phonetically
// or homophonically match custom vocabulary entries, strictly guarded by dictionary packs.
type Matcher struct {
	lang         string
	opts         Options
	conservative bool // true when DictLookup == nil (language pack not downloaded)
	targets      []target
	groups       [2][][]int // groups[hint][firstPhone] -> byLen
	known        map[string]bool
	hints        bool
	zh           *zhHomophoneMatcher
	ja           *jaHomophoneMatcher
}

// NewMatcher builds a concurrency-safe IPA / CJK homophone phonetic matcher for lang.
func NewMatcher(lang string, entries []Entry, opts Options) *Matcher {
	lang = strings.ToLower(strings.TrimSpace(lang))
	if opts.MinPhones < 1 {
		opts.MinPhones = 1
	}
	e := data()
	m := &Matcher{
		lang:         lang,
		opts:         opts,
		conservative: opts.DictLookup == nil,
		known:        map[string]bool{},
	}
	if lang == "zh" {
		m.zh = newZhHomophoneMatcher(entries, opts)
		return m
	}
	if lang == "ja" {
		m.ja = newJaHomophoneMatcher(entries, opts)
		return m
	}
	for h := 0; h < 2; h++ {
		m.groups[h] = make([][]int, e.numPhones)
	}
	for i, ent := range entries {
		written := strings.TrimSpace(norm.NFC.String(ent.Written))
		if written == "" {
			continue
		}
		wToks := tokenize(written)
		if len(wToks) == 1 {
			m.known[wToks[0].lower] = true
		}
		seen := map[string]int{}
		add := func(p []byte, hint bool, src string) {
			if len(p) < opts.MinPhones {
				return
			}
			if k, ok := seen[string(p)]; ok {
				m.targets[k].hint = m.targets[k].hint || hint
				return
			}
			seen[string(p)] = len(m.targets)
			m.targets = append(m.targets, target{
				entry:   i,
				written: written,
				letters: letterKey(written),
				phones:  p,
				hint:    hint,
				script:  wordScript(src),
			})
		}
		if p := PronounceText(lang, written); len(p) > 0 {
			add(p, false, written)
		}
		for _, s := range ent.SoundsLike {
			s = strings.TrimSpace(norm.NFC.String(s))
			if s == "" || strings.HasPrefix(s, "[") {
				continue
			}
			if p := PronounceText(lang, s); len(p) > 0 {
				add(p, true, s)
			}
		}
	}
	sort.SliceStable(m.targets, func(a, b int) bool {
		ta, tb := &m.targets[a], &m.targets[b]
		if ta.hint != tb.hint {
			return tb.hint
		}
		if ta.phones[0] != tb.phones[0] {
			return ta.phones[0] < tb.phones[0]
		}
		return len(ta.phones) < len(tb.phones)
	})
	for s := 0; s < len(m.targets); {
		t := &m.targets[s]
		end := s
		for end < len(m.targets) && m.targets[end].hint == t.hint && m.targets[end].phones[0] == t.phones[0] {
			end++
		}
		longest := len(m.targets[end-1].phones)
		byLen := make([]int, longest+2)
		k := s
		for n := range byLen {
			for k < end && len(m.targets[k].phones) < n {
				k++
			}
			byLen[n] = k
		}
		h := 0
		if t.hint {
			h = 1
		}
		m.groups[h][t.phones[0]] = byLen
		m.hints = m.hints || t.hint
		s = end
	}
	return m
}

// Len returns the number of indexed phonetic targets.
func (m *Matcher) Len() int {
	if m == nil {
		return 0
	}
	if m.zh != nil {
		return len(m.zh.targets)
	}
	if m.ja != nil {
		return len(m.ja.targets)
	}
	return len(m.targets)
}

type token struct {
	start, end int
	lower      string
	brk        bool
	sentence   bool
	phones     []byte
	dict       bool
	function   bool
	known      bool
}

func isWordRune(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }

func tokenize(text string) []token {
	var toks []token
	gapBreak, gapSentence := false, true
	i := 0
	for i < len(text) {
		r, size := utf8.DecodeRuneInString(text[i:])
		if !isWordRune(r) {
			switch {
			case unicode.IsSpace(r) || r == '-':
			case r == '.' || r == '!' || r == '?':
				gapBreak, gapSentence = true, true
			default:
				gapBreak = true
			}
			i += size
			continue
		}
		start := i
		for i < len(text) {
			r, size := utf8.DecodeRuneInString(text[i:])
			if isWordRune(r) {
				i += size
				continue
			}
			if r == '\'' || r == '’' {
				next, _ := utf8.DecodeRuneInString(text[i+size:])
				if i+size < len(text) && unicode.IsLetter(next) {
					i += size
					continue
				}
			}
			break
		}
		toks = append(toks, token{
			start:    start,
			end:      i,
			lower:    strings.ToLower(text[start:i]),
			brk:      gapBreak,
			sentence: gapSentence,
		})
		gapBreak, gapSentence = false, false
	}
	return toks
}

type candidate struct {
	first, last int
	target      int
	dist        float64
	suffix      string
}

var koreanParticles = []string{
	"에서", "에게", "으로", "까지", "부터", "처럼", "보다", "하고",
	"은", "는", "이", "가", "을", "를", "에", "로", "와", "과", "도", "만", "의",
}

func splitKoreanParticle(word string) (stem, suffix string) {
	runes := []rune(word)
	for _, p := range koreanParticles {
		pr := []rune(p)
		if len(runes) >= len(pr)+2 && strings.HasSuffix(word, p) {
			return word[:len(word)-len(p)], p
		}
	}
	return "", ""
}

func arabicDictMatch(word string, lookup func(string) bool) bool {
	if lookup == nil {
		return true
	}
	clean := stripArabicMarks(word)
	if lookup(clean) {
		return true
	}
	runes := []rune(clean)
	// Strip single-letter Arabic proclitics (و ف ب ل ك) and optional definite article الـ.
	if len(runes) >= 4 {
		switch runes[0] {
		case 'و', 'ف', 'ب', 'ل', 'ك':
			rest := string(runes[1:])
			if lookup(rest) {
				return true
			}
			if len(runes) >= 6 && runes[1] == 'ا' && runes[2] == 'ل' {
				if lookup(string(runes[3:])) {
					return true
				}
			}
		}
	}
	if len(runes) >= 5 && runes[0] == 'ا' && runes[1] == 'ل' {
		if lookup(string(runes[2:])) {
			return true
		}
	}
	return false
}

// Apply rewrites phonetically matched spans in text and returns the updated text and fixes.
func (m *Matcher) Apply(text string) (string, []Fix) {
	if m == nil || text == "" {
		return text, nil
	}
	text = norm.NFC.String(text)
	if m.zh != nil {
		return m.zh.apply(text)
	}
	if m.ja != nil {
		return m.ja.apply(text)
	}
	if len(m.targets) == 0 {
		return text, nil
	}
	if m.conservative && !m.hints {
		// Without a language dictionary pack, never blindly rewrite unhinted words.
		return text, nil
	}
	e := data()
	funcSet := e.funcWords[m.lang]
	toks := tokenize(text)
	for k := range toks {
		t := &toks[k]
		if m.lang == "ar" {
			t.lower = stripArabicMarks(t.lower)
		}
		t.known = m.known[t.lower]
		if !t.known && m.lang == "ko" {
			if stem, _ := splitKoreanParticle(t.lower); stem != "" && m.known[stem] {
				t.known = true
			}
		}
		t.function = funcSet[t.lower]
		if strings.ContainsAny(t.lower, "0123456789") {
			continue
		}
		rawWord := text[t.start:t.end]
		// Preserve short all-caps acronyms chosen deliberately by ASR.
		if rc := utf8.RuneCountInString(rawWord); rc >= 2 && rc <= 5 && strings.ToUpper(rawWord) == rawWord && strings.ToLower(rawWord) != rawWord {
			t.dict = true
		} else if m.opts.DictLookup != nil {
			switch m.lang {
			case "ar":
				t.dict = arabicDictMatch(t.lower, m.opts.DictLookup)
			case "ko":
				t.dict = m.opts.DictLookup(t.lower)
				if !t.dict {
					if stem, _ := splitKoreanParticle(t.lower); stem != "" && m.opts.DictLookup(stem) {
						t.dict = true
					}
				}
			default:
				t.dict = m.opts.DictLookup(t.lower)
			}
		} else {
			// Conservative fallback when no .hextm pack is installed: treat every word as dict
			// so only explicit user SoundsLike hints can match tightly.
			t.dict = true
		}
		t.phones = PronounceWord(m.lang, t.lower)
	}

	row := make([]float32, 2*96)
	var cands []candidate
	for first := range toks {
		for last := first; last < len(toks) && last < first+maxSpan; last++ {
			t := &toks[last]
			if (last > first && t.brk) || t.known || len(t.phones) == 0 {
				break
			}
			if c, ok := m.bestFor(toks, first, last, row); ok {
				cands = append(cands, c)
			} else if m.lang == "ko" && first == last && !t.dict {
				// Korean stem+particle matching: match bare stem and preserve trailing particle!
				if stem, suf := splitKoreanParticle(t.lower); stem != "" {
					stemTok := []token{{
						start:    t.start,
						end:      t.end,
						lower:    stem,
						sentence: t.sentence,
						phones:   PronounceWord("ko", stem),
						dict:     false,
						function: funcSet[stem],
						known:    m.known[stem],
					}}
					if len(stemTok[0].phones) >= m.opts.MinPhones && !stemTok[0].known {
						if cs, ok2 := m.bestFor(stemTok, 0, 0, row); ok2 {
							cs.first, cs.last, cs.suffix = first, last, suf
							cands = append(cands, cs)
						}
					}
				}
			}
		}
	}
	if len(cands) == 0 {
		return text, nil
	}
	sort.SliceStable(cands, func(a, b int) bool {
		ca, cb := cands[a], cands[b]
		if ca.dist != cb.dist {
			return ca.dist < cb.dist
		}
		if la, lb := ca.last-ca.first, cb.last-cb.first; la != lb {
			return la > lb
		}
		if ca.first != cb.first {
			return ca.first < cb.first
		}
		return ca.target < cb.target
	})
	taken := make([]bool, len(toks))
	var chosen []candidate
	for _, c := range cands {
		free := true
		for k := c.first; k <= c.last; k++ {
			if taken[k] {
				free = false
				break
			}
		}
		if !free {
			continue
		}
		for k := c.first; k <= c.last; k++ {
			taken[k] = true
		}
		chosen = append(chosen, c)
	}
	sort.Slice(chosen, func(a, b int) bool { return chosen[a].first < chosen[b].first })

	var b strings.Builder
	var fixes []Fix
	last := 0
	for _, c := range chosen {
		start, end := toks[c.first].start, toks[c.last].end
		to := m.targets[c.target].written + c.suffix
		from := text[start:end]
		if toks[c.first].sentence {
			to = capitalizeLike(to, from)
		}
		if to == from {
			continue
		}
		b.WriteString(text[last:start])
		b.WriteString(to)
		last = end
		fixes = append(fixes, Fix{From: from, To: to, Start: start, End: end, Distance: c.dist})
	}
	if len(fixes) == 0 {
		return text, nil
	}
	b.WriteString(text[last:])
	return b.String(), fixes
}

func (m *Matcher) bestFor(toks []token, first, last int, row []float32) (candidate, bool) {
	dict, allFunction := true, true
	for k := first; k <= last; k++ {
		dict = dict && toks[k].dict
		allFunction = allFunction && toks[k].function
	}
	if allFunction {
		return candidate{}, false
	}
	edgeFunction := toks[first].function || toks[last].function
	thr, hintThr := m.opts.Threshold, m.opts.Threshold
	if dict {
		thr, hintThr = m.opts.DictThreshold, m.opts.HintThreshold
		if m.conservative && hintThr > conservativeHintThreshold {
			hintThr = conservativeHintThreshold
		}
	}
	if thr <= 0 && (hintThr <= 0 || !m.hints) {
		return candidate{}, false
	}
	var sp []byte
	for k := first; k <= last; k++ {
		sp = append(sp, toks[k].phones...)
	}
	if len(sp) < m.opts.MinPhones {
		return candidate{}, false
	}
	spanScript := wordScript(spanLetterKey(toks, first, last))
	e := data()
	lo := int(float64(len(sp))*minRatio + 0.999)
	hi := int(float64(len(sp)) / minRatio)
	best := candidate{first: first, last: last, target: -1}
	var spanLetters string
	for h, limit := range [2]float64{thr, hintThr} {
		if limit <= 0 || (h == 0 && edgeFunction) {
			continue
		}
		for _, q := range e.onsetCompatible[sp[0]] {
			byLen := m.groups[h][q]
			if len(byLen) == 0 || lo >= len(byLen)-1 {
				continue
			}
			top := hi
			if top > len(byLen)-2 {
				top = len(byLen) - 2
			}
			for i := byLen[lo]; i < byLen[top+1]; i++ {
				t := &m.targets[i]
				// Unhinted phonetic matches require same script (prevents Latin control words
				// hijacking Cyrillic transcripts, while explicit cross-script hints still work).
				if h == 0 && spanScript != 0 && t.script != 0 && spanScript != t.script {
					continue
				}
				longer := len(sp)
				if len(t.phones) > longer {
					longer = len(t.phones)
				}
				if 2*(longer+1) > len(row) {
					continue
				}
				bound := float32(limit * float64(longer))
				if best.target >= 0 {
					if b2 := float32(best.dist * float64(longer)); b2 < bound {
						bound = b2
					}
				}
				d := distance(sp, t.phones, bound, row)
				if d > bound {
					continue
				}
				dist := float64(d) / float64(longer)
				if best.target >= 0 && (dist > best.dist || (dist == best.dist && i > best.target)) {
					continue
				}
				if spanLetters == "" {
					spanLetters = spanLetterKey(toks, first, last)
				}
				// Do not strip inflections of the target word itself.
				if len(spanLetters) > len(t.letters) && strings.HasPrefix(spanLetters, t.letters) {
					continue
				}
				best.target, best.dist = i, dist
			}
		}
	}
	return best, best.target >= 0
}

func letterKey(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if isWordRune(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func spanLetterKey(toks []token, first, last int) string {
	var b strings.Builder
	for k := first; k <= last; k++ {
		b.WriteString(letterKey(toks[k].lower))
	}
	return b.String()
}

func capitalizeLike(to, from string) string {
	f, _ := utf8.DecodeRuneInString(from)
	r, size := utf8.DecodeRuneInString(to)
	if unicode.IsUpper(f) && unicode.IsLower(r) {
		return string(unicode.ToUpper(r)) + to[size:]
	}
	return to
}
