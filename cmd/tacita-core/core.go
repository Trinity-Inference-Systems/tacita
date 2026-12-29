package main

import (
	"encoding/json"
	"math"
	"strings"
	"sync"
	"sync/atomic"
	"unicode"
	"unicode/utf8"

	"gitlab.com/integral-inference/tacita/internal/hextm"
	"gitlab.com/integral-inference/tacita/internal/phonetic"
	"gitlab.com/integral-inference/tacita/internal/text"
	"golang.org/x/text/unicode/norm"
)

const (
	fmtFiller   int32 = 1 << 0
	fmtNumbers  int32 = 1 << 1
	fmtEmoji    int32 = 1 << 2
	fmtCommands int32 = 1 << 3
	fmtPhonetic int32 = 1 << 4
	fmtSnippets int32 = 1 << 5
	fmtSchizo   int32 = 1 << 6
	fmtRaw      int32 = 1 << 7
)

const (
	levelTarget = 0.708
	maxGainDB   = 30.0
	levelBins   = 101
	minVoiceRMS = 3e-4
)

// normalizeAudioInPlace matches internal/audio.Normalized: raises the 99.9th
// percentile magnitude to -3 dBFS with at most +30 dB of gain and never any
// attenuation, ignoring isolated clicks.
func normalizeAudioInPlace(samples []float32) {
	if len(samples) == 0 {
		return
	}
	var hist [levelBins]int
	for i, s := range samples {
		v := float64(s)
		if math.IsNaN(v) || math.IsInf(v, 0) {
			samples[i] = 0
			continue
		}
		a := math.Abs(v)
		if a <= 0 {
			continue
		}
		b := int(math.Ceil(20 * math.Log10(a)))
		hist[min(levelBins-1, max(0, b+levelBins-1))]++
	}
	level, above := 0.0, 0
	for b := levelBins - 1; b >= 0; b-- {
		above += hist[b]
		if above > len(samples)/1000 {
			level = math.Pow(10, float64(b-levelBins+1)/20)
			break
		}
	}
	if level == 0 {
		return
	}
	gain := min(levelTarget/level, math.Pow(10, maxGainDB/20.0))
	if gain < 1.12 {
		return
	}
	for i, s := range samples {
		v := float64(s)
		if math.IsNaN(v) || math.IsInf(v, 0) {
			samples[i] = 0
			continue
		}
		samples[i] = float32(max(-1, min(1, v*gain)))
	}
}

// speechGatedLevel computes a smooth 0..1 waveform bar amplitude gated above
// the adaptive room noise floor, matching desktop Tacita's calm idle waveform.
func speechGatedLevel(samples []float32, floor *float32) float32 {
	if len(samples) == 0 {
		return 0
	}
	var sum float64
	valid := 0
	for _, s := range samples {
		v := float64(s)
		if math.IsNaN(v) || math.IsInf(v, 0) {
			continue
		}
		sum += v * v
		valid++
	}
	if valid == 0 {
		return 0
	}
	r := math.Sqrt(sum / float64(valid))
	f := float64(*floor)
	if math.IsNaN(f) || math.IsInf(f, 0) || f < 0 {
		f = 0
	}
	q := max(r, 1e-5)
	if f <= 0 || q < f {
		f = q
	} else {
		f += 0.015 * (q - f)
	}
	*floor = float32(f)

	gate := max(2.5*f, minVoiceRMS)
	if r <= gate {
		return 0
	}
	// Map dB above noise floor into 0..1 with perceptual compression.
	db := 20 * math.Log10(r/gate)
	v := db / 36.0
	if v < 0 || math.IsNaN(v) {
		return 0
	}
	if v > 1 {
		return 1
	}
	return float32(v)
}

type cjkPack struct {
	valid    *hextm.SortedLineIndex
	readings *hextm.SortedLineIndex
}

func (c *cjkPack) close() {
	if c == nil {
		return
	}
	if c.valid != nil {
		_ = c.valid.Close()
	}
	if c.readings != nil {
		_ = c.readings.Close()
	}
}

type langpackCache struct {
	mu      sync.RWMutex
	dir     string
	readers map[string]*hextm.Reader
	cjk     map[string]*cjkPack
	gen     atomic.Uint64
}

var sharedLangpacks = &langpackCache{
	readers: map[string]*hextm.Reader{},
	cjk:     map[string]*cjkPack{},
}

func setLangpackDir(dir string) {
	dir = strings.TrimSpace(dir)
	sharedLangpacks.mu.Lock()
	defer sharedLangpacks.mu.Unlock()
	if sharedLangpacks.dir == dir {
		return
	}
	for k, r := range sharedLangpacks.readers {
		if r != nil {
			_ = r.Close()
		}
		delete(sharedLangpacks.readers, k)
	}
	for k, c := range sharedLangpacks.cjk {
		c.close()
		delete(sharedLangpacks.cjk, k)
	}
	sharedLangpacks.dir = dir
	sharedLangpacks.gen.Add(1)
}

