package db

import (
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"lang-portal/internal/models"
)

const DefaultPerPage = 100

var ErrNotFound = errors.New("record not found")

func buildPagination(page, totalItems, perPage int) models.Pagination {
	if page < 1 {
		page = 1
	}
	totalPages := 0
	if totalItems > 0 {
		totalPages = (totalItems + perPage - 1) / perPage
	}
	return models.Pagination{
		CurrentPage:  page,
		TotalPages:   totalPages,
		TotalItems:   totalItems,
		ItemsPerPage: perPage,
	}
}

func formatTime(ts string) string {
	for _, layout := range []string{
		time.RFC3339,
		"2006-01-02 15:04:05",
		"2006-01-02T15:04:05Z",
		"2006-01-02 15:04:05-07:00",
	} {
		if t, err := time.Parse(layout, ts); err == nil {
			return t.UTC().Format(time.RFC3339)
		}
	}
	return ts
}

// GetLastStudySession returns the latest study session with summary counts.
func GetLastStudySession(database *sql.DB) (*models.LastStudySession, error) {
	var s models.LastStudySession
	err := database.QueryRow(`
		SELECT
			ss.id,
			ss.group_id,
			ss.created_at,
			ss.study_activity_id,
			g.name,
			sa.name,
			COALESCE(SUM(CASE WHEN wri.correct = 1 THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN wri.correct = 0 THEN 1 ELSE 0 END), 0)
		FROM study_sessions ss
		JOIN groups g ON g.id = ss.group_id
		JOIN study_activities sa ON sa.id = ss.study_activity_id
		LEFT JOIN word_review_items wri ON wri.study_session_id = ss.id
		GROUP BY ss.id
		ORDER BY ss.created_at DESC, ss.id DESC
		LIMIT 1
	`).Scan(&s.ID, &s.GroupID, &s.CreatedAt, &s.StudyActivityID, &s.GroupName, &s.ActivityName, &s.CorrectCount, &s.WrongCount)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	s.CreatedAt = formatTime(s.CreatedAt)
	return &s, nil
}

// GetStudyProgress returns unique studied words vs total available words.
func GetStudyProgress(database *sql.DB) (models.StudyProgress, error) {
	var p models.StudyProgress
	if err := database.QueryRow(`SELECT COUNT(DISTINCT word_id) FROM word_review_items`).Scan(&p.TotalWordsStudied); err != nil {
		return p, err
	}
	if err := database.QueryRow(`SELECT COUNT(*) FROM words`).Scan(&p.TotalAvailableWords); err != nil {
		return p, err
	}
	return p, nil
}

// GetQuickStats returns overall success rate, session count, active groups, and study streak.
func GetQuickStats(database *sql.DB) (models.QuickStats, error) {
	var q models.QuickStats
	var totalReviews, correctReviews int
	if err := database.QueryRow(`
		SELECT COUNT(*), COALESCE(SUM(CASE WHEN correct = 1 THEN 1 ELSE 0 END), 0)
		FROM word_review_items
	`).Scan(&totalReviews, &correctReviews); err != nil {
		return q, err
	}
	if totalReviews > 0 {
		q.SuccessRate = float64(int(float64(correctReviews)*1000.0/float64(totalReviews)+0.5)) / 10.0
	}
	if err := database.QueryRow(`SELECT COUNT(*) FROM study_sessions`).Scan(&q.TotalStudySessions); err != nil {
		return q, err
	}
	if err := database.QueryRow(`SELECT COUNT(DISTINCT group_id) FROM study_sessions`).Scan(&q.TotalActiveGroups); err != nil {
		return q, err
	}

	rows, err := database.Query(`SELECT DISTINCT DATE(created_at) AS d FROM study_sessions ORDER BY d DESC`)
	if err != nil {
		return q, err
	}
	defer rows.Close()

	var dates []time.Time
	for rows.Next() {
		var ds string
		if err := rows.Scan(&ds); err != nil {
			return q, err
		}
		if d, err := time.Parse("2006-01-02", ds); err == nil {
			dates = append(dates, d)
		}
	}
	if len(dates) > 0 {
		streak := 1
		for i := 1; i < len(dates); i++ {
			if dates[i-1].Sub(dates[i]) == 24*time.Hour {
				streak++
			} else {
				break
			}
		}
		q.StudyStreakDays = streak
	}
	return q, nil
}

