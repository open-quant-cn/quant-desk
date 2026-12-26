package dbs

import (
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"

	mysqlDriver "github.com/go-sql-driver/mysql"
	"github.com/golang-migrate/migrate/v4"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm/logger"
)

func TestNewDBAndMigratorIntegration(t *testing.T) {
	migrationDir := t.TempDir()
	migrationSQL := "CREATE TABLE db_integration_records (id BIGINT PRIMARY KEY);"
	require.NoError(t, os.WriteFile(filepath.Join(migrationDir, "001_create_records.up.sql"), []byte(migrationSQL), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(migrationDir, "001_create_records.down.sql"), []byte("DROP TABLE db_integration_records;"), 0o600))

	tests := []struct {
		name             string
		dsn              string
		migrationDir     string
		tableName        string
		databaseSQL      string
		requiresServices bool
	}{
		{
			name:             "mysql",
			dsn:              "mysql://root:root@tcp(127.0.0.1:3307)/test_db?parseTime=true",
			tableName:        "db_integration_records",
			databaseSQL:      "SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = DATABASE() AND table_name = 'db_integration_records'",
			requiresServices: true,
		},
		{
			name:             "postgres",
			dsn:              "postgres://test:test@127.0.0.1:5433/test_db?sslmode=disable",
			tableName:        "db_integration_records",
			databaseSQL:      "SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = 'public' AND table_name = 'db_integration_records'",
			requiresServices: true,
		},
		{
			name:         "sqlite",
			dsn:          "sqlite://" + filepath.Join(t.TempDir(), "test.db"),
			migrationDir: filepath.Join("dbtest", "migrations", "sqlite"),
			tableName:    "users",
			databaseSQL:  "SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'users'",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if test.requiresServices && os.Getenv("TEST_REDIS_URL") == "" {
				t.Skip("test services are not configured; run the test script from server/package.json")
			}

			dsn := test.dsn
			if test.name == "mysql" {
				dsn = os.Getenv("TEST_DB_DSN")
				dsn = prepareMySQLIntegrationDatabase(t, dsn)
			}

			engine, err := NewEngine(dsn, WithDBConfigOptionLogLevel("silent"))
			require.NoError(t, err)
			require.NoError(t, engine.Exec("DROP TABLE IF EXISTS "+test.tableName).Error)
			sqlDB, err := engine.DB()
			require.NoError(t, err)
			t.Cleanup(func() { require.NoError(t, sqlDB.Close()) })

			db, err := NewDB(&DBConfig{DSN: dsn}, WithDBConfigOptionLogLevel("silent"))
			require.NoError(t, err)
			require.NotNil(t, db)
			var result int
			require.NoError(t, db.Raw("SELECT 1").Scan(&result).Error)
			require.Equal(t, 1, result)
			wrappedSQLDB, err := db.DB.DB()
			require.NoError(t, err)
			t.Cleanup(func() { require.NoError(t, wrappedSQLDB.Close()) })

			testMigrationDir := migrationDir
			if test.migrationDir != "" {
				testMigrationDir = test.migrationDir
			}
			migrator, err := NewMigrator(dsn, testMigrationDir)
			require.NoError(t, err)
			t.Cleanup(func() {
				sourceErr, databaseErr := migrator.Close()
				require.NoError(t, sourceErr)
				require.NoError(t, databaseErr)
			})
			require.NoError(t, migrator.Up())
			require.ErrorIs(t, migrator.Up(), migrate.ErrNoChange)

			var tableCount int
			require.NoError(t, engine.Raw(test.databaseSQL).Scan(&tableCount).Error)
			require.Equal(t, 1, tableCount)
			if test.name == "sqlite" {
				require.NoError(t, engine.Exec("INSERT INTO users (uid, display_name) VALUES (?, ?)", 1, "SQLite User").Error)
				var displayName string
				require.NoError(t, engine.Raw("SELECT display_name FROM users WHERE uid = ?", 1).Scan(&displayName).Error)
				require.Equal(t, "SQLite User", displayName)
			}
			require.NoError(t, migrator.Down())
			require.NoError(t, engine.Raw(test.databaseSQL).Scan(&tableCount).Error)
			require.Zero(t, tableCount)
		})
	}
}

func prepareMySQLIntegrationDatabase(t *testing.T, dsn string) string {
	t.Helper()
	cfg, err := mysqlDriver.ParseDSN(strings.TrimPrefix(dsn, "mysql://"))
	require.NoError(t, err)
	rootDSN := cfg.Clone()
	rootDSN.DBName = ""
	cfg.DBName = "db_integration_test"
	rootDB, err := sql.Open("mysql", rootDSN.FormatDSN())
	require.NoError(t, err)
	_, err = rootDB.Exec("CREATE DATABASE IF NOT EXISTS `" + cfg.DBName + "`")
	require.NoError(t, err)
	require.NoError(t, rootDB.Close())
	t.Cleanup(func() {
		rootDB, err := sql.Open("mysql", rootDSN.FormatDSN())
		require.NoError(t, err)
		defer func() { require.NoError(t, rootDB.Close()) }()
		_, err = rootDB.Exec("DROP DATABASE IF EXISTS `" + cfg.DBName + "`")
		require.NoError(t, err)
	})
	return "mysql://" + cfg.FormatDSN()
}

func TestNewMigratorUsesEnvironment(t *testing.T) {
	dsn := os.Getenv("TEST_DB_DSN")
	if dsn == "" {
		t.Skip("TEST_DB_DSN is not configured")
	}
	t.Setenv("DB_MIGRATE_DSN", dsn)
	_, err := NewMigrator("", t.TempDir())
	if err != nil && strings.Contains(err.Error(), "no migration found") {
		return
	}
	require.NoError(t, err)
}

func TestDBConfigErrorsAndLogLevels(t *testing.T) {
	_, err := NewDB(&DBConfig{})
	require.Error(t, err)

	for level, expected := range map[string]logger.LogLevel{
		"silent": logger.Silent,
		"error":  logger.Error,
		"warn":   logger.Warn,
		"info":   logger.Info,
		"debug":  logger.Info,
		"other":  logger.Error,
	} {
		config := DefaultDBConfig(WithDBConfigOptionLogLevel(level))
		require.IsType(t, logger.Default.LogMode(expected), config.Logger)
	}

	_, err = NewEngine("unsupported://test.db")
	require.Error(t, err)
}

func TestSQLitePersistsAcrossConnections(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "quant-desk.db")
	dsn := "sqlite://" + path
	db, err := NewDB(&DBConfig{DSN: dsn}, WithDBConfigOptionLogLevel("silent"))
	require.NoError(t, err)
	require.NoError(t, db.Exec("CREATE TABLE persisted_records (value TEXT NOT NULL)").Error)
	require.NoError(t, db.Exec("INSERT INTO persisted_records (value) VALUES (?)", "persisted").Error)
	sqlDB, err := db.DB.DB()
	require.NoError(t, err)
	require.NoError(t, sqlDB.Close())

	reopened, err := NewDB(&DBConfig{DSN: dsn}, WithDBConfigOptionLogLevel("silent"))
	require.NoError(t, err)
	var value string
	require.NoError(t, reopened.Raw("SELECT value FROM persisted_records").Scan(&value).Error)
	require.Equal(t, "persisted", value)
	sqlDB, err = reopened.DB.DB()
	require.NoError(t, err)
	require.NoError(t, sqlDB.Close())
}
