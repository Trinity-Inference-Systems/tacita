package main

/*
#cgo CFLAGS: -O3
#cgo linux LDFLAGS: -lm
#cgo android LDFLAGS: -lm
#cgo darwin LDFLAGS: -framework Accelerate
#include "titanet.h"
#include <stdlib.h>
*/
import "C"

import (
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"unsafe"

	"gitlab.com/integral-inference/tacita/internal/voice"
)

// titanetEmbedder implements voice.Embedder on top of our zero-dependency C
// TitaNet-Small engine (loads nemo_en_titanet_small.onnx directly, ~26.8 MB
// RAM when loaded, 0 MB when off).
type titanetEmbedder struct {
	mu     sync.RWMutex
	model  *C.tacita_titanet
	closed bool
}

func loadTitanetFile(path string) (*titanetEmbedder, error) {
	if path == "" {
		return nil, errors.New("empty voice model path")
	}
	cp := C.CString(path)
	defer C.free(unsafe.Pointer(cp))
	m := C.tacita_titanet_load_file(cp)
	if m == nil {
		return nil, fmt.Errorf("failed to load TitaNet model %s", path)
	}
	return &titanetEmbedder{model: m}, nil
}

func loadTitanetBytes(data []byte) (*titanetEmbedder, error) {
	if len(data) == 0 {
		return nil, errors.New("empty model bytes")
	}
	m := C.tacita_titanet_load_bytes((*C.uint8_t)(unsafe.Pointer(&data[0])), C.size_t(len(data)))
	if m == nil {
		return nil, errors.New("invalid TitaNet ONNX model")
	}
	return &titanetEmbedder{model: m}, nil
}

func (e *titanetEmbedder) Close() {
	if e == nil {
		return
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.closed && e.model != nil {
		C.tacita_titanet_free(e.model)
		e.model = nil
		e.closed = true
	}
}

func (e *titanetEmbedder) Embed(samples []float32) ([]float32, error) {
	if e == nil {
		return nil, errors.New("voice model not loaded")
	}
	if len(samples) < 400 {
		return nil, errors.New("too little audio for a voice embedding")
	}
	e.mu.RLock()
	defer e.mu.RUnlock()
	if e.closed || e.model == nil {
		return nil, errors.New("voice model closed")
	}
	var out [192]C.float
	rc := C.tacita_titanet_embed(
		e.model,
		(*C.float)(unsafe.Pointer(&samples[0])),
		C.int32_t(len(samples)),
		&out[0],
	)
	if rc != 0 {
		return nil, fmt.Errorf("titanet embed failed (%d)", int(rc))
	}
	res := make([]float32, 192)
	for i := range 192 {
		res[i] = float32(out[i])
	}
	return res, nil
}

func parseVoiceProfileJSON(raw string) *voice.Profile {
	if raw == "" {
		return nil
	}
	var p voice.Profile
	if err := json.Unmarshal([]byte(raw), &p); err != nil {
		return nil
	}
	if p.Version != 1 || len(p.Embedding) == 0 {
		return nil
	}
	return &p
}

func enrollVoiceJSON(emb *titanetEmbedder, samples []float32, modelName, deviceName string) string {
	type enrollResp struct {
		OK       bool           `json:"ok"`
		Error    string         `json:"error,omitempty"`
		Profile  *voice.Profile `json:"profile,omitempty"`
		Clips    int            `json:"clips,omitempty"`
		SelfMin  float32        `json:"self_min,omitempty"`
		SelfMean float32        `json:"self_mean,omitempty"`
	}
	if emb == nil {
		b, _ := json.Marshal(enrollResp{OK: false, Error: "voice model not loaded"})
		return string(b)
	}
	if modelName == "" {
		modelName = "nemo_en_titanet_small.onnx"
	}
	p, err := voice.Enroll(emb, samples, modelName, deviceName)
	if err != nil {
		b, _ := json.Marshal(enrollResp{OK: false, Error: err.Error()})
		return string(b)
	}
	minSim := float32(1.0)
	var sum float32
	for _, s := range p.Self {
		if s < minSim {
			minSim = s
		}
		sum += s
	}
	meanSim := float32(0)
	if len(p.Self) > 0 {
		meanSim = sum / float32(len(p.Self))
	}
	b, _ := json.Marshal(enrollResp{
		OK:       true,
		Profile:  p,
		Clips:    len(p.Self),
		SelfMin:  minSim,
		SelfMean: meanSim,
	})
	return string(b)
}
