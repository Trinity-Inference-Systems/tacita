package main

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"

	so "github.com/k2-fsa/sherpa-onnx-go/sherpa_onnx"

	"gitlab.com/integral-inference/dictatr/internal/audio"
)

type utt struct {
	Wav     string  `json:"wav"`
	ID      int     `json:"id"`
	Raw     string  `json:"raw"`
	Norm    string  `json:"norm"`
	Seconds float64 `json:"seconds"`
}

type dictation struct {
	Wav       string   `json:"wav"`
	Reference string   `json:"reference"`
	Seconds   float64  `json:"seconds"`
	Pauses    []string `json:"pauses"` // inserted mid-sentence pauses: "t=12.3s dur=0.9s"
	Sources   []string `json:"sources"`
}

// floorRMS estimates the room tone as the 10th percentile 10 ms RMS.
func floorRMS(s []float32) float64 {
	var rms []float64
	for i := 0; i+160 <= len(s); i += 160 {
		rms = append(rms, audio.RMS(s[i:i+160]))
	}
	if len(rms) == 0 {
		return 1e-4
	}
	for i := range rms { // insertion sort is fine at this size
		for j := i; j > 0 && rms[j] < rms[j-1]; j-- {
			rms[j], rms[j-1] = rms[j-1], rms[j]
		}
	}
	return rms[len(rms)/10]
}

func noise(rng *rand.Rand, n int, rms float64) []float32 {
	out := make([]float32, n)
	for i := range out {
		out[i] = float32(rng.NormFloat64() * rms)
	}
	return out
}

// pausePoints picks word starts in the middle of an utterance and returns
// the minimum-energy sample between the previous token and the word start.
func pausePoints(rng *rand.Rand, s []float32, r *so.OfflineRecognizerResult, want int) []int {
	var starts []int // token indices that begin a word (not the first word)
	for i := 1; i < len(r.Tokens); i++ {
		if strings.HasPrefix(r.Tokens[i], " ") && strings.TrimSpace(r.Tokens[i]) != "" {
			starts = append(starts, i)
		}
	}
	if len(starts) < 6 {
		return nil
	}
	lo, hi := len(starts)/5, len(starts)*4/5
	var picks []int
	used := map[int]bool{}
	for tries := 0; len(picks) < want && tries < 20; tries++ {
		k := starts[lo+rng.IntN(max(1, hi-lo))]
		if used[k] || used[k-1] || used[k+1] {
			continue
		}
		used[k] = true
		a := int(float64(r.Timestamps[k-1])*16000) + 800
		b := int(float64(r.Timestamps[k])*16000) - 400
		if b-a < 320 {
			continue
		}
		best, bestE := -1, math.MaxFloat64
		for i := a; i+160 <= b; i += 80 {
			if e := audio.RMS(s[i : i+160]); e < bestE {
				best, bestE = i+80, e
			}
		}
		if best > 0 {
			picks = append(picks, best)
		}
	}
	for i := range picks {
		for j := i; j > 0 && picks[j] < picks[j-1]; j-- {
			picks[j], picks[j-1] = picks[j-1], picks[j]
		}
	}
	return picks
}

func mkdict(dir, manifest, out string, count, per int, seed int64, pauses int) {
	var utts []utt
	data, err := os.ReadFile(manifest)
	if err != nil {
		panic(err)
	}
	if err := json.Unmarshal(data, &utts); err != nil {
		panic(err)
	}
	seen := map[int]bool{}
	var pool []utt
	for _, u := range utts {
		if !seen[u.ID] && u.Seconds >= 4 {
			seen[u.ID] = true
			pool = append(pool, u)
		}
	}
	rng := rand.New(rand.NewPCG(uint64(seed), 7))
	rng.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
	rec := newRec(dir, 4, "greedy_search", "", 0)
	if err := os.MkdirAll(out, 0o755); err != nil {
		panic(err)
	}
	var dicts []dictation
	for d := 0; d < count && (d+1)*per <= len(pool); d++ {
		var all []float32
		var refs, srcs, marks []string
		for _, u := range pool[d*per : (d+1)*per] {
			s, _, err := audio.ReadWAV(u.Wav)
			if err != nil {
				panic(err)
			}
			floor := floorRMS(s)
			r, _ := decode(rec, s)
			cuts := pausePoints(rng, s, r, pauses)
			prev := 0
			for _, c := range cuts {
				all = append(all, s[prev:c]...)
				dur := 0.6 + 0.8*rng.Float64()
				marks = append(marks, fmt.Sprintf("t=%.1fs dur=%.1fs", float64(len(all))/16000, dur))
				all = append(all, noise(rng, int(dur*16000), floor)...)
				prev = c
			}
			all = append(all, s[prev:]...)
			refs = append(refs, u.Norm)
			srcs = append(srcs, filepath.Base(u.Wav))
		}
		path := filepath.Join(out, fmt.Sprintf("dict-%02d.wav", d))
		_ = os.Remove(path)
		if err := audio.WriteWAV(path, all, 16000); err != nil {
			panic(err)
		}
		dicts = append(dicts, dictation{Wav: path, Reference: strings.Join(refs, " "),
			Seconds: math.Round(float64(len(all))/16) / 1000, Pauses: marks, Sources: srcs})
		fmt.Printf("%s %.1fs pauses=%d\n", path, float64(len(all))/16000, len(marks))
	}
	js, _ := json.MarshalIndent(dicts, "", " ")
	if err := os.WriteFile(filepath.Join(out, "manifest.json"), js, 0o644); err != nil {
		panic(err)
	}
}
