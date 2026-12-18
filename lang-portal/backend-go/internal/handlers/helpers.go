package handlers

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"lang-portal/internal/db"
)

// Handler groups database access and directory paths for HTTP route handlers.
type Handler struct {
	DB            *sql.DB
	MigrationsDir string
	SeedsDir      string
}

// New creates a Handler backed by the provided SQLite database.
func New(database *sql.DB, migrationsDir, seedsDir string) *Handler {
	return &Handler{
		DB:            database,
		MigrationsDir: migrationsDir,
		SeedsDir:      seedsDir,
	}
}

func parseID(c *gin.Context, param string) (int, bool) {
	id, err := strconv.Atoi(c.Param(param))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid " + param})
		return 0, false
	}
	return id, true
}

func parsePage(c *gin.Context) int {
	p, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || p < 1 {
		return 1
	}
	return p
}

func respondError(c *gin.Context, err error) {
	if errors.Is(err, db.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
}
