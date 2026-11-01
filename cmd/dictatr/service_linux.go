package main

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"gitlab.com/integral-inference/dictatr/internal/control"
	"gitlab.com/integral-inference/dictatr/internal/platform"
)

// serviceUnit is the systemd user unit that supervises Dictatr;
// DICTATR_SYSTEMD_UNIT names another (tests use a scratch unit).
func serviceUnit() string {
	if u := os.Getenv("DICTATR_SYSTEMD_UNIT"); u != "" {
		return u
	}
	return "dictatr.service"
}

type unitState struct {
	load, active string
	pid          int
}

func queryUnit(unit string) (unitState, bool) {
	out, err := exec.Command("systemctl", "--user", "show", "--property=LoadState,ActiveState,MainPID", "--", unit).Output()
	if err != nil {
		return unitState{}, false
	}
	var st unitState
	for _, line := range strings.Split(string(out), "\n") {
		k, v, _ := strings.Cut(line, "=")
		switch k {
		case "LoadState":
			st.load = v
		case "ActiveState":
			st.active = v
		case "MainPID":
			st.pid, _ = strconv.Atoi(v)
		}
	}
	return st, true
}

// activeUnit names the systemd unit when it is running Dictatr, else "".
func activeUnit() string {
	unit := serviceUnit()
	if st, ok := queryUnit(unit); ok && st.active == "active" {
		return unit
	}
	return ""
}

// startService runs Dictatr under its systemd user unit when the unit is
// installed, handing it this session's display variables through
// session.env. A unit already running on this display makes the pill
// identify itself; one running on another display restarts into this one.
// It reports false, doing nothing, when there is no unit to use.
func startService() (bool, error) {
	unit := serviceUnit()
	st, ok := queryUnit(unit)
	if !ok || st.load != "loaded" {
		return false, nil
	}
	running := control.Running()
	verb := "start"
	switch {
	case running && st.active != "active":
		return false, nil // a Dictatr outside the unit holds the instance lock
	case running && platform.SameSession(st.pid):
		_, _ = control.Send("identify", "")
		return true, nil
	case running:
		fmt.Println("Moving Dictatr to this session")
		verb = "restart"
	case st.active == "active":
		verb = "restart" // the unit's process stopped answering
	}
	if err := platform.WriteSessionEnv(); err != nil {
		return true, err
	}
	cmd := exec.Command("systemctl", "--user", verb, "--", unit)
	cmd.Stderr = os.Stderr
	// Type=notify: systemctl returns once Dictatr's control socket answers.
	if err := cmd.Run(); err != nil {
		return true, fmt.Errorf("systemctl --user %s %s: %v; see journalctl --user -u %s", verb, unit, err, unit)
	}
	if !waitRunning(30 * time.Second) {
		return true, fmt.Errorf("%s started but Dictatr does not answer; see journalctl --user -u %s", unit, unit)
	}
	return true, nil
}
