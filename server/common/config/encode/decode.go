package encode

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"reflect"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Decode reads a single document. Parser errors can contain secret values.
func Decode(name string, data []byte, dst any) error {
	var decode func(any) error
	switch extension(name) {
	case ".yaml", ".yml":
		d := yaml.NewDecoder(bytes.NewReader(data))
		d.KnownFields(true)
		decode = d.Decode
	case ".json":
		d := json.NewDecoder(bytes.NewReader(data))
		d.DisallowUnknownFields()
		decode = d.Decode
	default:
		return fmt.Errorf("unsupported config format: %s", extension(name))
	}

	// Decode through a pointer so a null document cannot silently keep defaults.
	v := reflect.ValueOf(dst)
	if v.Kind() != reflect.Pointer || v.IsNil() {
		return errors.New("config destination must be a non-nil pointer")
	}
	ptr := reflect.New(v.Type())
	ptr.Elem().Set(v)
	if err := decode(ptr.Interface()); err != nil {
		var fields *yaml.TypeError
		if errors.As(err, &fields) && len(fields.Errors) > 0 {
			line, _, _ := strings.Cut(fields.Errors[0], ":")
			return fmt.Errorf("%s: unknown, duplicate or invalid field", line)
		}
		return errors.New("invalid or empty configuration document")
	}
	if ptr.Elem().IsNil() {
		return errors.New("null configuration document")
	}
	if err := decode(new(any)); err != io.EOF {
		return errors.New("expected a single configuration document")
	}
	return nil
}

func extension(name string) string {
	return strings.ToLower(filepath.Ext(strings.TrimSuffix(name, ".secret")))
}
