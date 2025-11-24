// backend/tests/stats_test.go
package tests

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"backend/internal/api"
	"backend/internal/middleware"
	"backend/internal/services"
)

func TestStatsEndpoint(t *testing.T) {
	fs, user, dbConn := SetupTest(t)
	statsSvc := services.NewStatsService(dbConn)

	// Upload a file first so stats has data
	uploadReq := newUploadRequest(t, user, []byte("hello stats"), "statsfile.txt")
	rr := httptest.NewRecorder()
	api.NewUploadHandler(fs)(rr, uploadReq)
	if rr.Code != http.StatusOK {
		t.Fatalf("upload failed: %d %s", rr.Code, rr.Body.String())
	}

	// Call stats endpoint
	req := httptest.NewRequest("GET", "/stats", nil)
	req = req.WithContext(middleware.WithUser(req.Context(), user))
	rr2 := httptest.NewRecorder()
	api.NewStatsHandler(statsSvc)(rr2, req)

	if rr2.Code != http.StatusOK {
		t.Fatalf("stats failed: %d %s", rr2.Code, rr2.Body.String())
	}

	t.Logf("Stats response: %s", rr2.Body.String())
}
