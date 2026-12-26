// Command tacita-core exports Tacita's shared audio normalization, pause-cut
// streaming window controller, background voice loudness+confidence filtering,
// phonetic matcher, text formatting pipeline, and guarded AI polish helpers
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

	"gitlab.com/integral-inference/tacita/internal/text"
	"gitlab.com/integral-inference/tacita/internal/transcript"
	"gitlab.com/integral-inference/tacita/internal/voice"
)

// coreStream wraps transcript.Stream with a zero-RAM loudness tracker
// (Layer A of Desktop Tacita's background-voice filter) and a callback RWMutex
// that guarantees no C/Swift/JNI callback can execute after Cancel or Finish returns.
type coreStream struct {
	stream           *transcript.Stream
	trackerMu        sync.Mutex
	tracker          *voice.Tracker
	filterBackground bool

	cbMu   sync.RWMutex
	closed bool
}

var (
	nextHandle  atomic.Uint64
	fmtMu       sync.RWMutex
	formatters  = map[uint64]*formatter{}
	streamMu    sync.RWMutex
	streams     = map[uint64]*coreStream{}
	voiceMu     sync.RWMutex
	voiceModels = map[uint64]*titanetEmbedder{}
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

//export tacita_core_formatter_warm
func tacita_core_formatter_warm(h C.uint64_t) {
	fmtMu.RLock()
	f := formatters[uint64(h)]
	fmtMu.RUnlock()
	if f != nil {
		f.warm()
	}
}

//export tacita_core_formatter_free
func tacita_core_formatter_free(h C.uint64_t) {
	fmtMu.Lock()
	delete(formatters, uint64(h))
	fmtMu.Unlock()
}

//export tacita_core_check_vocabulary
func tacita_core_check_vocabulary(vocabJSON *C.char) *C.char {
	var vj string
	if vocabJSON != nil {
		vj = C.GoString(vocabJSON)
	}
	return C.CString(checkVocabularyJSON(vj))
}

//export tacita_core_format
func tacita_core_format(h C.uint64_t, rawText *C.char, flags C.int32_t) *C.char {
	return tacita_core_format_lang(h, rawText, flags, nil)
}

//export tacita_core_format_lang
func tacita_core_format_lang(h C.uint64_t, rawText *C.char, flags C.int32_t, lang *C.char) *C.char {
	if rawText == nil {
		return C.CString("")
	}
	l := "en"
	if lang != nil {
		l = C.GoString(lang)
	}
	fmtMu.RLock()
	f := formatters[uint64(h)]
	fmtMu.RUnlock()
	if f == nil {
		f = newFormatter("", "", "")
	}
	return C.CString(f.formatLang(C.GoString(rawText), int32(flags), l))
}

//export tacita_core_smart_insert
func tacita_core_smart_insert(h C.uint64_t, beforeCursor, dictated *C.char, isRaw C.int32_t) *C.char {
	return tacita_core_smart_insert_lang(h, beforeCursor, dictated, isRaw, nil)
}

//export tacita_core_smart_insert_lang
func tacita_core_smart_insert_lang(h C.uint64_t, beforeCursor, dictated *C.char, isRaw C.int32_t, lang *C.char) *C.char {
	if dictated == nil {
		return C.CString("")
	}
	var before string
	if beforeCursor != nil {
		before = C.GoString(beforeCursor)
	}
	l := "en"
	if lang != nil {
		l = C.GoString(lang)
	}
	fmtMu.RLock()
	f := formatters[uint64(h)]
	fmtMu.RUnlock()
	return C.CString(f.smartInsertLang(before, C.GoString(dictated), isRaw != 0, l))
}

//export tacita_core_detect_language
func tacita_core_detect_language(rawText *C.char) *C.char {
	if rawText == nil {
		return C.CString("unknown")
	}
	return C.CString(text.DetectLanguage(C.GoString(rawText)))
}

//export tacita_core_set_langpack_dir
func tacita_core_set_langpack_dir(dir *C.char) {
	if dir == nil {
		setLangpackDir("")
		return
	}
	setLangpackDir(C.GoString(dir))
}

//export tacita_core_evict_langpack
func tacita_core_evict_langpack(lang *C.char) {
	if lang == nil {
		evictLangpack("*")
		return
	}
	evictLangpack(C.GoString(lang))
}

//export tacita_core_polish_prompt
func tacita_core_polish_prompt(h C.uint64_t, primary *C.char) *C.char {
	var p string
	if primary != nil {
		p = C.GoString(primary)
	}
	fmtMu.RLock()
	f := formatters[uint64(h)]
	fmtMu.RUnlock()
	if f == nil {
		f = newFormatter("", "", "")
	}
	return C.CString(f.polishPromptJSON(p))
}

//export tacita_core_polish_guard
func tacita_core_polish_guard(h C.uint64_t, cleaned, rawPolished *C.char) *C.char {
	var c, r string
	if cleaned != nil {
		c = C.GoString(cleaned)
	}
	if rawPolished != nil {
		r = C.GoString(rawPolished)
	}
	fmtMu.RLock()
	f := formatters[uint64(h)]
	fmtMu.RUnlock()
	return C.CString(f.polishGuard(c, r))
}

const maxDecodeTokens = 4096

//export tacita_core_voice_model_load
func tacita_core_voice_model_load(onnxPath *C.char) C.uint64_t {
	if onnxPath == nil {
		return 0
	}
	emb, err := loadTitanetFile(C.GoString(onnxPath))
	if err != nil {
		return 0
	}
	h := nextHandle.Add(1)
	voiceMu.Lock()
	voiceModels[h] = emb
	voiceMu.Unlock()
	return C.uint64_t(h)
}

//export tacita_core_voice_model_free
func tacita_core_voice_model_free(h C.uint64_t) {
	voiceMu.Lock()
	emb := voiceModels[uint64(h)]
	delete(voiceModels, uint64(h))
	voiceMu.Unlock()
	if emb != nil {
		emb.Close()
	}
}

//export tacita_core_voice_enroll
func tacita_core_voice_enroll(modelH C.uint64_t, samples *C.float, n C.int32_t, modelName, deviceName *C.char) *C.char {
	voiceMu.RLock()
	emb := voiceModels[uint64(modelH)]
	voiceMu.RUnlock()
	var pcm []float32
	if samples != nil && n > 0 {
		src := unsafe.Slice((*float32)(unsafe.Pointer(samples)), int(n))
		pcm = make([]float32, len(src))
		copy(pcm, src)
	}
	var mn, dn string
	if modelName != nil {
		mn = C.GoString(modelName)
	}
	if deviceName != nil {
		dn = C.GoString(deviceName)
	}
	return C.CString(enrollVoiceJSON(emb, pcm, mn, dn))
}

//export tacita_core_voice_similarity
func tacita_core_voice_similarity(modelH C.uint64_t, profileJSON *C.char, samples *C.float, n C.int32_t) C.float {
	if profileJSON == nil || samples == nil || n < 400 {
		return -2.0
	}
	voiceMu.RLock()
	emb := voiceModels[uint64(modelH)]
	voiceMu.RUnlock()
	if emb == nil {
		return -2.0
	}
	prof := parseVoiceProfileJSON(C.GoString(profileJSON))
	if prof == nil {
		return -2.0
	}
	src := unsafe.Slice((*float32)(unsafe.Pointer(samples)), int(n))
	vec, err := emb.Embed(src)
	if err != nil {
		return -2.0
	}
	return C.float(prof.Similarity(vec))
}

//export tacita_core_stream_new
func tacita_core_stream_new(decodeFn C.tacita_decode_fn, updateFn C.tacita_update_fn, userdata unsafe.Pointer) C.uint64_t {
	return tacita_core_stream_new_v3(decodeFn, updateFn, userdata, 1, 0, nil)
}

//export tacita_core_stream_new_v2
func tacita_core_stream_new_v2(decodeFn C.tacita_decode_fn, updateFn C.tacita_update_fn, userdata unsafe.Pointer, filterBackground C.int32_t) C.uint64_t {
	return tacita_core_stream_new_v3(decodeFn, updateFn, userdata, filterBackground, 0, nil)
}

//export tacita_core_stream_new_v3
func tacita_core_stream_new_v3(
	decodeFn C.tacita_decode_fn,
	updateFn C.tacita_update_fn,
	userdata unsafe.Pointer,
	filterBackground C.int32_t,
	voiceModelH C.uint64_t,
	profileJSON *C.char,
) C.uint64_t {
	if decodeFn == nil {
		return 0
	}
	var emb voice.Embedder
	var prof *voice.Profile
	if voiceModelH != 0 && profileJSON != nil {
		voiceMu.RLock()
		m := voiceModels[uint64(voiceModelH)]
		voiceMu.RUnlock()
		p := parseVoiceProfileJSON(C.GoString(profileJSON))
		if m != nil && p != nil {
			emb = m
			prof = p
		}
	}
	cs := &coreStream{
		tracker:          voice.NewTracker(emb, prof),
		filterBackground: filterBackground != 0,
	}
	dec := func(samples []float32) ([]transcript.Token, error) {
		if len(samples) == 0 {
			return nil, nil
		}
		cs.cbMu.RLock()
		defer cs.cbMu.RUnlock()
		if cs.closed {
			return nil, transcript.ErrCancelled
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
			cs.cbMu.RLock()
			defer cs.cbMu.RUnlock()
			if cs.closed {
				return
			}
			cStr := C.CString(transcript.Text(toks))
			C.tacita_call_update(updateFn, cStr, userdata)
			C.free(unsafe.Pointer(cStr))
		}
	}
	cs.stream = transcript.New(dec, opts)
	h := nextHandle.Add(1)
	streamMu.Lock()
	streams[h] = cs
	streamMu.Unlock()
	return C.uint64_t(h)
}

//export tacita_core_stream_append
func tacita_core_stream_append(h C.uint64_t, samples *C.float, n C.int32_t, isSpeech C.int32_t) {
	if samples == nil || n <= 0 {
		return
	}
	streamMu.RLock()
	cs := streams[uint64(h)]
	streamMu.RUnlock()
	if cs == nil {
		return
	}
	src := unsafe.Slice((*float32)(unsafe.Pointer(samples)), int(n))
	cp := make([]float32, len(src))
	copy(cp, src)
	speech := isSpeech != 0
	if cs.tracker != nil {
		cs.trackerMu.Lock()
		cs.tracker.Add(cp, speech)
		cs.trackerMu.Unlock()
	}
	cs.stream.Append(cp, speech)
}

//export tacita_core_stream_pause
func tacita_core_stream_pause(h C.uint64_t, isLong C.int32_t) {
	streamMu.RLock()
	cs := streams[uint64(h)]
	streamMu.RUnlock()
	if cs != nil {
		cs.stream.Pause(isLong != 0)
	}
}

//export tacita_core_stream_finish
func tacita_core_stream_finish(h C.uint64_t) *C.char {
	streamMu.Lock()
	cs := streams[uint64(h)]
	delete(streams, uint64(h))
	streamMu.Unlock()
	if cs == nil {
		return nil
	}
	toks, err := cs.stream.Finish()
	// Barrier: wait for any final OnUpdate/decode callback to exit before returning.
	cs.cbMu.Lock()
	cs.closed = true
	cs.cbMu.Unlock()
	if err != nil {
		return nil
	}
	if cs.filterBackground && cs.tracker != nil && len(toks) > 0 {
		cs.trackerMu.Lock()
		cs.tracker.Flush()
		sess := cs.tracker.Wait()
		cs.trackerMu.Unlock()
		toks, _ = voice.Filter(toks, sess, voice.DefaultOptions)
	}
	return C.CString(transcript.Text(toks))
}

//export tacita_core_stream_cancel
func tacita_core_stream_cancel(h C.uint64_t) {
	streamMu.Lock()
	cs := streams[uint64(h)]
	delete(streams, uint64(h))
	streamMu.Unlock()
	if cs == nil {
		return
	}
	cs.stream.Cancel()
	if cs.tracker != nil {
		cs.trackerMu.Lock()
		cs.tracker.Close()
		cs.trackerMu.Unlock()
	}
	// Barrier: wait for any in-flight C callback to finish before the caller frees userdata.
	cs.cbMu.Lock()
	cs.closed = true
	cs.cbMu.Unlock()
}
