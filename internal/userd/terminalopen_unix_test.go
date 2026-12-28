//go:build linux || darwin

package userd_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/xconnio/deskconn/internal/common"
	xconnd "github.com/xconnio/deskconn/internal/connectivity"
	"github.com/xconnio/deskconn/internal/deskconn"
	"github.com/xconnio/deskconn/internal/userd"
)

// serveTerminalOpen serves d's desk open procedure on cfg's local socket, as the daemon does.
func serveTerminalOpen(t *testing.T, d *userd.Deskconn, cfg string) {
	t.Helper()
	router, listener, session, err := xconnd.StartAppLayer(common.LocalRealm, filepath.Join(cfg, "deskconn.sock"))
	require.NoError(t, err)
	t.Cleanup(router.Close)
	t.Cleanup(func() { _ = listener.Close() })
	require.NoError(t, session.Register(common.ProcedureTerminalOpen, userd.TerminalOpenHandler(d)).Send().Err)
}

// openedPath reads ts until it's asked to open a path.
func openedPath(t *testing.T, ts *deskconn.TerminalStream) string {
	t.Helper()
	paths := make(chan string, 1)
	go func() {
		defer close(paths)
		for {
			_, msg, _, err := ts.Recv()
			if err != nil {
				return
			}
			if msg.Op == common.TerminalOpOpen {
				paths <- msg.Path
				return
			}
		}
	}()
	select {
	case path, ok := <-paths:
		require.True(t, ok, "the attachment ended")
		return path
	case <-time.After(terminalWait):
	}
	require.Fail(t, "no path to open arrived")
	return ""
}

func TestTerminalOpen(t *testing.T) {
	d, cfg := terminalDaemon(t)
	serveTerminalOpen(t, d, cfg)
	dir := t.TempDir()
	file := filepath.Join(dir, "foo.png")
	require.NoError(t, os.WriteFile(file, nil, 0o600))
	t.Chdir(dir)

	// The daemon having been started in a session itself doesn't matter.
	t.Setenv(common.TerminalSessionEnv, "stale")
	first, reply, err := openTerminal(t, d, terminalOwner, createTerminal())
	require.NoError(t, err)
	// A program run by the shell, without a terminal of its own, has the session's ID.
	idFile := filepath.Join(dir, "id")
	require.NoError(t, first.SendInput([]byte(
		"sh -c 'printenv "+common.TerminalSessionEnv+"' </dev/null >"+idFile+".tmp 2>&1; mv "+idFile+".tmp "+idFile+"\n")))
	go func() { _ = deskconn.OpenOnDevice(t.Context(), cfg, reply.Session, "foo.png") }()
	require.Equal(t, file, openedPath(t, first))
	require.Eventually(t, func() bool {
		id, err := os.ReadFile(idFile)
		return err == nil && strings.TrimSpace(string(id)) == reply.Session
	}, terminalWait, 50*time.Millisecond)

	// The session moves to another device: it's asked from then on.
	displaced := watchTerminal(first)
	second, _, err := openTerminal(t, d, terminalOwner, common.TerminalControlMsg{Op: common.TerminalOpAttach,
		Session: reply.Session, Takeover: true})
	require.NoError(t, err)
	<-displaced.ended
	go func() { _ = deskconn.OpenOnDevice(t.Context(), cfg, reply.Session, dir) }()
	require.Equal(t, dir, openedPath(t, second))
	second.Close()
}

func TestTerminalOpenWithoutDevice(t *testing.T) {
	d, cfg := terminalDaemon(t)
	serveTerminalOpen(t, d, cfg)
	dir := t.TempDir()
	ts, reply, err := openTerminal(t, d, terminalOwner, createTerminal())
	require.NoError(t, err)

	err = deskconn.OpenOnDevice(t.Context(), cfg, reply.Session, filepath.Join(dir, "missing"))
	require.ErrorIs(t, err, os.ErrNotExist)

	ts.Close()
	require.Eventually(t, func() bool {
		err := deskconn.OpenOnDevice(t.Context(), cfg, reply.Session, dir)
		return err != nil && strings.Contains(err.Error(), "No device is showing this terminal.")
	}, terminalWait, 50*time.Millisecond)

	ts, _, err = openTerminal(t, d, terminalOwner,
		common.TerminalControlMsg{Op: common.TerminalOpTerminate, Session: reply.Session})
	require.NoError(t, err)
	ts.Close()
	for _, session := range []string{reply.Session, "../not-an-id"} {
		err = deskconn.OpenOnDevice(t.Context(), cfg, session, dir)
		require.ErrorContains(t, err, "This terminal session has ended.")
	}
}
