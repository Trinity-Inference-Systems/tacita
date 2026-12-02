package aec

import (
	"math"
	"slices"
	"testing"
)

// talk is 20 s of speech-like sound: band-limited noise in syllables of
// 120-300 ms with short gaps and a longer pause now and then.
func talk(seed uint32) []float32 {
	out := make([]float32, 20*16000)
	state := seed
	rnd := func() float32 {
		state ^= state << 13
		state ^= state >> 17
		state ^= state << 5
		return float32(state)/math.MaxUint32*2 - 1
	}
	var lp, hp float32
	for at := 0; at < len(out); {
		syllable := 1920 + int((rnd()+1)*1440)
		for i := 0; i < syllable && at+i < len(out); i++ {
			x := rnd()
			lp += 0.3 * (x - lp)
			hp = lp - hp*0.05
			env := float32(math.Sin(math.Pi * float64(i) / float64(syllable)))
			out[at+i] = 0.2 * env * hp
		}
		at += syllable + 800 + int((rnd()+1)*800)
		if rnd() > 0.8 {
			at += 8000
		}
	}
	return out
}

// echoOf is what a microphone hears of far: a delayed, quieter copy with a
// reflection, over faint room noise.
func echoOf(far []float32, delay int) []float32 {
	mic := talk(99)
	for i := range mic {
		mic[i] *= 0.003
	}
	for i := range mic {
		if j := i - delay; j >= 0 && j < len(far) {
			mic[i] += 0.25 * far[j]
		}
		if j := i - delay - 80; j >= 0 && j < len(far) {
			mic[i] -= 0.1 * far[j]
		}
	}
	return mic
}

func TestEchoDelayIsFoundOnEitherSideOfTheSystemRecording(t *testing.T) {
	far := talk(7)
	// Speakers trail the system recording by 40 ms; or the recording waits
	// for its jitter margin and the microphone hears the call 80 ms first.
	for _, delay := range []int{640, -1280} {
		delays := echoDelays(echoOf(far, delay), far)
		if len(delays) < 3 {
			t.Fatalf("delay %d: %d windows aligned", delay, len(delays))
		}
		for _, d := range delays {
			if d.lag < delay-16 || d.lag > delay+16 {
				t.Errorf("delay %d: window at %d estimated %d", delay, d.at, d.lag)
			}
		}
	}
}

func TestHeadphoneMicrophoneIsLeftUntouched(t *testing.T) {
	// The call plays in headphones: the microphone hears only the room.
	far, mic := talk(7), talk(3)
	if d := echoDelays(mic, far); d != nil {
		t.Fatalf("echo found in a microphone that never heard the call: %+v", d)
	}
	c := Canceller{Dir: t.TempDir(), Threads: 2}
	out, err := c.Cancel(mic, far, func() bool { return false })
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(out, mic) {
		t.Fatal("microphone changed although it held no echo")
	}
}
