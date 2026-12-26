package dbtest

import (
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"path/filepath"
	"strings"

	mysqlDriver "github.com/go-sql-driver/mysql"
	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database"
	"github.com/golang-migrate/migrate/v4/database/mysql"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	migratesqlite "github.com/golang-migrate/migrate/v4/database/sqlite"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/lib/pq"
	"github.com/open-quant-cn/quant-desk/server/common/dbs"
	"github.com/open-quant-cn/quant-desk/server/common/util/log"
	"github.com/open-quant-cn/quant-desk/server/common/util/osutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
	"gorm.io/gorm"
)

// DBType represents the type of database
type DBType string

const (
	DBTypeMySQL    DBType = "mysql"
	DBTypePostgres DBType = "postgres"
	DBTypeSQLite   DBType = "sqlite"
)

// DBSuite provides a database test suite with automatic migration and cleanup
type DBSuite struct {
	suite.Suite
	DSN          string
	MigrationDir string
	LogLevel     string
	DB           *dbs.DB
	GormDB       *gorm.DB
	DBName       string
	DBType       DBType
	dbDSN        string
	migrate      *migrate.Migrate
	runOnce      bool // When enabled, concurrent test packages share this instance and may interfere with each other, so keep it off unless you control the scheduling
}

// Config configures the database test suite
type Config struct {
	DSN          string // Database connection string
	MigrationDir string // Directory that holds the migration files
	LogLevel     string
	DBName       string // Optional, overrides the database name taken from the DSN
}

// NewDBSuite creates a new database test suite
func NewDBSuite(cfg Config) *DBSuite {
	return &DBSuite{
		DSN:          cfg.DSN,
		MigrationDir: cfg.MigrationDir,
		LogLevel:     cfg.LogLevel,
		DBName:       cfg.DBName,
	}
}

func (s *DBSuite) SetRunOnce(enabled bool) {
	s.runOnce = enabled
}

// SetupSuite runs before the whole test suite
func (s *DBSuite) SetupSuite() {
	if s.DSN == "" {
		s.T().Fatalf("dsn is required")
	}
	if s.MigrationDir == "" {
		s.T().Fatalf("migration dir is required")
	}

	// Extract the database name
	s.extractDBName()

	// Open the database connection
	s.setupDB()

	// Run the migrations
	s.runMigrations()
}

// TearDownSuite runs after the whole test suite
func (s *DBSuite) TearDownSuite() {
	if s.runOnce {
		if s.migrate != nil {
			// Drop every table
			if err := s.migrate.Drop(); err != nil {
				s.T().Logf("Warning: failed to drop tables: %v", err)
			}
			if _, err := s.migrate.Close(); err != nil {
				s.T().Logf("Warning: failed to close migration driver: %v", err)
			}
		}
	} else {
		s.TruncateAllTables()
	}

	if s.GormDB != nil {
		if sqlDB, err := s.GormDB.DB(); err == nil {
			if err := sqlDB.Close(); err != nil {
				s.T().Logf("Warning: failed to close database connection: %v", err)
			}
		}
	}
}

// SetupTest runs before each test case
func (s *DBSuite) SetupTest() {
	// Clear all table data but keep the schema
	s.TruncateAllTables()
}

// TearDownTest runs after each test case
func (s *DBSuite) TearDownTest() {
	// Extra cleanup can be added here
}

// detectDBType detects the database type
func (s *DBSuite) detectDBType() DBType {
	switch {
	case strings.HasPrefix(s.DSN, "sqlite://"):
		return DBTypeSQLite
	case strings.HasPrefix(s.DSN, "postgres://"), strings.HasPrefix(s.DSN, "postgresql://"):
		return DBTypePostgres
	default:
		return DBTypeMySQL
	}
}

// normalizeMySQLDSN strips the optional mysql:// prefix, the MySQL driver only parses the bare DSN
func normalizeMySQLDSN(dsn string) string {
	return strings.TrimPrefix(dsn, "mysql://")
}

// extractDBName extracts the database name from the DSN
func (s *DBSuite) extractDBName() {
	s.DBType = s.detectDBType()

	err := s.detectDBName()
	assert.NoError(s.T(), err, "Failed to extract database name from DatabaseDSN")
}

