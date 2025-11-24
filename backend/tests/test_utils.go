package tests

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"backend/internal/db"
	"backend/internal/middleware"
	"backend/internal/services"
	"backend/internal/storage"

	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func SetupTest(t *testing.T) (*services.FileService, *db.User, *gorm.DB) {
	t.Helper()

	// DB connection (use same env vars as backend)
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		// fallback if DATABASE_URL not set
		dsn = "postgres://postgres:postgres@localhost:5432/filestore?sslmode=disable"
	}

	dbConn, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to connect test DB: %v", err)
	}

	// AutoMigrate schema
	if err := dbConn.AutoMigrate(&db.User{}, &db.File{}, &db.UserFile{}, &db.Folder{}, &db.Share{}); err != nil {
		t.Fatalf("failed to migrate test DB: %v", err)
	}

	db.DB = dbConn

	// Setup MinIO client
	minioClient, err := storage.NewMinioClient(
		"localhost:9000", // minio endpoint
		"minioadmin",     // access key
		"minioadmin",     // secret key
		"files",          // bucket
		false,            // no SSL
	)
	if err != nil {
		t.Fatalf("failed to init MinIO client: %v", err)
	}

	// Generate unique test data for each test run
	timestamp := time.Now().UnixNano()
	testUserID := uuid.New()

	// Create a test user with unique email
	testUser := &db.User{
		ID:           testUserID,
		Username:     fmt.Sprintf("testuser_%d", timestamp),
		PasswordHash: "hashedpassword",
		Email:        fmt.Sprintf("test_%d@example.com", timestamp),
		Quota:        10 << 20, // 10 MB
		UsedStorage:  0,
		IsAdmin:      true,
	}

	if err := dbConn.Create(testUser).Error; err != nil {
		t.Fatalf("failed to create test user: %v", err)
	}

	//Add cleanup function to run after test completes
	t.Cleanup(func() {
		// Clean up in reverse order
		dbConn.Where("user_id = ?", testUser.ID).Delete(&db.Share{})
		dbConn.Where("user_id = ?", testUser.ID).Delete(&db.UserFile{})

		// dbConn.Where("user_id = ?", testUser.ID).Delete(&db.File{})
		dbConn.Delete(testUser)
	})

	// FileService instance
	fs := services.NewFileService(dbConn, minioClient)
	return fs, testUser, dbConn
}

// newUploadRequest builds a multipart request with file content.
func newUploadRequest(t *testing.T, user *db.User, content []byte, filename string) *http.Request {
	t.Helper()
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile("myFile", filename)
	if err != nil {
		t.Fatalf("create form file: %v", err)
	}
	if _, err := part.Write(content); err != nil {
		t.Fatalf("write content: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close writer: %v", err)
	}
	req := httptest.NewRequest("POST", "/upload", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req = req.WithContext(middleware.WithUser(req.Context(), user))
	return req
}

// WithAuthUser is a helper to inject a user into a request's context for testing protected endpoints.
func WithAuthUser(req *http.Request, user *db.User) *http.Request {
	return req.WithContext(middleware.WithUser(req.Context(), user))
}

// NewTestUser is a helper to create additional users for tests with a specific username and email.
func NewTestUser(t *testing.T, dbConn *gorm.DB, name, email string) *db.User {
	t.Helper()
	user := &db.User{
		ID:           uuid.New(),
		Username:     name,
		PasswordHash: "hash",
		Email:        email,
	}
	if err := dbConn.Create(user).Error; err != nil {
		t.Fatalf("failed to create test user '%s': %v", name, err)
	}
	t.Cleanup(func() {
		dbConn.Delete(user)
	})
	return user
}
func generateRandomSuffix() string {
	bytes := make([]byte, 4)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}