func evictLangpack(lang string) {
	lang = strings.ToLower(strings.TrimSpace(lang))
	sharedLangpacks.mu.Lock()
	defer sharedLangpacks.mu.Unlock()
	if lang == "" || lang == "*" {
		for k, r := range sharedLangpacks.readers {
			if r != nil {
				_ = r.Close()
			}
			delete(sharedLangpacks.readers, k)
		}
		for k, c := range sharedLangpacks.cjk {
			c.close()
			delete(sharedLangpacks.cjk, k)
		}
	} else {
		if r, ok := sharedLangpacks.readers[lang]; ok {
			if r != nil {
				_ = r.Close()
			}
			delete(sharedLangpacks.readers, lang)
		}
		if c, ok := sharedLangpacks.cjk[lang]; ok {
			c.close()
			delete(sharedLangpacks.cjk, lang)
		}
	}
	sharedLangpacks.gen.Add(1)
}

func openCJKPack(dir, lang string) *cjkPack {
	sub := dir
	validName := lang + ".valid"
	readName := "zh.unihan"
	if lang == "ja" {
		readName = "ja.readings"
	}
	vp := sub + "/" + validName
	rp := sub + "/" + readName
	if _, err := hextm.OpenSortedLineIndex(vp); err != nil {
		vp = sub + "/" + lang + "/" + validName
		rp = sub + "/" + lang + "/" + readName
	}
	vIdx, vErr := hextm.OpenSortedLineIndex(vp)
	rIdx, rErr := hextm.OpenSortedLineIndex(rp)
	if vErr != nil && rErr != nil {
		return nil
	}
	return &cjkPack{valid: vIdx, readings: rIdx}
}

func getCJKPack(lang string) (*cjkPack, uint64) {
	lang = strings.ToLower(strings.TrimSpace(lang))
	sharedLangpacks.mu.RLock()
	dir := sharedLangpacks.dir
	p, cached := sharedLangpacks.cjk[lang]
	gen := sharedLangpacks.gen.Load()
	sharedLangpacks.mu.RUnlock()
	if dir == "" {
		return nil, gen
	}
	if cached {
		return p, gen
	}
	loaded := openCJKPack(dir, lang)
	sharedLangpacks.mu.Lock()
	if sharedLangpacks.dir != dir {
		sharedLangpacks.mu.Unlock()
		loaded.close()
		return nil, sharedLangpacks.gen.Load()
	}
	if existing, ok := sharedLangpacks.cjk[lang]; ok {
		sharedLangpacks.mu.Unlock()
		loaded.close()
		return existing, sharedLangpacks.gen.Load()
	}
	sharedLangpacks.cjk[lang] = loaded
	gen = sharedLangpacks.gen.Load()
	sharedLangpacks.mu.Unlock()
	return loaded, gen
}

func getLangpack(lang string) (*hextm.Reader, uint64) {
	lang = strings.ToLower(strings.TrimSpace(lang))
	if lang == "" || lang == "unknown" {
		return nil, 0
	}
	sharedLangpacks.mu.RLock()
	dir := sharedLangpacks.dir
	r, cached := sharedLangpacks.readers[lang]
	gen := sharedLangpacks.gen.Load()
	sharedLangpacks.mu.RUnlock()
	if dir == "" {
		return nil, gen
	}
	if cached {
		return r, gen
	}
	loaded, err := hextm.OpenDir(dir, lang)
	if err != nil {
		loaded = nil
	}
	sharedLangpacks.mu.Lock()
	if sharedLangpacks.dir != dir {
		sharedLangpacks.mu.Unlock()
		if loaded != nil {
			_ = loaded.Close()
		}
		return nil, sharedLangpacks.gen.Load()
	}
	if existing, ok := sharedLangpacks.readers[lang]; ok {
		sharedLangpacks.mu.Unlock()
		if loaded != nil {
			_ = loaded.Close()
		}
		return existing, sharedLangpacks.gen.Load()
	}
	sharedLangpacks.readers[lang] = loaded
	gen = sharedLangpacks.gen.Load()
	sharedLangpacks.mu.Unlock()
	return loaded, gen
}

type formatter struct {
	known    *text.Known
	snippets map[string]string
	terms    map[string]bool
}

func parseJSONMap(raw string) map[string]string {
	out := map[string]string{}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return out
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return out
	}
	for k, v := range m {
		if s, ok := v.(string); ok {
			out[k] = s
		}
	}
	return out
}

