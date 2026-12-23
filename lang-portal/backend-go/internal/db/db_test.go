package db

import (
	"path/filepath"
	"testing"
)

func TestInitDBCreatesTablesWithoutSeedData(t *testing.T) {
	tempDB := filepath.Join(t.TempDir(), "nested", "words.db")
	migrationsDir := filepath.Join("..", "..", "db", "migrations")

	if err := InitDBWithMigrations(tempDB, migrationsDir); err != nil {
		t.Fatalf("InitDBWithMigrations: %v", err)
	}

	database, err := Open(tempDB)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer database.Close()

	expectedTables := []string{
		"schema_migrations",
		"words",
		"groups",
		"words_groups",
		"study_activities",
		"study_sessions",
		"study_session_activities",
		"word_review_items",
	}
	for _, tbl := range expectedTables {
		var count int
		if err := database.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = ?`, tbl).Scan(&count); err != nil {
			t.Fatalf("check table %s: %v", tbl, err)
		}
		if count != 1 {
			t.Fatalf("expected table %s to be created", tbl)
		}
	}

	// Ensure InitDB loads schema only and inserts no seed data.
	for _, tbl := range []string{"words", "groups", "study_activities", "study_sessions", "word_review_items"} {
		var rows int
		if err := database.QueryRow(`SELECT COUNT(*) FROM ` + tbl).Scan(&rows); err != nil {
			t.Fatalf("count rows in %s: %v", tbl, err)
		}
		if rows != 0 {
			t.Fatalf("expected 0 rows in %s after InitDB, got %d", tbl, rows)
		}
	}
}