func (s *DBSuite) detectDBName() error {
	s.DBType = s.detectDBType()

	switch s.DBType {
	case DBTypeSQLite:
		if s.DBName == "" {
			s.DBName = sqliteDatabaseName(s.DSN)
		}
		s.dbDSN = s.DSN
	case DBTypePostgres:
		// Parse the PostgreSQL DSN: postgres://user:pass@host:port/dbname?params
		u, err := url.Parse(s.DSN)
		if err != nil {
			return err
		}
		// Take the database name from the path, without the leading slash

		if s.DBName == "" {
			s.DBName = strings.TrimPrefix(u.Path, "/")
			// Drop the query parameters when present
			if idx := strings.Index(s.DBName, "?"); idx != -1 {
				s.DBName = s.DBName[:idx]
			}
		}

		u.Path = "/" + s.DBName
		s.dbDSN = u.String()
	case DBTypeMySQL:
		// Parse the DSN with the MySQL driver
		cfg, err := mysqlDriver.ParseDSN(normalizeMySQLDSN(s.DSN))
		if err != nil {
			return err
		}

		if s.DBName == "" {
			s.DBName = cfg.DBName
		}

		s.dbDSN = fmt.Sprintf("mysql://%s", cfg.FormatDSN())
	default:
		return fmt.Errorf("unsupported database type: %s", s.DBType)
	}

	return nil
}

// ensureTestDatabase makes sure the test database exists
func (s *DBSuite) ensureTestDatabase() error {
	if s.DBType == DBTypeSQLite {
		return nil
	}

	// Build a root DSN without a database name from the full DSN
	rootDSN := s.buildRootDSN()

	// Create the test database
	return CreateTestDatabase(rootDSN, s.DBName, s.DBType)
}

// buildRootDSN builds a root DSN without a database name
func (s *DBSuite) buildRootDSN() string {
	switch s.DBType {
	case DBTypePostgres:
		// Parse the PostgreSQL DSN and drop the database name
		u, err := url.Parse(s.DSN)
		if err != nil {
			// Fall back to plain string handling when parsing fails
			lastSlash := strings.LastIndex(s.DSN, "/")
			if lastSlash == -1 {
				return s.DSN
			}
			// Keep the query parameters and drop the database name
			pathAndQuery := s.DSN[lastSlash:]
			if idx := strings.Index(pathAndQuery, "?"); idx != -1 {
				return s.DSN[:lastSlash+1] + "postgres" + pathAndQuery[idx:]
			}
			return s.DSN[:lastSlash+1] + "postgres"
		}
		// Point the path at /postgres, the default maintenance database
		u.Path = "/postgres"
		return u.String()

	case DBTypeMySQL:
		// Parse the original DSN with the MySQL driver
		dsn := normalizeMySQLDSN(s.DSN)
		cfg, err := mysqlDriver.ParseDSN(dsn)
		if err != nil {
			// Fall back to plain string handling when parsing fails
			lastSlash := strings.LastIndex(dsn, "/")
			if lastSlash == -1 {
				return dsn
			}
			return dsn[:lastSlash+1]
		}
		// Clear the database name
		cfg.DBName = ""
		// Format the DSN again
		return cfg.FormatDSN()

	default:
		return s.DSN
	}
}

// setupDB opens the database connection
func (s *DBSuite) setupDB() {
	// Make sure the test database exists first
	err := s.ensureTestDatabase()
	if err != nil {
		log.Fatal(err)
	}

	cfg := &dbs.DBConfig{
		DSN:      s.dbDSN,
		LogLevel: s.LogLevel, // Tests run at error level
	}

	db, err := dbs.NewDB(cfg)
	if err != nil {
		log.Fatal(err)
		return
	}

	s.DB = db
	s.GormDB = db.DB
}

// runMigrations runs the database migrations
func (s *DBSuite) runMigrations() {
	// Get the underlying sql.DB connection
	sqlDB, err := s.GormDB.DB()
	if err != nil {
		log.Fatalf("failed to init conn %s", err)
	}

	var driver database.Driver
	var driverName string

	// Create the driver that matches the database type
	switch s.DBType {
	case DBTypePostgres:
		driver, err = postgres.WithInstance(sqlDB, &postgres.Config{})
		if err != nil {
			log.Fatalf("failed to init PostgresSQL %s", err)
		}
		driverName = "postgres"
	case DBTypeMySQL:
		driver, err = mysql.WithInstance(sqlDB, &mysql.Config{})
		if err != nil {
			log.Fatalf("failed to init MySQL %s", err)
		}
		driverName = "mysql"
	case DBTypeSQLite:
		driver, err = migratesqlite.WithInstance(sqlDB, &migratesqlite.Config{})
		if err != nil {
			log.Fatalf("failed to init SQLite %s", err)
		}
		driverName = "sqlite"
	default:
		log.Fatalf("unsupported database type: %s", s.DBType)
		return
	}

	// Convert to an absolute path
	migrationPath, err := filepath.Abs(s.MigrationDir)
	if err != nil {
		log.Fatalf("failed to get absolute path for migration dir %s", err)
	}

	// Select the database-specific migration subdirectory when it exists
	var subDir string
	switch s.DBType {
	case DBTypePostgres:
		subDir = "pg"
	case DBTypeMySQL:
		subDir = "mysql"
	case DBTypeSQLite:
		subDir = "sqlite"
	}
	if subDir != "" {
		candidate := filepath.Join(migrationPath, subDir)
		if osutil.IsDir(candidate) {
			migrationPath = candidate
		}
	}

	// Create the migrate instance
	sourceURL := fmt.Sprintf("file://%s", migrationPath)
	m, err := migrate.NewWithDatabaseInstance(sourceURL, driverName, driver)
	if err != nil {
		log.Fatalf("failed to create migrate instance %s", err)
	}
	s.migrate = m

	// Run the migrations
	err = s.migrate.Up()
	if err != nil && !errors.Is(err, migrate.ErrNoChange) {
		log.Fatalf("failed to run migrations %s", err)
	}
}

