package config

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func write(t *testing.T, dir, name, data string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestAddConfigPath(t *testing.T) {
	original := priorityPaths
	t.Cleanup(func() { priorityPaths = original })
	local, first, second := t.TempDir(), t.TempDir(), t.TempDir()
	t.Chdir(local)
	write(t, local, "config.yml", "name: local")
	write(t, first, "config.yml", "name: first")

	check := func(want string) {
		t.Helper()
		var cfg struct{ Name string }
		if err := Initialize("config.yml", &cfg, nil); err != nil || cfg.Name != want {
			t.Fatalf("got %q, %v, want %q", cfg.Name, err, want)
		}
	}
	check("local")
	AddConfigPath(first)
	check("first")
	AddConfigPath(second)
	check("first")
	write(t, second, "config.yml", "name: second")
	check("second")
}

func TestInitializeSources(t *testing.T) {
	first, second := t.TempDir(), t.TempDir()
	write(t, second, "app.yml", "source: {name: main, count: 1}")
	write(t, first, "source.yaml", "name: unrelated")
	write(t, second, "source.yaml", "name: adjacent\ncount: 2")
	write(t, first, "extra.json.secret", `{"active":true}`)
	write(t, first, "items.yml", "- first\n- second")
	write(t, second, "label.txt", "local")
	t.Setenv("TEST_COUNT", "3")

	var cfg struct {
		Source struct {
			Name  string
			Count int `env:"TEST_COUNT"`
		} `file:"source.yaml"`
		Extra struct {
			Active bool `json:"active"`
		} `file:"extra.json.secret"`
		Label string   `file:"label.txt"`
		Items []string `file:"items.yml"`
	}
	if err := Initialize("app.yml", &cfg, nil, first, second); err != nil {
		t.Fatal(err)
	}
	if cfg.Source.Name != "adjacent" || cfg.Source.Count != 3 || !cfg.Extra.Active ||
		cfg.Label != "local" || len(cfg.Items) != 2 || cfg.Items[1] != "second" {
		t.Fatal("unexpected precedence for file and env tags")
	}
}

func TestFirstMatchOnly(t *testing.T) {
	first, second := t.TempDir(), t.TempDir()
	write(t, first, "app.yml", "name: first")
	write(t, second, "app.yml", "name: second\nactive: true")
	var cfg struct {
		Name   string
		Active bool
	}
	if err := Initialize("app.yml", &cfg, nil, first, second); err != nil {
		t.Fatal(err)
	}
	if cfg.Name != "first" || cfg.Active {
		t.Fatalf("unexpected merge: %+v", cfg)
	}
	write(t, first, "app.yml", "name: [")
	if err := Initialize("app.yml", &cfg, nil, first, second); err == nil {
		t.Fatal("invalid first match should stop the search")
	}
}

func TestMissingTaggedFile(t *testing.T) {
	var cfg struct {
		Token string `file:"missing.txt"`
	}
	if err := Initialize("app.yml", &cfg, nil, t.TempDir()); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("expected a missing file error, got %v", err)
	}
}
