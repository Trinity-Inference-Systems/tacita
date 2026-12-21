//go:build linux

package platform

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/godbus/dbus/v5"
)

func currentDesktops() []string {
	return strings.Split(strings.ToUpper(os.Getenv("XDG_CURRENT_DESKTOP")), ":")
}

// GNOMESession reports a GNOME session (Wayland or X11); both run GNOME's
// custom keybindings.
func GNOMESession() bool { return slices.Contains(currentDesktops(), "GNOME") }

// Desktop names the running desktop: gnome, kde, hyprland, sway, niri,
// wayland (another Wayland compositor) or x11.
func Desktop() string {
	switch os.Getenv("XDG_SESSION_TYPE") {
	case "wayland":
	case "x11":
		return "x11"
	default: // services started outside the login session may lack it
		if os.Getenv("WAYLAND_DISPLAY") == "" {
			return "x11"
		}
	}
	switch {
	case os.Getenv("HYPRLAND_INSTANCE_SIGNATURE") != "":
		return "hyprland"
	case os.Getenv("SWAYSOCK") != "":
		return "sway"
	case os.Getenv("NIRI_SOCKET") != "":
		return "niri"
	}
	switch d := currentDesktops(); {
	case slices.Contains(d, "GNOME"):
		return "gnome"
	case slices.Contains(d, "KDE"):
		return "kde"
	}
	return "wayland"
}

// wlroots reports a compositor that offers the virtual-keyboard protocol
// and tells clients which window has focus.
func wlroots(kind string) bool { return kind == "hyprland" || kind == "sway" || kind == "niri" }

func probeFocus() string {
	switch Desktop() {
	case "x11":
		return x11Focus()
	case "hyprland":
		return compositorFocus(parseHyprlandFocus, "hyprctl", "activewindow", "-j")
	case "sway":
		return compositorFocus(parseSwayFocus, "swaymsg", "-t", "get_tree", "-r")
	case "niri":
		return compositorFocus(parseNiriFocus, "niri", "msg", "--json", "focused-window")
	}
	return gnomeFocus()
}

// probeContextTitle returns the active window's human-readable title (best
// effort) for Words-on-Screen vocabulary boosting.
func probeContextTitle() string {
	switch Desktop() {
	case "x11":
		return x11Title()
	case "hyprland":
		return compositorFocus(parseHyprlandTitle, "hyprctl", "activewindow", "-j")
	case "sway":
		return compositorFocus(parseSwayTitle, "swaymsg", "-t", "get_tree", "-r")
	case "niri":
		return compositorFocus(parseNiriTitle, "niri", "msg", "--json", "focused-window")
	}
	return gnomeTitle()
}

func parseHyprlandTitle(out []byte) string {
	var w struct {
		Title string `json:"title"`
		Class string `json:"class"`
	}
	if json.Unmarshal(out, &w) != nil {
		return ""
	}
	return strings.TrimSpace(w.Title + " " + w.Class)
}

func parseSwayTitle(out []byte) string {
	var root struct {
		Name          string     `json:"name"`
		Type          string     `json:"type"`
		Focused       bool       `json:"focused"`
		Nodes         []swayNode `json:"nodes"`
		FloatingNodes []swayNode `json:"floating_nodes"`
	}
	if json.Unmarshal(out, &root) != nil {
		return ""
	}
	type namedNode struct {
		Name          string      `json:"name"`
		Type          string      `json:"type"`
		Focused       bool        `json:"focused"`
		Nodes         []namedNode `json:"nodes"`
		FloatingNodes []namedNode `json:"floating_nodes"`
	}
	var tree namedNode
	if json.Unmarshal(out, &tree) != nil {
		return ""
	}
	var find func(n *namedNode) string
	find = func(n *namedNode) string {
		if n.Focused {
			if n.Type == "con" || n.Type == "floating_con" {
				return strings.TrimSpace(n.Name)
			}
			return ""
		}
		for _, kids := range [][]namedNode{n.Nodes, n.FloatingNodes} {
			for i := range kids {
				if t := find(&kids[i]); t != "" {
					return t
				}
			}
		}
		return ""
	}
	return find(&tree)
}

func parseNiriTitle(out []byte) string {
	var w *struct {
		Title string `json:"title"`
		AppID string `json:"app_id"`
	}
	if json.Unmarshal(out, &w) != nil || w == nil {
		return ""
	}
	return strings.TrimSpace(w.Title + " " + w.AppID)
}

