//go:build darwin

package platform

/*
#cgo CFLAGS: -x objective-c -fobjc-arc -fmodules -Wno-deprecated-declarations
#cgo LDFLAGS: -framework AppKit -framework ApplicationServices -framework AVFoundation -framework Carbon -framework ServiceManagement
#include <stdlib.h>
#include "darwin.h"
*/
import "C"

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"unsafe"

	"gitlab.com/integral-inference/tacita/internal/config"
	"gitlab.com/integral-inference/tacita/internal/insert"
)

const pasteHint = "⌘V"

func probeFocus() string {
	var reason C.int
	s := C.tacita_focus_identity(&reason)
	if s == nil {
		return ""
	}
	defer C.free(unsafe.Pointer(s))
	return C.GoString(s)
}

func probeContextTitle() string {
	s := C.tacita_focus_title()
	if s == nil {
		return ""
	}
	defer C.free(unsafe.Pointer(s))
	return C.GoString(s)
}

func readClipboardText() (string, error) {
	s := C.tacita_read_clipboard()
	if s == nil {
		return "", nil
	}
	defer C.free(unsafe.Pointer(s))
	return C.GoString(s), nil
}

func pasteChord(string) string { return "cmd+v" }

func pasteBlocked() (string, string) {
	if C.tacita_ax_trusted(0) == 1 {
		return "", ""
	}
	return "accessibility", "allow Accessibility to paste"
}

// SetMainLoopRunning tells AppKit helpers to hop to the main queue.
func SetMainLoopRunning(running bool) {
	v := C.int(0)
	if running {
		v = 1
	}
	C.tacita_set_main_loop_running(v)
}

type macBackend struct{}

// NewBackend returns the macOS pasteboard/keyboard backend.
func NewBackend() insert.Backend { return macBackend{} }

// Save has nothing to do: tacita_paste snapshots the clipboard and restores
// it itself.
func (macBackend) Save() (any, error) { return nil, nil }

// Paste puts text on the clipboard and sends ⌘V. With an expected focus it
// first re-checks that the same window still has focus; without one (an app
// that exposes no focused window) it pastes at the current keyboard focus.
// It returns no mark: the native paste has already restored the clipboard.
func (macBackend) Paste(text, _ string, expected string, _ func() string) (any, error) {
	ct := C.CString(text)
	defer C.free(unsafe.Pointer(ct))
	var ce *C.char
	if expected != "" {
		ce = C.CString(expected)
		defer C.free(unsafe.Pointer(ce))
	}
	switch C.tacita_paste(ct, ce) {
	case 0:
		return nil, nil
	case 1:
		return nil, insert.ErrFocusChanged
	case 2:
		return nil, errors.New("macOS clipboard rejected transcript")
	case 3:
		return nil, errors.New("macOS Accessibility permission required")
	case 4:
		return nil, errors.New("cannot snapshot the current clipboard; paste cancelled")
	}
	return nil, errors.New("paste failed")
}

// Restore has nothing to do (see Save).
func (macBackend) Restore(_, _ any) {}

func (macBackend) Copy(text string) error {
	ct := C.CString(text)
	defer C.free(unsafe.Pointer(ct))
	if C.tacita_copy(ct) != 0 {
		return errors.New("macOS clipboard rejected transcript")
	}
	return nil
}

func (macBackend) Key(chord string) error {
	var code C.int
	switch chord {
	case "enter":
		code = 0
	case "ctrl+enter":
		code = 1
	case "cmd+v":
		code = 2
	default:
		return fmt.Errorf("unsupported macOS key chord %q", chord)
	}
	if C.tacita_key(code) != 0 {
		return errors.New("macOS Accessibility permission required")
	}
	return nil
}

// ---- hotkeys ----

var (
	hotkeyMu      sync.Mutex
	hotkeyHandler func(HotkeyAction, bool)
	hotkeyActions = map[int]HotkeyAction{escapeHotkeyID: ActionEscape}
)

// escapeHotkeyID is Escape's hotkey id, above the configured shortcuts'.
const escapeHotkeyID = 6

//export tacitaHotkeyEvent
func tacitaHotkeyEvent(id, pressed C.int) {
	hotkeyMu.Lock()
	h, action := hotkeyHandler, hotkeyActions[int(id)]
	hotkeyMu.Unlock()
	if h != nil && action != "" {
		h(action, pressed != 0)
	}
}

