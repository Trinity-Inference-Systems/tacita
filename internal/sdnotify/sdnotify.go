// Package sdnotify tells systemd about the service's state (sd_notify(3))
// without linking libsystemd.
package sdnotify

import (
	"fmt"
	"net"
	"os"
)

// Notify sends state, such as "READY=1" or "STOPPING=1", to the service
// manager socket named by $NOTIFY_SOCKET: a path, or an abstract socket
// written with a leading "@". Without the variable it does nothing.
func Notify(state string) error {
	addr := os.Getenv("NOTIFY_SOCKET")
	if addr == "" {
		return nil
	}
	if addr[0] != '/' && addr[0] != '@' {
		return fmt.Errorf("unsupported NOTIFY_SOCKET %q", addr)
	}
	// Go maps a leading "@" to the Linux abstract namespace.
	conn, err := net.DialUnix("unixgram", nil, &net.UnixAddr{Name: addr, Net: "unixgram"})
	if err != nil {
		return fmt.Errorf("notify systemd: %w", err)
	}
	defer conn.Close()
	if _, err := conn.Write([]byte(state)); err != nil {
		return fmt.Errorf("notify systemd: %w", err)
	}
	return nil
}
