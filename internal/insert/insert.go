// Package insert pastes finished text at the focused cursor without typing
// into an unverified target. Platform backends move the clipboard and send
// keys; this package owns the cross-platform safety rules.
package insert

import (
	"errors"
	"strings"
	"sync"
	"time"
)

// Submit selects what happens after a successful paste.
type Submit int

const (
	// SubmitNever suppresses both the spoken-send Enter and auto-submit
	// (used when the receiving window cannot be verified, and for drafts).
	SubmitNever Submit = iota
	// SubmitAuto sends the configured auto-submit chord, if any.
	SubmitAuto
	// SubmitEnter presses Enter because the user spoke the end phrase.
	SubmitEnter
)

// ErrFocusChanged means keyboard focus moved before the paste chord; the
// text is left on the clipboard for a manual paste.
var ErrFocusChanged = errors.New("focus changed before paste")

// Backend is the platform clipboard and keyboard.
type Backend interface {
	// Save snapshots the clipboard for Restore. An error cancels the paste
	// rather than lose the clipboard's contents.
	Save() (any, error)
	// Paste puts text on the clipboard and sends chord, first checking that
	// focus still equals expected (when probe is non-nil). It leaves text on
	// the clipboard and returns a mark of that write, nil when nothing was
	// written.
	Paste(text, chord, expected string, probe func() string) (mark any, err error)
	// Restore puts saved back unless the clipboard changed since the write
	// mark identifies.
	Restore(saved, mark any)
	// Copy leaves text on the clipboard for a manual paste.
	Copy(text string) error
	// Key sends a chord such as "enter" or "ctrl+enter".
	Key(chord string) error
}

// RestoreDelay is how long a pasted transcript stays on the clipboard before
// the previous contents return. Nothing reports when the target has read
// it, and an app slow to handle the paste chord that reads after the restore
// pastes the old clipboard instead (which the spoken end phrase then sends).
const RestoreDelay = time.Second

// Clipboard holds the system clipboard's one pending restore. Share one
// across every Executor of the process.
type Clipboard struct {
	mu      sync.Mutex
	pending *restoreJob
	delay   time.Duration // 0 means RestoreDelay
}

type restoreJob struct {
	backend     Backend
	saved, mark any
	timer       *time.Timer
}

// take returns the contents to restore after the next paste. While a
// restore is pending the clipboard holds the previous transcript, so the
// snapshot that restore holds is taken over instead of saving the transcript.
func (c *Clipboard) take(b Backend) (any, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if p := c.pending; p != nil {
		p.timer.Stop()
		c.pending = nil
		return p.saved, nil
	}
	return b.Save()
}

// later restores saved after the delay unless the clipboard changed since mark.
func (c *Clipboard) later(b Backend, saved, mark any) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.pending != nil {
		c.pending.timer.Stop()
	}
	job := &restoreJob{backend: b, saved: saved, mark: mark}
	delay := c.delay
	if delay == 0 {
		delay = RestoreDelay
	}
	job.timer = time.AfterFunc(delay, func() {
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.pending == job {
			c.pending = nil
			b.Restore(saved, mark)
		}
	})
	c.pending = job
}

// drop forgets the pending restore: the clipboard now holds a deliberate copy.
func (c *Clipboard) drop() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.pending != nil {
		c.pending.timer.Stop()
		c.pending = nil
	}
}

// Flush restores a pending clipboard at once; call it before exiting.
func (c *Clipboard) Flush() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if p := c.pending; p != nil {
		p.timer.Stop()
		c.pending = nil
		p.backend.Restore(p.saved, p.mark)
	}
}

// Result reports one insertion attempt.
type Result struct {
	OK       bool
	Executed bool // keys were sent
	Message  string
}

// Executor applies the paste/submit policy over a Backend.
type Executor struct {
	Backend    Backend
	Clipboard  *Clipboard
	DryRun     bool
	AutoSubmit string // "", "enter" or "ctrl+enter"
}

// Request describes one insertion.
type Request struct {
	Chord     string
	Submit    Submit
	Expected  string          // focus identity when the paste was prepared ("" = unknown)
	Probe     func() string   // re-reads focus; nil when focus cannot be verified
	YoloDelay time.Duration   // optional cancellable pause before auto-pressing Enter
	Cancel    <-chan struct{} // closing cancels a pending YoloDelay submit
}

