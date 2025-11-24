package tests

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"backend/internal/api"
	"backend/internal/db"
	"backend/internal/middleware"
	"backend/internal/services"
	// "github.com/google/uuid"
)

func TestShareFlow(t *testing.T) {
	fs, user, dbConn := SetupTest(t)
	shareSvc := services.NewShareService(dbConn)

	// Upload a file first
	uploadReq := newUploadRequest(t, user, []byte("shared content"), "shared.txt")
	rr := httptest.NewRecorder()
	api.NewUploadHandler(fs)(rr, uploadReq)
	if rr.Code != http.StatusOK {
		t.Fatalf("upload failed: %d %s", rr.Code, rr.Body.String())
	}

	// Fetch the file from DB
	var file db.File
	hashBytes := sha256.Sum256([]byte("shared content"))
	hashStr := fmt.Sprintf("%x", hashBytes)
	if err := dbConn.First(&file, "hash = ?", hashStr).Error; err != nil {
		t.Fatalf("could not fetch uploaded file: %v", err)
	}

	//  Create UserFile explicitly with IsOwner = true
	uf := db.UserFile{
		UserID:   user.ID,
		FileID:   file.ID,
		IsOwner:  true,
		FileName: "shared.txt",
	}
	if err := dbConn.Create(&uf).Error; err != nil {
		t.Fatalf("failed to create userfile: %v", err)
	}

	// --- Create share ---
	reqBody, _ := json.Marshal(map[string]interface{}{
		"file_id":   file.ID.String(),
		"is_public": true,
	})
	req := httptest.NewRequest("POST", "/shares", bytes.NewReader(reqBody))
	req = req.WithContext(middleware.WithUser(req.Context(), user))
	rr2 := httptest.NewRecorder()
	api.NewShareHandler(shareSvc)(rr2, req)

	if rr2.Code != http.StatusOK {
		t.Fatalf("create share failed: %d %s", rr2.Code, rr2.Body.String())
	}

	var share db.Share
	if err := json.Unmarshal(rr2.Body.Bytes(), &share); err != nil {
		t.Fatalf("decode share: %v", err)
	}
	t.Logf("Created share: %+v", share)

	// --- Fetch share back ---
	req2 := httptest.NewRequest("GET", "/shares?id="+share.ID.String(), nil)
	rr3 := httptest.NewRecorder()
	api.NewGetShareHandler(shareSvc)(rr3, req2)

	if rr3.Code != http.StatusOK {
		t.Fatalf("get share failed: %d %s", rr3.Code, rr3.Body.String())
	}
	t.Logf("Fetched share: %s", rr3.Body.String())
}
