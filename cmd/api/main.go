// Package main is the entry point for the Shakepay Withdrawal API.
package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/hireup/shakepay-assessment/internal/middleware"
	"github.com/hireup/shakepay-assessment/internal/repository"
	"github.com/hireup/shakepay-assessment/internal/service"
)

func main() {
	// Initialize repository (singleton - simulates persistent database)
	repo := repository.NewLegacyWalletRepository()

	// Initialize withdrawal service
	withdrawalService := service.NewWithdrawalService(repo)

	// Initialize middleware
	withdrawalMiddleware := middleware.NewWithdrawalEnforcementMiddleware(withdrawalService)

	// Set up Gin router
	r := gin.Default()

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "healthy",
			"service": "withdrawal-service",
		})
	})

	// Balance check (no withdrawal middleware)
	r.GET("/api/balance", func(c *gin.Context) {
		userID := c.GetHeader("X-User-Id")
		if userID == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Missing X-User-Id header"})
			return
		}
		
		balance, err := withdrawalService.GetBalance(userID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		
		limit, _ := withdrawalService.GetRemainingDailyLimit(userID)
		
		c.JSON(http.StatusOK, gin.H{
			"user_id":          userID,
			"balance":          balance,
			"remaining_limit":  limit,
		})
	})

	// Protected withdrawal route
	withdraw := r.Group("/api/withdraw")
	withdraw.Use(withdrawalMiddleware.Handle())
	{
		withdraw.POST("", handleWithdraw)
	}

	// Start server
	log.Println("Starting Shakepay Withdrawal API on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}

func handleWithdraw(c *gin.Context) {
	// If we reach here, the withdrawal was approved
	c.JSON(http.StatusOK, gin.H{
		"status":  "approved",
		"message": "Withdrawal processed successfully",
	})
}
