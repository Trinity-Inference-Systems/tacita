// Command phoneval runs the phonetic known-word matcher over archived
// hypotheses (asrlab/gpubench -hyp JSON lines, optionally gzipped) without
// re-decoding anything. It writes the corrected hypotheses for
// eval/wer_normalized.py and lists every change.
//
//	go run ./experiments/phonetic/phoneval -words VOCAB.json [-vocabulary CUSTOM.json] \
//	    [-out OUT.jsonl] [-changes CHANGES.tsv] [-threshold T -dict D -hint H -variants N] HYP.jsonl.gz
//
// VOCAB.json is a words.json-style object {"Written": "sounds like"};
// CUSTOM.json a vocabulary.json-style object {"misheard": "Written"}.
// Unset options take phonetic.DefaultOptions.
package main

import (
	"bufio"
	"compress/gzip"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
	"time"

	"gitlab.com/integral-inference/dictatr/internal/phonetic"
	"gitlab.com/integral-inference/dictatr/internal/text"
)

type record map[string]any

func readRecords(path string) []record {
	f, err := os.Open(path)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	var r io.Reader = f
	if strings.HasSuffix(path, ".gz") {
		zr, err := gzip.NewReader(f)
		if err != nil {
			log.Fatal(err)
		}
		r = zr
	}
	var out []record
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1<<20), 1<<24)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		var rec record
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			log.Fatalf("%s: %v", path, err)
		}
		out = append(out, rec)
	}
	if err := sc.Err(); err != nil {
		log.Fatal(err)
	}
	return out
}

func main() {
	def := phonetic.DefaultOptions()
	wordsPath := flag.String("words", "", "known words, words.json format")
	vocabPath := flag.String("vocabulary", "", "custom words, vocabulary.json format (optional)")
	out := flag.String("out", "", "corrected hypotheses (JSON lines)")
	changes := flag.String("changes", "", "every change as TSV: wav, from, to, distance")
	threshold := flag.Float64("threshold", def.Threshold, "spans with a word outside CMUdict")
	dict := flag.Float64("dict", def.DictThreshold, "spans of dictionary words only; 0 = never")
	hint := flag.Float64("hint", def.HintThreshold, "dictionary-word spans against sounds-like hints")
	variants := flag.Int("variants", def.G2PVariants, "G2P pronunciations per known word outside CMUdict")
	flag.Parse()
	if flag.NArg() != 1 || *wordsPath == "" {
		flag.Usage()
		os.Exit(2)
	}
	words, err := text.LoadMap(*wordsPath)
	if err != nil {
		log.Fatal(err)
	}
	vocab, err := text.LoadMap(*vocabPath)
	if err != nil {
		log.Fatal(err)
	}
	entries := text.KnownEntries(words, vocab)
	recs := readRecords(flag.Arg(0))
	opts := def
	opts.Threshold, opts.DictThreshold, opts.HintThreshold, opts.G2PVariants = *threshold, *dict, *hint, *variants

	start := time.Now()
	m := phonetic.New(entries, opts)
	build := time.Since(start)
	var outW, chW *bufio.Writer
	if *out != "" {
		f, err := os.Create(*out)
		if err != nil {
			log.Fatal(err)
		}
		defer f.Close()
		outW = bufio.NewWriter(f)
		defer outW.Flush()
	}
	if *changes != "" {
		f, err := os.Create(*changes)
		if err != nil {
			log.Fatal(err)
		}
		defer f.Close()
		chW = bufio.NewWriter(f)
		defer chW.Flush()
		fmt.Fprintln(chW, "wav\tfrom\tto\tdistance")
	}
	var applyTime time.Duration
	n, items := 0, 0
	for _, rec := range recs {
		hyp, _ := rec["hyp"].(string)
		t0 := time.Now()
		fixed, fixes := m.Apply(hyp)
		applyTime += time.Since(t0)
		if len(fixes) > 0 {
			items++
			n += len(fixes)
		}
		if chW != nil {
			for _, f := range fixes {
				fmt.Fprintf(chW, "%v\t%s\t%s\t%.3f\n", rec["wav"], f.From, f.To, f.Distance)
			}
		}
		if outW != nil {
			rec["hyp"] = fixed
			b, err := json.Marshal(rec)
			if err != nil {
				log.Fatal(err)
			}
			outW.Write(append(b, '\n'))
		}
	}
	fmt.Printf("entries %d pronunciations %d build %.0f ms; items %d changes %d changed-items %d; apply %.3f ms per item\n",
		len(entries), m.Len(), float64(build.Microseconds())/1000, len(recs), n, items,
		float64(applyTime.Microseconds())/1000/float64(max(len(recs), 1)))
}
