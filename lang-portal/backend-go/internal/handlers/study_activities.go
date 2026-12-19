package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"lang-portal/internal/models"
)

// GetStudyActivities handles GET /api/study_activities.
func (h *Handler) GetStudyActivities(c *gin.Context) {
	items, err := h.Service.GetStudyActivities()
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
	item, err := h.Service.GetStudyActivityByID(id)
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
	res, err := h.Service.GetStudyActivitySessions(id, parsePage(c))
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
	created, err := h.Service.LaunchStudyActivity(req.GroupID, req.StudyActivityID)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, created)
}

// UpdateStudyActivity handles PUT /api/study_activities/:id.
func (h *Handler) UpdateStudyActivity(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	var req models.UpdateStudyActivityRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	updated, err := h.Service.UpdateStudyActivity(id, req)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, updated)
}

// DeleteStudyActivity handles DELETE /api/study_activities/:id.
func (h *Handler) DeleteStudyActivity(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	if err := h.Service.DeleteStudyActivity(id); err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, models.MessageResponse{
		Success: true,
		Message: "Study activity deleted",
	})
}
