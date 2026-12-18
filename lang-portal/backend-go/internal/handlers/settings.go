package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"lang-portal/internal/db"
	"lang-portal/internal/models"
)

// ResetHistory handles POST /api/reset_history.
func (h *Handler) ResetHistory(c *gin.Context) {
	if err := db.ResetHistory(h.DB); err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, models.MessageResponse{
		Success: true,
		Message: "Study history has been reset",
	})
}

// FullReset handles POST /api/full_reset.
func (h *Handler) FullReset(c *gin.Context) {
	if err := db.FullReset(h.DB, h.MigrationsDir, h.SeedsDir); err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, models.MessageResponse{
		Success: true,
		Message: "System has been fully reset",
	})
}
