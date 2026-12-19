package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// GetLastStudySession handles GET /api/dashboard/last_study_session.
func (h *Handler) GetLastStudySession(c *gin.Context) {
	session, err := h.Service.GetLastStudySession()
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, session)
}

// GetStudyProgress handles GET /api/dashboard/study_progress.
func (h *Handler) GetStudyProgress(c *gin.Context) {
	progress, err := h.Service.GetStudyProgress()
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, progress)
}

// GetQuickStats handles GET /api/dashboard/quick_stats.
func (h *Handler) GetQuickStats(c *gin.Context) {
	stats, err := h.Service.GetQuickStats()
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, stats)
}
