package services

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"backend/internal/db"
	"backend/internal/storage"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"gorm.io/gorm"
)

// FileService manages file upload, deduplication, quota and storage.
type FileService struct {
	db      *gorm.DB
	storage *storage.MinioClient
}

func NewFileService(dbConn *gorm.DB, st *storage.MinioClient) *FileService {
	return &FileService{db: dbConn, storage: st}
}

func (s *FileService) Storage() *storage.MinioClient {
	return s.storage
}

// ProcessUpload handles file uploads with dedup + quota check.
func (s *FileService) ProcessUpload(
	ctx context.Context,
	userID uuid.UUID,
	filename, tmpFilePath string,
	size int64,
	mimeType, hash string,
) (string, error) {

	// Load user for quota check
	var user db.User
	if err := s.db.First(&user, "id = ?", userID).Error; err != nil {
		return "", fmt.Errorf("user not found: %w", err)
	}

	// Open temp file
	f, err := os.Open(tmpFilePath)
	if err != nil {
		return "", fmt.Errorf("open tmp: %w", err)
	}
	defer f.Close()

	objectKey := hash

	// 1) File already exists?
	var existing db.File
	err = s.db.Where("hash = ?", hash).First(&existing).Error
	if err == nil {
		// Check if this user already linked it
		var userFile db.UserFile
		if s.db.Where("user_id = ? AND file_id = ?", userID, existing.ID).
			First(&userFile).Error == nil {
			// Same user, already linked → no quota impact
			return existing.ID.String(), nil
		}

		// New user → check quota before linking
		if user.UsedStorage+existing.Size > user.Quota {
			return "", fmt.Errorf("quota exceeded. used: %d + request %d > quota %d",
				user.UsedStorage, existing.Size, user.Quota)
		}

		// Link file for this user
		tx := s.db.Begin()

		//default to false
		isOwner := false
		var anyOwner db.UserFile
		if err := tx.Where("file_id = ? AND is_owner = true", existing.ID).First(&anyOwner).Error; errors.Is(err, gorm.ErrRecordNotFound) {
			isOwner = true
		}

		if err := tx.Model(&existing).Update("ref_count", gorm.Expr("ref_count + 1")).Error; err != nil {
			tx.Rollback()
			return "", err
		}
		if err := tx.Create(&db.UserFile{
			UserID:   userID,
			FileID:   existing.ID,
			FileName: filename,
			IsOwner:  isOwner,
		}).Error; err != nil {
			tx.Rollback()
			return "", err
		}
		if err := tx.Model(&db.User{}).Where("id = ?", userID).
			Update("used_storage", gorm.Expr("used_storage + ?", existing.Size)).Error; err != nil {
			tx.Rollback()
			return "", err
		}
		return existing.ID.String(), tx.Commit().Error
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return "", fmt.Errorf("db error: %w", err)
	}

	// 2) New file → enforce quota before upload
	if user.UsedStorage+size > user.Quota {
		return "", fmt.Errorf("quota exceeded. used: %d + request %d > quota %d",
			user.UsedStorage, size, user.Quota)
	}

	if _, err := f.Seek(0, 0); err != nil {
		return "", fmt.Errorf("seek tmp: %w", err)
	}
	if _, err := s.storage.Upload(ctx, objectKey, mimeType, f, size); err != nil {
		return "", fmt.Errorf("minio upload: %w", err)
	}

	// 3) Create file + user record
	tx := s.db.Begin()
	newFile := db.File{
		Hash:       hash,
		ObjectName: objectKey,
		Size:       size,
		MimeType:   mimeType,
		RefCount:   1,
	}
	if err := tx.Create(&newFile).Error; err != nil {
		if isUniqueConstraintErr(err) {
			tx.Rollback()
			return s.ProcessUpload(ctx, userID, filename, tmpFilePath, size, mimeType, hash)
		}
		tx.Rollback()
		return "", err
	}

	if err := tx.Create(&db.UserFile{
		UserID:   userID,
		FileID:   newFile.ID,
		FileName: filename,
		IsOwner:  true,
	}).Error; err != nil {
		tx.Rollback()
		return "", err
	}
	if err := tx.Model(&db.User{}).Where("id = ?", userID).
		Update("used_storage", gorm.Expr("used_storage + ?", newFile.Size)).Error; err != nil {
		tx.Rollback()
		return "", err
	}
	return newFile.ID.String(), tx.Commit().Error
}

