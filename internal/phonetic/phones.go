// Package phonetic corrects transcript words that sound like a known word
// (a name, a product, a term the user dictates) but were written as
// something else: "Shigen visa" -> "Schengen visa".
//
// Pronunciations come from CMUdict (embedded, stress removed), from the
// user's own "sounds like" hints, or from a graphone G2P model trained on
// CMUdict for words it lacks. Spans of one to three transcript words are
// compared with each known word by a phone edit distance that charges little
// for confusable phones.
package phonetic

import (
	"fmt"
	"strings"
)

// Phones are ARPAbet symbols without stress, coded 1..39 (0 is unused).
var phoneNames = strings.Fields("AA AE AH AO AW AY B CH D DH EH ER EY F G HH IH IY JH K L M N NG " +
	"OW OY P R S SH T TH UH UW V W Y Z ZH")

const numPhones = 40

var phoneCode = func() map[string]byte {
	m := make(map[string]byte, len(phoneNames))
	for i, p := range phoneNames {
		m[p] = byte(i + 1)
	}
	return m
}()

// code returns the code of an ARPAbet symbol, ignoring case and a stress digit.
func code(sym string) (byte, bool) {
	sym = strings.ToUpper(strings.TrimRight(sym, "012"))
	c, ok := phoneCode[sym]
	return c, ok
}

// ParseARPAbet reads space-separated ARPAbet symbols ("AO1 R TH AE2 NG K"),
// optionally in brackets; stress digits are ignored.
func ParseARPAbet(s string) ([]byte, error) {
	s = strings.TrimSpace(s)
	s = strings.TrimSuffix(strings.TrimPrefix(s, "["), "]")
	var out []byte
	for _, f := range strings.Fields(s) {
		c, ok := code(f)
		if !ok {
			return nil, fmt.Errorf("unknown ARPAbet symbol %q", f)
		}
		out = append(out, c)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("empty pronunciation")
	}
	return out, nil
}

// String renders codes as ARPAbet ("SH EH NG G AH N").
func String(p []byte) string {
	parts := make([]string, len(p))
	for i, c := range p {
		if c == 0 || int(c) > len(phoneNames) {
			parts[i] = "?"
			continue
		}
		parts[i] = phoneNames[c-1]
	}
	return strings.Join(parts, " ")
}

func mustPhones(s string) []byte {
	p, err := ParseARPAbet(s)
	if err != nil {
		panic(err)
	}
	return p
}

var (
	subCost [numPhones][numPhones]float32
	delCost [numPhones]float32
	vowel   [numPhones]bool
	// onsetCompatible[p] lists the phones a known word may start with when
	// a transcript span starts with p.
	onsetCompatible [numPhones][]byte
)

// The costs encode which phones a recognizer confuses: any vowel for another
// (reduced and diphthong pairs cheaper), voicing pairs, nasals, liquids,
// sibilant place. Reduced vowels and /h/ come and go cheaply. A full
// substitution or a consonant insertion costs 1.
func init() {
	set := func(cost float32, groups ...string) {
		for _, g := range groups {
			ps := mustPhones(g)
			for _, a := range ps {
				for _, b := range ps {
					if a != b && (subCost[a][b] == 0 || cost < subCost[a][b]) {
						subCost[a][b] = cost
					}
				}
			}
		}
	}
	for _, v := range mustPhones("AA AE AH AO AW AY EH ER EY IH IY OW OY UH UW") {
		vowel[v] = true
	}
	for a := 1; a < numPhones; a++ {
		for b := 1; b < numPhones; b++ {
			switch {
			case a == b:
			case vowel[a] && vowel[b]:
				subCost[a][b] = 0.5
			case vowel[a] != vowel[b]:
				subCost[a][b] = 1.3
			default:
				subCost[a][b] = 1
			}
		}
	}
	// Lower costs override the defaults above.
	set(0.3, "AH IH", "AH EH", "IH EH", "AH UH", "IH IY", "EH EY", "UH UW", "AO AA", "AO OW",
		"AA AH", "AY AA", "AW AA", "OY AO", "ER AH", "AE EH", "N NG")
	set(0.4, "P B", "T D", "K G", "F V", "TH DH", "S Z", "SH ZH", "CH JH", "M N", "M NG",
		"CH SH", "JH ZH", "ER R")
	set(0.5, "L R", "S SH", "Z ZH", "TH F", "DH V", "TH T", "DH D", "IY Y", "UW W", "G NG")
	set(0.6, "W R", "CH T", "JH D", "S TH", "Z DH", "K NG")
	set(0.7, "P T K B D G", "F TH S SH V DH Z ZH")
	for c := 1; c < numPhones; c++ {
		switch {
		case vowel[c]:
			delCost[c] = 0.8
		default:
			delCost[c] = 1
		}
	}
	for _, c := range mustPhones("AH IH") {
		delCost[c] = 0.4
	}
	delCost[mustPhones("HH")[0]] = 0.5
	delCost[mustPhones("ER")[0]] = 0.6
	for p := 1; p < numPhones; p++ {
		for q := 1; q < numPhones; q++ {
			if subCost[p][q] <= maxOnset {
				onsetCompatible[p] = append(onsetCompatible[p], byte(q))
			}
		}
	}
	for _, c := range mustPhones("Y W") {
		delCost[c] = 0.7
	}
}

// distance returns the weighted edit distance between a and b, or a value
// above limit as soon as the distance must exceed it.
func distance(a, b []byte, limit float32, row []float32) float32 {
	n := len(b)
	prev := row[:n+1]
	cur := row[n+1 : 2*(n+1)]
	prev[0] = 0
	for j := 1; j <= n; j++ {
		prev[j] = prev[j-1] + delCost[b[j-1]]
	}
	for i := 1; i <= len(a); i++ {
		ca := a[i-1]
		cur[0] = prev[0] + delCost[ca]
		best := cur[0]
		for j := 1; j <= n; j++ {
			cb := b[j-1]
			v := prev[j-1] + subCost[ca][cb]
			if d := prev[j] + delCost[ca]; d < v {
				v = d
			}
			if d := cur[j-1] + delCost[cb]; d < v {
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
