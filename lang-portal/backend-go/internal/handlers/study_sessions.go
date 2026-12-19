package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"lang-portal/internal/models"
)

// GetStudySessions handles GET /api/study_sessions.
func (h *Handler) GetStudySessions(c *gin.Context) {
	res, err := h.Service.GetStudySessions(parsePage(c))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

// GetStudySessionByID handles GET /api/study_sessions/:id.
func (h *Handler) GetStudySessionByID(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	session, err := h.Service.GetStudySessionByID(id)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, session)
}

// GetStudySessionWords handles GET /api/study_sessions/:id/words.
func (h *Handler) GetStudySessionWords(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	res, err := h.Service.GetStudySessionWords(id, parsePage(c))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

// CreateStudySession handles POST /api/study_sessions.
func (h *Handler) CreateStudySession(c *gin.Context) {
	var req models.CreateStudySessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	created, err := h.Service.CreateStudySession(req.GroupID, req.StudyActivityID)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, created)
}

// CreateSessionActivity handles POST /api/study_sessions/:id/activities.
func (h *Handler) CreateSessionActivity(c *gin.Context) {
	sessionID, ok := parseID(c, "id")
	if !ok {
		return
	}
	var req models.CreateSessionActivityRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	created, err := h.Service.CreateSessionActivity(sessionID, req.GroupID, req.StudyActivityID)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, created)
}

// CreateWordReview handles POST /api/study_sessions/:id/words/:word_id/review.
func (h *Handler) CreateWordReview(c *gin.Context) {
	sessionID, ok := parseID(c, "id")
	if !ok {
		return
	}
	wordID, ok := parseID(c, "word_id")
	if !ok {
		return
	}
	var req models.WordReviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	created, err := h.Service.CreateWordReview(sessionID, wordID, *req.Correct)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, created)
}

// CreateActivityWordReview handles POST /api/study_sessions/:id/activities/:activity_id/reviews.
func (h *Handler) CreateActivityWordReview(c *gin.Context) {
	sessionID, ok := parseID(c, "id")
	if !ok {
		return
	}
	activityID, ok := parseID(c, "activity_id")
	if !ok {
		return
	}
	var req models.ActivityWordReviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	created, err := h.Service.CreateActivityWordReview(sessionID, activityID, req.WordID, *req.Correct)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, created)
}
