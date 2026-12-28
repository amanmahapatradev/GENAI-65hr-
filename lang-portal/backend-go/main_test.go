package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"lang-portal/internal/db"
)

func setupTestServer(t *testing.T) (*gin.Engine, func()) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	tempDB := filepath.Join(t.TempDir(), "test_words.db")
	database, err := db.Open(tempDB)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := db.Migrate(database, db.DefaultMigrationsDir); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if err := db.Seed(database, db.DefaultSeedsDir); err != nil {
		t.Fatalf("seed: %v", err)
	}

	router := setupRouter(database, db.DefaultMigrationsDir, db.DefaultSeedsDir)
	return router, func() { _ = database.Close() }
}

func doReq(t *testing.T, r *gin.Engine, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatalf("encode body: %v", err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestAllEndpointsEndToEnd(t *testing.T) {
	r, cleanup := setupTestServer(t)
	defer cleanup()

	// 1. Seeded reads
	for _, tc := range []struct {
		path string
		code int
	}{
		{"/api/study_activities", http.StatusOK},
		{"/api/study_activities/1", http.StatusOK},
		{"/api/study_activities/1/study_sessions", http.StatusOK},
		{"/api/words", http.StatusOK},
		{"/api/words/1", http.StatusOK},
		{"/api/groups", http.StatusOK},
		{"/api/groups/1", http.StatusOK},
		{"/api/groups/1/words", http.StatusOK},
		{"/api/groups/1/study_sessions", http.StatusOK},
		{"/api/study_sessions", http.StatusOK},
		{"/api/dashboard/study_progress", http.StatusOK},
		{"/api/dashboard/quick_stats", http.StatusOK},
	} {
		w := doReq(t, r, http.MethodGet, tc.path, nil)
		if w.Code != tc.code {
			t.Fatalf("GET %s: got %d, want %d; body=%s", tc.path, w.Code, tc.code, w.Body.String())
		}
	}

	// 2. Launch study activity -> creates session
	w := doReq(t, r, http.MethodPost, "/api/study_activities", map[string]int{"group_id": 1, "study_activity_id": 1})
	if w.Code != http.StatusCreated {
		t.Fatalf("POST /api/study_activities: got %d, body=%s", w.Code, w.Body.String())
	}

	// 3. Create session directly + activity + reviews
	w = doReq(t, r, http.MethodPost, "/api/study_sessions", map[string]int{"group_id": 1, "study_activity_id": 1})
	if w.Code != http.StatusCreated {
		t.Fatalf("POST /api/study_sessions: got %d, body=%s", w.Code, w.Body.String())
	}
	w = doReq(t, r, http.MethodPost, "/api/study_sessions/1/activities", map[string]int{"group_id": 1, "study_activity_id": 1})
	if w.Code != http.StatusCreated {
		t.Fatalf("POST /api/study_sessions/1/activities: got %d, body=%s", w.Code, w.Body.String())
	}
	w = doReq(t, r, http.MethodPost, "/api/study_sessions/1/words/1/review", map[string]bool{"correct": true})
	if w.Code != http.StatusCreated {
		t.Fatalf("POST review: got %d, body=%s", w.Code, w.Body.String())
	}
	w = doReq(t, r, http.MethodPost, "/api/study_sessions/1/activities/1/reviews", map[string]any{"word_id": 2, "correct": false})
	if w.Code != http.StatusCreated {
		t.Fatalf("POST activity review: got %d, body=%s", w.Code, w.Body.String())
	}

	// 4. Session detail, words, and dashboard last_study_session
	for _, path := range []string{
		"/api/study_sessions/1",
		"/api/study_sessions/1/words",
		"/api/dashboard/last_study_session",
	} {
		w = doReq(t, r, http.MethodGet, path, nil)
		if w.Code != http.StatusOK {
			t.Fatalf("GET %s: got %d, body=%s", path, w.Code, w.Body.String())
		}
	}

	var stats map[string]any
	w = doReq(t, r, http.MethodGet, "/api/dashboard/quick_stats", nil)
	if err := json.Unmarshal(w.Body.Bytes(), &stats); err != nil {
		t.Fatalf("decode quick_stats: %v", err)
	}
	if stats["success_rate"] != 50.0 {
		t.Fatalf("expected success_rate 50.0, got %v", stats["success_rate"])
	}

	// 5. Reset history keeps words/groups, clears sessions
	w = doReq(t, r, http.MethodPost, "/api/reset_history", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("POST /api/reset_history: got %d, body=%s", w.Code, w.Body.String())
	}
	w = doReq(t, r, http.MethodGet, "/api/dashboard/last_study_session", nil)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 after reset_history, got %d", w.Code)
	}

	// 6. Full reset re-seeds cleanly
	w = doReq(t, r, http.MethodPost, "/api/full_reset", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("POST /api/full_reset: got %d, body=%s", w.Code, w.Body.String())
	}
	var wordsResp map[string]any
	w = doReq(t, r, http.MethodGet, "/api/words", nil)
	if err := json.Unmarshal(w.Body.Bytes(), &wordsResp); err != nil {
		t.Fatalf("decode words: %v", err)
	}
	pag := wordsResp["pagination"].(map[string]any)
	if int(pag["total_items"].(float64)) != 62 {
		t.Fatalf("expected 62 seeded words after full_reset, got %v", pag["total_items"])
	}
}

func TestJSONErrorsAndValidation(t *testing.T) {
	r, cleanup := setupTestServer(t)
	defer cleanup()

	// Unknown route returns JSON 404.
	w := doReq(t, r, http.MethodGet, "/api/does_not_exist", nil)
	if w.Code != http.StatusNotFound {
		t.Fatalf("unknown route: got %d, want 404", w.Code)
	}
	if ct := w.Header().Get("Content-Type"); !strings.Contains(ct, "application/json") {
		t.Fatalf("unknown route content-type: got %q, want JSON", ct)
	}

	// Disallowed method returns JSON 405.
	w = doReq(t, r, http.MethodDelete, "/api/words", nil)
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("wrong method: got %d, want 405", w.Code)
	}
	if ct := w.Header().Get("Content-Type"); !strings.Contains(ct, "application/json") {
		t.Fatalf("wrong method content-type: got %q, want JSON", ct)
	}

	// Create valid session first.
	w = doReq(t, r, http.MethodPost, "/api/study_sessions", map[string]int{"group_id": 1, "study_activity_id": 1})
	if w.Code != http.StatusCreated {
		t.Fatalf("create session: got %d, body=%s", w.Code, w.Body.String())
	}

	// Negative IDs fail validation with 400.
	w = doReq(t, r, http.MethodPost, "/api/study_sessions", map[string]int{"group_id": -1, "study_activity_id": 1})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("negative group_id: got %d, want 400", w.Code)
	}

	// Missing study_activity_id on session activity creation returns 400.
	w = doReq(t, r, http.MethodPost, "/api/study_sessions/1/activities", map[string]int{"group_id": 1})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("missing study_activity_id: got %d, want 400", w.Code)
	}

	// Nonexistent study_activity_id returns 404.
	w = doReq(t, r, http.MethodPost, "/api/study_sessions/1/activities", map[string]int{"group_id": 1, "study_activity_id": 9999})
	if w.Code != http.StatusNotFound {
		t.Fatalf("nonexistent study_activity_id: got %d, want 404", w.Code)
	}

	// Nonexistent activity_id on activity review route returns 404.
	w = doReq(t, r, http.MethodPost, "/api/study_sessions/1/activities/9999/reviews", map[string]any{"word_id": 1, "correct": true})
	if w.Code != http.StatusNotFound {
		t.Fatalf("nonexistent activity_id review: got %d, want 404", w.Code)
	}
}

