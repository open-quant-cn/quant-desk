package dbs

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database"
	"github.com/golang-migrate/migrate/v4/database/mysql"
	"github.com/golang-migrate/migrate/v4/database/pgx"
	migratesqlite "github.com/golang-migrate/migrate/v4/database/sqlite"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/open-quant-cn/quant-desk/server/common/util/osutil"
	"github.com/open-quant-cn/quant-desk/server/common/util/xerr"
)

type DBMigrate struct {
	*migrate.Migrate
}

func NewMigrator(dsn string, migrationDirs ...string) (*migrate.Migrate, error) {
	if dsn == "" {
		// Fall back to the DB_MIGRATE_DSN environment variable
		dsn = os.Getenv("DB_MIGRATE_DSN")
	}
	if dsn == "" {
		return nil, xerr.New("database DSN is required")
	}

	db, err := NewDB(&DBConfig{DSN: dsn})
	if err != nil {
		return nil, xerr.Errorf("failed to open the database connection: %v", err)
	}

	// Get the underlying sql.DB
	sqlDB, err := db.DB.DB()
	if err != nil {
		return nil, xerr.Errorf("failed to get sql.DB: %v", err)
	}

	driver, err := newMigrateInstance(dsn, sqlDB)
	if err != nil {
		return nil, xerr.Errorf("failed to create the database driver: %v", err)
	}

	// Resolve the migration directory
	var migrationDir string
	if len(migrationDirs) > 0 {
		migrationDir = migrationDirs[0]
	} else {
		migrationDir = "./migrations"
	}
	if resolvedDir := osutil.FuzzDir(migrationDir); resolvedDir != "" {
		migrationDir = resolvedDir
	}
	if absPath, err := filepath.Abs(migrationDir); err == nil {
		migrationDir = absPath
	}

	// Create the migrate instance
	sourceURL := fmt.Sprintf("file://%s", migrationDir)
	migrator, err := migrate.NewWithDatabaseInstance(sourceURL, "mysql", driver)
	if err != nil {
		return nil, xerr.Errorf("failed to create the migrate instance: %v", err)
	}

	return migrator, nil
}

func newMigrateInstance(dsn string, sqlDB *sql.DB) (database.Driver, error) {
	switch {
	case strings.HasPrefix(dsn, "mysql://"):
		driver, err := mysql.WithInstance(sqlDB, &mysql.Config{})
		if err != nil {
			return nil, xerr.Errorf("failed to create the MySQL driver: %v", err)
		}
		return driver, nil
	case strings.HasPrefix(dsn, "postgres://"), strings.HasPrefix(dsn, "postgresql://"):
		driver, err := pgx.WithInstance(sqlDB, &pgx.Config{})
		if err != nil {
			return nil, xerr.Errorf("failed to create the Postgres driver: %v", err)
		}
		return driver, nil
	case strings.HasPrefix(dsn, "sqlite://"):
		driver, err := migratesqlite.WithInstance(sqlDB, &migratesqlite.Config{})
		if err != nil {
			return nil, xerr.Errorf("failed to create the SQLite driver: %v", err)
		}
		return driver, nil
	default:
		return nil, fmt.Errorf("unsupported database type in dsn: %s (expected mysql://, postgres:// or sqlite://)", dsn)
	}
}
