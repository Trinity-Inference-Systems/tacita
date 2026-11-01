//go:build linux

package platform

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/godbus/dbus/v5"

	"gitlab.com/integral-inference/dictatr/internal/paths"
)

// Keys through the XDG RemoteDesktop portal (GNOME, KDE): no input group,
// no daemon. The user consents once, from Settings; the portal then hands
// out a restore token that later sessions present to start silently.
//
// Session lifetime: GNOME shows its screen-sharing indicator, with a Stop
// button, for as long as any RemoteDesktop session exists and for at least
// 5 s after one starts (measured on GNOME 50.1: a 3 s keyboard-only session
// kept the indicator up for 5 s). A long-lived session would pin that
// indicator to the top bar, so a session opens at the first key of a paste
// and closes once keys stop for remoteLinger, which keeps the paste and a
// following Enter in one session.
const (
	remoteDesktop   = "org.freedesktop.portal.RemoteDesktop"
	permissionStore = "org.freedesktop.impl.portal.PermissionStore"
	restoreTimeout  = 5 * time.Second
	consentTimeout  = 5 * time.Minute
	keyboardDevice  = uint32(1)
	persistUntilOff = uint32(2) // persist_mode: until the user revokes it
)

// remoteLinger is how long a session outlives its last key.
var remoteLinger = 3 * time.Second

// errNotAuthorised means no stored grant can start a session silently.
var errNotAuthorised = errors.New("not allowed yet (Settings › Overview › Allow)")

func tokenFile() string { return filepath.Join(paths.DataDir(), "remote-desktop-token") }

