package service

import (
	"database/sql"

	"lang-portal/internal/db"
)

// DefaultPerPage is the default page size for paginated endpoints.
const DefaultPerPage = db.DefaultPerPage

// ErrNotFound is returned when a requested record does not exist.
var ErrNotFound = db.ErrNotFound

// ErrConflict is returned when creating or updating violates a uniqueness constraint.
var ErrConflict = db.ErrConflict

// ErrInvalidInput is returned when a caller provides invalid or blank input values.
var ErrInvalidInput = db.ErrInvalidInput

// Service coordinates business logic and database operations for the portal API.
type Service struct {
	db            *sql.DB
	migrationsDir string
	seedsDir      string
	perPage       int
}

// New creates a Service backed by the provided SQLite database and asset directories.
func New(database *sql.DB, migrationsDir, seedsDir string) *Service {
	return &Service{
		db:            database,
		migrationsDir: migrationsDir,
		seedsDir:      seedsDir,
		perPage:       DefaultPerPage,
	}
}

func normalizePage(page int) int {
	if page < 1 {
		return 1
	}
	return page
}
