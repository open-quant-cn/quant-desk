package conf

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/open-quant-cn/quant-desk/server/common/config"
	"github.com/open-quant-cn/quant-desk/server/common/dbs"
	"github.com/spf13/cobra"
)

func configPath(t *testing.T) string {
	t.Helper()
	previous := Get()
	t.Cleanup(func() { current.Store(previous) })
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("QUANT_DESK_SERVER_HOST", "")
	t.Setenv("QUANT_DESK_SERVER_PORT", "")
	t.Setenv("QUANT_DESK_SERVER_DB_DSN", "")
	t.Setenv("QUANT_DESK_SERVER_DB_LOG_LEVEL", "")
	cwd := filepath.Join(home, "a", "b", "c", "d", "e")
	if err := os.MkdirAll(cwd, 0700); err != nil {
		t.Fatal(err)
	}
	t.Chdir(cwd)
	return filepath.Join(cwd, "config.yml")
}

func TestGetKeepsLastValidConfig(t *testing.T) {
	configPath(t)
	t.Setenv("QUANT_DESK_SERVER_PORT", "8100")
	if err := Load(nil); err != nil {
		t.Fatal(err)
	}
	first := Get()
	if first == nil || first.Server.Port != 8100 {
		t.Fatalf("unexpected config: %+v", first)
	}
	t.Setenv("QUANT_DESK_SERVER_PORT", "0")
	if err := Load(nil); err == nil || Get() != first {
		t.Fatal("failed load must preserve the previous config")
	}
}

func TestLoadDB(t *testing.T) {
	path := configPath(t)
	if err := Load(nil); err != nil {
		t.Fatal(err)
	}
	if Get().DB != DefaultDB() {
		t.Fatalf("unexpected default app database: %+v", Get().DB)
	}

	data := "db:\n  dsn: sqlite://custom.db\n  log_level: silent"
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	if err := Load(nil); err != nil {
		t.Fatal(err)
	}
	want := dbs.DBConfig{DSN: "sqlite://custom.db", LogLevel: "silent"}
	if Get().DB != want {
		t.Fatalf("got %+v, want %+v", Get().DB, want)
	}

	t.Setenv("QUANT_DESK_SERVER_DB_DSN", "sqlite://environment.db")
	if err := Load(nil); err != nil || Get().DB.DSN != "sqlite://environment.db" {
		t.Fatalf("environment did not override the DSN: %+v, %v", Get().DB, err)
	}
	if Get().DB.LogLevel != "silent" {
		t.Fatalf("environment DSN override changed the log level: %+v", Get().DB)
	}
	t.Setenv("QUANT_DESK_SERVER_DB_LOG_LEVEL", "info")
	if err := Load(nil); err != nil || Get().DB.LogLevel != "info" {
		t.Fatalf("environment did not override the log level: %+v, %v", Get().DB, err)
	}
}

func TestLoadExampleConfig(t *testing.T) {
	configPath(t)
	_, sourceFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate the configuration example")
	}
	data, err := os.ReadFile(filepath.Join(filepath.Dir(sourceFile), "config.yml.example"))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "config.yml")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(filepath.Dir(path))
	if err := Load(nil); err != nil {
		t.Fatal(err)
	}
	if Get().Server != DefaultServer() || Get().DB != DefaultDB() {
		t.Fatalf("example does not match defaults: %+v", Get())
	}
}

