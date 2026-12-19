package service

import (
	"errors"
	"path/filepath"
	"testing"

	"lang-portal/internal/db"
)

func newTestService(t *testing.T) (*Service, func()) {
	t.Helper()

	migrationsDir := filepath.Join("..", "..", "db", "migrations")
	seedsDir := filepath.Join("..", "..", "db", "seeds")
	tempDB := filepath.Join(t.TempDir(), "service_test.db")

	database, err := db.Open(tempDB)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := db.Migrate(database, migrationsDir); err != nil {
		_ = database.Close()
		t.Fatalf("migrate: %v", err)
	}
	if err := db.Seed(database, seedsDir); err != nil {
		_ = database.Close()
		t.Fatalf("seed: %v", err)
	}

	return New(database, migrationsDir, seedsDir), func() { _ = database.Close() }
}

func TestServiceWorkflowAndErrors(t *testing.T) {
	svc, cleanup := newTestService(t)
	defer cleanup()

	// Empty history: last study session returns ErrNotFound.
	if _, err := svc.GetLastStudySession(); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound for empty history, got %v", err)
	}

	// Non-positive page values normalize to 1.
	words, err := svc.GetWords(0)
	if err != nil {
		t.Fatalf("GetWords(0): %v", err)
	}
	if words.Pagination.CurrentPage != 1 || words.Pagination.TotalItems != 62 {
		t.Fatalf("unexpected words pagination: %+v", words.Pagination)
	}

	groups, err := svc.GetGroups(-2)
	if err != nil {
		t.Fatalf("GetGroups(-2): %v", err)
	}
	if groups.Pagination.CurrentPage != 1 || groups.Pagination.TotalItems != 5 {
		t.Fatalf("unexpected groups pagination: %+v", groups.Pagination)
	}

	activities, err := svc.GetStudyActivities()
	if err != nil {
		t.Fatalf("GetStudyActivities: %v", err)
	}
	if len(activities) != 4 {
		t.Fatalf("expected 4 study activities, got %d", len(activities))
	}

	// Launch activity -> creates study session.
	session, err := svc.LaunchStudyActivity(1, 1)
	if err != nil {
		t.Fatalf("LaunchStudyActivity: %v", err)
	}

	// Missing activity fails with ErrNotFound.
	if _, err := svc.CreateSessionActivity(session.ID, 1, 9999); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound for nonexistent activity, got %v", err)
	}

	sa, err := svc.CreateSessionActivity(session.ID, 1, 1)
	if err != nil {
		t.Fatalf("CreateSessionActivity: %v", err)
	}

	// Record reviews via both methods.
	if _, err := svc.CreateWordReview(session.ID, 1, true); err != nil {
		t.Fatalf("CreateWordReview: %v", err)
	}
	if _, err := svc.CreateActivityWordReview(session.ID, 9999, 2, false); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound for nonexistent activity review, got %v", err)
	}
	if _, err := svc.CreateActivityWordReview(session.ID, sa.ID, 2, false); err != nil {
		t.Fatalf("CreateActivityWordReview: %v", err)
	}

	// Dashboard reflects recorded study data.
	last, err := svc.GetLastStudySession()
	if err != nil {
		t.Fatalf("GetLastStudySession: %v", err)
	}
	if last.CorrectCount != 1 || last.WrongCount != 1 {
		t.Fatalf("unexpected last session counts: %+v", last)
	}

	progress, err := svc.GetStudyProgress()
	if err != nil {
		t.Fatalf("GetStudyProgress: %v", err)
	}
	if progress.TotalWordsStudied != 2 || progress.TotalAvailableWords != 62 {
		t.Fatalf("unexpected progress: %+v", progress)
	}

	stats, err := svc.GetQuickStats()
	if err != nil {
		t.Fatalf("GetQuickStats: %v", err)
	}
	if stats.SuccessRate != 50.0 || stats.TotalStudySessions != 1 || stats.TotalActiveGroups != 1 {
		t.Fatalf("unexpected quick stats: %+v", stats)
	}

	// ResetHistory clears sessions/reviews while keeping words.
	if err := svc.ResetHistory(); err != nil {
		t.Fatalf("ResetHistory: %v", err)
	}
	if _, err := svc.GetLastStudySession(); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound after ResetHistory, got %v", err)
	}
	words, err = svc.GetWords(1)
	if err != nil || words.Pagination.TotalItems != 62 {
		t.Fatalf("expected 62 words preserved after ResetHistory, err=%v total=%d", err, words.Pagination.TotalItems)
	}

	// FullReset drops, re-migrates, and re-seeds cleanly.
	if err := svc.FullReset(); err != nil {
		t.Fatalf("FullReset: %v", err)
	}
	words, err = svc.GetWords(1)
	if err != nil || words.Pagination.TotalItems != 62 {
		t.Fatalf("expected 62 words after FullReset, err=%v total=%d", err, words.Pagination.TotalItems)
	}
}
