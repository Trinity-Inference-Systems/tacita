// Command asrlab builds the synthetic dictation benchmark and measures
// dictatr's offline recognizer and transcript windowing on it (see
// experiments/README.md).
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	so "github.com/k2-fsa/sherpa-onnx-go/sherpa_onnx"

	"gitlab.com/integral-inference/dictatr/internal/audio"
	"gitlab.com/integral-inference/dictatr/internal/transcript"
)

func newRec(dir string, threads int, method, hotwords string, score float32) *so.OfflineRecognizer {
	cfg := so.OfflineRecognizerConfig{
		FeatConfig: so.FeatureConfig{SampleRate: 16000, FeatureDim: 80},
		ModelConfig: so.OfflineModelConfig{
			Transducer: so.OfflineTransducerModelConfig{
				Encoder: filepath.Join(dir, "encoder.int8.onnx"),
				Decoder: filepath.Join(dir, "decoder.int8.onnx"),
				Joiner:  filepath.Join(dir, "joiner.int8.onnx"),
			},
			Tokens:     filepath.Join(dir, "tokens.txt"),
			NumThreads: threads,
			Provider:   "cpu",
			ModelType:  "nemo_transducer",
		},
		DecodingMethod: method,
		MaxActivePaths: 4,
		HotwordsFile:   hotwords,
		HotwordsScore:  score,
	}
	return so.NewOfflineRecognizer(&cfg)
}

func decode(rec *so.OfflineRecognizer, samples []float32) (*so.OfflineRecognizerResult, time.Duration) {
	t0 := time.Now()
	s := so.NewOfflineStream(rec)
	defer so.DeleteOfflineStream(s)
	s.AcceptWaveform(16000, samples)
	rec.Decode(s)
	return s.GetResult(), time.Since(t0)
}

func main() {
	dir := flag.String("model", os.ExpandEnv("$HOME/.local/share/dictatr/models/sherpa-onnx-nemo-parakeet-unified-en-0.6b-int8-non-streaming"), "")
	mode := flag.String("mode", "probe", "probe | speed")
	method := flag.String("method", "greedy_search", "")
	hot := flag.String("hotwords", "", "hotwords file")
	score := flag.Float64("score", 1.5, "")
	threads := flag.Int("threads", 4, "")
	count := flag.Int("count", 24, "dictations to build")
	per := flag.Int("per", 4, "utterances per dictation")
	pauses := flag.Int("pauses", 1, "mid-sentence pauses per utterance")
	out := flag.String("out", "data/dictation-bench/dict", "")
	flag.Parse()
	switch *mode {
	case "mkdict":
		mkdict(*dir, "data/dictation-bench/utt/manifest.json", *out, *count, *per, 11, *pauses)
	case "oracle":
		oracle(*dir, flag.Arg(0), *method, *hot, float32(*score), *threads, *count)
	case "stream":
		var o transcript.Options
		if _, err := fmt.Sscanf(flag.Arg(1), "%g,%g,%g,%g,%g", &o.Context, &o.MaxWindow, &o.MinGap, &o.PauseCut, &o.StableTail); err != nil {
			panic(err)
		}
		speed := 8.0
		if v := os.Getenv("SPEED"); v != "" {
			fmt.Sscanf(v, "%g", &speed)
		}
		streamEval(*dir, flag.Arg(0), speed, *count, o)
	case "simulate":
		var p simParams
		if _, err := fmt.Sscanf(flag.Arg(1), "%g,%g,%g,%g,%g,%g,%g,%g", &p.minGap, &p.longPause, &p.maxWindow, &p.stableTail, &p.minSilence, &p.ctx, &p.gapAny, &p.minWindow); err != nil {
			panic(err)
		}
		simulate(*dir, flag.Arg(0), *method, *threads, *count, p)
	case "probe":
		rec := newRec(*dir, *threads, *method, *hot, float32(*score))
		if rec == nil {
			fmt.Println("recognizer nil")
			os.Exit(1)
		}
		for _, wav := range flag.Args() {
			samples, _, err := audio.ReadWAV(wav)
			if err != nil {
				panic(err)
			}
			r, dt := decode(rec, samples)
			fmt.Printf("%s (%.2fs audio, %v)\n  text=%q\n", wav, float64(len(samples))/16000, dt.Round(time.Millisecond), r.Text)
			var b strings.Builder
			for i, tok := range r.Tokens {
				ts, du := float32(-1), float32(-1)
				if i < len(r.Timestamps) {
					ts = r.Timestamps[i]
				}
				if i < len(r.Durations) {
					du = r.Durations[i]
				}
				fmt.Fprintf(&b, "[%q %.2f+%.2f] ", tok, ts, du)
			}
			fmt.Printf("  ntok=%d nts=%d ndur=%d nlp=%d\n  %s\n", len(r.Tokens), len(r.Timestamps), len(r.Durations), len(r.YsLogProbs), b.String())
		}
	case "speed":
		var all []float32
		for _, wav := range flag.Args() {
			s, _, err := audio.ReadWAV(wav)
			if err != nil {
				panic(err)
			}
			all = append(all, s...)
		}
		for _, th := range []int{2, 4, 6, 8, 12} {
			rec := newRec(*dir, th, *method, "", 0)
			decode(rec, all[:16000*5]) // warm
			for _, sec := range []int{3, 6, 12, 24, 48} {
				n := min(len(all), sec*16000)
				var best time.Duration
				for k := range 3 {
					_, dt := decode(rec, all[:n])
					if k == 0 || dt < best {
						best = dt
					}
				}
				fmt.Printf("threads=%2d audio=%2ds decode=%v rtf=%.3f\n", th, sec, best.Round(time.Millisecond), best.Seconds()/float64(sec))
			}
			so.DeleteOfflineRecognizer(rec)
		}
	}
}
