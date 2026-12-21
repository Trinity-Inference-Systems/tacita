package audio

import "testing"

func blockWithAmp(n int, amp float32) []float32 {
	out := make([]float32, n)
	for i := range out {
		if i%2 == 0 {
			out[i] = amp
		} else {
			out[i] = -amp
		}
	}
	return out
}

func TestAdaptiveTailFixedMode(t *testing.T) {
	// Non-adaptive stops strictly at minSec regardless of loud trailing speech.
	tail := NewAdaptiveTail(0.1, 0.35, false, 0.002)
	loud := blockWithAmp(SampleRate/10, 0.2)
	if !tail.Consume(loud) {
		t.Fatal("fixed 0.1s tail should stop after one 100ms block even during speech")
	}
}

func TestAdaptiveTailStopsFastWhenQuiet(t *testing.T) {
	tail := NewAdaptiveTail(0.04, 0.35, true, 0.003)
	quiet := blockWithAmp(SampleRate/10, 0.003)
	if !tail.Consume(quiet) {
		t.Fatal("adaptive tail should stop immediately when trailing edge is quiet")
	}
	if tail.Captured() != SampleRate/10 {
		t.Fatalf("captured = %d, want %d", tail.Captured(), SampleRate/10)
	}
}

func TestAdaptiveTailExtendsWhileSpeakingAndCapsAtMax(t *testing.T) {
	tail := NewAdaptiveTail(0.1, 0.35, true, 0.002)
	loud := blockWithAmp(SampleRate/10, 0.08)
	quiet := blockWithAmp(SampleRate/10, 0.002)

	// Block 1 (100ms): active speech -> extend
	if tail.Consume(loud) {
		t.Fatal("expected extension while trailing RMS exceeds speech threshold")
	}
	// Block 2 (200ms): still loud -> extend
	if tail.Consume(loud) {
		t.Fatal("expected extension while trailing speech continues")
	}
	// Block 3 (300ms): now quiet -> stop before hitting 350ms hard cap
	if !tail.Consume(quiet) {
		t.Fatal("expected stop once trailing edge went quiet")
	}

	// Hard cap check: continuous speech must terminate at or above maxSec (350ms -> 4th 100ms block).
	capped := NewAdaptiveTail(0.1, 0.35, true, 0.002)
	for i := range 3 {
		if capped.Consume(loud) {
			t.Fatalf("should still extend on block %d", i+1)
		}
	}
	if !capped.Consume(loud) {
		t.Fatal("expected hard stop at max release tail")
	}
}
