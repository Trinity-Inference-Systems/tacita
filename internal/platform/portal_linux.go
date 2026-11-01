//go:build linux

package platform

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/godbus/dbus/v5"
)

// XDG desktop portal plumbing shared by the RemoteDesktop key sender and
// the GlobalShortcuts registration.
const (
	portalBus      = "org.freedesktop.portal.Desktop"
	portalPath     = dbus.ObjectPath("/org/freedesktop/portal/desktop")
	portalRequest  = "org.freedesktop.portal.Request"
	portalSession  = "org.freedesktop.portal.Session"
	portalRegistry = "org.freedesktop.host.portal.Registry"
	// portalAppID names dictatr.desktop; the portal only accepts an app id
	// whose launcher is installed.
	portalAppID = "dictatr"
)

// errPortalCancelled is a portal request the user dismissed.
var errPortalCancelled = errors.New("cancelled")

// portalLog reports asynchronous portal outcomes on the app's stderr log.
func portalLog(format string, args ...any) { log.Printf("desktop portal: "+format, args...) }

// portal is a private session-bus connection registered as the dictatr app.
type portal struct {
	conn *dbus.Conn
	obj  dbus.BusObject
}

// openPortal connects and registers dictatr's app id. Host apps have none
// unless they register before any other portal call on the connection:
// GlobalShortcuts refuses apps without one, and RemoteDesktop grants are
// stored per app id, so every connection registers the same one.
func openPortal() (*portal, error) {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return nil, err
	}
	p := &portal{conn: conn, obj: conn.Object(portalBus, portalPath)}
	if err := p.obj.Call(portalRegistry+".Register", 0, portalAppID, map[string]dbus.Variant{}).Err; err != nil {
		conn.Close()
		return nil, fmt.Errorf("desktop portal refused app id %q (needs xdg-desktop-portal 1.19+ and dictatr.desktop installed): %w", portalAppID, err)
	}
	return p, nil
}

func (p *portal) close() { p.conn.Close() }

// version reads an interface's version property; 0 means the portal lacks it.
func (p *portal) version(iface string) uint32 {
	v, err := p.obj.GetProperty(iface + ".version")
	if err != nil {
		return 0
	}
	n, _ := v.Value().(uint32)
	return n
}

func portalToken() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return "dictatr_" + hex.EncodeToString(b)
}

// requestPath is the Request object the portal creates for handle token.
func (p *portal) requestPath(token string) dbus.ObjectPath {
	sender := strings.ReplaceAll(strings.TrimPrefix(p.conn.Names()[0], ":"), ".", "_")
	return dbus.ObjectPath("/org/freedesktop/portal/desktop/request/" + sender + "/" + token)
}

// request calls a portal method that answers through a Request object and
// waits up to timeout for its Response. options gains the handle_token; a
// timeout closes the request so no dialog outlives the wait.
func (p *portal) request(timeout time.Duration, method string, options map[string]dbus.Variant, args ...any) (map[string]dbus.Variant, error) {
	token := portalToken()
	path := p.requestPath(token)
	match := []dbus.MatchOption{dbus.WithMatchObjectPath(path), dbus.WithMatchInterface(portalRequest), dbus.WithMatchMember("Response")}
	if err := p.conn.AddMatchSignal(match...); err != nil {
		return nil, err
	}
	defer func() { _ = p.conn.RemoveMatchSignal(match...) }()
	signals := make(chan *dbus.Signal, 4)
	p.conn.Signal(signals)
	defer p.conn.RemoveSignal(signals)

	options["handle_token"] = dbus.MakeVariant(token)
	if err := p.obj.Call(method, 0, append(args, options)...).Err; err != nil {
		return nil, err
	}
	deadline := time.After(timeout)
	for {
		select {
		case sig, ok := <-signals:
			if !ok {
				return nil, errors.New("portal connection closed")
			}
			if sig.Path != path || sig.Name != portalRequest+".Response" || len(sig.Body) < 2 {
				continue
			}
			code, _ := sig.Body[0].(uint32)
			results, _ := sig.Body[1].(map[string]dbus.Variant)
			switch code {
			case 0:
				return results, nil
			case 1:
				return nil, errPortalCancelled
			default:
				return nil, fmt.Errorf("%s failed", method[strings.LastIndex(method, ".")+1:])
			}
		case <-deadline:
			_ = p.conn.Object(portalBus, path).Call(portalRequest+".Close", 0).Err
			return nil, fmt.Errorf("%s timed out", method[strings.LastIndex(method, ".")+1:])
		}
	}
}

// createSession opens a portal session on iface and returns its handle.
func (p *portal) createSession(iface string, timeout time.Duration) (dbus.ObjectPath, error) {
	res, err := p.request(timeout, iface+".CreateSession",
		map[string]dbus.Variant{"session_handle_token": dbus.MakeVariant(portalToken())})
	if err != nil {
		return "", err
	}
	// The spec types session_handle as a string; some portals send a path.
	switch h := res["session_handle"].Value().(type) {
	case string:
		return dbus.ObjectPath(h), nil
	case dbus.ObjectPath:
		return h, nil
	}
	return "", errors.New("portal returned no session")
}

func (p *portal) closeSession(session dbus.ObjectPath) {
	_ = p.conn.Object(portalBus, session).Call(portalSession+".Close", 0).Err
}