// GetStudyActivities lists all configured study activities.
func GetStudyActivities(database *sql.DB) ([]models.StudyActivity, error) {
	rows, err := database.Query(`SELECT id, name, thumbnail_url, description, url FROM study_activities ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []models.StudyActivity{}
	for rows.Next() {
		var a models.StudyActivity
		if err := rows.Scan(&a.ID, &a.Name, &a.ThumbnailURL, &a.Description, &a.URL); err != nil {
			return nil, err
		}
		items = append(items, a)
	}
	return items, rows.Err()
}

// GetStudyActivityByID fetches a single study activity by ID.
func GetStudyActivityByID(database *sql.DB, id int) (*models.StudyActivity, error) {
	var a models.StudyActivity
	err := database.QueryRow(
		`SELECT id, name, thumbnail_url, description, url FROM study_activities WHERE id = ?`, id,
	).Scan(&a.ID, &a.Name, &a.ThumbnailURL, &a.Description, &a.URL)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func queryStudySessions(database *sql.DB, whereSQL string, args []any, page, perPage int) (models.PaginatedResponse[models.StudySessionListItem], error) {
	var out models.PaginatedResponse[models.StudySessionListItem]
	if page < 1 {
		page = 1
	}

	var total int
	countQuery := `SELECT COUNT(*) FROM study_sessions ss ` + whereSQL
	if err := database.QueryRow(countQuery, args...).Scan(&total); err != nil {
		return out, err
	}

	offset := (page - 1) * perPage
	query := `
		SELECT
			ss.id,
			sa.name,
			g.name,
			ss.created_at,
			COALESCE(MAX(wri.created_at), ss.created_at),
			COUNT(wri.id)
		FROM study_sessions ss
		JOIN study_activities sa ON sa.id = ss.study_activity_id
		JOIN groups g ON g.id = ss.group_id
		LEFT JOIN word_review_items wri ON wri.study_session_id = ss.id
		` + whereSQL + `
		GROUP BY ss.id
		ORDER BY ss.created_at DESC, ss.id DESC
		LIMIT ? OFFSET ?
	`
	qArgs := append(append([]any{}, args...), perPage, offset)
	rows, err := database.Query(query, qArgs...)
	if err != nil {
		return out, err
	}
	defer rows.Close()

	items := []models.StudySessionListItem{}
	for rows.Next() {
		var item models.StudySessionListItem
		if err := rows.Scan(&item.ID, &item.ActivityName, &item.GroupName, &item.StartTime, &item.EndTime, &item.ReviewItemsCount); err != nil {
			return out, err
		}
		item.StartTime = formatTime(item.StartTime)
		item.EndTime = formatTime(item.EndTime)
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return out, err
	}

	out.Items = items
	out.Pagination = buildPagination(page, total, perPage)
	return out, nil
}

// GetStudyActivitySessions returns paginated study sessions for an activity.
func GetStudyActivitySessions(database *sql.DB, activityID, page, perPage int) (models.PaginatedResponse[models.StudySessionListItem], error) {
	if _, err := GetStudyActivityByID(database, activityID); err != nil {
		return models.PaginatedResponse[models.StudySessionListItem]{}, err
	}
	return queryStudySessions(database, `WHERE ss.study_activity_id = ?`, []any{activityID}, page, perPage)
}

func queryWords(database *sql.DB, joinSQL, whereSQL string, args []any, page, perPage int) (models.PaginatedResponse[models.WordListItem], error) {
	var out models.PaginatedResponse[models.WordListItem]
	if page < 1 {
		page = 1
	}

	var total int
	countQuery := `SELECT COUNT(DISTINCT w.id) FROM words w ` + joinSQL + ` ` + whereSQL
	if err := database.QueryRow(countQuery, args...).Scan(&total); err != nil {
		return out, err
	}

	offset := (page - 1) * perPage
	query := `
		SELECT
			w.id,
			w.japanese,
			w.romaji,
			w.english,
			COALESCE(SUM(CASE WHEN wri.correct = 1 THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN wri.correct = 0 THEN 1 ELSE 0 END), 0)
		FROM words w
		` + joinSQL + `
		LEFT JOIN word_review_items wri ON wri.word_id = w.id
		` + whereSQL + `
		GROUP BY w.id
		ORDER BY w.id ASC
		LIMIT ? OFFSET ?
	`
	qArgs := append(append([]any{}, args...), perPage, offset)
	rows, err := database.Query(query, qArgs...)
	if err != nil {
		return out, err
	}
	defer rows.Close()

	items := []models.WordListItem{}
	for rows.Next() {
		var w models.WordListItem
		if err := rows.Scan(&w.ID, &w.Japanese, &w.Romaji, &w.English, &w.CorrectCount, &w.WrongCount); err != nil {
			return out, err
		}
		items = append(items, w)
	}
	if err := rows.Err(); err != nil {
		return out, err
	}

	out.Items = items
	out.Pagination = buildPagination(page, total, perPage)
	return out, nil
}

// GetWords returns paginated words across the entire inventory.
func GetWords(database *sql.DB, page, perPage int) (models.PaginatedResponse[models.WordListItem], error) {
	return queryWords(database, "", "", nil, page, perPage)
}

// GetWordByID returns full details, stats, and groups for a single word.
func GetWordByID(database *sql.DB, id int) (*models.WordDetail, error) {
	var detail models.WordDetail
	var partsRaw string
	err := database.QueryRow(`
		SELECT
			w.id,
			w.japanese,
			w.romaji,
			w.english,
			w.parts,
			COALESCE(SUM(CASE WHEN wri.correct = 1 THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN wri.correct = 0 THEN 1 ELSE 0 END), 0)
		FROM words w
		LEFT JOIN word_review_items wri ON wri.word_id = w.id
		WHERE w.id = ?
		GROUP BY w.id
	`, id).Scan(&detail.ID, &detail.Japanese, &detail.Romaji, &detail.English, &partsRaw, &detail.Stats.CorrectCount, &detail.Stats.WrongCount)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if !json.Valid([]byte(partsRaw)) || partsRaw == "" {
		partsRaw = "{}"
	}
	detail.Parts = json.RawMessage(partsRaw)

	rows, err := database.Query(`
		SELECT g.id, g.name
		FROM groups g
		JOIN words_groups wg ON wg.group_id = g.id
		WHERE wg.word_id = ?
		ORDER BY g.id ASC
	`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	detail.Groups = []models.WordGroupSummary{}
	for rows.Next() {
		var g models.WordGroupSummary
		if err := rows.Scan(&g.ID, &g.Name); err != nil {
			return nil, err
		}
		detail.Groups = append(detail.Groups, g)
	}
	return &detail, rows.Err()
}

// GetGroups returns paginated word groups with their word counts.
func GetGroups(database *sql.DB, page, perPage int) (models.PaginatedResponse[models.GroupListItem], error) {
	var out models.PaginatedResponse[models.GroupListItem]
	if page < 1 {
		page = 1
	}
	var total int
	if err := database.QueryRow(`SELECT COUNT(*) FROM groups`).Scan(&total); err != nil {
		return out, err
	}

	offset := (page - 1) * perPage
	rows, err := database.Query(`
		SELECT g.id, g.name, COUNT(wg.word_id)
		FROM groups g
		LEFT JOIN words_groups wg ON wg.group_id = g.id
		GROUP BY g.id
		ORDER BY g.id ASC
		LIMIT ? OFFSET ?
	`, perPage, offset)
	if err != nil {
		return out, err
	}
	defer rows.Close()

	items := []models.GroupListItem{}
	for rows.Next() {
		var g models.GroupListItem
		if err := rows.Scan(&g.ID, &g.Name, &g.WordCount); err != nil {
			return out, err
		}
		items = append(items, g)
	}
	if err := rows.Err(); err != nil {
		return out, err
	}
	out.Items = items
	out.Pagination = buildPagination(page, total, perPage)
	return out, nil
}

// GetGroupByID fetches a single group and its total word count.
func GetGroupByID(database *sql.DB, id int) (*models.GroupDetail, error) {
	var g models.GroupDetail
	err := database.QueryRow(`
		SELECT g.id, g.name, COUNT(wg.word_id)
		FROM groups g
		LEFT JOIN words_groups wg ON wg.group_id = g.id
		WHERE g.id = ?
		GROUP BY g.id
	`, id).Scan(&g.ID, &g.Name, &g.Stats.TotalWordCount)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &g, nil
}

// GetGroupWords returns paginated words within a group.
func GetGroupWords(database *sql.DB, groupID, page, perPage int) (models.PaginatedResponse[models.WordListItem], error) {
	if _, err := GetGroupByID(database, groupID); err != nil {
		return models.PaginatedResponse[models.WordListItem]{}, err
	}
	return queryWords(database, `JOIN words_groups wg ON wg.word_id = w.id`, `WHERE wg.group_id = ?`, []any{groupID}, page, perPage)
}

// GetGroupStudySessions returns paginated study sessions for a group.
func GetGroupStudySessions(database *sql.DB, groupID, page, perPage int) (models.PaginatedResponse[models.StudySessionListItem], error) {
	if _, err := GetGroupByID(database, groupID); err != nil {
		return models.PaginatedResponse[models.StudySessionListItem]{}, err
	}
	return queryStudySessions(database, `WHERE ss.group_id = ?`, []any{groupID}, page, perPage)
}

// GetStudySessions returns all study sessions paginated.
func GetStudySessions(database *sql.DB, page, perPage int) (models.PaginatedResponse[models.StudySessionListItem], error) {
	return queryStudySessions(database, "", nil, page, perPage)
}

// GetStudySessionByID returns a single study session summary.
func GetStudySessionByID(database *sql.DB, id int) (*models.StudySessionListItem, error) {
	var item models.StudySessionListItem
	err := database.QueryRow(`
		SELECT
			ss.id,
			sa.name,
			g.name,
			ss.created_at,
			COALESCE(MAX(wri.created_at), ss.created_at),
			COUNT(wri.id)
		FROM study_sessions ss
		JOIN study_activities sa ON sa.id = ss.study_activity_id
		JOIN groups g ON g.id = ss.group_id
		LEFT JOIN word_review_items wri ON wri.study_session_id = ss.id
		WHERE ss.id = ?
		GROUP BY ss.id
	`, id).Scan(&item.ID, &item.ActivityName, &item.GroupName, &item.StartTime, &item.EndTime, &item.ReviewItemsCount)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	item.StartTime = formatTime(item.StartTime)
	item.EndTime = formatTime(item.EndTime)
	return &item, nil
}

// GetStudySessionWords returns paginated words reviewed during a study session.
func GetStudySessionWords(database *sql.DB, sessionID, page, perPage int) (models.PaginatedResponse[models.WordListItem], error) {
	if _, err := GetStudySessionByID(database, sessionID); err != nil {
		return models.PaginatedResponse[models.WordListItem]{}, err
	}
	var out models.PaginatedResponse[models.WordListItem]
	if page < 1 {
		page = 1
	}

	var total int
	if err := database.QueryRow(
		`SELECT COUNT(DISTINCT word_id) FROM word_review_items WHERE study_session_id = ?`,
		sessionID,
	).Scan(&total); err != nil {
		return out, err
	}

	offset := (page - 1) * perPage
	rows, err := database.Query(`
		SELECT
			w.id,
			w.japanese,
			w.romaji,
			w.english,
			COALESCE(SUM(CASE WHEN wri.correct = 1 THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN wri.correct = 0 THEN 1 ELSE 0 END), 0)
		FROM word_review_items wri
		JOIN words w ON w.id = wri.word_id
		WHERE wri.study_session_id = ?
		GROUP BY w.id
		ORDER BY w.id ASC
		LIMIT ? OFFSET ?
	`, sessionID, perPage, offset)
	if err != nil {
		return out, err
	}
	defer rows.Close()

	items := []models.WordListItem{}
	for rows.Next() {
		var w models.WordListItem
		if err := rows.Scan(&w.ID, &w.Japanese, &w.Romaji, &w.English, &w.CorrectCount, &w.WrongCount); err != nil {
			return out, err
		}
		items = append(items, w)
	}
	if err := rows.Err(); err != nil {
		return out, err
	}
	out.Items = items
	out.Pagination = buildPagination(page, total, perPage)
	return out, nil
}

// CreateStudySession creates a new study session for a group and study activity.
func CreateStudySession(database *sql.DB, groupID, activityID int) (*models.StudySessionCreated, error) {
	if _, err := GetGroupByID(database, groupID); err != nil {
		return nil, err
	}
	if _, err := GetStudyActivityByID(database, activityID); err != nil {
		return nil, err
	}

	res, err := database.Exec(
		`INSERT INTO study_sessions (group_id, study_activity_id) VALUES (?, ?)`,
		groupID, activityID,
	)
	if err != nil {
		return nil, err
	}
	id64, _ := res.LastInsertId()

	var out models.StudySessionCreated
	err = database.QueryRow(
		`SELECT id, group_id, study_activity_id, created_at FROM study_sessions WHERE id = ?`,
		id64,
	).Scan(&out.ID, &out.GroupID, &out.StudyActivityID, &out.CreatedAt)
	if err != nil {
		return nil, err
	}
	out.CreatedAt = formatTime(out.CreatedAt)
	return &out, nil
}

// CreateSessionActivity records an activity launched inside an existing study session.
func CreateSessionActivity(database *sql.DB, sessionID, groupID, activityID int) (*models.SessionActivityCreated, error) {
	if _, err := GetStudySessionByID(database, sessionID); err != nil {
		return nil, err
	}
	if _, err := GetGroupByID(database, groupID); err != nil {
		return nil, err
	}
	if activityID <= 0 {
		activityID = 1
	}

	res, err := database.Exec(
		`INSERT INTO study_session_activities (study_session_id, group_id, study_activity_id) VALUES (?, ?, ?)`,
		sessionID, groupID, activityID,
	)
	if err != nil {
		return nil, err
	}
	id64, _ := res.LastInsertId()

	var out models.SessionActivityCreated
	err = database.QueryRow(
		`SELECT id, study_session_id, group_id, created_at FROM study_session_activities WHERE id = ?`,
		id64,
	).Scan(&out.ID, &out.StudySessionID, &out.GroupID, &out.CreatedAt)
	if err != nil {
		return nil, err
	}
	out.CreatedAt = formatTime(out.CreatedAt)
	return &out, nil
}

// CreateWordReview records whether a practiced word in a study session was correct.
func CreateWordReview(database *sql.DB, sessionID, wordID int, correct bool) (*models.WordReviewResponse, error) {
	if _, err := GetStudySessionByID(database, sessionID); err != nil {
		return nil, err
	}
	if _, err := GetWordByID(database, wordID); err != nil {
		return nil, err
	}

	correctInt := 0
	if correct {
		correctInt = 1
	}
	res, err := database.Exec(
		`INSERT INTO word_review_items (word_id, study_session_id, correct) VALUES (?, ?, ?)`,
		wordID, sessionID, correctInt,
	)
	if err != nil {
		return nil, err
	}
	id64, _ := res.LastInsertId()

	var createdAt string
	if err := database.QueryRow(`SELECT created_at FROM word_review_items WHERE id = ?`, id64).Scan(&createdAt); err != nil {
		return nil, err
	}
	return &models.WordReviewResponse{
		Success:        true,
		WordID:         wordID,
		StudySessionID: sessionID,
		Correct:        correct,
		CreatedAt:      formatTime(createdAt),
	}, nil
}
