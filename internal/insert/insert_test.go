package insert

import (
	"errors"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeBackend models a clipboard and keyboard that refuse to paste into a
// window other than the expected one. seq advances on every clipboard write,
// like the platforms' change counters.
type fakeBackend struct {
	focus     []string // successive focus probes
	probes    int
	mu        sync.Mutex // clipboard and seq: restores run on a timer
	clipboard string
	seq       int
	pasted    []string
	keys      []string
	pasteErr  error
}

func (b *fakeBackend) probe() string {
	f := b.focus[min(b.probes, len(b.focus)-1)]
	b.probes++
	return f
}

func (b *fakeBackend) write(text string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.clipboard = text
	b.seq++
}

func (b *fakeBackend) current() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.clipboard
}

func (b *fakeBackend) Save() (any, error) { return b.current(), nil }

func (b *fakeBackend) Paste(text, chord, expected string, probe func() string) (any, error) {
	b.write(text)
	b.mu.Lock()
	mark := b.seq
	b.mu.Unlock()
	if b.pasteErr != nil {
		return mark, b.pasteErr
	}
	if probe != nil && probe() != expected {
		return mark, ErrFocusChanged // text stays on the clipboard for a manual paste
	}
	b.pasted = append(b.pasted, chord+":"+text)
	return mark, nil
}

func (b *fakeBackend) Restore(saved, mark any) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if mark == b.seq {
		b.clipboard = saved.(string)
		b.seq++
	}
}

func (b *fakeBackend) Copy(text string) error { b.write(text); return nil }

func (b *fakeBackend) Key(chord string) error { b.keys = append(b.keys, chord); return nil }

func TestFocusChangeBeforePasteLeavesTextForManualPaste(t *testing.T) {
	b := &fakeBackend{focus: []string{"another editor"}}
	e := &Executor{Backend: b, Clipboard: &Clipboard{delay: time.Millisecond}, AutoSubmit: "enter"}
	res := e.Dictate("Final cleaned transcript", Request{Chord: "ctrl+v", Submit: SubmitEnter, Expected: "original editor", Probe: b.probe})
	time.Sleep(20 * time.Millisecond)
	if res.OK || res.Executed || !strings.Contains(res.Message, "copied to clipboard") {
		t.Fatalf("result %+v", res)
	}
	if len(b.pasted) != 0 || len(b.keys) != 0 || b.clipboard != "Final cleaned transcript" {
		t.Fatalf("pasted=%v keys=%v clipboard=%q", b.pasted, b.keys, b.clipboard)
	}
}

func TestPreviousClipboardReturnsOnlyAfterTheTargetHadTimeToRead(t *testing.T) {
	b := &fakeBackend{focus: []string{"app|1"}, clipboard: "user's copy"}
	clip := &Clipboard{delay: 50 * time.Millisecond}
	e := &Executor{Backend: b, Clipboard: clip}
	e.Dictate("first", Request{Chord: "ctrl+v", Submit: SubmitEnter, Expected: "app|1", Probe: b.probe})
	// An app slow to handle the chord reads the clipboard now, after Return.
	if got := b.current(); got != "first" {
		t.Fatalf("slow target would paste %q", got)
	}
	// A second dictation before the restore must not save the first
	// transcript as the user's clipboard.
	e.Dictate("second", Request{Chord: "ctrl+v", Submit: SubmitAuto, Expected: "app|1", Probe: b.probe})
	if got := b.current(); got != "second" {
		t.Fatalf("second paste reads %q", got)
	}
	time.Sleep(150 * time.Millisecond)
	if got := b.current(); got != "user's copy" {
		t.Fatalf("clipboard after both pastes %q", got)
	}

	// Something the user copies after a paste is never overwritten.
	e.Dictate("third", Request{Chord: "ctrl+v", Expected: "app|1", Probe: b.probe})
	b.write("copied meanwhile")
	time.Sleep(150 * time.Millisecond)
	if got := b.current(); got != "copied meanwhile" {
		t.Fatalf("restore overwrote the user's copy: %q", got)
	}

	// Quitting puts the clipboard back at once.
	e.Dictate("fourth", Request{Chord: "ctrl+v", Expected: "app|1", Probe: b.probe})
	clip.Flush()
	if got := b.current(); got != "copied meanwhile" {
		t.Fatalf("flush left %q", got)
	}
}

