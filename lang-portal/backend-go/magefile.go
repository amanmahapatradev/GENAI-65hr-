//go:build mage

package main

import (
	"fmt"

	"github.com/magefile/mage/mg"
	"lang-portal/internal/db"
)

// InitDB initializes the SQLite database file words.db and creates all schema tables.
func InitDB() error {
	if err := db.InitDB(db.DefaultDBPath); err != nil {
		return err
	}
	fmt.Println("Initialized database and created tables:", db.DefaultDBPath)
	return nil
}

// Migrate runs pending SQL migration files from db/migrations in filename order.
func Migrate() error {
	database, err := db.Open(db.DefaultDBPath)
	if err != nil {
		return err
	}
	defer database.Close()

	applied, err := db.NewMigrator(database, db.DefaultMigrationsDir).Up()
	if err != nil {
		return err
	}
	if len(applied) == 0 {
		fmt.Println("No pending migrations.")
		return nil
	}
	for _, name := range applied {
		fmt.Println("Applied migration:", name)
	}
	return nil
}

// MigrateStatus prints applied and pending migrations from db/migrations.
func MigrateStatus() error {
	database, err := db.Open(db.DefaultDBPath)
	if err != nil {
		return err
	}
	defer database.Close()

	statuses, err := db.NewMigrator(database, db.DefaultMigrationsDir).Status()
	if err != nil {
		return err
	}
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
	database, err := db.Open(db.DefaultDBPath)
	if err != nil {
		return err
	}
	defer database.Close()

	summary, err := db.NewSeeder(database, db.DefaultSeedsDir).Seed()
	if err != nil {
		return err
	}
	fmt.Printf(
		"Seeded %d activities, %d groups, %d words from %d files (%v)\n",
		summary.ActivitiesLoaded, summary.GroupsLoaded, summary.WordsLoaded, len(summary.FilesLoaded), summary.FilesLoaded,
	)
	return nil
}

// FullReset drops all tables, re-runs migrations, and re-seeds the database.
func FullReset() error {
	database, err := db.Open(db.DefaultDBPath)
	if err != nil {
		return err
	}
	defer database.Close()

	if err := db.FullReset(database, db.DefaultMigrationsDir, db.DefaultSeedsDir); err != nil {
		return err
	}
	fmt.Println("Full database reset completed.")
	return nil
}
