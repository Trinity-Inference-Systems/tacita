package daemon

import (
	"fmt"
	"log"
	"sync"
	"time"

	"gitlab.com/integral-inference/tacita/internal/config"
	"gitlab.com/integral-inference/tacita/internal/llm"
	"gitlab.com/integral-inference/tacita/internal/meeting"
	"gitlab.com/integral-inference/tacita/internal/speech"
)

// noopStreaming is used when a multilingual final model (Parakeet Ultra) is active:
// avoids loading the 134 MB zh-en Zipformer preview model and lets Parakeet itself
// drive live preview without injecting zh-en <ALTERNATE_ASR> noise.
type noopStreaming struct{}

func (noopStreaming) NewStream()              {}
func (noopStreaming) Accept([]float32) string { return "" }
func (noopStreaming) Finalize(float64) string { return "" }
func (noopStreaming) Close()                  {}

// NewEngines bundles engines with a release function.
func NewEngines(vad VAD, kws Spotter, streaming Streaming, refiner Refiner, proc *meeting.Processor,
	release func()) *Engines {
	return &Engines{VAD: vad, KWS: kws, Streaming: streaming, Refiner: refiner, Meeting: proc, close: release}
}

// BuildEngines loads every dictation model named by cfg. Speaker models load
// lazily on the first meeting.
func BuildEngines(cfg *config.Config) (*Engines, error) {
	resolve := func(p string) (string, error) {
		r, err := cfg.Resolve(p)
		if err != nil {
			return "", fmt.Errorf("invalid model path: %w", err)
		}
		return r, nil
	}
	vadPath, err := resolve(cfg.VAD.Model)
	if err != nil {
		return nil, err
	}
	kwsDir, err := resolve(cfg.KWS.ModelDir)
	if err != nil {
		return nil, err
	}
	finalDir, err := resolve(cfg.ASR.FinalEN)
	if err != nil {
		return nil, err
	}
	finalDir = installedFinalDir(cfg, finalDir, resolve, speech.OfflineInstalled, log.Default())
	seg, err := resolve(cfg.Meeting.SegmentationModel)
	if err != nil {
		return nil, err
	}
	emb, err := resolve(cfg.Meeting.EmbeddingModel)
	if err != nil {
		return nil, err
	}
	echo, err := resolve(cfg.Meeting.EchoModel)
	if err != nil {
		return nil, err
	}
	vadConfig := speech.VADConfig{Model: vadPath, Threshold: cfg.VAD.Threshold,
		MinSilenceDuration: cfg.VAD.MinSilenceDuration, MaxSpeechDuration: cfg.VAD.MaxSpeechDuration}
	vad, err := speech.NewVAD(vadConfig)
	if err != nil {
		return nil, err
	}
	// The spotter runs on every audio chunk while idle. One thread keeps up
	// easily; more leave ONNX Runtime's worker threads spinning between
	// chunks, which cost a whole core while idle on Windows.
	kws, err := speech.NewKWS(speech.KWSConfig{ModelDir: kwsDir, Chunk: cfg.KWS.Chunk, Score: cfg.KWS.Score,
		Threshold: cfg.KWS.Threshold, WakePhrase: cfg.KWS.WakePhrase, EndPhrase: cfg.KWS.EndPhrase,
		Threads: 1})
	if err != nil {
		vad.Close()
		return nil, err
	}
	opts := speech.DefaultEngineOptions(cfg.ASR.Threads)
	opts.Spinning = cfg.ASR.Spinning
	// Without the memory pattern, a decode no longer keeps a second set of
	// buffers planned for an earlier input length: 181 MB less peak RSS in
	// the stream at no measured cost (experiments/results/speed).
	opts.MemPattern = false
	opts.BlankPenalty = float32(cfg.ASR.BlankPenalty)
	var stream interface {
		Streaming
		Close()
	}
	if cfg.IsMultilingualModel() {
		stream = noopStreaming{}
	} else {
		streamDir, err := resolve(cfg.ASR.Streaming)
		if err != nil {
			return nil, err
		}
		s, err := speech.NewStreamingWith(streamDir, opts)
		if err != nil {
			vad.Close()
			kws.Close()
			return nil, err
		}
		stream = s
	}
	refiner := finalRefiner(cfg, speech.NewRefinerWith(finalDir, opts), log.Default())
	proc := &meeting.Processor{Segmentation: seg, Embedding: emb, Echo: echo, Threads: cfg.ASR.Threads,
		Summarizer: &meeting.Summarizer{Client: &llm.Client{Endpoint: cfg.Meeting.SummaryEndpoint,
			Model: cfg.Meeting.SummaryModel, APIKeyEnv: cfg.Meeting.SummaryAPIKeyEnv}}}
	// A meeting's system audio needs a detector of its own; it loads with
	// the first meeting that records system audio.
	var vadMu sync.Mutex
	var systemVAD *speech.VAD
	e := NewEngines(vad, kws, stream, refiner, proc, func() {
		vad.Close()
		kws.Close()
		stream.Close()
		refiner.Close()
		proc.Close()
		vadMu.Lock()
		if systemVAD != nil {
			systemVAD.Close()
			systemVAD = nil
		}
		vadMu.Unlock()
	})
	e.SystemVAD = func() (VAD, error) {
		vadMu.Lock()
		defer vadMu.Unlock()
		if systemVAD == nil {
			v, err := speech.NewVAD(vadConfig)
			if err != nil {
				return nil, err
			}
			systemVAD = v
		}
		return systemVAD, nil
	}
	e.RecordingVAD = func() (VAD, func(), error) {
		v, err := speech.NewVAD(vadConfig)
		if err != nil {
			return nil, nil, err
		}
		return v, v.Close, nil
	}
	return e, nil
}

