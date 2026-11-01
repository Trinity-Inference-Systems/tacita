//go:build linux && tcpp

package main

// experiments/gpubench/build.sh builds libtranscribe and links this file
// against it with CGO_CFLAGS and CGO_LDFLAGS.

/*
#cgo LDFLAGS: -ltranscribe
#include <stdlib.h>
#include <stdio.h>
#include <transcribe/parakeet.h>

// warnings drops the per-run scheduler and decoder chatter.
static void warnings(transcribe_log_level level, const char *msg, void *ud) {
	(void)ud;
	if (level == TRANSCRIBE_LOG_LEVEL_WARN || level == TRANSCRIBE_LOG_LEVEL_ERROR)
		fputs(msg, stderr);
}
static void quiet(void) { transcribe_log_set(warnings, NULL); }
*/
import "C"

import (
	"errors"
	"flag"
	"fmt"
	"sync"
	"unsafe"

	"gitlab.com/integral-inference/dictatr/internal/transcript"
)

// rotate replaces the session after every decode, inside the timed call, as
// Hex does so that no session keeps its largest input's buffers.
var rotate = flag.Bool("rotate", false, "tcpp: open a fresh session after every decode, as Hex does")

func init() {
	C.quiet()
	openers["tcpp"] = openTcpp
}

// tcpp is one transcribe.cpp model with one session; decodes are
// serialized, as the library allows one call in flight per session.
type tcpp struct {
	mu      sync.Mutex
	model   *C.struct_transcribe_model
	sess    *C.struct_transcribe_session
	threads int
}

func check(st C.transcribe_status, what string) error {
	if st == C.TRANSCRIBE_OK {
		return nil
	}
	return fmt.Errorf("%s: %s", what, C.GoString(C.transcribe_status_string(C.int(st))))
}

func openTcpp(path, backend string, threads int) (engine, error) {
	var lp C.struct_transcribe_model_load_params
	C.transcribe_model_load_params_init(&lp)
	switch backend {
	case "vulkan":
		lp.backend = C.TRANSCRIBE_BACKEND_VULKAN
	case "cpu":
		lp.backend = C.TRANSCRIBE_BACKEND_CPU
	case "auto":
		lp.backend = C.TRANSCRIBE_BACKEND_AUTO
	default:
		return nil, errors.New("unknown backend " + backend)
	}
	cpath := C.CString(path)
	defer C.free(unsafe.Pointer(cpath))
	t := &tcpp{threads: threads}
	if err := check(C.transcribe_model_load_file(cpath, &lp, &t.model), "loading "+path); err != nil {
		return nil, err
	}
	if err := t.open(); err != nil {
		C.transcribe_model_free(t.model)
		return nil, err
	}
	fmt.Printf("transcribe.cpp %s on %s\n", path, C.GoString(C.transcribe_model_backend(t.model)))
	return t, nil
}

func (t *tcpp) open() error {
	var sp C.struct_transcribe_session_params
	C.transcribe_session_params_init(&sp)
	sp.n_threads = C.int(t.threads)
	return check(C.transcribe_session_init(t.model, &sp, &t.sess), "session")
}

// rotated frees the used session and opens its successor when -rotate is
// set.
func (t *tcpp) rotated() error {
	if !*rotate {
		return nil
	}
	C.transcribe_session_free(t.sess)
	return t.open()
}

func (t *tcpp) Recognize(samples []float32) ([]transcript.Token, error) {
	if len(samples) == 0 {
		return nil, nil
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	var rp C.struct_transcribe_run_params
	C.transcribe_run_params_init(&rp)
	rp.timestamps = C.TRANSCRIBE_TIMESTAMPS_TOKEN
	if err := check(C.transcribe_run(t.sess, (*C.float)(unsafe.Pointer(&samples[0])), C.int(len(samples)), &rp), "run"); err != nil {
		return nil, err
	}
	n := int(C.transcribe_n_tokens(t.sess))
	out := make([]transcript.Token, 0, n)
	for i := range n {
		var tok C.struct_transcribe_token
		C.transcribe_token_init(&tok)
		if err := check(C.transcribe_get_token(t.sess, C.int(i), &tok), "token"); err != nil {
			return nil, err
		}
		// Pieces start with a space when they begin a word, as sherpa's do.
		out = append(out, transcript.Token{Text: C.GoString(tok.text), Start: float64(tok.t0_ms) / 1000})
	}
	return out, t.rotated()
}

func (t *tcpp) Close() {
	C.transcribe_session_free(t.sess)
	C.transcribe_model_free(t.model)
}

// Streamer opens Parakeet Unified's buffered (chunked-attention) stream
// with the given left context, chunk and right context in milliseconds.
func (t *tcpp) Streamer(left, chunk, right int) (streamer, error) {
	return &tcppStream{t: t, left: left, chunk: chunk, right: right}, nil
}

type tcppStream struct {
	t                  *tcpp
	left, chunk, right int
}

func (s *tcppStream) Begin() error {
	var rp C.struct_transcribe_run_params
	C.transcribe_run_params_init(&rp)
	rp.timestamps = C.TRANSCRIBE_TIMESTAMPS_NONE
	// The stream params point at the extension, so it lives in C memory.
	ext := (*C.struct_transcribe_parakeet_buffered_stream_ext)(C.calloc(1, C.sizeof_struct_transcribe_parakeet_buffered_stream_ext))
	defer C.free(unsafe.Pointer(ext))
	C.transcribe_parakeet_buffered_stream_ext_init(ext)
	ext.left_ms, ext.chunk_ms, ext.right_ms = C.int32_t(s.left), C.int32_t(s.chunk), C.int32_t(s.right)
	sp := (*C.struct_transcribe_stream_params)(C.calloc(1, C.sizeof_struct_transcribe_stream_params))
	defer C.free(unsafe.Pointer(sp))
	C.transcribe_stream_params_init(sp)
	sp.family = &ext.ext
	return check(C.transcribe_stream_begin(s.t.sess, &rp, sp), "stream begin")
}

func (s *tcppStream) Feed(samples []float32) error {
	return check(C.transcribe_stream_feed(s.t.sess, (*C.float)(unsafe.Pointer(&samples[0])), C.int(len(samples)), nil), "feed")
}

func (s *tcppStream) Finish() (string, error) {
	text, err := s.text()
	C.transcribe_stream_reset(s.t.sess)
	if err != nil {
		return "", err
	}
	return text, s.t.rotated()
}

func (s *tcppStream) text() (string, error) {
	if err := check(C.transcribe_stream_finalize(s.t.sess, nil), "finalize"); err != nil {
		return "", err
	}
	var txt C.struct_transcribe_stream_text
	C.transcribe_stream_text_init(&txt)
	if err := check(C.transcribe_stream_get_text(s.t.sess, &txt), "stream text"); err != nil {
		return "", err
	}
	return C.GoStringN(txt.full_text, C.int(txt.full_text_bytes)), nil
}
