package db

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	_ "modernc.org/sqlite"
)

const (
	DefaultDBPath        = "words.db"
	DefaultMigrationsDir = "db/migrations"
	DefaultSeedsDir      = "db/seeds"
)

// WordSeedGroup maps a seed JSON file to its target vocabulary group name.
type WordSeedGroup struct {
	FileName  string
	GroupName string
}

// DefaultWordSeeds defines the seed DSL linking each JSON seed file to its group.
var DefaultWordSeeds = []WordSeedGroup{
	{FileName: "data_verbs.json", GroupName: "Core Verbs"},
	{FileName: "data_adjectives.json", GroupName: "Core Adjectives"},
	{FileName: "data_greetings.json", GroupName: "Basic Greetings"},
}

type seedWord struct {
	Kanji    string          `json:"kanji"`
	Japanese string          `json:"japanese"`
	Romaji   string          `json:"romaji"`
	English  string          `json:"english"`
	Parts    json.RawMessage `json:"parts"`
}

type seedActivity struct {
	Name         string `json:"name"`
	ThumbnailURL string `json:"thumbnail_url"`
	Description  string `json:"description"`
	URL          string `json:"url"`
}

// Open opens the SQLite database and enables foreign key enforcement.
func Open(dbPath string) (*sql.DB, error) {
	database, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite %s: %w", dbPath, err)
	}
	if _, err := database.Exec("PRAGMA foreign_keys = ON;"); err != nil {
		database.Close()
		return nil, fmt.Errorf("enable foreign_keys: %w", err)
	}
	if err := database.Ping(); err != nil {
		database.Close()
		return nil, fmt.Errorf("ping sqlite %s: %w", dbPath, err)
	}
	return database, nil
}

// InitDB initializes the SQLite database file on disk if it does not already exist.
func InitDB(dbPath string) error {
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
	return database.Close()
}

// Migrate executes all pending .sql files in migrationsDir in ascending filename order.
func Migrate(database *sql.DB, migrationsDir string) error {
	if _, err := database.Exec(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version TEXT PRIMARY KEY,
			applied_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
	`); err != nil {
		return fmt.Errorf("ensure schema_migrations: %w", err)
	}

	entries, err := os.ReadDir(migrationsDir)
	if err != nil {
		return fmt.Errorf("read migrations dir %s: %w", migrationsDir, err)
	}

	var files []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".sql") {
			files = append(files, entry.Name())
		}
	}
	sort.Strings(files)

	for _, name := range files {
		var exists int
		err := database.QueryRow(`SELECT COUNT(1) FROM schema_migrations WHERE version = ?`, name).Scan(&exists)
		if err != nil {
			return fmt.Errorf("check migration %s: %w", name, err)
		}
		if exists > 0 {
			continue
		}

		content, err := os.ReadFile(filepath.Join(migrationsDir, name))
		if err != nil {
			return fmt.Errorf("read migration %s: %w", name, err)
		}

		tx, err := database.Begin()
		if err != nil {
			return fmt.Errorf("begin migration %s: %w", name, err)
		}
		if _, err := tx.Exec(string(content)); err != nil {
			tx.Rollback()
			return fmt.Errorf("exec migration %s: %w", name, err)
		}
		if _, err := tx.Exec(`INSERT INTO schema_migrations (version) VALUES (?)`, name); err != nil {
			tx.Rollback()
			return fmt.Errorf("record migration %s: %w", name, err)
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit migration %s: %w", name, err)
		}
	}
	return nil
}

// Seed loads study activities and vocabulary JSON seed files from seedsDir.
func Seed(database *sql.DB, seedsDir string) error {
	if err := seedActivities(database, filepath.Join(seedsDir, "study_activities.json")); err != nil {
		return err
	}
	for _, spec := range DefaultWordSeeds {
		if err := seedWordGroup(database, filepath.Join(seedsDir, spec.FileName), spec.GroupName); err != nil {
			return err
		}
	}
	return nil
}

func seedActivities(database *sql.DB, filePath string) error {
	raw, err := os.ReadFile(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("read activities seed %s: %w", filePath, err)
	}
	var items []seedActivity
	if err := json.Unmarshal(raw, &items); err != nil {
		return fmt.Errorf("parse activities seed %s: %w", filePath, err)
	}

	tx, err := database.Begin()
	if err != nil {
		return err
	}
	for _, a := range items {
		if _, err := tx.Exec(
			`INSERT OR IGNORE INTO study_activities (name, thumbnail_url, description, url) VALUES (?, ?, ?, ?)`,
			a.Name, a.ThumbnailURL, a.Description, a.URL,
		); err != nil {
			tx.Rollback()
			return fmt.Errorf("insert activity %s: %w", a.Name, err)
		}
	}
	return tx.Commit()
}

func seedWordGroup(database *sql.DB, filePath, groupName string) error {
	raw, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("read seed %s: %w", filePath, err)
	}
	var words []seedWord
	if err := json.Unmarshal(raw, &words); err != nil {
		return fmt.Errorf("parse seed %s: %w", filePath, err)
	}

	tx, err := database.Begin()
	if err != nil {
		return err
	}

	if _, err := tx.Exec(`INSERT OR IGNORE INTO groups (name) VALUES (?)`, groupName); err != nil {
		tx.Rollback()
		return fmt.Errorf("insert group %s: %w", groupName, err)
	}
	var groupID int
	if err := tx.QueryRow(`SELECT id FROM groups WHERE name = ?`, groupName).Scan(&groupID); err != nil {
		tx.Rollback()
		return fmt.Errorf("select group %s: %w", groupName, err)
	}

	for _, w := range words {
		jp := w.Japanese
		if jp == "" {
			jp = w.Kanji
		}
		parts := string(w.Parts)
		if parts == "" {
			parts = "{}"
		}

		var wordID int
		err := tx.QueryRow(
			`SELECT id FROM words WHERE japanese = ? AND romaji = ? AND english = ?`,
			jp, w.Romaji, w.English,
		).Scan(&wordID)
		if err == sql.ErrNoRows {
			res, err := tx.Exec(
				`INSERT INTO words (japanese, romaji, english, parts) VALUES (?, ?, ?, ?)`,
				jp, w.Romaji, w.English, parts,
			)
			if err != nil {
				tx.Rollback()
				return fmt.Errorf("insert word %s: %w", jp, err)
			}
			id64, _ := res.LastInsertId()
			wordID = int(id64)
		} else if err != nil {
			tx.Rollback()
			return fmt.Errorf("query word %s: %w", jp, err)
		}

		if _, err := tx.Exec(
			`INSERT OR IGNORE INTO words_groups (word_id, group_id) VALUES (?, ?)`,
			wordID, groupID,
		); err != nil {
			tx.Rollback()
			return fmt.Errorf("link word %d to group %d: %w", wordID, groupID, err)
		}
	}

	return tx.Commit()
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
