package db

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// DefaultSeedConfigFile is the manifest mapping every seed JSON file to its group or type.
const DefaultSeedConfigFile = "seed_config.json"

// WordSeedGroup maps a seed JSON file to its target vocabulary group name.
type WordSeedGroup struct {
	FileName  string `json:"file"`
	GroupName string `json:"group"`
}

// SeedConfig defines the JSON DSL manifest for seed files inside db/seeds.
type SeedConfig struct {
	ActivitiesFile string          `json:"activities_file"`
	WordGroups     []WordSeedGroup `json:"word_groups"`
}

// SeedSummary reports what was processed during a Seed run.
type SeedSummary struct {
	ActivitiesLoaded int
	GroupsLoaded     int
	WordsLoaded      int
	FilesLoaded      []string
}

type seedWord struct {
	Kanji    string `json:"kanji"`
	Japanese string `json:"japanese"`
	Romaji   string `json:"romaji"`
	English  string `json:"english"`
}

type seedActivity struct {
	Name         string `json:"name"`
	ThumbnailURL string `json:"thumbnail_url"`
	Description  string `json:"description"`
	URL          string `json:"url"`
}

// DefaultWordSeeds defines the fallback mapping if no seed_config.json manifest is present.
var DefaultWordSeeds = []WordSeedGroup{
	{FileName: "data_verbs.json", GroupName: "Core Verbs"},
	{FileName: "data_adjectives.json", GroupName: "Core Adjectives"},
	{FileName: "data_greetings.json", GroupName: "Basic Greetings"},
	{FileName: "data_nouns.json", GroupName: "Everyday Nouns"},
	{FileName: "data_numbers.json", GroupName: "Numbers & Counting"},
}

// Seeder manages validated, idempotent JSON seed loading using a manifest DSL.
type Seeder struct {
	db         *sql.DB
	dir        string
	configFile string
}

// NewSeeder creates a Seeder operating on database using JSON files from seedsDir.
func NewSeeder(database *sql.DB, seedsDir string) *Seeder {
	return &Seeder{
		db:         database,
		dir:        seedsDir,
		configFile: DefaultSeedConfigFile,
	}
}

// LoadConfig reads seed_config.json from s.dir, falling back to DefaultWordSeeds when absent.
func (s *Seeder) LoadConfig() (SeedConfig, error) {
	cfgPath := filepath.Join(s.dir, s.configFile)
	raw, err := os.ReadFile(cfgPath)
	if err != nil {
		if os.IsNotExist(err) {
			return SeedConfig{
				ActivitiesFile: "study_activities.json",
				WordGroups:     append([]WordSeedGroup(nil), DefaultWordSeeds...),
			}, nil
		}
		return SeedConfig{}, fmt.Errorf("read seed config %s: %w", cfgPath, err)
	}

	var cfg SeedConfig
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return SeedConfig{}, fmt.Errorf("parse seed config %s: %w", cfgPath, err)
	}
	return cfg, nil
}

// ValidateFiles verifies every .json file in s.dir (except the manifest) is declared
// in cfg and that every file declared in cfg exists on disk.
func (s *Seeder) ValidateFiles(cfg SeedConfig) error {
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return fmt.Errorf("read seeds dir %s: %w", s.dir, err)
	}

	declared := make(map[string]bool)
	if cfg.ActivitiesFile != "" {
		declared[cfg.ActivitiesFile] = true
	}
	for _, spec := range cfg.WordGroups {
		if spec.FileName == "" || spec.GroupName == "" {
			return fmt.Errorf("invalid word_groups entry in %s: file and group are required", s.configFile)
		}
		declared[spec.FileName] = true
	}

	var unmapped []string
	present := make(map[string]bool)
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".json") || name == s.configFile {
			continue
		}
		present[name] = true
		if !declared[name] {
			unmapped = append(unmapped, name)
		}
	}
	sort.Strings(unmapped)
	if len(unmapped) > 0 {
		return fmt.Errorf("unmapped seed files in %s: %s (add them to %s)", s.dir, strings.Join(unmapped, ", "), s.configFile)
	}

	var missing []string
	for name := range declared {
		if !present[name] {
			missing = append(missing, name)
		}
	}
	sort.Strings(missing)
	if len(missing) > 0 {
		return fmt.Errorf("missing seed files declared in %s: %s", s.configFile, strings.Join(missing, ", "))
	}
	return nil
}

