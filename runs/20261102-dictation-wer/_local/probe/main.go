// Probe for run 20261102-dictation-wer (L1): does sherpa-onnx 1.13.8 fill per-token log-probs for the
// installed Parakeet Unified model under greedy decoding, and does modified beam search accept a
// hotwords file for it? Research scaffolding only; not part of the product.
//
//	go run ./runs/20261102-dictation-wer/_local/probe data/dictation-bench/utt/fleurs-0000.wav ...
package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"

	so "github.com/k2-fsa/sherpa-onnx-go/sherpa_onnx"

	"gitlab.com/integral-inference/dictatr/internal/audio"
)

func recognizer(dir, method, hotwords string) *so.OfflineRecognizer {
	cfg := so.OfflineRecognizerConfig{
		FeatConfig: so.FeatureConfig{SampleRate: 16000, FeatureDim: 80},
		ModelConfig: so.OfflineModelConfig{
			Transducer: so.OfflineTransducerModelConfig{
				Encoder: filepath.Join(dir, "encoder.int8.onnx"),
				Decoder: filepath.Join(dir, "decoder.int8.onnx"),
				Joiner:  filepath.Join(dir, "joiner.int8.onnx"),
			},
			Tokens:     filepath.Join(dir, "tokens.txt"),
			NumThreads: 4,
			Provider:   "cpu",
			ModelType:  "nemo_transducer",
		},
		DecodingMethod: method,
		MaxActivePaths: 4,
		HotwordsFile:   hotwords,
		HotwordsScore:  score(),
	}
	return so.NewOfflineRecognizer(&cfg)
}

// score reads PROBE_SCORE (default 1.5).
func score() float32 {
	var s float32 = 1.5
	if v := os.Getenv("PROBE_SCORE"); v != "" {
		if _, err := fmt.Sscan(v, &s); err != nil {
			panic(err)
		}
	}
	return s
}

func main() {
	home, _ := os.UserHomeDir()
	dir := filepath.Join(home, ".local/share/dictatr/models/sherpa-onnx-nemo-parakeet-unified-en-0.6b-int8-non-streaming")
	hot := os.Getenv("PROBE_HOTWORDS")
	if hot == "" {
		hot = filepath.Join(os.TempDir(), "probe-hotwords.txt")
		if err := os.WriteFile(hot, []byte("Schengen\nShenzhen\n"), 0o600); err != nil {
			panic(err)
		}
		defer os.Remove(hot)
	}
	for _, mode := range []struct{ method, hotwords string }{{"greedy_search", ""}, {"modified_beam_search", hot}} {
		rec := recognizer(dir, mode.method, mode.hotwords)
		if rec == nil {
			fmt.Printf("%s hotwords=%v: recognizer failed to load\n", mode.method, mode.hotwords != "")
			continue
		}
		for _, wav := range os.Args[1:] {
			samples, _, err := audio.ReadWAV(wav)
			if err != nil {
				panic(err)
			}
			st := so.NewOfflineStream(rec)
			st.AcceptWaveform(16000, samples)
			rec.Decode(st)
			r := st.GetResult()
			minP := 1.0
			for _, lp := range r.YsLogProbs {
				minP = math.Min(minP, math.Exp(float64(lp)))
			}
			fmt.Printf("%s hotwords=%v %s: tokens=%d ys_log_probs=%d min_token_prob=%.3f text=%q\n",
				mode.method, mode.hotwords != "", filepath.Base(wav), len(r.Tokens), len(r.YsLogProbs), minP, r.Text)
			so.DeleteOfflineStream(st)
		}
		so.DeleteOfflineRecognizer(rec)
	}
}
