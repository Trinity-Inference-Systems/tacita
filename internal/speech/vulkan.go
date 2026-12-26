//go:build tcpp || vulkan

package speech

// Built with -tags tcpp (or -tags vulkan) against libtranscribe
// (transcribe.cpp v0.6.0 with Metal on macOS, Vulkan on Linux, and
// CPU_REPACK SIMD kernels everywhere). scripts/build-transcribe builds the
// library and release/install scripts ship it beside the binary.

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

static inline void run_set_vocab(struct transcribe_run_params *rp, char **terms, int n) {
	rp->vocabulary = (const char * const *)terms;
	rp->n_vocabulary = n;
}

static inline transcribe_status run_buffered_parakeet(
	struct transcribe_session *sess,
	const float *samples,
	int n_samples,
	const struct transcribe_run_params *rp,
	int32_t left_ms,
	int32_t chunk_ms,
	int32_t right_ms
) {
	struct transcribe_parakeet_buffered_stream_ext ext;
	transcribe_parakeet_buffered_stream_ext_init(&ext);
	ext.left_ms = left_ms;
	ext.chunk_ms = chunk_ms;
	ext.right_ms = right_ms;

	struct transcribe_stream_params sp;
	transcribe_stream_params_init(&sp);
	sp.commit_policy = TRANSCRIBE_STREAM_COMMIT_ON_FINALIZE;
	sp.family = &ext.ext;

	transcribe_status st = transcribe_stream_begin(sess, rp, &sp);
	if (st != TRANSCRIBE_OK) {
		return st;
	}
	const int step = 51200; // 3.2 s chunks at 16 kHz
	struct transcribe_stream_update upd;
	for (int off = 0; off < n_samples; off += step) {
		int n = n_samples - off;
		if (n > step) n = step;
		transcribe_stream_update_init(&upd);
		st = transcribe_stream_feed(sess, samples + off, n, &upd);
		if (st != TRANSCRIBE_OK) {
			transcribe_stream_reset(sess);
			return st;
		}
	}
	transcribe_stream_update_init(&upd);
	st = transcribe_stream_finalize(sess, &upd);
	if (st != TRANSCRIBE_OK) {
		transcribe_stream_reset(sess);
	}
	return st;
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

var (
	initBackendsOnce sync.Once
	initBackendsErr  error
)

func initBackends() error {
	initBackendsOnce.Do(func() {
		initBackendsErr = check(C.transcribe_init_backends_default(), "initializing backends")
	})
	return initBackendsErr
}

// Vulkan is the final Parakeet recognizer backed by transcribe.cpp (Metal on
// macOS, Vulkan on Linux when available, or CPU_REPACK SIMD everywhere),
// loaded lazily from a GGUF file. It is safe for concurrent use; decodes are
// serialized, as the library allows one run in flight per model.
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
		return nil, fmt.Errorf("GGUF model missing: %s; run tacita models install", cfg.Model)
	}
	return &Vulkan{cfg: cfg}, nil
}

func check(st C.transcribe_status, what string) error {
	if st == C.TRANSCRIBE_OK {
		return nil
	}
	return fmt.Errorf("transcribe.cpp %s: %s", what, C.GoString(C.transcribe_status_string(C.int(st))))
}

