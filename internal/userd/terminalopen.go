package userd

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"sync"

	"github.com/xconnio/deskconn/internal/common"
	"github.com/xconnio/deskconn/internal/terminal"
	"github.com/xconnio/xconn/bindings/go"
)

// terminalDevices are the clients attached to persistent terminals through this daemon, by
// session ID.
type terminalDevices struct {
	mu sync.Mutex
	// streams has a session's newest attachment last. One taken over may still be there, until
	// it's done.
	streams map[string][]*terminalStream
}

func (t *terminalDevices) add(session string, ts *terminalStream) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.streams == nil {
		t.streams = make(map[string][]*terminalStream)
	}
	t.streams[session] = append(t.streams[session], ts)
}

func (t *terminalDevices) remove(session string, ts *terminalStream) {
	t.mu.Lock()
	defer t.mu.Unlock()
	left := slices.DeleteFunc(t.streams[session], func(other *terminalStream) bool { return other == ts })
	if len(left) == 0 {
		delete(t.streams, session)
		return
	}
	t.streams[session] = left
}

// current is the client attached to session, or nil.
func (t *terminalDevices) current(session string) *terminalStream {
	t.mu.Lock()
	defer t.mu.Unlock()
	streams := t.streams[session]
	if len(streams) == 0 {
		return nil
	}
	return streams[len(streams)-1]
}

// TerminalOpenHandler serves common.ProcedureTerminalOpen. Only the local socket reaches it, and
// whoever does is the user the sessions run as, so it doesn't check the session's owner.
func TerminalOpenHandler(d *Deskconn) xconn.InvocationHandler {
	return func(ctx context.Context, inv *xconn.Invocation) *xconn.Result {
		session, err := inv.ArgString(0)
		if err != nil {
			return xconn.NewResultError(common.ErrInvalidArgument, err.Error())
		}
		path, err := inv.ArgString(1)
		if err != nil {
			return xconn.NewResultError(common.ErrInvalidArgument, err.Error())
		}
		if !filepath.IsAbs(path) {
			return xconn.NewResultError(common.ErrInvalidArgument, "the path must be absolute")
		}
		device := d.terminalDevices.current(session)
		if device != nil && device.sendControl(common.TerminalControlMsg{Op: common.TerminalOpOpen, Path: path}) == nil {
			return xconn.NewResult()
		}
		if errors.Is(d.terminals.Check(ctx, session), terminal.ErrNotFound) {
			return xconn.NewResultError(common.ErrOperationFailed, "This terminal session has ended.")
		}
		return xconn.NewResultError(common.ErrOperationFailed, "No device is showing this terminal.")
	}
}
