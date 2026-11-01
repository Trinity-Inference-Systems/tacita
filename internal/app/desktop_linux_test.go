//go:build linux

package app

import (
	"strings"
	"testing"

	"gitlab.com/integral-inference/dictatr/internal/config"
)

func TestCompositorSnippetsBindHoldAsPressAndRelease(t *testing.T) {
	keys, err := config.Hotkeys{Push: "super+shift+f23", Toggle: "ctrl+alt+t", Cancel: "ctrl+alt+x", PasteLast: "ctrl+alt+v"}.Parse()
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, s := range compositorSnippets(keys, true, "/home/me/My Apps/dictatr") {
		got[s.Title] = s.Text
	}
	for title, want := range map[string][]string{
		"Hyprland": {
			"bind = SHIFT SUPER, XF86TouchpadOff, exec, '/home/me/My Apps/dictatr' ctl ptt\n",
			"bindr = SHIFT SUPER, XF86TouchpadOff, exec, '/home/me/My Apps/dictatr' ctl ptt-stop\n",
			"bind = CTRL ALT, v, exec, '/home/me/My Apps/dictatr' ctl paste-last\n",
		},
		"Sway": {
			"bindsym Shift+Mod4+XF86TouchpadOff exec '/home/me/My Apps/dictatr' ctl ptt\n",
			"bindsym --release Shift+Mod4+XF86TouchpadOff exec '/home/me/My Apps/dictatr' ctl ptt-stop\n",
			"bindsym Ctrl+Mod1+x exec '/home/me/My Apps/dictatr' ctl cancel\n",
		},
		"niri": {
			"    Shift+Super+XF86TouchpadOff { spawn \"/home/me/My Apps/dictatr\" \"ctl\" \"push\"; }\n",
		},
	} {
		for _, line := range want {
			if !strings.Contains(got[title], line) {
				t.Errorf("%s snippet lacks %q:\n%s", title, line, got[title])
			}
		}
		if strings.Contains(got[title], " raw") {
			t.Errorf("%s binds the unbound raw shortcut:\n%s", title, got[title])
		}
	}

	tap := compositorSnippets(keys, false, "/usr/bin/dictatr")
	if text := tap[0].Text; !strings.Contains(text, "exec, /usr/bin/dictatr ctl push\n") || strings.Contains(text, "bindr") {
		t.Errorf("tap mode Hyprland snippet:\n%s", text)
	}
}
