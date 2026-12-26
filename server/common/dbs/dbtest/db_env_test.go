package dbtest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	mysqlDriver "github.com/go-sql-driver/mysql"
	pgDriver "github.com/jackc/pgx/v5"
	"github.com/open-quant-cn/quant-desk/server/common/util/osutil"
	"github.com/stretchr/testify/suite"
)

type DBSuiteTestSuite struct {
	*DBSuite
}

func (s *DBSuiteTestSuite) TestDatabaseConnection() {
	// The database connection should work
	s.NotNil(s.GetDB())
	s.NotNil(s.GetCustomDB())

	// Basic database operations
	var result int
	err := s.GetDB().Raw("SELECT 1").Scan(&result).Error
	s.NoError(err)
	s.Equal(1, result)
}

func (s *DBSuiteTestSuite) TestMigrationVersion() {
	// Read the migration version
	version, exists := s.GetCurrentMigrationVersion()
	if exists {
		s.T().Logf("Current migration version: %d", version)
	} else {
		s.T().Log("No migration version found")
	}
}

func (s *DBSuiteTestSuite) TestTableTruncation() {
	// This test verifies that tables are truncated between tests
	// Real usage puts concrete table operations here
	s.T().Log("Table truncation test - this should run cleanly between tests")
}

func TestDSNParsing(t *testing.T) {
	testCases := []struct {
		name         string
		dbType       DBType
		dsn          string
		expectedDB   string
		expectedRoot string
	}{
		{
			name:         "mysql simple dsn",
			dbType:       DBTypeMySQL,
			dsn:          "root:password@tcp(localhost:3306)/test_db",
			expectedDB:   "test_db",
			expectedRoot: "root:password@tcp(localhost:3306)/",
		},
		{
			name:         "mysql dsn with query params",
			dbType:       DBTypeMySQL,
			dsn:          "root:password@tcp(localhost:3306)/test_db?parseTime=true",
			expectedDB:   "test_db",
			expectedRoot: "root:password@tcp(localhost:3306)/?parseTime=true",
		},
		{
			name:         "mysql dsn with multiple query params",
			dbType:       DBTypeMySQL,
			dsn:          "user:pass@tcp(127.0.0.1:3306)/test_db?charset=utf8mb4&parseTime=true",
			expectedDB:   "test_db",
			expectedRoot: "user:pass@tcp(127.0.0.1:3306)/?parseTime=true&charset=utf8mb4",
		},
		{
			name:         "mysql dsn with empty password",
			dbType:       DBTypeMySQL,
			dsn:          "root:@tcp(localhost:3306)/test_db?charset=utf8mb4&parseTime=true&loc=UTC",
			expectedDB:   "test_db",
			expectedRoot: "root@tcp(localhost:3306)/?parseTime=true&charset=utf8mb4",
		},
		{
			name:         "postgres dsn with query params",
			dbType:       DBTypePostgres,
			dsn:          "postgres://root:password@localhost:5432/test_db?sslmode=disable",
			expectedDB:   "test_db",
			expectedRoot: "postgres://root:password@localhost:5432/postgres?sslmode=disable",
		},
		{
			name:         "sqlite file dsn",
			dbType:       DBTypeSQLite,
			dsn:          "sqlite://./data/test.db",
			expectedDB:   "test.db",
			expectedRoot: "sqlite://./data/test.db",
		},
		{
			name:         "sqlite memory dsn",
			dbType:       DBTypeSQLite,
			dsn:          "sqlite://:memory:",
			expectedDB:   ":memory:",
			expectedRoot: "sqlite://:memory:",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Build a DBSuite instance for the test
			dbSuite := &DBSuite{DBType: tc.dbType}
			dbSuite.DSN = tc.dsn
			if err := dbSuite.detectDBName(); err != nil {
				t.Fatalf("DSN %s is invalid: %v", tc.dsn, err)
			}
			if dbSuite.GetDBName() != tc.expectedDB {
				t.Errorf("Expected database name %s, got: %s", tc.expectedDB, dbSuite.GetDBName())
			}

			// Build the root DSN
			rootDSN := dbSuite.buildRootDSN()
			if rootDSN != tc.expectedRoot {
				t.Errorf("Expected root DSN %s, got: %s", tc.expectedRoot, rootDSN)
			}

			// The generated root DSN must parse cleanly
			switch tc.dbType {
			case DBTypeMySQL:
				rootCfg, err := mysqlDriver.ParseDSN(rootDSN)
				if err != nil {
					t.Errorf("Generated root DatabaseDSN %s is invalid: %v", rootDSN, err)
				} else if rootCfg.DBName != "" {
					t.Errorf("Root DatabaseDSN should not contain database name, got: %s", rootCfg.DBName)
				}
			case DBTypePostgres:
				rootCfg, err := pgDriver.ParseConfig(rootDSN)
				if err != nil {
					t.Errorf("Generated root DatabaseDSN %s is invalid: %v", rootDSN, err)
				} else if rootCfg.Database != "postgres" {
					t.Errorf("Root DatabaseDSN should contain database name postgres, got: %s", rootCfg.Database)
				}
			}
		})
	}
}

