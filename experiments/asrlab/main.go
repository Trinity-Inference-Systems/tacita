// Command asrlab builds the synthetic dictation benchmark and measures
// dictatr's offline recognizer and transcript windowing on it (see
// experiments/README.md).
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	so "github.com/k2-fsa/sherpa-onnx-go/sherpa_onnx"

	"gitlab.com/integral-inference/dictatr/internal/audio"
	"gitlab.com/integral-inference/dictatr/internal/speech"
	"gitlab.com/integral-inference/dictatr/internal/transcript"
)

// qwenLanguage is forced on every stream when the model is Qwen3-ASR, which
// otherwise detects the language itself.
var qwenLanguage string

// engineOpts carries -threads, -spin, -mempattern and -blank to every
// recognizer (speed mode overrides the thread count).
var engineOpts = speech.DefaultEngineOptions(4)

func provider() string {
	p, err := engineOpts.Provider()
	if err != nil {
		panic(err)
	}
	return p
}

func newRec(dir string, threads int, method, hotwords string, score float32) *so.OfflineRecognizer {
	if _, err := os.Stat(filepath.Join(dir, "conv_frontend.onnx")); err == nil {
		// Qwen3-ASR, measured against Parakeet; dictatr does not use it.
		qwenLanguage = "English"
		cfg := so.OfflineRecognizerConfig{
			FeatConfig: so.FeatureConfig{SampleRate: 16000, FeatureDim: 128},
			ModelConfig: so.OfflineModelConfig{
				Qwen3ASR: so.OfflineQwen3ASRModelConfig{
					ConvFrontend: filepath.Join(dir, "conv_frontend.onnx"),
					Encoder:      filepath.Join(dir, "encoder.int8.onnx"),
					Decoder:      filepath.Join(dir, "decoder.int8.onnx"),
					Tokenizer:    filepath.Join(dir, "tokenizer"),
					MaxTotalLen:  512, // the export's KV cache length
					MaxNewTokens: 256,
					Temperature:  1e-6,
					TopP:         0.8,
					Seed:         42,
				},
				NumThreads: threads,
				Provider:   provider(),
			},
		}
		return so.NewOfflineRecognizer(&cfg)
	}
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
			Provider:   provider(),
			ModelType:  "nemo_transducer",
		},
		DecodingMethod: method,
		MaxActivePaths: 4,
		HotwordsFile:   hotwords,
		HotwordsScore:  score,
		BlankPenalty:   engineOpts.BlankPenalty,
	}
	return so.NewOfflineRecognizer(&cfg)
}

func decode(rec *so.OfflineRecognizer, samples []float32) (*so.OfflineRecognizerResult, time.Duration) {
	t0 := time.Now()
	s := so.NewOfflineStream(rec)
	defer so.DeleteOfflineStream(s)
	if qwenLanguage != "" {
		s.SetOption("language", qwenLanguage)
	}
	s.AcceptWaveform(16000, samples)
	rec.Decode(s)
	return s.GetResult(), time.Since(t0)
}

func main() {
	dir := flag.String("model", os.ExpandEnv("$HOME/.local/share/dictatr/models/sherpa-onnx-nemo-parakeet-unified-en-0.6b-int8-non-streaming"), "")
	mode := flag.String("mode", "probe", "mkdict | oracle | simulate | stream | vad | probe | speed")
	method := flag.String("method", "greedy_search", "")
	hot := flag.String("hotwords", "", "hotwords file")
	score := flag.Float64("score", 1.5, "")
	threads := flag.Int("threads", 4, "")
	count := flag.Int("count", 24, "dictations to build, or items to decode (0 = all)")
	per := flag.Int("per", 4, "utterances per dictation")
	pauses := flag.Int("pauses", 1, "mid-sentence pauses per utterance")
	out := flag.String("out", "data/dictation-bench/dict", "")
	hyp := flag.String("hyp", "", "oracle and stream: write each item's reference and hypothesis here (JSON lines)")
	spin := flag.Bool("spin", true, "let ONNX Runtime's idle threads spin-wait (its default)")
	memPattern := flag.Bool("mempattern", true, "ONNX Runtime memory pattern (its default)")
	blank := flag.Float64("blank", 0, "blank penalty for greedy and beam search")
	flag.Parse()
	engineOpts = speech.EngineOptions{Threads: *threads, Spinning: *spin, MemPattern: *memPattern, BlankPenalty: float32(*blank)}
	if *hyp != "" {
		f, err := os.Create(*hyp)
		if err != nil {
			panic(err)
		}
		defer f.Close()
		hypOut = json.NewEncoder(f)
	}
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
	case "vad":
		vadEval(flag.Arg(0), flag.Arg(1))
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
