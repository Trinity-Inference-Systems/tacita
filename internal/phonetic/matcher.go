package phonetic

import (
	"sort"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"
)

// Entry is one known word: how it is written and, optionally, how it sounds.
type Entry struct {
	Written string // the spelling to produce: "Schengen", "GitHub", "Hugging Face"
	// SoundsLike holds optional hints: plain words ("or thank") or ARPAbet
	// in brackets ("[AO1 R TH AE2 NG K]"). Without hints the pronunciation
	// comes from CMUdict or the G2P model.
	SoundsLike []string
}

// Options tunes when a span is replaced. Distances are weighted phone edits
// divided by the length of the longer pronunciation.
type Options struct {
	// Threshold applies to spans holding a word CMUdict lacks ("Shigen"):
	// the recognizer's spelling of a word it did not know.
	Threshold float64
	// DictThreshold applies to spans of dictionary words only ("Shenzhen",
	// "or thank"), which are usually what was said; 0 never replaces them
	// by sound alone.
	DictThreshold float64
	// HintThreshold applies to dictionary-word spans compared with a
	// user's sounds-like hint; 0 disables hints on such spans.
	HintThreshold float64
	// MinPhones is the shortest pronunciation of a known word that is used;
	// shorter words match too much.
	MinPhones int
	// G2PVariants is how many G2P pronunciations a known word outside
	// CMUdict gets (within g2pMargin of the best); the model's first guess
	// at a name is often off by a phone.
	G2PVariants int
}

// DefaultOptions are the settings chosen in experiments/results/phonetic.
func DefaultOptions() Options {
	return Options{Threshold: 0.10, DictThreshold: 0, HintThreshold: 0.10, MinPhones: 4, G2PVariants: 2}
}

// Fix records one replacement.
type Fix struct {
	From, To   string
	Start, End int     // byte offsets of From in the text given to Apply
	Distance   float64 // normalized phone distance of the match
}

type target struct {
	entry   int
	written string
	phones  []byte
	hint    bool   // from a sounds-like hint rather than the spelling
	letters string // lower-case letters and digits of written
}

// Matcher replaces transcript spans that sound like a known word. It is
// safe for concurrent use.
type Matcher struct {
	opts    Options
	targets []target // sorted by hint, first phone, then length
	// groups[hint][first phone] indexes targets by length:
	// targets[byLen[n]:byLen[n+1]] have n phones.
	groups [2][numPhones]struct{ byLen []int }
	known  map[string]bool
	hints  bool // some target comes from a sounds-like hint
}

const (
	maxSpan     = 3
	maxVariants = 4
	minRatio    = 0.75 // shorter / longer pronunciation
	maxOnset    = 0.5  // largest substitution cost allowed for the first phone
	g2pMargin   = 2.0  // natural-log margin for extra G2P pronunciations
)

// New prepares a matcher. Entries without a usable pronunciation are kept
// out; a matcher without entries changes nothing and loads no dictionary.
func New(entries []Entry, opts Options) *Matcher {
	if opts.MinPhones < 1 {
		opts.MinPhones = 1
	}
	m := &Matcher{opts: opts, known: map[string]bool{}}
	for i, e := range entries {
		written := strings.TrimSpace(e.Written)
		if written == "" {
			continue
		}
		for _, t := range tokenize(written) {
			m.known[t.lower] = true
		}
		seen := map[string]int{} // pronunciation -> index in m.targets
		add := func(p []byte, hint bool) {
			if len(p) < opts.MinPhones {
				return
			}
			if k, ok := seen[string(p)]; ok {
				// A hint the spelling already sounds like ("dictator" for
				// "Dictatr", read by G2P) still marks it as the user's: it
				// must reach dictionary words too.
				m.targets[k].hint = m.targets[k].hint || hint
				return
			}
			seen[string(p)] = len(m.targets)
			m.targets = append(m.targets, target{entry: i, written: written, letters: letterKey(written),
				phones: p, hint: hint})
		}
		for _, p := range pronounceText(written, opts.G2PVariants) {
			add(p, false)
		}
		for _, s := range e.SoundsLike {
			s = strings.TrimSpace(s)
			if strings.HasPrefix(s, "[") {
				if p, err := ParseARPAbet(s); err == nil {
					add(p, true)
				}
				continue
			}
			for _, p := range pronounceText(s, opts.G2PVariants) {
				add(p, true)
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
		e := s
		for e < len(m.targets) && m.targets[e].hint == t.hint && m.targets[e].phones[0] == t.phones[0] {
			e++
		}
		longest := len(m.targets[e-1].phones)
		byLen := make([]int, longest+2)
		k := s
		for n := range byLen {
			for k < e && len(m.targets[k].phones) < n {
				k++
			}
			byLen[n] = k
		}
		h := 0
		if t.hint {
			h = 1
		}
		m.groups[h][t.phones[0]].byLen = byLen
		m.hints = m.hints || t.hint
		s = e
	}
	return m
}

// Len returns the number of pronunciations the matcher compares against.
func (m *Matcher) Len() int {
	if m == nil {
		return 0
	}
	return len(m.targets)
}

type token struct {
	start, end int
	lower      string
	brk        bool // punctuation other than a hyphen separates it from the previous token
	sentence   bool // first token of a sentence
	possessive string
	phones     [][]byte
	dict       bool
	function   bool
	known      bool
}

func isWordRune(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }

// tokenize splits text into words of letters and digits; an apostrophe
// between letters stays inside the word ("don't", "Schengen's").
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
		toks = append(toks, token{start: start, end: i, lower: strings.ToLower(text[start:i]),
			brk: gapBreak, sentence: gapSentence})
		gapBreak, gapSentence = false, false
	}
	return toks
}

