package myredis

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// setupTestRedis creates a miniredis server for testing
func setupTestRedis(t *testing.T) (*miniredis.Miniredis, string) {
	t.Helper()
	mr := miniredis.RunT(t)
	redisURL := "redis://" + mr.Addr()
	return mr, redisURL
}

func TestNewClient(t *testing.T) {
	ctx := context.Background()

	t.Run("successful connection", func(t *testing.T) {
		mr, redisURL := setupTestRedis(t)
		defer mr.Close()

		client, err := NewClient(ctx, redisURL)
		require.NoError(t, err)
		require.NotNil(t, client)
		defer func() { require.NoError(t, client.Close()) }()

		assert.NotNil(t, client.Client)
	})

	t.Run("connection with options", func(t *testing.T) {
		mr, redisURL := setupTestRedis(t)
		defer mr.Close()

		client, err := NewClient(ctx, redisURL,
			WithMaxRetries(3),
			WithPoolSize(10),
			WithDialTimeout(5*time.Second),
			WithReadTimeout(3*time.Second),
			WithWriteTimeout(3*time.Second),
			WithMinIdleConns(2),
			WithMaxIdleConns(5),
		)
		require.NoError(t, err)
		require.NotNil(t, client)
		defer func() { require.NoError(t, client.Close()) }()

		// Verify options were applied
		opts := client.Options()
		assert.Equal(t, 3, opts.MaxRetries)
		assert.Equal(t, 10, opts.PoolSize)
		assert.Equal(t, 5*time.Second, opts.DialTimeout)
		assert.Equal(t, 3*time.Second, opts.ReadTimeout)
		assert.Equal(t, 3*time.Second, opts.WriteTimeout)
		assert.Equal(t, 2, opts.MinIdleConns)
		assert.Equal(t, 5, opts.MaxIdleConns)
	})

	t.Run("invalid URL", func(t *testing.T) {
		client, err := NewClient(ctx, "invalid-url")
		assert.Error(t, err)
		assert.Nil(t, client)
		assert.Contains(t, err.Error(), "failed to parse redis URL")
	})

	t.Run("connection failure", func(t *testing.T) {
		// Use a non-existent Redis server
		client, err := NewClient(ctx, "redis://localhost:9999")
		assert.Error(t, err)
		assert.Nil(t, client)
		assert.Contains(t, err.Error(), "failed to connect to redis")
	})

	t.Run("context timeout", func(t *testing.T) {
		mr, redisURL := setupTestRedis(t)
		defer mr.Close()

		// Create a context that's already cancelled
		cancelledCtx, cancel := context.WithCancel(ctx)
		cancel()

		client, err := NewClient(cancelledCtx, redisURL)
		assert.Error(t, err)
		assert.Nil(t, client)
	})
}

func TestClientIntegration(t *testing.T) {
	redisURL := os.Getenv("TEST_REDIS_URL")
	if redisURL == "" {
		t.Skip("TEST_REDIS_URL not set, skipping Redis integration test")
	}

	ctx := context.Background()
	client, err := NewClient(ctx, redisURL)
	require.NoError(t, err)
	defer func() { require.NoError(t, client.Close()) }()

	require.NoError(t, client.HealthCheck(ctx))
	require.NoError(t, client.Set(ctx, "myredis_integration_test", "ok", 0).Err())
	value, err := client.Get(ctx, "myredis_integration_test").Result()
	require.NoError(t, err)
	assert.Equal(t, "ok", value)
	require.NoError(t, client.Del(ctx, "myredis_integration_test").Err())
}

func TestClient_Close(t *testing.T) {
	ctx := context.Background()

	t.Run("close valid client", func(t *testing.T) {
		mr, redisURL := setupTestRedis(t)
		defer mr.Close()

		client, err := NewClient(ctx, redisURL)
		require.NoError(t, err)

		err = client.Close()
		assert.NoError(t, err)

		// Operations should fail after close
		err = client.Ping(ctx).Err()
		assert.Error(t, err)
	})

	t.Run("close nil client", func(t *testing.T) {
		client := &Client{Client: nil}
		err := client.Close()
		assert.NoError(t, err)
	})

	t.Run("multiple close calls", func(t *testing.T) {
		mr, redisURL := setupTestRedis(t)
		defer mr.Close()

		client, err := NewClient(ctx, redisURL)
		require.NoError(t, err)

		err = client.Close()
		assert.NoError(t, err)

		// Second close returns error from underlying redis client
		err = client.Close()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "closed")
	})
}

