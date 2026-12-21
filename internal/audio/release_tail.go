package audio

import "math"

// DefaultMaxReleaseTail is the longest adaptive tail captured after a
// push-to-talk release when speech energy is still present at the boundary.
const DefaultMaxReleaseTail = 0.35

// AdaptiveTail decides when to end the post-release capture tail.
//
// When adaptive is false it ends strictly once minSec samples have been
// captured (legacy fixed release_tail behavior). When adaptive is true it
// ends as soon as minSec has elapsed AND the trailing 40 ms edge is quiet,
// or extends dynamically up to maxSec while speech energy continues so
// trailing syllables are never clipped.
type AdaptiveTail struct {
	minSamples int
	maxSamples int
	adaptive   bool
	noiseFloor float64
	captured   int
}

// NewAdaptiveTail creates a tail controller for one dictation release.
func NewAdaptiveTail(minSec, maxSec float64, adaptive bool, noiseFloor float64) *AdaptiveTail {
	minN := max(0, int(math.Round(minSec*SampleRate)))
	maxN := max(minN, int(math.Round(maxSec*SampleRate)))
	if !adaptive {
		maxN = minN
	}
	return &AdaptiveTail{
		minSamples: minN,
		maxSamples: maxN,
		adaptive:   adaptive,
		noiseFloor: math.Max(0, noiseFloor),
	}
}

// trailingEdgeSamples is the 40 ms window checked at the end of a captured block.
const trailingEdgeSamples = SampleRate / 25

// speechEnergyFloor is the minimum RMS considered active trailing speech in a quiet room.
const speechEnergyFloor = 0.014

// Consume records one captured block and reports whether the release tail is done.
// Trailing speech is detected from the instantaneous RMS of the block's final
// 40 ms (rather than sticky VAD hangover, which stays high for min_silence_duration).
func (t *AdaptiveTail) Consume(samples []float32) bool {
	if t == nil {
		return true
	}
	t.captured += len(samples)
	if t.captured < t.minSamples {
		return false
	}
	if !t.adaptive || t.captured >= t.maxSamples {
		return true
	}
	return !t.hasTrailingSpeech(samples)
}

// Captured returns how many samples the tail has accepted so far.
func (t *AdaptiveTail) Captured() int {
	if t == nil {
		return 0
	}
	return t.captured
}

func (t *AdaptiveTail) hasTrailingSpeech(samples []float32) bool {
	if len(samples) == 0 {
		return false
	}
	edge := samples
	if len(edge) > trailingEdgeSamples {
		edge = edge[len(edge)-trailingEdgeSamples:]
	}
	threshold := math.Max(speechEnergyFloor, 2.8*t.noiseFloor)
	return RMS(edge) > threshold
}
