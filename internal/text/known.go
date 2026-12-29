package text

import (
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"gitlab.com/integral-inference/tacita/internal/phonetic"
	"gitlab.com/integral-inference/tacita/internal/phonetic/ipa"
)

// Known holds the user's known words: the Words list (words.json, written
// form -> optional sounds-like) plus every spelling custom words produce,
// with their misheard keys as sounds-like hints.
type Known struct {
	Vocabulary    map[string]string // custom words as loaded
	Words         map[string]string // the Words list as loaded
	VocabularyErr error             // custom words could not be read
	WordsErr      error             // the Words list could not be read
	Problems      []string          // custom-word entries that never take effect

	entries []phonetic.Entry
	terms   []string
	opts    phonetic.Options
	once    sync.Once
	matcher *phonetic.Matcher

	ipaMu       sync.Mutex
	ipaMatchers map[string]*ipa.Matcher
}

// SplitSoundsLike splits a sounds-like value into hints: alternatives are
// separated by ";", "|" or "," outside brackets ("or thank, [AO1 R TH AE2 NG K]").
func SplitSoundsLike(v string) []string {
	var out []string
	depth, start := 0, 0
	flush := func(end int) {
		if s := strings.TrimSpace(v[start:end]); s != "" {
			out = append(out, s)
		}
	}
	for i, r := range v {
		switch r {
		case '[':
			depth++
		case ']':
			depth = max(depth-1, 0)
		case ';', '|', ',':
			if depth == 0 {
				flush(i)
				start = i + 1
			}
		}
	}
	flush(len(v))
	return out
}

// KnownEntries merges the Words list and custom words into matcher entries.
// A written form listed in both, in any case, keeps the Words list's
// spelling and gains the misheard keys as hints. Order is deterministic.
func KnownEntries(words, vocabulary map[string]string) []phonetic.Entry {
	var entries []phonetic.Entry
	index := map[string]int{}
	add := func(written string, hints ...string) {
		written = strings.TrimSpace(written)
		if written == "" || !strings.ContainsFunc(written, isWordRune) {
			return
		}
		low := strings.ToLower(written)
		i, ok := index[low]
		if !ok {
			i = len(entries)
			index[low] = i
			entries = append(entries, phonetic.Entry{Written: written})
		}
		for _, h := range hints {
			if h = strings.TrimSpace(h); h != "" && !strings.EqualFold(h, written) {
				entries[i].SoundsLike = append(entries[i].SoundsLike, h)
			}
		}
	}
	keys := make([]string, 0, len(words))
	for k := range words {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		add(k, SplitSoundsLike(words[k])...)
	}
	misheard := map[string][]string{}
	for k, v := range vocabulary {
		misheard[v] = append(misheard[v], k)
	}
	values := make([]string, 0, len(misheard))
	for v := range misheard {
		values = append(values, v)
	}
	sort.Strings(values)
	for _, v := range values {
		sort.Strings(misheard[v])
		add(v, misheard[v]...)
	}
	return entries
}

// NewKnown builds known words from loaded maps; the phonetic matcher is
// built on first use.
func NewKnown(words, vocabulary map[string]string, opts phonetic.Options) *Known {
	k := &Known{Vocabulary: vocabulary, Words: words, opts: opts, entries: KnownEntries(words, vocabulary)}
	for _, e := range k.entries {
		k.terms = append(k.terms, e.Written)
	}
	return k
}

// Terms returns every known written form (Words list keys and custom-word
// spellings), deduplicated ignoring case.
func (k *Known) Terms() []string {
	if k == nil {
		return nil
	}
	return k.terms
}

// Entries returns the phonetic entries merged from the Words list and custom words.
func (k *Known) Entries() []phonetic.Entry {
	if k == nil {
		return nil
	}
	return k.entries
}

// ExplicitWords returns Vocabulary merged with any non-phonetic (punctuation/symbol)
// Words entries that have explicit non-IPA SoundsLike aliases, so adding a punctuation
// entry in Words (e.g. Written="—", SoundsLike="long dash") works identically on Go
// and Swift standalone.
func (k *Known) ExplicitWords() map[string]string {
	if k == nil {
		return nil
	}
	var out map[string]string
	for key, val := range k.Vocabulary {
		if out == nil {
			out = make(map[string]string, len(k.Vocabulary))
		}
		out[key] = val
	}
	for written, rawHints := range k.Words {
		w := strings.TrimSpace(written)
		if w == "" || strings.ContainsFunc(w, isWordRune) {
			continue
		}
		for _, alias := range SplitSoundsLike(rawHints) {
			if alias == "" || strings.HasPrefix(alias, "[") {
				continue
			}
			if out == nil {
				out = map[string]string{}
			}
			if _, exists := out[alias]; !exists {
				out[alias] = w
			}
		}
	}
	return out
}

