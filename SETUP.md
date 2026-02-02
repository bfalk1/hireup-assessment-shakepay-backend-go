# Setup Instructions

## Prerequisites

- Go 1.22 or higher
- A code editor with Go support (VS Code with Go extension recommended)

## Quick Start

### 1. Verify Go Installation

```bash
go version
# Should show go1.22.x or higher
```

### 2. Download Dependencies

```bash
go mod download
```

### 3. Run Tests

```bash
# Run all tests
go test ./... -v

# Run with race detector (CRITICAL for concurrency testing)
go test ./... -race -v

# Run with coverage
go test ./... -cover -v

# Run specific test file
go test ./tests -run TestWithdrawalService -v
```

### 4. Run the API

```bash
go run cmd/api/main.go
```

The API will be available at `http://localhost:8080`

### 5. Test the API

```bash
# Health check
curl http://localhost:8080/health

# Withdrawal with remaining limit (should succeed once implemented)
curl -X POST \
  -H "X-User-Id: user_alice" \
  -H "X-Withdrawal-Amount: 500.00" \
  http://localhost:8080/api/withdraw

# Withdrawal at limit (should return 429 once implemented)
curl -X POST \
  -H "X-User-Id: user_charlie" \
  -H "X-Withdrawal-Amount: 100.00" \
  http://localhost:8080/api/withdraw
```

## Project Structure

```
shakepay-backend-go/
├── cmd/
│   └── api/
│       └── main.go                      # Application entry point
├── internal/
│   ├── repository/
│   │   └── ledger.go                    # PROVIDED - DO NOT MODIFY
│   ├── service/
│   │   └── withdrawal.go                # TODO: Implement
│   ├── middleware/
│   │   └── limit_enforcement.go         # TODO: Implement
│   └── handler/
│       └── withdrawal.go                # TODO: Implement
├── tests/
│   ├── withdrawal_service_test.go       # TODO: Implement tests
│   └── middleware_test.go               # TODO: Implement tests
├── go.mod
├── README.md
└── SETUP.md
```

## Troubleshooting

### Import Errors

Make sure you're running from the project root directory:
```bash
cd shakepay-backend-go
go mod tidy
go test ./... -v
```

### Race Condition Detection

Always test with the race detector:
```bash
go test ./... -race -v
```

If you see "DATA RACE" warnings, your concurrency implementation needs work.

### Context Timeouts

If tests timeout, check that you're:
1. Using the provided context correctly
2. Not blocking indefinitely on channels or locks
3. Handling the `ctx.Done()` channel

## Tips

1. **Start with tests** - Implement the test cases first to understand the requirements
2. **Use sync.Mutex** - Go's sync.Mutex is your friend for protecting shared state
3. **Think about caching** - A map with user_id keys can serve as a simple cache
4. **Goroutines for async writes** - Use goroutines for fire-and-forget DB persistence
5. **Race detector is mandatory** - `go test -race` must pass

## Useful Go Concurrency Patterns

### Mutex-protected map
```go
type Cache struct {
    mu    sync.Mutex
    data  map[string]float64
}

func (c *Cache) Get(key string) (float64, bool) {
    c.mu.Lock()
    defer c.mu.Unlock()
    val, ok := c.data[key]
    return val, ok
}
```

### Atomic operations
```go
import "sync/atomic"

var counter int64

func increment() {
    atomic.AddInt64(&counter, 1)
}
```

### Channel-based synchronization
```go
done := make(chan struct{})
go func() {
    // do work
    close(done)
}()
<-done // wait for completion
```
