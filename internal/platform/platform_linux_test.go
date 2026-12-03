//go:build linux

package platform

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gitlab.com/integral-inference/tacita/internal/config"
)

// desktop isolates a test on a fake desktop: PATH holds only the tools
// the test adds, no portal grant is stored and no sender is remembered.
func desktop(t *testing.T, sessionType, current string) (bin string) {
	t.Helper()
	bin = t.TempDir()
	t.Setenv("PATH", bin)
	t.Setenv("XDG_SESSION_TYPE", sessionType)
	t.Setenv("XDG_CURRENT_DESKTOP", current)
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	for _, v := range []string{"WAYLAND_DISPLAY", "HYPRLAND_INSTANCE_SIGNATURE", "SWAYSOCK", "NIRI_SOCKET"} {
		t.Setenv(v, "")
	}
	senderMu.Lock()
	lastSender = ""
	senderMu.Unlock()
	return bin
}

// fakeTool puts a tool on PATH that runs body and logs its arguments.
func fakeTool(t *testing.T, bin, name, body string) (logPath string) {
	t.Helper()
	logPath = filepath.Join(bin, name+".log")
	script := "#!/bin/sh\nif [ \"$1\" != help ]; then printf '%s\\n' \"$*\" >> " + logPath + "; fi\n" + body + "\n"
	if err := os.WriteFile(filepath.Join(bin, name), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return logPath
}

func sentKeys(t *testing.T, logPath string) string {
	t.Helper()
	b, err := os.ReadFile(logPath)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(b))
}

// A paste's restore must give back the clipboard byte for byte. wl-paste
// appends a newline to text unless told not to, so each paste once grew the
// clipboard by a line until it was a stack of blank lines.
func TestRestoreReturnsClipboardUnchanged(t *testing.T) {
	bin := desktop(t, "wayland", "GNOME")
	t.Setenv("PATH", bin+":/usr/bin:/bin")
	clip := filepath.Join(bin, "clipboard")
	fakeTool(t, bin, "wl-paste", `case "$1" in
--list-types) echo text/plain ;;
-n|--no-newline) cat `+clip+` ;;
*) cat `+clip+`; echo ;;
esac`)
	fakeTool(t, bin, "wl-copy", "cat > "+clip)
	for _, before := range []string{"one line", "ends in a newline\n", ""} {
		if err := os.WriteFile(clip, []byte(before), 0o600); err != nil {
			t.Fatal(err)
		}
		b := linuxBackend{}
		for range 3 {
			saved, err := b.Save()
			if err != nil {
				t.Fatal(err)
			}
			const transcript = "dictated"
			if err := os.WriteFile(clip, []byte(transcript), 0o600); err != nil {
				t.Fatal(err)
			}
			b.Restore(saved, transcript)
		}
		got, err := os.ReadFile(clip)
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != before {
			t.Fatalf("clipboard %q after three pastes, want %q", got, before)
		}
	}
}

func TestYdotool1SendsKeycodes(t *testing.T) {
	bin := desktop(t, "wayland", "GNOME")
	// ydotool 1.x: help on stdout, exit 0; key takes KEYCODE:STATE.
	logPath := fakeTool(t, bin, "ydotool", "if [ \"$1\" = help ]; then echo 'Usage: ydotool <cmd> <args>'; echo 'Use environment variable YDOTOOL_SOCKET to specify daemon socket.'; fi")
	for _, chord := range []string{"ctrl+shift+v", "shift+Insert", "ctrl+enter"} {
		if err := sendKey(chord); err != nil {
			t.Fatalf("sendKey(%q): %v", chord, err)
		}
	}
	want := "key 29:1 42:1 47:1 47:0 42:0 29:0\nkey 42:1 110:1 110:0 42:0\nkey 29:1 28:1 28:0 29:0"
	if got := sentKeys(t, logPath); got != want {
		t.Fatalf("sent\n%s\nwant\n%s", got, want)
	}
}

func TestYdotool01SendsKeyNames(t *testing.T) {
	bin := desktop(t, "wayland", "GNOME")
	// ydotool 0.1.x: help on stderr, exit 1; key takes names like ctrl+v.
	logPath := fakeTool(t, bin, "ydotool", "if [ \"$1\" = help ]; then echo 'Usage: ydotool <cmd> <args>' >&2; exit 1; fi")
	if err := sendKey("ctrl+v"); err != nil {
		t.Fatal(err)
	}
	if got := sentKeys(t, logPath); got != "key ctrl+v" {
		t.Fatalf("sent %q, want key ctrl+v", got)
	}
}

func TestUnknownKeyIsNeverSentAsKeycodeZero(t *testing.T) {
	if _, err := evdevKeys("ctrl+q"); err == nil {
		t.Fatal("evdevKeys accepted a key without a keycode")
	}
}

