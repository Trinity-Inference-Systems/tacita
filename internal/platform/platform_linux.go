//go:build linux

package platform

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/godbus/dbus/v5"

	"gitlab.com/integral-inference/tacita/internal/config"
	"gitlab.com/integral-inference/tacita/internal/insert"
	"gitlab.com/integral-inference/tacita/internal/paths"
)

const (
	pasteHint = "Ctrl+V"
	focusBus  = "org.tacita.Focus1"
	focusPath = "/org/tacita/Focus1"
)

// pasteBlocked: Linux needs no grant; missing tools surface as paste errors.
func pasteBlocked() (string, string) { return "", "" }

// SetMainLoopRunning is a no-op on Linux (GTK work is scheduled by the UI).
func SetMainLoopRunning(bool) {}

func pasteChord(focus string) string { return insert.LinuxChord(focus) }

// Pause after the paste chord before the caller presses Return. The previous
// clipboard returns much later (insert.RestoreDelay).
const pasteDelay = 60 * time.Millisecond

// copyTimeout bounds wl-copy taking the selection. On GNOME it first waits
// for focus on a popup surface, which a loaded desktop can delay.
const copyTimeout = 2 * time.Second

type linuxBackend struct{}

// NewBackend returns the wl-clipboard + ydotool/wtype backend.
func NewBackend() insert.Backend { return linuxBackend{} }

type clipSnapshot struct {
	known bool // false: the probe failed; never clear the user's clipboard
	empty bool
	mime  string
	data  []byte
}

func run(timeout time.Duration, name string, args ...string) ([]byte, error) {
	cmd := exec.Command(name, args...)
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		return out.Bytes(), err
	case <-time.After(timeout):
		_ = cmd.Process.Kill()
		return nil, errors.New(name + " timed out")
	}
}

// snapshotClipboard lists the clipboard's types and reads its text at once:
// each wl-paste costs tens of milliseconds, all of it before the paste.
// --no-newline matters: plain wl-paste appends a newline to text, and the
// restore would write it back, growing the clipboard by one line per paste.
func snapshotClipboard() clipSnapshot {
	type read struct {
		data []byte
		err  error
	}
	text := make(chan read, 1)
	go func() {
		data, err := run(time.Second, "wl-paste", "--no-newline")
		text <- read{data, err}
	}()
	types, err := run(time.Second, "wl-paste", "--list-types")
	if err != nil {
		return clipSnapshot{}
	}
	listed := strings.Fields(string(types))
	for _, t := range listed {
		if strings.Contains(t, "text") {
			if r := <-text; r.err == nil {
				return clipSnapshot{known: true, mime: "text/plain", data: r.data}
			}
			return clipSnapshot{}
		}
	}
	for _, t := range listed {
		if strings.Contains(t, "image") {
			if data, err := run(time.Second, "wl-paste", "-t", "image/png"); err == nil && len(data) > 0 {
				return clipSnapshot{known: true, mime: "image/png", data: data}
			}
			return clipSnapshot{}
		}
	}
	return clipSnapshot{known: true, empty: true}
}

// setClipboard hands data to wl-copy and returns once the compositor has
// made it the selection: wl-copy's own process exits only after a round
// trip confirming the selection, leaving a forked child to serve it.
func setClipboard(data []byte, mime string) error {
	cmd := exec.Command("wl-copy", "--type", mime)
	cmd.Stdin = bytes.NewReader(data)
	if err := cmd.Start(); err != nil {
		return err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		return err
	case <-time.After(copyTimeout):
		_ = cmd.Process.Kill()
		return errors.New("wl-copy timed out")
	}
}

func serving(text string) bool {
	out, err := run(time.Second, "wl-paste", "--no-newline")
	return err == nil && string(out) == text
}

func restore(s clipSnapshot) {
	switch {
	case !s.known:
	case s.empty:
		_, _ = run(3*time.Second, "wl-copy", "--clear")
	default:
		_ = setClipboard(s.data, s.mime)
	}
}

func (linuxBackend) Save() (any, error) { return snapshotClipboard(), nil }

