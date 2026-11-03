//go:build linux

package platform

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"

	"gitlab.com/integral-inference/dictatr/internal/config"
)

// privateBus starts a dbus-daemon that activates no services, so nothing
// real can answer, and points the session bus at it.
func privateBus(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("dbus-daemon"); err != nil {
		t.Skip("dbus-daemon not installed")
	}
	dir := t.TempDir()
	conf, socket := filepath.Join(dir, "bus.conf"), filepath.Join(dir, "bus")
	if err := os.WriteFile(conf, []byte(`<busconfig><type>session</type><listen>unix:path=`+socket+`</listen><auth>EXTERNAL</auth>
<policy context="default"><allow send_destination="*" eavesdrop="true"/><allow eavesdrop="true"/><allow own="*"/></policy></busconfig>`), 0o600); err != nil {
		t.Fatal(err)
	}
	daemon := exec.Command("dbus-daemon", "--config-file="+conf, "--nofork")
	if err := daemon.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = daemon.Process.Kill()
		_ = daemon.Wait()
	})
	for range 100 {
		if _, err := os.Stat(socket); err == nil {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Setenv("DBUS_SESSION_BUS_ADDRESS", "unix:path="+socket)
}

// fakePortal plays org.freedesktop.portal.Desktop and the permission store.
type fakePortal struct {
	t    *testing.T
	conn *dbus.Conn

	mu         sync.Mutex
	calls      []string
	apps       []string
	selectOpts map[string]dbus.Variant
	store      map[string]string // restore token -> app id
	nextToken  string
	keys       []string
	bound      []shortcutSpec
	bindCode   uint32
	bindDelay  time.Duration // the next BindShortcuts answers after this (a user deciding)
	keyless    bool
	closed     []dbus.ObjectPath
}

func (f *fakePortal) record(call string) {
	f.mu.Lock()
	f.calls = append(f.calls, call)
	f.mu.Unlock()
}

// set changes the fake's state while it may be serving calls.
func (f *fakePortal) set(change func()) {
	f.mu.Lock()
	change()
	f.mu.Unlock()
}

func (f *fakePortal) called(call string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := 0
	for _, c := range f.calls {
		if c == call {
			n++
		}
	}
	return n
}

func escapeSender(s dbus.Sender) string {
	return strings.ReplaceAll(strings.TrimPrefix(string(s), ":"), ".", "_")
}

// respond answers a request the way the portal does: the method returns
// the Request path and the Response signal follows.
func (f *fakePortal) respond(sender dbus.Sender, opts map[string]dbus.Variant, code uint32, results map[string]dbus.Variant) dbus.ObjectPath {
	return f.respondAfter(5*time.Millisecond, sender, opts, code, results)
}

func (f *fakePortal) respondAfter(delay time.Duration, sender dbus.Sender, opts map[string]dbus.Variant, code uint32, results map[string]dbus.Variant) dbus.ObjectPath {
	token, _ := opts["handle_token"].Value().(string)
	path := dbus.ObjectPath("/org/freedesktop/portal/desktop/request/" + escapeSender(sender) + "/" + token)
	go func() {
		time.Sleep(delay)
		if err := f.conn.Emit(path, portalRequest+".Response", code, results); err != nil {
			f.t.Error(err)
		}
	}()
	return path
}

func (f *fakePortal) createSession(sender dbus.Sender, opts map[string]dbus.Variant) (dbus.ObjectPath, *dbus.Error) {
	token, _ := opts["session_handle_token"].Value().(string)
	session := dbus.ObjectPath("/org/freedesktop/portal/desktop/session/" + escapeSender(sender) + "/" + token)
	err := f.conn.ExportMethodTable(map[string]any{"Close": func() *dbus.Error {
		f.mu.Lock()
		f.closed = append(f.closed, session)
		f.mu.Unlock()
		return nil
	}}, session, portalSession)
	if err != nil {
		f.t.Error(err)
	}
	return f.respond(sender, opts, 0, map[string]dbus.Variant{"session_handle": dbus.MakeVariant(string(session))}), nil
}

func startFakePortal(t *testing.T) *fakePortal {
	t.Helper()
	privateBus(t)
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	f := &fakePortal{t: t, conn: conn, store: map[string]string{}, nextToken: "token-2"}
	export := func(methods map[string]any, path dbus.ObjectPath, iface string) {
		if err := conn.ExportMethodTable(methods, path, iface); err != nil {
			t.Fatal(err)
		}
	}
	export(map[string]any{"Register": func(app string, _ map[string]dbus.Variant) *dbus.Error {
		f.mu.Lock()
		f.apps = append(f.apps, app)
		f.mu.Unlock()
		return nil
	}}, portalPath, portalRegistry)
	export(map[string]any{"Get": func(iface, prop string) (dbus.Variant, *dbus.Error) {
		versions := map[string]uint32{remoteDesktop: 2, globalShortcuts: 1}
		if v, ok := versions[iface]; ok && prop == "version" {
			return dbus.MakeVariant(v), nil
		}
		return dbus.Variant{}, dbus.NewError("org.freedesktop.DBus.Error.UnknownProperty", nil)
	}}, portalPath, "org.freedesktop.DBus.Properties")
	export(map[string]any{
		"CreateSession": func(s dbus.Sender, opts map[string]dbus.Variant) (dbus.ObjectPath, *dbus.Error) {
			f.record("rd.CreateSession")
			return f.createSession(s, opts)
		},
		"SelectDevices": func(s dbus.Sender, _ dbus.ObjectPath, opts map[string]dbus.Variant) (dbus.ObjectPath, *dbus.Error) {
			f.mu.Lock()
			f.selectOpts = opts
			f.mu.Unlock()
			return f.respond(s, opts, 0, map[string]dbus.Variant{}), nil
		},
		"Start": func(s dbus.Sender, _ dbus.ObjectPath, _ string, opts map[string]dbus.Variant) (dbus.ObjectPath, *dbus.Error) {
			f.mu.Lock()
			restore, _ := f.selectOpts["restore_token"].Value().(string)
			silent := restore != "" && f.store[restore] == "dictatr"
			delete(f.store, restore)
			next := f.nextToken
			f.store[next] = "dictatr"
			f.mu.Unlock()
			if silent {
				f.record("rd.Start")
			} else {
				f.record("rd.Start+dialog")
			}
			return f.respond(s, opts, 0, map[string]dbus.Variant{
				"devices": dbus.MakeVariant(keyboardDevice), "restore_token": dbus.MakeVariant(next)}), nil
		},
		"NotifyKeyboardKeycode": func(_ dbus.ObjectPath, _ map[string]dbus.Variant, code int32, state uint32) *dbus.Error {
			f.mu.Lock()
			f.keys = append(f.keys, fmt.Sprintf("%d:%d", code, state))
			f.mu.Unlock()
			return nil
		},
	}, portalPath, remoteDesktop)
	export(map[string]any{
		"CreateSession": func(s dbus.Sender, opts map[string]dbus.Variant) (dbus.ObjectPath, *dbus.Error) {
			f.record("gs.CreateSession")
			return f.createSession(s, opts)
		},
		"BindShortcuts": func(s dbus.Sender, _ dbus.ObjectPath, list []shortcutSpec, _ string, opts map[string]dbus.Variant) (dbus.ObjectPath, *dbus.Error) {
			f.mu.Lock()
			f.bound = list
			code, keyless, delay := f.bindCode, f.keyless, f.bindDelay
			f.bindDelay = 0 // once confirmed, the grant answers at once
			f.mu.Unlock()
			var out []shortcutSpec
			for _, sc := range list {
				trigger, _ := sc.Opts["preferred_trigger"].Value().(string)
				if trigger = "Press " + trigger; keyless {
					trigger = "" // xdg-desktop-portal-hyprland: keys come from hyprland.conf
				}
				out = append(out, shortcutSpec{sc.ID, map[string]dbus.Variant{
					"description":         sc.Opts["description"],
					"trigger_description": dbus.MakeVariant(trigger)}})
			}
			return f.respondAfter(max(delay, 5*time.Millisecond), s, opts, code, map[string]dbus.Variant{"shortcuts": dbus.MakeVariant(out)}), nil
		},
	}, portalPath, globalShortcuts)
	export(map[string]any{"Lookup": func(table, id string) (map[string][]string, dbus.Variant, *dbus.Error) {
		f.mu.Lock()
		defer f.mu.Unlock()
		if app, ok := f.store[id]; ok && table == "remote-desktop" {
			return map[string][]string{app: {}}, dbus.MakeVariant(dbus.MakeVariant(uint32(0))), nil
		}
		return nil, dbus.Variant{}, dbus.NewError("org.freedesktop.portal.Error.NotFound", []any{"No entry for " + id})
	}}, "/org/freedesktop/impl/portal/PermissionStore", permissionStore)
	for _, name := range []string{portalBus, permissionStore} {
		if reply, err := conn.RequestName(name, dbus.NameFlagDoNotQueue); err != nil || reply != dbus.RequestNameReplyPrimaryOwner {
			t.Fatalf("own %s: %v %v", name, reply, err)
		}
	}
	return f
}

func TestRemoteDesktopNeverAsksWithoutAStoredGrant(t *testing.T) {
	f := startFakePortal(t)
	desktop(t, "wayland", "GNOME")
	r := &remoteKeys{}

	// No token: no portal call at all, so no dialog.
	if err := r.send("ctrl+v"); err != errNotAuthorised {
		t.Fatalf("send without token: %v", err)
	}
	// A token the portal forgot would make Start ask; it is dropped instead.
	if err := saveRestoreToken("revoked"); err != nil {
		t.Fatal(err)
	}
	if err := r.send("ctrl+v"); err != errNotAuthorised {
		t.Fatalf("send with revoked token: %v", err)
	}
	if loadRestoreToken() != "" {
		t.Fatal("revoked token kept")
	}
	if n := f.called("rd.CreateSession"); n != 0 {
		t.Fatalf("%d sessions created without a usable grant", n)
	}
}

func TestRemoteDesktopRestoresGrantAndSendsEvdevKeys(t *testing.T) {
	f := startFakePortal(t)
	desktop(t, "wayland", "GNOME")
	remoteLinger = 150 * time.Millisecond
	t.Cleanup(func() { remoteLinger = 3 * time.Second })
	f.set(func() { f.store["token-1"] = "dictatr" })
	if err := saveRestoreToken("token-1"); err != nil {
		t.Fatal(err)
	}
	r := &remoteKeys{}
	if err := r.send("ctrl+shift+v"); err != nil {
		t.Fatal(err)
	}
	if err := r.send("enter"); err != nil {
		t.Fatal(err)
	}
	f.mu.Lock()
	opts, keys, apps := f.selectOpts, strings.Join(f.keys, " "), f.apps
	f.mu.Unlock()
	if want := "29:1 42:1 47:1 47:0 42:0 29:0 28:1 28:0"; keys != want {
		t.Fatalf("keys %s, want %s", keys, want)
	}
	if opts["types"].Value() != keyboardDevice || opts["persist_mode"].Value() != uint32(2) || opts["restore_token"].Value() != "token-1" {
		t.Fatalf("SelectDevices options %v", opts)
	}
	if !slices.Equal(apps, []string{"dictatr"}) || f.called("rd.Start") != 1 || f.called("rd.Start+dialog") != 0 {
		t.Fatalf("apps %v calls %v: want one silent restore", apps, f.calls)
	}
	// The portal's next token replaces the used one, readable only by us.
	if tok := loadRestoreToken(); tok != "token-2" {
		t.Fatalf("stored token %q", tok)
	}
	if st, err := os.Stat(tokenFile()); err != nil || st.Mode().Perm() != 0o600 {
		t.Fatalf("token file mode %v %v", st.Mode(), err)
	}
	// The session closes once keys stop.
	time.Sleep(400 * time.Millisecond)
	f.mu.Lock()
	closed := len(f.closed)
	f.mu.Unlock()
	if closed != 1 {
		t.Fatalf("%d sessions closed after linger, want 1", closed)
	}
}

func TestRequestKeyboardAsksOnceAndStoresTheGrant(t *testing.T) {
	f := startFakePortal(t)
	desktop(t, "wayland", "KDE")
	r := &remoteKeys{}
	if err := r.requestKeyboard(); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for loadRestoreToken() == "" && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	if tok := loadRestoreToken(); tok != "token-2" || f.called("rd.Start+dialog") != 1 {
		t.Fatalf("token %q calls %v", tok, f.calls)
	}
	f.set(func() { f.nextToken = "token-3" })
	if err := r.send("ctrl+v"); err != nil || f.called("rd.Start") != 1 {
		t.Fatalf("send after grant: %v, calls %v", err, f.calls)
	}
}

func TestGlobalShortcutsDeliverPressAndRelease(t *testing.T) {
	f := startFakePortal(t)
	desktop(t, "wayland", "GNOME")
	state := fakeGsettings(t, "['"+owned[ActionPush].path+"', '/custom0/']")
	portalShortcuts = shortcutPortal{}
	t.Cleanup(UnregisterHotkeys)

	if !HotkeysNeedRegistration() {
		t.Fatal("portal not detected")
	}
	keys, err := config.Hotkeys{Push: "ctrl+alt+space", Toggle: "ctrl+alt+t", Cancel: "ctrl+alt+x", PasteLast: "ctrl+alt+v"}.Parse()
	if err != nil {
		t.Fatal(err)
	}
	type event struct {
		action  HotkeyAction
		pressed bool
	}
	events := make(chan event, 8)
	if err := RegisterHotkeys(keys, func(a HotkeyAction, pressed bool) { events <- event{a, pressed} }); err != nil {
		t.Fatal(err)
	}
	f.mu.Lock()
	var ids, triggers []string
	for _, sc := range f.bound {
		ids = append(ids, sc.ID)
		triggers = append(triggers, sc.Opts["preferred_trigger"].Value().(string))
	}
	f.mu.Unlock()
	if !slices.Equal(ids, []string{"push", "toggle", "cancel", "paste-last"}) ||
		!slices.Equal(triggers, []string{"CTRL+ALT+space", "CTRL+ALT+t", "CTRL+ALT+x", "CTRL+ALT+v"}) {
		t.Fatalf("bound %v %v", ids, triggers)
	}
	st := PortalShortcuts()
	if !st.Active || len(st.Shortcuts) != 4 || st.Shortcuts[0] != (PortalShortcut{ActionPush, "Press CTRL+ALT+space"}) {
		t.Fatalf("state %+v", st)
	}
	// On GNOME the desktop now owns the keys; Dictatr's own keybindings go.
	if got := state["custom-keybindings"]; got != `["/custom0/"]` {
		t.Fatalf("GNOME keybindings %s", got)
	}

	portalShortcuts.mu.Lock()
	session := portalShortcuts.session
	portalShortcuts.mu.Unlock()
	emit := func(member string, session dbus.ObjectPath, id string) {
		if err := f.conn.Emit(portalPath, globalShortcuts+"."+member, session, id, uint64(1), map[string]dbus.Variant{}); err != nil {
			t.Fatal(err)
		}
	}
	emit("Activated", "/org/freedesktop/portal/desktop/session/other/x", "push") // another app's session
	emit("Activated", session, "push")
	emit("Deactivated", session, "push")
	emit("Activated", session, "paste-last")
	var got []event
	for range 3 {
		select {
		case e := <-events:
			got = append(got, e)
		case <-time.After(2 * time.Second):
			t.Fatalf("events so far %v", got)
		}
	}
	if !slices.Equal(got, []event{{ActionPush, true}, {ActionPush, false}, {ActionPasteLast, true}}) {
		t.Fatalf("events %v", got)
	}

	UnregisterHotkeys()
	f.mu.Lock()
	closed := slices.Contains(f.closed, session)
	f.mu.Unlock()
	if !closed {
		t.Fatal("session not closed on unregister")
	}
}

func TestCancelledShortcutConfirmationKeepsGNOMEKeybindings(t *testing.T) {
	f := startFakePortal(t)
	desktop(t, "wayland", "GNOME")
	list := "['" + owned[ActionPush].path + "']"
	state := fakeGsettings(t, list)
	portalShortcuts = shortcutPortal{}
	t.Cleanup(UnregisterHotkeys)
	f.set(func() { f.bindCode = 1 })
	keys, _ := config.Default().Hotkeys.Parse()
	err := RegisterHotkeys(keys, func(HotkeyAction, bool) {})
	if err == nil || !strings.Contains(err.Error(), "cancelled") {
		t.Fatalf("register: %v", err)
	}
	if st := PortalShortcuts(); st.Active || st.Error == "" {
		t.Fatalf("state %+v", st)
	}
	if state["custom-keybindings"] != list {
		t.Fatalf("GNOME keybindings changed to %s", state["custom-keybindings"])
	}
}

// GNOME grabs the keys a user confirms only for sessions bound after the
// confirmation, so a bind that waited for the user is made once more.
func TestConfirmedShortcutsAreBoundAgain(t *testing.T) {
	f := startFakePortal(t)
	desktop(t, "wayland", "GNOME")
	fakeGsettings(t, "[]")
	portalShortcuts = shortcutPortal{}
	t.Cleanup(UnregisterHotkeys)
	bindWait = 50 * time.Millisecond
	t.Cleanup(func() { bindWait = 2 * time.Second })
	f.set(func() { f.bindDelay = 300 * time.Millisecond })
	keys, _ := config.Default().Hotkeys.Parse()
	if err := RegisterHotkeys(keys, func(HotkeyAction, bool) {}); err != nil {
		t.Fatal(err)
	}
	portalShortcuts.mu.Lock()
	asked, pending := portalShortcuts.session, portalShortcuts.state.Pending
	portalShortcuts.mu.Unlock()
	if !pending {
		t.Fatal("registration not pending while the user decides")
	}
	deadline := time.Now().Add(3 * time.Second)
	for !(f.called("gs.CreateSession") == 2 && PortalShortcuts().Active) && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	time.Sleep(200 * time.Millisecond) // a third bind would show up here
	portalShortcuts.mu.Lock()
	session := portalShortcuts.session
	portalShortcuts.mu.Unlock()
	f.mu.Lock()
	closed := slices.Contains(f.closed, asked)
	f.mu.Unlock()
	if n := f.called("gs.CreateSession"); n != 2 || session == asked || !closed || !PortalShortcuts().Active {
		t.Fatalf("sessions %d, rebound %v, asking session closed %v, state %+v", n, session != asked, closed, PortalShortcuts())
	}
}

func TestKeylessPortalIsActiveButNotAssigned(t *testing.T) {
	// xdg-desktop-portal-hyprland binds shortcuts without keys; Hyprland's
	// global dispatcher delivers them once hyprland.conf binds dictatr:<id>.
	f := startFakePortal(t)
	desktop(t, "wayland", "Hyprland")
	t.Setenv("HYPRLAND_INSTANCE_SIGNATURE", "abc")
	portalShortcuts = shortcutPortal{}
	t.Cleanup(UnregisterHotkeys)
	f.set(func() { f.keyless = true })
	keys, _ := config.Default().Hotkeys.Parse()
	events := make(chan HotkeyAction, 2)
	if err := RegisterHotkeys(keys, func(a HotkeyAction, pressed bool) {
		if !pressed {
			events <- a
		}
	}); err != nil {
		t.Fatal(err)
	}
	st := PortalShortcuts()
	if !st.Active || st.Assigned || len(st.Shortcuts) == 0 {
		t.Fatalf("state %+v: want active, no key assigned", st)
	}
	portalShortcuts.mu.Lock()
	session := portalShortcuts.session
	portalShortcuts.mu.Unlock()
	if err := f.conn.Emit(portalPath, globalShortcuts+".Deactivated", session, "push", uint64(1), map[string]dbus.Variant{}); err != nil {
		t.Fatal(err)
	}
	select {
	case a := <-events:
		if a != ActionPush {
			t.Fatalf("released %s", a)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("release not delivered")
	}
}
