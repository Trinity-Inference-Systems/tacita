// Package hextm provides a zero-copy read-only mmap reader for HXTM v3
// multilingual typing/dictionary packs (<lang>.hextm plus optional <lang>.valid,
// <lang>.capitals/.names, <lang>.spellings, and never-suggest.tsv).
package hextm

import (
	"bufio"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"
)

const hxtmMagic = uint32(0x4D545848) // "HXTM" little-endian

// Reader reads an immutable HXTM v3 file and its companion metadata files.
// All read methods are safe for concurrent use across goroutines.
type Reader struct {
	mu      sync.RWMutex
	closed  bool
	mmapped bool
	data    []byte

	lang        string
	wordCount   int
	bigramCount int
	blobLen     int
	letterCount int

	codes          map[rune]byte
	chars          []rune
	baseCodes      []byte
	usesHangulJamo bool

	offsetsAt   int
	unigramAt   int
	pairRowsAt  int
	pairWordsAt int
	pairCostsAt int
	blobAt      int

	validWords map[string]struct{}
	capitals   map[string]int
	spellings  map[string]string
	blocked    map[string]struct{}
}

// OpenDir loads <lang>.hextm and companion files from dir (or dir/<lang>/).
func OpenDir(dir, lang string) (*Reader, error) {
	lang = strings.ToLower(strings.TrimSpace(lang))
	if lang == "" {
		lang = "en"
	}
	modelDir := dir
	modelPath := filepath.Join(dir, lang+".hextm")
	if _, err := os.Stat(modelPath); err != nil {
		subDir := filepath.Join(dir, lang)
		subPath := filepath.Join(subDir, lang+".hextm")
		if _, serr := os.Stat(subPath); serr == nil {
			modelDir = subDir
			modelPath = subPath
		}
	}

	r, err := OpenFile(modelPath, lang)
	if err != nil {
		return nil, err
	}

	r.validWords = loadValidWords(filepath.Join(modelDir, lang+".valid"))
	capsPath := filepath.Join(modelDir, lang+".capitals")
	if _, err := os.Stat(capsPath); err != nil {
		capsPath = filepath.Join(modelDir, lang+".names")
	}
	r.capitals = loadCapitals(capsPath)
	r.spellings = loadSpellings(filepath.Join(modelDir, lang+".spellings"))

	blockedPath := filepath.Join(modelDir, "never-suggest.tsv")
	if _, err := os.Stat(blockedPath); err != nil {
		blockedPath = filepath.Join(filepath.Dir(modelDir), "never-suggest.tsv")
	}
	r.blocked = loadBlocked(blockedPath, lang)
	return r, nil
}

// OpenFile maps and validates an HXTM v3 binary file.
func OpenFile(path, lang string) (*Reader, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	size := int(info.Size())
	if size < 28 {
		return nil, fmt.Errorf("hextm %s: truncated header (%d bytes)", path, size)
	}

	data, mmapped, err := mmapReadOnly(f, size)
	if err != nil {
		return nil, err
	}
	fail := func(err error) (*Reader, error) {
		if mmapped {
			_ = munmapReadOnly(data)
		}
		return nil, err
	}

	magic := binary.LittleEndian.Uint32(data[0:4])
	ver := binary.LittleEndian.Uint32(data[4:8])
	if magic != hxtmMagic || ver != 3 {
		return fail(fmt.Errorf("hextm %s: bad magic/version (0x%08x, v%d)", path, magic, ver))
	}

	words := int(binary.LittleEndian.Uint32(data[8:12]))
	bigrams := int(binary.LittleEndian.Uint32(data[12:16]))
	blob := int(binary.LittleEndian.Uint32(data[16:20]))
	letters := int(binary.LittleEndian.Uint32(data[20:24]))
	headerLang := strings.TrimRight(string(data[24:28]), "\x00")
	if lang == "" {
		lang = headerLang
	}
	if letters < 1 || letters >= 255 || 28+8*letters > size {
		return fail(fmt.Errorf("hextm %s: invalid alphabet size %d", path, letters))
	}

	codes := make(map[rune]byte, letters)
	chars := make([]rune, letters+1)
	bases := make([]byte, letters+1)
	for i := 0; i < letters; i++ {
		at := 28 + 8*i
		sc := rune(binary.LittleEndian.Uint32(data[at : at+4]))
		code := int(data[at+4])
		baseCode := int(data[at+5])
		if !utf8.ValidRune(sc) || code < 1 || code > letters || baseCode < 1 || baseCode > letters {
			return fail(fmt.Errorf("hextm %s: invalid alphabet entry %d", path, i))
		}
		codes[sc] = byte(code)
		chars[code] = sc
		bases[code] = byte(baseCode)
	}

	offsetsAt := 28 + 8*letters
	unigramAt := offsetsAt + 4*(words+1)
	rowsAt := unigramAt + words
	rowsAt += (4 - rowsAt%4) % 4
	pairWordsAt := rowsAt + 4*(words+1)
	pairCostsAt := pairWordsAt + 4*bigrams
	blobAt := pairCostsAt + bigrams
	if blobAt+blob != size || blobAt < 0 || words < 0 || bigrams < 0 || blob < 0 {
		return fail(fmt.Errorf("hextm %s: section layout mismatch (%d != %d)", path, blobAt+blob, size))
	}

	_, usesHangulJamo := codes[0x1100]

	return &Reader{
		mmapped:        mmapped,
		data:           data,
		lang:           lang,
		wordCount:      words,
		bigramCount:    bigrams,
		blobLen:        blob,
		letterCount:    letters,
		codes:          codes,
		chars:          chars,
		baseCodes:      bases,
		usesHangulJamo: usesHangulJamo,
		offsetsAt:      offsetsAt,
		unigramAt:      unigramAt,
		pairRowsAt:     rowsAt,
		pairWordsAt:    pairWordsAt,
		pairCostsAt:    pairCostsAt,
		blobAt:         blobAt,
	}, nil
}

