package main

import (
	"context"
	"errors"
	"os"

	"github.com/alecthomas/kingpin/v2"

	"github.com/xconnio/deskconn/internal/common"
	"github.com/xconnio/deskconn/internal/deskconn"
)

type openCommands struct {
	open *kingpin.CmdClause
	path *string
}

func registerOpenCommands(app *kingpin.Application) *openCommands {
	cmd := app.Command("open", "Open a file or folder on the device showing this DeskConn terminal")
	return &openCommands{
		open: cmd,
		// Without completions of its own, the shell completes it as a local path.
		path: cmd.Arg("path", "File or folder on this machine").Required().String(),
	}
}

func dispatchOpenCommand(parsedCmd string, cmds *openCommands, cfgDirectory string) bool {
	if parsedCmd != cmds.open.FullCommand() {
		return false
	}
	exitOnErr(runOpen(cfgDirectory, *cmds.path))
	return true
}

func runOpen(cfgDirectory, path string) error {
	session := os.Getenv(common.TerminalSessionEnv)
	if session == "" {
		//nolint:staticcheck // two sentences, shown to the user as they are
		return errors.New("Not in a Deskconn terminal. Open a new one and try again.")
	}
	return wampError(deskconn.OpenOnDevice(context.Background(), cfgDirectory, session, path))
}