func newFormatter(vocabJSON, wordsJSON, snippetsJSON string) *formatter {
	vocab := parseJSONMap(vocabJSON)
	words := parseJSONMap(wordsJSON)
	snippets := parseJSONMap(snippetsJSON)
	known := text.NewKnown(words, vocab, phonetic.DefaultOptions())
	terms := map[string]bool{}
	for _, t := range known.Terms() {
		terms[strings.ToLower(t)] = true
	}
	return &formatter{known: known, snippets: snippets, terms: terms}
}

func (f *formatter) warm() {
	if f != nil && f.known != nil {
		_ = f.known.Matcher()
	}
}

func checkVocabularyJSON(vocabJSON string) string {
	problems := text.CheckVocabulary(parseJSONMap(vocabJSON))
	if problems == nil {
		problems = []string{}
	}
	b, err := json.Marshal(problems)
	if err != nil {
		return "[]"
	}
	return string(b)
}

func (f *formatter) promptVocabulary() map[string]string {
	out := map[string]string{}
	if f == nil || f.known == nil {
		return out
	}
	values := map[string]bool{}
	for k, v := range f.known.Vocabulary {
		out[k] = v
		values[v] = true
	}
	for _, t := range f.known.Terms() {
		if !values[t] {
			out[t] = t
		}
	}
	return out
}

func (f *formatter) polishPromptJSON(primary string) string {
	sys, usr := text.PolishPrompt(primary, "", f.promptVocabulary())
	b, err := json.Marshal(struct {
		System string `json:"system"`
		User   string `json:"user"`
	}{System: sys, User: usr})
	if err != nil {
		return "{}"
	}
	return string(b)
}

func (f *formatter) polishGuard(cleaned, rawPolished string) string {
	guarded := text.PolishGuard(cleaned, rawPolished)
	var terms []string
	if f != nil && f.known != nil {
		terms = f.known.Terms()
	}
	out, _ := text.PolishKeeps(strings.TrimSpace(cleaned), guarded, terms)
	return out
}

func (f *formatter) format(raw string, flags int32) string {
	return f.formatLang(raw, flags, "en")
}

func (f *formatter) formatLang(raw string, flags int32, lang string) string {
	s := strings.TrimSpace(norm.NFC.String(raw))
	if s == "" || flags&fmtRaw != 0 {
		return s
	}
	effectiveLang := "en"
	if lang != "" {
		effectiveLang = text.ResolveLanguage(lang, s)
	}
	schizo := flags&fmtSchizo != 0
	if !schizo && flags&fmtSnippets != 0 && len(f.snippets) > 0 {
		if expanded, ok := text.SnippetMatch(s, f.snippets); ok {
			return expanded
		}
	}
	opts := text.Options{
		Words:    f.known.ExplicitWords(),
		Filler:   flags&fmtFiller != 0,
		Emoji:    !schizo && flags&fmtEmoji != 0,
		Numbers:  !schizo && flags&fmtNumbers != 0,
		Commands: !schizo && flags&fmtCommands != 0,
		Lang:     effectiveLang,
	}
	if opts.Commands && effectiveLang == "en" {
		if reader, _ := getLangpack("en"); reader != nil {
			opts.BigramCost = func(prev, next string) (float64, bool) {
				a, okA := reader.IndexOf(prev)
				if !okA {
					return 0, false
				}
				b, okB := reader.IndexOf(next)
				if !okB {
					return 0, false
				}
				return reader.BigramCost(a, b)
			}
		}
	}
	if flags&fmtPhonetic != 0 {
		if effectiveLang == "en" {
			opts.Phonetic = f.known.Matcher()
		} else if effectiveLang == "zh" || effectiveLang == "ja" {
			cp, gen := getCJKPack(effectiveLang)
			var dictLookup func(string) bool
			var readLookup func(string) []string
			if cp != nil {
				if cp.valid != nil {
					dictLookup = cp.valid.Contains
				}
				if cp.readings != nil {
					rIdx := cp.readings
					readLookup = func(k string) []string {
						v, ok := rIdx.LookupValue(k)
						if !ok || v == "" {
							return nil
						}
						return strings.Split(v, ",")
					}
				}
			}
			opts.IPAPhonetic = f.known.IPAMatcherWithReadings(effectiveLang, dictLookup, readLookup, gen)
		} else if effectiveLang != "unknown" {
			reader, gen := getLangpack(effectiveLang)
			var lookup func(string) bool
			if reader != nil {
				lookup = reader.Contains
			}
			opts.IPAPhonetic = f.known.IPAMatcher(effectiveLang, lookup, gen)
		}
	}
	cleaned := text.Cleanup(s, opts)
	if schizo {
		return text.PlainForLang(cleaned, effectiveLang)
	}
	return cleaned
}

