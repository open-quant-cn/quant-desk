package db

import (
	"sync"

	"github.com/open-quant-cn/quant-desk/server/common/dbs"
)

type Databases struct {
	DB *dbs.DB
}

var (
	current   *Databases
	currentMu sync.RWMutex
)

func MustInit(cfg *dbs.DBConfig) *Databases {
	currentMu.Lock()
	defer currentMu.Unlock()
	if current == nil {
		databases, err := NewDatabases(cfg)
		if err != nil {
			panic(err)
		}
		current = databases
	}
	return current
}

func MustGet() *Databases {
	currentMu.RLock()
	defer currentMu.RUnlock()
	if current == nil {
		panic("database is not initialized; call db.MustInit during server startup")
	}
	return current
}

func NewDatabases(cfg *dbs.DBConfig) (*Databases, error) {
	appDB, err := dbs.NewDB(cfg, dbs.WithDBConfigOptionLogLevel(cfg.LogLevel))
	if err != nil {
		return nil, err
	}
	return &Databases{DB: appDB}, nil
}

func (d *Databases) Close() error {
	if d == nil || d.DB == nil {
		return nil
	}
	sqlDB, err := d.DB.DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}
