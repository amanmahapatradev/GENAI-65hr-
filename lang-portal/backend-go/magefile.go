//go:build mage

package main

import (
	"fmt"
	"os"

	"github.com/magefile/mage/mg"
	"lang-portal/internal/db"
)

func dbPath() string {
	if p := os.Getenv("DB_PATH"); p != "" {
		return p
	}
	return db.DefaultDBPath
}

// InitDB initializes the SQLite database file (DB_PATH or words.db) and creates all schema tables.
func InitDB() error {
	path := dbPath()
	if err := db.InitDB(path); err != nil {
		return err
	}
	fmt.Println("Initialized database and created tables:", path)
	return nil
}

// Migrate runs pending SQL migration files from db/migrations in filename order.
func Migrate() error {
	path := dbPath()
	database, err := db.Open(path)
	if err != nil {
		return err
	}
	defer database.Close()

	applied, err := db.NewMigrator(database, db.DefaultMigrationsDir).Up()
	if err != nil {
		return err
	}
	if len(applied) == 0 {
		fmt.Println("No pending migrations for", path)
		return nil
	}
	for _, name := range applied {
		fmt.Printf("Applied migration %s to %s\n", name, path)
	}
	return nil
}

// MigrateStatus prints applied and pending migrations from db/migrations.
func MigrateStatus() error {
	path := dbPath()
	database, err := db.Open(path)
	if err != nil {
		return err
	}
	defer database.Close()

	statuses, err := db.NewMigrator(database, db.DefaultMigrationsDir).Status()
	if err != nil {
		return err
	}
	fmt.Println("Database:", path)
	for _, s := range statuses {
		if s.Applied {
			fmt.Printf("[applied] %s (%s)\n", s.Version, s.AppliedAt)
		} else {
			fmt.Printf("[pending] %s\n", s.Version)
		}
	}
	return nil
}

// Seed imports JSON seed files from db/seeds and populates groups, words, and study activities.
func Seed() error {
	mg.Deps(Migrate)
	path := dbPath()
	database, err := db.Open(path)
	if err != nil {
		return err
	}
	defer database.Close()

	summary, err := db.NewSeeder(database, db.DefaultSeedsDir).Seed()
	if err != nil {
		return err
	}
	fmt.Printf(
		"Seeded %s: %d activities, %d groups, %d words from %d files (%v)\n",
		path, summary.ActivitiesLoaded, summary.GroupsLoaded, summary.WordsLoaded, len(summary.FilesLoaded), summary.FilesLoaded,
	)
	return nil
}

// FullReset drops all tables, re-runs migrations, and re-seeds the database.
func FullReset() error {
	path := dbPath()
	database, err := db.Open(path)
	if err != nil {
		return err
	}
	defer database.Close()

	if err := db.FullReset(database, db.DefaultMigrationsDir, db.DefaultSeedsDir); err != nil {
		return err
	}
	fmt.Println("Full database reset completed:", path)
	return nil
}

// TestDB recreates the test database (DB_PATH or test_words.db), runs schema migrations,
// and loads db/test_data.sql (leaving study_activities empty).
func TestDB() error {
	path := os.Getenv("DB_PATH")
	if path == "" {
		path = "test_words.db"
	}
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("remove existing test db %s: %w", path, err)
	}
	if err := db.InitDB(path); err != nil {
		return err
	}

	sqlBytes, err := os.ReadFile("db/test_data.sql")
	if err != nil {
		return fmt.Errorf("read db/test_data.sql: %w", err)
	}

	database, err := db.Open(path)
	if err != nil {
		return err
	}
	defer database.Close()

	if _, err := database.Exec(string(sqlBytes)); err != nil {
		return fmt.Errorf("exec db/test_data.sql: %w", err)
	}

	var words, groups, activities int
	_ = database.QueryRow(`SELECT COUNT(*) FROM words`).Scan(&words)
	_ = database.QueryRow(`SELECT COUNT(*) FROM groups`).Scan(&groups)
	_ = database.QueryRow(`SELECT COUNT(*) FROM study_activities`).Scan(&activities)
	fmt.Printf("Initialized test database %s: %d words, %d groups, %d study_activities\n", path, words, groups, activities)
	return nil
}
