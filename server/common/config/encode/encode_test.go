package encode

import (
	"strings"
	"testing"
)

func TestEncode(t *testing.T) {
	type Mode string
	type Common struct {
		Mode Mode `env:"MODE"`
	}
	var cfg struct {
		Common
		Flags  [2]bool `env:"FLAGS"`
		Nested struct {
			Rate   float64 `env:"RATE"`
			Counts []int8  `env:"COUNTS"`
			Limit  *uint16 `env:"LIMIT"`
		}
		Skip   Common `env:"-"`
		hidden string
	}
	values := map[string]string{
		"MODE": "local", "FLAGS": "true,false", "RATE": "0.5",
		"COUNTS": "-2, 3", "LIMIT": "65535",
	}
	err := Encode(&cfg, "env", func(key string) (string, error) {
		return values[key], nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Mode != "local" || cfg.Flags != [2]bool{true, false} || cfg.Skip.Mode != "" ||
		cfg.Nested.Rate != 0.5 || cfg.Nested.Limit == nil || *cfg.Nested.Limit != 65535 ||
		len(cfg.Nested.Counts) != 2 || cfg.Nested.Counts[0] != -2 || cfg.Nested.Counts[1] != 3 {
		t.Fatalf("unexpected values: %+v", cfg)
	}
}

func TestEncodeInvalidInput(t *testing.T) {
	var n int
	for _, dst := range []any{nil, (*struct{})(nil), struct{}{}, &n} {
		if err := Encode(dst, "env", nil); err == nil {
			t.Fatalf("accepted %T", dst)
		}
	}
	var cfg struct {
		Values [2]uint8 `env:"VALUES"`
	}
	for _, value := range []string{"1,256", "1,-1", "1,2,3", "private-input,1"} {
		err := Encode(&cfg, "env", func(string) (string, error) { return value, nil })
		if err == nil || !strings.Contains(err.Error(), "VALUES") || strings.Contains(err.Error(), "private-input") {
			t.Fatalf("unexpected error: %v", err)
		}
	}
}