// Dictate pastes text at the current cursor, refusing a target that changed
// since the focus probe. The previous clipboard returns RestoreDelay after
// the last key sent, unless the transcript is left for a manual paste.
func (e *Executor) Dictate(text string, r Request) Result {
	if strings.TrimSpace(text) == "" {
		return Result{Message: "empty transcript"}
	}
	if e.DryRun {
		return Result{OK: true, Message: "[dry-run] would insert: " + text}
	}
	saved, err := e.Clipboard.take(e.Backend)
	if err != nil {
		return Result{Message: "paste failed: " + err.Error() + "; transcript saved for recovery"}
	}
	mark, err := e.Backend.Paste(text, r.Chord, r.Expected, r.Probe)
	switch {
	case errors.Is(err, ErrFocusChanged):
		return Result{Message: "focus changed before paste; transcript copied to clipboard"}
	case err != nil:
		if mark != nil {
			e.Clipboard.later(e.Backend, saved, mark)
		}
		return Result{Message: "paste failed: " + err.Error() + "; transcript saved for recovery"}
	}
	defer e.Clipboard.later(e.Backend, saved, mark)
	if r.Submit != SubmitNever {
		if r.Expected != "" && r.Probe != nil && r.Probe() != r.Expected {
			return Result{OK: true, Executed: true, Message: "pasted; submit suppressed after focus change"}
		}
		if r.Submit == SubmitAuto && e.AutoSubmit == "" && r.YoloDelay > 0 {
			timer := time.NewTimer(r.YoloDelay)
			select {
			case <-r.Cancel:
				timer.Stop()
				return Result{OK: true, Executed: true, Message: "pasted; auto-send cancelled"}
			case <-timer.C:
			}
			if r.Expected != "" && r.Probe != nil && r.Probe() != r.Expected {
				return Result{OK: true, Executed: true, Message: "pasted; submit suppressed after focus change"}
			}
			_ = e.Backend.Key("enter")
			return Result{OK: true, Executed: true, Message: "inserted and sent"}
		}
		e.afterPaste(r.Submit)
	}
	return Result{OK: true, Executed: true, Message: "inserted"}
}

func (e *Executor) afterPaste(s Submit) {
	switch {
	case s == SubmitEnter:
		_ = e.Backend.Key("enter")
	case e.AutoSubmit == "enter" || e.AutoSubmit == "ctrl+enter":
		_ = e.Backend.Key(e.AutoSubmit)
	}
}

// CopyOnly leaves text on the clipboard for a deliberate manual paste.
func (e *Executor) CopyOnly(text string) Result {
	if strings.TrimSpace(text) == "" {
		return Result{Message: "empty transcript"}
	}
	if e.DryRun {
		return Result{OK: true, Message: "[dry-run] would copy: " + text}
	}
	e.Clipboard.drop()
	if err := e.Backend.Copy(text); err != nil {
		return Result{Message: "clipboard failed: " + err.Error()}
	}
	return Result{OK: true, Message: "transcript copied to clipboard"}
}

// terminalApps use Ctrl+Shift+V on Linux. Matched as substrings of the
// lowercased app id or WM class, so reverse-DNS ids such as
// com.mitchellh.ghostty and org.wezfurlong.wezterm match too.
var terminalApps = []string{"gnome-terminal", "ghostty", "kitty", "alacritty", "foot",
	"wezterm", "tilix", "xterm", "konsole", "ptyxis", "kgx", "org.gnome.console",
	"xfce4-terminal", "mate-terminal", "lxterminal", "qterminal", "terminator", "rxvt",
	"blackbox", "contour", "terminology"}

// LinuxChord picks the paste shortcut for the focused Linux app. Unknown
// focus uses Shift+Insert, which most toolkits honour.
func LinuxChord(focus string) string {
	if focus == "" {
		return "shift+Insert"
	}
	app, _, _ := strings.Cut(focus, "|")
	app = strings.ReplaceAll(strings.ToLower(app), " ", "-")
	if app == "tern" {
		return "ctrl+shift+v"
	}
	for _, t := range terminalApps {
		if strings.Contains(app, t) {
			return "ctrl+shift+v"
		}
	}
	return "ctrl+v"
}
