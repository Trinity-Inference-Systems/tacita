package phonetic

import (
	"bufio"
	"bytes"
	"compress/gzip"
	_ "embed"
	"sort"
	"strings"
	"sync"
)

// cmudict.dict.gz is CMUdict as shipped by the PyPI cmudict 1.0.32 package
// (data/CMUDICT-LICENSE); g2p.bin.gz is trained from it by
// experiments/phonetic/train_g2p.py.
var (
	//go:embed data/cmudict.dict.gz
	cmudictGz []byte
	//go:embed data/g2p.bin.gz
	g2pGz []byte
)

// lexicon holds every CMUdict word in sorted order with its pronunciations
// packed into one byte pool.
type lexicon struct {
	words []string
	first []uint32 // pronunciations of words[i] are prons[first[i]:first[i+1]]
	prons []uint32 // pronunciation k is pool[prons[k]:prons[k+1]]
	pool  []byte
}

var (
	lexOnce sync.Once
	lex     *lexicon
	g2pOnce sync.Once
	g2p     *G2P
)

func loadLexicon() *lexicon {
	zr, err := gzip.NewReader(bytes.NewReader(cmudictGz))
	if err != nil {
		panic(err)
	}
	type entry struct {
		word  string
		phons []byte
	}
	entries := make([]entry, 0, 140000)
	sc := bufio.NewScanner(zr)
	for sc.Scan() {
		line := sc.Text()
		if i := strings.IndexByte(line, '#'); i >= 0 {
			line = line[:i]
		}
		word, rest, ok := strings.Cut(strings.TrimSpace(line), " ")
		if !ok {
			continue
		}
		if i := strings.IndexByte(word, '('); i > 0 {
			word = word[:i]
		}
		var ph []byte
		for _, f := range strings.Fields(rest) {
			c, ok := code(f)
			if !ok {
				ph = nil
				break
			}
			ph = append(ph, c)
		}
		if len(ph) > 0 {
			entries = append(entries, entry{strings.ToLower(word), ph})
		}
	}
	if err := sc.Err(); err != nil {
		panic(err)
	}
	sort.SliceStable(entries, func(i, j int) bool { return entries[i].word < entries[j].word })
	l := &lexicon{}
	for i, e := range entries {
		if i == 0 || e.word != entries[i-1].word {
			l.words = append(l.words, e.word)
			l.first = append(l.first, uint32(len(l.prons)))
		} else if dup(l, e.phons) {
			continue // a variant that differed only in stress
		}
		l.prons = append(l.prons, uint32(len(l.pool)))
		l.pool = append(l.pool, e.phons...)
	}
	l.first = append(l.first, uint32(len(l.prons)))
	l.prons = append(l.prons, uint32(len(l.pool)))
	return l
}

// dup reports whether p equals a pronunciation already stored for the last word.
func dup(l *lexicon, p []byte) bool {
	for k := l.first[len(l.first)-1]; int(k) < len(l.prons); k++ {
		end := uint32(len(l.pool))
		if int(k)+1 < len(l.prons) {
			end = l.prons[k+1]
		}
		if bytes.Equal(l.pool[l.prons[k]:end], p) {
			return true
		}
	}
	return false
}

func dictionary() *lexicon {
	lexOnce.Do(func() { lex = loadLexicon() })
	return lex
}

// EmbeddedG2P returns the G2P model built into the binary, loaded on first use.
func EmbeddedG2P() *G2P {
	g2pOnce.Do(func() {
		g, err := LoadG2P(bytes.NewReader(g2pGz))
		if err != nil {
			panic(err)
		}
		g2p = g
	})
	return g2p
}

// Lookup returns the CMUdict pronunciations of word (any case, stress
// removed), or nil when CMUdict lacks it. The slices must not be modified.
func Lookup(word string) [][]byte {
	l := dictionary()
	w := strings.ToLower(strings.ReplaceAll(word, "’", "'"))
	i := sort.SearchStrings(l.words, w)
	if i == len(l.words) || l.words[i] != w {
		return nil
	}
	var out [][]byte
	for k := l.first[i]; k < l.first[i+1]; k++ {
		out = append(out, l.pool[l.prons[k]:l.prons[k+1]])
	}
	return out
}

// Pronounce returns CMUdict's pronunciations of a word, or one predicted by
// the embedded G2P model when CMUdict lacks it.
func Pronounce(word string) [][]byte {
	if p := Lookup(word); p != nil {
		return p
	}
	if p := EmbeddedG2P().Pronounce(word); p != nil {
		return [][]byte{p}
	}
	return nil
}