// focusReturnWait bounds waiting for focus to come back after wl-copy. Where
// the compositor lacks a data-control protocol (GNOME), wl-copy takes the
// selection from a surface of its own that briefly holds keyboard focus.
const focusReturnWait = 400 * time.Millisecond

// Paste's mark is the text it put on the clipboard.
func (linuxBackend) Paste(text, chord, expected string, probe func() string) (any, error) {
	if err := setClipboard([]byte(text), "text/plain"); err != nil {
		return nil, fmt.Errorf("clipboard unavailable: %w", err)
	}
	if expected != "" && probe != nil {
		if !focusReturns(probe, expected) {
			return text, insert.ErrFocusChanged
		}
	} else {
		// Nothing reports when wl-copy's surface lets go of focus.
		time.Sleep(pasteDelay)
	}
	if err := sendKey(chord); err != nil {
		return text, fmt.Errorf("could not press %s (%w)", chord, err)
	}
	time.Sleep(pasteDelay)
	return text, nil
}

// focusReturns polls until focus is back on expected, or focusReturnWait.
func focusReturns(probe func() string, expected string) bool {
	deadline := time.Now().Add(focusReturnWait)
	for probe() != expected {
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(10 * time.Millisecond)
	}
	return true
}

func (linuxBackend) Restore(saved, mark any) {
	// Never overwrite a clipboard the user changed after the paste.
	if text, ok := mark.(string); ok && serving(text) {
		restore(saved.(clipSnapshot))
	}
}

func (linuxBackend) Copy(text string) error { return setClipboard([]byte(text), "text/plain") }

func (linuxBackend) Key(chord string) error { return sendKey(chord) }

func readClipboardText() (string, error) {
	if Desktop() == "x11" {
		if out, err := run(time.Second, "xclip", "-o", "-selection", "clipboard"); err == nil {
			return string(out), nil
		}
		out, err := run(time.Second, "xsel", "--clipboard", "--output")
		return string(out), err
	}
	out, err := run(time.Second, "wl-paste", "--no-newline")
	if err != nil {
		return "", err
	}
	return string(out), nil
}

// keySender presses a chord in the focused window.
type keySender struct {
	name string
	send func(chord string) error
}

// keySenders lists the senders that can reach this desktop, best first.
// wtype speaks the virtual-keyboard protocol (wlroots, Hyprland, niri) and
// exits at once where the compositor lacks it (GNOME, KDE). The
// RemoteDesktop portal serves GNOME and KDE, but only with a grant the user
// gave from Settings. ydotool works everywhere yet needs the input group,
// which lets it read every keyboard. Under Wayland xdotool would type into
// Xwayland's last window, so only X11 uses it.
func keySenders() []keySender {
	if Desktop() == "x11" {
		return []keySender{{"xdotool", xdotoolSend}, {"ydotool", ydotoolSend}}
	}
	return []keySender{{"wtype", wtypeSend}, {"portal", portalKeys.send}, {"ydotool", ydotoolSend}}
}

var (
	senderMu   sync.Mutex
	lastSender string // the sender that worked last; tried first
)

// sendKey tries the sender that worked last, then the rest in order, so
// one desktop's failing tools are not respawned on every paste.
func sendKey(chord string) error {
	senderMu.Lock()
	defer senderMu.Unlock()
	senders := keySenders()
	for i, s := range senders {
		if s.name == lastSender && i > 0 {
			copy(senders[1:i+1], senders[:i])
			senders[0] = s
			break
		}
	}
	failed := make([]string, 0, len(senders))
	for _, s := range senders {
		err := s.send(chord)
		if err == nil {
			lastSender = s.name
			return nil
		}
		failed = append(failed, s.name+": "+err.Error())
	}
	lastSender = ""
	return errors.New(strings.Join(failed, "; "))
}

// runSender runs a key-sending tool, naming a missing one plainly.
func runSender(name string, args ...string) error {
	if !have(name) {
		return errors.New("not installed")
	}
	_, err := run(3*time.Second, name, args...)
	return err
}

