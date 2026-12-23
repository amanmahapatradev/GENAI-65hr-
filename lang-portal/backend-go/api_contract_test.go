package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func assertJSONKeys(t *testing.T, body []byte, wantKeys ...string) map[string]any {
	t.Helper()
	var obj map[string]any
	if err := json.Unmarshal(body, &obj); err != nil {
		t.Fatalf("invalid JSON: %v; body=%s", err, body)
	}
	for _, k := range wantKeys {
		if _, ok := obj[k]; !ok {
			t.Fatalf("missing key %q in %s", k, body)
		}
	}
	return obj
}

func TestAPIStatusAndJSONContracts(t *testing.T) {
	r, cleanup := setupTestServer(t)
	defer cleanup()

	cases := []struct {
		name       string
		method     string
		path       string
		body       any
		wantStatus int
		wantKeys   []string
	}{
		{"study progress ok", http.MethodGet, "/api/dashboard/study_progress", nil, http.StatusOK, []string{"total_words_studied", "total_available_words"}},
		{"invalid word id 400", http.MethodGet, "/api/words/abc", nil, http.StatusBadRequest, []string{"error"}},
		{"missing word 404", http.MethodGet, "/api/words/9999", nil, http.StatusNotFound, []string{"error"}},
		{"duplicate group 409", http.MethodPost, "/api/groups", map[string]string{"name": "Core Verbs"}, http.StatusConflict, []string{"error"}},
		{"unknown route 404", http.MethodGet, "/api/nope", nil, http.StatusNotFound, []string{"error"}},
		{"wrong method 405", http.MethodDelete, "/api/words", nil, http.StatusMethodNotAllowed, []string{"error"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := doReq(t, r, tc.method, tc.path, tc.body)
			if w.Code != tc.wantStatus {
				t.Fatalf("got %d, want %d; body=%s", w.Code, tc.wantStatus, w.Body.String())
			}
			if ct := w.Header().Get("Content-Type"); !strings.Contains(ct, "application/json") {
				t.Fatalf("expected JSON content-type, got %q", ct)
			}
			assertJSONKeys(t, w.Body.Bytes(), tc.wantKeys...)
		})
	}
}
