package db

import (
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/open-quant-cn/quant-desk/server/common/dbs"
	"github.com/open-quant-cn/quant-desk/server/conf"
	"github.com/stretchr/testify/require"
)

func TestNewDatabasesInitializesSQLite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "quant-desk.db")
	databases, err := NewDatabases(&dbs.DBConfig{
		DSN:      "sqlite://" + path,
		LogLevel: "silent",
	})
	require.NoError(t, err)
	require.NotNil(t, databases.DB)

	var result int
	require.NoError(t, databases.DB.Raw("SELECT 1").Scan(&result).Error)
	require.Equal(t, 1, result)
	_, err = os.Stat(path)
	require.NoError(t, err)
	require.NoError(t, databases.Close())
}

func TestNewDatabasesSupportsInMemorySQLite(t *testing.T) {
	databases, err := NewDatabases(&dbs.DBConfig{
		DSN:      "sqlite://:memory:",
		LogLevel: "silent",
	})
	require.NoError(t, err)
	require.NotNil(t, databases.DB)
	require.NoError(t, databases.Close())
}

func TestNewDatabasesPersistsSQLiteAfterReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "quant-desk.db")
	cfg := &dbs.DBConfig{DSN: "sqlite://" + path, LogLevel: "silent"}
	databases, err := NewDatabases(cfg)
	require.NoError(t, err)
	require.NoError(t, databases.DB.Exec("CREATE TABLE persisted_records (value TEXT NOT NULL)").Error)
	require.NoError(t, databases.DB.Exec("INSERT INTO persisted_records (value) VALUES (?)", "persisted").Error)
	require.NoError(t, databases.Close())

	reopened, err := NewDatabases(cfg)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, reopened.Close()) })
	var value string
	require.NoError(t, reopened.DB.Raw("SELECT value FROM persisted_records").Scan(&value).Error)
	require.Equal(t, "persisted", value)
}

func TestNewDatabasesRejectsInvalidConfig(t *testing.T) {
	_, err := NewDatabases(&dbs.DBConfig{})
	require.Error(t, err)
	_, err = NewDatabases(&dbs.DBConfig{DSN: "unsupported://test.db"})
	require.Error(t, err)
}

func TestMustInitPanicsForInvalidConfig(t *testing.T) {
	replaceCurrentForTest(t)
	require.Panics(t, func() {
		MustInit(&dbs.DBConfig{DSN: "unsupported://test.db"})
	})
	require.Panics(t, func() { MustGet() })
	require.NotPanics(t, func() {
		MustInit(&dbs.DBConfig{DSN: "sqlite://:memory:", LogLevel: "silent"})
	})
}

func TestMustInitUsesDefaultConfig(t *testing.T) {
	replaceCurrentForTest(t)
	t.Chdir(t.TempDir())
	cfg := conf.DefaultDB()
	databases := MustInit(&cfg)
	require.NoError(t, databases.Close())
	_, err := os.Stat(filepath.Join("data", "quant-desk.db"))
	require.NoError(t, err)
}

func TestMustInitAndMustGet(t *testing.T) {
	replaceCurrentForTest(t)
	databases := MustInit(&dbs.DBConfig{
		DSN:      "sqlite://:memory:",
		LogLevel: "silent",
	})
	require.NotNil(t, databases.DB)
	require.Same(t, databases, MustGet())
	require.NoError(t, MustGet().DB.Exec("CREATE TABLE business_records (id INTEGER PRIMARY KEY)").Error)

	second := MustInit(&dbs.DBConfig{
		DSN:      "sqlite://ignored.db",
		LogLevel: "silent",
	})
	require.Same(t, databases, second)
}

func TestMustGetBeforeInit(t *testing.T) {
	replaceCurrentForTest(t)
	require.PanicsWithValue(t, "database is not initialized; call db.MustInit during server startup", func() {
		MustGet()
	})
}

func TestMustInitIsConcurrentSafe(t *testing.T) {
	replaceCurrentForTest(t)
	const goroutines = 8
	instances := make(chan *Databases, goroutines)
	var waitGroup sync.WaitGroup
	for range goroutines {
		waitGroup.Add(1)
		go func() {
			defer waitGroup.Done()
			instances <- MustInit(&dbs.DBConfig{
				DSN:      "sqlite://:memory:",
				LogLevel: "silent",
			})
		}()
	}
	waitGroup.Wait()
	close(instances)

	first := MustGet()
	for instance := range instances {
		require.Same(t, first, instance)
	}
}

func TestMustInitDoesNotReopenDatabase(t *testing.T) {
	replaceCurrentForTest(t)
	MustInit(&dbs.DBConfig{DSN: "sqlite://:memory:", LogLevel: "silent"})
	databases := MustGet()
	require.Same(t, MustGet(), MustInit(&dbs.DBConfig{DSN: "unsupported://test.db"}))
	require.NoError(t, databases.DB.Exec("CREATE TABLE IF NOT EXISTS singleton_checks (id INTEGER PRIMARY KEY)").Error)
}

func replaceCurrentForTest(t *testing.T) {
	t.Helper()
	currentMu.Lock()
	previous := current
	current = nil
	currentMu.Unlock()
	t.Cleanup(func() {
		currentMu.Lock()
		defer currentMu.Unlock()
		if current != nil {
			require.NoError(t, current.Close())
		}
		current = previous
	})
}
