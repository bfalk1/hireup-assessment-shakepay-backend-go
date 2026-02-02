/*
Withdrawal Handler

HTTP handlers for withdrawal-related endpoints.
*/

package handler

import (
	"encoding/json"
	"net/http"

	"github.com/shakepay/withdrawal-assessment/internal/service"
)

// WithdrawalHandler handles withdrawal HTTP requests.
type WithdrawalHandler struct {
	withdrawalService *service.WithdrawalService
}

// NewWithdrawalHandler creates a new withdrawal handler.
func NewWithdrawalHandler(ws *service.WithdrawalService) *WithdrawalHandler {
	return &WithdrawalHandler{
		withdrawalService: ws,
	}
}

// WithdrawalResponse represents the response for a withdrawal request.
type WithdrawalResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	UserID  string `json:"user_id,omitempty"`
}

// LimitResponse represents the response for a limit check request.
type LimitResponse struct {
	UserID    string  `json:"user_id"`
	Remaining float64 `json:"remaining_limit"`
}

// HandleWithdraw processes a withdrawal request.
// This endpoint is protected by the LimitEnforcementMiddleware.
// If this handler is reached, the withdrawal has been approved.
//
// Method: POST /api/withdraw
// Headers:
//   - X-User-Id: User identifier
//   - X-Withdrawal-Amount: Amount to withdraw
func (h *WithdrawalHandler) HandleWithdraw(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost && r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID := r.Header.Get("X-User-Id")

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(WithdrawalResponse{
		Status:  "approved",
		Message: "Withdrawal processed successfully",
		UserID:  userID,
	})
}

// HandleGetLimit returns the remaining daily limit for a user.
//
// Method: GET /api/limit/{user_id}
// URL Param: user_id - The user identifier
func (h *WithdrawalHandler) HandleGetLimit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract user_id from URL path
	// For simplicity, using header instead of path parameter
	userID := r.Header.Get("X-User-Id")
	if userID == "" {
		http.Error(w, "X-User-Id header required", http.StatusBadRequest)
		return
	}

	// TODO: Get remaining limit from service
	// remaining, err := h.withdrawalService.GetRemainingLimit(r.Context(), userID)
	// if err != nil {
	//     http.Error(w, err.Error(), http.StatusInternalServerError)
	//     return
	// }

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(LimitResponse{
		UserID:    userID,
		Remaining: -1, // TODO: Replace with actual remaining limit
	})
}

// HandleHealth returns the health status of the service.
//
// Method: GET /health
func (h *WithdrawalHandler) HandleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "healthy",
		"service": "withdrawal-limit-enforcement",
	})
}
