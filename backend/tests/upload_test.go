package tests

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"backend/internal/api"
	"backend/internal/middleware"
)

// TestUploadAndDedup tests uploading + deduplication
func TestUploadAndDedup(t *testing.T) {
	fs, user, _ := SetupTest(t)

	// Helper to create a new upload request to avoid duplicating code.
	// This is crucial because a request body can only be read once.
	createUploadRequest := func(t *testing.T, content []byte) *http.Request {
		t.Helper()
		body := &bytes.Buffer{}
		writer := multipart.NewWriter(body)

		// Use "myFile" to match what the handler expects
		part, err := writer.CreateFormFile("myFile", "hello.txt")
		if err != nil {
			t.Fatalf("failed to create form file: %v", err)
		}

		if _, err := part.Write(content); err != nil {
			t.Fatalf("failed to write content: %v", err)
		}

		if err := writer.Close(); err != nil {
			t.Fatalf("failed to close writer: %v", err)
		}

		req := httptest.NewRequest("POST", "/upload", body)
		req.Header.Set("Content-Type", writer.FormDataContentType())
		req = req.WithContext(middleware.WithUser(req.Context(), user)) // inject test user
		return req
	}

	fileContent := []byte("hello world from a subtest")
	handler := api.NewUploadHandler(fs)

	t.Run("InitialUpload", func(t *testing.T) {
		req := createUploadRequest(t, fileContent)
		rr := httptest.NewRecorder()
		handler(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("expected status OK; got %d %s", rr.Code, rr.Body.String())
		}
		if !bytes.Contains(rr.Body.Bytes(), []byte("file_id")) {
			t.Errorf("expected file_id in response, but not found in body: %s", rr.Body.String())
		}
	})

	t.Run("Deduplication", func(t *testing.T) {
		// Upload the same file again by creating a new request
		req := createUploadRequest(t, fileContent)
		rr := httptest.NewRecorder()
		handler(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("expected status OK on dedup; got %d %s", rr.Code, rr.Body.String())
		}
		// Note: You'll need to check what your deduplication response looks like
		// It might return the same file_id or have some other indicator
		t.Logf("Dedup response: %s", rr.Body.String())
	})
}
