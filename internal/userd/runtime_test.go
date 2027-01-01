package userd_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/xconnio/deskconn/internal/common"
	"github.com/xconnio/deskconn/internal/userd"
)

func TestSystemService(t *testing.T) {
	callee, caller := setupManager(t)
	require.NoError(t, userd.NewDeskconn(false, t.TempDir()).Register(callee))

	type description struct {
		Capability string `json:"capability"`
		Service    struct {
			ID         string                    `json:"id"`
			Properties map[string]map[string]any `json:"properties"`
		} `json:"service"`
		Snapshot string `json:"snapshot"`
	}
	var services []description
	require.NoError(t, appCall(caller, common.ProcedureRuntimeDescribe, nil, &services))
	require.Len(t, services, 1)
	require.Equal(t, "resource-monitor", services[0].Capability)
	require.Equal(t, "io.meshine.system/1", services[0].Service.ID)

	var snapshot map[string]any
	require.NoError(t, appCall(caller, services[0].Snapshot, nil, &snapshot))
	require.Len(t, snapshot, len(services[0].Service.Properties), "a snapshot has every property")
	require.Greater(t, snapshot["processCount"], float64(1))
	processes, ok := snapshot["processes"].([]any)
	require.True(t, ok)
	require.NotEmpty(t, processes)
	require.LessOrEqual(t, len(processes), 20)
	for _, process := range processes {
		fields, ok := process.(map[string]any)
		require.True(t, ok)
		// Command lines, paths and owners stay on the machine.
		require.Len(t, fields, 3)
		require.Contains(t, fields, "pid")
		require.Contains(t, fields, "name")
		require.Contains(t, fields, "memoryMiB")
	}

	require.NoError(t, setApp(caller, "resource-monitor", false))
	require.ErrorContains(t, appCall(caller, common.ProcedureProcessSnapshot, nil, nil), common.ErrNoSuchProcedure)
	services = nil
	require.NoError(t, appCall(caller, common.ProcedureRuntimeDescribe, nil, &services))
	require.Empty(t, services)
}

func TestManifestUses(t *testing.T) {
	callee, caller := setupManager(t)
	require.NoError(t, userd.NewDeskconn(false, t.TempDir()).Register(callee))
	files := map[string]string{
		"app.yaml": `app: {id: processes, name: Processes}
api: {key_exchange: com.deskconn.key.exchange}
requires: [resource-monitor]
uses: {system: io.meshine.system/1}
entry_screen: main
screens: [main.yaml]
`,
		"main.yaml": "id: main\nbody: {type: text, text: Ready}\n",
	}
	require.NoError(t, registerManifest(caller, files))
	app := findApp(t, caller, "processes")
	require.NotNil(t, app)
	require.Equal(t, map[string]string{"system": "io.meshine.system/1"}, app.Uses)
	require.Nil(t, findApp(t, caller, "resource-monitor").Uses)

	manifest := files["app.yaml"]
	for _, requires := range []string{"", "requires: [resource-monitor, files]\n"} {
		files["app.yaml"] = strings.Replace(manifest, "requires: [resource-monitor]\n", requires, 1)
		require.ErrorContains(t, registerManifest(caller, files), "exactly one app in requires")
	}

	files["app.yaml"] = strings.Replace(manifest, "{system: io.meshine.system/1}", "[io.meshine.system/1]", 1)
	require.Error(t, registerManifest(caller, files))
}