func TestWtypeHoldsModifiersAroundTheKey(t *testing.T) {
	bin := desktop(t, "wayland", "sway")
	t.Setenv("SWAYSOCK", "/run/user/1000/sway-ipc.sock")
	wtype := fakeTool(t, bin, "wtype", "")
	ydotool := fakeTool(t, bin, "ydotool", "")
	for _, chord := range []string{"ctrl+shift+v", "shift+Insert", "enter"} {
		if err := sendKey(chord); err != nil {
			t.Fatalf("sendKey(%q): %v", chord, err)
		}
	}
	want := "-M ctrl -M shift -k v -m shift -m ctrl\n-M shift -k Insert -m shift\n-k Return"
	if got := sentKeys(t, wtype); got != want {
		t.Fatalf("wtype got\n%s\nwant\n%s", got, want)
	}
	if got := sentKeys(t, ydotool); got != "" {
		t.Fatalf("ydotool ran although wtype worked: %q", got)
	}
}

func TestFailingWtypeIsSkippedAfterAnotherSenderWorks(t *testing.T) {
	// GNOME has no virtual-keyboard protocol: wtype fails, no portal grant
	// is stored, ydotool works and is tried first from then on.
	bin := desktop(t, "wayland", "ubuntu:GNOME")
	wtype := fakeTool(t, bin, "wtype", "echo 'Compositor does not support the virtual keyboard protocol' >&2; exit 1")
	ydotool := fakeTool(t, bin, "ydotool", "")
	for range 3 {
		if err := sendKey("ctrl+v"); err != nil {
			t.Fatal(err)
		}
	}
	if got := sentKeys(t, wtype); got != "-M ctrl -k v -m ctrl" {
		t.Fatalf("wtype ran %q, want exactly one attempt", got)
	}
	if got := strings.Count(sentKeys(t, ydotool), "\n") + 1; got != 3 {
		t.Fatalf("ydotool sent %d chords, want 3", got)
	}
}

func TestX11UsesXdotoolNotWtype(t *testing.T) {
	bin := desktop(t, "x11", "XFCE")
	wtype := fakeTool(t, bin, "wtype", "")
	xdotool := fakeTool(t, bin, "xdotool", "")
	if err := sendKey("ctrl+v"); err != nil {
		t.Fatal(err)
	}
	if sentKeys(t, xdotool) != "key ctrl+v" || sentKeys(t, wtype) != "" {
		t.Fatalf("xdotool %q, wtype %q", sentKeys(t, xdotool), sentKeys(t, wtype))
	}
}

func TestNoSenderNamesEveryFailure(t *testing.T) {
	desktop(t, "wayland", "KDE")
	err := sendKey("ctrl+v")
	if err == nil {
		t.Fatal("sendKey succeeded without any sender")
	}
	for _, want := range []string{"wtype: not installed", "portal: not allowed yet", "ydotool: not installed"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q lacks %q", err, want)
		}
	}
}

// fakeGsettings keeps GNOME's custom keybinding list in memory.
func fakeGsettings(t *testing.T, list string) (state map[string]string) {
	t.Helper()
	state = map[string]string{"custom-keybindings": list}
	orig := Gsettings
	Gsettings = func(args ...string) (string, error) {
		switch {
		case args[0] == "get":
			return state[args[2]], nil
		case args[1] == mediaKeys:
			state[args[2]] = args[3]
		default:
			state[strings.TrimPrefix(args[1], mediaKeys+".custom-keybinding:")+args[2]] = args[3]
		}
		return "", nil
	}
	t.Cleanup(func() { Gsettings = orig })
	return state
}

func TestGNOMEShortcutsFollowOptionalBindings(t *testing.T) {
	other := "/org/gnome/settings-daemon/plugins/media-keys/custom-keybindings/custom0/"
	state := fakeGsettings(t, "['"+other+"', '"+owned[ActionRaw].path+"']")
	keys, err := config.Hotkeys{Push: "ctrl+alt+space", Toggle: "ctrl+alt+t", Cancel: "ctrl+alt+x", PasteLast: "ctrl+alt+v"}.Parse()
	if err != nil {
		t.Fatal(err)
	}
	if err := ApplyGNOMEShortcuts(keys, "/opt/tacita's/tacita"); err != nil {
		t.Fatal(err)
	}
	list := state["custom-keybindings"]
	for _, a := range []HotkeyAction{ActionPush, ActionToggle, ActionCancel, ActionPasteLast} {
		if !strings.Contains(list, owned[a].path) {
			t.Errorf("%s missing from %s", a, list)
		}
	}
	if strings.Contains(list, owned[ActionRaw].path) || !strings.Contains(list, other) {
		t.Errorf("unbound raw kept or other entry lost: %s", list)
	}
	paste := owned[ActionPasteLast].path
	if got := state[paste+"binding"]; got != "'<Control><Alt>v'" {
		t.Errorf("paste-last binding %s", got)
	}
	if got := state[paste+"command"]; !strings.HasSuffix(got, ` ctl paste-last'`) {
		t.Errorf("paste-last command %s", got)
	}

	if err := RemoveGNOMEShortcuts(); err != nil {
		t.Fatal(err)
	}
	if got := state["custom-keybindings"]; got != `["`+other+`"]` {
		t.Errorf("after removal %s", got)
	}
}
