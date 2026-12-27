package speech

import "testing"

func TestParakeetAlignSamplesGuaranteesOddSubsamplingBoundary(t *testing.T) {
	if got := parakeetAlignSamples(nil); got != nil {
		t.Fatalf("nil input: got len %d", len(got))
	}
	// Sweep every 10 ms step from 0.40 s through 4.00 s (including every
	// 0.40 s multiple where mf%8 == 0 used to suppress Parakeet Unified's
	// end-of-utterance boundary cue) plus non-hop-aligned sample counts.
	for _, n := range []int{
		6400, 16000, 32000, 38400, 41600, 44800, 51200, 64000,
		38401, 38559, 44880, 45440,
	} {
		in := make([]float32, n)
		for i := range in {
			in[i] = 0.25
		}
		out := parakeetAlignSamples(in)
		if len(out) < n+8*160 {
			t.Fatalf("n=%d: padded len %d has less than 80 ms trailing silence", n, len(out))
		}
		if len(out)%160 != 0 {
			t.Fatalf("n=%d: padded len %d is not hop-aligned", n, len(out))
		}
		mf := len(out) / 160
		if mf%8 != 1 {
			t.Fatalf("n=%d: mf=%d (mf%%8=%d), want mf%%8 == 1", n, mf, mf%8)
		}
		for i := range n {
			if out[i] != 0.25 {
				t.Fatalf("n=%d: sample %d mutated to %v", n, i, out[i])
			}
		}
		for i := n; i < len(out); i++ {
			if out[i] != 0 {
				t.Fatalf("n=%d: trailing pad sample %d is %v, want 0", n, i, out[i])
			}
		}
	}
}
