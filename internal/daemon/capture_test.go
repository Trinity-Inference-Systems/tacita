package daemon

import (
	"slices"
	"testing"

	"gitlab.com/integral-inference/tacita/internal/config"
	"gitlab.com/integral-inference/tacita/internal/speech"
)

// decodedIDs is every script block id the recognizer was given.
func (h *harness) decodedIDs() []int {
	var ids []int
	for _, turn := range h.ref.turns {
		for _, id := range turn {
			if !slices.Contains(ids, id) {
				ids = append(ids, id)
			}
		}
	}
	slices.Sort(ids)
	return ids
}

func TestReleaseTailKeepsTheReleaseBlockAndTheTail(t *testing.T) {
	for _, tc := range []struct {
		tail float64
		last int // last block id decoded
	}{
		// Blocks 0-4 silence, 5-12 speech, release, 13-16 speech, 17- silence.
		// Without a tail the block the release arrived in (13) is dropped.
		{0, 12},
		// A tail up to one block keeps only the release block: no wait.
		{0.1, 13},
		// 0.25 s from the release block's start: 13, 14 and 15.
		{0.25, 15},
	} {
		h := newHarness(t, func(c *config.Config) {
			c.Audio.ReleaseTail = tc.tail
			c.Audio.AdaptiveReleaseTail = false
		})
		h.ref.texts = []string{"words"}
		h.run(silence(5), []step{h.send("push")}, talk(8), []step{h.send("push")}, talk(4), silence(6))

		ids := h.decodedIDs()
		if len(ids) == 0 || ids[len(ids)-1] != tc.last {
			t.Errorf("tail %.2f: decoded blocks %v; want through %d", tc.tail, ids, tc.last)
		}
		if got := h.ins.all(); len(got) != 1 || got[0].text != "words" {
			t.Errorf("tail %.2f: pastes %+v", tc.tail, got)
		}
	}
}

func TestAdaptiveReleaseTailStopsFastWhenQuietAndExtendsForSpeech(t *testing.T) {
	// Quiet release: stops right after the release block (13), zero extra latency.
	hq := newHarness(t, func(c *config.Config) {
		c.Audio.ReleaseTail = 0.1
		c.Audio.AdaptiveReleaseTail = true
		c.Audio.MaxReleaseTail = 0.35
	})
	hq.ref.texts = []string{"quiet release"}
	hq.run(silence(5), []step{hq.send("push")}, talk(8), []step{hq.send("push")}, silence(6))
	if ids := hq.decodedIDs(); len(ids) == 0 || ids[len(ids)-1] != 13 {
		t.Fatalf("quiet adaptive release decoded %v; want through 13", ids)
	}

	// Trailing speech: extends dynamically through max_release_tail (blocks 13..16) so syllables are not clipped.
	hs := newHarness(t, func(c *config.Config) {
		c.Audio.ReleaseTail = 0.1
		c.Audio.AdaptiveReleaseTail = true
		c.Audio.MaxReleaseTail = 0.35
	})
	hs.ref.texts = []string{"trailing speech"}
	hs.run(silence(5), []step{hs.send("push")}, talk(8), []step{hs.send("push")}, talk(4), silence(6))
	if ids := hs.decodedIDs(); len(ids) == 0 || ids[len(ids)-1] != 16 {
		t.Fatalf("active-speech adaptive release decoded %v; want through 16", ids)
	}
}

func TestCancelDuringReleaseTailPastesNothing(t *testing.T) {
	h := newHarness(t, func(c *config.Config) { c.Audio.ReleaseTail = 0.5 })
	h.ref.texts = []string{"words", "later"}
	h.run(silence(5), []step{h.send("push")}, talk(8), []step{h.send("push")}, talk(2),
		[]step{h.send("cancel")}, silence(8))

	if got := h.ins.all(); len(got) != 0 {
		t.Fatalf("pasted %+v after cancel", got)
	}
	if h.ov.last() != "state:idle" || h.d.getState() != Idle {
		t.Fatalf("overlay %q state %v", h.ov.events, h.d.getState())
	}
	if left := h.recovery(); len(left) != 0 {
		t.Errorf("recovery kept cancelled speech: %+v", left)
	}
}

func TestSecondReleaseEndsTheTail(t *testing.T) {
	h := newHarness(t, func(c *config.Config) { c.Audio.ReleaseTail = 0.5 })
	h.ref.texts = []string{"words"}
	h.run(silence(5), []step{h.send("push")}, talk(8), []step{h.send("push")}, talk(1),
		[]step{h.send("push")}, talk(6), silence(6))

	// 13 is the release block; the second press arrives before 14.
	if ids := h.decodedIDs(); len(ids) == 0 || ids[len(ids)-1] != 13 {
		t.Fatalf("decoded blocks %v; want through 13", ids)
	}
	if got := h.ins.all(); len(got) != 1 {
		t.Fatalf("pastes %+v", got)
	}
}

func TestMeetingStopHasNoReleaseTail(t *testing.T) {
	h := newHarness(t, func(c *config.Config) { c.Audio.ReleaseTail = 0.5 })
	h.ref.texts = []string{"words"}
	h.meet.RegionsFunc = regions(speech.Region{Start: 0, End: 0.8, Speaker: 0})
	var state State
	h.run(silence(5), []step{h.send("meeting")}, talk(8), []step{h.send("meeting")}, silence(1),
		[]step{hook(func() { state = h.d.getState() })}, silence(2))

	if !h.ov.has("open:meeting") || state == Listening {
		t.Fatalf("meeting state %v after stop; overlay %q", state, h.ov.events)
	}
}

func TestPreRollLengthIsHonored(t *testing.T) {
	for _, tc := range []struct {
		preroll float64
		first   int // first block id decoded
	}{
		{0.4, 6}, // today's default: blocks 6-9 of the ten before the press
		{0.2, 8},
		{0.8, 2}, // longer than the old 0.6 s ring
		{0, 10},
	} {
		h := newHarness(t, func(c *config.Config) { c.Audio.PreRoll = tc.preroll })
		h.ref.texts = []string{"words"}
		h.run(silence(10), []step{h.send("push")}, talk(8), silence(4), []step{h.send("push")}, silence(2))

		ids := h.decodedIDs()
		if len(ids) == 0 || ids[0] != tc.first {
			t.Errorf("pre-roll %.1f: decoded blocks %v; want from %d", tc.preroll, ids, tc.first)
		}
	}
}
