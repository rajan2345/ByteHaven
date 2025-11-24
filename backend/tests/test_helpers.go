package tests

import (
	"fmt"
	"math/rand"
	"time"

	"backend/internal/db"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// InsertTestUser creates a unique test user
func InsertTestUser(dbConn *gorm.DB, isAdmin bool) *db.User {
	rand.Seed(time.Now().UnixNano())
	username := fmt.Sprintf("testuser_%d", rand.Intn(1_000_000))
	email := fmt.Sprintf("%s@test.com", username)

	user := &db.User{
		Username:     username,
		Email:        email,
		PasswordHash: "",
		Quota:        10 * 1024 * 1024,
		IsAdmin:      isAdmin,
	}
	if err := dbConn.Create(user).Error; err != nil {
		panic(err)
	}
	return user
}

// InsertTestFile inserts a file + user_file pair for a given user
func InsertTestFile(tid string, dbConn *gorm.DB, userID uuid.UUID, name string, size int64) *db.File {
	file := &db.File{
		ID:         uuid.New(),
		Hash:       tid,
		ObjectName: tid,
		Size:       size,
		MimeType:   "text/plain",
		RefCount:   1,
	}
	if err := dbConn.Create(file).Error; err != nil {
		panic(err)
	}

	uf := db.UserFile{
		UserID:   userID,
		FileID:   file.ID,
		IsOwner:  true,
		FileName: name,
	}
	if err := dbConn.Create(&uf).Error; err != nil {
		panic(err)
	}

	return file
}
