package dbs

import (
	"strings"
	"time"

	"github.com/open-quant-cn/quant-desk/server/common/util/xerr"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type DB struct {
	*gorm.DB
}

func NewDB(cfg *DBConfig, options ...DBConfigOption) (*DB, error) {
	if cfg.DSN == "" {
		return nil, xerr.New("invalid empty db config")
	}

	engine, err := NewEngine(cfg.DSN, options...)
	if err != nil {
		return nil, err
	}
	return &DB{DB: engine}, nil
}

type DBConfig struct {
	// Connection string
	DSN string `json:"dsn" yaml:"dsn" env:"QUANT_DESK_SERVER_DB_DSN"`
	// Log level: silent, error, warn, info, debug
	LogLevel string `json:"log_level" yaml:"log_level" env:"QUANT_DESK_SERVER_DB_LOG_LEVEL"`
}

func DefaultDBConfig(options ...DBConfigOption) *gorm.Config {
	cfg := &gorm.Config{
		// Transactions
		SkipDefaultTransaction:   true,  // Skip the default transaction, roughly 30% faster
		DisableNestedTransaction: false, // Allow nested transactions
		// Timeouts
		DefaultTransactionTimeout: 10 * time.Second, // Transaction timeout
		DefaultContextTimeout:     30 * time.Second, // Context timeout
		// Associations
		FullSaveAssociations: false, // Do not save every association
		// Logging (recommended for production)
		Logger: logger.Default.LogMode(logger.Error), // Log errors only
		// Prepared statements (performance)
		PrepareStmt:        true,      // Enable the prepared statement cache
		PrepareStmtMaxSize: 1000,      // Maximum number of cached statements
		PrepareStmtTTL:     time.Hour, // Cache entry lifetime
		// Connection checks
		DisableAutomaticPing: false, // Keep the automatic ping that checks connection health
		// Migration
		DisableForeignKeyConstraintWhenMigrating: true,  // Do not create foreign key constraints when migrating
		IgnoreRelationshipsWhenMigrating:         false, // Keep relationships when migrating
		// Safety
		AllowGlobalUpdate: false, // Reject global updates and deletes
		DryRun:            false, // Dry run disabled
		// Query tuning
		QueryFields:     true, // Select fields from the current model
		CreateBatchSize: 1000, // Batch size for bulk inserts
		// Error handling
		TranslateError: true, // Translate database errors into GORM error types
		// Other
		PropagateUnscoped: false, // Do not propagate Unscoped
	}
	for _, option := range options {
		option(cfg)
	}

	return cfg
}

type DBConfigOption func(*gorm.Config)

func WithDBConfigOptionLogLevel(level string) func(config *gorm.Config) {
	return func(config *gorm.Config) {
		// Apply the log level
		switch strings.ToLower(level) {
		case "debug":
			config.Logger = logger.Default.LogMode(logger.Info)
		case "info":
			config.Logger = logger.Default.LogMode(logger.Info)
		case "warn":
			config.Logger = logger.Default.LogMode(logger.Warn)
		case "error":
			config.Logger = logger.Default.LogMode(logger.Error)
		case "silent":
			config.Logger = logger.Default.LogMode(logger.Silent)
		default:
			config.Logger = logger.Default.LogMode(logger.Error)
		}
	}
}
