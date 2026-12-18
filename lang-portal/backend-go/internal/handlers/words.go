package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"lang-portal/internal/db"
)

// GetWords handles GET /api/words.
func (h *Handler) GetWords(c *gin.Context) {
	res, err := db.GetWords(h.DB, parsePage(c), db.DefaultPerPage)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

// GetWordByID handles GET /api/words/:id.
func (h *Handler) GetWordByID(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	word, err := db.GetWordByID(h.DB, id)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, word)
}
