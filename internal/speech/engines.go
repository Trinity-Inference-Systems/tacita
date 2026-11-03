// Package speech wraps the sherpa-onnx engines dictatr uses: Silero VAD,
// the wake/end keyword spotter, the streaming preview recognizer, the
// authoritative offline Parakeet recognizer and offline speaker diarization.
package speech

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	so "github.com/k2-fsa/sherpa-onnx-go/sherpa_onnx"

	"gitlab.com/integral-inference/dictatr/internal/paths"
)

const sampleRate = 16000

// EngineOptions tunes the ONNX Runtime sessions behind the streaming and
// offline recognizers, and the offline greedy decoder.
type EngineOptions struct {
	Threads int
	// Spinning lets ONNX Runtime's idle worker threads busy-wait for the
	// next operator (its default): a little lower latency, a busy core.
	Spinning bool
	// MemPattern lets ONNX Runtime plan buffers from earlier input shapes
	// (its default). Off, each decode allocates as it goes.
	MemPattern bool
	// BlankPenalty is subtracted from the offline recognizer's blank score
	// at every frame; 0 is plain greedy decoding. The streaming recognizer
	// ignores it.
	BlankPenalty float32
}

// DefaultEngineOptions is ONNX Runtime's and sherpa-onnx's own behavior.
func DefaultEngineOptions(threads int) EngineOptions {
	return EngineOptions{Threads: threads, Spinning: true, MemPattern: true}
}

// ortConfig is the sherpa-onnx provider config file content for o, or ""
// when every session option is at ONNX Runtime's default.
func (o EngineOptions) ortConfig() string {
	var b strings.Builder
	if !o.Spinning {
		b.WriteString("SessionConfig.session.intra_op.allow_spinning=0\n")
		b.WriteString("SessionConfig.session.inter_op.allow_spinning=0\n")
	}
	if !o.MemPattern {
		b.WriteString("EnableMemPattern=0\n")
	}
	if b.Len() == 0 {
		return ""
	}
	return "# ONNX Runtime session options written by dictatr (sherpa-onnx provider config)\n" + b.String()
}

