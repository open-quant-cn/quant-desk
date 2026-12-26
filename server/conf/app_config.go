package conf

import (
	"errors"
	"strings"
	"sync/atomic"

	"github.com/open-quant-cn/quant-desk/server/common/config"
	"github.com/open-quant-cn/quant-desk/server/common/dbs"
	"github.com/spf13/cobra"
	"go.yaml.in/yaml/v3"
)

const (
	DefaultHost = "127.0.0.1"
	DefaultPort = 3000
	DefaultDSN  = "sqlite://data/quant-desk.db"
)

var current atomic.Pointer[AppConfig]

type AppConfig struct {
	Server Server       `yaml:"server"`
	DB     dbs.DBConfig `yaml:"db"`
}

type Server struct {
	Host string `yaml:"host" env:"QUANT_DESK_SERVER_HOST" flag:"host" usage:"HTTP listen address"`
	Port Port   `yaml:"port" env:"QUANT_DESK_SERVER_PORT" flag:"port" usage:"HTTP port"`
}

type Port uint16

// UnmarshalYAML prevents the YAML decoder from truncating fractional ports.
func (p *Port) UnmarshalYAML(node *yaml.Node) error {
	if node.ShortTag() != "!!int" {
		return errors.New("server.port must be an integer")
	}
	return node.Decode((*uint16)(p))
}

func DefaultServer() Server {
	return Server{Host: DefaultHost, Port: DefaultPort}
}

func DefaultDB() dbs.DBConfig {
	return dbs.DBConfig{
		DSN:      DefaultDSN,
		LogLevel: "error",
	}
}

func Load(cmd *cobra.Command) error {
	cfg := AppConfig{Server: DefaultServer(), DB: DefaultDB()}
	if err := config.Initialize("config.yml", &cfg, cmd); err != nil {
		return err
	}
	current.Store(&cfg)
	return nil
}

// Get returns the last successfully loaded configuration, or nil before the
// first successful Load. Callers must treat the shared configuration as read-only.
func Get() *AppConfig {
	return current.Load()
}

func (cfg AppConfig) Validate() error {
	if strings.TrimSpace(cfg.Server.Host) == "" {
		return errors.New("server.host cannot be blank")
	}
	if cfg.Server.Port == 0 {
		return errors.New("server.port must be between 1 and 65535")
	}
	if strings.TrimSpace(cfg.DB.DSN) == "" {
		return errors.New("db.dsn cannot be blank")
	}
	return nil
}
