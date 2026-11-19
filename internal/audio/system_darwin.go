//go:build darwin

package audio

/*
#cgo CFLAGS: -x objective-c -fobjc-arc -fmodules
#cgo LDFLAGS: -framework ScreenCaptureKit -framework CoreMedia -framework CoreGraphics -framework Foundation
#include <stdlib.h>
#include <stdint.h>
void *dictatr_system_audio_start(uintptr_t handle, char **err);
void dictatr_system_audio_stop(void *capture);
*/
import "C"

import (
	"errors"
	"runtime/cgo"
	"unsafe"
)

// openDefaultSystem records everything the Mac plays, except Dictatr's own
// cues, through ScreenCaptureKit. macOS asks for Screen & System Audio
// Recording permission on first use.
func openDefaultSystem() (*System, error) {
	s := &System{}
	h := cgo.NewHandle(s)
	var cerr *C.char
	capture := C.dictatr_system_audio_start(C.uintptr_t(h), &cerr)
	if capture == nil {
		h.Delete()
		msg := "cannot start system audio capture"
		if cerr != nil {
			msg = C.GoString(cerr)
			C.free(unsafe.Pointer(cerr))
		}
		return nil, errors.New(msg)
	}
	s.release = func() {
		// Returns once no sample callback can run, so the handle is unused.
		C.dictatr_system_audio_stop(capture)
		h.Delete()
	}
	return s, nil
}

//export dictatrSystemAudioData
func dictatrSystemAudioData(handle C.uintptr_t, samples *C.float, frames C.int) {
	if frames <= 0 {
		return
	}
	s := cgo.Handle(handle).Value().(*System)
	s.push(unsafe.Slice((*float32)(unsafe.Pointer(samples)), int(frames)))
}

//export dictatrSystemAudioStopped
func dictatrSystemAudioStopped(handle C.uintptr_t) {
	cgo.Handle(handle).Value().(*System).stop()
}
