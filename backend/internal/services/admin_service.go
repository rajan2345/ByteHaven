package services

import (
	"context"
	"errors"
	"time"

	"backend/internal/db"
	"backend/internal/storage"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"gorm.io/gorm"
)

// SafeUser is returned to admin APIs (no password hash)
type SafeUser struct {
	ID          uuid.UUID `json:"id"`
	Username    string    `json:"username"`
	Email       string    `json:"email"`
	UsedStorage int64     `json:"used_storage"`
	Quota       int64     `json:"quota"`
	IsAdmin     bool      `json:"is_admin"`
	CreatedAt   time.Time `json:"created_at"`
}

type AdminService struct {
	db      *gorm.DB
	storage *storage.MinioClient
}

func NewAdminService(dbConn *gorm.DB, st *storage.MinioClient) *AdminService {
	return &AdminService{db: dbConn, storage: st}
}

// ListUsers returns user list without password hashes
func (s *AdminService) ListUsers() ([]SafeUser, error) {
	var users []db.User
	if err := s.db.Find(&users).Error; err != nil {
		return nil, err
	}
	out := make([]SafeUser, 0, len(users))
	for _, u := range users {
		out = append(out, SafeUser{
			ID:          u.ID,
			Username:    u.Username,
			Email:       u.Email,
			UsedStorage: u.UsedStorage,
			Quota:       u.Quota,
			IsAdmin:     u.IsAdmin,
			CreatedAt:   u.CreatedAt,
		})
	}
	return out, nil
}

// DeleteUser removes the user and cleans up references.
// Steps (transactional):
//   - find all user_files for the user
//   - for each file: decrement ref_count; when ref_count==0 delete file row and MinIO object
//   - delete user_files rows
//   - delete shares owned by the user
//   - delete the user
func (s *AdminService) DeleteUser(userID string) error {
	id, err := uuid.Parse(userID)
	if err != nil {
		return err
	}

	return s.db.Transaction(func(tx *gorm.DB) error {
		// collect files referenced by user before deleting the user_files entries
		var ufiles []db.UserFile
		if err := tx.Where("user_id = ?", id).Find(&ufiles).Error; err != nil {
			return err
		}

		// For each referenced file adjust refcounts and delete if needed
		for _, uf := range ufiles {
			var file db.File
			if err := tx.Where("id = ?", uf.FileID).First(&file).Error; err != nil {
				// if file not found skip
				if errors.Is(err, gorm.ErrRecordNotFound) {
					continue
				}
				return err
			}

			// decrement ref_count
			if err := tx.Model(&file).Update("ref_count", gorm.Expr("ref_count - ?", 1)).Error; err != nil {
				return err
			}

			// read back updated ref_count
			var updated db.File
			if err := tx.Where("id = ?", file.ID).First(&updated).Error; err != nil {
				return err
			}

			if updated.RefCount <= 0 {
				// Remove minio object (  don't block DB cleanup if storage deletion fails)
				if s.storage != nil && s.storage.Client != nil {
					ctx := context.Background()
					// Use RemoveObject (may return an error)
					_ = s.storage.Client.RemoveObject(ctx, s.storage.Bucket, updated.ObjectName, minio.RemoveObjectOptions{})
				}
				// delete the file row
				if err := tx.Delete(&db.File{}, "id = ?", updated.ID).Error; err != nil {
					return err
				}
			}
		}

		// Now, delete user_files rows for user to remove foreign key dependencies
		if err := tx.Delete(&db.UserFile{}, "user_id = ?", id).Error; err != nil {
			return err
		}

		// delete shares owned by user
		if err := tx.Delete(&db.Share{}, "user_id = ?", id).Error; err != nil {
			return err
		}

		// finally delete user
		if err := tx.Delete(&db.User{}, "id = ?", id).Error; err != nil {
			return err
		}

		return nil
	})
}

// GetSystemStats computes dedup-aware stats: unique storage, original (without dedup), savings, users count.
func (s *AdminService) GetSystemStats() (map[string]interface{}, error) {
	var uniqueTotal int64
	if err := s.db.Model(&db.File{}).Select("coalesce(sum(size),0)").Scan(&uniqueTotal).Error; err != nil {
		return nil, err
	}

	var originalTotal int64
	//originalTotal = sum(size * ref_count)
	if err := s.db.Model(&db.File{}).Select("coalesce(sum(size * ref_count),0)").Scan(&originalTotal).Error; err != nil {
		return nil, err
	}

	var userCount int64
	if err := s.db.Model(&db.User{}).Count(&userCount).Error; err != nil {
		return nil, err
	}

	savings := originalTotal - uniqueTotal
	var savingsPercent float64
	if originalTotal > 0 {
		savingsPercent = float64(savings) / float64(originalTotal) * 100.0
	}

	return map[string]interface{}{
		"unique_total_bytes":   uniqueTotal,
		"original_total_bytes": originalTotal,
		"savings_bytes":        savings,
		"savings_percent":      savingsPercent,
		"user_count":           userCount,
	}, nil
}