func gnomeTitle() string {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return ""
	}
	defer conn.Close()
	bus := conn.BusObject()
	var owner string
	if bus.Call("org.freedesktop.DBus.GetNameOwner", 0, focusBus).Store(&owner) != nil {
		return ""
	}
	var pid uint32
	if bus.Call("org.freedesktop.DBus.GetConnectionUnixProcessID", 0, owner).Store(&pid) != nil {
		return ""
	}
	exe, err := os.Readlink(fmt.Sprintf("/proc/%d/exe", pid))
	if err != nil || filepath.Base(exe) != "gnome-shell" {
		return ""
	}
	var app, title, identity string
	call := conn.Object(owner, focusPath).Call(focusBus+".GetFocusedWindow", 0)
	if call.Err != nil || call.Store(&app, &title, &identity) != nil {
		return ""
	}
	return strings.TrimSpace(title + " " + app)
}

func x11Title() string {
	out, err := run(time.Second, "xdotool", "getactivewindow", "getwindowname")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func compositorFocus(parse func([]byte) string, name string, args ...string) string {
	out, err := run(time.Second, name, args...)
	if err != nil {
		return ""
	}
	return parse(out)
}

// parseHyprlandFocus reads `hyprctl activewindow -j`; with no focused
// window Hyprland prints {} or a message.
func parseHyprlandFocus(out []byte) string {
	var w struct {
		Address string `json:"address"`
		Class   string `json:"class"`
	}
	if json.Unmarshal(out, &w) != nil || w.Class == "" || w.Address == "" {
		return ""
	}
	return w.Class + "|hyprland:" + w.Address
}

type swayNode struct {
	ID               int64      `json:"id"`
	Type             string     `json:"type"`
	Focused          bool       `json:"focused"`
	AppID            *string    `json:"app_id"`
	Nodes            []swayNode `json:"nodes"`
	FloatingNodes    []swayNode `json:"floating_nodes"`
	WindowProperties *struct {
		Class string `json:"class"`
	} `json:"window_properties"`
}

// parseSwayFocus finds the focused window in `swaymsg -t get_tree -r`:
// app_id for Wayland clients, the X11 class for Xwayland ones. A focused
// workspace or output (an empty desktop) is not a window.
func parseSwayFocus(out []byte) string {
	var root swayNode
	if json.Unmarshal(out, &root) != nil {
		return ""
	}
	var find func(n *swayNode) string
	find = func(n *swayNode) string {
		if n.Focused {
			if n.Type != "con" && n.Type != "floating_con" {
				return ""
			}
			app := ""
			if n.AppID != nil {
				app = *n.AppID
			}
			if app == "" && n.WindowProperties != nil {
				app = n.WindowProperties.Class
			}
			if app == "" {
				return ""
			}
			return fmt.Sprintf("%s|sway:%d", app, n.ID)
		}
		for _, kids := range [][]swayNode{n.Nodes, n.FloatingNodes} {
			for i := range kids {
				if f := find(&kids[i]); f != "" {
					return f
				}
			}
		}
		return ""
	}
	return find(&root)
}

// parseNiriFocus reads `niri msg --json focused-window` (null when no
// window has focus).
func parseNiriFocus(out []byte) string {
	var w *struct {
		ID    int64  `json:"id"`
		AppID string `json:"app_id"`
	}
	if json.Unmarshal(out, &w) != nil || w == nil || w.AppID == "" {
		return ""
	}
	return fmt.Sprintf("%s|niri:%d", w.AppID, w.ID)
}

// gnomeFocus asks the optional GNOME Shell extension for the compositor's
// focused window, trusting only a reply from the running gnome-shell.
func gnomeFocus() string {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return ""
	}
	defer conn.Close()
	bus := conn.BusObject()
	var owner string
	if bus.Call("org.freedesktop.DBus.GetNameOwner", 0, focusBus).Store(&owner) != nil {
		return ""
	}
	var pid uint32
	if bus.Call("org.freedesktop.DBus.GetConnectionUnixProcessID", 0, owner).Store(&pid) != nil {
		return ""
	}
	exe, err := os.Readlink(fmt.Sprintf("/proc/%d/exe", pid))
	if err != nil || filepath.Base(exe) != "gnome-shell" {
		return ""
	}
	var app, title, identity string
	call := conn.Object(owner, focusPath).Call(focusBus+".GetFocusedWindow", 0)
	if call.Err != nil || call.Store(&app, &title, &identity) != nil || app == "" || identity == "" {
		return ""
	}
	return app + "|gnome:" + identity
}

// x11Focus tags the X11 keyboard focus with its WM_CLASS.
func x11Focus() string {
	out, err := exec.Command("xdotool", "getwindowfocus").Output()
	if err != nil {
		return ""
	}
	xid := strings.TrimSpace(string(out))
	if xid == "" {
		return ""
	}
	class, err := exec.Command("xprop", "-id", xid, "WM_CLASS").Output()
	if err != nil {
		return ""
	}
	app := ""
	if _, rest, ok := strings.Cut(string(class), "="); ok {
		parts := strings.Split(rest, ",")
		app = strings.Trim(strings.TrimSpace(parts[len(parts)-1]), `"`)
	}
	if app == "" {
		return ""
	}
	return app + "|x11:" + xid
}
