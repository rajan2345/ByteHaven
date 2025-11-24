package tests

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"backend/internal/api"
	"backend/internal/middleware"
)

// Response struct used for decoding upload response
type uploadResp struct {
	FileID   string `json:"file_id"`
	FileName string `json:"file_name"`
	Size     int64  `json:"size"`
	Sha256   string `json:"sha256"`
}

func TestFilesAPI(t *testing.T) {
	fs, user, _ := SetupTest(t)

	// === Step 1: Upload a file so we have a real file_id ===
	req := newUploadRequest(t, user, []byte("file for list+delete test"), "testfile.txt")
	rr := httptest.NewRecorder()
	api.NewUploadHandler(fs)(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("upload failed: %d %s", rr.Code, rr.Body.String())
	}

	var uploaded []uploadResp
	if err := json.Unmarshal(rr.Body.Bytes(), &uploaded); err != nil {
		t.Fatalf("parse upload response: %v", err)
	}
	if len(uploaded) == 0 {
		t.Fatalf("no file_id returned")
	}
	fileID := uploaded[0].FileID

	// === Step 2: List files ===
	req2 := httptest.NewRequest("GET", "/files", nil)
	req2 = req2.WithContext(middleware.WithUser(req2.Context(), user))
	rr2 := httptest.NewRecorder()
	api.ListUserFiles(rr2, req2)
	if rr2.Code != http.StatusOK {
		t.Fatalf("list files failed: %d %s", rr2.Code, rr2.Body.String())
	}
	t.Logf("List files: %s", rr2.Body.String())

	// === Step 3: Delete uploaded file ===
	delReq := httptest.NewRequest("DELETE", "/files?id="+fileID, nil)
	delReq = delReq.WithContext(middleware.WithUser(delReq.Context(), user))
	rr3 := httptest.NewRecorder()
	api.NewDeleteFileHandler(fs)(rr3, delReq)

	if rr3.Code != http.StatusOK {
		t.Fatalf("delete failed: %d %s", rr3.Code, rr3.Body.String())
	}
	t.Logf("delete response: %s", rr3.Body.String())
}
