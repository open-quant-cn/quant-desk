package dbs

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// OpenDSN parses the DSN and returns the matching gorm.Dialector
// eg. mysql://root:@tcp(localhost:3306)/test_db?charset=utf8mb4&parseTime=True&loc=Local
// eg. postgres://host=localhost user=gorm password=gorm dbname=gorm port=9920 sslmode=disable TimeZone=Asia/Shanghai
// eg. sqlite://test.db
func OpenDSN(dsn string) (gorm.Dialector, error) {
	if dsn == "" {
		return nil, fmt.Errorf("dsn cannot be empty")
	}

	// Detect the database type
	switch {
	case strings.HasPrefix(dsn, "mysql://"):
		// MySQL DSN: strip the mysql:// prefix
		actualDSN := strings.TrimPrefix(dsn, "mysql://")
		return mysql.Open(actualDSN), nil

	case strings.HasPrefix(dsn, "postgres://"), strings.HasPrefix(dsn, "postgresql://"):
		// PostgreSQL DSN: keep the full postgres:// prefix, the driver accepts the URL form
		// The prefix could be stripped to get the keyword/value form instead
		// The original form is kept because the gorm postgres driver accepts both
		return postgres.Open(dsn), nil

	case strings.HasPrefix(dsn, "sqlite://"):
		return sqlite.New(sqlite.Config{
			DriverName: "sqlite",
			DSN:        strings.TrimPrefix(dsn, "sqlite://"),
		}), nil

	default:
		return nil, fmt.Errorf("unsupported database type in dsn: %s (expected mysql://, postgres:// or sqlite://)", dsn)
	}
}

func ParseDSN(dsn string) (any, error) {
	return OpenDSN(dsn)
}

func NewEngine(dsn string, options ...DBConfigOption) (*gorm.DB, error) {
	dbConfig := DefaultDBConfig(options...)

	if strings.HasPrefix(dsn, "sqlite://") {
		if err := prepareSQLiteDirectory(dsn); err != nil {
			return nil, err
		}
	}
	dial, err := OpenDSN(dsn)
	if err != nil {
		return nil, err
	}
	db, err := gorm.Open(dial, dbConfig)
	return db, err
}

func prepareSQLiteDirectory(dsn string) error {
	path := strings.SplitN(strings.TrimPrefix(dsn, "sqlite://"), "?", 2)[0]
	if path == "" || path == ":memory:" || strings.HasPrefix(path, "file:") {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create SQLite data directory: %w", err)
	}
	return nil
}
