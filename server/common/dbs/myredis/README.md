# myredis - Redis Client Wrapper

A lightweight, production-ready Redis client wrapper providing convenient initialization, health checking, and connection pooling management.

## Features

- **Easy initialization** with URL-based configuration
- **Health checking** built-in for service monitoring
- **Connection verification** on client creation
- **Flexible options pattern** for advanced configuration
- **Resource management** with proper Close() support
- **Full Redis API access** through embedded redis.Client
- **Comprehensive unit tests** using an in-memory Redis server

## Installation

```bash
go get github.com/redis/go-redis/v9
```

## Quick Start

### Basic Usage

```go
package main

import (
    "context"
    "log"
    "time"

    "github.com/open-quant-cn/quant-desk/server/common/dbs/myredis"
)

func main() {
    ctx := context.Background()

    // Create a new Redis client
    client, err := myredis.NewClient(ctx, "redis://localhost:6379/0")
    if err != nil {
        log.Fatal(err)
    }
    defer client.Close()

    // Use the client
    err = client.Set(ctx, "key", "value", 0).Err()
    if err != nil {
        log.Fatal(err)
    }

    val, err := client.Get(ctx, "key").Result()
    if err != nil {
        log.Fatal(err)
    }
    log.Printf("key value: %s", val)
}
```

### With Custom Options

```go
client, err := myredis.NewClient(
    ctx,
    "redis://localhost:6379/0",
    myredis.WithPoolSize(10),
    myredis.WithMaxRetries(3),
    myredis.WithDialTimeout(5*time.Second),
    myredis.WithReadTimeout(3*time.Second),
    myredis.WithWriteTimeout(3*time.Second),
    myredis.WithMinIdleConns(2),
    myredis.WithMaxIdleConns(5),
)
```
## Configuration

### Redis URL Format

The client accepts standard Redis URL format:

```
redis://[:password@]host[:port][/database]
redis://localhost:6379/0
redis://:mypassword@localhost:6379/1
redis://redis.example.com:6379/0
```

### Available Options

| Option | Description | Default |
|--------|-------------|---------|
| `WithPoolSize(n)` | Maximum number of socket connections | 10 |
| `WithMaxRetries(n)` | Maximum number of retries for failed operations | 3 |
| `WithDialTimeout(d)` | Timeout for establishing new connections | 5s |
| `WithReadTimeout(d)` | Timeout for socket reads | 3s |
| `WithWriteTimeout(d)` | Timeout for socket writes | 3s |
| `WithMinIdleConns(n)` | Minimum number of idle connections | 0 |
| `WithMaxIdleConns(n)` | Maximum number of idle connections | 0 |

## Health Checking

The client provides a built-in health check method:

```go
err := client.HealthCheck(ctx)
if err != nil {
    log.Printf("Redis health check failed: %v", err)
}
```

This is useful for:
- Service health endpoints
- Readiness probes in Kubernetes
- Monitoring and alerting systems

## Connection Management

### Proper Resource Cleanup

Always close the client when done:

```go
client, err := myredis.NewClient(ctx, redisURL)
if err != nil {
    return err
}
defer client.Close()
```

### Connection Pooling

The client uses connection pooling by default. Configure pool settings based on your workload:

```go
// For high-throughput applications
client, err := myredis.NewClient(
    ctx,
    redisURL,
    myredis.WithPoolSize(50),
    myredis.WithMinIdleConns(10),
)

// For low-latency applications
client, err := myredis.NewClient(
    ctx,
    redisURL,
    myredis.WithPoolSize(20),
    myredis.WithMinIdleConns(5),
    myredis.WithReadTimeout(1*time.Second),
)
```
## Testing

The package includes comprehensive tests using `miniredis` for in-memory testing.

### Running Tests

```bash
# Run all tests
go test ./common/dbs/myredis/

# Run with coverage
go test -cover ./common/dbs/myredis/

# Run with verbose output
go test -v ./common/dbs/myredis/

# Run benchmarks
go test -bench=. ./common/dbs/myredis/
```

### Integration Testing

For integration tests requiring a real Redis instance:

```bash
# Start Redis with Docker
docker run -d -p 6379:6379 redis:7-alpine

# Run tests
TEST_REDIS_URL="redis://localhost:6379/0" go test ./common/dbs/myredis/
```

## Error Handling

The client wraps errors with additional context:

```go
client, err := myredis.NewClient(ctx, "invalid-url")
if err != nil {
    // Error will be: "failed to parse redis URL: ..."
    log.Printf("Failed to create client: %v", err)
}

err = client.HealthCheck(ctx)
if err != nil {
    // Error will be: "redis health check failed: ..."
    log.Printf("Health check error: %v", err)
}
```

