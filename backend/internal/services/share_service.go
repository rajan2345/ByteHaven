package services

import (
	"backend/internal/types"
	"errors"

	"backend/internal/db"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ShareService struct {
	db *gorm.DB
}

func NewShareService(dbConn *gorm.DB) *ShareService {
	return &ShareService{db: dbConn}
}

// Create a new Share (public or specified user)
func (s *ShareService) CreateShare(userID, fileID uuid.UUID, isPublic bool, sharedWith *string) (*db.Share, error) {
	//Verify ownership
	var uf db.UserFile
	if err := s.db.Where("user_id = ? AND file_id = ? AND is_owner = true", userID, fileID).First(&uf).Error; err != nil {
		return nil, errors.New("not allowed only owner have right to share")
	}

	share := db.Share{
		FileID:     fileID,
		UserID:     userID,
		IsPublic:   isPublic,
		SharedWith: sharedWith,
	}
	if err := s.db.Create(&share).Error; err != nil {
		return nil, err
	}

	// Reload the share with its associations to return a complete object
	if err := s.db.Preload("File").Preload("User").First(&share, share.ID).Error; err != nil {
		return nil, err // Should not happen, but good practice
	}
	return &share, nil // Now returns the share with File and User populated
}

// Get a share by ID
func (s *ShareService) GetShare(shareID uuid.UUID) (*db.Share, error) {
	var share db.Share
	if err := s.db.Preload("File").Preload("User").First(&share, "id = ?", shareID).Error; err != nil {
		return nil, err
	}
	return &share, nil
}

// List all shares for a user
func (s *ShareService) ListUserShares(userID uuid.UUID) ([]types.ShareResponse, error) {
	var results []types.ShareResponse

	// Use a single, efficient query with a JOIN to get all necessary data at once.
	// This selects fields from `shares`, `user_files`, and `files` into the ShareResponse struct.
	err := s.db.Table("shares").
		Select("shares.id, shares.file_id, uf.file_name, shares.is_public, shares.shared_with, shares.downloads, shares.created_at").
		Joins("JOIN user_files uf ON uf.file_id = shares.file_id AND uf.user_id = shares.user_id").
		Where("shares.user_id = ?", userID).
		Scan(&results).Error

	if err != nil {
		return nil, err
	}

	return results, nil
}

// Increment download counter
func (s *ShareService) IncrementDownloads(shareID uuid.UUID) error {
	return s.db.Model(&db.Share{}).Where("id = ?", shareID).
		Update("downloads", gorm.Expr("downloads + 1")).Error
}

// DeleteShare removes a share link. Only the owner can delete it.
func (s *ShareService) DeleteShare(userID, shareID uuid.UUID) error {
	// Find the share and verify the user owns it before deleting.
	result := s.db.Delete(&db.Share{}, "id = ? AND user_id = ?", shareID, userID)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("share not found or not owned by user")
	}
	return nil
}