func TestDBSuite(t *testing.T) {
	// Check whether the test environment variable is set
	dsn := osutil.GetEnvPrefer("TEST_DB_DSN")
	migrationDir := osutil.GetEnvPrefer("TEST_MIGRATION_DIR")
	if migrationDir == "" {
		migrationDir = osutil.FuzzDir("dbtest/migrations")
	} else if resolvedDir := osutil.FuzzDir(migrationDir); resolvedDir != "" {
		migrationDir = resolvedDir
	}

	if dsn == "" {
		t.Skip("TEST_DB_DSN not set, skipping database tests")
	}
	if migrationDir == "" {
		t.Skip("migration directory not found, skipping database tests")
	}

	// Create the DBSuite instance
	dbSuite := NewDBSuite(Config{
		DSN:          dsn,
		MigrationDir: migrationDir,
		DBName:       "common_test",
	})

	// Create the test suite
	testSuite := &DBSuiteTestSuite{
		DBSuite: dbSuite,
	}

	// Run the suite
	suite.Run(t, testSuite)
}

func TestMySQLDSNPrefix(t *testing.T) {
	bare := "user:pass@tcp(127.0.0.1:3306)/test_db?parseTime=true"
	dsns := map[string]string{
		"bare":     bare,
		"prefixed": "mysql://" + bare,
	}

	dbDSNs := make(map[string]string, len(dsns))

	for name, dsn := range dsns {
		dbSuite := &DBSuite{DSN: dsn}
		if err := dbSuite.detectDBName(); err != nil {
			t.Fatalf("%s: detectDBName failed: %v", name, err)
		}
		if dbSuite.DBType != DBTypeMySQL {
			t.Errorf("%s: expected db type %q, got %q", name, DBTypeMySQL, dbSuite.DBType)
		}
		if dbSuite.DBName != "test_db" {
			t.Errorf("%s: expected db name test_db, got %q", name, dbSuite.DBName)
		}
		if !strings.HasPrefix(dbSuite.dbDSN, "mysql://") {
			t.Fatalf("%s: db DSN should carry the mysql:// prefix, got %q", name, dbSuite.dbDSN)
		}

		cfg, err := mysqlDriver.ParseDSN(strings.TrimPrefix(dbSuite.dbDSN, "mysql://"))
		if err != nil {
			t.Fatalf("%s: db DSN %q is invalid: %v", name, dbSuite.dbDSN, err)
		}
		if cfg.User != "user" || cfg.Passwd != "pass" || cfg.DBName != "test_db" {
			t.Errorf("%s: db DSN parsed to user=%q pass=%q db=%q", name, cfg.User, cfg.Passwd, cfg.DBName)
		}

		rootDSN := dbSuite.buildRootDSN()
		rootCfg, err := mysqlDriver.ParseDSN(rootDSN)
		if err != nil {
			t.Fatalf("%s: root DSN %q is invalid: %v", name, rootDSN, err)
		}
		if rootCfg.DBName != "" {
			t.Errorf("%s: root DSN should not contain a database name, got %q", name, rootCfg.DBName)
		}
		if rootCfg.User != "user" || rootCfg.Passwd != "pass" {
			t.Errorf("%s: root DSN parsed to user=%q pass=%q", name, rootCfg.User, rootCfg.Passwd)
		}

		dbDSNs[name] = dbSuite.dbDSN
	}

	if dbDSNs["bare"] != dbDSNs["prefixed"] {
		t.Errorf("bare and prefixed DSNs should build the same db DSN, got %q and %q", dbDSNs["bare"], dbDSNs["prefixed"])
	}
}

func TestSQLiteDBSuite(t *testing.T) {
	dsn := "sqlite://" + filepath.Join(t.TempDir(), "nested", "test.db")
	migrationDir := filepath.Join("migrations", "sqlite")
	if _, err := os.Stat(migrationDir); err != nil {
		t.Fatalf("SQLite migration directory is unavailable: %v", err)
	}

	dbSuite := NewDBSuite(Config{
		DSN:          dsn,
		MigrationDir: migrationDir,
		LogLevel:     "silent",
	})
	suite.Run(t, &DBSuiteTestSuite{DBSuite: dbSuite})
}