func TestSpokenEndPressesEnterOnlyInTheSameWindow(t *testing.T) {
	b := &fakeBackend{focus: []string{"tern|window:1"}}
	e := &Executor{Backend: b, Clipboard: &Clipboard{}, AutoSubmit: "ctrl+enter"}
	res := e.Dictate("ship it", Request{Chord: "ctrl+shift+v", Submit: SubmitEnter, Expected: "tern|window:1", Probe: b.probe})
	if !res.OK || !res.Executed || strings.Join(b.keys, ",") != "enter" {
		t.Fatalf("result %+v keys %v", res, b.keys)
	}

	moved := &fakeBackend{focus: []string{"tern|window:1", "notes|window:2"}}
	e = &Executor{Backend: moved, Clipboard: &Clipboard{}, AutoSubmit: "enter"}
	res = e.Dictate("ship it", Request{Chord: "ctrl+shift+v", Submit: SubmitEnter, Expected: "tern|window:1", Probe: moved.probe})
	if !res.OK || !strings.Contains(res.Message, "submit suppressed") || len(moved.keys) != 0 {
		t.Fatalf("after focus moved: %+v keys %v", res, moved.keys)
	}
}

func TestAutoSubmitFollowsSettingsAndNeverOverridesNoSubmit(t *testing.T) {
	for _, c := range []struct {
		auto   string
		submit Submit
		keys   string
	}{
		{"", SubmitAuto, ""},
		{"enter", SubmitAuto, "enter"},
		{"ctrl+enter", SubmitAuto, "ctrl+enter"},
		{"ctrl+enter", SubmitNever, ""},
		{"", SubmitEnter, "enter"},
	} {
		b := &fakeBackend{focus: []string{"app|1"}}
		e := &Executor{Backend: b, Clipboard: &Clipboard{}, AutoSubmit: c.auto}
		e.Dictate("text", Request{Chord: "ctrl+v", Submit: c.submit, Expected: "app|1", Probe: b.probe})
		if got := strings.Join(b.keys, ","); got != c.keys {
			t.Errorf("auto=%q submit=%d sent %q; want %q", c.auto, c.submit, got, c.keys)
		}
	}
}

func TestFailedPasteIsNotSuccess(t *testing.T) {
	b := &fakeBackend{focus: []string{"app|1"}, pasteErr: errors.New("Accessibility permission required")}
	e := &Executor{Backend: b, Clipboard: &Clipboard{}}
	res := e.Dictate("text", Request{Chord: "cmd+v", Submit: SubmitEnter, Expected: "app|1", Probe: b.probe})
	if res.OK || !strings.Contains(res.Message, "Accessibility") || len(b.keys) != 0 {
		t.Fatalf("result %+v keys %v", res, b.keys)
	}
	if res := e.Dictate("  ", Request{}); res.OK {
		t.Fatal("empty transcript pasted")
	}
}

func TestDryRunNeverTouchesTheDesktop(t *testing.T) {
	b := &fakeBackend{focus: []string{"app|1"}}
	e := &Executor{Backend: b, Clipboard: &Clipboard{}, DryRun: true, AutoSubmit: "enter"}
	if res := e.Dictate("hello", Request{Submit: SubmitEnter}); !res.OK || !strings.Contains(res.Message, "hello") {
		t.Fatalf("dry run %+v", res)
	}
	if res := e.CopyOnly("hello"); !res.OK {
		t.Fatalf("dry copy %+v", res)
	}
	if b.clipboard != "" || len(b.pasted)+len(b.keys) != 0 {
		t.Fatal("dry run reached the backend")
	}
}

func TestLinuxChordMatchesTheFocusedApp(t *testing.T) {
	for focus, want := range map[string]string{
		"":                                 "shift+Insert",
		"tern|gnome:window:2":              "ctrl+shift+v",
		"org.gnome.Ptyxis|window:3":        "ctrl+shift+v",
		"Alacritty|0x2":                    "ctrl+shift+v",
		"firefox|gnome:window:9":           "ctrl+v",
		"gedit|1":                          "ctrl+v",
		"foot|sway:12":                     "ctrl+shift+v",
		"com.mitchellh.ghostty|niri:4":     "ctrl+shift+v",
		"org.wezfurlong.wezterm|niri:5":    "ctrl+shift+v",
		"kitty|hyprland:0x5f2a":            "ctrl+shift+v",
		"org.gnome.Console|gnome:window:7": "ctrl+shift+v",
		"firefox|hyprland:0x5f2b":          "ctrl+v",
	} {
		if got := LinuxChord(focus); got != want {
			t.Errorf("LinuxChord(%q) = %q; want %q", focus, got, want)
		}
	}
}
