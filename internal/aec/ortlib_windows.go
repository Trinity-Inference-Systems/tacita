package aec

// runtimeLibrary is the ONNX Runtime shipped beside the executable; Windows
// hands back the copy the speech engines already loaded.
func runtimeLibrary() (string, error) { return "onnxruntime.dll", nil }
