package xerr

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestIsServerError(t *testing.T) {
	got := IsServerError(Server("test"))
	assert.True(t, got)

	got = IsServerError(Serverf(1, "test %d", time.Now().Unix()))
	assert.True(t, got)

	got = IsServerError(ServerCode(200, "test"))
	assert.True(t, got)

	code, msg, ok := CheckServerErr(ServerCode(200, "test"))
	if assert.True(t, ok) {
		assert.Equal(t, "test", msg)
		assert.Equal(t, 200, code)
	}
}
