package http

import (
	"net/http"

	"tripura-gpf-backend/internal/repository"

	"github.com/gin-gonic/gin"
)

type GPFHandler struct {
	repo *repository.GPFRepository
}

func NewGPFHandler(repo *repository.GPFRepository) *GPFHandler {
	return &GPFHandler{repo: repo}
}

func (h *GPFHandler) HandleGetStatement(c *gin.Context) {
	seriesID := c.Param("series_id")
	accountNo := c.Param("account_no")
	finYear := c.Query("year") // e.g., ?year=2025-2026

	if seriesID == "" || accountNo == "" || finYear == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Missing required matching query vectors"})
		return
	}

	statement, err := h.repo.GetAnnualStatement(c.Request.Context(), seriesID, accountNo, finYear)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Statement records could not be resolved"})
		return
	}
	c.JSON(http.StatusOK, statement)
}

func (h *GPFHandler) HandleGetSubscriptions(c *gin.Context) {
	seriesID := c.Param("series_id")
	accountNo := c.Param("account_no")

	subs, err := h.repo.GetMonthlySubscriptions(c.Request.Context(), seriesID, accountNo)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to compile transaction history"})
		return
	}
	c.JSON(http.StatusOK, subs)
}

func (h *GPFHandler) HandleGetMissingCredits(c *gin.Context) {
	seriesID := c.Param("series_id")
	accountNo := c.Param("account_no")

	credits, err := h.repo.GetMissingCredits(c.Request.Context(), seriesID, accountNo)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error processing historical logs"})
		return
	}
	c.JSON(http.StatusOK, credits)
}
