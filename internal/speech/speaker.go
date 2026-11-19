package speech

import (
	"errors"
	"fmt"
	"os"
	"sync"

	so "github.com/k2-fsa/sherpa-onnx-go/sherpa_onnx"
)

// SpeakerEmbedder turns speech into a voice embedding with a speaker model
// (TitaNet). It is safe for concurrent use; computations are serialized.
type SpeakerEmbedder struct {
	mu sync.Mutex
	ex *so.SpeakerEmbeddingExtractor
}

// NewSpeakerEmbedder loads the speaker model on one thread: it runs beside
// the recognizers while someone talks and must not compete with them.
func NewSpeakerEmbedder(model string) (*SpeakerEmbedder, error) {
	if info, err := os.Stat(model); err != nil || !info.Mode().IsRegular() {
		return nil, errors.New("speaker model missing; run dictatr models install --meeting")
	}
	ex := so.NewSpeakerEmbeddingExtractor(&so.SpeakerEmbeddingExtractorConfig{Model: model, NumThreads: 1, Provider: "cpu"})
	if ex == nil {
		return nil, fmt.Errorf("cannot load speaker model %s", model)
	}
	return &SpeakerEmbedder{ex: ex}, nil
}

// Embed returns the voice embedding of 16 kHz samples.
func (e *SpeakerEmbedder) Embed(samples []float32) ([]float32, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.ex == nil {
		return nil, errors.New("speaker model closed")
	}
	s := e.ex.CreateStream()
	defer so.DeleteOnlineStream(s)
	s.AcceptWaveform(sampleRate, samples)
	s.InputFinished()
	if !e.ex.IsReady(s) {
		return nil, errors.New("too little audio for a voice embedding")
	}
	return e.ex.Compute(s), nil
}

// Close frees the model after any computation in flight.
func (e *SpeakerEmbedder) Close() {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.ex != nil {
		so.DeleteSpeakerEmbeddingExtractor(e.ex)
		e.ex = nil
	}
}
