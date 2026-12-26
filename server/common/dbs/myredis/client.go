package myredis

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// Client is a wrapper around redis.Client that provides additional functionality
// and convenience methods for working with Redis.
type Client struct {
	*redis.Client
}

// ClientOption is a function that modifies redis.Options for configuring the Redis client.
// Use this pattern to customize connection settings like timeouts, pool size, etc.
type ClientOption func(*redis.Options)

// NewClient creates a new Redis client from a Redis URL and optional configuration options.
// It parses the URL, applies custom options, creates the client, and verifies the connection.
//
// Parameters:
//   - ctx: Context for connection timeout and cancellation
//   - redisURL: Redis connection URL (e.g., "redis://localhost:6379/0")
//   - options: Optional configuration functions to customize the client
//
// Returns:
//   - *Client: Configured Redis client wrapper
//   - error: Error if URL parsing fails or connection cannot be established
//
// Example:
//
//	client, err := NewClient(ctx, "redis://localhost:6379/0",
//	    WithMaxRetries(3),
//	    WithPoolSize(10))
func NewClient(ctx context.Context, redisURL string, options ...ClientOption) (*Client, error) {
	redisOption, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse redis URL: %w", err)
	}

	// Apply custom options
	for _, option := range options {
		option(redisOption)
	}

	// Create Redis client
	rdb := redis.NewClient(redisOption)

	// Verify connection with ping
	if err := rdb.Ping(ctx).Err(); err != nil {
		_ = rdb.Close()
		return nil, fmt.Errorf("failed to connect to redis: %w", err)
	}

	return &Client{Client: rdb}, nil
}

func New(options *redis.Options) *Client {
	rdb := redis.NewClient(options)
	return &Client{Client: rdb}
}

// Close closes the Redis client connection and releases resources.
// It's recommended to defer this call after creating a client.
func (c *Client) Close() error {
	if c.Client != nil {
		return c.Client.Close()
	}
	return nil
}

// HealthCheck performs a ping to verify the Redis connection is alive.
// Returns nil if connection is healthy, error otherwise.
func (c *Client) HealthCheck(ctx context.Context) error {
	if err := c.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("redis health check failed: %w", err)
	}
	return nil
}

// Common ClientOption helpers

// WithMaxRetries sets the maximum number of retries for failed operations.
func WithMaxRetries(maxRetries int) ClientOption {
	return func(opts *redis.Options) {
		opts.MaxRetries = maxRetries
	}
}

// WithPoolSize sets the maximum number of socket connections.
func WithPoolSize(poolSize int) ClientOption {
	return func(opts *redis.Options) {
		opts.PoolSize = poolSize
	}
}

// WithDialTimeout sets the timeout for establishing new connections.
func WithDialTimeout(timeout time.Duration) ClientOption {
	return func(opts *redis.Options) {
		opts.DialTimeout = timeout
	}
}

// WithReadTimeout sets the timeout for socket reads.
func WithReadTimeout(timeout time.Duration) ClientOption {
	return func(opts *redis.Options) {
		opts.ReadTimeout = timeout
	}
}

// WithWriteTimeout sets the timeout for socket writes.
func WithWriteTimeout(timeout time.Duration) ClientOption {
	return func(opts *redis.Options) {
		opts.WriteTimeout = timeout
	}
}

// WithMinIdleConns sets the minimum number of idle connections.
func WithMinIdleConns(minIdleConns int) ClientOption {
	return func(opts *redis.Options) {
		opts.MinIdleConns = minIdleConns
	}
}

// WithMaxIdleConns sets the maximum number of idle connections.
func WithMaxIdleConns(maxIdleConns int) ClientOption {
	return func(opts *redis.Options) {
		opts.MaxIdleConns = maxIdleConns
	}
}
