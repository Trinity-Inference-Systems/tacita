package platform

import (
	"errors"
	"fmt"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"gitlab.com/integral-inference/dictatr/internal/paths"
)

// sessionDisplayVars name the display server and desktop. session.env sets
// the ones the caller lacks to empty, so values an earlier session left in
// the systemd user manager cannot leak into this one.
var sessionDisplayVars = []string{
	"WAYLAND_DISPLAY", "DISPLAY", "XAUTHORITY", "XDG_SESSION_TYPE",
	"XDG_CURRENT_DESKTOP", "XDG_SESSION_DESKTOP", "DESKTOP_SESSION",
	"HYPRLAND_INSTANCE_SIGNATURE", "SWAYSOCK", "NIRI_SOCKET",
}

// sessionPreferenceVars reach session.env only when the caller sets them.
var sessionPreferenceVars = []string{
	"XCURSOR_THEME", "XCURSOR_SIZE",
	"GTK_IM_MODULE", "QT_IM_MODULE", "XMODIFIERS", "SDL_IM_MODULE", "GLFW_IM_MODULE", "INPUT_METHOD",
	"LANG", "LANGUAGE", "LC_ALL", "LC_CTYPE", "LC_NUMERIC", "LC_TIME", "LC_COLLATE", "LC_MONETARY",
	"LC_MESSAGES", "LC_PAPER", "LC_NAME", "LC_ADDRESS", "LC_TELEPHONE", "LC_MEASUREMENT",
	"LC_IDENTIFICATION",
}

// SessionEnvFile is where `dictatr start` leaves its session's variables
// for the systemd unit (EnvironmentFile=-%t/dictatr/session.env). The
// runtime directory is emptied at logout, so the file never outlives the
// session that wrote it.
func SessionEnvFile() string { return filepath.Join(paths.RuntimeDir(), "session.env") }

// WriteSessionEnv saves this process's session variables to SessionEnvFile,
// readable only by the user.
func WriteSessionEnv() error {
	dir := paths.RuntimeDir()
	if err := paths.PrivateDir(dir); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".session.env.*") // mode 0600
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err := f.Write(sessionEnv(os.LookupEnv)); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), SessionEnvFile())
}

// sessionEnv renders the caller's session variables in systemd's
// EnvironmentFile syntax.
func sessionEnv(lookup func(string) (string, bool)) []byte {
	var b strings.Builder
	b.WriteString("# Written by `dictatr start` for the systemd unit: the session to show Dictatr in.\n")
	usable := func(k string) (string, bool) {
		v, ok := lookup(k)
		if !ok || strings.ContainsAny(v, "\r\n") {
			return "", false
		}
		return v, true
	}
	for _, k := range sessionDisplayVars {
		v, _ := usable(k)
		if k == "XAUTHORITY" && v == "" {
			// The cookie only authenticates DISPLAY. A caller with a display
			// but no cookie (a shell that never inherited it) leaves the
			// manager's value, which the desktop keeps current; clearing it
			// would lock Dictatr out of XWayland.
			if d, _ := usable("DISPLAY"); d != "" {
				continue
			}
		}
		fmt.Fprintf(&b, "%s=%s\n", k, envQuote(v))
	}
	for _, k := range sessionPreferenceVars {
		if v, ok := usable(k); ok {
			fmt.Fprintf(&b, "%s=%s\n", k, envQuote(v))
		}
	}
	return []byte(b.String())
}

