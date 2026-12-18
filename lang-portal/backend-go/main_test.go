package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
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
	if int(pag["total_items"].(float64)) != 35 {
		t.Fatalf("expected 35 seeded words after full_reset, got %v", pag["total_items"])
	}
}