// Matcher returns the phonetic matcher for these words, building it on the
// first call; it is nil when there are no known words.
func (k *Known) Matcher() *phonetic.Matcher {
	if k == nil || len(k.entries) == 0 {
		return nil
	}
	k.once.Do(func() { k.matcher = phonetic.New(k.entries, k.opts) })
	return k.matcher
}

// IPAMatcher returns a cached 30-language Epitran-IPA + PanPhon / CJK homophone
// matcher for lang, guarded by dictLookup (e.g. <lang>.hextm or <lang>.valid)
// and optional readingLookup (zh.unihan / ja.readings) when available.
func (k *Known) IPAMatcher(lang string, dictLookup func(string) bool, dictGen uint64) *ipa.Matcher {
	return k.IPAMatcherWithReadings(lang, dictLookup, nil, dictGen)
}

// IPAMatcherWithReadings extends IPAMatcher with zero-copy CJK reading lookup (zh.unihan / ja.readings).
func (k *Known) IPAMatcherWithReadings(lang string, dictLookup func(string) bool, readingLookup func(string) []string, dictGen uint64) *ipa.Matcher {
	if k == nil || len(k.entries) == 0 || lang == "" || lang == "en" || lang == "unknown" {
		return nil
	}
	hasDict := "0"
	if dictLookup != nil {
		hasDict = "1"
	}
	hasRead := "0"
	if readingLookup != nil {
		hasRead = "1"
	}
	cacheKey := lang + ":" + hasDict + ":" + hasRead + ":" + strconv.FormatUint(dictGen, 10)
	k.ipaMu.Lock()
	defer k.ipaMu.Unlock()
	if k.ipaMatchers == nil {
		k.ipaMatchers = map[string]*ipa.Matcher{}
	}
	if m, ok := k.ipaMatchers[cacheKey]; ok {
		return m
	}
	entries := make([]ipa.Entry, len(k.entries))
	for i, e := range k.entries {
		entries[i] = ipa.Entry{Written: e.Written, SoundsLike: e.SoundsLike}
	}
	opts := ipa.DefaultOptions()
	opts.DictLookup = dictLookup
	opts.ReadingLookup = readingLookup
	m := ipa.NewMatcher(lang, entries, opts)
	// Evict stale entries for this language on generation bump.
	prefix := lang + ":"
	for ck := range k.ipaMatchers {
		if strings.HasPrefix(ck, prefix) {
			delete(k.ipaMatchers, ck)
		}
	}
	k.ipaMatchers[cacheKey] = m
	return m
}

type fileStamp struct {
	path    string
	exists  bool
	size    int64
	modTime time.Time
}

func stamp(path string) fileStamp {
	s := fileStamp{path: path}
	if fi, err := os.Stat(path); err == nil {
		s.exists, s.size, s.modTime = true, fi.Size(), fi.ModTime()
	}
	return s
}

// KnownCache keeps the known words until the Words list or custom-words
// file changes, so files are read and the matcher built once per change
// rather than once per dictation.
type KnownCache struct {
	Options phonetic.Options // zero = phonetic.DefaultOptions()

	mu           sync.Mutex
	words, vocab fileStamp
	known        *Known
}

// Load returns the known words for the two files. reloaded reports that
// they were read in this call, so callers can report Errors and Problems
// once per change.
func (c *KnownCache) Load(wordsPath, vocabPath string) (k *Known, reloaded bool) {
	ws, vs := stamp(wordsPath), stamp(vocabPath)
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.known != nil && ws == c.words && vs == c.vocab {
		return c.known, false
	}
	words, werr := LoadMap(wordsPath)
	vocab, verr := LoadMap(vocabPath)
	opts := c.Options
	if opts == (phonetic.Options{}) {
		opts = phonetic.DefaultOptions()
	}
	k = NewKnown(words, vocab, opts)
	k.WordsErr, k.VocabularyErr = werr, verr
	k.Problems = CheckVocabulary(vocab)
	c.words, c.vocab, c.known = ws, vs, k
	return k, true
}
