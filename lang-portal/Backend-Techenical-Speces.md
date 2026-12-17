# Backend Server Technical Sepcs

## Business Goal

A language learning school wants to build a prototype of learning portal which will act as three things:

- Inventory of possible vocabularty that can be learned
- Act as a earning record store (LRS), providing correct and wrong score on practice vocabulary
- A unified launchpad to launch different learning apps

## Techenical Requirements

- The backend will be build using Go
- The database will be MySQL or SQLtie3
- The API will be built using Gin
-Mage is a task runner for Go.
- The API will always return JSON
- There will no authenticastion or otherization
- Everything be treted as a single user

## Directory Structure

```text
backend-go/
├── go.mod
├── main.go                     # Gin server entrypoint (:8080) & route wiring
├── magefile.go                 # InitDB, Migrate, Seed, FullReset tasks
├── words.db                    # Generated SQLite database
├── migrations/                 # Numbered SQL migration files (run in filename order)
│   ├── 0001_init.sql           # schema_migrations tracking table
│   └── 0002_create_tables.sql  # words, groups, words_groups, study_activities, study_sessions, word_review_items
├── seeds/                      # JSON vocabulary seed files + group mapping config
│   ├── data_verbs.json
│   ├── data_adjectives.json
│   └── study_activities.json
└── internal/
    ├── db/                     # DB connection, migration runner, seed loader, reset helpers
    ├── models/                 # Go structs for DB rows & JSON request/response payloads
    └── handlers/               # Gin handlers grouped by domain (dashboard, words, groups, study_activities, study_sessions, settings)
```
```text
backend-go/
├── go.mod
├── main.go
├── magefile.go
├── words.db
├── db/
│   ├── migrations/
│   │   ├── 0001_init.sql
│   │   └── 0002_create_tables.sql
│   └── seeds/
│       ├── data_verbs.json
│       ├── data_adjectives.json
│       └── study_activities.json
└── internal/
    ├── db/
    ├── models/
    └── handlers/
```

## Database Schema

Our data will be a single sqlite database called `words.db` that will be in the root of the project folder of `backend-go` folder.

We have the folowing tables:
- words - stored vocabulary words

  - id (int)
  - japanese (string)
  - romaji (string)
  - english (string)
  - parts (json)

- words_groups - join table for words and groups many-to-many

  - id (int)
  - word_id (int)
  - group_id (int)

- groups - thematic groups of words
  - id (int)
  - name (string)

- study_sessions - records of study sessions groping words_receiving items
  - id (int)
  - group_id (int)
  - created_at (datetime)
  - study_activity_id (int)

- study_activities - a specific study activity, linking a study session to group
  - id (int)
  - study_session_id (int)
  - group_id (int)
  - created_at (datetime)

- word_review_items - a record of word practice, determining if the word was correct or not
  - word_id (int)
  - study_session_id (int)
  - correct (bool)
  - created_at (datetime)

## API Endpoints

### Dashboard

#### `GET /api/dashboard/last_study_session`

Returns the most recent study session along with its activity, group, and review summary.

```json
{
  "id": 1,
  "group_id": 1,
  "created_at": "2025-02-08T17:20:23-05:00",
  "study_activity_id": 1,
  "group_name": "Basic Greetings",
  "activity_name": "Typing Tutor",
  "correct_count": 12,
  "wrong_count": 3
}
```

#### `GET /api/dashboard/study_progress`

Returns total unique words studied across all sessions compared to total words in the database.

```json
{
  "total_words_studied": 3,
  "total_available_words": 124
}
```

#### `GET /api/dashboard/quick_stats`

Returns overall learning summary metrics for the dashboard quick-stats widget.

```json
{
  "success_rate": 80.0,
  "total_study_sessions": 4,
  "total_active_groups": 3,
  "study_streak_days": 4
}
```

---

### Study Activities

#### `GET /api/study_activities`

Returns all available study activities for the Study Activities index page.

```json
[
  {
    "id": 1,
    "name": "Typing Tutor",
    "thumbnail_url": "https://example.com/thumbnail.png",
    "description": "Practice typing Japanese words in romaji and kana.",
    "url": "https://example.com/typing-tutor"
  }
]
```