// Seed validates the manifest against s.dir and idempotently imports all activities and word groups.
func (s *Seeder) Seed() (SeedSummary, error) {
	var summary SeedSummary
	cfg, err := s.LoadConfig()
	if err != nil {
		return summary, err
	}
	if err := s.ValidateFiles(cfg); err != nil {
		return summary, err
	}

	if cfg.ActivitiesFile != "" {
		count, err := seedActivities(s.db, filepath.Join(s.dir, cfg.ActivitiesFile))
		if err != nil {
			return summary, err
		}
		summary.ActivitiesLoaded = count
		summary.FilesLoaded = append(summary.FilesLoaded, cfg.ActivitiesFile)
	}

	for _, spec := range cfg.WordGroups {
		count, err := seedWordGroup(s.db, filepath.Join(s.dir, spec.FileName), spec.GroupName)
		if err != nil {
			return summary, err
		}
		summary.GroupsLoaded++
		summary.WordsLoaded += count
		summary.FilesLoaded = append(summary.FilesLoaded, spec.FileName)
	}
	return summary, nil
}

func seedActivities(database *sql.DB, filePath string) (int, error) {
	raw, err := os.ReadFile(filePath)
	if err != nil {
		return 0, fmt.Errorf("read activities seed %s: %w", filePath, err)
	}
	var items []seedActivity
	if err := json.Unmarshal(raw, &items); err != nil {
		return 0, fmt.Errorf("parse activities seed %s: %w", filePath, err)
	}

	tx, err := database.Begin()
	if err != nil {
		return 0, err
	}
	for _, a := range items {
		if _, err := tx.Exec(
			`INSERT OR IGNORE INTO study_activities (name, thumbnail_url, description, url) VALUES (?, ?, ?, ?)`,
			a.Name, a.ThumbnailURL, a.Description, a.URL,
		); err != nil {
			_ = tx.Rollback()
			return 0, fmt.Errorf("insert activity %s: %w", a.Name, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return len(items), nil
}

func seedWordGroup(database *sql.DB, filePath, groupName string) (int, error) {
	raw, err := os.ReadFile(filePath)
	if err != nil {
		return 0, fmt.Errorf("read seed %s: %w", filePath, err)
	}
	var words []seedWord
	if err := json.Unmarshal(raw, &words); err != nil {
		return 0, fmt.Errorf("parse seed %s: %w", filePath, err)
	}

	tx, err := database.Begin()
	if err != nil {
		return 0, err
	}

	if _, err := tx.Exec(`INSERT OR IGNORE INTO groups (name) VALUES (?)`, groupName); err != nil {
		_ = tx.Rollback()
		return 0, fmt.Errorf("insert group %s: %w", groupName, err)
	}
	var groupID int
	if err := tx.QueryRow(`SELECT id FROM groups WHERE name = ?`, groupName).Scan(&groupID); err != nil {
		_ = tx.Rollback()
		return 0, fmt.Errorf("select group %s: %w", groupName, err)
	}

	for _, w := range words {
		jp := w.Japanese
		if jp == "" {
			jp = w.Kanji
		}

		var wordID int
		err := tx.QueryRow(
			`SELECT id FROM words WHERE japanese = ? AND romaji = ? AND english = ?`,
			jp, w.Romaji, w.English,
		).Scan(&wordID)
		if err == sql.ErrNoRows {
			res, err := tx.Exec(
				`INSERT INTO words (japanese, romaji, english) VALUES (?, ?, ?)`,
				jp, w.Romaji, w.English,
			)
			if err != nil {
				_ = tx.Rollback()
				return 0, fmt.Errorf("insert word %s: %w", jp, err)
			}
			id64, _ := res.LastInsertId()
			wordID = int(id64)
		} else if err != nil {
			_ = tx.Rollback()
			return 0, fmt.Errorf("query word %s: %w", jp, err)
		}

		if _, err := tx.Exec(
			`INSERT OR IGNORE INTO words_groups (word_id, group_id) VALUES (?, ?)`,
			wordID, groupID,
		); err != nil {
			_ = tx.Rollback()
			return 0, fmt.Errorf("link word %d to group %d: %w", wordID, groupID, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return len(words), nil
}
