package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"strings"
	"time"

	so "github.com/k2-fsa/sherpa-onnx-go/sherpa_onnx"

	"gitlab.com/integral-inference/dictatr/internal/audio"
)

type tok struct {
	text  string
	start float64 // absolute seconds
}

type simParams struct {
	minGap     float64 // seconds between last word token and next sentence token
	longPause  float64 // VAD silence that finalizes everything
	maxWindow  float64
	stableTail float64 // a boundary must be this far before the window end
	minSilence float64 // VAD min silence (pause detection)
	ctx        float64 // left context seconds decoded before each window
	gapAny     float64 // a word gap this long is a boundary without punctuation (0 = off)
	minWindow  float64 // at a VAD endpoint, finalize everything once the window is this long (0 = off)
}

func isSentenceEnd(t string) bool {
	t = strings.TrimSpace(t)
	return t == "." || t == "?" || t == "!"
}

func isPunct(t string) bool {
	t = strings.TrimSpace(t)
	return t != "" && strings.Trim(t, ".,?!;:") == ""
}

// minEnergy returns the sample index with the lowest 20 ms RMS in [a, b).
func minEnergy(s []float32, a, b int) int {
	best, bestE := -1, math.MaxFloat64
	for i := max(0, a); i+320 <= min(b, len(s)); i += 160 {
		if e := audio.RMS(s[i : i+320]); e < bestE {
			best, bestE = i+160, e
		}
	}
	return best
}

type simulator struct {
	rec     *so.OfflineRecognizer
	p       simParams
	all     []float32
	base    int // absolute sample of the window start
	final   []tok
	decodes int
	decoded float64
}

// window decodes [base-ctx, end) and returns the new region's tokens with
// absolute times; context tokens only repair the boundary punctuation of the
// finalized text.
func (s *simulator) window(end int) []tok {
	from := max(0, s.base-int(s.p.ctx*16000))
	r, _ := decode(s.rec, s.all[from:end])
	s.decodes++
	s.decoded += float64(end-from) / 16000
	all := make([]tok, len(r.Tokens))
	for i := range r.Tokens {
		all[i] = tok{r.Tokens[i], float64(from)/16000 + float64(r.Timestamps[i])}
	}
	b := float64(s.base) / 16000
	if os.Getenv("DEBUG") != "" {
		var sb strings.Builder
		for _, t := range all {
			mark := ""
			if t.start < b {
				mark = "~"
			}
			fmt.Fprintf(&sb, "%s%s@%.2f ", mark, t.text, t.start)
		}
		fmt.Printf("  WINDOW [%.2f..%.2f] base=%.2f: %s\n", float64(from)/16000, float64(end)/16000, b, sb.String())
	}
	first := len(all) // first token of the new region
	for i, t := range all {
		if t.start >= b {
			first = i
			break
		}
	}
	ctxWords := 0
	for _, t := range all[:first] {
		if !isPunct(t.text) {
			ctxWords++
		}
	}
	// boundary punctuation: punctuation after the last context word plus
	// leading punctuation of the new region; continuation pieces of the
	// last context word are dropped.
	k := first
	var bp []tok
	for i := first - 1; i >= 0 && isPunct(all[i].text); i-- {
		bp = append([]tok{all[i]}, bp...)
	}
	for k < len(all) && (isPunct(all[k].text) || (!strings.HasPrefix(all[k].text, " ") && (ctxWords > 0 || len(s.final) > 0))) {
		if isPunct(all[k].text) {
			bp = append(bp, all[k])
		}
		k++
	}
	if len(s.final) > 0 && (ctxWords > 0 || len(bp) > 0) {
		n := len(s.final)
		for n > 0 && isPunct(s.final[n-1].text) {
			n--
		}
		s.final = append(s.final[:n], bp...)
	}
	return all[k:]
}

// commit finalizes toks[:n] and moves base to cut (absolute sample).
func (s *simulator) commit(toks []tok, n, cut int) {
	s.final = append(s.final, toks[:n]...)
	s.base = cut
}

