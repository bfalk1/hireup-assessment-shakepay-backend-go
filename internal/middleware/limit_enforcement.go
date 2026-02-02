/*
Withdrawal Limit Enforcement Middleware

TODO: Implement this middleware to enforce withdrawal limits on every request.

Requirements:
- Intercept every withdrawal HTTP request
- If user has remaining limit: Deduct and allow request to proceed
- If user has exceeded limit: Return 429 Too Many Requests
- Must handle concurrency (race conditions)
- Must add less than 20ms latency
*/

package middleware

import (
	"net/http"
	"strconv"

	"github.com/shakepay/withdrawal-assessment/internal/service"
)

// LimitEnforcementMiddleware enforces withdrawal limits on every withdrawal request.
//
// Expected headers:
// - X-User-Id: The user identifier
// - X-Withdrawal-Amount: The withdrawal amount (float)
type LimitEnforcementMiddleware struct {
	withdrawalService *service.WithdrawalService
}

// NewLimitEnforcementMiddleware creates a new middleware instance.
func NewLimitEnforcementMiddleware(ws *service.WithdrawalService) *LimitEnforcementMiddleware {
	return &LimitEnforcementMiddleware{
		withdrawalService: ws,
	}
}

// Wrap wraps an HTTP handler with limit enforcement.
//
// TODO: Implement the middleware:
// - Extract user_id from X-User-Id header
// - Extract amount from X-Withdrawal-Amount header
// - Call withdrawalService.TryWithdraw() to attempt the withdrawal
// - Return 429 Too Many Requests if limit exceeded
// - Allow request to proceed if withdrawal approved
// - Handle missing headers appropriately (400 Bad Request)
func (m *LimitEnforcementMiddleware) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// TODO: Implement limit enforcement

		// Hints:
		// 1. Extract X-User-Id header
		//    userID := r.Header.Get("X-User-Id")
		//    if userID == "" { return 400 Bad Request }
		//
		// 2. Extract X-Withdrawal-Amount header
		//    amountStr := r.Header.Get("X-Withdrawal-Amount")
		//    amount, err := strconv.ParseFloat(amountStr, 64)
		//    if err != nil { return 400 Bad Request }
		//
		// 3. Call TryWithdraw
		//    approved, err := m.withdrawalService.TryWithdraw(r.Context(), userID, amount)
		//
		// 4. If not approved or error, return 429
		//    w.WriteHeader(http.StatusTooManyRequests)
		//    w.Write([]byte("daily withdrawal limit exceeded"))
		//    return
		//
		// 5. If approved, call next handler
		//    next.ServeHTTP(w, r)

		// For now, just pass through (remove this once implemented)
		next.ServeHTTP(w, r)
	})
}

// Helper function to parse the amount header
func parseAmount(r *http.Request) (float64, error) {
	amountStr := r.Header.Get("X-Withdrawal-Amount")
	if amountStr == "" {
		return 0, nil
	}
	return strconv.ParseFloat(amountStr, 64)
}
