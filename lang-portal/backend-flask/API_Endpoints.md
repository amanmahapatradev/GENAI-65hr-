# API Endpoints

Notes on the REST API endpoints for the `backend-flask` service (documented alongside `TechnicalSepcs.md`).

## Overview

The Flask application in `app.py` (running on port `5000` by default) connects to the SQLite database `words.db`, configures CORS, and registers route handlers from five modules under `routes/`:

- `routes/words.py`
- `routes/groups.py`
- `routes/dashboard.py`
- `routes/study_activities.py`
- `routes/study_sessions.py`

> **Note on route prefixes & specs:** `TechnicalSepcs.md` sketches `GET /api/words` with `100` words per page and fields like `kanjji` / `hiragana`. In the current Flask implementation, `words`, `groups`, and `dashboard` routes do **not** use an `/api` prefix, whereas `study-activities` and `study-sessions` routes **do** use `/api/...`.

---

## Words (`routes/words.py`)

### `GET /words`

Returns a paginated, sortable list of vocabulary words (`50` words per page).

- **Query parameters:**
  - `page` (int, default `1`, minimum `1`)
  - `sort_by` (string, default `kanji`; allowed: `kanji`, `romaji`, `english`, `correct_count`, `wrong_count`)
  - `order` (string, default `asc`; allowed: `asc`, `desc`)
- **Response (`200`):**

```json
{
  "words": [
    {
      "id": 1,
      "kanji": "犬",
      "romaji": "inu",
      "english": "dog",
      "correct_count": 0,
      "wrong_count": 0
    }
  ],
  "total_pages": 1,
  "current_page": 1,
  "total_words": 1
}
```

### `GET /words/<int:word_id>`

Returns details for a single word, including review counts and associated groups.

- **Response (`200`):**

```json
{
  "word": {
    "id": 1,
    "kanji": "犬",
    "romaji": "inu",
    "english": "dog",
    "correct_count": 0,
    "wrong_count": 0,
    "groups": [
      {
        "id": 1,
        "name": "Animals"
      }
    ]
  }
}
```

- **Errors:** `404` (`{"error": "Word not found"}`), `500`

---

## Groups (`routes/groups.py`)

### `GET /groups`

Returns a paginated, sortable list of thematic word groups (`10` groups per page).

- **Query parameters:**
  - `page` (int, default `1`)
  - `sort_by` (string, default `name`; allowed: `name`, `words_count`)
  - `order` (string, default `asc`; allowed: `asc`, `desc`)
- **Response (`200`):** `{ "groups": [{ "id", "group_name", "word_count" }], "total_pages", "current_page" }`

### `GET /groups/<int:id>`

Returns metadata for a single group.

- **Response (`200`):** `{ "id", "group_name", "word_count" }`
- **Errors:** `404` (`{"error": "Group not found"}`), `500`

### `GET /groups/<int:id>/words`

Returns a paginated, sortable list of words belonging to the specified group (`10` words per page).

- **Query parameters:**
  - `page` (int, default `1`)
  - `sort_by` (string, default `kanji`; allowed: `kanji`, `romaji`, `english`, `correct_count`, `wrong_count`)
  - `order` (string, default `asc`; allowed: `asc`, `desc`)
- **Response (`200`):** `{ "words": [...], "total_pages", "current_page" }`
- **Errors:** `404` (`{"error": "Group not found"}`), `500`

### `GET /groups/<int:id>/study_sessions`

Returns a paginated list of study sessions for the specified group (`10` sessions per page).

- **Query parameters:**
  - `page` (int, default `1`)
  - `sort_by` (string, default `created_at`; mapped keys: `startTime`, `endTime`, `activityName`, `groupName`, `reviewItemsCount`)
  - `order` (string, default `desc`)
- **Response (`200`):** `{ "study_sessions": [{ "id", "group_id", "group_name", "study_activity_id", "activity_name", "start_time", "end_time", "review_items_count" }], "total_pages", "current_page" }`

---

## Dashboard (`routes/dashboard.py`)

### `GET /dashboard/recent-session`

Returns the most recent study session along with correct/wrong counts, or `null` if no sessions exist.

- **Response (`200`):** `{ "id", "group_id", "activity_name", "created_at", "correct_count", "wrong_count" }` (or `null`)

### `GET /dashboard/stats`

Returns aggregate study statistics across the vocabulary library and review history.

- **Response (`200`):**

```json
{
  "total_vocabulary": 0,
  "total_words_studied": 0,
  "mastered_words": 0,
  "success_rate": 0,
  "total_sessions": 0,
  "active_groups": 0,
  "current_streak": 0
}
```

---

## Study Activities (`routes/study_activities.py`)

### `GET /api/study-activities`

Returns all available study activities (`id`, `title`, `launch_url`, `preview_url`).

### `GET /api/study-activities/<int:id>`

Returns a single study activity by ID, or `404` (`{"error": "Activity not found"}`).

### `GET /api/study-activities/<int:id>/sessions`

Returns paginated study sessions for a given activity.

- **Query parameters:** `page` (default `1`), `per_page` (default `10`)
- **Response (`200`):** `{ "items": [...], "total", "page", "per_page", "total_pages" }`
- **Errors:** `404` (`{"error": "Activity not found"}`)

### `GET /api/study-activities/<int:id>/launch`

Returns the activity details along with all available groups (`id`, `name`) so the frontend can launch a study session.

- **Response (`200`):** `{ "activity": { ... }, "groups": [{ "id", "name" }] }`
- **Errors:** `404` (`{"error": "Activity not found"}`)

---

## Study Sessions (`routes/study_sessions.py`)

### `GET /api/study-sessions`

Returns a paginated list of all study sessions ordered by most recent first.

- **Query parameters:** `page` (default `1`), `per_page` (default `10`)
- **Response (`200`):** `{ "items": [...], "total", "page", "per_page", "total_pages" }`

### `GET /api/study-sessions/<id>`

Returns details for a specific study session and a paginated list of words reviewed in that session.

- **Query parameters:** `page` (default `1`), `per_page` (default `10`)
- **Response (`200`):** `{ "session": { ... }, "words": [...], "total", "page", "per_page", "total_pages" }`
- **Errors:** `404` (`{"error": "Study session not found"}`), `500`

### `POST /api/study-sessions/reset`

Deletes all rows from `word_review_items` and `study_sessions`.

- **Response (`200`):** `{"message": "Study history cleared successfully"}`

---

## Planned / TODO Endpoints Noted in Code

The route files also contain TODO comments for unimplemented endpoints:

- `GET /groups/:id/words/raw` (in `routes/groups.py`)
- `POST /study_sessions` (in `routes/study_sessions.py`)
- `POST /study_sessions/:id/review` (in `routes/study_sessions.py`)
