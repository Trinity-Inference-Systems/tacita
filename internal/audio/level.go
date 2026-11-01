package audio

import "math"

const (
	// levelTarget is where Normalized puts a window's loud speech (-3 dBFS).
	levelTarget = 0.708
	// maxGainDB bounds the boost: more does not help quieter speech, whose
	// limit is then the room noise, and a window of noise stays quiet.
	maxGainDB = 30
	// levelBins histogram |x| in 1 dB steps from -100 dBFS to full scale.
	levelBins = 101
)

// Normalized scales a window for the recognizer: its 99.9th percentile
// magnitude goes to -3 dBFS, with at most maxGainDB of gain and none below
// 0 dB. Parakeet loses most words of speech that peaks 20 dB down. The
// percentile ignores a click, which then clips with the 0.1% of samples
// above it. The result is a copy, or samples itself when no gain applies.
func Normalized(samples []float32) []float32 {
	var hist [levelBins]int
	for _, s := range samples {
		a := math.Abs(float64(s))
		if a <= 0 {
			continue
		}
		b := int(math.Ceil(20 * math.Log10(a)))
		hist[min(levelBins-1, max(0, b+levelBins-1))]++
	}
	// The top of the bin holding the 99.9th percentile, within 1 dB.
	level, above := 0.0, 0
	for b := levelBins - 1; b >= 0; b-- {
		above += hist[b]
		if above > len(samples)/1000 {
			level = math.Pow(10, float64(b-levelBins+1)/20)
			break
		}
	}
	if level == 0 {
		return samples // digital silence
	}
	gain := min(levelTarget/level, math.Pow(10, maxGainDB/20.0))
	if gain < 1.12 { // under 1 dB, the histogram's resolution
		return samples
	}
	out := make([]float32, len(samples))
	for i, s := range samples {
		out[i] = float32(max(-1, min(1, float64(s)*gain)))
	}
	return out
}
