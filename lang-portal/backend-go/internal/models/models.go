package models

// Pagination holds standard page metadata for list endpoints.
type Pagination struct {
	CurrentPage  int `json:"current_page"`
	TotalPages   int `json:"total_pages"`
	TotalItems   int `json:"total_items"`
	ItemsPerPage int `json:"items_per_page"`
}

// PaginatedResponse wraps a slice of items with pagination metadata.
type PaginatedResponse[T any] struct {
	Items      []T        `json:"items"`
	Pagination Pagination `json:"pagination"`
}

// WordListItem represents a word entry with aggregated review statistics.
type WordListItem struct {
	ID           int    `json:"id"`
	Japanese     string `json:"japanese"`
	Romaji       string `json:"romaji"`
	English      string `json:"english"`
	CorrectCount int    `json:"correct_count"`
	WrongCount   int    `json:"wrong_count"`
}

// WordGroupSummary is a minimal group reference attached to a word detail response.
type WordGroupSummary struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// WordStats holds review counts for a single word.
type WordStats struct {
	CorrectCount int `json:"correct_count"`
	WrongCount   int `json:"wrong_count"`
}

// WordDetail represents the full payload for GET /api/words/:id.
type WordDetail struct {
	ID       int                `json:"id"`
	Japanese string             `json:"japanese"`
	Romaji   string             `json:"romaji"`
	English  string             `json:"english"`
	Stats    WordStats          `json:"stats"`
	Groups   []WordGroupSummary `json:"groups"`
}

// GroupListItem represents a group with its total word count.
type GroupListItem struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	WordCount int    `json:"word_count"`
}

// GroupStats holds summary statistics for a single group.
type GroupStats struct {
	TotalWordCount int `json:"total_word_count"`
}

// GroupDetail represents the payload for GET /api/groups/:id.
type GroupDetail struct {
	ID    int        `json:"id"`
	Name  string     `json:"name"`
	Stats GroupStats `json:"stats"`
}

// StudyActivity represents a launchable learning app in the portal.
type StudyActivity struct {
	ID           int    `json:"id"`
	Name         string `json:"name"`
	ThumbnailURL string `json:"thumbnail_url"`
	Description  string `json:"description"`
	URL          string `json:"url"`
}

// StudySessionListItem represents a study session summary row.
type StudySessionListItem struct {
	ID               int    `json:"id"`
	ActivityName     string `json:"activity_name"`
	GroupName        string `json:"group_name"`
	StartTime        string `json:"start_time"`
	EndTime          string `json:"end_time"`
	ReviewItemsCount int    `json:"review_items_count"`
}

// LastStudySession represents the most recent study session for the dashboard.
type LastStudySession struct {
	ID              int    `json:"id"`
	GroupID         int    `json:"group_id"`
	CreatedAt       string `json:"created_at"`
	StudyActivityID int    `json:"study_activity_id"`
	GroupName       string `json:"group_name"`
	ActivityName    string `json:"activity_name"`
	CorrectCount    int    `json:"correct_count"`
	WrongCount      int    `json:"wrong_count"`
}

// StudyProgress represents overall vocabulary coverage on the dashboard.
type StudyProgress struct {
	TotalWordsStudied   int `json:"total_words_studied"`
	TotalAvailableWords int `json:"total_available_words"`
}

// QuickStats represents aggregated dashboard learning metrics.
type QuickStats struct {
	SuccessRate        float64 `json:"success_rate"`
	TotalStudySessions int     `json:"total_study_sessions"`
	TotalActiveGroups  int     `json:"total_active_groups"`
	StudyStreakDays    int     `json:"study_streak_days"`
}

// CreateStudySessionRequest captures input to create/launch a study session.
type CreateStudySessionRequest struct {
	GroupID         int `json:"group_id" binding:"required,gt=0"`
	StudyActivityID int `json:"study_activity_id" binding:"required,gt=0"`
}

// StudySessionCreated is returned when launching a study activity or session.
type StudySessionCreated struct {
	ID              int    `json:"id"`
	GroupID         int    `json:"group_id"`
	StudyActivityID int    `json:"study_activity_id"`
	CreatedAt       string `json:"created_at"`
}

// CreateSessionActivityRequest captures input for POST /api/study_sessions/:id/activities.
type CreateSessionActivityRequest struct {
	GroupID         int `json:"group_id" binding:"required,gt=0"`
	StudyActivityID int `json:"study_activity_id" binding:"required,gt=0"`
}

// SessionActivityCreated is returned by POST /api/study_sessions/:id/activities.
type SessionActivityCreated struct {
	ID             int    `json:"id"`
	StudySessionID int    `json:"study_session_id"`
	GroupID        int    `json:"group_id"`
	CreatedAt      string `json:"created_at"`
}

// WordReviewRequest captures input for POST /api/study_sessions/:id/words/:word_id/review.
type WordReviewRequest struct {
	Correct *bool `json:"correct" binding:"required"`
}

// ActivityWordReviewRequest captures input for POST /api/study_sessions/:id/activities/:activity_id/reviews.
type ActivityWordReviewRequest struct {
	WordID  int   `json:"word_id" binding:"required,gt=0"`
	Correct *bool `json:"correct" binding:"required"`
}

// WordReviewResponse is returned when a word review is recorded.
type WordReviewResponse struct {
	Success        bool   `json:"success"`
	WordID         int    `json:"word_id"`
	StudySessionID int    `json:"study_session_id"`
	Correct        bool   `json:"correct"`
	CreatedAt      string `json:"created_at"`
}

// MessageResponse represents a standard status response.
type MessageResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

// UpsertWordRequest captures input for creating or updating a vocabulary word.
type UpsertWordRequest struct {
	Japanese string `json:"japanese" binding:"required"`
	Romaji   string `json:"romaji" binding:"required"`
	English  string `json:"english" binding:"required"`
	GroupIDs *[]int `json:"group_ids"`
}

// UpsertGroupRequest captures input for creating or updating a word group.
type UpsertGroupRequest struct {
	Name string `json:"name" binding:"required"`
}

// UpdateStudyActivityRequest captures input for updating a catalog study activity.
type UpdateStudyActivityRequest struct {
	Name         string `json:"name" binding:"required"`
	ThumbnailURL string `json:"thumbnail_url"`
	Description  string `json:"description"`
	URL          string `json:"url"`
}