func TestFrontendAliasesAndCRUD(t *testing.T) {
	r, cleanup := setupTestServer(t)
	defer cleanup()

	// Create a session and review so dashboard & session alias endpoints return 200.
	w := doReq(t, r, http.MethodPost, "/api/study_sessions", map[string]int{"group_id": 1, "study_activity_id": 1})
	if w.Code != http.StatusCreated {
		t.Fatalf("create session: got %d, body=%s", w.Code, w.Body.String())
	}
	w = doReq(t, r, http.MethodPost, "/api/study_sessions/1/words/1/review", map[string]bool{"correct": true})
	if w.Code != http.StatusCreated {
		t.Fatalf("review word: got %d, body=%s", w.Code, w.Body.String())
	}

	// Frontend compatibility aliases.
	for _, path := range []string{
		"/dashboard/last_study_session",
		"/dashboard/study-progress",
		"/dashboard/quick-stats",
		"/api/study-sessions/1",
		"/api/study-sessions/1/words",
	} {
		w = doReq(t, r, http.MethodGet, path, nil)
		if w.Code != http.StatusOK {
			t.Fatalf("GET alias %s: got %d, body=%s", path, w.Code, w.Body.String())
		}
	}

	// Groups CRUD + duplicate conflict.
	w = doReq(t, r, http.MethodPost, "/api/groups", map[string]string{"name": "Travel Phrases"})
	if w.Code != http.StatusCreated {
		t.Fatalf("POST /api/groups: got %d, body=%s", w.Code, w.Body.String())
	}
	var createdGroup map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &createdGroup); err != nil {
		t.Fatalf("decode group: %v", err)
	}
	gid := int(createdGroup["id"].(float64))

	w = doReq(t, r, http.MethodPost, "/api/groups", map[string]string{"name": "Travel Phrases"})
	if w.Code != http.StatusConflict {
		t.Fatalf("duplicate group: got %d, want 409", w.Code)
	}

	w = doReq(t, r, http.MethodPut, "/api/groups/"+jsonNumber(gid), map[string]string{"name": "Travel & Transit"})
	if w.Code != http.StatusOK {
		t.Fatalf("PUT /api/groups/:id: got %d, body=%s", w.Code, w.Body.String())
	}

	// Words CRUD (including linking to the new group).
	w = doReq(t, r, http.MethodPost, "/api/words", map[string]any{
		"japanese":  "切符",
		"romaji":    "kippu",
		"english":   "ticket",
		"group_ids": []int{gid},
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("POST /api/words: got %d, body=%s", w.Code, w.Body.String())
	}
	var createdWord map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &createdWord); err != nil {
		t.Fatalf("decode word: %v", err)
	}
	wid := int(createdWord["id"].(float64))

	w = doReq(t, r, http.MethodPut, "/api/words/"+jsonNumber(wid), map[string]any{
		"japanese": "切符",
		"romaji":   "kippu",
		"english":  "train ticket",
	})
	if w.Code != http.StatusOK {
		t.Fatalf("PUT /api/words/:id: got %d, body=%s", w.Code, w.Body.String())
	}

	w = doReq(t, r, http.MethodDelete, "/api/words/"+jsonNumber(wid), nil)
	if w.Code != http.StatusOK {
		t.Fatalf("DELETE /api/words/:id: got %d, body=%s", w.Code, w.Body.String())
	}
	w = doReq(t, r, http.MethodGet, "/api/words/"+jsonNumber(wid), nil)
	if w.Code != http.StatusNotFound {
		t.Fatalf("GET deleted word: got %d, want 404", w.Code)
	}

	w = doReq(t, r, http.MethodDelete, "/api/groups/"+jsonNumber(gid), nil)
	if w.Code != http.StatusOK {
		t.Fatalf("DELETE /api/groups/:id: got %d, body=%s", w.Code, w.Body.String())
	}

	// Study Activities PUT & DELETE (keeping POST /api/study_activities as session launcher).
	w = doReq(t, r, http.MethodPut, "/api/study_activities/4", map[string]string{
		"name":          "Kanji Writing",
		"thumbnail_url": "https://example.com/kw.png",
		"description":   "Updated description",
		"url":           "http://localhost:5173/apps/kanji-writing",
	})
	if w.Code != http.StatusOK {
		t.Fatalf("PUT /api/study_activities/4: got %d, body=%s", w.Code, w.Body.String())
	}
	w = doReq(t, r, http.MethodPut, "/api/study_activities/4", map[string]string{"name": "Typing Tutor"})
	if w.Code != http.StatusConflict {
		t.Fatalf("duplicate activity name: got %d, want 409", w.Code)
	}
	w = doReq(t, r, http.MethodDelete, "/api/study_activities/4", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("DELETE /api/study_activities/4: got %d, body=%s", w.Code, w.Body.String())
	}
	w = doReq(t, r, http.MethodGet, "/api/study_activities/4", nil)
	if w.Code != http.StatusNotFound {
		t.Fatalf("GET deleted activity: got %d, want 404", w.Code)
	}
}