func xdotoolSend(chord string) error { return runSender("xdotool", "key", chord) }

// wtypeKeysyms are the xkb names of keys whose chord spelling differs.
var wtypeKeysyms = map[string]string{"enter": "Return", "insert": "Insert"}

// wtypeArgs holds chord's modifiers around its key.
func wtypeArgs(chord string) []string {
	parts := strings.Split(chord, "+")
	mods, key := parts[:len(parts)-1], parts[len(parts)-1]
	if k, ok := wtypeKeysyms[strings.ToLower(key)]; ok {
		key = k
	}
	args := make([]string, 0, 4*len(mods)+2)
	for _, m := range mods {
		args = append(args, "-M", strings.ToLower(m))
	}
	args = append(args, "-k", key)
	for i := len(mods) - 1; i >= 0; i-- {
		args = append(args, "-m", strings.ToLower(mods[i]))
	}
	return args
}

func wtypeSend(chord string) error { return runSender("wtype", wtypeArgs(chord)...) }

func ydotoolSend(chord string) error {
	if !have("ydotool") {
		return errors.New("not installed")
	}
	args, err := ydotoolKey(chord)
	if err != nil {
		return err
	}
	return runSender("ydotool", args...)
}

// ydotoolKey returns ydotool's arguments for chord. ydotool 1.x takes raw
// evdev keycodes and needs its ydotoold daemon; 0.1.x (Ubuntu 24.04,
// Debian 12) takes key names. 1.x ignores key names yet still exits 0, so
// the paste would vanish unnoticed: ask which one is installed. Only 1.x
// names its YDOTOOL_SOCKET in the help, which neither needs a daemon for.
func ydotoolKey(chord string) ([]string, error) {
	help, _ := run(time.Second, "ydotool", "help")
	if !bytes.Contains(help, []byte("YDOTOOL_SOCKET")) {
		return []string{"key", chord}, nil
	}
	return evdevKeys(chord)
}

// evdevCodes are the Linux input keycodes (linux/input-event-codes.h) of
// every key Tacita sends.
var evdevCodes = map[string]int{"ctrl": 29, "shift": 42, "enter": 28, "insert": 110, "v": 47}

// evdevChord maps chord to evdev keycodes in press order.
func evdevChord(chord string) ([]int, error) {
	parts := strings.Split(strings.ToLower(chord), "+")
	codes := make([]int, len(parts))
	for i, p := range parts {
		code, ok := evdevCodes[p]
		if !ok {
			return nil, fmt.Errorf("no keycode for %q", p)
		}
		codes[i] = code
	}
	return codes, nil
}

// evdevKeys presses chord's keys in order and releases them in reverse, as
// ydotool 1.x KEYCODE:STATE arguments.
func evdevKeys(chord string) ([]string, error) {
	codes, err := evdevChord(chord)
	if err != nil {
		return nil, err
	}
	args := make([]string, 1, 1+2*len(codes))
	args[0] = "key"
	for _, c := range codes {
		args = append(args, fmt.Sprintf("%d:1", c))
	}
	for i := len(codes) - 1; i >= 0; i-- {
		args = append(args, fmt.Sprintf("%d:0", codes[i]))
	}
	return args, nil
}

// ---- hotkeys (GlobalShortcuts portal, else GNOME custom keybindings) ----

// HotkeysNeedRegistration reports whether the GlobalShortcuts portal can
// bind Tacita's shortcuts. Without it GNOME gets custom keybindings from
// Settings and other desktops bind `tacita ctl` commands themselves.
func HotkeysNeedRegistration() bool { return portalShortcuts.usable() }

// SetEscapeHotkey is unsupported: Wayland gives apps no transient global
// grab, so the Cancel shortcut stands in for Escape.
func SetEscapeHotkey(bool) error { return ErrUnsupported }

// RegisterHotkeys binds the shortcuts through the GlobalShortcuts portal.
// It returns once the desktop has answered or after a short wait when the
// desktop asks the user to confirm new shortcuts; PortalShortcuts and
// WatchShortcuts report the outcome.
func RegisterHotkeys(keys config.ParsedHotkeys, handler func(HotkeyAction, bool)) error {
	if !portalShortcuts.usable() {
		return ErrUnsupported
	}
	return portalShortcuts.register(keys, handler, true)
}

