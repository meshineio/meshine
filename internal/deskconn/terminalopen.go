package deskconn

import (
	"context"
	"os"
	"path/filepath"
	"time"

	"github.com/xconnio/deskconn/internal/common"
	"github.com/xconnio/deskconn/internal/connectivity"
)

// terminalOpenTimeout bounds handing a path to the device, whose connection may have stalled.
const terminalOpenTimeout = 15 * time.Second

// OpenOnDevice has the device attached to this machine's persistent terminal session open path,
// a file or folder here. It returns once the device is sent the path.
func OpenOnDevice(ctx context.Context, cfgDirectory, session, path string) error {
	if _, err := os.Stat(path); err != nil {
		return err
	}
	path, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, terminalOpenTimeout)
	defer cancel()
	daemon, err := connectivity.ConnectDaemon(ctx, cfgDirectory)
	if err != nil {
		return err
	}
	defer func() { _ = daemon.Leave() }()
	return daemon.Call(common.ProcedureTerminalOpen).Args(session, path).SendContext(ctx).Err
}
