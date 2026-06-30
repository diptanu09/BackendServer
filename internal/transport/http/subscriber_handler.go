package http

import (
	"net/http"

	"tripura-gpf-backend/internal/auth"
	"tripura-gpf-backend/internal/models"
	"tripura-gpf-backend/internal/repository"

	"github.com/gin-gonic/gin"
)

type SubscriberHandler struct {
	repo *repository.SubscriberRepository
}

func NewSubscriberHandler(repo *repository.SubscriberRepository) *SubscriberHandler {
	return &SubscriberHandler{repo: repo}
}

// HandleLogin processes the incoming payload and returns a signed JWT session token
func (h *SubscriberHandler) HandleLogin(c *gin.Context) {
	var req models.SubscriberLoginRequest

	// 1. Bind and validate the JSON payload structural integrity
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Malformatted payload structure"})
		return
	}

	// 2. Fetch record credentials directly from Postgres
	storedPin, sub, err := h.repo.VerifySubscriberCredentials(c.Request.Context(), req.SeriesID, req.AccountNo)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error evaluating system record caches"})
		return
	}

	// 3. Evaluate matching metrics safely
	if sub == nil || storedPin != req.Pin {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid registration indices or credentials tracking match"})
		return
	}

	// 4. Issue cryptographic JWT signature
	token, err := auth.GenerateToken(sub.SeriesID, sub.AccountNo, "subscriber")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to compile identity security profiles"})
		return
	}

	c.JSON(http.StatusOK, models.LoginResponse{
		Token:          token,
		SubscriberName: sub.SubscriberName,
		Designation:    sub.Designation,
	})
}
