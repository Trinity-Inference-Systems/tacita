//go:build linux

package platform

import (
	"strings"
	"testing"

	"gitlab.com/integral-inference/dictatr/internal/insert"
)

// swayTree is `swaymsg -t get_tree -r` from headless Sway 1.12 with foot
// focused, trimmed to the fields Dictatr reads.
const swayTree = `{"id":1,"type":"root","nodes":[{"id":2147483647,"type":"output","nodes":[{"id":2147483646,"type":"workspace","nodes":[],"window":null,"name":"__i3_scratch","focused":false,"floating_nodes":[]}],"name":"__i3","focused":false,"floating_nodes":[]},{"id":3,"type":"output","nodes":[{"id":4,"type":"workspace","nodes":[{"id":5,"type":"con","floating_nodes":[],"window":null,"name":"foot","focused":true,"app_id":"foot","nodes":[]}],"floating_nodes":[],"focused":false,"name":"1"}],"floating_nodes":[],"name":"HEADLESS-1","focused":false}],"name":"root","focused":false,"floating_nodes":[]}`

func TestCompositorFocusIdentifiesTheWindow(t *testing.T) {
	for _, c := range []struct {
		name, out, want, chord string
		parse                  func([]byte) string
	}{
		{"sway wayland window", swayTree, "foot|sway:5", "ctrl+shift+v", parseSwayFocus},
		{"sway xwayland window", `{"id":1,"type":"root","focused":false,"nodes":[{"id":4,"type":"workspace","focused":false,
			"floating_nodes":[{"id":9,"type":"floating_con","focused":true,"app_id":null,"window_properties":{"class":"Gimp"}}]}]}`,
			"Gimp|sway:9", "ctrl+v", parseSwayFocus},
		{"sway empty workspace", `{"id":1,"type":"root","focused":false,"nodes":[{"id":4,"type":"workspace","focused":true,"nodes":[]}]}`,
			"", "shift+Insert", parseSwayFocus},
		{"hyprland", `{"address":"0x5a6c3e1f2b40","mapped":true,"hidden":false,"at":[10,10],"size":[1260,780],
			"workspace":{"id":1,"name":"1"},"floating":false,"monitor":0,"class":"com.mitchellh.ghostty",
			"title":"~","initialClass":"com.mitchellh.ghostty","initialTitle":"ghostty","pid":2211,"xwayland":false}`,
			"com.mitchellh.ghostty|hyprland:0x5a6c3e1f2b40", "ctrl+shift+v", parseHyprlandFocus},
		{"hyprland no window", `{}`, "", "shift+Insert", parseHyprlandFocus},
		{"hyprland old no window", `Invalid`, "", "shift+Insert", parseHyprlandFocus},
		{"niri", `{"id":12,"title":"Mozilla Firefox","app_id":"firefox","pid":3001,"workspace_id":1,
			"is_focused":true,"is_floating":false,"is_urgent":false}`, "firefox|niri:12", "ctrl+v", parseNiriFocus},
		{"niri terminal", `{"id":7,"title":"wezterm","app_id":"org.wezfurlong.wezterm","pid":1,"workspace_id":2,"is_focused":true}`,
			"org.wezfurlong.wezterm|niri:7", "ctrl+shift+v", parseNiriFocus},
		{"niri no window", `null`, "", "shift+Insert", parseNiriFocus},
	} {
		got := c.parse([]byte(c.out))
		if got != c.want {
			t.Errorf("%s: focus %q, want %q", c.name, got, c.want)
		}
		if chord := insert.LinuxChord(got); chord != c.chord {
			t.Errorf("%s: chord %q, want %q", c.name, chord, c.chord)
		}
	}
}

func TestDesktopKindFromEnvironment(t *testing.T) {
	for _, c := range []struct {
		env  map[string]string
		want string
	}{
		{map[string]string{"XDG_SESSION_TYPE": "wayland", "XDG_CURRENT_DESKTOP": "ubuntu:GNOME"}, "gnome"},
		{map[string]string{"XDG_SESSION_TYPE": "wayland", "XDG_CURRENT_DESKTOP": "KDE"}, "kde"},
		{map[string]string{"XDG_SESSION_TYPE": "wayland", "HYPRLAND_INSTANCE_SIGNATURE": "abc"}, "hyprland"},
		{map[string]string{"WAYLAND_DISPLAY": "wayland-1", "SWAYSOCK": "/run/user/1000/sway-ipc.sock"}, "sway"},
		{map[string]string{"XDG_SESSION_TYPE": "wayland", "NIRI_SOCKET": "/run/user/1000/niri.sock"}, "niri"},
		{map[string]string{"XDG_SESSION_TYPE": "wayland", "XDG_CURRENT_DESKTOP": "river"}, "wayland"},
		{map[string]string{"XDG_SESSION_TYPE": "x11", "XDG_CURRENT_DESKTOP": "GNOME", "WAYLAND_DISPLAY": "wayland-0"}, "x11"},
		{map[string]string{}, "x11"},
	} {
		for _, v := range []string{"XDG_SESSION_TYPE", "XDG_CURRENT_DESKTOP", "WAYLAND_DISPLAY",
			"HYPRLAND_INSTANCE_SIGNATURE", "SWAYSOCK", "NIRI_SOCKET"} {
			t.Setenv(v, c.env[v])
		}
		if got := Desktop(); got != c.want {
			var env []string
			for k, v := range c.env {
				env = append(env, k+"="+v)
			}
			t.Errorf("%s: desktop %q, want %q", strings.Join(env, " "), got, c.want)
		}
	}
}
