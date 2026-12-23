package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

const (
	DefaultDBPath        = "words.db"
	DefaultMigrationsDir = "db/migrations"
	DefaultSeedsDir      = "db/seeds"
)

// Open opens the SQLite database and enables foreign key enforcement.
func Open(dbPath string) (*sql.DB, error) {
	database, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite %s: %w", dbPath, err)
	}
	// Keep a single pooled connection so connection-scoped PRAGMAs always apply
	// and concurrent writes do not trigger SQLITE_BUSY errors.
	database.SetMaxOpenConns(1)
	if _, err := database.Exec("PRAGMA foreign_keys = ON;"); err != nil {
		database.Close()
		return nil, fmt.Errorf("enable foreign_keys: %w", err)
	}
	if _, err := database.Exec("PRAGMA busy_timeout = 5000;"); err != nil {
		database.Close()
		return nil, fmt.Errorf("set busy_timeout: %w", err)
	}
	if err := database.Ping(); err != nil {
		database.Close()
		return nil, fmt.Errorf("ping sqlite %s: %w", dbPath, err)
	}
	return database, nil
}

// InitDB initializes the SQLite database file on disk and creates all schema tables
// by applying SQL migrations from DefaultMigrationsDir (schema only, no seed data).
func InitDB(dbPath string) error {
	return InitDBWithMigrations(dbPath, DefaultMigrationsDir)
}

// InitDBWithMigrations initializes dbPath and creates all schema tables using migrationsDir.
func InitDBWithMigrations(dbPath, migrationsDir string) error {
	dir := filepath.Dir(dbPath)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("create db dir: %w", err)
		}
	}
	database, err := Open(dbPath)
	if err != nil {
		return err
	}
	defer database.Close()

	if err := Migrate(database, migrationsDir); err != nil {
		return fmt.Errorf("create schema tables: %w", err)
	}
	return nil
}

// Migrate executes all pending .sql files in migrationsDir in ascending filename order.
func Migrate(database *sql.DB, migrationsDir string) error {
	_, err := NewMigrator(database, migrationsDir).Up()
	return err
}

// Seed loads study activities and vocabulary JSON seed files from seedsDir.
func Seed(database *sql.DB, seedsDir string) error {
	_, err := NewSeeder(database, seedsDir).Seed()
	return err
}

// ResetHistory clears all study sessions and word review items while preserving words and groups.
func ResetHistory(database *sql.DB) error {
	tx, err := database.Begin()
	if err != nil {
		return err
	}
	for _, stmt := range []string{
		`DELETE FROM word_review_items`,
		`DELETE FROM study_session_activities`,
		`DELETE FROM study_sessions`,
	} {
		if _, err := tx.Exec(stmt); err != nil {
			tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}

// FullReset drops all tables, re-runs migrations, and re-seeds initial data.
func FullReset(database *sql.DB, migrationsDir, seedsDir string) error {
	for _, tbl := range []string{
		"word_review_items",
		"study_session_activities",
		"study_sessions",
		"study_activities",
		"words_groups",
		"groups",
		"words",
		"schema_migrations",
	} {
		if _, err := database.Exec(fmt.Sprintf("DROP TABLE IF EXISTS %s;", tbl)); err != nil {
			return fmt.Errorf("drop %s: %w", tbl, err)
		}
	}
	if err := Migrate(database, migrationsDir); err != nil {
		return err
	}
	return Seed(database, seedsDir)
}