// smartInsert adapts leading spacing and capitalization to the text already
// before the cursor so inline mobile dictation flows seamlessly mid-sentence.
func (f *formatter) smartInsert(beforeCursor, dictated string, isRaw bool) string {
	return f.smartInsertLang(beforeCursor, dictated, isRaw, "en")
}

func (f *formatter) smartInsertLang(beforeCursor, dictated string, isRaw bool, lang string) string {
	dictated = strings.TrimSpace(norm.NFC.String(dictated))
	if dictated == "" {
		return ""
	}
	beforeCursor = norm.NFC.String(beforeCursor)
	effectiveLang := "en"
	if lang != "" {
		effectiveLang = text.ResolveLanguage(lang, dictated)
		if effectiveLang == "unknown" && beforeCursor != "" {
			effectiveLang = text.ResolveLanguage(lang, beforeCursor+" "+dictated)
		}
	}

	first, _ := utf8.DecodeRuneInString(dictated)
	leadingClosingOrPunct := strings.ContainsRune(",.!?;:)]}”’»，。！？；：、）」』】》〉،؛؟", first)

	beforeTrim := strings.TrimRight(beforeCursor, " \t")
	needsSpace := false
	if beforeCursor != "" && !leadingClosingOrPunct {
		last, _ := utf8.DecodeLastRuneInString(beforeCursor)
		if !unicode.IsSpace(last) &&
			!strings.ContainsRune("([{\"“‘„«¿¡（「『【《〈\n\r", last) &&
			!text.IsCJKNoSpaceRune(last) &&
			!text.IsCJKNoSpaceRune(first) {
			needsSpace = true
		}
	}
	midSentence := false
	if !isRaw && beforeTrim != "" && !text.IsUncasedLanguage(effectiveLang) {
		last, _ := utf8.DecodeLastRuneInString(beforeTrim)
		endsGreekQ := (effectiveLang == "el" && (last == ';' || last == '\u037E'))
		if !endsGreekQ && !strings.ContainsRune(".!?\n\r([{\"“‘„«¿¡。！？؟（「『【《〈", last) {
			midSentence = true
		}
	}
	if midSentence {
		dictated = maybeLowercaseFirstWord(dictated, f, effectiveLang)
	}
	if needsSpace {
		return " " + dictated
	}
	return dictated
}

func maybeLowercaseFirstWord(s string, f *formatter, lang string) string {
	r, size := utf8.DecodeRuneInString(s)
	if !unicode.IsUpper(r) {
		return s
	}
	// Extract the leading word token to detect "I", "I'm", acronyms, or known proper nouns.
	end := size
	for end < len(s) {
		nr, ns := utf8.DecodeRuneInString(s[end:])
		if !unicode.IsLetter(nr) && !unicode.IsDigit(nr) && nr != '\'' && nr != '’' {
			break
		}
		end += ns
	}
	firstWord := s[:end]
	// Protect English "I" / "I'm" / "I'll" only in English/unknown (in Polish "I" means "and").
	if (lang == "" || lang == "en" || lang == "unknown") &&
		(firstWord == "I" || strings.HasPrefix(firstWord, "I'") || strings.HasPrefix(firstWord, "I’")) {
		return s
	}
	// Preserve acronyms ("API", "HTTP") or internal camel/Pascal case ("iPhone", "GitLab").
	for _, nr := range firstWord[size:] {
		if unicode.IsUpper(nr) {
			return s
		}
	}
	// Preserve explicitly configured Vocabulary/Words entries.
	if f != nil && f.terms[strings.ToLower(firstWord)] {
		return s
	}
	// Consult <lang>.capitals when a Language Pack is loaded:
	// - German: keep nouns (pct >= 50) capitalized; safely lowercase non-nouns (< 50).
	// - Other EU languages: keep strong proper nouns (pct >= 95, e.g. Paris, Warszawa, Москва).
	if reader, _ := getLangpack(lang); reader != nil && reader.CapitalsCount() > 0 {
		if pct, ok := reader.CapitalizationPct(firstWord); ok {
			if lang == "de" {
				if pct >= 50 {
					return s
				}
				return string(unicode.ToLower(r)) + s[size:]
			}
			if pct >= 95 {
				return s
			}
		} else if lang == "de" && reader.Contains(firstWord) {
			// Known German dictionary word with < 50% mid-sentence capitalization -> safe lowercase.
			return string(unicode.ToLower(r)) + s[size:]
		}
	}
	// Fallback when de.capitals is not downloaded: only lowercase closed-class non-noun words.
	if lang == "de" && !text.IsSafeLowercaseGerman(firstWord) {
		return s
	}
	return string(unicode.ToLower(r)) + s[size:]
}