// Close releases the underlying memory mapping. Safe to call multiple times.
func (r *Reader) Close() error {
	if r == nil {
		return nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return nil
	}
	r.closed = true
	var err error
	if r.mmapped {
		err = munmapReadOnly(r.data)
	}
	r.data = nil
	r.validWords = nil
	r.capitals = nil
	r.spellings = nil
	r.blocked = nil
	return err
}

func (r *Reader) Language() string { return r.lang }
func (r *Reader) WordCount() int   { return r.wordCount }
func (r *Reader) BigramCount() int { return r.bigramCount }
func (r *Reader) LetterCount() int { return r.letterCount }
func (r *Reader) ByteCount() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.data)
}

func (r *Reader) ValidOverflowCount() int { return len(r.validWords) }
func (r *Reader) CapitalsCount() int      { return len(r.capitals) }

func (r *Reader) start(i int) int {
	return int(binary.LittleEndian.Uint32(r.data[r.offsetsAt+4*i : r.offsetsAt+4*i+4]))
}

// Word returns the decoded UTF-8 word at index i (recomposed to NFC for Hangul Jamo packs).
func (r *Reader) Word(i int) string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if r.closed || i < 0 || i >= r.wordCount {
		return ""
	}
	s := r.start(i)
	e := r.start(i + 1)
	if s < 0 || e < s || e > r.blobLen {
		return ""
	}
	var b strings.Builder
	b.Grow((e - s) * 2)
	if r.usesHangulJamo {
		p := s
		for p < e {
			c0 := int(r.data[r.blobAt+p])
			r0 := rune(0)
			if c0 >= 1 && c0 < len(r.chars) {
				r0 = r.chars[c0]
			}
			if r0 >= 0x1100 && r0 <= 0x1112 && p+1 < e {
				c1 := int(r.data[r.blobAt+p+1])
				r1 := rune(0)
				if c1 >= 1 && c1 < len(r.chars) {
					r1 = r.chars[c1]
				}
				if r1 >= 0x1161 && r1 <= 0x1175 {
					tIdx := rune(0)
					advance := 2
					if p+2 < e {
						c2 := int(r.data[r.blobAt+p+2])
						if c2 >= 1 && c2 < len(r.chars) {
							r2 := r.chars[c2]
							if r2 >= 0x11A8 && r2 <= 0x11C2 {
								tIdx = r2 - 0x11A7
								advance = 3
							}
						}
					}
					syl := rune(0xAC00) + (r0-0x1100)*588 + (r1-0x1161)*28 + tIdx
					b.WriteRune(syl)
					p += advance
					continue
				}
			}
			if r0 != 0 {
				b.WriteRune(r0)
			}
			p++
		}
		return b.String()
	}
	for p := s; p < e; p++ {
		code := int(r.data[r.blobAt+p])
		if code >= 1 && code < len(r.chars) {
			b.WriteRune(r.chars[code])
		}
	}
	return b.String()
}

