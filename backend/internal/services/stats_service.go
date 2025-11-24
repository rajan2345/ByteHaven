// backend/internal/services/stats_service.go
package services

import (
	"backend/internal/db"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type StatsService struct {
	db *gorm.DB
}

func NewStatsService(dbConn *gorm.DB) *StatsService {
	return &StatsService{db: dbConn}
}

type UserStats struct {
	TotalUsed       int64   `json:"total_used"`      // deduplicated usage
	OriginalUsed    int64   `json:"original_used"`   // sum of all user files
	SavingsBytes    int64   `json:"savings_bytes"`   // difference
	SavingsPercent  float64 `json:"savings_percent"` // %
	TotalFileCount  int64   `json:"file_count"`
	UniqueFileCount int64   `json:"unique_file_count"`
}

func (s *StatsService) GetUserStats(userID uuid.UUID) (*UserStats, error) {
	var totalUsed int64
	var originalUsed int64
	var fileCount int64
	var uniqueCount int64

	// Sum deduplicated usage (based on File size *unique*)
	err := s.db.
		Model(&db.File{}).
		Joins("JOIN user_files uf ON uf.file_id = files.id").
		Where("uf.user_id = ?", userID).
		Select("COALESCE(SUM(files.size),0)").
		Scan(&totalUsed).Error
	if err != nil {
		return nil, err
	}

	// Original usage = sum of sizes of user’s UserFile links
	err = s.db.
		Model(&db.UserFile{}).
		Joins("JOIN files f ON f.id = user_files.file_id").
		Where("user_files.user_id = ?", userID).
		Select("COALESCE(SUM(f.size),0)").
		Scan(&originalUsed).Error
	if err != nil {
		return nil, err
	}

	// File count
	err = s.db.Model(&db.UserFile{}).
		Where("user_id = ?", userID).
		Count(&fileCount).Error
	if err != nil {
		return nil, err
	}

	// Unique file count
	err = s.db.
		Model(&db.File{}).
		Joins("JOIN user_files uf ON uf.file_id = files.id").
		Where("uf.user_id = ?", userID).
		Count(&uniqueCount).Error
	if err != nil {
		return nil, err
	}

	savings := originalUsed - totalUsed
	percent := 0.0
	if originalUsed > 0 {
		percent = (float64(savings) / float64(originalUsed)) * 100
	}

	return &UserStats{
		TotalUsed:       totalUsed,
		OriginalUsed:    originalUsed,
		SavingsBytes:    savings,
		SavingsPercent:  percent,
		TotalFileCount:  fileCount,
		UniqueFileCount: uniqueCount,
	}, nil
}
