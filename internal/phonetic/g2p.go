package phonetic

import (
	"bufio"
	"compress/gzip"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
)

// G2P predicts a pronunciation from spelling with a graphone n-gram model
// (experiments/phonetic/train_g2p.py): each graphone pairs one or two
// letters with zero to two phones, and a beam search over the letters picks
// the most probable graphone sequence.
type G2P struct {
	order   int
	letters []string // per graphone id; ids 0 and 1 are <s> and </s>
	phones  [][]byte
	byChunk map[string][]uint16
	tables  []ngramTable // index n-1 holds n-grams of order n
	Beam    int          // hypotheses kept per letter
}

type ngramTable struct {
	n    int
	keys []uint16 // n ids per entry
	logp []int16  // natural log probability × 1000
	bow  []int16  // backoff weight, natural log × 1000
	// slots is an open-addressing hash index: entry i is stored as i+1,
	// 0 marks an empty slot.
	slots []uint32
}

const (
	idBOS = 0
	idEOS = 1
	// DefaultBeam is how many hypotheses survive at each letter.
	DefaultBeam = 8
)

// hashIDs mixes the ids so that the low bits used as a slot depend on all of them.
func hashIDs(ids []uint16) uint64 {
	h := uint64(len(ids))
	for _, id := range ids {
		h = (h ^ uint64(id)) * 0x9E3779B97F4A7C15
		h ^= h >> 32
	}
	return h
}

func (t *ngramTable) index() {
	size := 1
	for size < 2*len(t.logp) {
		size <<= 1
	}
	t.slots = make([]uint32, size)
	mask := uint64(size - 1)
	for i := range t.logp {
		s := hashIDs(t.keys[i*t.n:i*t.n+t.n]) & mask
		for t.slots[s] != 0 {
			s = (s + 1) & mask
		}
		t.slots[s] = uint32(i + 1)
	}
}

func (t *ngramTable) find(ids []uint16) int {
	if len(t.slots) == 0 {
		return -1
	}
	mask := uint64(len(t.slots) - 1)
	n := t.n
next:
	for s := hashIDs(ids) & mask; t.slots[s] != 0; s = (s + 1) & mask {
		i := int(t.slots[s] - 1)
		key := t.keys[i*n : i*n+n]
		for x := range n {
			if key[x] != ids[x] {
				continue next
			}
		}
		return i
	}
	return -1
}

// LoadG2P reads a gzipped model written by train_g2p.py.
func LoadG2P(r io.Reader) (*G2P, error) {
	zr, err := gzip.NewReader(r)
	if err != nil {
		return nil, err
	}
	br := bufio.NewReader(zr)
	var hdr struct {
		Magic   [4]byte
		Version uint8
		Order   uint8
		Count   uint16
	}
	if err := binary.Read(br, binary.LittleEndian, &hdr); err != nil {
		return nil, err
	}
	if string(hdr.Magic[:]) != "DG2P" || hdr.Version != 1 || hdr.Order < 1 {
		return nil, errors.New("not a G2P model")
	}
	g := &G2P{order: int(hdr.Order), byChunk: map[string][]uint16{}, Beam: DefaultBeam}
	g.letters = make([]string, int(hdr.Count)+2)
	g.phones = make([][]byte, int(hdr.Count)+2)
	readBytes := func() ([]byte, error) {
		n, err := br.ReadByte()
		if err != nil {
			return nil, err
		}
		b := make([]byte, n)
		_, err = io.ReadFull(br, b)
		return b, err
	}
	for id := 2; id < len(g.letters); id++ {
		l, err := readBytes()
		if err != nil {
			return nil, err
		}
		p, err := readBytes()
		if err != nil {
			return nil, err
		}
		for _, c := range p {
			if c == 0 || c >= numPhones {
				return nil, fmt.Errorf("bad phone code %d", c)
			}
		}
		g.letters[id], g.phones[id] = string(l), p
		g.byChunk[string(l)] = append(g.byChunk[string(l)], uint16(id))
	}
	for n := 1; n <= g.order; n++ {
		var cnt uint32
		if err := binary.Read(br, binary.LittleEndian, &cnt); err != nil {
			return nil, err
		}
		t := ngramTable{n: n, keys: make([]uint16, int(cnt)*n), logp: make([]int16, cnt), bow: make([]int16, cnt)}
		buf := make([]byte, 2*n+4)
		for i := range int(cnt) {
			if _, err := io.ReadFull(br, buf); err != nil {
				return nil, err
			}
			for x := range n {
				t.keys[i*n+x] = binary.LittleEndian.Uint16(buf[2*x:])
			}
			t.logp[i] = int16(binary.LittleEndian.Uint16(buf[2*n:]))
			t.bow[i] = int16(binary.LittleEndian.Uint16(buf[2*n+2:]))
		}
		t.index()
		g.tables = append(g.tables, t)
	}
	return g, nil
}