// FnEvent is an fn key transition (unsupported on Linux).
type FnEvent int

const (
	FnReleased FnEvent = 0
	FnPressed  FnEvent = 1
	FnChord    FnEvent = 2
)

// StartFnMonitor is unsupported on Linux: the fn key never reaches apps.
func StartFnMonitor(func(FnEvent)) {}

// StopFnMonitor is a no-op on Linux.
func StopFnMonitor() {}

// FnKeyAction is unknown on Linux.
func FnKeyAction() int { return -1 }

// FnSupported reports whether hold-fn dictation exists on this system.
const FnSupported = false

// UnregisterHotkeys closes the portal shortcut session, releasing its keys.
func UnregisterHotkeys() { portalShortcuts.unregister() }

const mediaKeys = "org.gnome.settings-daemon.plugins.media-keys"

const customKeybindings = "/org/gnome/settings-daemon/plugins/media-keys/custom-keybindings/"

var owned = map[HotkeyAction]struct{ path, name string }{
	ActionPush:      {customKeybindings + "tacita-ptt/", "Voice push-to-talk"},
	ActionToggle:    {customKeybindings + "tacita-toggle/", "Voice on/off"},
	ActionCancel:    {customKeybindings + "tacita-cancel/", "Voice cancel"},
	ActionPasteLast: {customKeybindings + "tacita-paste-last/", "Voice paste last"},
	ActionRaw:       {customKeybindings + "tacita-raw/", "Voice raw dictation"},
}

type actionKey struct {
	action HotkeyAction
	key    config.Hotkey
}

// actionKeys pairs every shortcut action with its key (zero when unbound).
func actionKeys(keys config.ParsedHotkeys) []actionKey {
	return []actionKey{{ActionPush, keys.Push}, {ActionToggle, keys.Toggle}, {ActionCancel, keys.Cancel},
		{ActionPasteLast, keys.PasteLast}, {ActionRaw, keys.Raw}}
}

// Gsettings runs gsettings (replaceable in tests).
var Gsettings = func(args ...string) (string, error) {
	out, err := run(10*time.Second, "gsettings", args...)
	return strings.TrimSpace(string(out)), err
}

func customPaths() ([]string, error) {
	raw, err := Gsettings("get", mediaKeys, "custom-keybindings")
	if err != nil {
		return nil, err
	}
	raw = strings.TrimPrefix(raw, "@as ")
	var paths []string
	if err := json.Unmarshal([]byte(strings.ReplaceAll(raw, "'", `"`)), &paths); err != nil {
		return nil, errors.New("unexpected GNOME custom-keybindings value")
	}
	return paths, nil
}

