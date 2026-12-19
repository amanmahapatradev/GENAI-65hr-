package service

import "lang-portal/internal/db"

// ResetHistory deletes all study sessions and word review items while keeping words and groups.
func (s *Service) ResetHistory() error {
	return db.ResetHistory(s.db)
}

// FullReset drops all tables, re-runs migrations, and re-seeds the initial database data.
func (s *Service) FullReset() error {
	return db.FullReset(s.db, s.migrationsDir, s.seedsDir)
}
