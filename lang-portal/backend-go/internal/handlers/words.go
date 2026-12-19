package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"lang-portal/internal/models"
)

// GetWords handles GET /api/words.
func (h *Handler) GetWords(c *gin.Context) {
	res, err := h.Service.GetWords(parsePage(c))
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
	word, err := h.Service.GetWordByID(id)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, word)
}

// CreateWord handles POST /api/words.
func (h *Handler) CreateWord(c *gin.Context) {
	var req models.UpsertWordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	created, err := h.Service.CreateWord(req)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, created)
}

// UpdateWord handles PUT /api/words/:id.
func (h *Handler) UpdateWord(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	var req models.UpsertWordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	updated, err := h.Service.UpdateWord(id, req)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, updated)
}

// DeleteWord handles DELETE /api/words/:id.
func (h *Handler) DeleteWord(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	if err := h.Service.DeleteWord(id); err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, models.MessageResponse{
		Success: true,
		Message: "Word deleted",
	})
}