func TestValidationAndStaleStreak(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tempDB := filepath.Join(t.TempDir(), "validation_test.db")
	database, err := db.Open(tempDB)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer database.Close()
	if err := db.Migrate(database, db.DefaultMigrationsDir); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if err := db.Seed(database, db.DefaultSeedsDir); err != nil {
		t.Fatalf("seed: %v", err)
	}
	r := setupRouter(database, db.DefaultMigrationsDir, db.DefaultSeedsDir)

	// Whitespace-only required fields return 400.
	w := doReq(t, r, http.MethodPost, "/api/groups", map[string]string{"name": "   "})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("whitespace group name: got %d, want 400; body=%s", w.Code, w.Body.String())
	}
	w = doReq(t, r, http.MethodPost, "/api/words", map[string]any{"japanese": "  ", "romaji": "a", "english": "b"})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("whitespace word japanese: got %d, want 400; body=%s", w.Code, w.Body.String())
	}
	w = doReq(t, r, http.MethodPut, "/api/study_activities/4", map[string]string{"name": "\t "})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("whitespace activity name: got %d, want 400; body=%s", w.Code, w.Body.String())
	}

	// Non-positive group_ids return 400; nonexistent positive IDs return 404.
	w = doReq(t, r, http.MethodPost, "/api/words", map[string]any{
		"japanese":  "空",
		"romaji":    "sora",
		"english":   "sky",
		"group_ids": []int{0},
	})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("invalid group_ids [0]: got %d, want 400; body=%s", w.Code, w.Body.String())
	}
	w = doReq(t, r, http.MethodPost, "/api/words", map[string]any{
		"japanese":  "空",
		"romaji":    "sora",
		"english":   "sky",
		"group_ids": []int{9999},
	})
	if w.Code != http.StatusNotFound {
		t.Fatalf("missing group_ids [9999]: got %d, want 404; body=%s", w.Code, w.Body.String())
	}

	// Consecutive sessions from 10 and 9 days ago must report streak 0.
	if _, err := database.Exec(`INSERT INTO study_sessions (group_id, study_activity_id, created_at) VALUES (1, 1, datetime('now', '-10 days')), (1, 1, datetime('now', '-9 days'))`); err != nil {
		t.Fatalf("insert stale sessions: %v", err)
	}
	w = doReq(t, r, http.MethodGet, "/api/dashboard/quick_stats", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("quick_stats: got %d, body=%s", w.Code, w.Body.String())
	}
	var stats map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &stats); err != nil {
		t.Fatalf("decode stats: %v", err)
	}
	if int(stats["study_streak_days"].(float64)) != 0 {
		t.Fatalf("stale streak: got %v, want 0", stats["study_streak_days"])
	}
}

func jsonNumber(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}
