package platform

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestSessionEnvClearsMissingDisplayVarsAndQuotes(t *testing.T) {
	env := map[string]string{
		"WAYLAND_DISPLAY":     "wayland-1",
		"XDG_CURRENT_DESKTOP": "Hyprland",
		"XCURSOR_THEME":       `odd "theme" $HOME \ ` + "`x`",
		"LANG":                "de_DE.UTF-8",
		"LC_TIME":             "bad\nvalue",
		"SWAYSOCK":            "/run/a\nb",
	}
	got := string(sessionEnv(func(k string) (string, bool) { v, ok := env[k]; return v, ok }))
	lines := strings.Split(strings.TrimSuffix(got, "\n"), "\n")
	if !strings.HasPrefix(lines[0], "#") {
		t.Fatalf("no header comment: %q", lines[0])
	}
	want := []string{
		`WAYLAND_DISPLAY="wayland-1"`,
		`DISPLAY=""`,
		`XAUTHORITY=""`,
		`XDG_SESSION_TYPE=""`,
		`XDG_CURRENT_DESKTOP="Hyprland"`,
		`XDG_SESSION_DESKTOP=""`,
		`DESKTOP_SESSION=""`,
		`HYPRLAND_INSTANCE_SIGNATURE=""`,
		`SWAYSOCK=""`,
		`NIRI_SOCKET=""`,
		`XCURSOR_THEME="odd \"theme\" \$HOME \\ ` + "\\`x\\`\"",
		`LANG="de_DE.UTF-8"`,
	}
	if !reflect.DeepEqual(lines[1:], want) {
		t.Fatalf("session.env:\n%s\nwant:\n%s", strings.Join(lines[1:], "\n"), strings.Join(want, "\n"))
	}
}

func TestSessionEnvLeavesTheManagersCookieWhenTheCallerHasADisplayButNoCookie(t *testing.T) {
	env := map[string]string{"WAYLAND_DISPLAY": "wayland-0", "DISPLAY": ":0"}
	got := string(sessionEnv(func(k string) (string, bool) { v, ok := env[k]; return v, ok }))
	if strings.Contains(got, "XAUTHORITY") {
		t.Fatalf("XAUTHORITY written without a cookie to pass on:\n%s", got)
	}
	env["XAUTHORITY"] = "/run/user/1000/.mutter-Xwaylandauth.X"
	got = string(sessionEnv(func(k string) (string, bool) { v, ok := env[k]; return v, ok }))
	if !strings.Contains(got, `XAUTHORITY="/run/user/1000/.mutter-Xwaylandauth.X"`) {
		t.Fatalf("caller's cookie not passed on:\n%s", got)
	}
}

// runtimeDir lays out sockets as plain files, oldest first; live names the
// ones a server answers on.
func runtimeDir(t *testing.T, names []string, live ...string) (string, sessionFS) {
	t.Helper()
	rt := t.TempDir()
	start := time.Now().Add(-time.Hour)
	for i, n := range names {
		p := filepath.Join(rt, n)
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		at := start.Add(time.Duration(i) * time.Minute)
		if err := os.Chtimes(p, at, at); err != nil {
			t.Fatal(err)
		}
	}
	answering := map[string]bool{}
	for _, n := range live {
		answering[filepath.Join(rt, n)] = true
	}
	fsys := hostFS
	fsys.live = func(s string) bool { return answering[s] }
	return rt, fsys
}