func TestLoadDoesNotRegisterHome(t *testing.T) {
	path := configPath(t)
	dir := filepath.Join(os.Getenv("HOME"), ".quant-desk")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "config.yml"), []byte("invalid: true"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := Load(nil); err != nil || Get().Server.Port != DefaultPort {
		t.Fatalf("expected defaults without local config, got %+v, %v", Get(), err)
	}
	if err := os.WriteFile(path, []byte("server: {port: 4567}"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := Load(nil); err != nil || Get().Server.Port != 4567 {
		t.Fatalf("expected local config, got %+v, %v", Get(), err)
	}
}

func TestLoad(t *testing.T) {
	path := configPath(t)
	for _, tc := range []struct {
		name string
		data string
		want Server
	}{
		{"missing file", "", Server{"127.0.0.1", 3000}},
		{"both fields", "server:\n  host: localhost\n  port: 8080", Server{"localhost", 8080}},
		{"port only", "server: {port: 9000}", Server{"127.0.0.1", 9000}},
		{"host only", "server: {host: 0.0.0.0}", Server{"0.0.0.0", 3000}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.data != "" {
				if err := os.WriteFile(path, []byte(tc.data), 0600); err != nil {
					t.Fatal(err)
				}
			}
			if err := Load(nil); err != nil || Get().Server != tc.want {
				t.Fatalf("got %+v, %v, want %+v", Get(), err, tc.want)
			}
		})
	}
}

func TestSearchOrder(t *testing.T) {
	configPath(t)
	if err := os.WriteFile("../../../../../config.yml", []byte("invalid: true"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := Load(nil); err != nil || Get().Server.Port != DefaultPort {
		t.Fatalf("unexpected lookup above four parents: %+v, %v", Get(), err)
	}
	for _, tc := range []struct {
		path string
		port Port
	}{
		{"../../../../config/config.yml", 3001},
		{"../config.yml", 3002},
		{"config/config.yml", 3003},
		{"conf/config.yml", 3004},
		{"config.yml", 3005},
	} {
		if err := os.MkdirAll(filepath.Dir(tc.path), 0700); err != nil {
			t.Fatal(err)
		}
		data := fmt.Sprintf("server: {port: %d}", tc.port)
		if err := os.WriteFile(tc.path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		if err := Load(nil); err != nil || Get().Server.Port != tc.port {
			t.Fatalf("after adding %s: got %+v, %v", tc.path, Get(), err)
		}
	}
}

func TestEnvOverrides(t *testing.T) {
	path := configPath(t)
	t.Setenv("QUANT_DESK_SERVER_PORT", "8001")
	if err := Load(nil); err != nil || Get().Server.Port != 8001 {
		t.Fatalf("without file: got %+v, %v", Get(), err)
	}
	if err := os.WriteFile(path, []byte("server: {host: localhost, port: 8000}"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := Load(nil); err != nil || Get().Server != (Server{"localhost", 8001}) {
		t.Fatalf("with file: got %+v, %v", Get(), err)
	}
	t.Setenv("QUANT_DESK_SERVER_PORT", "65536")
	if err := Load(nil); err == nil || !strings.Contains(err.Error(), "QUANT_DESK_SERVER_PORT") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestLoadFlagsBeforeValidation(t *testing.T) {
	path := configPath(t)
	if err := os.WriteFile(path, []byte("server: {host: localhost, port: 8100}"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("QUANT_DESK_SERVER_PORT", "0")
	if err := Load(nil); err == nil {
		t.Fatal("nil command must still validate the environment")
	}

	cmd := &cobra.Command{}
	config.RegisterFlags(cmd, DefaultServer())
	if err := Load(cmd); err == nil {
		t.Fatal("an unchanged flag must not override the environment")
	}
	if err := cmd.ParseFlags([]string{"--port=3000"}); err != nil {
		t.Fatal(err)
	}
	if err := Load(cmd); err != nil || Get().Server != (Server{"localhost", 3000}) {
		t.Fatalf("expected explicit flag before validation, got %+v, %v", Get(), err)
	}
}

func TestInvalidConfig(t *testing.T) {
	path := configPath(t)
	for name, data := range map[string]string{
		"empty":              "",
		"null":               "null",
		"malformed":          "server: [",
		"unknown field":      "server: {prot: 3001}",
		"duplicate":          "server: {port: 3000, port: 3001}",
		"multiple documents": "{}\n---\n{}",
		"blank host":         "server: {host: ' '}",
		"zero port":          "server: {port: 0}",
		"empty app database": "db: {dsn: ''}",
		"overflow":           "server: {port: 65536}",
		"fraction":           "server: {port: 3000.5}",
		"wrong type":         "server: {port: secret-value}",
	} {
		t.Run(name, func(t *testing.T) {
			if err := os.WriteFile(path, []byte(data), 0600); err != nil {
				t.Fatal(err)
			}
			err := Load(nil)
			if err == nil || !strings.Contains(err.Error(), path) || strings.Contains(err.Error(), "secret-value") {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestConfigReadError(t *testing.T) {
	path := configPath(t)
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	if err := Load(nil); err == nil {
		t.Fatal("expected an error reading a directory")
	}
}