## Best Practices

### 1. Always Use Context

```go
// Good
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()
client.Set(ctx, "key", "value", 0)

// Bad
client.Set(context.Background(), "key", "value", 0)
```

### 2. Set Appropriate Timeouts

```go
client, err := myredis.NewClient(
    ctx,
    redisURL,
    myredis.WithDialTimeout(5*time.Second),
    myredis.WithReadTimeout(3*time.Second),
    myredis.WithWriteTimeout(3*time.Second),
)
```

### 3. Use Pipelines for Batch Operations

```go
pipe := client.Pipeline()
pipe.Set(ctx, "key1", "value1", 0)
pipe.Set(ctx, "key2", "value2", 0)
pipe.Set(ctx, "key3", "value3", 0)
_, err := pipe.Exec(ctx)
```

### 4. Configure Pool Size Based on Load

```go
// Calculate based on: (expected concurrent requests) * 1.5
poolSize := int(float64(expectedConcurrentRequests) * 1.5)
client, err := myredis.NewClient(
    ctx,
    redisURL,
    myredis.WithPoolSize(poolSize),
    myredis.WithMinIdleConns(poolSize/5),
)
```

### 5. Monitor Health in Production

```go
// Health check endpoint
func healthHandler(w http.ResponseWriter, r *http.Request) {
    ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
    defer cancel()

    if err := redisClient.HealthCheck(ctx); err != nil {
        http.Error(w, "Redis unhealthy", http.StatusServiceUnavailable)
        return
    }

    w.WriteHeader(http.StatusOK)
}
```

## Production Checklist

- [ ] Set appropriate connection pool size
- [ ] Configure timeouts for your use case
- [ ] Implement health checks
- [ ] Add retry logic for critical operations
- [ ] Monitor connection pool metrics
- [ ] Set up alerting for connection failures
- [ ] Use defer to ensure client.Close() is called
- [ ] Test with production-like Redis configuration

## Performance

### Benchmarks

Run benchmarks to understand performance characteristics:

```bash
go test -bench=. -benchmem ./common/dbs/myredis/
```

Sample results (on localhost):
- SET operations: ~100k ops/sec
- GET operations: ~120k ops/sec
- Pipeline (10 ops): ~200k ops/sec

## Examples

### Session Storage

```go
func saveSession(ctx context.Context, sessionID string, data map[string]string) error {
    key := "session:" + sessionID
    ttl := 30 * time.Minute
    return client.HSet(ctx, key, data).Err()
}

func getSession(ctx context.Context, sessionID string) (map[string]string, error) {
    key := "session:" + sessionID
    return client.HGetAll(ctx, key).Result()
}
```

### Rate Limiting

```go
func checkRateLimit(ctx context.Context, userID string, limit int, window time.Duration) (bool, error) {
    key := "rate_limit:" + userID
    count, err := client.Incr(ctx, key).Result()
    if err != nil {
        return false, err
    }

    if count == 1 {
        client.Expire(ctx, key, window)
    }

    return count <= int64(limit), nil
}
```

### Caching

```go
func getCachedUser(ctx context.Context, userID string) (*User, error) {
    key := "user:" + userID
    val, err := client.Get(ctx, key).Result()
    if err == redis.Nil {
        // Cache miss - fetch from database
        user, err := fetchUserFromDB(userID)
        if err != nil {
            return nil, err
        }

        // Store in cache
        data, _ := json.Marshal(user)
        client.Set(ctx, key, data, 1*time.Hour)
        return user, nil
    } else if err != nil {
        return nil, err
    }

    // Cache hit - unmarshal and return
    var user User
    err = json.Unmarshal([]byte(val), &user)
    return &user, err
}
```

## Troubleshooting

### Connection Refused

```
Error: failed to connect to redis: dial tcp 127.0.0.1:6379: connect: connection refused
```

**Solution:** Ensure Redis server is running and accessible.

### Timeout Errors

```
Error: i/o timeout
```

**Solution:** Increase timeouts or check network connectivity:

```go
client, err := myredis.NewClient(
    ctx,
    redisURL,
    myredis.WithDialTimeout(10*time.Second),
    myredis.WithReadTimeout(5*time.Second),
)
```

### Pool Exhaustion

```
Error: connection pool exhausted
```

**Solution:** Increase pool size or check for connection leaks:

```go
client, err := myredis.NewClient(
    ctx,
    redisURL,
    myredis.WithPoolSize(100),
)
```
