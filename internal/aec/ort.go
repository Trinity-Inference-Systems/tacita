package aec

import (
	"sync"

	ort "github.com/yalue/onnxruntime_go"
)

var (
	ortOnce sync.Once
	ortErr  error
)

// initORT attaches the ONNX Runtime the speech engines already loaded, so
// the canceller runs on the same library the app ships.
func initORT() error {
	ortOnce.Do(func() {
		if ort.IsInitialized() {
			return
		}
		path, err := runtimeLibrary()
		if err != nil {
			ortErr = err
			return
		}
		ort.SetSharedLibraryPath(path)
		ortErr = ort.InitializeEnvironment()
	})
	return ortErr
}
