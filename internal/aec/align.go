package aec

import (
	"math"
	"math/cmplx"
	"slices"

	"gitlab.com/integral-inference/tacita/internal/audio"
)

// The microphone hears the call a moment after the system recording holds
// it (output buffering, the room), or before it: the system recording waits
// for a jitter margin before it starts. The canceller needs its reference
// slightly ahead of the echo, so each stretch of the meeting is placed
// where the two recordings line up best.
const (
	alignWindow = 6 * audio.SampleRate     // audio per delay estimate
	maxEchoLead = audio.SampleRate / 2     // echo before the system recording
	maxEchoLag  = audio.SampleRate * 4 / 5 // echo after it
	refLead     = audio.SampleRate * 24 / 1000
	// minAlignScore is the weakest correlation peak taken for an echo:
	// GCC-PHAT peaks of unrelated audio stay near 0.02, while a laptop's
	// speaker echo measured 0.06-0.32.
	minAlignScore = 0.05
	minAlignRMS   = 1e-3 // -60 dBFS: too quiet to hold a measurable echo
)

// echoDelay is one window's estimate: around sample at, the microphone's
// echo trails the system recording by lag samples (negative when the echo
// comes first).
type echoDelay struct{ at, lag int }

// echoDelays estimates where the microphone holds the system audio's echo,
// window by window. It returns nil when no window holds any, as when the
// call plays through headphones.
func echoDelays(mic, sys []float32) []echoDelay {
	n := min(len(mic), len(sys))
	f := newFFT(nextPow2(alignWindow + maxEchoLead + maxEchoLag))
	a, b := make([]complex128, f.n), make([]complex128, f.n)
	var out []echoDelay
	for s := 0; s < n; s += alignWindow {
		e := min(s+alignWindow, n)
		if e-s < 2*audio.SampleRate || rmsOf(sys[s:e]) < minAlignRMS || rmsOf(mic[s:e]) < minAlignRMS {
			continue
		}
		if lag, score := gccPHAT(f, a, b, sys[s:e], mic[s:e]); score >= minAlignScore {
			out = append(out, echoDelay{at: (s + e) / 2, lag: lag})
		}
	}
	// A single window may lock onto a repetition in the speech; its
	// neighbours outvote it.
	if len(out) >= 3 {
		lags := make([]int, len(out))
		for i := range out {
			lo, hi := max(0, i-1), min(len(out), i+2)
			w := make([]int, 0, 3)
			for _, d := range out[lo:hi] {
				w = append(w, d.lag)
			}
			slices.Sort(w)
			lags[i] = w[len(w)/2]
		}
		for i := range out {
			out[i].lag = lags[i]
		}
	}
	return out
}

// gccPHAT returns the lag (samples sig trails ref) of the strongest
// phase-transform cross-correlation peak and its height (1 for an exact
// delayed copy). a and b are scratch of the FFT's size.
func gccPHAT(f *fft, a, b []complex128, ref, sig []float32) (lag int, score float64) {
	clear(a)
	clear(b)
	for i, v := range ref {
		a[i] = complex(float64(v), 0)
	}
	for i, v := range sig {
		b[i] = complex(float64(v), 0)
	}
	f.transform(a, false)
	f.transform(b, false)
	for k := range a {
		x := b[k] * cmplx.Conj(a[k])
		if m := cmplx.Abs(x); m > 1e-12 {
			x /= complex(m, 0)
		}
		a[k] = x
	}
	f.transform(a, true)
	score = math.Inf(-1)
	for k := -maxEchoLead; k <= maxEchoLag; k++ {
		v := real(a[(k+f.n)%f.n]) / float64(f.n)
		if v > score {
			lag, score = k, v
		}
	}
	return lag, score
}

// alignedReference returns the system audio moved so that it leads the
// microphone's echo by refLead throughout, each estimate holding up to
// halfway to its neighbours.
func alignedReference(sys []float32, delays []echoDelay, n int) []float32 {
	ref := make([]float32, n)
	for i, d := range delays {
		from, to := 0, n
		if i > 0 {
			from = (delays[i-1].at + d.at) / 2
		}
		if i+1 < len(delays) {
			to = (d.at + delays[i+1].at) / 2
		}
		shift := d.lag - refLead
		for t := from; t < to; t++ {
			if j := t - shift; j >= 0 && j < len(sys) {
				ref[t] = sys[j]
			}
		}
	}
	return ref
}

func rmsOf(x []float32) float64 {
	var e float64
	for _, v := range x {
		e += float64(v) * float64(v)
	}
	return math.Sqrt(e / float64(max(1, len(x))))
}
