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
- The API will always return JSON
- There will no authenticastion or otherization
- Everything be treted as a single user

## Database Schema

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

### API Endpoints

- GET /api/dashboard/last_study_sesion
- GET /api/dashboard/study_progress
- GET /api/dashboard/quick_stats
- GET /api/study_activities/:id
- GET /api/study_activities/:id/study_sessions
- POST /api/study_activities
  - requied params: group_id, study_activity_id
- GET /api/words - return list of all words
  - Propagation with 100 items per page
- GET /api/words/:id - return a single word
- GET /api/groups - return list of all groups
  - Pagination with 100 items per page
- GET /api/groups/:id - return a single group with its words
- GET /api/groups/:id/words
- GET /api/groups/:id/study_sessions
- GET /api/study_sessions
    - Pagination with 100 items perpage
- GET /api/study_session/:id
- GET /api/study_session/:id/words - return list of all words in a study session
- POST /api/reset_history - reset all history data
- POST /api/full_reset - reset all data
- POST /api/study_sessions/:id/words/:words_id/review
    - required params: correct
- POST /api/study_sessions - create a new study session
- POST /api/study_sessions/:id/activities - create a new study activity
- POST /api/study_sessions/:id/activities/:id/reviews - create a new word review