// TruncateAllTables clears the data of every table
func (s *DBSuite) TruncateAllTables() {
	var tables []string
	var err error

	// Read the table names for the database type
	switch s.DBType {
	case DBTypePostgres:
		err = s.GormDB.Raw(`
			SELECT tablename
			FROM pg_tables
			WHERE schemaname = 'public'
		`).Scan(&tables).Error
	case DBTypeMySQL:
		err = s.GormDB.Raw(`
			SELECT table_name
			FROM information_schema.tables
			WHERE table_schema = ?
		`, s.DBName).Scan(&tables).Error
	case DBTypeSQLite:
		err = s.GormDB.Raw(`
			SELECT name
			FROM sqlite_master
			WHERE type = 'table' AND name NOT LIKE 'sqlite_%'
		`).Scan(&tables).Error
	}
	if err != nil {
		log.Fatalf("failed to get table names %s", err)
	}

	if len(tables) == 0 {
		return
	}

	// Truncate with the syntax of the database type
	switch s.DBType {
	case DBTypePostgres:
		// PostgreSQL: truncate the tables
		for _, table := range tables {
			// Skip the migration table
			if table == "schema_migrations" {
				continue
			}
			if s.DBType == DBTypeSQLite {
				err = s.GormDB.Exec(fmt.Sprintf(`DELETE FROM "%s"`, table)).Error
			} else {
				err = s.GormDB.Exec(fmt.Sprintf(`TRUNCATE TABLE "%s" CASCADE`, table)).Error
			}
			if err != nil {
				log.Errorf("Warning: failed to truncate table %s: %v", table, err)
			}
		}

	case DBTypeMySQL:
		// MySQL: disable foreign key checks
		err = s.GormDB.Exec("SET FOREIGN_KEY_CHECKS = 0").Error
		if err != nil {
			log.Fatalf("failed to diable fk check %s", err)
		}

		// Truncate every table
		for _, table := range tables {
			// Skip the migration table
			if table == "schema_migrations" {
				continue
			}
			err = s.GormDB.Exec(fmt.Sprintf("TRUNCATE TABLE `%s`", table)).Error
			if err != nil {
				log.Errorf("Warning: failed to truncate table %s: %v", table, err)
			}
		}

		// Re-enable foreign key checks
		err = s.GormDB.Exec("SET FOREIGN_KEY_CHECKS = 1").Error
		if err != nil {
			log.Errorf("failed to enable fk check %s", err)
		}
	}
}

func sqliteDatabaseName(dsn string) string {
	path := strings.SplitN(strings.TrimPrefix(dsn, "sqlite://"), "?", 2)[0]
	if path == ":memory:" || strings.HasPrefix(path, "file:") {
		return path
	}
	return filepath.Base(path)
}

// GetDB returns the GORM database instance
func (s *DBSuite) GetDB() *gorm.DB {
	return s.GormDB
}

// GetCustomDB returns the wrapped DB instance
func (s *DBSuite) GetCustomDB() *dbs.DB {
	return s.DB
}

// ResetMigrations migrates to the given version
func (s *DBSuite) ResetMigrations(version uint) {
	if s.migrate != nil {
		err := s.migrate.Migrate(version)
		if err != nil {
			log.Errorf("failed to reset migrations %s", err)
		}
	}
}

// GetCurrentMigrationVersion returns the current migration version
func (s *DBSuite) GetCurrentMigrationVersion() (uint, bool) {
	if s.migrate == nil {
		return 0, false
	}

	version, dirty, err := s.migrate.Version()
	if err != nil {
		log.Fatalf("failed to get migration version %s", err)
	}
	if dirty {
		log.Fatal("migration is in dirty state")
	}
	return version, true
}

