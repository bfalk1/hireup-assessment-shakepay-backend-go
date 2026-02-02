# Technical Assessment: Senior Backend Developer (Go)

**Project:** The Withdrawal Limit Enforcement Engine  
**Role:** Senior Backend Developer  
**Tech Stack:** Go 1.22+, net/http, testing  
**Focus:** Concurrency, Goroutines, Channels, Atomic Operations, Race Condition Prevention

---

## Getting Started

Clone this repository:
```bash
git clone [REPO_URL]
cd shakepay-backend-go
```

See `SETUP.md` for detailed setup instructions.

---

## 1. Scenario & Context

You are a Senior Backend Engineer at Shakepay. We're a Montreal-based cryptocurrency exchange, and we need to enforce withdrawal limits to protect our users and comply with regulations.

**The Problem:** We have a legacy ledger system that tracks user balances and daily withdrawal usage. It's reliable but slow (~100ms latency per read/write). We need a high-performance service layer that enforces withdrawal limits in real-time before transactions are processed.

**The "Ask" from Leadership:**
> "Build a robust withdrawal limit enforcement system that checks if a user has remaining daily limit before approving a withdrawal. If a user hits their daily limit, block the withdrawal immediately with a 429 Too Many Requests. This system must handle hundreds of concurrent withdrawal requests without race conditions (over-withdrawal) and must add less than 20ms of latency to the pipeline."

---

## 2. Technical Requirements

### A. The Service Layer (The Gatekeeper)
Create a `WithdrawalService` component.
- Check if user has remaining daily withdrawal limit
- If limit available: Deduct from daily usage and approve
- If limit exceeded: Return error indicating limit reached

### B. The Concurrency Challenge (Race Conditions)
**Scenario:** A user has $1,000 daily withdrawal limit remaining. They submit 10 parallel withdrawal requests of $1,000 each simultaneously (e.g., from multiple devices or API clients).

**Requirement:** Only ONE withdrawal must succeed. The other 9 must fail.

**Constraint:** You cannot rely solely on the database for this check due to latency. You must implement a strategy to handle this "over-withdrawal" problem efficiently using Go's concurrency primitives (sync.Mutex, sync/atomic, channels, etc.).

### C. Performance (The 20ms Limit)
The provided `LedgerRepository` has a simulated latency of 100ms. You must call this repository as minimally as possible while ensuring eventual consistency.

### D. Testing (Critical)
You must implement comprehensive tests:
- **Test 1:** `TestTryWithdraw_ReturnsFalse_WhenLimitExceeded`
- **Test 2:** `TestConcurrentWithdrawals_OnlyOneSucceeds` (10 concurrent $1,000 withdrawals with $1,000 limit = 1 success, 9 failures)

---

## 3. Project Structure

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

---

## 4. What You Need to Implement

### WithdrawalService (`internal/service/withdrawal.go`)
**Status:** Currently returns `ErrNotImplemented`

**Task:** Implement `TryWithdraw(ctx context.Context, userID string, amount float64) (bool, error)`

**Requirements:**
- Implement caching to avoid 100ms database calls
- Add concurrency control (mutex, atomic operations, or channels)
- Ensure < 20ms latency after cache warm-up
- Return `true` if withdrawal approved, `false` if limit exceeded

### LimitEnforcementMiddleware (`internal/middleware/limit_enforcement.go`)
**Status:** Needs implementation

**Task:** Implement the HTTP middleware

**Requirements:**
- Extract `user_id` from `X-User-Id` header
- Extract `amount` from `X-Withdrawal-Amount` header
- Call `WithdrawalService.TryWithdraw()`
- Return `429 Too Many Requests` if limit exceeded
- Allow request to proceed if withdrawal approved

### Tests (`tests/`)
**Status:** Test files provided with stubs

**Task:** Implement all test methods

**Requirements:**
- `TestTryWithdraw_ReturnsFalse_WhenLimitExceeded`
- `TestConcurrentWithdrawals_OnlyOneSucceeds`
- Middleware tests for blocking/allowing requests

---

## 5. Provided Code (DO NOT MODIFY)

### `LedgerRepository` (`internal/repository/ledger.go`)
```go
// This simulates your slow legacy ledger system
// DO NOT MODIFY THIS FILE

type LedgerRepository struct {
    // Internal storage
}

func (r *LedgerRepository) GetDailyLimit(ctx context.Context, userID string) (float64, error)
    // Gets user's daily withdrawal limit. Simulated 100ms latency.

func (r *LedgerRepository) GetDailyUsage(ctx context.Context, userID string) (float64, error)
    // Gets user's current daily usage. Simulated 100ms latency.

func (r *LedgerRepository) RecordWithdrawal(ctx context.Context, userID string, amount float64) error
    // Records a withdrawal. Simulated 100ms latency.

func (r *LedgerRepository) ResetDailyUsage(ctx context.Context, userID string) error
    // Resets daily usage (for testing). Simulated 100ms latency.
```

### Test Users (pre-seeded data)
| User ID | Daily Limit | Current Usage | Remaining |
|---------|-------------|---------------|-----------|
| `user_alice` | $10,000 | $0 | $10,000 |
| `user_bob` | $5,000 | $4,000 | $1,000 |
| `user_charlie` | $1,000 | $1,000 | $0 (limit reached) |
| `user_delta` | $1,000 | $0 | $1,000 (for concurrency test) |

---

## 6. Success Criteria

Your implementation is complete when:
- [ ] All tests implemented and passing (`go test ./...`)
- [ ] `WithdrawalService.TryWithdraw()` fully implemented
- [ ] Middleware registered and working
- [ ] API blocks users who hit their limit (returns 429)
- [ ] Concurrency test passes: 10 x $1,000 withdrawals with $1,000 remaining = 1 success, 9 failures
- [ ] Response time < 20ms (caching prevents 100ms database calls)
- [ ] No race conditions (passes `go test -race`)

---

## 7. Testing

### Run Tests
```bash
# Run all tests
go test ./... -v

# Run with race detector (IMPORTANT!)
go test ./... -race -v

# Run specific test
go test ./tests -run TestConcurrentWithdrawals -v
```

### Test the API
```bash
# Start the API
go run cmd/api/main.go

# Test with a user that has remaining limit
curl -H "X-User-Id: user_alice" -H "X-Withdrawal-Amount: 500.00" http://localhost:8080/api/withdraw

# Test with a user that hit their limit (should return 429)
curl -H "X-User-Id: user_charlie" -H "X-Withdrawal-Amount: 100.00" http://localhost:8080/api/withdraw
```

---

## 8. Evaluation Criteria

We're looking for:
1. **Correctness** - Does the concurrency test pass? Does it pass with `-race`?
2. **Go Idioms** - Proper use of goroutines, channels, sync primitives
3. **Performance** - Is latency under 20ms after cache warm-up?
4. **Code Quality** - Clean, readable, well-organized Go code
5. **Testing** - Comprehensive tests that verify requirements
6. **Error Handling** - Proper Go error handling patterns

---

## 9. Hints

- Consider using `sync.Mutex` or `sync.RWMutex` for protecting shared state
- The `sync/atomic` package provides lock-free atomic operations
- Go's channels can be used for synchronization
- Think about cache warming strategies
- Use `context.Context` for timeout and cancellation
- Consider using `errgroup` for managing concurrent operations in tests

---

## Questions?

If anything is unclear, make reasonable assumptions and document them. We're more interested in your problem-solving approach than perfect requirements interpretation.

Bonne chance! 🚀 (That's "Good luck" in French - we're a Montreal company!)