#### `GET /api/study_activities/:id`

Returns details for a single study activity.

```json
{
  "id": 1,
  "name": "Typing Tutor",
  "thumbnail_url": "https://example.com/thumbnail.png",
  "description": "Practice typing Japanese words in romaji and kana.",
  "url": "https://example.com/typing-tutor"
}
```

#### `GET /api/study_activities/:id/study_sessions`

Returns a paginated list of study sessions for a specific study activity (100 items per page via `?page=1`).

```json
{
  "items": [
    {
      "id": 1,
      "activity_name": "Typing Tutor",
      "group_name": "Basic Greetings",
      "start_time": "2025-02-08T17:20:23-05:00",
      "end_time": "2025-02-08T17:30:23-05:00",
      "review_items_count": 20
    }
  ],
  "pagination": {
    "current_page": 1,
    "total_pages": 1,
    "total_items": 1,
    "items_per_page": 100
  }
}
```

#### `POST /api/study_activities`

Launches a study activity and creates a new study session.

- **Required Request Body:**

```json
{
  "group_id": 1,
  "study_activity_id": 1
}
```

- **JSON Response (`201 Created`):**

```json
{
  "id": 1,
  "group_id": 1,
  "study_activity_id": 1,
  "created_at": "2025-02-08T17:20:23-05:00"
}
```

---

### Words

#### `GET /api/words`

Returns a paginated list of all vocabulary words (100 items per page via `?page=1`).

```json
{
  "items": [
    {
      "id": 1,
      "japanese": "こんにちは",
      "romaji": "konnichiwa",
      "english": "hello",
      "correct_count": 5,
      "wrong_count": 2
    }
  ],
  "pagination": {
    "current_page": 1,
    "total_pages": 2,
    "total_items": 124,
    "items_per_page": 100
  }
}
```

#### `GET /api/words/:id`

Returns a single vocabulary word with its breakdown parts, study statistics, and associated groups.

```json
{
  "id": 1,
  "japanese": "こんにちは",
  "romaji": "konnichiwa",
  "english": "hello",
  "parts": {},
  "stats": {
    "correct_count": 5,
    "wrong_count": 2
  },
  "groups": [
    {
      "id": 1,
      "name": "Basic Greetings"
    }
  ]
}
```

---

### Groups

#### `GET /api/groups`

Returns a paginated list of all word groups (100 items per page via `?page=1`).

```json
{
  "items": [
    {
      "id": 1,
      "name": "Basic Greetings",
      "word_count": 20
    }
  ],
  "pagination": {
    "current_page": 1,
    "total_pages": 1,
    "total_items": 1,
    "items_per_page": 100
  }
}
```

#### `GET /api/groups/:id`

Returns a single group with its name and statistics.

```json
{
  "id": 1,
  "name": "Basic Greetings",
  "stats": {
    "total_word_count": 20
  }
}
```

#### `GET /api/groups/:id/words`

Returns a paginated list of words belonging to a specific group (100 items per page via `?page=1`).

```json
{
  "items": [
    {
      "id": 1,
      "japanese": "こんにちは",
      "romaji": "konnichiwa",
      "english": "hello",
      "correct_count": 5,
      "wrong_count": 2
    }
  ],
  "pagination": {
    "current_page": 1,
    "total_pages": 1,
    "total_items": 20,
    "items_per_page": 100
  }
}
```

#### `GET /api/groups/:id/study_sessions`

Returns a paginated list of study sessions associated with a specific group (100 items per page via `?page=1`).

```json
{
  "items": [
    {
      "id": 1,
      "activity_name": "Typing Tutor",
      "group_name": "Basic Greetings",
      "start_time": "2025-02-08T17:20:23-05:00",
      "end_time": "2025-02-08T17:30:23-05:00",
      "review_items_count": 20
    }
  ],
  "pagination": {
    "current_page": 1,
    "total_pages": 1,
    "total_items": 1,
    "items_per_page": 100
  }
}
```

---

### Study Sessions & Word Reviews

#### `GET /api/study_sessions`