// g2pContext caches what scoring needs about one history: the backoff
// weight of each of its suffixes and the longest suffix the model knows.
// N-grams extending a longer, unknown history cannot exist, so lookups start
// there instead of missing from the top order down.
type g2pContext struct {
	hist    []uint16 // most recent id last
	longest int
	bows    [8]int32 // bows[m]: backoff weight of the last m ids, 0 if unknown
}

func (g *G2P) context(hist []uint16) g2pContext {
	if len(hist) > g.order-1 {
		hist = hist[len(hist)-(g.order-1):]
	}
	c := g2pContext{hist: hist}
	for m := 1; m <= len(hist); m++ {
		t := &g.tables[m-1]
		if i := t.find(hist[len(hist)-m:]); i >= 0 {
			c.bows[m] = int32(t.bow[i])
			c.longest = m
		}
	}
	return c
}

// score returns log p(w | history) × 1000 with standard backoff.
func (g *G2P) score(c *g2pContext, w uint16) int32 {
	var key [16]uint16
	var acc int32
	for m := c.longest; m >= 0; m-- {
		copy(key[:], c.hist[len(c.hist)-m:])
		key[m] = w
		t := &g.tables[m]
		if i := t.find(key[:m+1]); i >= 0 {
			return acc + int32(t.logp[i])
		}
		acc += c.bows[m]
	}
	return acc - 20000 // a graphone the model never saw
}

type g2pHyp struct {
	hist   [8]uint16
	nh     int
	score  int32
	parent int32 // index into the arena, -1 at the start
	id     uint16
}

// Pronounce predicts phones for a lowercase word. Letters outside a-z and
// the apostrophe are skipped; a word with none yields nil.
func (g *G2P) Pronounce(word string) []byte {
	if p := g.PronounceN(word, 1, 0); len(p) > 0 {
		return p[0]
	}
	return nil
}

// PronounceN returns up to n distinct pronunciations, best first, whose log
// probability is within margin (natural log) of the best.
func (g *G2P) PronounceN(word string, n int, margin float64) [][]byte {
	var b strings.Builder
	for _, r := range strings.ToLower(word) {
		if (r >= 'a' && r <= 'z') || r == '\'' {
			b.WriteRune(r)
		}
	}
	w := b.String()
	if w == "" {
		return nil
	}
	hmax := g.order - 1
	if hmax > len(g2pHyp{}.hist) {
		hmax = len(g2pHyp{}.hist)
	}
	arena := []g2pHyp{{hist: [8]uint16{idBOS}, nh: 1, parent: -1}}
	at := make([][]int32, len(w)+1)
	at[0] = []int32{0}
	seen := make([]map[[8]uint16]int32, len(w)+1)
	push := func(pos int, h g2pHyp) {
		if seen[pos] == nil {
			seen[pos] = make(map[[8]uint16]int32)
		}
		if k, ok := seen[pos][h.hist]; ok {
			if h.score > arena[at[pos][k]].score {
				arena = append(arena, h)
				at[pos][k] = int32(len(arena) - 1)
			}
			return
		}
		arena = append(arena, h)
		seen[pos][h.hist] = int32(len(at[pos]))
		at[pos] = append(at[pos], int32(len(arena)-1))
	}
	for pos := range len(w) {
		list := at[pos]
		sort.SliceStable(list, func(i, j int) bool { return arena[list[i]].score > arena[list[j]].score })
		if len(list) > g.Beam {
			list = list[:g.Beam]
		}
		for _, idx := range list {
			src := arena[idx]
			ctx := g.context(src.hist[:src.nh])
			for k := 1; k <= 2 && pos+k <= len(w); k++ {
				for _, id := range g.byChunk[w[pos:pos+k]] {
					h := g2pHyp{score: src.score + g.score(&ctx, id), parent: idx, id: id}
					h.hist, h.nh = src.hist, src.nh
					if h.nh == hmax {
						copy(h.hist[:], h.hist[1:h.nh])
						h.nh--
					}
					h.hist[h.nh] = id
					h.nh++
					push(pos+k, h)
				}
			}
		}
	}
	type final struct {
		idx   int32
		score int32
	}
	var finals []final
	for _, idx := range at[len(w)] {
		h := &arena[idx]
		ctx := g.context(h.hist[:h.nh])
		finals = append(finals, final{idx, h.score + g.score(&ctx, idEOS)})
	}
	sort.SliceStable(finals, func(i, j int) bool { return finals[i].score > finals[j].score })
	var out [][]byte
	seenPron := map[string]bool{}
	for _, f := range finals {
		if len(out) == n || float64(finals[0].score-f.score) > margin*1000 {
			break
		}
		var ids []uint16
		for i := f.idx; arena[i].parent >= 0; i = arena[i].parent {
			ids = append(ids, arena[i].id)
		}
		var p []byte
		for i := len(ids) - 1; i >= 0; i-- {
			p = append(p, g.phones[ids[i]]...)
		}
		if len(p) > 0 && !seenPron[string(p)] {
			seenPron[string(p)] = true
			out = append(out, p)
		}
	}
	return out
}
