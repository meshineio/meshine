package userd

import (
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/xconnio/deskconn/internal/common"
)

// hastyConn gives up on a read long before a real stream would.
type hastyConn struct{ net.Conn }

func (c hastyConn) SetReadDeadline(deadline time.Time) error {
	if !deadline.IsZero() {
		deadline = time.Now().Add(100 * time.Millisecond)
	}
	return c.Conn.SetReadDeadline(deadline)
}

// The idle timeout is for the wait between requests, not for a request's data, which may take
// longer than that to arrive over a slow connection.
func TestStreamSessionWaitsForSlowData(t *testing.T) {
	path := filepath.Join(t.TempDir(), "file.txt")
	require.NoError(t, os.WriteFile(path, make([]byte, 10), 0600))
	client, server := net.Pipe()
	defer client.Close()
	require.NoError(t, client.SetDeadline(time.Now().Add(5*time.Second)))

	key := make([]byte, 32)
	write := func(offset int64) common.FSRequest {
		return common.FSRequest{Op: common.FSOpWrite, Path: path, Offset: offset, Length: 5}
	}
	go func() {
		defer server.Close()
		streamServeSession(hastyConn{server}, write(0), key, key)
	}()

	for i, data := range []string{"hello", "world"} {
		if i > 0 {
			require.NoError(t, common.WriteEncryptedMsg(client, write(5), key))
		}
		var resp common.FSResponse
		require.NoError(t, common.ReadEncryptedMsg(client, &resp, key))
		require.True(t, resp.OK, resp.Err)
		time.Sleep(300 * time.Millisecond)
		require.NoError(t, common.CopyEncrypted(client, strings.NewReader(data), 5, key, nil))
		require.NoError(t, common.ReadEncryptedMsg(client, &resp, key))
		require.True(t, resp.OK, resp.Err)
	}

	written, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, "helloworld", string(written))
}
