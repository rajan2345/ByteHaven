package services

import (
	"backend/internal/db"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type SearchService struct {
	db *gorm.DB
}

func NewSearchService(dbConn *gorm.DB) *SearchService {
	return &SearchService{db: dbConn}
}

// Search files by name substring (case-insensitive) for a specific user
func (s *SearchService) SearchFiles(userID uuid.UUID, query string) ([]db.UserFile, error) {
	var userFiles []db.UserFile
	err := s.db.Preload("File").Preload("User").
		Where("user_id = ? AND file_name ILIKE ?", userID, "%"+query+"%").
		Find(&userFiles).Error

	return userFiles, err
}

// Filter files by mime-type or size range
func (s *SearchService) FilterFiles(userID uuid.UUID, mime *string, minSize, maxSize *int64) ([]db.UserFile, error) {
	// We need to join with the `files` table to filter on its columns (mime_type, size)
	q := s.db.Model(&db.UserFile{}).
		Joins("JOIN files ON files.id = user_files.file_id").
		Where("user_files.user_id = ?", userID)

	if mime != nil {
		q = q.Where("files.mime_type ILIKE ?", "%"+*mime+"%")
	}
	if minSize != nil {
		q = q.Where("files.size >= ?", *minSize)
	}
	if maxSize != nil {
		q = q.Where("files.size <= ?", *maxSize)
	}

	var userFiles []db.UserFile
	// After filtering with Joins, we still need to Preload the associations for the final result.
	err := q.Preload("User").
		Preload("File").
		Find(&userFiles).Error
	return userFiles, err
}