func loadRestoreToken() string {
	b, err := os.ReadFile(tokenFile())
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

// saveRestoreToken stores the token owner-only; an empty token forgets it.
func saveRestoreToken(token string) error {
	if token == "" {
		err := os.Remove(tokenFile())
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	if err := os.MkdirAll(paths.DataDir(), 0o700); err != nil {
		return err
	}
	tmp := tokenFile() + ".tmp"
	if err := os.WriteFile(tmp, []byte(token+"\n"), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, tokenFile())
}

// remoteKeys owns the on-demand RemoteDesktop session.
type remoteKeys struct {
	mu      sync.Mutex
	p       *portal
	session dbus.ObjectPath
	idle    *time.Timer
	asking  bool
}

var portalKeys remoteKeys

// grantStored reports whether the portal will restore token for dictatr
// without asking. A token the portal no longer knows would make Start show
// the consent dialog in the middle of a paste, stealing focus from the
// target, so it is checked in the permission store first.
func grantStored(conn *dbus.Conn, token string) bool {
	var perms map[string][]string
	var data dbus.Variant
	call := conn.Object(permissionStore, "/org/freedesktop/impl/portal/PermissionStore").
		Call(permissionStore+".Lookup", 0, "remote-desktop", token)
	if call.Err != nil || call.Store(&perms, &data) != nil {
		return false
	}
	_, ok := perms[PortalAppID]
	return ok
}

// start opens a keyboard session, restoring token when it is non-empty,
// and returns the token for the next session.
func (r *remoteKeys) start(p *portal, token string, timeout time.Duration) (dbus.ObjectPath, string, error) {
	session, err := p.createSession(remoteDesktop, restoreTimeout)
	if err != nil {
		return "", "", err
	}
	opts := map[string]dbus.Variant{
		"types":        dbus.MakeVariant(keyboardDevice),
		"persist_mode": dbus.MakeVariant(persistUntilOff),
	}
	if token != "" {
		opts["restore_token"] = dbus.MakeVariant(token)
	}
	if _, err := p.request(restoreTimeout, remoteDesktop+".SelectDevices", opts, session); err != nil {
		p.closeSession(session)
		return "", "", err
	}
	res, err := p.request(timeout, remoteDesktop+".Start", map[string]dbus.Variant{}, session, "")
	if err != nil {
		p.closeSession(session)
		return "", "", err
	}
	if devices, _ := res["devices"].Value().(uint32); devices&keyboardDevice == 0 {
		p.closeSession(session)
		return "", "", errors.New("keyboard control was not allowed")
	}
	next, _ := res["restore_token"].Value().(string)
	return session, next, nil
}

// send presses chord's keys in order and releases them in reverse.
func (r *remoteKeys) send(chord string) error {
	codes, err := evdevChord(chord)
	if err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.session == "" {
		if err := r.open(); err != nil {
			return err
		}
	}
	if err := r.notify(codes); err != nil {
		// The user may have stopped the session from the top bar.
		r.shut()
		if err := r.open(); err != nil {
			return err
		}
		if err := r.notify(codes); err != nil {
			r.shut()
			return err
		}
	}
	if r.idle != nil {
		r.idle.Stop()
	}
	r.idle = time.AfterFunc(remoteLinger, func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		r.shut()
	})
	return nil
}

func (r *remoteKeys) notify(codes []int) error {
	obj := r.p.obj
	keyboard := func(code int, state uint32) error {
		return obj.Call(remoteDesktop+".NotifyKeyboardKeycode", 0, r.session, map[string]dbus.Variant{}, int32(code), state).Err
	}
	for _, c := range codes {
		if err := keyboard(c, 1); err != nil {
			return err
		}
	}
	for i := len(codes) - 1; i >= 0; i-- {
		if err := keyboard(codes[i], 0); err != nil {
			return err
		}
	}
	return nil
}

// open restores the stored grant; it never asks the user.
func (r *remoteKeys) open() error {
	token := loadRestoreToken()
	if token == "" {
		return errNotAuthorised
	}
	p, err := openPortal()
	if err != nil {
		return err
	}
	if p.version(remoteDesktop) < 2 {
		p.close()
		return errors.New("the desktop portal cannot remember the permission (RemoteDesktop v2 needed)")
	}
	if !grantStored(p.conn, token) {
		p.close()
		_ = saveRestoreToken("")
		return errNotAuthorised
	}
	session, next, err := r.start(p, token, restoreTimeout)
	if err != nil {
		p.close()
		return err
	}
	if next != "" && next != token {
		_ = saveRestoreToken(next)
	}
	r.p, r.session = p, session
	return nil
}

func (r *remoteKeys) shut() {
	if r.idle != nil {
		r.idle.Stop()
		r.idle = nil
	}
	if r.p != nil {
		r.p.closeSession(r.session)
		r.p.close()
	}
	r.p, r.session = nil, ""
}

// remoteDesktopAvailable reports whether the portal offers keyboard
// control that it can remember (RemoteDesktop v2), probed once.
var remoteDesktopAvailable = sync.OnceValue(func() bool {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return false
	}
	defer conn.Close()
	v, err := conn.Object(portalBus, portalPath).GetProperty(remoteDesktop + ".version")
	if err != nil {
		return false
	}
	n, _ := v.Value().(uint32)
	return n >= 2
})

// requestKeyboard asks the user, through the desktop's own dialog, to let
// Dictatr send keys, and stores the grant. It returns once the request is
// under way; the answer arrives when the user responds.
func (r *remoteKeys) requestKeyboard() error {
	if !remoteDesktopAvailable() {
		return ErrUnsupported
	}
	r.mu.Lock()
	if r.asking {
		r.mu.Unlock()
		return nil
	}
	r.asking = true
	r.mu.Unlock()
	p, err := openPortal()
	if err != nil {
		r.mu.Lock()
		r.asking = false
		r.mu.Unlock()
		return err
	}
	go func() {
		defer func() {
			p.close()
			r.mu.Lock()
			r.asking = false
			r.mu.Unlock()
		}()
		session, token, err := r.start(p, "", consentTimeout)
		if err != nil {
			portalLog("keyboard permission: %v", err)
			return
		}
		p.closeSession(session)
		if token == "" {
			portalLog("keyboard permission: the desktop did not offer to remember it")
			return
		}
		if err := saveRestoreToken(token); err != nil {
			portalLog("keyboard permission: %v", err)
		}
	}()
	return nil
}
