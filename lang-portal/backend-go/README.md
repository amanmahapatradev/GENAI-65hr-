# Lang Portal Backend (Go + Gin + SQLite)

Go/Gin JSON API backend and SQLite learning record store (`words.db`) for the Language Portal prototype.

## Project Structure

```text
backend-go/
├── go.mod
├── main.go
├── main_test.go
├── magefile.go
├── words.db
├── db/
│   ├── migrations/
│   │   ├── 0001_init.sql
│   │   └── 0002_create_tables.sql
│   └── seeds/
│       ├── data_verbs.json
│       ├── data_adjectives.json
│       ├── data_greetings.json
│       └── study_activities.json
└── internal/
    ├── db/
    │   ├── db.go
    │   └── queries.go
    ├── models/
    │   └── models.go
    └── handlers/
        ├── dashboard.go
        ├── groups.go
        ├── helpers.go
        ├── settings.go
        ├── study_activities.go
        ├── study_sessions.go
        └── words.go
```

## Mage Tasks

Run Mage tasks using `mage` (if installed globally) or via `go run github.com/magefile/mage`:

```powershell
# Initialize words.db
go run github.com/magefile/mage initDB

# Run pending SQL migrations from db/migrations
go run github.com/magefile/mage migrate

# Seed vocabulary groups and study activities from db/seeds (also runs InitDB + Migrate)
go run github.com/magefile/mage seed

# Drop all tables, re-run migrations, and re-seed
go run github.com/magefile/mage fullReset
```

## Running the API Server

```powershell
go run .
```

The server listens on `:8080` by default (override with `PORT` and `DB_PATH` environment variables).

## Running Tests

```powershell
go test -v ./...
```
