package service

import (
	"lang-portal/internal/db"
	"lang-portal/internal/models"
)

// GetLastStudySession returns the most recent study session with review counts.
func (s *Service) GetLastStudySession() (*models.LastStudySession, error) {
	return db.GetLastStudySession(s.db)
}

// GetStudyProgress returns unique studied words compared to total available words.
func (s *Service) GetStudyProgress() (models.StudyProgress, error) {
	return db.GetStudyProgress(s.db)
}

// GetQuickStats returns overall dashboard learning metrics.
func (s *Service) GetQuickStats() (models.QuickStats, error) {
	return db.GetQuickStats(s.db)
}
