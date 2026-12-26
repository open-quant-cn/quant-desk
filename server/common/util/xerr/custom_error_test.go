package xerr

import (
	"io"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestCustomError(t *testing.T) {
	got := IsCustomError(Custom("test"))
	assert.True(t, got)

	got = IsCustomError(CustomCode(200, "test"))
	assert.True(t, got)

	got = IsCustomError(Customf("test %d", time.Now().Unix()))
	assert.True(t, got)

	got = IsCustomError(io.EOF)
	assert.False(t, got)

	code, msg, ok := CheckCustomErr(CustomCode(200, "test"))
	if assert.True(t, ok) {
		assert.Equal(t, "test", msg)
		assert.Equal(t, 200, code)
	}

	assert.Error(t, IgnoreDuplicateEntryError(io.EOF))
	assert.NoError(t, IgnoreDuplicateEntryError(Custom("Duplicate entry UQE-x-y"), "a"))
	assert.NoError(t, IgnoreDuplicateEntryError(nil))
}
