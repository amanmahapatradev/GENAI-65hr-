package db

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestMigratorLifecycle(t *testing.T) {
	tempDir := t.TempDir()
	migDir := filepath.Join(tempDir, "migrations")
	if err := os.MkdirAll(migDir, 0o755); err != nil {
		t.Fatalf("mkdir migrations: %v", err)
	}

	writeSQL := func(name, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(migDir, name), []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}

	writeSQL("0002_create_items.sql", `CREATE TABLE items (id INTEGER PRIMARY KEY, name TEXT NOT NULL);`)
	writeSQL("0001_init.sql", `CREATE TABLE IF NOT EXISTS schema_migrations (version TEXT PRIMARY KEY, applied_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP);`)
	writeSQL("notes.txt", `ignored`)

	database, err := Open(filepath.Join(tempDir, "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer database.Close()

	m := NewMigrator(database, migDir)

	// Pending lists only .sql files in ascending filename order.
	pending, err := m.Pending()
	if err != nil {
		t.Fatalf("Pending: %v", err)
	}
	wantPending := []string{"0001_init.sql", "0002_create_items.sql"}
	if !slices.Equal(pending, wantPending) {
		t.Fatalf("pending = %v, want %v", pending, wantPending)
	}

	// Up applies pending migrations in order.
	applied, err := m.Up()
	if err != nil {
		t.Fatalf("Up: %v", err)
	}
	if !slices.Equal(applied, wantPending) {
		t.Fatalf("applied = %v, want %v", applied, wantPending)
	}

	// Second Up is a no-op.
	appliedAgain, err := m.Up()
	if err != nil {
		t.Fatalf("second Up: %v", err)
	}
	if len(appliedAgain) != 0 {
		t.Fatalf("expected 0 migrations on second Up, got %v", appliedAgain)
	}

	// Status reports both as applied with timestamps.
	statuses, err := m.Status()
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	if len(statuses) != 2 {
		t.Fatalf("expected 2 statuses, got %d", len(statuses))
	}
	for _, s := range statuses {
		if !s.Applied || s.AppliedAt == "" {
			t.Fatalf("expected applied status with timestamp, got %+v", s)
		}
	}

	// Adding a new migration applies only that file.
	writeSQL("0003_add_value.sql", `ALTER TABLE items ADD COLUMN value INTEGER NOT NULL DEFAULT 0;`)
	pending, err = m.Pending()
	if err != nil {
		t.Fatalf("Pending after 0003: %v", err)
	}
	if !slices.Equal(pending, []string{"0003_add_value.sql"}) {
		t.Fatalf("pending after 0003 = %v", pending)
	}
	applied, err = m.Up()
	if err != nil {
		t.Fatalf("Up after 0003: %v", err)
	}
	if !slices.Equal(applied, []string{"0003_add_value.sql"}) {
		t.Fatalf("applied after 0003 = %v", applied)
	}
}

func TestMigratorRollbackOnFailure(t *testing.T) {
	tempDir := t.TempDir()
	migDir := filepath.Join(tempDir, "migrations")
	if err := os.MkdirAll(migDir, 0o755); err != nil {
		t.Fatalf("mkdir migrations: %v", err)
	}

	badSQL := `
		CREATE TABLE partial (id INTEGER PRIMARY KEY);
		INVALID SQL STATEMENT;
	`
	if err := os.WriteFile(filepath.Join(migDir, "0001_bad.sql"), []byte(badSQL), 0o644); err != nil {
		t.Fatalf("write bad migration: %v", err)
	}

	database, err := Open(filepath.Join(tempDir, "rollback.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer database.Close()

	m := NewMigrator(database, migDir)
	if _, err := m.Up(); err == nil {
		t.Fatalf("expected error from invalid SQL migration")
	}

	// Failed migration must not be recorded in schema_migrations.
	pending, err := m.Pending()
	if err != nil {
		t.Fatalf("Pending after rollback: %v", err)
	}
	if !slices.Equal(pending, []string{"0001_bad.sql"}) {
		t.Fatalf("expected 0001_bad.sql to remain pending, got %v", pending)
	}

	// Table created before the failing statement must be rolled back.
	var count int
	if err := database.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'partial'`).Scan(&count); err != nil {
		t.Fatalf("query sqlite_master: %v", err)
	}
	if count != 0 {
		t.Fatalf("expected partial table to be rolled back, found %d", count)
	}
}
