package aec

import (
	"errors"
	"math/cmplx"
	"path/filepath"

	ort "github.com/yalue/onnxruntime_go"
)

// DTLN-aec (Westhausen & Meyer, 2020) works on 32 ms blocks every 8 ms: the
// first network masks the microphone's spectrum given the reference's, the
// second refines the masked block in a learned time-domain basis.
const (
	blockLen   = 512
	blockShift = 128
	bins       = blockLen/2 + 1
	units      = 128 // LSTM width of the installed model
)

// Files are the model's two stages, in the model directory.
var Files = []string{"model_128_1.onnx", "model_128_2.onnx"}

// dtln is one loaded model with its tensors; it is not safe for concurrent
// use.
type dtln struct {
	stage1, stage2             *ort.AdvancedSession
	micMag, refMag, mask       *ort.Tensor[float32]
	state1, state1Out          *ort.Tensor[float32]
	estimate, refBlock, block  *ort.Tensor[float32]
	state2, state2Out          *ort.Tensor[float32]
	f                          *fft
	micSpec, refSpec           []complex128
	micBuf, refBuf, overlapAdd []float32
}

func newDTLN(dir string) (m *dtln, err error) {
	if err := initORT(); err != nil {
		return nil, err
	}
	m = &dtln{f: newFFT(blockLen), micSpec: make([]complex128, blockLen), refSpec: make([]complex128, blockLen),
		micBuf: make([]float32, blockLen), refBuf: make([]float32, blockLen), overlapAdd: make([]float32, blockLen)}
	defer func() {
		if err != nil {
			m.close()
		}
	}()
	tensor := func(dims ...int64) *ort.Tensor[float32] {
		t, e := ort.NewEmptyTensor[float32](ort.NewShape(dims...))
		err = errors.Join(err, e)
		return t
	}
	m.micMag, m.refMag, m.mask = tensor(1, 1, bins), tensor(1, 1, bins), tensor(1, 1, bins)
	m.state1, m.state1Out = tensor(1, 2, units, 2), tensor(1, 2, units, 2)
	m.estimate, m.refBlock, m.block = tensor(1, 1, blockLen), tensor(1, 1, blockLen), tensor(1, 1, blockLen)
	m.state2, m.state2Out = tensor(1, 2, units, 2), tensor(1, 2, units, 2)
	if err != nil {
		return nil, err
	}
	opts, err := ort.NewSessionOptions()
	if err != nil {
		return nil, err
	}
	defer opts.Destroy()
	// Blocks are tiny and sequential; parallelism comes from running
	// several stretches at once.
	if err = errors.Join(opts.SetIntraOpNumThreads(1), opts.SetInterOpNumThreads(1)); err != nil {
		return nil, err
	}
	if m.stage1, err = ort.NewAdvancedSession(filepath.Join(dir, Files[0]),
		[]string{"input_3", "input_5", "input_4"}, []string{"Identity", "Identity_1"},
		[]ort.Value{m.micMag, m.state1, m.refMag}, []ort.Value{m.mask, m.state1Out}, opts); err != nil {
		return nil, err
	}
	m.stage2, err = ort.NewAdvancedSession(filepath.Join(dir, Files[1]),
		[]string{"input_6", "input_8", "input_7"}, []string{"Identity", "Identity_1"},
		[]ort.Value{m.estimate, m.state2, m.refBlock}, []ort.Value{m.block, m.state2Out}, opts)
	return m, err
}

func (m *dtln) close() {
	for _, s := range []*ort.AdvancedSession{m.stage1, m.stage2} {
		if s != nil {
			s.Destroy()
		}
	}
	for _, t := range []*ort.Tensor[float32]{m.micMag, m.refMag, m.mask, m.state1, m.state1Out,
		m.estimate, m.refBlock, m.block, m.state2, m.state2Out} {
		if t != nil {
			t.Destroy()
		}
	}
}

// run cancels ref's echo in mic (the same length) from a fresh state.
func (m *dtln) run(mic, ref []float32) ([]float32, error) {
	clear(m.state1.GetData())
	clear(m.state2.GetData())
	clear(m.micBuf)
	clear(m.refBuf)
	clear(m.overlapAdd)
	// The output lags its input by blockLen-blockShift; padding both ends
	// with that much silence lets every input sample through.
	const lag = blockLen - blockShift
	n := len(mic)
	out := make([]float32, n+lag)
	for i := 0; i < n+lag; i += blockShift {
		shiftIn(m.micBuf, mic, i-lag)
		shiftIn(m.refBuf, ref, i-lag)
		magnitudes(m.f, m.micSpec, m.micBuf, m.micMag.GetData())
		magnitudes(m.f, m.refSpec, m.refBuf, m.refMag.GetData())
		if err := m.stage1.Run(); err != nil {
			return nil, err
		}
		copy(m.state1.GetData(), m.state1Out.GetData())
		mask := m.mask.GetData()
		m.micSpec[0] *= complex(float64(mask[0]), 0)
		for k := 1; k < bins; k++ {
			g := complex(float64(mask[k]), 0)
			m.micSpec[k] *= g
			if k < blockLen-k {
				m.micSpec[blockLen-k] *= g
			}
		}
		m.f.transform(m.micSpec, true)
		est := m.estimate.GetData()
		for j := range est {
			est[j] = float32(real(m.micSpec[j]) / blockLen)
		}
		copy(m.refBlock.GetData(), m.refBuf)
		if err := m.stage2.Run(); err != nil {
			return nil, err
		}
		copy(m.state2.GetData(), m.state2Out.GetData())
		shiftIn(m.overlapAdd, nil, 0)
		for j, v := range m.block.GetData() {
			m.overlapAdd[j] += v
		}
		copy(out[i:], m.overlapAdd[:blockShift])
	}
	return out[lag : lag+n], nil
}

// shiftIn moves buf left by blockShift and appends x[from:from+blockShift],
// silence outside x.
func shiftIn(buf, x []float32, from int) {
	copy(buf, buf[blockShift:])
	tail := buf[len(buf)-blockShift:]
	for j := range tail {
		tail[j] = 0
		if p := from + j; p >= 0 && p < len(x) {
			tail[j] = x[p]
		}
	}
}

// magnitudes writes the spectrum of block into spec and its magnitudes up
// to Nyquist into mag.
func magnitudes(f *fft, spec []complex128, block, mag []float32) {
	for i, v := range block {
		spec[i] = complex(float64(v), 0)
	}
	f.transform(spec, false)
	for k := range mag {
		mag[k] = float32(cmplx.Abs(spec[k]))
	}
}