func TestClient_HealthCheck(t *testing.T) {
	ctx := context.Background()

	t.Run("healthy connection", func(t *testing.T) {
		mr, redisURL := setupTestRedis(t)
		defer mr.Close()

		client, err := NewClient(ctx, redisURL)
		require.NoError(t, err)
		defer func() { require.NoError(t, client.Close()) }()

		err = client.HealthCheck(ctx)
		assert.NoError(t, err)
	})

	t.Run("unhealthy connection", func(t *testing.T) {
		mr, redisURL := setupTestRedis(t)

		client, err := NewClient(ctx, redisURL)
		require.NoError(t, err)

		// Close the server to simulate connection loss
		mr.Close()

		err = client.HealthCheck(ctx)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "redis health check failed")

		assert.NoError(t, client.Close())
	})

	t.Run("health check with timeout", func(t *testing.T) {
		mr, redisURL := setupTestRedis(t)
		defer mr.Close()

		client, err := NewClient(ctx, redisURL)
		require.NoError(t, err)
		defer func() { require.NoError(t, client.Close()) }()

		// Create a context with very short timeout
		timeoutCtx, cancel := context.WithTimeout(ctx, 1*time.Nanosecond)
		defer cancel()

		time.Sleep(10 * time.Millisecond) // Ensure context is expired

		err = client.HealthCheck(timeoutCtx)
		assert.Error(t, err)
	})
}

func TestClient_BasicOperations(t *testing.T) {
	ctx := context.Background()

	t.Run("set and get", func(t *testing.T) {
		mr, redisURL := setupTestRedis(t)
		defer mr.Close()

		client, err := NewClient(ctx, redisURL)
		require.NoError(t, err)
		defer func() { require.NoError(t, client.Close()) }()

		// Set a value
		err = client.Set(ctx, "test_key", "test_value", 0).Err()
		require.NoError(t, err)

		// Get the value
		val, err := client.Get(ctx, "test_key").Result()
		require.NoError(t, err)
		assert.Equal(t, "test_value", val)
	})

	t.Run("set with TTL", func(t *testing.T) {
		mr, redisURL := setupTestRedis(t)
		defer mr.Close()

		client, err := NewClient(ctx, redisURL)
		require.NoError(t, err)
		defer func() { require.NoError(t, client.Close()) }()

		// Set with TTL
		err = client.Set(ctx, "ttl_key", "ttl_value", 100*time.Millisecond).Err()
		require.NoError(t, err)

		// Value should exist
		val, err := client.Get(ctx, "ttl_key").Result()
		require.NoError(t, err)
		assert.Equal(t, "ttl_value", val)

		// Fast forward time
		mr.FastForward(150 * time.Millisecond)

		// Value should be expired
		_, err = client.Get(ctx, "ttl_key").Result()
		assert.Equal(t, redis.Nil, err)
	})

	t.Run("delete", func(t *testing.T) {
		mr, redisURL := setupTestRedis(t)
		defer mr.Close()

		client, err := NewClient(ctx, redisURL)
		require.NoError(t, err)
		defer func() { require.NoError(t, client.Close()) }()

		// Set a value
		err = client.Set(ctx, "del_key", "del_value", 0).Err()
		require.NoError(t, err)

		// Delete the key
		err = client.Del(ctx, "del_key").Err()
		require.NoError(t, err)

		// Key should not exist
		_, err = client.Get(ctx, "del_key").Result()
		assert.Equal(t, redis.Nil, err)
	})

	t.Run("exists", func(t *testing.T) {
		mr, redisURL := setupTestRedis(t)
		defer mr.Close()

		client, err := NewClient(ctx, redisURL)
		require.NoError(t, err)
		defer func() { require.NoError(t, client.Close()) }()

		// Set a value
		err = client.Set(ctx, "exists_key", "exists_value", 0).Err()
		require.NoError(t, err)

		// Check existence
		exists, err := client.Exists(ctx, "exists_key").Result()
		require.NoError(t, err)
		assert.Equal(t, int64(1), exists)

		// Check non-existent key
		exists, err = client.Exists(ctx, "non_existent").Result()
		require.NoError(t, err)
		assert.Equal(t, int64(0), exists)
	})
}

