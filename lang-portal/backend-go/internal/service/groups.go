package service

import (
	"lang-portal/internal/db"
	"lang-portal/internal/models"
)

// GetGroups returns a paginated list of all word groups.
func (s *Service) GetGroups(page int) (models.PaginatedResponse[models.GroupListItem], error) {
	return db.GetGroups(s.db, normalizePage(page), s.perPage)
}

// GetGroupByID returns details and word count stats for a single group.
func (s *Service) GetGroupByID(id int) (*models.GroupDetail, error) {
	return db.GetGroupByID(s.db, id)
}

// GetGroupWords returns a paginated list of words belonging to a group.
func (s *Service) GetGroupWords(groupID, page int) (models.PaginatedResponse[models.WordListItem], error) {
	return db.GetGroupWords(s.db, groupID, normalizePage(page), s.perPage)
}

// GetGroupStudySessions returns a paginated list of study sessions for a group.
func (s *Service) GetGroupStudySessions(groupID, page int) (models.PaginatedResponse[models.StudySessionListItem], error) {
	return db.GetGroupStudySessions(s.db, groupID, normalizePage(page), s.perPage)
}

// CreateGroup creates a new vocabulary group.
func (s *Service) CreateGroup(name string) (*models.GroupDetail, error) {
	return db.CreateGroup(s.db, name)
}

// UpdateGroup renames an existing vocabulary group.
func (s *Service) UpdateGroup(id int, name string) (*models.GroupDetail, error) {
	return db.UpdateGroup(s.db, id, name)
}

// DeleteGroup removes a vocabulary group by ID.
func (s *Service) DeleteGroup(id int) error {
	return db.DeleteGroup(s.db, id)
}
