package main

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"
	"time"

	"gitlab.com/integral-inference/dictatr/internal/audio"
)

var punct = regexp.MustCompile(`[^\p{L}\p{N}' ]+`)

// hypOut receives one JSON line per decoded item when -hyp is set, for
// scoring with eval/wer_normalized.py. Oracle lines also carry the tokens
// and their log-probabilities, for experiments/asrlab/confidence.py.
var hypOut *json.Encoder

func writeHyp(wav, ref, hyp string) { writeHypTokens(wav, ref, hyp, nil, nil) }

func writeHypTokens(wav, ref, hyp string, tokens []string, logProbs []float32) {
	if hypOut != nil {
		_ = hypOut.Encode(struct {
			Wav      string    `json:"wav"`
			Ref      string    `json:"ref"`
			Hyp      string    `json:"hyp"`
			Tokens   []string  `json:"tokens,omitempty"`
			LogProbs []float32 `json:"logprobs,omitempty"`
		}{wav, ref, hyp, tokens, logProbs})
	}
}

func norm(s string) []string {
	s = strings.ToLower(strings.ReplaceAll(s, "-", " "))
	s = punct.ReplaceAllString(s, " ")
	var out []string
	for _, w := range strings.Fields(s) {
		if w = strings.Trim(w, "'"); w != "" {
			out = append(out, w)
		}
	}
	return out
}

func editDistance(a, b []string) int {
	prev := make([]int, len(b)+1)
	cur := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			c := 1
			if a[i-1] == b[j-1] {
				c = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+c)
		}
		prev, cur = cur, prev
	}
	return prev[len(b)]
}

// oracle decodes each manifest WAV in one pass and reports WER.
func oracle(dir, manifest, method, hotwords string, score float32, threads, limit int) {
	var items []struct {
		Wav       string `json:"wav"`
		Reference string `json:"reference"`
		Norm      string `json:"norm"` // FLEURS: the raw transcript drops spoken parentheticals under Whisper's normalizer
	}
	data, err := os.ReadFile(manifest)
	if err != nil {
		panic(err)
	}
	if err := json.Unmarshal(data, &items); err != nil {
		panic(err)
	}
	if limit > 0 && limit < len(items) {
		items = items[:limit]
	}
	rec := newRec(dir, threads, method, hotwords, score)
	level := leveler()
	var errs, words int
	var total time.Duration
	var secs float64
	for _, it := range items {
		ref := it.Reference
		if ref == "" {
			ref = it.Norm
		}
		s, _, err := audio.ReadWAV(it.Wav)
		if err != nil {
			panic(err)
		}
		applyGain(s)
		r, dt := decode(rec, level(s))
		total += dt
		secs += float64(len(s)) / 16000
		e := editDistance(norm(ref), norm(r.Text))
		writeHypTokens(it.Wav, ref, r.Text, r.Tokens, r.YsLogProbs)
		errs += e
		words += len(norm(ref))
		if os.Getenv("VERBOSE") != "" {
			fmt.Printf("%s %d/%d\n  REF %s\n  HYP %s\n", it.Wav, e, len(norm(ref)), ref, r.Text)
		}
	}
	fmt.Printf("oracle n=%d WER=%.2f%% (%d/%d) rtf=%.3f\n", len(items), 100*float64(errs)/float64(words), errs, words, total.Seconds()/secs)
}
