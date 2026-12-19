package db

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSeederManifestAndIdempotency(t *testing.T) {
	tempDir := t.TempDir()
	seedsDir := filepath.Join(tempDir, "seeds")
	if err := os.MkdirAll(seedsDir, 0o755); err != nil {
		t.Fatalf("mkdir seeds: %v", err)
	}

	writeFile := func(name, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(seedsDir, name), []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}

	writeFile("seed_config.json", `{
		"activities_file": "activities.json",
		"word_groups": [
			{ "file": "verbs.json", "group": "Verbs" },
			{ "file": "extra.json", "group": "Extra" }
		]
	}`)
	writeFile("activities.json", `[
		{ "name": "Quiz", "thumbnail_url": "https://example.com/q.png", "description": "Quiz app", "url": "https://example.com/quiz" }
	]`)
	writeFile("verbs.json", `[
		{ "kanji": "払う", "romaji": "harau", "english": "to pay" }
	]`)
	writeFile("extra.json", `[
		{ "japanese": "テスト", "romaji": "tesuto", "english": "test" }
	]`)

	database, err := Open(filepath.Join(tempDir, "seed.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer database.Close()

	if err := Migrate(database, filepath.Join("..", "..", "db", "migrations")); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	seeder := NewSeeder(database, seedsDir)
	summary, err := seeder.Seed()
	if err != nil {
		t.Fatalf("Seed: %v", err)
	}
	if summary.ActivitiesLoaded != 1 || summary.GroupsLoaded != 2 || summary.WordsLoaded != 2 {
		t.Fatalf("unexpected summary: %+v", summary)
	}

	// Re-seeding is idempotent.
	if _, err := seeder.Seed(); err != nil {
		t.Fatalf("second Seed: %v", err)
	}
	var wordCount, groupCount, activityCount int
	if err := database.QueryRow(`SELECT COUNT(*) FROM words`).Scan(&wordCount); err != nil {
		t.Fatalf("count words: %v", err)
	}
	if err := database.QueryRow(`SELECT COUNT(*) FROM groups`).Scan(&groupCount); err != nil {
		t.Fatalf("count groups: %v", err)
	}
	if err := database.QueryRow(`SELECT COUNT(*) FROM study_activities`).Scan(&activityCount); err != nil {
		t.Fatalf("count activities: %v", err)
	}
	if wordCount != 2 || groupCount != 2 || activityCount != 1 {
		t.Fatalf("unexpected counts after re-seed: words=%d groups=%d activities=%d", wordCount, groupCount, activityCount)
	}
}

func TestSeederDetectsUnmappedAndMissingFiles(t *testing.T) {
	tempDir := t.TempDir()
	seedsDir := filepath.Join(tempDir, "seeds")
	if err := os.MkdirAll(seedsDir, 0o755); err != nil {
		t.Fatalf("mkdir seeds: %v", err)
	}

	writeFile := func(name, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(seedsDir, name), []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}

	database, err := Open(filepath.Join(tempDir, "validate.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer database.Close()

	// Unmapped JSON file must fail validation.
	writeFile("seed_config.json", `{ "activities_file": "", "word_groups": [] }`)
	writeFile("forgotten.json", `[]`)
	seeder := NewSeeder(database, seedsDir)
	if _, err := seeder.Seed(); err == nil || !strings.Contains(err.Error(), "unmapped seed files") {
		t.Fatalf("expected unmapped seed files error, got %v", err)
	}

	// Missing declared file must fail validation.
	_ = os.Remove(filepath.Join(seedsDir, "forgotten.json"))
	writeFile("seed_config.json", `{
		"activities_file": "",
		"word_groups": [ { "file": "does_not_exist.json", "group": "Missing" } ]
	}`)
	if _, err := seeder.Seed(); err == nil || !strings.Contains(err.Error(), "missing seed files") {
		t.Fatalf("expected missing seed files error, got %v", err)
	}
}
