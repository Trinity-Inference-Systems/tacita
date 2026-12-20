package main

import (
	"encoding/json"
	"math"
	"strings"
	"unicode"
	"unicode/utf8"

	"gitlab.com/integral-inference/tacita/internal/phonetic"
	"gitlab.com/integral-inference/tacita/internal/text"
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
	s := strings.TrimSpace(raw)
	if s == "" || flags&fmtRaw != 0 {
		return s
	}
	schizo := flags&fmtSchizo != 0
	if !schizo && flags&fmtSnippets != 0 && len(f.snippets) > 0 {
		if expanded, ok := text.SnippetMatch(s, f.snippets); ok {
			return expanded
		}
	}
	opts := text.Options{
		Words:    f.known.Vocabulary,
		Filler:   flags&fmtFiller != 0,
		Emoji:    !schizo && flags&fmtEmoji != 0,
		Numbers:  !schizo && flags&fmtNumbers != 0,
		Commands: !schizo && flags&fmtCommands != 0,
	}
	if flags&fmtPhonetic != 0 {
		opts.Phonetic = f.known.Matcher()
	}
	cleaned := text.Cleanup(s, opts)
	if schizo {
		return text.Plain(cleaned)
	}
	return cleaned
}

// smartInsert adapts leading spacing and capitalization to the text already
// before the cursor so inline mobile dictation flows seamlessly mid-sentence.
func (f *formatter) smartInsert(beforeCursor, dictated string, isRaw bool) string {
	dictated = strings.TrimSpace(dictated)
	if dictated == "" {
		return ""
	}
	first, _ := utf8.DecodeRuneInString(dictated)
	leadingClosingOrPunct := strings.ContainsRune(",.!?;:)]}”’", first)

	beforeTrim := strings.TrimRight(beforeCursor, " \t")
	needsSpace := false
	if beforeCursor != "" && !leadingClosingOrPunct {
		last, _ := utf8.DecodeLastRuneInString(beforeCursor)
		if !unicode.IsSpace(last) && !strings.ContainsRune("([{\"“‘\n\r", last) {
			needsSpace = true
		}
	}
	midSentence := false
	if !isRaw && beforeTrim != "" {
		last, _ := utf8.DecodeLastRuneInString(beforeTrim)
		if !strings.ContainsRune(".!?\n\r([{\"“‘", last) {
			midSentence = true
		}
	}
	if midSentence {
		dictated = maybeLowercaseFirstWord(dictated, f)
	}
	if needsSpace {
		return " " + dictated
	}
	return dictated
}

func maybeLowercaseFirstWord(s string, f *formatter) string {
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
	if firstWord == "I" || strings.HasPrefix(firstWord, "I'") || strings.HasPrefix(firstWord, "I’") {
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
	return string(unicode.ToLower(r)) + s[size:]
}