// gvariantString quotes s as a GVariant string literal; gsettings parses
// values as GVariant text, so a bare value starting with a quote (the shell-
// quoted command) is rejected.
func gvariantString(s string) string {
	return "'" + strings.NewReplacer(`\`, `\\`, `'`, `\'`).Replace(s) + "'"
}

func setKeybinding(action HotkeyAction, binding, command string) error {
	entry := owned[action]
	paths, err := customPaths()
	if err != nil {
		return err
	}
	schema := mediaKeys + ".custom-keybinding:" + entry.path
	// Complete the entry before listing it so GNOME never sees half of it.
	for _, kv := range [][2]string{{"name", entry.name}, {"binding", binding}, {"command", command}} {
		if _, err := Gsettings("set", schema, kv[0], gvariantString(kv[1])); err != nil {
			return err
		}
	}
	for _, p := range paths {
		if p == entry.path {
			return nil
		}
	}
	list, _ := json.Marshal(append(paths, entry.path))
	_, err = Gsettings("set", mediaKeys, "custom-keybindings", string(list))
	return err
}

// ApplyGNOMEShortcuts registers tacita's bound shortcuts and unregisters
// its unbound optional ones, leaving every other custom keybinding untouched.
func ApplyGNOMEShortcuts(keys config.ParsedHotkeys, executable string) error {
	var unbound []HotkeyAction
	for _, item := range actionKeys(keys) {
		if !item.key.Bound() {
			unbound = append(unbound, item.action)
			continue
		}
		command := fmt.Sprintf("'%s' ctl %s", strings.ReplaceAll(executable, "'", `'\''`), item.action)
		if err := setKeybinding(item.action, item.key.GNOME(), command); err != nil {
			return fmt.Errorf("GNOME shortcut %s: %w", item.action, err)
		}
	}
	return removeKeybindings(unbound...)
}

// RemoveGNOMEShortcuts unregisters only tacita's keybindings.
func RemoveGNOMEShortcuts() error {
	all := make([]HotkeyAction, 0, len(owned))
	for a := range owned {
		all = append(all, a)
	}
	return removeKeybindings(all...)
}

// removeKeybindings drops the given tacita entries from GNOME's list.
func removeKeybindings(actions ...HotkeyAction) error {
	if len(actions) == 0 {
		return nil
	}
	paths, err := customPaths()
	if err != nil {
		return err
	}
	var keep []string
	for _, p := range paths {
		mine := false
		for _, a := range actions {
			mine = mine || p == owned[a].path
		}
		if !mine {
			keep = append(keep, p)
		}
	}
	if len(keep) == len(paths) {
		return nil
	}
	if keep == nil {
		keep = []string{}
	}
	list, _ := json.Marshal(keep)
	_, err = Gsettings("set", mediaKeys, "custom-keybindings", string(list))
	return err
}

// ---- sounds ----

var (
	soundMu    sync.Mutex
	soundFiles = map[string]string{}
)

// RegisterSound caches a WAV for Play.
func RegisterSound(name string, wav []byte) {
	dir := filepath.Join(paths.CacheDir(), "cues")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return
	}
	path := filepath.Join(dir, name+".wav")
	if err := os.WriteFile(path, wav, 0o600); err != nil {
		return
	}
	soundMu.Lock()
	soundFiles[name] = path
	soundMu.Unlock()
}

// PlaySound plays a cached cue with the first available player.
func PlaySound(name string) {
	soundMu.Lock()
	path := soundFiles[name]
	soundMu.Unlock()
	if path == "" {
		return
	}
	go func() {
		for _, argv := range [][]string{{"pw-play", path}, {"paplay", path}, {"aplay", "-q", path}} {
			if _, err := exec.LookPath(argv[0]); err != nil {
				continue
			}
			if _, err := run(5*time.Second, argv[0], argv[1:]...); err == nil {
				return
			}
		}
	}()
}

// ---- permissions / dependencies ----

func have(bin string) bool {
	_, err := exec.LookPath(bin)
	return err == nil
}

func focusBridgeActive() bool {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return false
	}
	defer conn.Close()
	var owner string
	return conn.BusObject().Call("org.freedesktop.DBus.GetNameOwner", 0, focusBus).Store(&owner) == nil
}

// presence is the permission state of an installable dependency.
func presence(ok bool) string {
	if ok {
		return "granted"
	}
	return "missing"
}

// Permissions reports what the current desktop needs for pasting.
func Permissions() []Permission {
	kind := Desktop()
	return []Permission{
		{ID: "clipboard", Title: "Clipboard (wl-clipboard)", Required: true, State: presence(have("wl-copy") && have("wl-paste")),
			Detail: "Moves finished text to the clipboard for pasting.", Action: "install"},
		keysPermission(kind),
		focusPermission(kind),
	}
}

const ydotoolNote = " ydotool also works when you are in the input group (which lets it read every keyboard); version 1.x needs ydotoold running."

