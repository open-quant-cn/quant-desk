// Package config loads local configuration into caller-owned structs.
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"

	"github.com/open-quant-cn/quant-desk/server/common/config/encode"
	"github.com/spf13/cobra"
)

var priorityPaths []string

// AddConfigPath registers a directory at startup, before any calls to Initialize.
// The most recently registered directory is searched first.
func AddConfigPath(dir string) {
	priorityPaths = append([]string{dir}, priorityPaths...)
}

// RegisterFlags declares tagged flags before Cobra parses command arguments.
func RegisterFlags(cmd *cobra.Command, defaults any) {
	v := reflect.ValueOf(defaults)
	for i := range v.NumField() {
		field := v.Type().Field(i)
		name := field.Tag.Get("flag")
		if !field.IsExported() || name == "" || name == "-" {
			continue
		}
		usage := field.Tag.Get("usage")
		value := v.Field(i)
		switch value.Kind() {
		case reflect.String:
			cmd.Flags().String(name, value.String(), usage)
		case reflect.Uint16:
			cmd.Flags().Uint16(name, uint16(value.Uint()), usage)
		default:
			panic(fmt.Sprintf("unsupported flag --%s of type %s", name, field.Type))
		}
	}
}

// Initialize reads the first matching document, then applies file, env and
// explicitly set flag values before validation. A nil cmd skips flag overrides.
// An absent main file leaves the caller's defaults and tag sources in effect.
func Initialize(name string, dst any, cmd *cobra.Command, paths ...string) error {
	v := reflect.ValueOf(dst)
	if v.Kind() != reflect.Pointer || v.Elem().Kind() != reflect.Struct {
		return errors.New("config destination must be a non-nil pointer to a struct")
	}
	if len(paths) == 0 {
		cwd, err := os.Getwd()
		if err != nil {
			return fmt.Errorf("locate working directory: %w", err)
		}
		paths = LookupPaths(cwd, 4)
	}
	paths = slices.Concat(priorityPaths, paths)
	path, data, err := readFirst(name, paths)
	if err == nil {
		if err := encode.Decode(path, data, dst); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		paths = append([]string{filepath.Dir(path)}, paths...)
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}

	if err := encode.Encode(dst, "file", func(key string) (string, error) {
		_, data, err := readFirst(key, paths)
		return string(data), err
	}); err != nil {
		return err
	}
	if err := encode.Encode(dst, "env", func(key string) (string, error) {
		return strings.TrimSuffix(os.Getenv(key), "\n"), nil
	}); err != nil {
		return err
	}
	if cmd != nil {
		if err := encode.Encode(dst, "flag", func(name string) (string, error) {
			f := cmd.Flag(name)
			if f == nil || !f.Changed {
				return "", nil
			}
			value := f.Value.String()
			if value == "" {
				return "", errors.New("value cannot be empty")
			}
			return value, nil
		}); err != nil {
			return err
		}
	}
	if cfg, ok := dst.(interface{ Validate() error }); ok {
		if err := cfg.Validate(); err != nil {
			if path != "" {
				return fmt.Errorf("%s: %w", path, err)
			}
			return err
		}
	}
	return nil
}

func readFirst(name string, paths []string) (string, []byte, error) {
	if filepath.IsAbs(name) {
		data, err := os.ReadFile(name)
		return name, data, err
	}
	for _, dir := range paths {
		path := filepath.Join(dir, name)
		data, err := os.ReadFile(path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		return path, data, err
	}
	return "", nil, fmt.Errorf("%s in %v: %w", name, paths, fs.ErrNotExist)
}

// LookupPaths searches each level before moving to its parent.
func LookupPaths(dir string, parents int) []string {
	var paths []string
	for level := 0; level <= parents; level++ {
		paths = append(paths, dir, filepath.Join(dir, "conf"), filepath.Join(dir, "config"))
		parent := filepath.Join(dir, "..")
		if parent == dir {
			break
		}
		dir = parent
	}
	return paths
}
