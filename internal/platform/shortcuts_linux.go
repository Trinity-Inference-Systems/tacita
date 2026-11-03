//go:build linux

package platform

import (
	"errors"
	"slices"
	"sync"
	"time"

	"github.com/godbus/dbus/v5"

	"gitlab.com/integral-inference/dictatr/internal/config"
)

// Global shortcuts through the XDG GlobalShortcuts portal (GNOME 48+, KDE
// Plasma, Hyprland). The desktop owns the keys: it confirms new shortcuts
// with the user, may let them pick other keys, and reports presses and
// releases, so hold to talk works.
const globalShortcuts = "org.freedesktop.portal.GlobalShortcuts"

const (
	sessionTimeout = 5 * time.Second
	bindTimeout    = 10 * time.Minute
)

// bindWait bounds how long RegisterHotkeys blocks (it runs on the UI
// thread); a desktop asking the user keeps answering in the background.
var bindWait = 2 * time.Second

var shortcutDescriptions = map[HotkeyAction]string{
	ActionPush:      "Start or finish dictation",
	ActionToggle:    "Turn voice input on or off",
	ActionCancel:    "Cancel the current recording",
	ActionPasteLast: "Paste the last dictation again",
	ActionRaw:       "Dictate without cleanup",
}

// PortalShortcut is one shortcut as the desktop registered it.
type PortalShortcut struct {
	Action  HotkeyAction `json:"action"`
	Trigger string       `json:"trigger"` // the desktop's description; "" = no key assigned
}

// PortalShortcutsState describes the portal registration for Settings.
type PortalShortcutsState struct {
	Available bool             `json:"available"`
	Active    bool             `json:"active"`   // shortcuts are bound and deliver events
	Assigned  bool             `json:"assigned"` // the desktop reports a key for at least one
	Pending   bool             `json:"pending"`  // the desktop is asking the user
	Error     string           `json:"error,omitempty"`
	Shortcuts []PortalShortcut `json:"shortcuts,omitempty"`
}

type shortcutPortal struct {
	regMu     sync.Mutex // serializes register and unregister
	mu        sync.Mutex // guards the fields below
	p         *portal
	session   dbus.ObjectPath
	state     PortalShortcutsState
	onChange  func()
	available *bool
}

var portalShortcuts shortcutPortal

// usable probes once whether the portal can bind shortcuts for dictatr
// (interface present and app id accepted).
func (s *shortcutPortal) usable() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.available == nil {
		ok := false
		if p, err := openPortal(); err == nil {
			ok = p.version(globalShortcuts) >= 1
			p.close()
		}
		s.available = &ok
	}
	return *s.available
}

// WatchShortcuts sets fn to run whenever the portal registration changes
// (bound, refused, rebound in the desktop's settings, or closed).
func WatchShortcuts(fn func()) {
	portalShortcuts.mu.Lock()
	portalShortcuts.onChange = fn
	portalShortcuts.mu.Unlock()
}

// PortalShortcuts reports the GlobalShortcuts registration.
func PortalShortcuts() PortalShortcutsState {
	s := &portalShortcuts
	available := s.usable()
	s.mu.Lock()
	defer s.mu.Unlock()
	st := s.state
	st.Available = available
	st.Shortcuts = append([]PortalShortcut(nil), s.state.Shortcuts...)
	return st
}

// update applies f to the state of session (ignored once superseded) and
// notifies the watcher.
func (s *shortcutPortal) update(session dbus.ObjectPath, f func(*PortalShortcutsState)) {
	s.mu.Lock()
	if s.session != session {
		s.mu.Unlock()
		return
	}
	f(&s.state)
	fn := s.onChange
	s.mu.Unlock()
	if fn != nil {
		fn()
	}
}

// shortcutSpec is one entry of the portal's a(sa{sv}) shortcut lists.
type shortcutSpec struct {
	ID   string
	Opts map[string]dbus.Variant
}