func TestClient_PipelineOperations(t *testing.T) {
	ctx := context.Background()

	t.Run("pipeline multiple operations", func(t *testing.T) {
		mr, redisURL := setupTestRedis(t)
		defer mr.Close()

		client, err := NewClient(ctx, redisURL)
		require.NoError(t, err)
		defer func() { require.NoError(t, client.Close()) }()

		// Use pipeline for batch operations
		pipe := client.Pipeline()
		pipe.Set(ctx, "key1", "value1", 0)
		pipe.Set(ctx, "key2", "value2", 0)
		pipe.Set(ctx, "key3", "value3", 0)

		_, err = pipe.Exec(ctx)
		require.NoError(t, err)

		// Verify all values were set
		val1, err := client.Get(ctx, "key1").Result()
		require.NoError(t, err)
		assert.Equal(t, "value1", val1)

		val2, err := client.Get(ctx, "key2").Result()
		require.NoError(t, err)
		assert.Equal(t, "value2", val2)

		val3, err := client.Get(ctx, "key3").Result()
		require.NoError(t, err)
		assert.Equal(t, "value3", val3)
	})
}

func TestClient_ConcurrentAccess(t *testing.T) {
	ctx := context.Background()

	t.Run("concurrent reads and writes", func(t *testing.T) {
		mr, redisURL := setupTestRedis(t)
		defer mr.Close()

		client, err := NewClient(ctx, redisURL,
			WithPoolSize(10),
			WithMinIdleConns(2),
		)
		require.NoError(t, err)
		defer func() { require.NoError(t, client.Close()) }()

		// Run concurrent operations
		const numGoroutines = 10
		const numOperations = 100

		done := make(chan bool, numGoroutines)

		for i := 0; i < numGoroutines; i++ {
			go func(id int) {
				defer func() { done <- true }()

				for j := 0; j < numOperations; j++ {
					key := "concurrent_key"
					value := "value"

					// Set
					err := client.Set(ctx, key, value, 0).Err()
					assert.NoError(t, err)

					// Get
					_, err = client.Get(ctx, key).Result()
					assert.NoError(t, err)
				}
			}(i)
		}

		// Wait for all goroutines to finish
		for i := 0; i < numGoroutines; i++ {
			<-done
		}
	})
}

func TestClientOptions(t *testing.T) {
	t.Run("WithMaxRetries", func(t *testing.T) {
		opt := &redis.Options{}
		WithMaxRetries(5)(opt)
		assert.Equal(t, 5, opt.MaxRetries)
	})

	t.Run("WithPoolSize", func(t *testing.T) {
		opt := &redis.Options{}
		WithPoolSize(20)(opt)
		assert.Equal(t, 20, opt.PoolSize)
	})

	t.Run("WithDialTimeout", func(t *testing.T) {
		opt := &redis.Options{}
		WithDialTimeout(10 * time.Second)(opt)
		assert.Equal(t, 10*time.Second, opt.DialTimeout)
	})

	t.Run("WithReadTimeout", func(t *testing.T) {
		opt := &redis.Options{}
		WithReadTimeout(5 * time.Second)(opt)
		assert.Equal(t, 5*time.Second, opt.ReadTimeout)
	})

	t.Run("WithWriteTimeout", func(t *testing.T) {
		opt := &redis.Options{}
		WithWriteTimeout(5 * time.Second)(opt)
		assert.Equal(t, 5*time.Second, opt.WriteTimeout)
	})

	t.Run("WithMinIdleConns", func(t *testing.T) {
		opt := &redis.Options{}
		WithMinIdleConns(3)(opt)
		assert.Equal(t, 3, opt.MinIdleConns)
	})

	t.Run("WithMaxIdleConns", func(t *testing.T) {
		opt := &redis.Options{}
		WithMaxIdleConns(8)(opt)
		assert.Equal(t, 8, opt.MaxIdleConns)
	})

	t.Run("multiple options", func(t *testing.T) {
		opt := &redis.Options{}
		WithMaxRetries(3)(opt)
		WithPoolSize(15)(opt)
		WithDialTimeout(7 * time.Second)(opt)

		assert.Equal(t, 3, opt.MaxRetries)
		assert.Equal(t, 15, opt.PoolSize)
		assert.Equal(t, 7*time.Second, opt.DialTimeout)
	})
}

