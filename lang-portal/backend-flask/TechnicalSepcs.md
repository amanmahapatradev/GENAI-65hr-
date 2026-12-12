# Technical Specs

## Business Requirements

We are building a learning portal that acts as launchpad for study activities put also lets browse out vocabulary library.

- have an inventory of words in the target language
- have a group of words to thematic categories (e.g. animals, colors, foods, places, etc.)
- We want to store study session eg. words right and worong
  
### API Endpoints

The Flask backend (`app.py`, port `5000`) exposes JSON REST endpoints backed by SQLite (`words.db`) with CORS enabled across five route modules:

- **Words (`routes/words.py`):** `GET /words` (50 words/page, sortable by `kanji`, `romaji`, `english`, `correct_count`, `wrong_count`) and `GET /words/<id>`.
- **Groups (`routes/groups.py`):** `GET /groups` (10/page), `GET /groups/<id>`, `GET /groups/<id>/words` (10/page), and `GET /groups/<id>/study_sessions` (10/page).
- **Dashboard (`routes/dashboard.py`):** `GET /dashboard/recent-session` and `GET /dashboard/stats`.
- **Study Activities (`routes/study_activities.py`):** `GET /api/study-activities`, `GET /api/study-activities/<id>`, `GET /api/study-activities/<id>/sessions`, and `GET /api/study-activities/<id>/launch`.
- **Study Sessions (`routes/study_sessions.py`):** `GET /api/study-sessions`, `GET /api/study-sessions/<id>`, and `POST /api/study-sessions/reset`.

> **Note:** The `/api` prefix is currently used on `study-activities` and `study-sessions` routes, whereas `words`, `groups`, and `dashboard` routes omit `/api`. Also, the draft spec below (`GET /api/words`, 100/page) differs from the current implementation (`GET /words`, 50/page, returning `kanji`, `romaji`, `english`, `correct_count`, `wrong_count`). See `API_Endpoints.md` for the full endpoint reference.

### `GET/api/words`

- return a list of words 100 words at a time
- pagination

### Response Json

```json
{
    {
        "id": 1,
        "kanjji": "犬",
        "hiragana": "いぬ",
        "meaning": "dog",
        "category": "animal".
        "group_id": 1
    }
}
```