// CreateTestDatabase creates the test database when it does not exist
func CreateTestDatabase(rootDSN, testDBName string, dbType DBType) error {
	var driverName string
	var createSQL string

	switch dbType {
	case DBTypePostgres:
		driverName = "postgres"
		createSQL = fmt.Sprintf(`CREATE DATABASE "%s"`, testDBName)
	case DBTypeMySQL:
		driverName = "mysql"
		createSQL = fmt.Sprintf("CREATE DATABASE IF NOT EXISTS `%s`", testDBName)
	default:
		return fmt.Errorf("unsupported database type: %s", dbType)
	}

	if dbType == DBTypeMySQL {
		rootDSN = normalizeMySQLDSN(rootDSN)
	}

	db, err := sql.Open(driverName, rootDSN)
	if err != nil {
		return fmt.Errorf("failed to connect to %s: %w", dbType, err)
	}
	defer func() {
		if closeErr := db.Close(); closeErr != nil && err == nil {
			err = fmt.Errorf("failed to close database connection: %w", closeErr)
		}
	}()

	// Check the connection
	if err := db.Ping(); err != nil {
		return fmt.Errorf("failed to ping %s: %w", dbType, err)
	}

	// PostgreSQL needs an existence check first
	if dbType == DBTypePostgres {
		var exists bool
		err = db.QueryRow(`SELECT EXISTS(SELECT 1 FROM pg_database WHERE datname = $1)`, testDBName).Scan(&exists)
		if err != nil {
			return fmt.Errorf("failed to check database existence: %w", err)
		}
		if exists {
			return nil // The database already exists
		}
	}

	// Create the database
	_, err = db.Exec(createSQL)
	if err != nil {
		return fmt.Errorf("failed to create test database: %w", err)
	}

	return nil
}

// DropTestDatabase drops the test database
func DropTestDatabase(rootDSN, testDBName string, dbType DBType) error {
	var driverName string
	var dropSQL string

	switch dbType {
	case DBTypePostgres:
		driverName = "postgres"
		dropSQL = fmt.Sprintf(`DROP DATABASE IF EXISTS "%s"`, testDBName)
	case DBTypeMySQL:
		driverName = "mysql"
		dropSQL = fmt.Sprintf("DROP DATABASE IF EXISTS `%s`", testDBName)
	default:
		return fmt.Errorf("unsupported database type: %s", dbType)
	}

	if dbType == DBTypeMySQL {
		rootDSN = normalizeMySQLDSN(rootDSN)
	}

	db, err := sql.Open(driverName, rootDSN)
	if err != nil {
		return fmt.Errorf("failed to connect to %s: %w", dbType, err)
	}
	defer func() {
		if closeErr := db.Close(); closeErr != nil && err == nil {
			err = fmt.Errorf("failed to close database connection: %w", closeErr)
		}
	}()

	// Check the connection
	if err := db.Ping(); err != nil {
		return fmt.Errorf("failed to ping %s: %w", dbType, err)
	}

	// Drop the database
	_, err = db.Exec(dropSQL)
	if err != nil {
		return fmt.Errorf("failed to drop test database: %w", err)
	}

	return nil
}

// NewDBSuiteWithFuzzyMigration creates a DBSuite, locating the migration directory with osutil.FuzzDir
// The function looks for the migration directory in the usual locations
func NewDBSuiteWithFuzzyMigration(dsn string, migrationDirName string) *DBSuite {
	// Look for the migration directory
	migrationDir := osutil.FuzzDir(migrationDirName)
	if migrationDir == "" {
		// Fall back to common variants when it is not found
		alternatives := []string{
			"migrations",
			"model/migrations",
			"database/migrations",
			"sql/migrations",
			"migration",
			"model/migration",
		}

		for _, alt := range alternatives {
			if found := osutil.FuzzDir(alt); found != "" {
				migrationDir = found
				break
			}
		}
	}

	return NewDBSuite(Config{
		DSN:          dsn,
		MigrationDir: migrationDir,
	})
}

// AutoFindMigrationDir is a helper that locates the migration directory
func AutoFindMigrationDir() string {
	// Common migration directory names
	commonNames := []string{
		"migrations",
		"model/migrations",
		"database/migrations",
		"sql/migrations",
		"migration",
		"model/migration",
		"schema/migrations",
	}

	for _, name := range commonNames {
		if found := osutil.FuzzDir(name); found != "" {
			return found
		}
	}

	return ""
}

// SetDSN sets the DSN and extracts the database name (used by tests)
func (s *DBSuite) SetDSN(dsn string) {
	s.DSN = dsn
	s.extractDBName()
}

// BuildRootDSN builds the root DSN (used by tests)
func (s *DBSuite) BuildRootDSN() string {
	return s.buildRootDSN()
}

// GetDBName returns the database name (used by tests)
func (s *DBSuite) GetDBName() string {
	return s.DBName
}
