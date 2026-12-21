package insert

import (
	"testing"
	"time"
)

func TestMatchesApp(t *testing.T) {
	allow := []string{"ghostty", "cursor", "claude"}
	if !MatchesApp("com.mitchellh.ghostty|hyprland:0x123", allow) {
		t.Fatal("expected ghostty to match")
	}
	if !MatchesApp("Cursor|1234|abc", allow) {
		t.Fatal("expected case-insensitive Cursor to match")
	}
	if MatchesApp("firefox|hyprland:0x456", allow) {
		t.Fatal("firefox should not match allowlist")
	}
	if MatchesApp("", allow) || MatchesApp("ghostty|1", nil) {
		t.Fatal("empty focus or allowlist must never match")
	}
}

type fakeYoloBackend struct {
	keys []string
}

func (f *fakeYoloBackend) Save() (any, error) { return "saved", nil }
func (f *fakeYoloBackend) Paste(text, chord, expected string, probe func() string) (any, error) {
	return text, nil
}
func (f *fakeYoloBackend) Restore(saved, mark any) {}
func (f *fakeYoloBackend) Copy(text string) error  { return nil }
func (f *fakeYoloBackend) Key(chord string) error {
	f.keys = append(f.keys, chord)
	return nil
}

func TestExecutorYoloAutoSendsAfterDelay(t *testing.T) {
	b := &fakeYoloBackend{}
	ex := &Executor{Backend: b, Clipboard: &Clipboard{delay: time.Hour}}
	res := ex.Dictate("run tests", Request{
		Chord:     "ctrl+shift+v",
		Submit:    SubmitAuto,
		Expected:  "ghostty|1",
		Probe:     func() string { return "ghostty|1" },
		YoloDelay: 25 * time.Millisecond,
	})
	if !res.OK || !res.Executed {
		t.Fatalf("unexpected result: %+v", res)
	}
	if len(b.keys) != 1 || b.keys[0] != "enter" {
		t.Fatalf("expected yolo enter, got keys=%v", b.keys)
	}
}

func TestExecutorYoloCancelledByChannel(t *testing.T) {
	b := &fakeYoloBackend{}
	ex := &Executor{Backend: b, Clipboard: &Clipboard{delay: time.Hour}}
	cancel := make(chan struct{})
	go func() {
		time.Sleep(15 * time.Millisecond)
		close(cancel)
	}()
	res := ex.Dictate("rm -rf", Request{
		Chord:     "ctrl+shift+v",
		Submit:    SubmitAuto,
		Expected:  "ghostty|1",
		Probe:     func() string { return "ghostty|1" },
		YoloDelay: 250 * time.Millisecond,
		Cancel:    cancel,
	})
	if !res.OK || !res.Executed {
		t.Fatalf("paste itself should still succeed: %+v", res)
	}
	if len(b.keys) != 0 {
		t.Fatalf("cancelled yolo must not press enter, got keys=%v", b.keys)
	}
}

func TestExecutorYoloSuppressedOnFocusChange(t *testing.T) {
	b := &fakeYoloBackend{}
	ex := &Executor{Backend: b, Clipboard: &Clipboard{delay: time.Hour}}
	calls := 0
	probe := func() string {
		calls++
		if calls >= 2 {
			return "slack|9"
		}
		return "ghostty|1"
	}
	res := ex.Dictate("hello", Request{
		Chord:     "ctrl+shift+v",
		Submit:    SubmitAuto,
		Expected:  "ghostty|1",
		Probe:     probe,
		YoloDelay: 20 * time.Millisecond,
	})
	if !res.OK {
		t.Fatalf("expected paste ok: %+v", res)
	}
	if len(b.keys) != 0 {
		t.Fatalf("focus change during yolo delay must suppress enter, got keys=%v", b.keys)
	}
}
