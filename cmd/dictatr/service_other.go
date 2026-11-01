//go:build !linux

package main

// activeUnit is "": only Linux runs Dictatr as a systemd unit.
func activeUnit() string { return "" }

// startService reports false: Dictatr starts itself outside Linux.
func startService() (bool, error) { return false, nil }
