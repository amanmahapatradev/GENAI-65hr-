package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// MigrationStatus reports whether a migration file has been applied to the database.
type MigrationStatus struct {
	Version   string
	Applied   bool
	AppliedAt string
}

// Migrator manages ordered, transactional SQL schema migrations tracked in schema_migrations.
type Migrator struct {
	db  *sql.DB
	dir string
}

// NewMigrator creates a Migrator operating on database using SQL files from migrationsDir.
func NewMigrator(database *sql.DB, migrationsDir string) *Migrator {
	return &Migrator{
		db:  database,
		dir: migrationsDir,
	}
}

// EnsureTable creates the schema_migrations tracking table if it does not exist.
func (m *Migrator) EnsureTable() error {
	if _, err := m.db.Exec(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version TEXT PRIMARY KEY,
			applied_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
	`); err != nil {
		return fmt.Errorf("ensure schema_migrations: %w", err)
	}
	return nil
}

// ListFiles returns all .sql migration filenames in m.dir sorted in ascending order.
func (m *Migrator) ListFiles() ([]string, error) {
	entries, err := os.ReadDir(m.dir)
	if err != nil {
		return nil, fmt.Errorf("read migrations dir %s: %w", m.dir, err)
	}

	files := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".sql") {
			files = append(files, entry.Name())
		}
	}
	sort.Strings(files)
	return files, nil
}

// Applied returns a map of applied migration versions to their applied_at timestamps.
func (m *Migrator) Applied() (map[string]string, error) {
	if err := m.EnsureTable(); err != nil {
		return nil, err
	}

	rows, err := m.db.Query(`SELECT version, applied_at FROM schema_migrations ORDER BY version ASC`)
	if err != nil {
		return nil, fmt.Errorf("query schema_migrations: %w", err)
	}
	defer rows.Close()

	applied := make(map[string]string)
	for rows.Next() {
		var version, appliedAt string
		if err := rows.Scan(&version, &appliedAt); err != nil {
			return nil, fmt.Errorf("scan schema_migrations: %w", err)
		}
		applied[version] = appliedAt
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate schema_migrations: %w", err)
	}
	return applied, nil
}

// Status returns the ordered list of all migration files along with their applied state.
func (m *Migrator) Status() ([]MigrationStatus, error) {
	files, err := m.ListFiles()
	if err != nil {
		return nil, err
	}
	applied, err := m.Applied()
	if err != nil {
		return nil, err
	}

	statuses := make([]MigrationStatus, 0, len(files))
	for _, name := range files {
		appliedAt, ok := applied[name]
		statuses = append(statuses, MigrationStatus{
			Version:   name,
			Applied:   ok,
			AppliedAt: appliedAt,
		})
	}
	return statuses, nil
}

// Pending returns migration filenames that have not yet been applied, in execution order.
func (m *Migrator) Pending() ([]string, error) {
	statuses, err := m.Status()
	if err != nil {
		return nil, err
	}

	var pending []string
	for _, s := range statuses {
		if !s.Applied {
			pending = append(pending, s.Version)
		}
	}
	return pending, nil
}

// Up applies all pending migrations in ascending filename order, each within its own transaction.
// It returns the filenames of the migrations applied during this call.
func (m *Migrator) Up() ([]string, error) {
	pending, err := m.Pending()
	if err != nil {
		return nil, err
	}

	var applied []string
	for _, name := range pending {
		content, err := os.ReadFile(filepath.Join(m.dir, name))
		if err != nil {
			return applied, fmt.Errorf("read migration %s: %w", name, err)
		}

		tx, err := m.db.Begin()
		if err != nil {
			return applied, fmt.Errorf("begin migration %s: %w", name, err)
		}
		if _, err := tx.Exec(string(content)); err != nil {
			_ = tx.Rollback()
			return applied, fmt.Errorf("exec migration %s: %w", name, err)
		}
		if _, err := tx.Exec(`INSERT INTO schema_migrations (version) VALUES (?)`, name); err != nil {
			_ = tx.Rollback()
			return applied, fmt.Errorf("record migration %s: %w", name, err)
		}
		if err := tx.Commit(); err != nil {
			return applied, fmt.Errorf("commit migration %s: %w", name, err)
		}
		applied = append(applied, name)
	}
	return applied, nil
}
