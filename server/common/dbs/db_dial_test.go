package dbs

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
)

func TestOpenDSN(t *testing.T) {
	tests := []struct {
		name        string
		dsn         string
		wantErr     bool
		expectType  string
		description string
	}{
		{
			name:        "valid mysql dsn",
			dsn:         "mysql://root:password@tcp(localhost:3306)/test_db?charset=utf8mb4&parseTime=True&loc=Local",
			wantErr:     false,
			expectType:  "mysql",
			description: "Should parse MySQL DatabaseDSN correctly",
		},
		{
			name:        "valid mysql dsn without password",
			dsn:         "mysql://root:@tcp(localhost:3306)/test_db?charset=utf8mb4&parseTime=True&loc=Local",
			wantErr:     false,
			expectType:  "mysql",
			description: "Should parse MySQL DatabaseDSN without password",
		},
		{
			name:        "valid postgres dsn url format",
			dsn:         "postgres://host=localhost user=gorm password=gorm dbname=gorm port=9920 sslmode=disable TimeZone=Asia/Shanghai",
			wantErr:     false,
			expectType:  "postgres",
			description: "Should parse PostgreSQL DatabaseDSN in URL format",
		},
		{
			name:        "valid postgresql dsn url format",
			dsn:         "postgresql://user:password@localhost:5432/dbname?sslmode=disable",
			wantErr:     false,
			expectType:  "postgres",
			description: "Should parse PostgreSQL DatabaseDSN with postgresql:// prefix",
		},
		{
			name:        "valid sqlite dsn",
			dsn:         "sqlite://test.db",
			wantErr:     false,
			expectType:  "sqlite",
			description: "Should parse SQLite DSN correctly",
		},
		{
			name:        "empty dsn",
			dsn:         "",
			wantErr:     true,
			expectType:  "",
			description: "Should return error for empty DatabaseDSN",
		},
		{
			name:        "unsupported database type",
			dsn:         "unsupported://test.model",
			wantErr:     true,
			expectType:  "",
			description: "Should return error for unsupported database type",
		},
		{
			name:        "no protocol prefix",
			dsn:         "root:password@tcp(localhost:3306)/test_db",
			wantErr:     true,
			expectType:  "",
			description: "Should return error for DatabaseDSN without protocol prefix",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dialector, err := OpenDSN(tt.dsn)

			if tt.wantErr {
				assert.Error(t, err, tt.description)
				assert.Nil(t, dialector, "Dialector should be nil when error occurs")
			} else {
				assert.NoError(t, err, tt.description)
				assert.NotNil(t, dialector, "Dialector should not be nil")

				// Verify the returned dialector type
				switch tt.expectType {
				case "mysql":
					_, ok := dialector.(*mysql.Dialector)
					assert.True(t, ok, "Should return MySQL dialector")
				case "postgres":
					_, ok := dialector.(*postgres.Dialector)
					assert.True(t, ok, "Should return PostgreSQL dialector")
				case "sqlite":
					_, ok := dialector.(*sqlite.Dialector)
					assert.True(t, ok, "Should return SQLite dialector")
				}
			}
		})
	}
}

func TestOpenDSN_MySQL_DSN_Format(t *testing.T) {
	// Verify that the MySQL DSN is converted correctly
	dsn := "mysql://root:password@tcp(localhost:3306)/testdb?charset=utf8mb4"
	dialector, err := OpenDSN(dsn)

	assert.NoError(t, err)
	assert.NotNil(t, dialector)

	// Verify it is a MySQL dialector
	mysqlDialector, ok := dialector.(*mysql.Dialector)
	assert.True(t, ok, "Should be MySQL dialector")
	assert.Equal(t, "root:password@tcp(localhost:3306)/testdb?charset=utf8mb4", mysqlDialector.DSN)
}

func TestOpenDSN_Postgres_DSN_Format(t *testing.T) {
	// Test PostgreSQL DSN formats
	tests := []string{
		"postgres://user:pass@localhost:5432/dbname",
		"postgresql://user:pass@localhost:5432/dbname",
		"postgres://host=localhost port=5432 user=postgres password=secret dbname=mydb",
	}

	for _, dsn := range tests {
		t.Run(dsn, func(t *testing.T) {
			dialector, err := OpenDSN(dsn)

			assert.NoError(t, err)
			assert.NotNil(t, dialector)

			// Verify it is a PostgreSQL dialector
			postgresDialector, ok := dialector.(*postgres.Dialector)
			assert.True(t, ok, "Should be PostgreSQL dialector")
			assert.Equal(t, dsn, postgresDialector.DSN)
		})
	}
}

func TestParseDSNMatchesOpenDSN(t *testing.T) {
	tests := []struct {
		name string
		dsn  string
	}{
		{
			name: "mysql",
			dsn:  "mysql://root:@tcp(localhost:3306)/test_db?parseTime=true",
		},
		{
			name: "postgres",
			dsn:  "postgres://test:test@localhost:5432/test_db?sslmode=disable",
		},
		{
			name: "sqlite",
			dsn:  "sqlite://data/test.db",
		},
		{
			name: "empty",
			dsn:  "",
		},
		{
			name: "unsupported",
			dsn:  "unsupported://test.db",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opened, openErr := OpenDSN(tt.dsn)
			parsed, parseErr := ParseDSN(tt.dsn)
			assert.Equal(t, opened, parsed)
			assert.Equal(t, openErr, parseErr)
		})
	}
}

func TestSQLiteDSNUsesPureGoDriver(t *testing.T) {
	dsn := "sqlite://" + filepath.Join("data", "test.db") + "?_pragma=busy_timeout(5000)"
	dialector, err := OpenDSN(dsn)
	assert.NoError(t, err)
	sqliteDialector, ok := dialector.(*sqlite.Dialector)
	assert.True(t, ok)
	assert.Equal(t, "sqlite", sqliteDialector.DriverName)
	assert.Equal(t, filepath.Join("data", "test.db")+"?_pragma=busy_timeout(5000)", sqliteDialector.DSN)
}