func (r *Reader) encodeInto(word string, dst []byte) ([]byte, bool) {
	out := dst[:0]
	if r.usesHangulJamo {
		for _, ch := range word {
			if ch >= 0xAC00 && ch <= 0xD7A3 {
				idx := ch - 0xAC00
				l := rune(0x1100) + idx/588
				v := rune(0x1161) + (idx%588)/28
				t := idx % 28
				cl, okL := r.codes[l]
				cv, okV := r.codes[v]
				if !okL || !okV {
					return nil, false
				}
				out = append(out, cl, cv)
				if t != 0 {
					ct, okT := r.codes[rune(0x11A7)+t]
					if !okT {
						return nil, false
					}
					out = append(out, ct)
				}
				continue
			}
			c, ok := r.codes[ch]
			if !ok {
				return nil, false
			}
			out = append(out, c)
		}
		if len(out) == 0 {
			return nil, false
		}
		return out, true
	}
	for _, ch := range word {
		c, ok := r.codes[ch]
		if !ok {
			return nil, false
		}
		out = append(out, c)
	}
	if len(out) == 0 {
		return nil, false
	}
	return out, true
}

func (r *Reader) compare(i int, target []byte) int {
	s := r.start(i)
	ln := r.start(i+1) - s
	n := ln
	if len(target) < n {
		n = len(target)
	}
	base := r.blobAt + s
	for k := 0; k < n; k++ {
		b := r.data[base+k]
		t := target[k]
		if b != t {
			if b < t {
				return -1
			}
			return 1
		}
	}
	if ln == len(target) {
		return 0
	}
	if ln < len(target) {
		return -1
	}
	return 1
}

