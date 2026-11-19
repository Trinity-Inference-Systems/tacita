//go:build !linux

package main

// activeUnit is "": only Linux runs Tacita as a systemd unit.
func activeUnit() string { return "" }

// startService reports false: Tacita starts itself outside Linux.
func startService() (bool, error) { return false, nil }
