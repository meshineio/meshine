package userd

import (
	"context"

	"github.com/xconnio/deskconn/internal/common"
	"github.com/xconnio/xconn/bindings/go"
)

// systemServiceID is the version of the system service its clients must ask for.
const systemServiceID = "io.meshine.system/1"

// systemProcesses is how many processes the system service lists, those using the most memory.
const systemProcesses = 20

// systemSnapshot is what ProcedureProcessSnapshot returns: the system service's properties.
type systemSnapshot struct {
	ProcessCount int             `json:"processCount"`
	Processes    []systemProcess `json:"processes"`
}

// systemProcess leaves out a process's command line, path and owner, which may be private.
type systemProcess struct {
	PID       int32  `json:"pid"`
	Name      string `json:"name"`
	MemoryMiB uint64 `json:"memoryMiB"`
}

// handleRuntimeDescribe lists the services of the enabled apps (see ProcedureRuntimeDescribe).
func (d *Deskconn) handleRuntimeDescribe(_ context.Context, inv *xconn.Invocation) *xconn.Result {
	enc, errResult := d.callerKeys(inv)
	if errResult != nil {
		return errResult
	}
	services := []any{}
	if d.capabilities.enabled(resourceMonitorAppID) {
		services = append(services, map[string]any{
			"capability": resourceMonitorAppID,
			"service": map[string]any{
				"id": systemServiceID,
				"properties": map[string]any{
					"processCount": map[string]any{"type": "integer", "min": 0},
					"processes":    map[string]any{"type": "list"},
				},
			},
			"snapshot": common.ProcedureProcessSnapshot,
		})
	}
	return encryptResult(enc, services)
}

func (d *Deskconn) handleProcessSnapshot(_ context.Context, inv *xconn.Invocation) *xconn.Result {
	enc, errResult := d.callerKeys(inv)
	if errResult != nil {
		return errResult
	}
	infos, err := d.processes.List()
	if err != nil {
		return xconn.NewResultError(common.ErrOperationFailed, err.Error())
	}
	page := PageProcesses(infos, common.ProcessListArgs{Limit: systemProcesses, Sort: common.ProcessSortMem})
	snapshot := systemSnapshot{ProcessCount: page.Total, Processes: make([]systemProcess, 0, len(page.Processes))}
	for _, info := range page.Processes {
		snapshot.Processes = append(snapshot.Processes,
			systemProcess{PID: info.PID, Name: info.Name, MemoryMiB: info.MemRSS >> 20})
	}
	return encryptResult(enc, snapshot)
}
