package service

import (
	"lang-portal/internal/db"
	"lang-portal/internal/models"
)

// GetStudyActivities lists all available study activities.
func (s *Service) GetStudyActivities() ([]models.StudyActivity, error) {
	return db.GetStudyActivities(s.db)
}

// GetStudyActivityByID returns a single study activity by ID.
func (s *Service) GetStudyActivityByID(id int) (*models.StudyActivity, error) {
	return db.GetStudyActivityByID(s.db, id)
}

// GetStudyActivitySessions returns paginated study sessions for a study activity.
func (s *Service) GetStudyActivitySessions(activityID, page int) (models.PaginatedResponse[models.StudySessionListItem], error) {
	return db.GetStudyActivitySessions(s.db, activityID, normalizePage(page), s.perPage)
}

// LaunchStudyActivity starts a study activity by creating a new study session.
func (s *Service) LaunchStudyActivity(groupID, activityID int) (*models.StudySessionCreated, error) {
	return db.CreateStudySession(s.db, groupID, activityID)
}

// UpdateStudyActivity updates a study activity's catalog metadata.
func (s *Service) UpdateStudyActivity(id int, req models.UpdateStudyActivityRequest) (*models.StudyActivity, error) {
	return db.UpdateStudyActivity(s.db, id, req)
}

// DeleteStudyActivity deletes a catalog study activity by ID.
func (s *Service) DeleteStudyActivity(id int) error {
	return db.DeleteStudyActivity(s.db, id)
}