func TestSessionRepairs(t *testing.T) {
	// Oldest first: wayland-0 is the newest socket but dead.
	names := []string{"wayland-2", "wayland-1", "wayland-1.lock", "wayland-0",
		"hypr/old/.socket.sock", "hypr/new/.socket.sock", "sway-ipc.1000.7.sock", "niri.wayland-1.9.sock", "xauth"}
	rt, fsys := runtimeDir(t, names, "wayland-2", "wayland-1", "wayland-1.lock", "hypr/old/.socket.sock", "hypr/new/.socket.sock")
	tests := []struct {
		name string
		env  map[string]string
		want []envChange
	}{
		{"unset wayland adopts newest live", map[string]string{"XDG_SESSION_TYPE": "wayland"},
			[]envChange{{"WAYLAND_DISPLAY", "wayland-1", "was unset"}, {"HYPRLAND_INSTANCE_SIGNATURE", "new", "was unset"}}},
		{"dead wayland replaced, session type set", map[string]string{"WAYLAND_DISPLAY": "wayland-0", "HYPRLAND_INSTANCE_SIGNATURE": "old"},
			[]envChange{{"WAYLAND_DISPLAY", "wayland-1", "wayland-0 is not answering"}, {"XDG_SESSION_TYPE", "wayland", "the display is Wayland"}}},
		{"live values kept", map[string]string{"WAYLAND_DISPLAY": filepath.Join(rt, "wayland-2"), "XDG_SESSION_TYPE": "wayland", "HYPRLAND_INSTANCE_SIGNATURE": "old", "XAUTHORITY": filepath.Join(rt, "xauth")},
			nil},
		{"x11 session never adopts wayland", map[string]string{"XDG_SESSION_TYPE": "x11", "HYPRLAND_INSTANCE_SIGNATURE": "new", "XAUTHORITY": filepath.Join(rt, "gone")},
			[]envChange{{"XAUTHORITY", "", filepath.Join(rt, "gone") + " is gone"}}},
		{"dead compositor sockets dropped", map[string]string{"XDG_SESSION_TYPE": "x11", "HYPRLAND_INSTANCE_SIGNATURE": "new",
			"SWAYSOCK": filepath.Join(rt, "sway-ipc.1000.7.sock"), "NIRI_SOCKET": filepath.Join(rt, "niri.wayland-1.9.sock")},
			[]envChange{{"SWAYSOCK", "", filepath.Join(rt, "sway-ipc.1000.7.sock") + " is not answering"},
				{"NIRI_SOCKET", "", filepath.Join(rt, "niri.wayland-1.9.sock") + " is not answering"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.env["XDG_RUNTIME_DIR"] = rt
			got := sessionRepairs(func(k string) string { return tt.env[k] }, fsys)
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %+v\nwant %+v", got, tt.want)
			}
		})
	}
	if got := sessionRepairs(func(string) string { return "" }, fsys); got != nil {
		t.Fatalf("without XDG_RUNTIME_DIR: %+v", got)
	}
}

func TestSessionRepairsDropDeadWaylandWithoutReplacement(t *testing.T) {
	rt, fsys := runtimeDir(t, []string{"wayland-0"})
	env := map[string]string{"XDG_RUNTIME_DIR": rt, "WAYLAND_DISPLAY": "wayland-0", "XDG_SESSION_TYPE": "wayland"}
	got := sessionRepairs(func(k string) string { return env[k] }, fsys)
	want := []envChange{{"WAYLAND_DISPLAY", "", "wayland-0 is not answering"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestSameSessionComparesRepairedDisplays(t *testing.T) {
	rt, fsys := runtimeDir(t, []string{"wayland-0", "wayland-1", "hypr/a/.socket.sock"}, "wayland-0", "wayland-1", "hypr/a/.socket.sock")
	env := func(kv ...string) func(string) string {
		return environLookup(append([]string{"XDG_RUNTIME_DIR=" + rt}, kv...))
	}
	caller := env("WAYLAND_DISPLAY=wayland-1", "HYPRLAND_INSTANCE_SIGNATURE=a", "DISPLAY=:1")
	// A unit started without session variables adopts the newest display.
	if !sameSession(caller, env("DISPLAY=:1"), fsys) {
		t.Fatal("repaired unit environment should match the caller")
	}
	if !sameSession(caller, env("WAYLAND_DISPLAY="+filepath.Join(rt, "wayland-1"), "HYPRLAND_INSTANCE_SIGNATURE=a", "DISPLAY=:1"), fsys) {
		t.Fatal("absolute and relative WAYLAND_DISPLAY should match")
	}
	if sameSession(caller, env("WAYLAND_DISPLAY=wayland-0", "HYPRLAND_INSTANCE_SIGNATURE=a", "DISPLAY=:1"), fsys) {
		t.Fatal("different Wayland displays should differ")
	}
	if sameSession(caller, env("WAYLAND_DISPLAY=wayland-1", "HYPRLAND_INSTANCE_SIGNATURE=a", "DISPLAY=:0"), fsys) {
		t.Fatal("different X displays should differ")
	}
}