// RegisterHotkeys installs global shortcuts (requires the AppKit loop);
// unbound optional ones are skipped. handler receives press and release
// events. Failures name the shortcut.
func RegisterHotkeys(keys config.ParsedHotkeys, handler func(HotkeyAction, bool)) error {
	bindings := []struct {
		id     int
		action HotkeyAction
		hk     config.Hotkey
	}{{1, ActionPush, keys.Push}, {2, ActionToggle, keys.Toggle}, {3, ActionCancel, keys.Cancel},
		{4, ActionPasteLast, keys.PasteLast}, {5, ActionRaw, keys.Raw}}
	C.tacita_hotkeys_clear()
	actions := map[int]HotkeyAction{escapeHotkeyID: ActionEscape}
	for _, b := range bindings {
		if b.hk.Bound() {
			actions[b.id] = b.action
		}
	}
	hotkeyMu.Lock()
	hotkeyHandler = handler
	hotkeyActions = actions
	hotkeyMu.Unlock()
	var errs []error
	for _, b := range bindings {
		if !b.hk.Bound() {
			continue
		}
		id, hk := b.id, b.hk
		mods := 0
		if hk.Mods&config.ModCtrl != 0 {
			mods |= 1
		}
		if hk.Mods&config.ModAlt != 0 {
			mods |= 2
		}
		if hk.Mods&config.ModShift != 0 {
			mods |= 4
		}
		if hk.Mods&config.ModSuper != 0 {
			mods |= 8
		}
		ck := C.CString(hk.Key)
		rc := C.tacita_hotkey_register(C.int(id), ck, C.int(mods))
		C.free(unsafe.Pointer(ck))
		switch {
		case rc == -1:
			errs = append(errs, fmt.Errorf("%s: key %q is not available on this keyboard", hk.Display("darwin"), hk.Key))
		case rc == -9878: // eventHotKeyExistsErr
			errs = append(errs, fmt.Errorf("%s is already used by another app", hk.Display("darwin")))
		case rc != 0:
			errs = append(errs, fmt.Errorf("%s could not be registered (error %d)", hk.Display("darwin"), int(rc)))
		}
	}
	return errors.Join(errs...)
}

// FnEvent is an fn (🌐) key transition.
type FnEvent int

const (
	FnReleased FnEvent = 0
	FnPressed  FnEvent = 1
	FnChord    FnEvent = 2 // another key was pressed while fn was held
)

var fnHandler func(FnEvent)

//export tacitaFnEvent
func tacitaFnEvent(kind C.int) {
	hotkeyMu.Lock()
	h := fnHandler
	hotkeyMu.Unlock()
	if h != nil {
		h(FnEvent(kind))
	}
}

// StartFnMonitor reports fn key holds (needs Accessibility; runs on the
// AppKit loop).
func StartFnMonitor(handler func(FnEvent)) {
	hotkeyMu.Lock()
	fnHandler = handler
	hotkeyMu.Unlock()
	C.tacita_fn_monitor_start()
}

// StopFnMonitor removes the fn key monitor.
func StopFnMonitor() { C.tacita_fn_monitor_stop() }

// FnKeyAction reports the system "Press 🌐 key to" setting (0 = Do Nothing,
// 1 input source, 2 emoji, 3 dictation, -1 unset).
func FnKeyAction() int { return int(C.tacita_fn_usage_type()) }

// FnSupported reports whether hold-fn dictation exists on this system.
const FnSupported = true

// UnregisterHotkeys removes every shortcut (while recording a new one).
func UnregisterHotkeys() { C.tacita_hotkeys_clear() }

// HotkeysNeedRegistration reports whether shortcuts are registered by the
// app (macOS) rather than by the desktop (GNOME).
func HotkeysNeedRegistration() bool { return true }

// SetEscapeHotkey grabs or releases the bare Escape key, reported to the
// RegisterHotkeys handler as ActionEscape. It runs on the AppKit thread
// like every hotkey call; RegisterHotkeys and UnregisterHotkeys release
// Escape too.
func SetEscapeHotkey(on bool) error {
	v := C.int(0)
	if on {
		v = 1
	}
	if rc := C.tacita_hotkey_escape(escapeHotkeyID, v); rc != 0 {
		if rc == -9878 { // eventHotKeyExistsErr
			return errors.New("⎋ is already used by another app")
		}
		return fmt.Errorf("⎋ could not be registered (error %d)", int(rc))
	}
	return nil
}

// ---- sounds ----

// RegisterSound loads a WAV for Play.
func RegisterSound(name string, wav []byte) {
	if len(wav) == 0 {
		return
	}
	cn := C.CString(name)
	defer C.free(unsafe.Pointer(cn))
	C.tacita_sound_register(cn, unsafe.Pointer(&wav[0]), C.int(len(wav)))
}

