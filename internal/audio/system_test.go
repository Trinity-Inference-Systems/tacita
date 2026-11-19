package audio

import "testing"

func ramp(from, n int) []float32 {
	out := make([]float32, n)
	for i := range out {
		out[i] = float32(from + i + 1)
	}
	return out
}

func TestSystemPullStaysInStepWithTheMicrophone(t *testing.T) {
	var buf []float32
	primed := false
	dst := make([]float32, 1600)

	// Nothing playing: silence, never a block.
	pullFrom(&buf, &primed, dst)
	if dst[0] != 0 || dst[1599] != 0 {
		t.Fatal("silence expected while nothing arrived")
	}
	// Sound starts once a jitter margin has arrived, oldest first.
	buf = append(buf, ramp(0, 1600)...)
	pullFrom(&buf, &primed, dst)
	if dst[0] != 0 {
		t.Fatal("output before the jitter margin")
	}
	buf = append(buf, ramp(1600, systemJitter)...)
	pullFrom(&buf, &primed, dst)
	if dst[0] != 1 || dst[1599] != 1600 || len(buf) != systemJitter {
		t.Fatalf("first sound %v…%v, %d left", dst[0], dst[1599], len(buf))
	}
	// An underrun hands out what is there, then silence, and waits for a
	// fresh margin.
	buf = append(buf, ramp(1600+systemJitter, 800)...)
	pullFrom(&buf, &primed, dst)
	pullFrom(&buf, &primed, dst)
	if dst[0] != float32(1600+systemJitter+1) || dst[799] != float32(1600+systemJitter+800) || dst[800] != 0 || primed {
		t.Fatalf("underrun %v %v %v primed=%v", dst[0], dst[799], dst[800], primed)
	}
	// A backlog beyond systemMaxLag drops its oldest audio.
	buf = ramp(0, 3*SampleRate)
	primed = true
	pullFrom(&buf, &primed, dst)
	if want := float32(3*SampleRate - 1600 - systemMaxLag + 1); dst[0] != want || len(buf) != systemMaxLag {
		t.Fatalf("after backlog got %v (want %v), %d left", dst[0], want, len(buf))
	}
}