// boundary finds the last sentence boundary with an acoustic gap that ends
// at least stableTail before end. It returns the token count to finalize and
// the cut sample, or -1.
func (s *simulator) boundary(toks []tok, end int, forced bool) (int, int) {
	endSec := float64(end) / 16000
	bestN, bestCut := -1, -1
	bestGap := 0.0
	for j := 1; j < len(toks); j++ {
		if !strings.HasPrefix(toks[j].text, " ") || isPunct(toks[j].text) {
			continue
		}
		// last word token before j and whether a sentence end precedes j
		k := j - 1
		sentence := false
		for k >= 0 && isPunct(toks[k].text) {
			sentence = sentence || isSentenceEnd(toks[k].text)
			k--
		}
		if k < 0 {
			continue
		}
		gap := toks[j].start - toks[k].start
		if toks[j].start > endSec-s.p.stableTail {
			break
		}
		lo := int((toks[k].start + 0.3) * 16000)
		hi := int((toks[j].start - 0.15) * 16000)
		if hi-lo < 320 {
			continue
		}
		if (sentence && gap >= s.p.minGap) || (s.p.gapAny > 0 && gap >= s.p.gapAny) || (forced && gap > bestGap) {
			if c := minEnergy(s.all, lo, hi); c > 0 {
				bestN, bestCut = j, c
				bestGap = gap
			}
		}
	}
	return bestN, bestCut
}

func simulate(dir, manifest, method string, threads, limit int, p simParams) {
	var items []struct {
		Wav       string `json:"wav"`
		Reference string `json:"reference"`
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
	vadModel := os.ExpandEnv("$HOME/.local/share/dictatr/models/silero_vad_v5.onnx")
	rec := newRec(dir, threads, method, "", 0)
	var errs, words, decodes int
	var decodedSec, audioSec float64
	t0 := time.Now()
	for _, it := range items {
		all, _, err := audio.ReadWAV(it.Wav)
		if err != nil {
			panic(err)
		}
		all = append(all, make([]float32, 4800)...) // release 0.3 s after the audio
		cfg := so.VadModelConfig{SileroVad: so.SileroVadModelConfig{Model: vadModel, Threshold: 0.5,
			MinSilenceDuration: float32(p.minSilence), MinSpeechDuration: 0.25, WindowSize: 512, MaxSpeechDuration: 20},
			SampleRate: 16000, NumThreads: 1, Provider: "cpu"}
		vad := so.NewVoiceActivityDetector(&cfg, 30)
		sim := &simulator{rec: rec, p: p, all: all}
		lastSpeech := 0
		for pos := 0; pos+1600 <= len(all); pos += 1600 {
			blk := all[pos : pos+1600]
			for i := 0; i < len(blk); i += 512 {
				vad.AcceptWaveform(blk[i:min(i+512, len(blk))])
			}
			now := pos + 1600
			if vad.IsSpeech() {
				lastSpeech = now
			}
			popped := false
			for !vad.IsEmpty() {
				vad.Pop()
				popped = true
			}
			span := float64(now-sim.base) / 16000
			switch {
			case popped:
				toks := sim.window(now)
				if (p.minWindow > 0 && span >= p.minWindow || float64(now-lastSpeech)/16000 >= p.longPause) && len(toks) > 0 {
					sim.commit(toks, len(toks), now)
					continue
				}
				if n, cut := sim.boundary(toks, now, false); n > 0 {
					sim.commit(toks, n, cut)
				}
			case span >= p.maxWindow:
				toks := sim.window(now)
				n, cut := sim.boundary(toks, now, false)
				if n < 0 {
					n, cut = sim.boundary(toks, now, true)
				}
				if n > 0 {
					sim.commit(toks, n, cut)
				} else {
					sim.commit(toks, len(toks), now) // nothing better: keep it all
				}
			}
		}
		if sim.base < len(all) {
			toks := sim.window(len(all))
			sim.commit(toks, len(toks), len(all))
		}
		so.DeleteVoiceActivityDetector(vad)
		var b strings.Builder
		for _, t := range sim.final {
			b.WriteString(t.text)
		}
		hyp := strings.TrimSpace(b.String())
		e := editDistance(norm(it.Reference), norm(hyp))
		errs += e
		words += len(norm(it.Reference))
		decodes += sim.decodes
		decodedSec += sim.decoded
		audioSec += float64(len(all)) / 16000
		if os.Getenv("VERBOSE") != "" {
			fmt.Printf("%s %d/%d decodes=%d\n  REF %s\n  HYP %s\n", it.Wav, e, len(norm(it.Reference)), sim.decodes, it.Reference, hyp)
		}
	}
	fmt.Printf("simulate %+v n=%d WER=%.2f%% (%d/%d) decodes=%d decoded/audio=%.2f wall=%v\n", p, len(items),
		100*float64(errs)/float64(words), errs, words, decodes, decodedSec/audioSec, time.Since(t0).Round(time.Second))
}