// PlaySound plays a registered sound without blocking.
func PlaySound(name string) {
	cn := C.CString(name)
	defer C.free(unsafe.Pointer(cn))
	C.tacita_sound_play(cn)
}

// ---- permissions ----

// Permissions reports the privacy grants tacita needs.
func Permissions() []Permission {
	mic := Permission{ID: "microphone", Title: "Microphone", Required: true,
		Detail: "Hear your voice. Audio never leaves this Mac."}
	switch C.tacita_mic_status() {
	case 3:
		mic.State = "granted"
	case 0:
		mic.State, mic.Action = "prompt", "request"
	default:
		mic.State, mic.Action = "denied", "settings"
	}
	ax := Permission{ID: "accessibility", Title: "Accessibility", Required: true,
		Detail: "Paste into the app you are using and press Return when you say the end phrase."}
	if C.tacita_ax_trusted(0) == 1 {
		ax.State = "granted"
	} else {
		ax.State, ax.Action = "denied", "request"
	}
	screen := Permission{ID: "screen", Title: "Screen & System Audio Recording",
		Detail: "Optional. Lets meeting notes transcribe the other side of a call; Tacita records only the sound."}
	if C.tacita_screen_capture_allowed() == 1 {
		screen.State = "granted"
	} else {
		screen.State, screen.Action = "optional", "request"
	}
	return []Permission{mic, ax, screen}
}

// axPrompted and screenPrompted record that macOS's prompt was shown this run.
var axPrompted, screenPrompted atomic.Bool

// RequestPermission asks for a privacy grant: the system prompt the first
// time, System Settings after that (or when access was denied before).
func RequestPermission(id string) error {
	switch id {
	case "microphone":
		if C.tacita_mic_status() == 0 {
			C.tacita_mic_request()
			return nil
		}
		return OpenPermissionSettings(id)
	case "accessibility":
		if C.tacita_ax_trusted(0) == 1 {
			return nil
		}
		if axPrompted.CompareAndSwap(false, true) {
			// Lists Tacita in Privacy & Security and offers to open it.
			C.tacita_ax_trusted(1)
			return nil
		}
		return OpenPermissionSettings(id)
	case "screen":
		if C.tacita_screen_capture_allowed() == 1 {
			return nil
		}
		if screenPrompted.CompareAndSwap(false, true) {
			// Lists Tacita in Privacy & Security; macOS shows its prompt once.
			C.tacita_screen_capture_request()
			return nil
		}
		return OpenPermissionSettings(id)
	}
	return ErrUnsupported
}

// OpenPermissionSettings opens the matching System Settings pane.
func OpenPermissionSettings(id string) error {
	pane := map[string]string{
		"microphone":    "Privacy_Microphone",
		"accessibility": "Privacy_Accessibility",
		"screen":        "Privacy_ScreenCapture",
	}[id]
	if pane == "" {
		return ErrUnsupported
	}
	cu := C.CString("x-apple.systempreferences:com.apple.preference.security?" + pane)
	defer C.free(unsafe.Pointer(cu))
	C.tacita_open_url(cu)
	return nil
}

// ---- files and login item ----

// Reveal selects path in the file manager.
func Reveal(path string) error {
	cp := C.CString(path)
	defer C.free(unsafe.Pointer(cp))
	C.tacita_reveal(cp)
	return nil
}

// OpenPath opens path with its default app.
func OpenPath(path string) error {
	cp := C.CString(path)
	defer C.free(unsafe.Pointer(cp))
	C.tacita_open_path(cp)
	return nil
}

// OpenURL opens a web or settings URL.
func OpenURL(url string) error {
	cu := C.CString(url)
	defer C.free(unsafe.Pointer(cu))
	C.tacita_open_url(cu)
	return nil
}

// LoginItem reports (supported, enabled, needs approval).
func LoginItem() (bool, bool, bool) {
	switch C.tacita_login_item_status() {
	case 1:
		return true, true, false
	case 2:
		return true, true, true
	case 0:
		return true, false, false
	}
	return false, false, false
}

// SetLoginItem enables or disables launching at login.
func SetLoginItem(enabled bool) error {
	v := C.int(0)
	if enabled {
		v = 1
	}
	if msg := C.tacita_login_item_set(v); msg != nil {
		defer C.free(unsafe.Pointer(msg))
		return errors.New(C.GoString(msg))
	}
	return nil
}
