//go:build vulkan

package speech

// Built with -tags vulkan against libtranscribe (transcribe.cpp v0.4.1 with
// its Vulkan backend); scripts/install --vulkan sets CGO_CFLAGS and
// CGO_LDFLAGS and ships the libraries next to the binary.

/*
#cgo LDFLAGS: -ltranscribe
#include <stdlib.h>
#include <stdio.h>
#ifdef __GLIBC__
#include <malloc.h>
#endif
#include <transcribe/parakeet.h>

// warnings keeps the library's warnings and errors and drops its per-run
// scheduler and decoder chatter.
static void warnings(transcribe_log_level level, const char *msg, void *ud) {
	(void)ud;
	if (level == TRANSCRIBE_LOG_LEVEL_WARN || level == TRANSCRIBE_LOG_LEVEL_ERROR)
		fputs(msg, stderr);
}
static void quiet(void) { transcribe_log_set(warnings, NULL); }

// trim returns freed heap pages to the system.
static void trim(void) {
#ifdef __GLIBC__
	malloc_trim(0);
#endif
}
*/
import "C"

import (
	"errors"
	"fmt"
	"math"
	"os"
	"sync"
	"time"
	"unsafe"
)

// The log callback must be installed once, before any model loads.
func init() { C.quiet() }

// Vulkan is the final Parakeet recognizer on transcribe.cpp's Vulkan
// backend, loaded lazily from a GGUF file. It is safe for concurrent use;
// decodes are serialized, as the library allows one run in flight per
// model.
type Vulkan struct {
	cfg   VulkanConfig
	mu    sync.Mutex
	model *C.struct_transcribe_model
	sess  *C.struct_transcribe_session
	runs  int
	last  time.Time   // end of the latest decode
	idle  *time.Timer // trims TrimIdle after the latest decode
}

// NewVulkan checks that the GGUF file exists; the model loads on Warm or
// the first decode.
func NewVulkan(cfg VulkanConfig) (*Vulkan, error) {
	if info, err := os.Stat(cfg.Model); err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
		return nil, fmt.Errorf("GGUF model missing: %s; run dictatr models install --vulkan", cfg.Model)
	}
	return &Vulkan{cfg: cfg}, nil
}

func check(st C.transcribe_status, what string) error {
	if st == C.TRANSCRIBE_OK {
		return nil
	}
	return fmt.Errorf("transcribe.cpp %s: %s", what, C.GoString(C.transcribe_status_string(C.int(st))))
}

// load opens the model on a Vulkan device and proves it with one decode,
// so a driver that loads but cannot compute fails here rather than on the
// first dictation. It also builds the shaders the first decode needs.
// Callers hold v.mu.
func (v *Vulkan) load() error {
	if v.sess != nil {
		return nil
	}
	if !bool(C.transcribe_backend_available(C.TRANSCRIBE_BACKEND_VULKAN)) {
		return errors.New("no Vulkan device available")
	}
	var lp C.struct_transcribe_model_load_params
	C.transcribe_model_load_params_init(&lp)
	lp.backend = C.TRANSCRIBE_BACKEND_VULKAN
	path := C.CString(v.cfg.Model)
	defer C.free(unsafe.Pointer(path))
	if err := check(C.transcribe_model_load_file(path, &lp, &v.model), "loading "+v.cfg.Model); err != nil {
		v.model = nil
		return err
	}
	if err := v.open(); err != nil {
		v.free()
		return err
	}
	if _, err := v.run(make([]float32, sampleRate)); err != nil {
		v.free()
		return fmt.Errorf("probe decode: %w", err)
	}
	return nil
}

func (v *Vulkan) open() error {
	var sp C.struct_transcribe_session_params
	C.transcribe_session_params_init(&sp)
	sp.n_threads = C.int(v.cfg.Threads)
	if err := check(C.transcribe_session_init(v.model, &sp, &v.sess), "session"); err != nil {
		v.sess = nil
		return err
	}
	return nil
}

// free releases the session and the model. Callers hold v.mu.
func (v *Vulkan) free() {
	if v.sess != nil {
		C.transcribe_session_free(v.sess)
		v.sess = nil
	}
	if v.model != nil {
		C.transcribe_model_free(v.model)
		v.model = nil
	}
}

// Backend names the device the model runs on, or "" before it loads.
func (v *Vulkan) Backend() string {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.model == nil {
		return ""
	}
	return C.GoString(C.transcribe_model_backend(v.model))
}

// Warm loads the model off the capture-critical path.
func (v *Vulkan) Warm() error {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.load()
}

// Recognize decodes one window into timed tokens.
func (v *Vulkan) Recognize(samples []float32) ([]Token, error) {
	if len(samples) == 0 {
		return nil, nil
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	if err := v.load(); err != nil {
		return nil, err
	}
	return v.run(samples)
}

// run decodes samples on the open session, then applies the memory policy.
// Callers hold v.mu.
func (v *Vulkan) run(samples []float32) ([]Token, error) {
	var rp C.struct_transcribe_run_params
	C.transcribe_run_params_init(&rp)
	rp.timestamps = C.TRANSCRIBE_TIMESTAMPS_TOKEN
	if err := check(C.transcribe_run(v.sess, (*C.float)(unsafe.Pointer(&samples[0])), C.int(len(samples)), &rp), "decode"); err != nil {
		return nil, err
	}
	n := int(C.transcribe_n_tokens(v.sess))
	out := make([]Token, 0, n)
	for i := range n {
		var tok C.struct_transcribe_token
		C.transcribe_token_init(&tok)
		if err := check(C.transcribe_get_token(v.sess, C.int(i), &tok), "token"); err != nil {
			return nil, err
		}
		// Pieces start with a space when they begin a word, as sherpa's do.
		t := Token{Text: C.GoString(tok.text), Start: float64(tok.t0_ms) / 1000}
		if p := float64(tok.p); p > 0 && p <= 1 {
			t.LogProb = float32(math.Log(p))
		}
		out = append(out, t)
	}
	v.runs++
	if v.cfg.RotateEvery > 0 && v.runs%v.cfg.RotateEvery == 0 {
		C.transcribe_session_free(v.sess)
		v.sess = nil
		if err := v.open(); err != nil {
			return nil, err
		}
	}
	if v.cfg.TrimIdle > 0 {
		v.last = time.Now()
		if v.idle == nil {
			v.idle = time.AfterFunc(v.cfg.TrimIdle, v.trimIdle)
		} else {
			v.idle.Reset(v.cfg.TrimIdle)
		}
	}
	return out, nil
}

// trimIdle trims once no decode has run for TrimIdle, so the pages the
// decodes freed go back to the system between dictations rather than
// between the decodes of one.
func (v *Vulkan) trimIdle() {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.sess != nil && time.Since(v.last) >= v.cfg.TrimIdle {
		C.trim()
	}
}

// Trim returns the heap pages freed since the last decode to the system.
func (v *Vulkan) Trim() {
	v.mu.Lock()
	defer v.mu.Unlock()
	C.trim()
}

// Close frees the model after any in-flight decode.
func (v *Vulkan) Close() {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.idle != nil {
		v.idle.Stop()
	}
	v.free()
}
