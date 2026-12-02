//go:build !windows

package aec

/*
#cgo linux LDFLAGS: -ldl
#define _GNU_SOURCE
#include <dlfcn.h>

// ort_library names the file the process loaded ONNX Runtime from, or
// returns NULL when it is not loaded.
static const char *ort_library(void) {
	void *sym = dlsym(RTLD_DEFAULT, "OrtGetApiBase");
	Dl_info info;
	if (sym == NULL || dladdr(sym, &info) == 0) {
		return NULL;
	}
	return info.dli_fname;
}
*/
import "C"

import "errors"

// runtimeLibrary is the path of the ONNX Runtime linked in with the speech
// engines.
func runtimeLibrary() (string, error) {
	p := C.ort_library()
	if p == nil {
		return "", errors.New("ONNX Runtime is not loaded")
	}
	return C.GoString(p), nil
}
