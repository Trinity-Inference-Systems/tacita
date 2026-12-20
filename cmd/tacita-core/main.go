// Command tacita-core exports Tacita's shared audio normalization, pause-cut
// streaming window controller, phonetic matcher, and text formatting pipeline
// as a C ABI (libtacita_core.so on Android, libtacita_core.a on iOS).
package main

/*
#include <stdint.h>
#include <stdlib.h>

typedef struct tacita_token_c {
    char   *text;
    double  start_sec;
    float   log_prob;
} tacita_token_c;

typedef int32_t (*tacita_decode_fn)(
    const float *samples,
    int32_t n_samples,
    void *userdata,
    tacita_token_c *out_tokens,
    int32_t max_tokens);

typedef void (*tacita_update_fn)(const char *preview_text, void *userdata);

static inline int32_t tacita_call_decode(
    tacita_decode_fn fn,
    const float *samples,
    int32_t n_samples,
    void *userdata,
    tacita_token_c *out_tokens,
    int32_t max_tokens) {
    return fn(samples, n_samples, userdata, out_tokens, max_tokens);
}

static inline void tacita_call_update(
    tacita_update_fn fn,
    const char *text,
    void *userdata) {
    if (fn) fn(text, userdata);
}
*/
import "C"

import (
	"errors"
	"sync"
	"sync/atomic"
	"unsafe"

	"gitlab.com/integral-inference/tacita/internal/transcript"
)

var (
	nextHandle atomic.Uint64
	fmtMu      sync.RWMutex
	formatters = map[uint64]*formatter{}
	streamMu   sync.RWMutex
	streams    = map[uint64]*transcript.Stream{}
)

func main() {}

//export tacita_core_free
func tacita_core_free(p *C.char) {
	if p != nil {
		C.free(unsafe.Pointer(p))
	}
}

//export tacita_core_normalize_audio
func tacita_core_normalize_audio(samples *C.float, n C.int32_t) {
	if samples == nil || n <= 0 {
		return
	}
	goSlice := unsafe.Slice((*float32)(unsafe.Pointer(samples)), int(n))
	normalizeAudioInPlace(goSlice)
}

//export tacita_core_audio_level
func tacita_core_audio_level(samples *C.float, n C.int32_t, floorInOut *C.float) C.float {
	if samples == nil || n <= 0 {
		return 0
	}
	var floor float32
	if floorInOut != nil {
		floor = float32(*floorInOut)
	}
	goSlice := unsafe.Slice((*float32)(unsafe.Pointer(samples)), int(n))
	lvl := speechGatedLevel(goSlice, &floor)
	if floorInOut != nil {
		*floorInOut = C.float(floor)
	}
	return C.float(lvl)
}

//export tacita_core_formatter_new
func tacita_core_formatter_new(vocabJSON, wordsJSON, snippetsJSON *C.char) C.uint64_t {
	var vj, wj, sj string
	if vocabJSON != nil {
		vj = C.GoString(vocabJSON)
	}
	if wordsJSON != nil {
		wj = C.GoString(wordsJSON)
	}
	if snippetsJSON != nil {
		sj = C.GoString(snippetsJSON)
	}
	h := nextHandle.Add(1)
	f := newFormatter(vj, wj, sj)
	fmtMu.Lock()
	formatters[h] = f
	fmtMu.Unlock()
	return C.uint64_t(h)
}

//export tacita_core_formatter_free
func tacita_core_formatter_free(h C.uint64_t) {
	fmtMu.Lock()
	delete(formatters, uint64(h))
	fmtMu.Unlock()
}

//export tacita_core_format
func tacita_core_format(h C.uint64_t, rawText *C.char, flags C.int32_t) *C.char {
	if rawText == nil {
		return C.CString("")
	}
	fmtMu.RLock()
	f := formatters[uint64(h)]
	fmtMu.RUnlock()
	if f == nil {
		f = newFormatter("", "", "")
	}
	return C.CString(f.format(C.GoString(rawText), int32(flags)))
}

//export tacita_core_smart_insert
func tacita_core_smart_insert(h C.uint64_t, beforeCursor, dictated *C.char, isRaw C.int32_t) *C.char {
	if dictated == nil {
		return C.CString("")
	}
	var before string
	if beforeCursor != nil {
		before = C.GoString(beforeCursor)
	}
	fmtMu.RLock()
	f := formatters[uint64(h)]
	fmtMu.RUnlock()
	return C.CString(f.smartInsert(before, C.GoString(dictated), isRaw != 0))
}

