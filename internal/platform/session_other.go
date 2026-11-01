//go:build !linux

package platform

// RepairSession is a no-op: only Linux runs Dictatr as a systemd unit that
// can inherit a stale session environment.
func RepairSession(func(format string, args ...any)) {}