// Detect Postgres unique violation
func isUniqueConstraintErr(err error) bool {
	if err == nil {
		return false
	}
	lower := strings.ToLower(err.Error())
	return strings.Contains(lower, "duplicate key") ||
		strings.Contains(lower, "unique constraint") ||
		strings.Contains(lower, "pq: duplicate key")
}

// List files for a user
func ListUserFiles(userID uuid.UUID) ([]db.UserFile, error) {
	var userFiles []db.UserFile
	err := db.DB.Preload("File").Preload("User").
		Where("user_id = ?", userID).Find(&userFiles).Error
	return userFiles, err
}

// DeleteUserFile removes a user's reference to a file.
// - If non-owner: only their reference is removed, quota and ref_count adjusted.
// - If owner: transfers ownership if others exist, otherwise deletes the file.
func (s *FileService) DeleteUserFile(userID uuid.UUID, fileID uuid.UUID) error {
	var userFile db.UserFile
	if err := s.db.Where("user_id = ? AND file_id = ?", userID, fileID).First(&userFile).Error; err != nil {
		return errors.New("file not found for this user")
	}

	var file db.File
	if err := s.db.First(&file, "id = ?", fileID).Error; err != nil {
		return errors.New("file not found in DB")
	}

	// Case 1: Non-owner → only unlink reference
	if !userFile.IsOwner {
		tx := s.db.Begin()

		if err := tx.Delete(&userFile).Error; err != nil {
			tx.Rollback()
			return err
		}

		if err := tx.Model(&file).
			Update("ref_count", gorm.Expr("ref_count - 1")).Error; err != nil {
			tx.Rollback()
			return err
		}

		if err := tx.Model(&db.User{}).
			Where("id = ?", userID).
			Update("used_storage", gorm.Expr("used_storage - ?", file.Size)).Error; err != nil {
			tx.Rollback()
			return err
		}

		return tx.Commit().Error
	}

	// Case 2: Owner → delete or transfer ownership
	tx := s.db.Begin()

	if err := tx.Delete(&userFile).Error; err != nil {
		tx.Rollback()
		return err
	}

	// Look for another user linked to this file
	var anotherUserFile db.UserFile
	err := tx.Where("file_id = ? AND user_id <> ?", fileID, userID).First(&anotherUserFile).Error

	if err == nil {
		// Transfer ownership
		if err := tx.Model(&db.UserFile{}).
			Where("id = ?", anotherUserFile.ID).
			Update("is_owner", true).Error; err != nil {
			tx.Rollback()
			return err
		}

		// Adjust quota + ref_count for the old owner
		if err := tx.Model(&db.User{}).
			Where("id = ?", userID).
			Update("used_storage", gorm.Expr("used_storage - ?", file.Size)).Error; err != nil {
			tx.Rollback()
			return err
		}

		if err := tx.Model(&file).
			Update("ref_count", gorm.Expr("ref_count - 1")).Error; err != nil {
			tx.Rollback()
			return err
		}

		return tx.Commit().Error
	}

	if errors.Is(err, gorm.ErrRecordNotFound) {
		// No other users → delete file fully
		if err := tx.Model(&db.User{}).
			Where("id = ?", userID).
			Update("used_storage", gorm.Expr("used_storage - ?", file.Size)).Error; err != nil {
			tx.Rollback()
			return err
		}

		if err := tx.Delete(&file).Error; err != nil {
			tx.Rollback()
			return err
		}

		ctx := context.Background()
		if err := s.storage.Client.RemoveObject(ctx, s.storage.Bucket, file.ObjectName, minio.RemoveObjectOptions{}); err != nil {
			tx.Rollback()
			return fmt.Errorf("failed to delete from MinIO: %w", err)
		}

		return tx.Commit().Error
	}

	tx.Rollback()
	return err
}
