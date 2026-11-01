// Package control is the daemon's local control socket: newline-delimited
// JSON requests over a private Unix-domain socket (AF_UNIX, which Windows
// 10 and later also provide). Desktop shortcuts, the CLI and Settings use
// it to send push/toggle/cancel and to read status.
package control

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"time"

	"gitlab.com/integral-inference/dictatr/internal/paths"
)

// Request is one command. Print asks for the result of the session the
// command finishes instead of a paste (see PrintTimeout).
type Request struct {
	Cmd   string `json:"cmd"`
	Arg   string `json:"arg,omitempty"`
	Print bool   `json:"print,omitempty"`
}

// PrintTimeout bounds how long a handler waits for a printed session: the
// final decode and polish of a dictation, or the speaker labelling and
// summary of an hour-long meeting.
const PrintTimeout = 15 * time.Minute

// Confirmer is implemented by handler data that must learn whether its
// reply reached the client (a transcript handed over instead of pasted).
type Confirmer interface {
	Confirm(delivered bool)
}

// Response answers a Request.
type Response struct {
	OK    bool            `json:"ok"`
	Error string          `json:"error,omitempty"`
	Data  json.RawMessage `json:"data,omitempty"`
}

// ErrNotRunning means no daemon answered.
var ErrNotRunning = errors.New("dictatr is not running")

// ErrAlreadyRunning means another daemon owns the socket.
var ErrAlreadyRunning = errors.New("dictatr is already running")

// Handler executes one request and returns data to encode (may be nil).
type Handler func(Request) (any, error)

// Server accepts control connections.
type Server struct {
	ln   net.Listener
	lock *os.File
	path string
}

// Listen claims the single-instance lock and the socket.
func Listen(handler Handler) (*Server, error) {
	path := paths.SocketPath()
	if err := paths.PrivateDir(filepath.Dir(path)); err != nil {
		return nil, err
	}
	lock, err := acquireLock(paths.LockPath())
	if err != nil {
		return nil, err
	}
	if _, err := os.Lstat(path); err == nil {
		if c, err := net.DialTimeout("unix", path, 500*time.Millisecond); err == nil {
			c.Close()
			lock.Close()
			return nil, ErrAlreadyRunning
		}
		_ = os.Remove(path) // stale socket from a crashed daemon
	}
	ln, err := listenPrivate(path)
	if err != nil {
		lock.Close()
		return nil, err
	}
	s := &Server{ln: ln, lock: lock, path: path}
	go s.serve(handler)
	return s, nil
}

func acquireLock(path string) (*os.File, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := lockFile(f); err != nil {
		f.Close()
		return nil, ErrAlreadyRunning
	}
	return f, nil
}

func (s *Server) serve(handler Handler) {
	for {
		conn, err := s.ln.Accept()
		if err != nil {
			return
		}
		go func() {
			defer conn.Close()
			_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
			line, err := bufio.NewReader(conn).ReadBytes('\n')
			if err != nil && len(line) == 0 {
				return
			}
			var req Request
			var data any
			resp := Response{OK: true}
			if err := json.Unmarshal(line, &req); err != nil || req.Cmd == "" {
				resp = Response{Error: "malformed request"}
			} else if data, err = handler(req); err != nil {
				resp = Response{Error: err.Error()}
			} else if data != nil {
				resp.Data, _ = json.Marshal(data)
			}
			out, _ := json.Marshal(resp)
			// A printing handler may have waited far longer than the read deadline.
			_ = conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
			_, err = conn.Write(append(out, '\n'))
			if c, ok := data.(Confirmer); ok {
				c.Confirm(err == nil)
			}
		}()
	}
}

// Close stops accepting connections and releases the instance lock.
func (s *Server) Close() {
	_ = s.ln.Close()
	_ = os.Remove(s.path)
	_ = s.lock.Close()
}

// Send delivers one command to the running daemon.
func Send(cmd, arg string) (Response, error) {
	return call(Request{Cmd: cmd, Arg: arg}, 10*time.Second)
}

// Print delivers a command and, when it finishes a session, waits for that
// session's result instead of a paste.
func Print(cmd string) (Response, error) {
	return call(Request{Cmd: cmd, Print: true}, PrintTimeout+30*time.Second)
}

func call(r Request, timeout time.Duration) (Response, error) {
	conn, err := net.DialTimeout("unix", paths.SocketPath(), time.Second)
	if err != nil {
		return Response{}, ErrNotRunning
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(timeout))
	req, _ := json.Marshal(r)
	if _, err := conn.Write(append(req, '\n')); err != nil {
		return Response{}, err
	}
	line, err := bufio.NewReader(conn).ReadBytes('\n')
	if err != nil {
		return Response{}, fmt.Errorf("no reply from dictatr: %w", err)
	}
	var resp Response
	if err := json.Unmarshal(line, &resp); err != nil {
		return Response{}, errors.New("malformed reply from dictatr")
	}
	if !resp.OK {
		return resp, errors.New(resp.Error)
	}
	return resp, nil
}

// Running reports whether a daemon answers on the socket.
func Running() bool {
	_, err := Send("ping", "")
	return err == nil
}