// Provider returns the sherpa-onnx provider string for o: "cpu", or
// "cpu:<file>" naming a config file in the cache directory. The file is
// named by its content, so it is written once and never rewritten under a
// running recognizer. sherpa-onnx exits the process on a missing file, so
// it must exist before any recognizer is built.
func (o EngineOptions) Provider() (string, error) {
	conf := o.ortConfig()
	if conf == "" {
		return "cpu", nil
	}
	sum := sha256.Sum256([]byte(conf))
	dir := paths.CacheDir()
	path := filepath.Join(dir, "ort-"+hex.EncodeToString(sum[:6])+".conf")
	if have, err := os.ReadFile(path); err == nil && bytes.Equal(have, []byte(conf)) {
		return "cpu:" + path, nil
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	tmp, err := os.CreateTemp(dir, "ort-*.tmp")
	if err != nil {
		return "", err
	}
	_, werr := tmp.WriteString(conf)
	if err := tmp.Close(); werr == nil {
		werr = err
	}
	if werr == nil {
		werr = os.Rename(tmp.Name(), path)
	}
	if werr != nil {
		os.Remove(tmp.Name())
		return "", fmt.Errorf("write ONNX Runtime options: %w", werr)
	}
	return "cpu:" + path, nil
}

func requireFiles(dir string, names ...string) error {
	var missing []string
	for _, n := range names {
		if info, err := os.Stat(filepath.Join(dir, n)); err != nil || info.Size() == 0 {
			missing = append(missing, n)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("model files missing in %s: %s; run dictatr models install",
			dir, strings.Join(missing, ", "))
	}
	return nil
}

// VADConfig mirrors [vad] in config.toml.
type VADConfig struct {
	Model              string
	Threshold          float64
	MinSilenceDuration float64
	MaxSpeechDuration  float64
}

// VAD is Silero VAD v5 fed with arbitrary-length audio.
type VAD struct {
	det *so.VoiceActivityDetector
	fed int // samples accepted since the last reset
}

// vadResetAfter bounds the samples fed between resets. sherpa-onnx indexes
// the detector's sample buffer with int32 positions that only ever grow, so
// 2^31 samples (37 h at 16 kHz) without a reset crash the process in
// AcceptWaveform. An hour leaves a wide margin and costs nothing: the reset
// happens only in silence with no segment waiting.
const vadResetAfter = 3600 * sampleRate

// vadWindow is Silero's 32 ms input window at 16 kHz.
const vadWindow = 512

// NewVAD loads the detector.
func NewVAD(c VADConfig) (*VAD, error) {
	if info, err := os.Stat(c.Model); err != nil || info.Size() == 0 {
		return nil, fmt.Errorf("VAD model not found: %s; run dictatr models install", c.Model)
	}
	cfg := so.VadModelConfig{
		SileroVad: so.SileroVadModelConfig{
			Model:              c.Model,
			Threshold:          float32(c.Threshold),
			MinSilenceDuration: float32(c.MinSilenceDuration),
			MinSpeechDuration:  0.25,
			WindowSize:         vadWindow,
			MaxSpeechDuration:  float32(c.MaxSpeechDuration),
		},
		SampleRate: sampleRate,
		NumThreads: 1,
		Provider:   "cpu",
	}
	det := so.NewVoiceActivityDetector(&cfg, 30)
	if det == nil {
		return nil, fmt.Errorf("cannot load VAD model %s", c.Model)
	}
	return &VAD{det: det}, nil
}

// Accept feeds samples in Silero-sized windows.
func (v *VAD) Accept(samples []float32) {
	if v.fed >= vadResetAfter && !v.det.IsSpeech() && v.det.IsEmpty() {
		v.det.Reset()
		v.fed = 0
	}
	for i := 0; i < len(samples); i += vadWindow {
		end := min(i+vadWindow, len(samples))
		v.det.AcceptWaveform(samples[i:end])
	}
	v.fed += len(samples)
}

// IsSpeech reports whether speech is currently detected.
func (v *VAD) IsSpeech() bool { return v.det.IsSpeech() }

// PopSegments drains completed speech segments, returning their durations
// in seconds.
func (v *VAD) PopSegments() []float64 {
	var out []float64
	for !v.det.IsEmpty() {
		seg := v.det.Front()
		out = append(out, float64(len(seg.Samples))/sampleRate)
		v.det.Pop()
	}
	return out
}

// Discard drops completed segments without copying their audio or
// resetting the detector (speech heard while idle is never used).
func (v *VAD) Discard() { v.det.Clear() }

// Clear resets detector state.
func (v *VAD) Clear() {
	v.det.Reset()
	v.fed = 0
}

// Close frees the detector.
func (v *VAD) Close() {
	if v.det != nil {
		so.DeleteVoiceActivityDetector(v.det)
		v.det = nil
	}
}

// KWSConfig mirrors [kws] in config.toml.
type KWSConfig struct {
	ModelDir   string
	Chunk      string
	Score      float64
	Threshold  float64
	WakePhrase string
	EndPhrase  string
	Threads    int
}

// KWS spots the configured wake (WAKE) and end (SEND) phrases.
type KWS struct {
	spotter *so.KeywordSpotter
	stream  *so.OnlineStream
}

// NewKWS compiles the phrases and loads the spotter.
func NewKWS(c KWSConfig) (*KWS, error) {
	keywords, err := KeywordLines(c.ModelDir, c.WakePhrase, c.EndPhrase)
	if err != nil {
		return nil, err
	}
	suffix := "epoch-13-avg-2-" + c.Chunk + "-left-64"
	enc, dec, join := "encoder-"+suffix+".int8.onnx", "decoder-"+suffix+".onnx", "joiner-"+suffix+".int8.onnx"
	if err := requireFiles(c.ModelDir, "tokens.txt", enc, dec, join); err != nil {
		return nil, err
	}
	cfg := so.KeywordSpotterConfig{
		FeatConfig: so.FeatureConfig{SampleRate: sampleRate, FeatureDim: 80},
		ModelConfig: so.OnlineModelConfig{
			Transducer: so.OnlineTransducerModelConfig{
				Encoder: filepath.Join(c.ModelDir, enc),
				Decoder: filepath.Join(c.ModelDir, dec),
				Joiner:  filepath.Join(c.ModelDir, join),
			},
			Tokens:     filepath.Join(c.ModelDir, "tokens.txt"),
			NumThreads: c.Threads,
			Provider:   "cpu",
		},
		MaxActivePaths:    4,
		KeywordsScore:     float32(c.Score),
		KeywordsThreshold: float32(c.Threshold),
		KeywordsBuf:       keywords,
		KeywordsBufSize:   len(keywords),
	}
	spotter := so.NewKeywordSpotter(&cfg)
	if spotter == nil {
		return nil, fmt.Errorf("cannot load keyword spotter from %s", c.ModelDir)
	}
	return &KWS{spotter: spotter, stream: so.NewKeywordStream(spotter)}, nil
}

// Accept feeds samples and returns detected labels (WAKE or SEND).
func (k *KWS) Accept(samples []float32) ([]string, error) {
	k.stream.AcceptWaveform(sampleRate, samples)
	var out []string
	for k.spotter.IsReady(k.stream) {
		k.spotter.Decode(k.stream)
		kw := k.spotter.GetResult(k.stream).Keyword
		if kw == "" {
			continue
		}
		label := strings.TrimPrefix(kw, "@")
		if label != Wake && label != Send {
			return out, fmt.Errorf("unexpected keyword label %q; expected WAKE or SEND", kw)
		}
		out = append(out, label)
		k.spotter.Reset(k.stream)
	}
	return out, nil
}

// Close frees the spotter.
func (k *KWS) Close() {
	if k.stream != nil {
		so.DeleteOnlineStream(k.stream)
		k.stream = nil
	}
	if k.spotter != nil {
		so.DeleteKeywordSpotter(k.spotter)
		k.spotter = nil
	}
}

// Streaming is the zipformer2 streaming recognizer used only for previews
// and as a fallback when the offline re-decode fails.
type Streaming struct {
	rec    *so.OnlineRecognizer
	stream *so.OnlineStream
}

// NewStreaming loads the streaming model directory with ONNX Runtime's
// default session options.
func NewStreaming(dir string, threads int) (*Streaming, error) {
	return NewStreamingWith(dir, DefaultEngineOptions(threads))
}

// NewStreamingWith loads the streaming model directory with opts.
func NewStreamingWith(dir string, opts EngineOptions) (*Streaming, error) {
	if err := requireFiles(dir, "tokens.txt", "bpe.model", "encoder.int8.onnx", "decoder.onnx", "joiner.int8.onnx"); err != nil {
		return nil, err
	}
	provider, err := opts.Provider()
	if err != nil {
		return nil, err
	}
	cfg := so.OnlineRecognizerConfig{
		FeatConfig: so.FeatureConfig{SampleRate: sampleRate, FeatureDim: 80},
		ModelConfig: so.OnlineModelConfig{
			Transducer: so.OnlineTransducerModelConfig{
				Encoder: filepath.Join(dir, "encoder.int8.onnx"),
				Decoder: filepath.Join(dir, "decoder.onnx"),
				Joiner:  filepath.Join(dir, "joiner.int8.onnx"),
			},
			Tokens:       filepath.Join(dir, "tokens.txt"),
			NumThreads:   opts.Threads,
			Provider:     provider,
			ModelType:    "zipformer2",
			ModelingUnit: "bpe",
			BpeVocab:     filepath.Join(dir, "bpe.model"),
		},
		DecodingMethod: "greedy_search",
		MaxActivePaths: 4,
	}
	rec := so.NewOnlineRecognizer(&cfg)
	if rec == nil {
		return nil, fmt.Errorf("cannot load streaming recognizer from %s", dir)
	}
	return &Streaming{rec: rec}, nil
}

// NewStream starts a fresh utterance.
func (s *Streaming) NewStream() {
	if s.stream != nil {
		so.DeleteOnlineStream(s.stream)
	}
	s.stream = so.NewOnlineStream(s.rec)
}

// Accept feeds samples and returns the current partial hypothesis.
func (s *Streaming) Accept(samples []float32) string {
	if s.stream == nil {
		s.NewStream()
	}
	s.stream.AcceptWaveform(sampleRate, samples)
	for s.rec.IsReady(s.stream) {
		s.rec.Decode(s.stream)
	}
	return s.rec.GetResult(s.stream).Text
}

// Finalize flushes the stream with trailing silence and returns its text.
func (s *Streaming) Finalize(tailSeconds float64) string {
	if s.stream == nil {
		return ""
	}
	s.stream.AcceptWaveform(sampleRate, make([]float32, int(tailSeconds*sampleRate)))
	for s.rec.IsReady(s.stream) {
		s.rec.Decode(s.stream)
	}
	return s.rec.GetResult(s.stream).Text
}

// Close frees the recognizer.
func (s *Streaming) Close() {
	if s.stream != nil {
		so.DeleteOnlineStream(s.stream)
		s.stream = nil
	}
	if s.rec != nil {
		so.DeleteOnlineRecognizer(s.rec)
		s.rec = nil
	}
}

// Token is one recognized piece. Text starts with a space when it begins a
// word; Start is its emission time in seconds from the start of the input;
// LogProb is the decoder's log-probability of the piece (0 when the engine
// does not report one).
type Token struct {
	Text    string
	Start   float64
	LogProb float32
}

// Offline is the English Parakeet transducer recognizer. It is safe for
// concurrent use; decodes are serialized.
//
// It decodes greedily. sherpa-onnx's modified beam search, which hotwords
// would need, raised WER on multi-sentence windows (12.1% against 10.3% on
// paused FLEURS dictations) while gaining 0.2 points on single sentences.
type Offline struct {
	mu  sync.Mutex
	rec *so.OfflineRecognizer
}

// offlineFiles are the files of a Parakeet model directory.
var offlineFiles = []string{"tokens.txt", "encoder.int8.onnx", "decoder.int8.onnx", "joiner.int8.onnx"}

// OfflineInstalled reports whether dir holds a Parakeet model directory.
func OfflineInstalled(dir string) bool { return requireFiles(dir, offlineFiles...) == nil }

// NewOffline loads the Parakeet model directory with ONNX Runtime's default
// session options and plain greedy decoding.
func NewOffline(dir string, threads int) (*Offline, error) {
	return NewOfflineWith(dir, DefaultEngineOptions(threads))
}

// NewOfflineWith loads the Parakeet model directory with opts.
func NewOfflineWith(dir string, opts EngineOptions) (*Offline, error) {
	if err := requireFiles(dir, offlineFiles...); err != nil {
		return nil, err
	}
	provider, err := opts.Provider()
	if err != nil {
		return nil, err
	}
	cfg := so.OfflineRecognizerConfig{
		FeatConfig: so.FeatureConfig{SampleRate: sampleRate, FeatureDim: 80},
		ModelConfig: so.OfflineModelConfig{
			Transducer: so.OfflineTransducerModelConfig{
				Encoder: filepath.Join(dir, "encoder.int8.onnx"),
				Decoder: filepath.Join(dir, "decoder.int8.onnx"),
				Joiner:  filepath.Join(dir, "joiner.int8.onnx"),
			},
			Tokens:     filepath.Join(dir, "tokens.txt"),
			NumThreads: opts.Threads,
			Provider:   provider,
			ModelType:  "nemo_transducer",
		},
		DecodingMethod: "greedy_search",
		MaxActivePaths: 4,
		BlankPenalty:   opts.BlankPenalty,
	}
	rec := so.NewOfflineRecognizer(&cfg)
	if rec == nil {
		return nil, fmt.Errorf("cannot load offline recognizer from %s", dir)
	}
	return &Offline{rec: rec}, nil
}

// Recognize decodes one utterance into timed tokens.
func (o *Offline) Recognize(samples []float32) ([]Token, error) {
	if len(samples) == 0 {
		return nil, nil
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.rec == nil {
		return nil, errors.New("offline recognizer closed")
	}
	stream := so.NewOfflineStream(o.rec)
	defer so.DeleteOfflineStream(stream)
	stream.AcceptWaveform(sampleRate, samples)
	o.rec.Decode(stream)
	r := stream.GetResult()
	out := make([]Token, len(r.Tokens))
	for i, t := range r.Tokens {
		out[i].Text = t
		if i < len(r.Timestamps) {
			out[i].Start = float64(r.Timestamps[i])
		}
		if i < len(r.YsLogProbs) {
			out[i].LogProb = r.YsLogProbs[i]
		}
	}
	return out, nil
}

// Close frees the recognizer after any in-flight decode.
func (o *Offline) Close() {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.rec != nil {
		so.DeleteOfflineRecognizer(o.rec)
		o.rec = nil
	}
}

// Refiner lazily loads the offline recognizer on first use (or Warm).
// A missing model is an install error, never a silent model switch.
type Refiner struct {
	dir    string
	opts   EngineOptions
	mu     sync.Mutex
	engine *Offline
}

// NewRefiner prepares a lazily loaded offline recognizer with ONNX
// Runtime's default session options and plain greedy decoding.
func NewRefiner(dir string, threads int) *Refiner {
	return NewRefinerWith(dir, DefaultEngineOptions(threads))
}

// NewRefinerWith prepares a lazily loaded offline recognizer with opts.
func NewRefinerWith(dir string, opts EngineOptions) *Refiner {
	return &Refiner{dir: dir, opts: opts}
}

func (r *Refiner) load() (*Offline, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.engine == nil {
		e, err := NewOfflineWith(r.dir, r.opts)
		if err != nil {
			return nil, err
		}
		r.engine = e
	}
	return r.engine, nil
}

// Warm loads the model off the capture-critical path.
func (r *Refiner) Warm() error {
	_, err := r.load()
	return err
}

// Recognize decodes one window into timed tokens.
func (r *Refiner) Recognize(samples []float32) ([]Token, error) {
	e, err := r.load()
	if err != nil {
		return nil, err
	}
	return e.Recognize(samples)
}

// Close frees the loaded model.
func (r *Refiner) Close() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.engine != nil {
		r.engine.Close()
		r.engine = nil
	}
}
