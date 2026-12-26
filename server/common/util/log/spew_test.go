package log

import (
	"testing"
)

func TestSpewDump(t *testing.T) {
	tests := []struct {
		name string
		args []interface{}
	}{
		{
			args: []interface{}{
				"a", "b",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			SpewDump(tt.args...)
		})
	}
}
