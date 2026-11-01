package app

import (
	"sync"
	"time"

	"gitlab.com/integral-inference/dictatr/internal/platform"
)

// holdThreshold separates a held start shortcut (hold to talk) from a tap.
const holdThreshold = 400 * time.Millisecond

// fnHoldDelay separates a held fn (dictation) from a tap (the system's 🌐
// action): nothing starts until fn has been held this long, and the
// daemon seeds the session with a little pre-trigger audio so the first
// syllable survives the delay.
const fnHoldDelay = 180 * time.Millisecond

// fnMinHold is the shortest fn hold that finishes a dictation; a hold
// released sooner was an accidental press and is discarded.
const fnMinHold = 300 * time.Millisecond

// keyGestures turns global shortcut and fn key events into daemon commands.
// A tap of the start shortcut (or the raw shortcut) starts or finishes a
// session; with hold to talk, releasing a held shortcut finishes the
// session it began. Holding fn starts dictation and releasing it finishes;
// a hold shorter than fnMinHold or an fn+key chord discards the recording
// it began, and a quick fn tap does nothing. Escape, grabbed only while a
// dictation is active, cancels it.
type keyGestures struct {
	send       func(cmd string)
	idle       func() bool // the daemon is idle (no session or processing)
	holdToTalk func() bool
	clock      clock // nil: wall clock

	mu        sync.Mutex
	paused    bool // Settings is recording a new shortcut
	push, raw startStop
	fnHeld    bool
	fnStarted bool
	fnDownAt  time.Time
	fnStop    func() bool // cancels the pending fn hold timer
}

// clock is the time source for gesture thresholds; tests replace it so they
// don't depend on scheduler timing.
type clock interface {
	Now() time.Time
	AfterFunc(d time.Duration, f func()) (stop func() bool)
}

type wallClock struct{}

func (wallClock) Now() time.Time { return time.Now() }

func (wallClock) AfterFunc(d time.Duration, f func()) func() bool { return time.AfterFunc(d, f).Stop }

func (k *keyGestures) clk() clock {
	if k.clock == nil {
		return wallClock{}
	}
	return k.clock
}

// startStop tracks one start/finish shortcut between press and release.
type startStop struct {
	downAt  time.Time
	started bool
}

func (k *keyGestures) setPaused(paused bool) {
	k.mu.Lock()
	k.paused = paused
	k.mu.Unlock()
}

func (k *keyGestures) isPaused() bool {
	k.mu.Lock()
	defer k.mu.Unlock()
	return k.paused
}

func (k *keyGestures) hotkey(action platform.HotkeyAction, pressed bool) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.paused {
		return
	}
	switch action {
	case platform.ActionPush:
		k.startStop(&k.push, "push", pressed)
	case platform.ActionRaw:
		k.startStop(&k.raw, "raw", pressed)
	case platform.ActionToggle:
		if pressed {
			k.send("toggle")
		}
	case platform.ActionCancel, platform.ActionEscape:
		if pressed {
			k.send("cancel")
		}
	case platform.ActionPasteLast:
		if pressed {
			k.send("paste_last")
		}
	}
}

// startStop sends cmd on every press, and again on the release of a held
// press that started a session (hold to talk). A short tap is never
// discarded as accidental: it is how a hands-free session starts and
// finishes, and the next press finishes what an accidental tap began.
func (k *keyGestures) startStop(s *startStop, cmd string, pressed bool) {
	if pressed {
		s.downAt = k.clk().Now()
		s.started = k.idle()
		k.send(cmd)
		return
	}
	if s.started && k.holdToTalk() && k.clk().Now().Sub(s.downAt) >= holdThreshold {
		k.send(cmd)
	}
	s.started = false
}

func (k *keyGestures) fn(ev platform.FnEvent) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.paused {
		return
	}
	switch ev {
	case platform.FnPressed:
		if !k.idle() {
			return
		}
		k.fnHeld, k.fnStarted, k.fnDownAt = true, false, k.clk().Now()
		if k.fnStop != nil {
			k.fnStop()
		}
		k.fnStop = k.clk().AfterFunc(fnHoldDelay, func() {
			k.mu.Lock()
			defer k.mu.Unlock()
			if k.fnHeld && !k.fnStarted {
				k.fnStarted = true
				k.send("dictate")
			}
		})
	case platform.FnReleased, platform.FnChord:
		k.fnHeld = false
		if k.fnStop != nil {
			k.fnStop()
		}
		if !k.fnStarted {
			return
		}
		k.fnStarted = false
		if ev == platform.FnChord || k.clk().Now().Sub(k.fnDownAt) < fnMinHold {
			k.send("cancel")
		} else {
			k.send("dictate") // finishes the held session
		}
	}
}