// installedFinalDir keeps dictation on the previous default final model
// while the current default is not installed: updating replaces the
// default, but its download waits for `tacita models install`.
func installedFinalDir(cfg *config.Config, dir string, resolve func(string) (string, error),
	installed func(string) bool, logger Logger) string {
	prev := cfg.FinalENFallback()
	if prev == "" || installed(dir) {
		return dir
	}
	if p, err := resolve(prev); err == nil && installed(p) {
		logger.Printf("final model %s is not installed; using %s until `tacita models install` fetches it", dir, p)
		return p
	}
	return dir
}

// vulkanTrimIdle hands the heap the Vulkan recognizer's decodes freed back
// to the system after a second without a decode: it halves the memory held
// between dictations, where trimming after every decode would make the
// next decode fault its pages back in (experiments/results/vulkan).
const vulkanTrimIdle = time.Second

// closingRefiner is a Refiner the engines' release frees.
type closingRefiner interface {
	Refiner
	Close()
}

// finalRefiner returns transcribe.cpp (Metal, Vulkan, or CPU_REPACK per
// asr.engine) when this build and the GGUF file can provide it, with sherpa
// as the fallback; asr.engine = "sherpa" bypasses transcribe.cpp directly.
func finalRefiner(cfg *config.Config, sherpa closingRefiner, logger Logger) closingRefiner {
	if cfg.ASR.Engine == config.EngineSherpa {
		return sherpa
	}
	gguf, err := cfg.Resolve(cfg.EffectiveFinalGGUF())
	if err == nil {
		var v *speech.Vulkan
		v, err = speech.NewVulkan(speech.VulkanConfig{
			Model:      gguf,
			Backend:    cfg.ASR.Engine,
			Threads:    cfg.ASR.Threads,
			Language:   cfg.EffectiveLanguage(),
			CleanStyle: cfg.Polish.Deterministic,
			TrimIdle:   vulkanTrimIdle,
		})
		if err == nil {
			return &fallbackRefiner{primary: v, backup: sherpa, log: logger}
		}
	}
	logger.Printf("transcribe.cpp final ASR unavailable (%s), using sherpa-onnx: %v", cfg.ASR.Engine, err)
	return sherpa
}

// fallbackRefiner decodes with primary until it fails once, then with
// backup for good: a GPU that failed to load or decode is not retried
// until the engines are rebuilt.
type fallbackRefiner struct {
	primary, backup closingRefiner
	log             Logger
	mu              sync.Mutex
	failed          bool
}

func (f *fallbackRefiner) usable() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return !f.failed
}

// fail switches to backup and frees primary's device memory.
func (f *fallbackRefiner) fail(err error) {
	f.mu.Lock()
	first := !f.failed
	f.failed = true
	f.mu.Unlock()
	if first {
		f.log.Printf("transcribe.cpp final ASR failed, using sherpa-onnx: %v", err)
		f.primary.Close()
	}
}

func (f *fallbackRefiner) Warm() error {
	if f.usable() {
		err := f.primary.Warm()
		if err == nil {
			if b, ok := f.primary.(interface{ Backend() string }); ok {
				f.log.Printf("final ASR on %s (transcribe.cpp)", b.Backend())
			}
			return nil
		}
		f.fail(err)
	}
	return f.backup.Warm()
}

// vocabRefiner is an optional Refiner extension that passes custom vocabulary
// terms directly into Parakeet's native PhraseBoost decoder.
type vocabRefiner interface {
	RecognizeWithVocab(samples []float32, vocab []string) ([]speech.Token, error)
}

func (f *fallbackRefiner) Recognize(samples []float32) ([]speech.Token, error) {
	return f.RecognizeWithVocab(samples, nil)
}

func (f *fallbackRefiner) RecognizeWithVocab(samples []float32, vocab []string) ([]speech.Token, error) {
	if f.usable() {
		var (
			toks []speech.Token
			err  error
		)
		if vr, ok := f.primary.(vocabRefiner); ok && len(vocab) > 0 {
			toks, err = vr.RecognizeWithVocab(samples, vocab)
		} else {
			toks, err = f.primary.Recognize(samples)
		}
		if err == nil {
			return toks, nil
		}
		f.fail(err)
	}
	return f.backup.Recognize(samples)
}

func (f *fallbackRefiner) Close() {
	f.primary.Close()
	f.backup.Close()
}
