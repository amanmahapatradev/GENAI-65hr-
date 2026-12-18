package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"lang-portal/internal/db"
)

// GetGroups handles GET /api/groups.
func (h *Handler) GetGroups(c *gin.Context) {
	res, err := db.GetGroups(h.DB, parsePage(c), db.DefaultPerPage)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

// GetGroupByID handles GET /api/groups/:id.
func (h *Handler) GetGroupByID(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	group, err := db.GetGroupByID(h.DB, id)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, group)
}

// GetGroupWords handles GET /api/groups/:id/words.
func (h *Handler) GetGroupWords(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	res, err := db.GetGroupWords(h.DB, id, parsePage(c), db.DefaultPerPage)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

// GetGroupStudySessions handles GET /api/groups/:id/study_sessions.
func (h *Handler) GetGroupStudySessions(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	res, err := db.GetGroupStudySessions(h.DB, id, parsePage(c), db.DefaultPerPage)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}