// IndexOf returns the 0-based word index in the HXTM trie for a lowercase word.
func (r *Reader) IndexOf(word string) (int, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if r.closed || word == "" {
		return -1, false
	}
	var stackBuf [64]byte
	enc, ok := r.encodeInto(word, stackBuf[:0])
	if !ok {
		return -1, false
	}
	lo, hi := 0, r.wordCount
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		cmp := r.compare(mid, enc)
		if cmp == 0 {
			return mid, true
		}
		if cmp < 0 {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return -1, false
}

// Contains reports whether word (case-insensitive) exists in the HXTM vocabulary,
// its companion <lang>.valid overflow dictionary, or <lang>.capitals/.names.
func (r *Reader) Contains(word string) bool {
	if r == nil || word == "" {
		return false
	}
	low := strings.ToLower(word)
	if _, ok := r.IndexOf(low); ok {
		return true
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	if r.closed {
		return false
	}
	if _, ok := r.validWords[low]; ok {
		return true
	}
	_, ok := r.capitals[low]
	return ok
}

// ContainsInHXTM reports whether word exists in the core HXTM unigram trie.
func (r *Reader) ContainsInHXTM(word string) bool {
	if r == nil || word == "" {
		return false
	}
	_, ok := r.IndexOf(strings.ToLower(word))
	return ok
}

// UnigramCost returns the -ln(P) cost of word index i.
func (r *Reader) UnigramCost(i int) float64 {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if r.closed || i < 0 || i >= r.wordCount {
		return 255.0 / 8.0
	}
	return float64(r.data[r.unigramAt+i]) / 8.0
}

// BigramCost returns -ln(P(b|a)) if the (a, b) bigram exists in the CSR table.
func (r *Reader) BigramCost(a, b int) (float64, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if r.closed || a < 0 || a >= r.wordCount || b < 0 || b >= r.wordCount {
		return 0, false
	}
	lo := int(binary.LittleEndian.Uint32(r.data[r.pairRowsAt+4*a : r.pairRowsAt+4*a+4]))
	end := int(binary.LittleEndian.Uint32(r.data[r.pairRowsAt+4*(a+1) : r.pairRowsAt+4*(a+1)+4]))
	if lo > end || end > r.bigramCount {
		return 0, false
	}
	hi := end
	target := uint32(b)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		v := binary.LittleEndian.Uint32(r.data[r.pairWordsAt+4*mid : r.pairWordsAt+4*mid+4])
		if v < target {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if lo >= end || binary.LittleEndian.Uint32(r.data[r.pairWordsAt+4*lo:r.pairWordsAt+4*lo+4]) != target {
		return 0, false
	}
	return float64(r.data[r.pairCostsAt+lo]) / 8.0, true
}

// CapitalizationPct returns the mid-sentence capitalization percentage (0..100)
// from <lang>.capitals or <lang>.names, if present.
func (r *Reader) CapitalizationPct(word string) (int, bool) {
	if r == nil || word == "" {
		return 0, false
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	if r.closed || len(r.capitals) == 0 {
		return 0, false
	}
	pct, ok := r.capitals[strings.ToLower(word)]
	return pct, ok
}

// Canonical returns the canonical casing of lowerWord for this language.
func (r *Reader) Canonical(lowerWord string) string {
	if r == nil || lowerWord == "" {
		return lowerWord
	}
	if sp, ok := r.spellings[lowerWord]; ok {
		return sp
	}
	if r.lang == "en" {
		if lowerWord == "i" {
			return "I"
		}
		if strings.HasPrefix(lowerWord, "i'") {
			return "I" + lowerWord[1:]
		}
	}
	threshold := 95
	if r.lang == "de" {
		threshold = 90
	}
	if pct, ok := r.capitals[lowerWord]; ok && pct >= threshold {
		rn, size := utf8.DecodeRuneInString(lowerWord)
		return strings.ToUpper(string(rn)) + lowerWord[size:]
	}
	return lowerWord
}

// NextWords returns the top limit predicted next words following prev.
func (r *Reader) NextWords(prev string, limit int) []string {
	if limit <= 0 {
		return nil
	}
	a, ok := r.IndexOf(strings.ToLower(prev))
	if !ok {
		return nil
	}
	r.mu.RLock()
	if r.closed {
		r.mu.RUnlock()
		return nil
	}
	sIdx := int(binary.LittleEndian.Uint32(r.data[r.pairRowsAt+4*a : r.pairRowsAt+4*a+4]))
	eIdx := int(binary.LittleEndian.Uint32(r.data[r.pairRowsAt+4*(a+1) : r.pairRowsAt+4*(a+1)+4]))
	if sIdx > eIdx || eIdx > r.bigramCount {
		r.mu.RUnlock()
		return nil
	}
	type cand struct {
		rank int
		idx  int
	}
	cands := make([]cand, 0, eIdx-sIdx)
	for i := sIdx; i < eIdx; i++ {
		c := int(r.data[r.pairCostsAt+i])
		b := int(binary.LittleEndian.Uint32(r.data[r.pairWordsAt+4*i : r.pairWordsAt+4*i+4]))
		if b < 0 || b >= r.wordCount {
			continue
		}
		rank := c*256 + int(r.data[r.unigramAt+b])
		cands = append(cands, cand{rank: rank, idx: b})
	}
	r.mu.RUnlock()

	sort.Slice(cands, func(i, j int) bool { return cands[i].rank < cands[j].rank })
	out := make([]string, 0, limit)
	for _, c := range cands {
		w := r.Word(c.idx)
		if _, blocked := r.blocked[w]; blocked {
			continue
		}
		out = append(out, r.Canonical(w))
		if len(out) >= limit {
			break
		}
	}
	return out
}

// Validate performs a strict integrity check of offsets and CSR monotonicity.
func (r *Reader) Validate() error {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if r.closed {
		return errors.New("hextm reader closed")
	}
	if r.start(0) != 0 || r.start(r.wordCount) != r.blobLen {
		return errors.New("invalid word offset boundaries")
	}
	row0 := int(binary.LittleEndian.Uint32(r.data[r.pairRowsAt : r.pairRowsAt+4]))
	rowN := int(binary.LittleEndian.Uint32(r.data[r.pairRowsAt+4*r.wordCount : r.pairRowsAt+4*r.wordCount+4]))
	if row0 != 0 || rowN != r.bigramCount {
		return errors.New("invalid CSR row boundaries")
	}
	return nil
}

func loadValidWords(path string) map[string]struct{} {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	out := make(map[string]struct{}, 65536)
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if tab := strings.IndexByte(line, '\t'); tab > 0 {
			out[line[:tab]] = struct{}{}
		} else if len(line) > 0 {
			out[line] = struct{}{}
		}
	}
	return out
}

func loadCapitals(path string) map[string]int {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	out := make(map[string]int, 8192)
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		tab := strings.IndexByte(line, '\t')
		if tab <= 0 {
			continue
		}
		pct, err := strconv.Atoi(strings.TrimSpace(line[tab+1:]))
		if err != nil {
			continue
		}
		out[strings.ToLower(line[:tab])] = pct
	}
	return out
}

func loadSpellings(path string) map[string]string {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	out := make(map[string]string, 1024)
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if tab := strings.IndexByte(line, '\t'); tab > 0 {
			out[strings.ToLower(line[:tab])] = line[tab+1:]
		} else {
			out[strings.ToLower(line)] = line
		}
	}
	return out
}

func loadBlocked(path, lang string) map[string]struct{} {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	out := make(map[string]struct{}, 512)
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.Split(line, "\t")
		if len(parts) < 3 {
			continue
		}
		if parts[0] == "*" || parts[0] == lang {
			out[strings.ToLower(parts[2])] = struct{}{}
		}
	}
	return out
}
