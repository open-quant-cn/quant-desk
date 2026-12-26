package cmd

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"net/http"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"

	infradb "github.com/open-quant-cn/quant-desk/server/infra/db"
)

func TestServeInitializesConfiguredDatabase(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	port := listener.Addr().(*net.TCPAddr).Port
	require.NoError(t, listener.Close())

	workingDir := t.TempDir()
	t.Chdir(workingDir)
	t.Setenv("HOME", workingDir)
	t.Setenv("QUANT_DESK_SERVER_HOST", "127.0.0.1")
	t.Setenv("QUANT_DESK_SERVER_PORT", strconv.Itoa(port))
	t.Setenv("QUANT_DESK_SERVER_DB_DSN", "sqlite://data/serve-test.db")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	serveCmd.SetContext(ctx)
	t.Cleanup(func() { serveCmd.SetContext(context.Background()) })
	errCh := make(chan error, 1)
	go func() {
		errCh <- serveCmd.RunE(serveCmd, nil)
	}()

	url := fmt.Sprintf("http://127.0.0.1:%d/health", port)
	require.Eventually(t, func() bool {
		resp, err := http.Get(url)
		if err != nil {
			return false
		}
		defer func() { _ = resp.Body.Close() }()
		return resp.StatusCode == http.StatusOK
	}, 5*time.Second, 20*time.Millisecond)
	require.NotNil(t, infradb.MustGet().DB)
	var result int
	require.NoError(t, infradb.MustGet().DB.Raw("SELECT 1").Scan(&result).Error)
	require.Equal(t, 1, result)
	cancel()
	select {
	case err := <-errCh:
		require.NoError(t, err)
	case <-time.After(5 * time.Second):
		t.Fatal("server did not stop after context cancellation")
	}
	database, err := sql.Open("sqlite", filepath.Join(workingDir, "data", "serve-test.db"))
	require.NoError(t, err)
	defer func() { require.NoError(t, database.Close()) }()
	_, err = database.Exec("CREATE TABLE startup_checks (id INTEGER PRIMARY KEY)")
	require.NoError(t, err)
}