// register binds keys in a new portal session and routes Activated and
// Deactivated to handler as presses and releases. With rebind, a bind the
// desktop answered only after asking the user is made once more.
func (s *shortcutPortal) register(keys config.ParsedHotkeys, handler func(HotkeyAction, bool), rebind bool) error {
	s.regMu.Lock()
	defer s.regMu.Unlock()
	s.closeSession()
	p, err := openPortal()
	if err != nil {
		return err
	}
	match := []dbus.MatchOption{dbus.WithMatchObjectPath(portalPath), dbus.WithMatchInterface(globalShortcuts)}
	closed := []dbus.MatchOption{dbus.WithMatchInterface(portalSession), dbus.WithMatchMember("Closed")}
	if err := p.conn.AddMatchSignal(match...); err != nil {
		p.close()
		return err
	}
	if err := p.conn.AddMatchSignal(closed...); err != nil {
		p.close()
		return err
	}
	session, err := p.createSession(globalShortcuts, sessionTimeout)
	if err != nil {
		p.close()
		return err
	}
	signals := make(chan *dbus.Signal, 16)
	p.conn.Signal(signals)
	s.mu.Lock()
	s.p, s.session = p, session
	s.state = PortalShortcutsState{Pending: true}
	s.mu.Unlock()
	go s.dispatch(session, signals, handler)

	var list []shortcutSpec
	for _, it := range actionKeys(keys) {
		if !it.key.Bound() {
			continue
		}
		list = append(list, shortcutSpec{string(it.action), map[string]dbus.Variant{
			"description":       dbus.MakeVariant(shortcutDescriptions[it.action]),
			"preferred_trigger": dbus.MakeVariant(it.key.XDG()),
		}})
	}
	done := make(chan error, 1)
	go func() {
		res, err := p.request(bindTimeout, globalShortcuts+".BindShortcuts", map[string]dbus.Variant{}, session, list, "")
		if err == nil {
			triggers := portalTriggers(res["shortcuts"])
			s.update(session, func(st *PortalShortcutsState) {
				*st = PortalShortcutsState{Active: true, Assigned: anyTrigger(triggers), Shortcuts: triggers}
			})
			// Hyprland's portal assigns no keys (users bind them with its
			// global dispatcher), so only assigned keys replace GNOME's.
			if GNOMESession() && anyTrigger(triggers) {
				// The desktop now owns the keys; Dictatr's own GNOME
				// keybindings would fire every action twice.
				if err := RemoveGNOMEShortcuts(); err != nil {
					portalLog("old GNOME shortcuts not removed: %v", err)
				}
			}
		} else {
			if errors.Is(err, errPortalCancelled) {
				err = errors.New("the desktop's shortcut confirmation was cancelled")
			}
			s.update(session, func(st *PortalShortcutsState) { *st = PortalShortcutsState{Error: err.Error()} })
		}
		done <- err
	}()
	select {
	case err := <-done:
		return err
	case <-time.After(bindWait):
		if rebind {
			// The desktop is asking the user. GNOME (50) grabs confirmed
			// keys only for sessions bound after the confirmation, so the
			// session that asked never sees a press; bind again once the
			// user accepts. The second bind matches the stored grant and
			// does not ask.
			go func() {
				if <-done != nil || !s.current(session) {
					return
				}
				if err := s.register(keys, handler, false); err != nil {
					portalLog("shortcuts not bound again after confirmation: %v", err)
				}
			}()
		}
		return nil
	}
}

// current reports whether session is still the registered one (not closed
// or replaced since).
func (s *shortcutPortal) current(session dbus.ObjectPath) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.session == session
}

// dispatch turns the session's signals into handler calls until the
// connection closes.
func (s *shortcutPortal) dispatch(session dbus.ObjectPath, signals chan *dbus.Signal, handler func(HotkeyAction, bool)) {
	for sig := range signals {
		switch sig.Name {
		case portalSession + ".Closed":
			if sig.Path == session {
				s.update(session, func(st *PortalShortcutsState) {
					*st = PortalShortcutsState{Error: "the desktop closed the shortcut session"}
				})
			}
			continue
		}
		if sig.Path != portalPath || len(sig.Body) < 2 || sig.Body[0] != session {
			continue
		}
		switch sig.Name {
		case globalShortcuts + ".Activated", globalShortcuts + ".Deactivated":
			if id, ok := sig.Body[1].(string); ok {
				handler(HotkeyAction(id), sig.Name == globalShortcuts+".Activated")
			}
		case globalShortcuts + ".ShortcutsChanged":
			v := portalTriggers(dbus.MakeVariant(sig.Body[1]))
			s.update(session, func(st *PortalShortcutsState) { st.Shortcuts, st.Assigned = v, anyTrigger(v) })
		}
	}
}

// portalTriggers reads the a(sa{sv}) shortcut list the portal returns.
func portalTriggers(v dbus.Variant) []PortalShortcut {
	var list []shortcutSpec
	if dbus.Store([]any{v.Value()}, &list) != nil {
		return nil
	}
	out := make([]PortalShortcut, 0, len(list))
	for _, it := range list {
		trigger, _ := it.Opts["trigger_description"].Value().(string)
		out = append(out, PortalShortcut{Action: HotkeyAction(it.ID), Trigger: trigger})
	}
	return out
}

// anyTrigger reports whether the desktop assigned a key to any shortcut.
func anyTrigger(list []PortalShortcut) bool {
	return slices.ContainsFunc(list, func(s PortalShortcut) bool { return s.Trigger != "" })
}

func (s *shortcutPortal) unregister() {
	s.regMu.Lock()
	defer s.regMu.Unlock()
	s.closeSession()
}

func (s *shortcutPortal) closeSession() {
	s.mu.Lock()
	p, session := s.p, s.session
	s.p, s.session = nil, ""
	s.state = PortalShortcutsState{}
	s.mu.Unlock()
	if p != nil {
		p.closeSession(session)
		p.close()
	}
}
