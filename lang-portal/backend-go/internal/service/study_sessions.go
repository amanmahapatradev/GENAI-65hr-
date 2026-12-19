package service

import (
	"lang-portal/internal/db"
	"lang-portal/internal/models"
)

// GetStudySessions returns a paginated list of all study sessions.
func (s *Service) GetStudySessions(page int) (models.PaginatedResponse[models.StudySessionListItem], error) {
	return db.GetStudySessions(s.db, normalizePage(page), s.perPage)
}

// GetStudySessionByID returns details for a single study session.
func (s *Service) GetStudySessionByID(id int) (*models.StudySessionListItem, error) {
	return db.GetStudySessionByID(s.db, id)
}

// GetStudySessionWords returns a paginated list of words reviewed in a study session.
func (s *Service) GetStudySessionWords(sessionID, page int) (models.PaginatedResponse[models.WordListItem], error) {
	return db.GetStudySessionWords(s.db, sessionID, normalizePage(page), s.perPage)
}

// CreateStudySession creates a new study session for a group and study activity.
func (s *Service) CreateStudySession(groupID, activityID int) (*models.StudySessionCreated, error) {
	return db.CreateStudySession(s.db, groupID, activityID)
}

// CreateSessionActivity records an activity linked to an existing study session.
func (s *Service) CreateSessionActivity(sessionID, groupID, activityID int) (*models.SessionActivityCreated, error) {
	return db.CreateSessionActivity(s.db, sessionID, groupID, activityID)
}

// CreateWordReview records whether a practiced word in a study session was correct.
func (s *Service) CreateWordReview(sessionID, wordID int, correct bool) (*models.WordReviewResponse, error) {
	return db.CreateWordReview(s.db, sessionID, wordID, correct)
}

// CreateActivityWordReview validates the session activity before recording a word review.
func (s *Service) CreateActivityWordReview(sessionID, activityID, wordID int, correct bool) (*models.WordReviewResponse, error) {
	if err := db.EnsureSessionActivityExists(s.db, sessionID, activityID); err != nil {
		return nil, err
	}
	return db.CreateWordReview(s.db, sessionID, wordID, correct)
}