func TestClient_EdgeCases(t *testing.T) {
	ctx := context.Background()

	t.Run("empty key operations", func(t *testing.T) {
		mr, redisURL := setupTestRedis(t)
		defer mr.Close()

		client, err := NewClient(ctx, redisURL)
		require.NoError(t, err)
		defer func() { require.NoError(t, client.Close()) }()

		// Set with empty key
		err = client.Set(ctx, "", "value", 0).Err()
		require.NoError(t, err)

		// Get with empty key
		val, err := client.Get(ctx, "").Result()
		require.NoError(t, err)
		assert.Equal(t, "value", val)
	})

	t.Run("large value", func(t *testing.T) {
		mr, redisURL := setupTestRedis(t)
		defer mr.Close()

		client, err := NewClient(ctx, redisURL)
		require.NoError(t, err)
		defer func() { require.NoError(t, client.Close()) }()

		// Create a large value (1MB)
		largeValue := make([]byte, 1024*1024)
		for i := range largeValue {
			largeValue[i] = byte(i % 256)
		}

		// Set large value
		err = client.Set(ctx, "large_key", largeValue, 0).Err()
		require.NoError(t, err)

		// Get large value
		val, err := client.Get(ctx, "large_key").Bytes()
		require.NoError(t, err)
		assert.Equal(t, largeValue, val)
	})

	t.Run("unicode keys and values", func(t *testing.T) {
		mr, redisURL := setupTestRedis(t)
		defer mr.Close()

		client, err := NewClient(ctx, redisURL)
		require.NoError(t, err)
		defer func() { require.NoError(t, client.Close()) }()

		// Test with Unicode characters
		unicodeKey := "测试键_🚀"
		unicodeValue := "测试值_✨_emoji🎉"

		err = client.Set(ctx, unicodeKey, unicodeValue, 0).Err()
		require.NoError(t, err)

		val, err := client.Get(ctx, unicodeKey).Result()
		require.NoError(t, err)
		assert.Equal(t, unicodeValue, val)
	})
}

// BenchmarkClient_Set benchmarks SET operations
func BenchmarkClient_Set(b *testing.B) {
	mr := miniredis.RunT(&testing.T{})
	defer mr.Close()

	ctx := context.Background()
	redisURL := "redis://" + mr.Addr()

	client, err := NewClient(ctx, redisURL, WithPoolSize(10))
	if err != nil {
		b.Fatal(err)
	}
	defer func() { require.NoError(b, client.Close()) }()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		client.Set(ctx, "bench_key", "bench_value", 0)
	}
}

// BenchmarkClient_Get benchmarks GET operations
func BenchmarkClient_Get(b *testing.B) {
	mr := miniredis.RunT(&testing.T{})
	defer mr.Close()

	ctx := context.Background()
	redisURL := "redis://" + mr.Addr()

	client, err := NewClient(ctx, redisURL, WithPoolSize(10))
	if err != nil {
		b.Fatal(err)
	}
	defer func() { require.NoError(b, client.Close()) }()

	// Pre-populate
	client.Set(ctx, "bench_key", "bench_value", 0)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		client.Get(ctx, "bench_key")
	}
}

// BenchmarkClient_Pipeline benchmarks pipeline operations
func BenchmarkClient_Pipeline(b *testing.B) {
	mr := miniredis.RunT(&testing.T{})
	defer mr.Close()

	ctx := context.Background()
	redisURL := "redis://" + mr.Addr()

	client, err := NewClient(ctx, redisURL, WithPoolSize(10))
	if err != nil {
		b.Fatal(err)
	}
	defer func() { require.NoError(b, client.Close()) }()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		pipe := client.Pipeline()
		for j := 0; j < 10; j++ {
			pipe.Set(ctx, "key", "value", 0)
		}
		_, _ = pipe.Exec(ctx)
	}
}
