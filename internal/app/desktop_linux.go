//go:build linux

package app

import (
	"fmt"
	"strings"

	"gitlab.com/integral-inference/dictatr/internal/config"
	"gitlab.com/integral-inference/dictatr/internal/platform"
)

// desktopInfo tells Settings how this Linux desktop takes global shortcuts:
// through the GlobalShortcuts portal, as GNOME custom keybindings that
// Dictatr writes, or as compositor binds the user adds.
type desktopInfo struct {
	Kind       string                        `json:"kind"`
	Portal     platform.PortalShortcutsState `json:"portal"`
	GNOMEApply bool                          `json:"gnome_apply"`
	Commands   []ctlCommand                  `json:"commands"`
	Snippets   []snippet                     `json:"snippets"`
}

type ctlCommand struct {
	Title   string `json:"title"`
	Command string `json:"command"`
}

type snippet struct {
	Title string `json:"title"`
	Text  string `json:"text"`
}

func (a *App) desktop() any {
	cfg := a.cfg()
	kind := platform.Desktop()
	portal := platform.PortalShortcuts()
	exe := a.executable()
	cmd := func(args string) string { return shellWord(exe) + " ctl " + args }
	info := desktopInfo{
		Kind:       kind,
		Portal:     portal,
		GNOMEApply: platform.GNOMESession() && !portal.Active && !portal.Pending,
		Commands: []ctlCommand{
			{"Start or finish dictation", cmd("push")},
			{"Hold to talk: on press", cmd("ptt")},
			{"Hold to talk: on release", cmd("ptt-stop")},
			{"Cancel", cmd("cancel")},
			{"Voice input on / off", cmd("toggle")},
			{"Paste the last dictation again", cmd("paste-last")},
			{"Dictate without cleanup", cmd("raw")},
			{"Finish and print the text instead of pasting", cmd("stop --print")},
		},
	}
	if keys, err := cfg.Hotkeys.Parse(); err == nil {
		info.Snippets = compositorSnippets(keys, cfg.Hotkeys.HoldToTalk, exe)
	}
	return info
}

// watchDesktop republishes the desktop info when the portal registration
// changes (the user confirms or edits shortcuts in the desktop's dialog).
func (a *App) watchDesktop() {
	platform.WatchShortcuts(func() { a.events.publish(Event{Type: "desktop", Data: a.desktop()}) })
}

// applyDesktopShortcuts registers the shortcuts with the desktop: again
// through the portal where it is available, else as GNOME keybindings.
func (a *App) applyDesktopShortcuts(keys config.ParsedHotkeys) error {
	if platform.HotkeysNeedRegistration() {
		a.applyShortcuts()
		if msg := a.shortcutError(); msg != "" {
			return fmt.Errorf("%s", msg)
		}
		return nil
	}
	return platform.ApplyGNOMEShortcuts(keys, a.executable())
}

// shellWord quotes s for sh when it holds anything but plain path characters.
func shellWord(s string) string {
	if strings.Trim(s, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789/._-+") == "" {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// compositorSnippets writes the bound shortcuts as Hyprland, Sway and niri
// config. Hyprland's global dispatcher hands presses and releases to the
// GlobalShortcuts portal session (appid:shortcut-id), so hold to talk works
// through it. The exec binds suit setups without the portal: Hyprland and
// Sway bind key releases, so hold to talk maps to ptt on press and ptt-stop
// on release; niri binds presses only.
func compositorSnippets(keys config.ParsedHotkeys, hold bool, exe string) []snippet {
	type bind struct {
		key            config.Hotkey
		id, press, rel string
	}
	push := bind{keys.Push, "push", "push", ""}
	if hold {
		push = bind{keys.Push, "push", "ptt", "ptt-stop"}
	}
	binds := []bind{push, {keys.Toggle, "toggle", "toggle", ""}, {keys.Cancel, "cancel", "cancel", ""},
		{keys.PasteLast, "paste-last", "paste-last", ""}, {keys.Raw, "raw", "raw", ""}}
	cmd := shellWord(exe) + " ctl "
	mods := func(h config.Hotkey, names [4]string) []string {
		var out []string
		for i, m := range []config.Mod{config.ModCtrl, config.ModAlt, config.ModShift, config.ModSuper} {
			if h.Mods&m != 0 {
				out = append(out, names[i])
			}
		}
		return out
	}
	var global, hypr, sway, niri strings.Builder
	global.WriteString("# ~/.config/hypr/hyprland.conf\n")
	hypr.WriteString("# ~/.config/hypr/hyprland.conf\n")
	sway.WriteString("# ~/.config/sway/config\n")
	niri.WriteString("// ~/.config/niri/config.kdl\nbinds {\n")
	for _, b := range binds {
		if !b.key.Bound() {
			continue
		}
		hm := strings.Join(mods(b.key, [4]string{"CTRL", "ALT", "SHIFT", "SUPER"}), " ")
		fmt.Fprintf(&global, "bind = %s, %s, global, %s:%s\n", hm, b.key.Keysym(), platform.PortalAppID, b.id)
		fmt.Fprintf(&hypr, "bind = %s, %s, exec, %s%s\n", hm, b.key.Keysym(), cmd, b.press)
		combo := strings.Join(append(mods(b.key, [4]string{"Ctrl", "Mod1", "Shift", "Mod4"}), b.key.Keysym()), "+")
		fmt.Fprintf(&sway, "bindsym %s exec %s%s\n", combo, cmd, b.press)
		if b.rel != "" {
			fmt.Fprintf(&hypr, "bindr = %s, %s, exec, %s%s\n", hm, b.key.Keysym(), cmd, b.rel)
			fmt.Fprintf(&sway, "bindsym --release %s exec %s%s\n", combo, cmd, b.rel)
		}
		press := b.press
		if press == "ptt" {
			press = "push"
		}
		niriCombo := strings.Join(append(mods(b.key, [4]string{"Ctrl", "Alt", "Shift", "Super"}), b.key.Keysym()), "+")
		fmt.Fprintf(&niri, "    %s { spawn %q \"ctl\" %q; }\n", niriCombo, exe, press)
	}
	niri.WriteString("}\n")
	return []snippet{{"Hyprland global shortcuts", global.String()}, {"Hyprland", hypr.String()},
		{"Sway", sway.String()}, {"niri", niri.String()}}
}
