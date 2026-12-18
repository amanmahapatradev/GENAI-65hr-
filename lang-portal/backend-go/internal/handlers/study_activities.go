package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"lang-portal/internal/db"
	"lang-portal/internal/models"
)

// GetStudyActivities handles GET /api/study_activities.
func (h *Handler) GetStudyActivities(c *gin.Context) {
	items, err := db.GetStudyActivities(h.DB)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, items)
}

// GetStudyActivityByID handles GET /api/study_activities/:id.
func (h *Handler) GetStudyActivityByID(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	item, err := db.GetStudyActivityByID(h.DB, id)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, item)
}

// GetStudyActivityStudySessions handles GET /api/study_activities/:id/study_sessions.
func (h *Handler) GetStudyActivityStudySessions(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	res, err := db.GetStudyActivitySessions(h.DB, id, parsePage(c), db.DefaultPerPage)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

// LaunchStudyActivity handles POST /api/study_activities.
func (h *Handler) LaunchStudyActivity(c *gin.Context) {
	var req models.CreateStudySessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	created, err := db.CreateStudySession(h.DB, req.GroupID, req.StudyActivityID)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, created)
}