const maxDecodeTokens = 4096

//export tacita_core_stream_new
func tacita_core_stream_new(decodeFn C.tacita_decode_fn, updateFn C.tacita_update_fn, userdata unsafe.Pointer) C.uint64_t {
	if decodeFn == nil {
		return 0
	}
	dec := func(samples []float32) ([]transcript.Token, error) {
		if len(samples) == 0 {
			return nil, nil
		}
		buf := make([]float32, len(samples))
		copy(buf, samples)
		normalizeAudioInPlace(buf)
		outBuf := (*C.tacita_token_c)(C.calloc(C.size_t(maxDecodeTokens), C.size_t(unsafe.Sizeof(C.tacita_token_c{}))))
		if outBuf == nil {
			return nil, errors.New("out of memory")
		}
		defer C.free(unsafe.Pointer(outBuf))

		cSamples := (*C.float)(C.malloc(C.size_t(len(buf)) * C.size_t(unsafe.Sizeof(C.float(0)))))
		if cSamples == nil {
			return nil, errors.New("out of memory")
		}
		defer C.free(unsafe.Pointer(cSamples))
		copy(unsafe.Slice((*float32)(unsafe.Pointer(cSamples)), len(buf)), buf)

		n := int(C.tacita_call_decode(decodeFn, cSamples, C.int32_t(len(buf)), userdata, outBuf, C.int32_t(maxDecodeTokens)))
		if n < 0 {
			return nil, errors.New("native decode failed")
		}
		if n > maxDecodeTokens {
			n = maxDecodeTokens
		}
		cToks := unsafe.Slice(outBuf, n)
		toks := make([]transcript.Token, 0, n)
		for i := range n {
			var txt string
			if cToks[i].text != nil {
				txt = C.GoString(cToks[i].text)
				C.free(unsafe.Pointer(cToks[i].text))
			}
			toks = append(toks, transcript.Token{
				Text:    txt,
				Start:   float64(cToks[i].start_sec),
				LogProb: float32(cToks[i].log_prob),
			})
		}
		return toks, nil
	}
	opts := transcript.Options{}
	if updateFn != nil {
		opts.OnUpdate = func(toks []transcript.Token) {
			cs := C.CString(transcript.Text(toks))
			C.tacita_call_update(updateFn, cs, userdata)
			C.free(unsafe.Pointer(cs))
		}
	}
	s := transcript.New(dec, opts)
	h := nextHandle.Add(1)
	streamMu.Lock()
	streams[h] = s
	streamMu.Unlock()
	return C.uint64_t(h)
}

//export tacita_core_stream_append
func tacita_core_stream_append(h C.uint64_t, samples *C.float, n C.int32_t, isSpeech C.int32_t) {
	if samples == nil || n <= 0 {
		return
	}
	streamMu.RLock()
	s := streams[uint64(h)]
	streamMu.RUnlock()
	if s == nil {
		return
	}
	src := unsafe.Slice((*float32)(unsafe.Pointer(samples)), int(n))
	cp := make([]float32, len(src))
	copy(cp, src)
	s.Append(cp, isSpeech != 0)
}

//export tacita_core_stream_pause
func tacita_core_stream_pause(h C.uint64_t, isLong C.int32_t) {
	streamMu.RLock()
	s := streams[uint64(h)]
	streamMu.RUnlock()
	if s != nil {
		s.Pause(isLong != 0)
	}
}

//export tacita_core_stream_finish
func tacita_core_stream_finish(h C.uint64_t) *C.char {
	streamMu.Lock()
	s := streams[uint64(h)]
	delete(streams, uint64(h))
	streamMu.Unlock()
	if s == nil {
		return nil
	}
	toks, err := s.Finish()
	if err != nil {
		return nil
	}
	return C.CString(transcript.Text(toks))
}

//export tacita_core_stream_cancel
func tacita_core_stream_cancel(h C.uint64_t) {
	streamMu.Lock()
	s := streams[uint64(h)]
	delete(streams, uint64(h))
	streamMu.Unlock()
	if s != nil {
		s.Cancel()
	}
}