Returns a paginated list of all study sessions (100 items per page via `?page=1`).

```json
{
  "items": [
    {
      "id": 1,
      "activity_name": "Typing Tutor",
      "group_name": "Basic Greetings",
      "start_time": "2025-02-08T17:20:23-05:00",
      "end_time": "2025-02-08T17:30:23-05:00",
      "review_items_count": 20
    }
  ],
  "pagination": {
    "current_page": 1,
    "total_pages": 1,
    "total_items": 1,
    "items_per_page": 100
  }
}
```

#### `GET /api/study_sessions/:id`

Returns details for a single study session.

```json
{
  "id": 1,
  "activity_name": "Typing Tutor",
  "group_name": "Basic Greetings",
  "start_time": "2025-02-08T17:20:23-05:00",
  "end_time": "2025-02-08T17:30:23-05:00",
  "review_items_count": 20
}
```

#### `GET /api/study_sessions/:id/words`

Returns a paginated list of all words reviewed in a study session (100 items per page via `?page=1`).

```json
{
  "items": [
    {
      "id": 1,
      "japanese": "こんにちは",
      "romaji": "konnichiwa",
      "english": "hello",
      "correct_count": 1,
      "wrong_count": 0
    }
  ],
  "pagination": {
    "current_page": 1,
    "total_pages": 1,
    "total_items": 20,
    "items_per_page": 100
  }
}
```

#### `POST /api/study_sessions`

Creates a new study session.

- **Required Request Body:**

```json
{
  "group_id": 1,
  "study_activity_id": 1
}
```

- **JSON Response (`201 Created`):**

```json
{
  "id": 1,
  "group_id": 1,
  "study_activity_id": 1,
  "created_at": "2025-02-08T17:20:23-05:00"
}
```

#### `POST /api/study_sessions/:id/activities`

Creates a study activity record linked to an existing study session.

- **Required Request Body:**

```json
{
  "group_id": 1,
  "study_activity_id": 1
}
```

- **JSON Response (`201 Created`):**

```json
{
  "id": 1,
  "study_session_id": 1,
  "group_id": 1,
  "created_at": "2025-02-08T17:20:23-05:00"
}
```

#### `POST /api/study_sessions/:id/words/:word_id/review`

Records a word practice attempt (correct or incorrect) for a study session.

- **Required Request Body:**

```json
{
  "correct": true
}
```

- **JSON Response (`201 Created`):**

```json
{
  "success": true,
  "word_id": 1,
  "study_session_id": 1,
  "correct": true,
  "created_at": "2025-02-08T17:20:23-05:00"
}
```

#### `POST /api/study_sessions/:id/activities/:activity_id/reviews`

Alternative review endpoint creating a word review item within a study session activity.

- **Required Request Body:**

```json
{
  "word_id": 1,
  "correct": true
}
```

- **JSON Response (`201 Created`):**

```json
{
  "success": true,
  "word_id": 1,
  "study_session_id": 1,
  "correct": true,
  "created_at": "2025-02-08T17:20:23-05:00"
}
```

---

### Settings & Reset

#### `POST /api/reset_history`

Deletes all `study_sessions` and `word_review_items` records while preserving words and groups.

```json
{
  "success": true,
  "message": "Study history has been reset"
}
```

#### `POST /api/full_reset`

Drops all tables, recreates the schema, and re-seeds the initial database data.

```json
{
  "success": true,
  "message": "System has been fully reset"
}
```
## Task runner Tasks

Lets list out possitible taskws we need for our lang portal.

## Initialization Database
This task will initialize the sqlitee database called `words.db`

### Migrate Database
This task will run a series of migrations sql files on the database

Migrations live in the `migrations` folder.
The migration files will be run in order in there file name.\
The file name should looks like this :

```sql
0001_init.sql
0002_create_words_table.sql
```

### Seed Database
This task will import json files and transform them into target data for our database.

All seed file live in the `seeds` folder.
All seed file should be loaded.

In our task we should have the DSL to sepecific each seed file and its expected group word name.

```json
[
  {
    "kanji": "払う",
    "romaji": "harau",
    "english": "to pay",
  },

  ```
]
```