func keysPermission(kind string) Permission {
	p := Permission{ID: "keys", Required: true, Action: "install"}
	switch {
	case kind == "x11":
		p.Title, p.State = "Key sender (xdotool)", presence(have("xdotool") || have("ydotool"))
		p.Detail = "Sends the paste shortcut to the focused app."
	case wlroots(kind):
		p.Title, p.State = "Key sender (wtype)", presence(have("wtype") || have("ydotool"))
		p.Detail = "Sends the paste shortcut through the compositor's virtual keyboard. Install the wtype package."
	case (kind == "gnome" || kind == "kde") && remoteDesktopAvailable():
		p.Title = "Keyboard control"
		if loadRestoreToken() != "" {
			p.State, p.Action = "granted", ""
			p.Detail = "Tacita presses the paste shortcut through the desktop's remote desktop permission."
			if kind == "gnome" {
				p.Detail += " The top bar shows a sharing icon for a few seconds after each paste."
			}
			break
		}
		p.State, p.Action = "prompt", "request"
		p.Detail = "Lets Tacita press the paste shortcut for you. The desktop asks once — it calls this remote " +
			"desktop or remote interaction; Tacita only uses the keyboard — and remembers your answer."
		if have("ydotool") {
			p.Required = false
			p.Detail += " Until then Tacita uses ydotool."
		}
	default:
		p.Title, p.State = "Key sender (ydotool)", presence(have("ydotool"))
		p.Detail = "Sends the paste shortcut to the focused app." + ydotoolNote
	}
	return p
}

// focusPermission describes how the desktop reveals the focused window,
// which lets Tacita verify the paste target and press the spoken Enter.
func focusPermission(kind string) Permission {
	const why = "Verifies the target window before pasting and allows the spoken end phrase to press Enter."
	p := Permission{ID: "focus", Title: "Window check", Detail: why}
	switch kind {
	case "gnome":
		p.Title = "GNOME focus bridge"
		p.Detail = why + " Enable with: gnome-extensions enable gnome_focus@tacita"
		p.State = "optional"
		if focusBridgeActive() {
			p.State = "granted"
		}
	case "x11":
		p.Title, p.State, p.Action = "Window check (xdotool, xprop)", presence(have("xdotool") && have("xprop")), "install"
	case "hyprland", "sway", "niri":
		tool := map[string]string{"hyprland": "hyprctl", "sway": "swaymsg", "niri": "niri"}[kind]
		p.Title, p.State = "Window check ("+tool+")", presence(have(tool))
	default:
		p.State = "optional"
		p.Detail = "This desktop doesn't tell apps which window has focus, so Tacita pastes without " +
			"verifying the target and the spoken end phrase doesn't press Enter."
	}
	return p
}

// RequestPermission asks for keyboard control through the RemoteDesktop
// portal; the desktop shows its own dialog. Other dependencies are
// installed by the user.
func RequestPermission(id string) error {
	if kind := Desktop(); id != "keys" || (kind != "gnome" && kind != "kde") {
		return ErrUnsupported
	}
	return portalKeys.requestKeyboard()
}

// OpenPermissionSettings is unsupported on Linux.
func OpenPermissionSettings(string) error { return ErrUnsupported }

// ---- files and login item ----

// Reveal opens the folder containing path.
func Reveal(path string) error {
	return exec.Command("xdg-open", filepath.Dir(path)).Start()
}

// OpenPath opens path with its default app.
func OpenPath(path string) error { return exec.Command("xdg-open", path).Start() }

// OpenURL opens a URL in the default browser.
func OpenURL(url string) error { return exec.Command("xdg-open", url).Start() }

// LoginItem reports (supported, enabled, needs approval) for the systemd unit.
func LoginItem() (bool, bool, bool) {
	if !have("systemctl") {
		return false, false, false
	}
	if _, err := run(3*time.Second, "systemctl", "--user", "cat", "tacita.service"); err != nil {
		return false, false, false
	}
	_, err := run(3*time.Second, "systemctl", "--user", "is-enabled", "--quiet", "tacita.service")
	return true, err == nil, false
}

// SetLoginItem enables or disables the systemd user unit.
func SetLoginItem(enabled bool) error {
	verb := "disable"
	if enabled {
		verb = "enable"
	}
	_, err := run(10*time.Second, "systemctl", "--user", verb, "tacita.service")
	return err
}
