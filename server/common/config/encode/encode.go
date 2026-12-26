package encode

import (
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"
)

// Encode applies non-empty values to tagged fields, including nested structs.
func Encode(dst any, tag string, lookup func(string) (string, error)) error {
	v := reflect.ValueOf(dst)
	if v.Kind() != reflect.Pointer || v.Elem().Kind() != reflect.Struct {
		return errors.New("config destination must be a non-nil pointer to a struct")
	}
	return walk(v.Elem(), tag, lookup)
}

func walk(v reflect.Value, tag string, lookup func(string) (string, error)) error {
	for i := range v.NumField() {
		field := v.Field(i)
		key, _, _ := strings.Cut(v.Type().Field(i).Tag.Get(tag), ",")
		if !field.CanSet() || key == "-" {
			continue
		}

		if key != "" {
			value, err := lookup(key)
			if err != nil {
				return fmt.Errorf("%s %q: %w", tag, key, err)
			}
			if value != "" {
				if err := set(field, key, value); err != nil {
					return fmt.Errorf("%s %q: %w", tag, key, err)
				}
			}
		}
		if nested := reflect.Indirect(field); nested.Kind() == reflect.Struct {
			if err := walk(nested, tag, lookup); err != nil {
				return err
			}
		}
	}
	return nil
}

func set(field reflect.Value, key, value string) error {
	if field.Kind() == reflect.Pointer {
		if field.IsNil() {
			field.Set(reflect.New(field.Type().Elem()))
		}
		field = field.Elem()
	}
	if field.Kind() == reflect.Struct || field.Kind() == reflect.Map {
		return Decode(key, []byte(value), field.Addr().Interface())
	}
	if field.Kind() == reflect.Slice || field.Kind() == reflect.Array {
		switch extension(key) {
		case ".json", ".yaml", ".yml":
			return Decode(key, []byte(value), field.Addr().Interface())
		}
		parts := strings.Split(value, ",")
		if field.Kind() == reflect.Slice {
			field.Set(reflect.MakeSlice(field.Type(), len(parts), len(parts)))
		} else if field.Len() != len(parts) {
			return fmt.Errorf("expected %d entries", field.Len())
		}
		for i, part := range parts {
			if err := setScalar(field.Index(i), strings.TrimSpace(part)); err != nil {
				return fmt.Errorf("entry %d: %w", i, err)
			}
		}
		return nil
	}
	return setScalar(field, value)
}

func setScalar(field reflect.Value, value string) error {
	var err error
	switch field.Kind() {
	case reflect.String:
		field.SetString(value)
	case reflect.Bool:
		if value != "true" && value != "false" {
			return errors.New("expected true or false")
		}
		field.SetBool(value == "true")
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		var n int64
		n, err = strconv.ParseInt(value, 10, field.Type().Bits())
		if err == nil {
			field.SetInt(n)
		}
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		var n uint64
		n, err = strconv.ParseUint(value, 10, field.Type().Bits())
		if err == nil {
			field.SetUint(n)
		}
	case reflect.Float32, reflect.Float64:
		var n float64
		n, err = strconv.ParseFloat(value, field.Type().Bits())
		if err == nil {
			field.SetFloat(n)
		}
	default:
		return fmt.Errorf("unsupported field type %s", field.Type())
	}
	if err != nil {
		return fmt.Errorf("expected %s", field.Type())
	}
	return nil
}