// load opens the model on the configured backend and proves it with one
// decode, so a driver that loads but cannot compute fails here rather than on
// the first dictation. It also builds the shaders the first decode needs.
// Callers hold v.mu.
func (v *Vulkan) load() error {
	if v.sess != nil {
		return nil
	}
	if err := initBackends(); err != nil {
		return err
	}
	var req C.transcribe_backend_request
	switch v.cfg.Backend {
	case "", "auto":
		req = C.TRANSCRIBE_BACKEND_AUTO
	case "metal":
		if !bool(C.transcribe_backend_available(C.TRANSCRIBE_BACKEND_METAL)) {
			return errors.New("no Metal device available")
		}
		req = C.TRANSCRIBE_BACKEND_METAL
	case "vulkan":
		if !bool(C.transcribe_backend_available(C.TRANSCRIBE_BACKEND_VULKAN)) {
			return errors.New("no Vulkan device available")
		}
		req = C.TRANSCRIBE_BACKEND_VULKAN
	case "cpu":
		req = C.TRANSCRIBE_BACKEND_CPU
	default:
		return fmt.Errorf("unknown transcribe.cpp backend %q", v.cfg.Backend)
	}
	var lp C.struct_transcribe_model_load_params
	C.transcribe_model_load_params_init(&lp)
	lp.backend = req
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
	if _, err := v.run(make([]float32, sampleRate), nil); err != nil {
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
	return v.RecognizeWithVocab(samples, nil)
}

// RecognizeWithVocab decodes one window into timed tokens, optionally biasing
// Parakeet's native PhraseBoost decoder toward the given vocabulary terms.
func (v *Vulkan) RecognizeWithVocab(samples []float32, vocab []string) ([]Token, error) {
	if len(samples) == 0 {
		return nil, nil
	}
	terms := SanitizeVocab(vocab, DefaultMaxVocabTerms)
	v.mu.Lock()
	defer v.mu.Unlock()
	if err := v.load(); err != nil {
		return nil, err
	}
	return v.run(samples, terms)
}

// run decodes samples on the open session, then applies the memory policy.
// Callers hold v.mu.
func (v *Vulkan) run(samples []float32, vocab []string) ([]Token, error) {
	if len(samples) == 0 {
		return nil, nil
	}
	var rp C.struct_transcribe_run_params
	C.transcribe_run_params_init(&rp)
	rp.timestamps = C.TRANSCRIBE_TIMESTAMPS_TOKEN
	if len(vocab) > 0 {
		n := len(vocab)
		arr := C.malloc(C.size_t(n) * C.size_t(unsafe.Sizeof((*C.char)(nil))))
		if arr != nil {
			ptrs := unsafe.Slice((**C.char)(arr), n)
			count := 0
			defer func() {
				for i := range count {
					C.free(unsafe.Pointer(ptrs[i]))
				}
				C.free(arr)
			}()
			for _, term := range vocab {
				cs := C.CString(term)
				if cs == nil {
					break
				}
				ptrs[count] = cs
				count++
			}
			if count > 0 {
				C.run_set_vocab(&rp, (**C.char)(arr), C.int(count))
			}
		}
	}
	const bufferedStreamThresholdSamples = 20 * sampleRate
	usedBufferedStream := false
	var st C.transcribe_status
	if len(samples) > bufferedStreamThresholdSamples {
		// Bounded rolling window buf(70,40,30) (left=5.6s, chunk=3.2s, right=2.4s -> 11.2s)
		// keeps Parakeet inside its peak-accuracy window and caps encoder scratch on >20 s chunks.
		st = C.run_buffered_parakeet(v.sess, (*C.float)(unsafe.Pointer(&samples[0])), C.int(len(samples)), &rp, 5600, 3200, 2400)
		if st == C.TRANSCRIBE_ERR_INVALID_ARG && rp.n_vocabulary > 0 {
			C.run_set_vocab(&rp, nil, 0)
			st = C.run_buffered_parakeet(v.sess, (*C.float)(unsafe.Pointer(&samples[0])), C.int(len(samples)), &rp, 5600, 3200, 2400)
		}
		if st == C.TRANSCRIBE_OK {
			usedBufferedStream = true
		} else if st == C.TRANSCRIBE_ERR_NOT_IMPLEMENTED || st == C.TRANSCRIBE_ERR_UNSUPPORTED_VARIANT {
			st = C.transcribe_run(v.sess, (*C.float)(unsafe.Pointer(&samples[0])), C.int(len(samples)), &rp)
		}
	} else {
		st = C.transcribe_run(v.sess, (*C.float)(unsafe.Pointer(&samples[0])), C.int(len(samples)), &rp)
		if st == C.TRANSCRIBE_ERR_INVALID_ARG && rp.n_vocabulary > 0 {
			// Never let a rejected vocabulary term (e.g. a control-token literal)
			// fail the decode or trip permanent fallback away from transcribe.cpp.
			C.run_set_vocab(&rp, nil, 0)
			st = C.transcribe_run(v.sess, (*C.float)(unsafe.Pointer(&samples[0])), C.int(len(samples)), &rp)
		}
	}
	if err := check(st, "decode"); err != nil {
		return nil, err
	}
	n := int(C.transcribe_n_tokens(v.sess))
	out := make([]Token, 0, n)
	var maxT0 float64
	for i := range n {
		var tok C.struct_transcribe_token
		C.transcribe_token_init(&tok)
		if err := check(C.transcribe_get_token(v.sess, C.int(i), &tok), "token"); err != nil {
			return nil, err
		}
		// Pieces start with a space when they begin a word, as sherpa's do.
		start := float64(tok.t0_ms) / 1000
		if start > maxT0 {
			maxT0 = start
		}
		t := Token{Text: C.GoString(tok.text), Start: start}
		if p := float64(tok.p); p > 0 && p <= 1 {
			t.LogProb = float32(math.Log(p))
		}
		out = append(out, t)
	}
	if usedBufferedStream && maxT0 == 0 && len(out) > 1 {
		durSec := float64(len(samples)) / float64(sampleRate)
		for i := range out {
			out[i].Start = durSec * (float64(i) + 0.5) / float64(len(out))
		}
	}
	v.runs++
	if usedBufferedStream || (v.cfg.RotateEvery > 0 && v.runs%v.cfg.RotateEvery == 0) {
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
