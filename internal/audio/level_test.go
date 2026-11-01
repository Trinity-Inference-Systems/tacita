package audio

import (
	"math"
	"testing"
)

// tone is a 300 Hz sine of the given peak, five seconds long like a short
// decode window.
func tone(peak float64) []float32 {
	s := make([]float32, 5*SampleRate)
	for i := range s {
		s[i] = float32(peak * math.Sin(2*math.Pi*300*float64(i)/SampleRate))
	}
	return s
}

func peakOf(s []float32) float64 {
	p := 0.0
	for _, x := range s {
		p = max(p, math.Abs(float64(x)))
	}
	return p
}

func dB(x float64) float64 { return 20 * math.Log10(x) }

func TestNormalizedRaisesQuietSpeechToTheTarget(t *testing.T) {
	in := tone(0.03) // -30 dBFS
	out := Normalized(in)
	if got := dB(peakOf(out)); got < -4.1 || got > -2.9 {
		t.Fatalf("peak %.1f dBFS, want -3 within the 1 dB histogram step", got)
	}
	if math.Abs(peakOf(in)-0.03) > 1e-6 {
		t.Fatal("input modified")
	}
}

func TestNormalizedCapsTheGain(t *testing.T) {
	in := tone(0.0001) // -80 dBFS, as quiet as room noise
	out := Normalized(in)
	if got := dB(peakOf(out) / peakOf(in)); math.Abs(got-maxGainDB) > 0.01 {
		t.Fatalf("gain %.2f dB, want the %d dB cap", got, maxGainDB)
	}
}

func TestNormalizedNeverAttenuates(t *testing.T) {
	for _, peak := range []float64{0.7, 0.95} {
		in := tone(peak)
		if out := Normalized(in); &out[0] != &in[0] {
			t.Errorf("peak %.2f: got a rescaled copy, want the window unchanged", peak)
		}
	}
}

func TestNormalizedLeavesSilenceAlone(t *testing.T) {
	for _, in := range [][]float32{nil, make([]float32, SampleRate)} {
		out := Normalized(in)
		if len(out) != len(in) {
			t.Fatalf("length %d, want %d", len(out), len(in))
		}
		for _, x := range out {
			if x != 0 {
				t.Fatalf("silence became %v", x)
			}
		}
	}
}

func TestNormalizedIgnoresAClick(t *testing.T) {
	in := tone(0.03)
	for i := 1000; i < 1032; i++ { // a full-scale 2 ms tap
		in[i] = 1
	}
	out := Normalized(in)
	if got := dB(peakOf(out[2000:]) / peakOf(in[2000:])); got < 20 {
		t.Fatalf("gain %.1f dB: the click pinned the level", got)
	}
	if peakOf(out) > 1 {
		t.Fatalf("peak %.2f past full scale", peakOf(out))
	}
}
