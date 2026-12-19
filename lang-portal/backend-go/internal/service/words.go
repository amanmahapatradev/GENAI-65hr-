package service

import (
	"lang-portal/internal/db"
	"lang-portal/internal/models"
)

// GetWords returns a paginated list of all vocabulary words.
func (s *Service) GetWords(page int) (models.PaginatedResponse[models.WordListItem], error) {
	return db.GetWords(s.db, normalizePage(page), s.perPage)
}

// GetWordByID returns details, stats, and groups for a single word.
func (s *Service) GetWordByID(id int) (*models.WordDetail, error) {
	return db.GetWordByID(s.db, id)
}

// CreateWord creates a new vocabulary word.
func (s *Service) CreateWord(req models.UpsertWordRequest) (*models.WordDetail, error) {
	return db.CreateWord(s.db, req)
}

// UpdateWord updates an existing vocabulary word.
func (s *Service) UpdateWord(id int, req models.UpsertWordRequest) (*models.WordDetail, error) {
	return db.UpdateWord(s.db, id, req)
}

// DeleteWord deletes a vocabulary word by ID.
func (s *Service) DeleteWord(id int) error {
	return db.DeleteWord(s.db, id)
}