var digitNames = []string{"zero", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine"}

var letterNames = map[rune]string{
	'a': "EY", 'b': "B IY", 'c': "S IY", 'd': "D IY", 'e': "IY", 'f': "EH F", 'g': "JH IY",
	'h': "EY CH", 'i': "AY", 'j': "JH EY", 'k': "K EY", 'l': "EH L", 'm': "EH M", 'n': "EH N",
	'o': "OW", 'p': "P IY", 'q': "K Y UW", 'r': "AA R", 's': "EH S", 't': "T IY", 'u': "Y UW",
	'v': "V IY", 'w': "D AH B AH L Y UW", 'x': "EH K S", 'y': "W AY", 'z': "Z IY",
}

var (
	g2pCacheMu sync.Mutex
	g2pCache   = map[string][]byte{}
)

// britishRules map British spellings CMUdict lacks to the American ones it
// has ("customisable", "analyse", "colourful").
var britishRules = strings.NewReplacer("isation", "ization", "ise", "ize", "isi", "izi", "yse", "yze",
	"ysi", "yzi", "our", "or", "lled", "led", "lling", "ling", "ller", "ler", "ogue", "og")

// dictPhones looks a word up in CMUdict, also under its American spelling
// and as a regular inflection of a word CMUdict has ("remotes", "boxed",
// "zooming"): an inflected dictionary word was said as such, not misheard.
func dictPhones(lower string) [][]byte {
	p := spelledPhones(lower)
	if p == nil {
		p = inflectedPhones(lower)
	}
	if len(p) > 2 {
		p = p[:2]
	}
	return p
}

func spelledPhones(lower string) [][]byte {
	p := Lookup(lower)
	if p == nil {
		if us := britishRules.Replace(lower); us != lower {
			p = Lookup(us)
		}
	}
	return p
}

// Phone classes that choose the regular -s and -ed endings.
var sibilant, voiceless, alveolar [numPhones]bool

func init() {
	for _, c := range mustPhones("S Z SH ZH CH JH") {
		sibilant[c] = true
	}
	for _, c := range mustPhones("P T K F TH S SH CH") {
		voiceless[c] = true
	}
	for _, c := range mustPhones("T D") {
		alveolar[c] = true
	}
}

// inflectedPhones pronounces "-s", "-es", "-ed" and "-ing" forms of a
// CMUdict word, following the regular English endings.
func inflectedPhones(lower string) [][]byte {
	suffix := func(base [][]byte, end func(last byte) string) [][]byte {
		var out [][]byte
		for _, b := range base {
			out = append(out, append(append([]byte(nil), b...), mustPhones(end(b[len(b)-1]))...))
		}
		return out
	}
	plural := func(last byte) string {
		switch {
		case sibilant[last]:
			return "IH Z"
		case voiceless[last]:
			return "S"
		}
		return "Z"
	}
	past := func(last byte) string {
		switch {
		case alveolar[last]:
			return "IH D"
		case voiceless[last]:
			return "T"
		}
		return "D"
	}
	try := func(stem string, end func(byte) string) [][]byte {
		if len(stem) < 3 {
			return nil
		}
		if base := spelledPhones(stem); base != nil {
			return suffix(base, end)
		}
		return nil
	}
	type rule struct {
		cut, add string
		end      func(byte) string
	}
	for _, r := range []rule{
		{"s", "", plural}, {"es", "", plural}, {"ies", "y", plural},
		{"ed", "", past}, {"ed", "e", past}, {"ied", "y", past},
		{"ing", "", func(byte) string { return "IH NG" }}, {"ing", "e", func(byte) string { return "IH NG" }},
	} {
		if stem, ok := strings.CutSuffix(lower, r.cut); ok {
			if p := try(stem+r.add, r.end); p != nil {
				return p
			}
		}
	}
	return nil
}

// wordPhones returns up to two pronunciations of a lowercase word: CMUdict's,
// else the G2P model's (cached, as the same names recur).
func wordPhones(lower string) (prons [][]byte, dict bool) {
	if p := dictPhones(lower); p != nil {
		return p, true
	}
	g2pCacheMu.Lock()
	p, ok := g2pCache[lower]
	g2pCacheMu.Unlock()
	if !ok {
		p = EmbeddedG2P().Pronounce(lower)
		g2pCacheMu.Lock()
		if len(g2pCache) >= 4096 {
			clear(g2pCache)
		}
		g2pCache[lower] = p
		g2pCacheMu.Unlock()
	}
	if p == nil {
		return nil, false
	}
	return [][]byte{p}, false
}

// transcriptPhones pronounces a word as the recognizer wrote it. A short
// all-capitals word outside CMUdict was heard as letters ("TMZ"), and counts
// as a dictionary word: the recognizer chose that spelling on purpose. An
// apostrophe outside a dictionary word marks a glued fragment ("um'cause"),
// which is not pronounced.
func transcriptPhones(word string) (prons [][]byte, dict bool) {
	lower := strings.ToLower(word)
	if p := dictPhones(lower); p != nil {
		return p, true
	}
	if n := utf8.RuneCountInString(word); n >= 2 && n <= 5 && strings.ToUpper(word) == word {
		if p := letterPhones(lower); p != nil {
			return [][]byte{p}, true
		}
	}
	if strings.ContainsAny(lower, "'’") {
		return nil, false
	}
	return wordPhones(lower)
}

// letterPhones spells a word letter by letter ("gpu" -> JH IY P IY Y UW).
func letterPhones(lower string) []byte {
	var p []byte
	for _, r := range lower {
		name, ok := letterNames[r]
		if !ok {
			return nil
		}
		p = append(p, mustPhones(name)...)
	}
	return p
}

// splitCamel splits "GitHub" into "Git" and "Hub"; other words come back whole.
func splitCamel(word string) []string {
	var parts []string
	start := 0
	runes := []rune(word)
	for i := 1; i < len(runes); i++ {
		if unicode.IsUpper(runes[i]) && unicode.IsLower(runes[i-1]) {
			parts = append(parts, string(runes[start:i]))
			start = i
		}
	}
	return append(parts, string(runes[start:]))
}

// spellingPhones pronounces one written token of a known word.
func spellingPhones(word string, variants int) [][]byte {
	lower := strings.ToLower(word)
	if lower != "" && strings.Trim(lower, "0123456789") == "" {
		var p []byte
		for _, d := range lower {
			p = append(p, Lookup(digitNames[d-'0'])[0]...)
		}
		return [][]byte{p}
	}
	if p := dictPhones(lower); p != nil {
		return p
	}
	var out [][]byte
	if parts := splitCamel(word); len(parts) > 1 {
		var p []byte
		for _, part := range parts {
			pp := Lookup(part)
			if pp == nil {
				p = nil
				break
			}
			p = append(p, pp[0]...)
		}
		if p != nil {
			out = append(out, p)
		}
	}
	if strings.ToUpper(word) == word && len(word) <= 5 {
		if p := letterPhones(lower); p != nil {
			out = append(out, p)
		}
	}
	if p := EmbeddedG2P().PronounceN(lower, max(variants, 1), g2pMargin); p != nil {
		out = append(out, p...)
	}
	return out
}

// pronounceText pronounces a written form or a plain-words hint: every
// combination of its words' pronunciations, up to maxVariants.
func pronounceText(s string, variants int) [][]byte {
	toks := tokenize(s)
	if len(toks) == 0 {
		return nil
	}
	out := [][]byte{nil}
	for _, t := range toks {
		vs := spellingPhones(s[t.start:t.end], variants)
		if len(vs) == 0 {
			return nil
		}
		var next [][]byte
		for _, a := range out {
			for _, v := range vs {
				if len(next) < maxVariants {
					next = append(next, append(append([]byte(nil), a...), v...))
				}
			}
		}
		out = next
	}
	return out
}

type candidate struct {
	first, last int // token range
	target      int
	dist        float64
}

// Apply replaces spans of one to three words that sound like a known word
// and returns the new text with the replacements made, in text order.
func (m *Matcher) Apply(text string) (string, []Fix) {
	if m == nil || len(m.targets) == 0 || text == "" {
		return text, nil
	}
	toks := tokenize(text)
	for k := range toks {
		t := &toks[k]
		t.known = m.known[t.lower]
		t.function = functionWords[t.lower]
		if strings.ContainsAny(t.lower, "0123456789") {
			continue
		}
		t.phones, t.dict = transcriptPhones(text[t.start:t.end])
		if base, ok := cutPossessive(t.lower); ok && !t.dict {
			t.known = t.known || m.known[base]
			n := len(t.lower) - len(base)
			t.possessive = text[t.end-n : t.end] // "'s" as written
			t.phones, t.dict = transcriptPhones(text[t.start : t.end-n])
		}
	}
	row := make([]float32, 2*64)
	var cands []candidate
	for first := range toks {
		for last := first; last < len(toks) && last < first+maxSpan; last++ {
			t := &toks[last]
			if (last > first && t.brk) || t.known || len(t.phones) == 0 {
				break
			}
			if c, ok := m.bestFor(toks, first, last, row); ok {
				cands = append(cands, c)
			}
			if t.possessive != "" {
				break // a possessive ends a span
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
			free = free && !taken[k]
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
		to := m.targets[c.target].written
		from := text[start:end]
		if toks[c.first].sentence {
			to = capitalizeLike(to, from)
		}
		to += toks[c.last].possessive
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

// letterKey keeps the lower-case letters and digits of s ("Hugging Face" -> "huggingface").
func letterKey(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if isWordRune(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// letters is letterKey of the transcript words first..last.
func letters(toks []token, first, last int) string {
	var b strings.Builder
	for k := first; k <= last; k++ {
		b.WriteString(letterKey(toks[k].lower))
	}
	return b.String()
}

func cutPossessive(lower string) (string, bool) {
	for _, suf := range []string{"'s", "’s"} {
		if base, ok := strings.CutSuffix(lower, suf); ok && len(base) >= 3 {
			return base, true
		}
	}
	return "", false
}

// capitalizeLike upper-cases the first letter of to when from starts a
// sentence with a capital and to is written in lower case ("dictatr").
func capitalizeLike(to, from string) string {
	f, _ := utf8.DecodeRuneInString(from)
	r, size := utf8.DecodeRuneInString(to)
	if unicode.IsUpper(f) && unicode.IsLower(r) {
		return string(unicode.ToUpper(r)) + to[size:]
	}
	return to
}

// bestFor finds the closest known pronunciation to toks[first..last].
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
	}
	if thr <= 0 && (hintThr <= 0 || !m.hints) {
		return candidate{}, false
	}
	best := candidate{first: first, last: last, target: -1}
	var buf [maxVariants][]byte
	spans := buf[:1]
	spans[0] = nil
	for k := first; k <= last; k++ {
		var next [][]byte
		for _, a := range spans {
			for _, p := range toks[k].phones {
				if len(next) < maxVariants {
					next = append(next, append(append([]byte(nil), a...), p...))
				}
			}
		}
		spans = next
	}
	var spanLetters string
	for _, sp := range spans {
		if len(sp) < m.opts.MinPhones {
			continue // a fragment ("spe", "cont") is too short to judge
		}
		lo := int(float64(len(sp))*minRatio + 0.999)
		hi := int(float64(len(sp)) / minRatio)
		for h, limit := range [2]float64{thr, hintThr} {
			if limit <= 0 || (h == 0 && edgeFunction) {
				continue
			}
			for _, q := range onsetCompatible[sp[0]] {
				byLen := m.groups[h][q].byLen
				if lo >= len(byLen)-1 {
					continue
				}
				top := min(hi, len(byLen)-2)
				for i := byLen[lo]; i < byLen[top+1]; i++ {
					t := &m.targets[i]
					longer := max(len(sp), len(t.phones))
					if 2*(longer+1) > len(row) {
						continue
					}
					bound := float32(limit * float64(longer))
					if best.target >= 0 {
						bound = min(bound, float32(best.dist*float64(longer)))
					}
					d := distance(sp, t.phones, bound, row)
					if d > bound {
						continue
					}
					dist := float64(d) / float64(longer)
					if best.target >= 0 && (dist > best.dist || (dist == best.dist && i > best.target)) {
						continue
					}
					// An inflection of the known word ("chakras" for "chakra") is
					// what was said, not a mishearing.
					if spanLetters == "" {
						spanLetters = letters(toks, first, last)
					}
					if len(spanLetters) > len(t.letters) && strings.HasPrefix(spanLetters, t.letters) {
						continue
					}
					best.target, best.dist = i, dist
				}
			}
		}
	}
	return best, best.target >= 0
}

// functionWords never start or end a span matched by sound alone: they are
// almost always heard right, and spans built on them ("a Shigen") would
// swallow them.
var functionWords = func() map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(`a an the and or but nor so yet if then than as at by for from in into
		of off on onto out over to up with about after before under upon via is am are was were be been
		being have has had do does did will would shall should can could may might must i me my mine you
		your yours he him his she her hers it its we us our ours they them their theirs this that these
		those who whom whose which what where when why how not no yes all any some each every there here
		just also very too i'm it's that's don't can't won't isn't aren't i've you're we're they're let's
		there's what's okay ok oh well like um uh`) {
		m[w] = true
	}
	return m
}()
