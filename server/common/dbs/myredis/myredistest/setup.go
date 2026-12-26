package myredistest

import (
	"testing"

	"github.com/alicebob/miniredis/v2"
)

// SetupTestRedis creates a miniredis server for testing
func SetupTestRedis(t *testing.T) (*miniredis.Miniredis, string) {
	t.Helper()
	mr := miniredis.RunT(t)
	redisURL := "redis://" + mr.Addr()
	return mr, redisURL
}
