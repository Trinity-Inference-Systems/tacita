// Command g2peval scores a G2P model on held-out CMUdict words written by
// experiments/phonetic/train_g2p.py split: phone error rate against the
// closest reference pronunciation and the share of words predicted exactly.
//
//	go run ./experiments/phonetic/g2peval -model data/phonetic/split-o5-m2/g2p.bin.gz \
//	    data/phonetic/split-o5-m2/test.tsv data/phonetic/split-o5-m2/names.tsv
//
// -show WORD... prints predictions from the embedded model instead; -load
// reports the load time and heap growth of the embedded CMUdict and model.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"runtime"
	"strings"
	"time"

	"gitlab.com/integral-inference/dictatr/internal/phonetic"
)

func levenshtein(a, b []byte) int {
	prev := make([]int, len(b)+1)
	cur := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			v := prev[j-1]
			if a[i-1] != b[j-1] {
				v++
			}
			v = min(v, prev[j]+1, cur[j-1]+1)
			cur[j] = v
		}
		prev, cur = cur, prev
	}
	return prev[len(b)]
}

func score(g *phonetic.G2P, path string) {
	f, err := os.Open(path)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	var words, exact, errs, phones int
	var elapsed time.Duration
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		word, refs, ok := strings.Cut(sc.Text(), "\t")
		if !ok {
			continue
		}
		start := time.Now()
		hyp := g.Pronounce(word)
		elapsed += time.Since(start)
		best, bestLen := -1, 0
		for _, r := range strings.Split(refs, "|") {
			ref, err := phonetic.ParseARPAbet(r)
			if err != nil {
				log.Fatalf("%s: %v", word, err)
			}
			if d := levenshtein(ref, hyp); best < 0 || d < best {
				best, bestLen = d, len(ref)
			}
		}
		words++
		errs += best
		phones += bestLen
		if best == 0 {
			exact++
		}
	}
	if err := sc.Err(); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s: words %d, word accuracy %.2f%%, phone error rate %.2f%% (%d/%d), %.0f µs per word\n",
		path, words, 100*float64(exact)/float64(words), 100*float64(errs)/float64(phones), errs, phones,
		float64(elapsed.Microseconds())/float64(words))
}

func heapMB() float64 {
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return float64(m.HeapAlloc) / (1 << 20)
}

// load reports what loading the embedded CMUdict and G2P model costs.
func load() {
	before := heapMB()
	t0 := time.Now()
	phonetic.Lookup("a")
	lex := time.Since(t0)
	afterLex := heapMB()
	t0 = time.Now()
	phonetic.EmbeddedG2P()
	g := time.Since(t0)
	afterG2P := heapMB()
	fmt.Printf("CMUdict: load %.0f ms, heap +%.1f MB; G2P: load %.0f ms, heap +%.1f MB\n",
		float64(lex.Microseconds())/1000, afterLex-before, float64(g.Microseconds())/1000, afterG2P-afterLex)
}

func main() {
	model := flag.String("model", "", "gzipped G2P model; empty = the embedded one")
	show := flag.Bool("show", false, "print predictions for the words given as arguments")
	loadOnly := flag.Bool("load", false, "report load time and heap growth of the embedded data")
	beam := flag.Int("beam", phonetic.DefaultBeam, "hypotheses kept per letter")
	flag.Parse()
	if *loadOnly {
		load()
		return
	}
	g := phonetic.EmbeddedG2P()
	if *model != "" {
		f, err := os.Open(*model)
		if err != nil {
			log.Fatal(err)
		}
		g, err = phonetic.LoadG2P(f)
		f.Close()
		if err != nil {
			log.Fatal(err)
		}
	}
	g.Beam = *beam
	for _, arg := range flag.Args() {
		if *show {
			fmt.Printf("%-14s %s\n", arg, phonetic.String(g.Pronounce(arg)))
			continue
		}
		score(g, arg)
	}
}
