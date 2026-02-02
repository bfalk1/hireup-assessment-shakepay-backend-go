/*
Ledger Repository

This simulates the slow legacy ledger system with ~100ms latency per operation.
DO NOT call this directly on every request - you must implement caching!

IMPORTANT: DO NOT MODIFY THIS FILE.
This interface and implementation is provided as-is and must be used as specified.
*/

package repository

import (
	"context"
	"errors"
	"sync"
	"time"
)

// ErrUserNotFound is returned when the user doesn't exist in the ledger
var ErrUserNotFound = errors.New("user not found")

// LedgerRepository simulates a slow legacy ledger system.
// This has a simulated latency of ~100ms per operation.
// DO NOT MODIFY THIS STRUCT OR ITS METHODS.
type LedgerRepository struct {
	mu          sync.Mutex
	dailyLimits map[string]float64 // user_id -> daily withdrawal limit
	dailyUsage  map[string]float64 // user_id -> amount withdrawn today
}

// NewLedgerRepository creates a new LedgerRepository with pre-seeded test data.
// DO NOT MODIFY THIS FUNCTION.
func NewLedgerRepository() *LedgerRepository {
	return &LedgerRepository{
		dailyLimits: map[string]float64{
			"user_alice":   10000.00, // $10,000 daily limit
			"user_bob":     5000.00,  // $5,000 daily limit
			"user_charlie": 1000.00,  // $1,000 daily limit
			"user_delta":   1000.00,  // $1,000 daily limit (for concurrency test)
		},
		dailyUsage: map[string]float64{
			"user_alice":   0.00,    // $0 used - full limit available
			"user_bob":     4000.00, // $4,000 used - $1,000 remaining
			"user_charlie": 1000.00, // $1,000 used - limit reached
			"user_delta":   0.00,    // $0 used - full limit available (for concurrency test)
		},
	}
}

// GetDailyLimit returns the user's daily withdrawal limit.
// Simulated latency: ~100ms
// DO NOT MODIFY THIS METHOD.
func (r *LedgerRepository) GetDailyLimit(ctx context.Context, userID string) (float64, error) {
	// Simulate database latency
	select {
	case <-time.After(100 * time.Millisecond):
	case <-ctx.Done():
		return 0, ctx.Err()
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	limit, ok := r.dailyLimits[userID]
	if !ok {
		return 0, ErrUserNotFound
	}

	return limit, nil
}

// GetDailyUsage returns the user's current daily withdrawal usage.
// Simulated latency: ~100ms
// DO NOT MODIFY THIS METHOD.
func (r *LedgerRepository) GetDailyUsage(ctx context.Context, userID string) (float64, error) {
	// Simulate database latency
	select {
	case <-time.After(100 * time.Millisecond):
	case <-ctx.Done():
		return 0, ctx.Err()
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.dailyLimits[userID]; !ok {
		return 0, ErrUserNotFound
	}

	usage := r.dailyUsage[userID]
	return usage, nil
}

// GetRemainingLimit returns the user's remaining daily withdrawal limit.
// This is a convenience method that combines GetDailyLimit and GetDailyUsage.
// Simulated latency: ~100ms (single call, not 200ms)
// DO NOT MODIFY THIS METHOD.
func (r *LedgerRepository) GetRemainingLimit(ctx context.Context, userID string) (float64, error) {
	// Simulate database latency
	select {
	case <-time.After(100 * time.Millisecond):
	case <-ctx.Done():
		return 0, ctx.Err()
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	limit, ok := r.dailyLimits[userID]
	if !ok {
		return 0, ErrUserNotFound
	}

	usage := r.dailyUsage[userID]
	return limit - usage, nil
}

// RecordWithdrawal records a withdrawal and updates the daily usage.
// Simulated latency: ~100ms
// Returns an error if the withdrawal would exceed the daily limit.
// DO NOT MODIFY THIS METHOD.
func (r *LedgerRepository) RecordWithdrawal(ctx context.Context, userID string, amount float64) error {
	// Simulate database latency
	select {
	case <-time.After(100 * time.Millisecond):
	case <-ctx.Done():
		return ctx.Err()
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	limit, ok := r.dailyLimits[userID]
	if !ok {
		return ErrUserNotFound
	}

	currentUsage := r.dailyUsage[userID]
	if currentUsage+amount > limit {
		return errors.New("withdrawal would exceed daily limit")
	}

	r.dailyUsage[userID] = currentUsage + amount
	return nil
}

// ResetDailyUsage resets the daily usage for a user.
// This is useful for testing.
// Simulated latency: ~100ms
// DO NOT MODIFY THIS METHOD.
func (r *LedgerRepository) ResetDailyUsage(ctx context.Context, userID string) error {
	// Simulate database latency
	select {
	case <-time.After(100 * time.Millisecond):
	case <-ctx.Done():
		return ctx.Err()
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.dailyLimits[userID]; !ok {
		return ErrUserNotFound
	}

	r.dailyUsage[userID] = 0
	return nil
}

// SetDailyUsage sets the daily usage for a user.
// This is useful for testing specific scenarios.
// Simulated latency: ~100ms
// DO NOT MODIFY THIS METHOD.
func (r *LedgerRepository) SetDailyUsage(ctx context.Context, userID string, amount float64) error {
	// Simulate database latency
	select {
	case <-time.After(100 * time.Millisecond):
	case <-ctx.Done():
		return ctx.Err()
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.dailyLimits[userID]; !ok {
		return ErrUserNotFound
	}

	r.dailyUsage[userID] = amount
	return nil
}

// CreateUser creates a new user with the specified daily limit.
// Useful for testing.
// Simulated latency: ~100ms
// DO NOT MODIFY THIS METHOD.
func (r *LedgerRepository) CreateUser(ctx context.Context, userID string, dailyLimit float64) error {
	// Simulate database latency
	select {
	case <-time.After(100 * time.Millisecond):
	case <-ctx.Done():
		return ctx.Err()
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	r.dailyLimits[userID] = dailyLimit
	r.dailyUsage[userID] = 0

	return nil
}