var envEscaper = strings.NewReplacer(`\`, `\\`, `"`, `\"`, "$", `\$`, "`", "\\`")

func envQuote(v string) string { return `"` + envEscaper.Replace(v) + `"` }

// sessionFS is what session repair reads; tests replace it.
type sessionFS struct {
	glob func(pattern string) ([]string, error)
	stat func(name string) (fs.FileInfo, error)
	live func(socket string) bool // a server accepts connections
}

var hostFS = sessionFS{glob: filepath.Glob, stat: os.Stat, live: func(socket string) bool {
	c, err := net.DialTimeout("unix", socket, 300*time.Millisecond)
	if err != nil {
		return false
	}
	c.Close()
	return true
}}

// sessionSocket is a variable that names a server socket in
// $XDG_RUNTIME_DIR.
type sessionSocket struct {
	key     string
	pattern string                         // the servers' sockets, under the runtime dir
	path    func(runtime, v string) string // the socket a value names
	value   func(socket string) string     // the value naming a socket
}

func socketPath(_, v string) string { return v }
func socketValue(s string) string   { return s }

var sessionSockets = []sessionSocket{
	{"WAYLAND_DISPLAY", "wayland-*", func(rt, v string) string {
		if filepath.IsAbs(v) {
			return v
		}
		return filepath.Join(rt, v)
	}, filepath.Base},
	{"HYPRLAND_INSTANCE_SIGNATURE", "hypr/*/.socket.sock", func(rt, v string) string {
		return filepath.Join(rt, "hypr", v, ".socket.sock")
	}, func(s string) string { return filepath.Base(filepath.Dir(s)) }},
	{"SWAYSOCK", "sway-ipc.*.sock", socketPath, socketValue},
	{"NIRI_SOCKET", "niri*.sock", socketPath, socketValue},
}

// envChange sets key to value, or unsets it when value is empty.
type envChange struct{ key, value, reason string }

// sessionRepairs lists the changes that point a process at the live
// session: socket variables that are unset or name a dead server adopt the
// newest live server of that kind (or are dropped when there is none), and
// an XAUTHORITY file that no longer exists is dropped. A session that says
// it is X11 never adopts a Wayland display.
func sessionRepairs(getenv func(string) string, fsys sessionFS) []envChange {
	rt := getenv("XDG_RUNTIME_DIR")
	if rt == "" {
		return nil
	}
	sessionType := getenv("XDG_SESSION_TYPE")
	var out []envChange
	wayland := false
	for _, s := range sessionSockets {
		isWayland := s.key == "WAYLAND_DISPLAY"
		if isWayland && sessionType == "x11" {
			continue
		}
		cur := getenv(s.key)
		if cur != "" && fsys.live(s.path(rt, cur)) {
			wayland = wayland || isWayland
			continue
		}
		next := ""
		if sock := newestLive(fsys, filepath.Join(rt, s.pattern)); sock != "" {
			next = s.value(sock)
		}
		if next == cur {
			continue
		}
		reason := "was unset"
		if cur != "" {
			reason = cur + " is not answering"
		}
		out = append(out, envChange{s.key, next, reason})
		wayland = wayland || isWayland && next != ""
	}
	if wayland && sessionType != "wayland" {
		out = append(out, envChange{"XDG_SESSION_TYPE", "wayland", "the display is Wayland"})
	}
	if xa := getenv("XAUTHORITY"); xa != "" {
		if _, err := fsys.stat(xa); errors.Is(err, fs.ErrNotExist) {
			out = append(out, envChange{"XAUTHORITY", "", xa + " is gone"})
		}
	}
	return out
}

// newestLive returns the most recently created socket matching pattern
// that a server answers on, or "".
func newestLive(fsys sessionFS, pattern string) string {
	matches, _ := fsys.glob(pattern)
	type candidate struct {
		path string
		made time.Time
	}
	var cs []candidate
	for _, m := range matches {
		if strings.HasSuffix(m, ".lock") {
			continue
		}
		if info, err := fsys.stat(m); err == nil {
			cs = append(cs, candidate{m, info.ModTime()})
		}
	}
	sort.Slice(cs, func(i, j int) bool {
		if !cs[i].made.Equal(cs[j].made) {
			return cs[i].made.After(cs[j].made)
		}
		return cs[i].path < cs[j].path
	})
	for _, c := range cs {
		if fsys.live(c.path) {
			return c.path
		}
	}
	return ""
}

// RepairSession points this process at the live desktop session before GTK
// reads its variables. A systemd user unit inherits the manager's
// environment, which can be incomplete (compositors such as Hyprland import
// nothing) or left over from an earlier session. Each change is logged.
func RepairSession(logf func(format string, args ...any)) {
	// session.env clears variables with empty values; toolkits and child
	// processes should see them unset.
	for _, k := range sessionDisplayVars {
		if v, ok := os.LookupEnv(k); ok && v == "" {
			os.Unsetenv(k)
		}
	}
	for _, c := range sessionRepairs(os.Getenv, hostFS) {
		if c.value == "" {
			os.Unsetenv(c.key)
			logf("session: dropped %s (%s)", c.key, c.reason)
			continue
		}
		os.Setenv(c.key, c.value)
		logf("session: adopted %s=%s (%s)", c.key, c.value, c.reason)
	}
}

// SameSession reports whether process pid, once repaired, shows windows on
// the same display as this process. It assumes so when pid's environment
// cannot be read.
func SameSession(pid int) bool {
	data, err := os.ReadFile(fmt.Sprintf("/proc/%d/environ", pid))
	if err != nil {
		return true
	}
	return sameSession(os.Getenv, environLookup(strings.Split(string(data), "\x00")), hostFS)
}

func environLookup(environ []string) func(string) string {
	env := map[string]string{}
	for _, kv := range environ {
		if k, v, ok := strings.Cut(kv, "="); ok {
			env[k] = v
		}
	}
	return func(k string) string { return env[k] }
}

func sameSession(a, b func(string) string, fsys sessionFS) bool {
	return sessionIdentity(a, fsys) == sessionIdentity(b, fsys)
}

// sessionIdentity names the display servers a repaired environment reaches.
func sessionIdentity(getenv func(string) string, fsys sessionFS) string {
	env := map[string]string{"DISPLAY": getenv("DISPLAY")}
	for _, s := range sessionSockets {
		env[s.key] = getenv(s.key)
	}
	for _, c := range sessionRepairs(getenv, fsys) {
		env[c.key] = c.value
	}
	rt := getenv("XDG_RUNTIME_DIR")
	id := "DISPLAY=" + env["DISPLAY"]
	for _, s := range sessionSockets {
		if v := env[s.key]; v != "" {
			id += "\n" + s.key + "=" + s.path(rt, v)
		}
	}
	return id
}
