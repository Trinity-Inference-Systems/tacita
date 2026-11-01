package app

import (
	"slices"
	"sync"
	"testing"
	"time"

	"gitlab.com/integral-inference/dictatr/internal/platform"
)

type sent struct {
	mu   sync.Mutex
	cmds []string
}

func (s *sent) send(cmd string) {
	s.mu.Lock()
	s.cmds = append(s.cmds, cmd)
	s.mu.Unlock()
}

func (s *sent) get() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.cmds)
}

// fakeClock fires timers only when a test advances it.
type fakeClock struct {
	mu     sync.Mutex
	now    time.Time
	timers []*fakeTimer
}

type fakeTimer struct {
	at      time.Time
	f       func()
	stopped bool
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) AfterFunc(d time.Duration, f func()) func() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	t := &fakeTimer{at: c.now.Add(d), f: f}
	c.timers = append(c.timers, t)
	return func() bool {
		c.mu.Lock()
		defer c.mu.Unlock()
		was := !t.stopped
		t.stopped = true
		return was
	}
}

// advance moves time forward, running each due timer outside the lock.
func (c *fakeClock) advance(d time.Duration) {
	c.mu.Lock()
	c.now = c.now.Add(d)
	var due []func()
	keep := c.timers[:0]
	for _, t := range c.timers {
		switch {
		case t.stopped:
		case !t.at.After(c.now):
			t.stopped = true
			due = append(due, t.f)
		default:
			keep = append(keep, t)
		}
	}
	c.timers = keep
	c.mu.Unlock()
	for _, f := range due {
		f()
	}
}

func gestures(idle, hold bool) (*keyGestures, *sent, *fakeClock) {
	s := &sent{}
	c := &fakeClock{now: time.Unix(1_000_000, 0)}
	return &keyGestures{send: s.send, idle: func() bool { return idle }, holdToTalk: func() bool { return hold }, clock: c}, s, c
}

func expect(t *testing.T, s *sent, want ...string) {
	t.Helper()
	if got := s.get(); !slices.Equal(got, want) {
		t.Fatalf("commands %q; want %q", got, want)
	}
}

func TestFnTapDoesNothingAndHoldDictates(t *testing.T) {
	k, s, c := gestures(true, true)
	k.fn(platform.FnPressed)
	c.advance(fnHoldDelay / 4)
	k.fn(platform.FnReleased)
	c.advance(fnHoldDelay)
	expect(t, s) // a tap stays the system's 🌐 action

	k.fn(platform.FnPressed)
	c.advance(fnMinHold + 50*time.Millisecond)
	expect(t, s, "dictate")
	k.fn(platform.FnReleased)
	expect(t, s, "dictate", "dictate") // release finishes the held session
}

func TestShortFnHoldDiscardsTheRecordingItStarted(t *testing.T) {
	k, s, c := gestures(true, true)
	k.fn(platform.FnPressed)
	c.advance(fnHoldDelay + 40*time.Millisecond) // started, but well under fnMinHold
	k.fn(platform.FnReleased)
	expect(t, s, "dictate", "cancel")
}

func TestFnChordDiscardsTheRecordingItStarted(t *testing.T) {
	k, s, c := gestures(true, true)
	k.fn(platform.FnPressed)
	k.fn(platform.FnChord) // fn+key before the hold delay: a shortcut, not dictation
	c.advance(fnHoldDelay + 60*time.Millisecond)
	expect(t, s)

	k.fn(platform.FnPressed)
	c.advance(fnHoldDelay + 120*time.Millisecond)
	k.fn(platform.FnChord)
	k.fn(platform.FnReleased)
	expect(t, s, "dictate", "cancel")
}

func TestFnIsIgnoredWhileASessionIsActive(t *testing.T) {
	k, s, c := gestures(false, true)
	k.fn(platform.FnPressed)
	c.advance(fnHoldDelay + 120*time.Millisecond)
	k.fn(platform.FnReleased)
	expect(t, s)
}

func TestHoldToTalkFinishesOnReleaseOnlyAfterAHold(t *testing.T) {
	k, s, _ := gestures(true, true)
	k.hotkey(platform.ActionPush, true)
	k.hotkey(platform.ActionPush, false) // a tap starts a hands-free session
	expect(t, s, "push")

	k, s, c := gestures(true, true)
	k.hotkey(platform.ActionPush, true)
	c.advance(holdThreshold)
	k.hotkey(platform.ActionPush, false)
	expect(t, s, "push", "push")

	k, s, c = gestures(true, false) // hold to talk off: release never finishes
	k.hotkey(platform.ActionPush, true)
	c.advance(holdThreshold + 50*time.Millisecond)
	k.hotkey(platform.ActionPush, false)
	expect(t, s, "push")

	k, s, c = gestures(false, true) // the press that finishes a session
	k.hotkey(platform.ActionPush, true)
	c.advance(holdThreshold + 50*time.Millisecond)
	k.hotkey(platform.ActionPush, false)
	expect(t, s, "push")
}

func TestPausedShortcutsSendNothing(t *testing.T) {
	k, s, c := gestures(true, true)
	k.setPaused(true)
	k.hotkey(platform.ActionPush, true)
	k.hotkey(platform.ActionToggle, true)
	k.fn(platform.FnPressed)
	c.advance(fnHoldDelay + 60*time.Millisecond)
	k.fn(platform.FnReleased)
	expect(t, s)
	k.setPaused(false)
	k.hotkey(platform.ActionCancel, true)
	k.hotkey(platform.ActionCancel, false)
	expect(t, s, "cancel")
}

func TestShortcutsRoutePasteLastRawAndEscape(t *testing.T) {
	k, s, _ := gestures(true, true)
	k.hotkey(platform.ActionPasteLast, true)
	k.hotkey(platform.ActionPasteLast, false)
	k.hotkey(platform.ActionEscape, true)
	k.hotkey(platform.ActionEscape, false)
	expect(t, s, "paste_last", "cancel")

	k, s, c := gestures(true, true) // raw has push's tap and hold gestures
	k.hotkey(platform.ActionRaw, true)
	k.hotkey(platform.ActionRaw, false)
	expect(t, s, "raw")
	k.hotkey(platform.ActionRaw, true)
	c.advance(holdThreshold + 50*time.Millisecond)
	k.hotkey(platform.ActionRaw, false)
	expect(t, s, "raw", "raw", "raw")
}
