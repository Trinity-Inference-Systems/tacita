package daemon

import (
	"errors"
	"time"
)

var (
	// ErrNothingHeard means a finished session produced no text.
	ErrNothingHeard = errors.New("nothing was transcribed")
	// ErrCancelled means the session was discarded before it finished.
	ErrCancelled = errors.New("the session was cancelled")
)

// Printed is a finished session's result handed to the caller that
// finished it instead of being pasted.
type Printed struct {
	Text string // dictation text, collaborative draft or meeting notes path
	Err  error  // why there is no Text
}

// PrintRequest is a command whose finished session is returned rather than
// pasted.
type PrintRequest struct {
	result chan Printed  // one result; closed unsent when the command finished nothing
	ack    chan bool     // the caller's answer to Delivered
	gone   chan struct{} // closed when the caller stops waiting
}

// Print queues a control command like Send. When that command finishes a
// session, the session's result goes to the returned request instead of
// the focused window.
func (d *Daemon) Print(name string) *PrintRequest {
	r := &PrintRequest{result: make(chan Printed, 1), ack: make(chan bool, 1), gone: make(chan struct{})}
	select {
	case d.ctl <- command{name: name, print: r}:
	default:
		d.log.Printf("control queue full; dropped %s", name)
		r.result <- Printed{Err: errors.New("dictatr is busy; try again")}
	}
	return r
}

// Wait returns the result of the session the command finished. finished is
// false when the command finished nothing (it started a session, or none
// was active). When the result has Text, the caller must report with
// Delivered whether the text reached its destination.
func (r *PrintRequest) Wait(timeout time.Duration) (res Printed, finished bool) {
	t := time.NewTimer(timeout)
	defer t.Stop()
	select {
	case res, ok := <-r.result:
		return res, ok
	case <-t.C:
		close(r.gone)
		return Printed{Err: errors.New("timed out waiting for the transcript; it stays recoverable")}, true
	}
}

// Delivered reports whether the text from Wait reached the caller. Text
// that did not stays recoverable like a failed paste.
func (r *PrintRequest) Delivered(ok bool) {
	select {
	case r.ack <- ok:
	default:
	}
}

// deliver hands p to the waiting caller and reports whether its text
// arrived. Only the first result of a request is sent.
func (r *PrintRequest) deliver(p Printed) bool {
	r.result <- p
	if p.Err != nil {
		return false
	}
	select {
	case ok := <-r.ack:
		return ok
	case <-r.gone:
		return false
	}
}

// attachPrint routes the current session's result to r.
func (d *Daemon) attachPrint(r *PrintRequest) {
	d.mu.Lock()
	d.printReq, d.printToken = r, d.token
	d.mu.Unlock()
}

// takePrint detaches the request waiting for the session token, if any.
func (d *Daemon) takePrint(token int64) *PrintRequest {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.takePrintLocked(token)
}

func (d *Daemon) takePrintLocked(token int64) *PrintRequest {
	r := d.printReq
	if r == nil || d.printToken != token {
		return nil
	}
	d.printReq = nil
	return r
}

// failPrint ends the wait of the session's caller, if any, with err.
func (d *Daemon) failPrint(token int64, err error) {
	if r := d.takePrint(token); r != nil {
		r.deliver(Printed{Err: err})
	}
}
