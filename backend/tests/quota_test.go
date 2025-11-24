package tests

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"backend/internal/api"
	"backend/internal/middleware"
	// "backend/internal/services"
)

func TestQuotaMiddleware(t *testing.T) {
	fs, user, dbConn := SetupTest(t)

	// Give user a quota slightly above the first request but below the second
	user.Quota = 250
	dbConn.Save(user)

	// upload small file (5 bytes content, ~247 total) -> should succeed
	req1 := newUploadRequest(t, user, []byte("12345"), "tiny.txt")
	rr1 := httptest.NewRecorder()
	mw := middleware.QuotaMiddleware(dbConn)(api.NewUploadHandler(fs))
	mw.ServeHTTP(rr1, req1)
	if rr1.Code != http.StatusOK {
		t.Fatalf("expected upload to succeed, got %d %s", rr1.Code, rr1.Body.String())
	}

	// upload larger file (20 bytes content, ~260 total) -> should fail
	req2 := newUploadRequest(t, user, []byte(strings.Repeat("x", 20)), "big.txt")
	rr2 := httptest.NewRecorder()
	mw.ServeHTTP(rr2, req2)
	if rr2.Code != http.StatusForbidden {
		t.Fatalf("expected 403 quota exceeded, got %d %s", rr2.Code, rr2.Body.String())
	}
	t.Logf("quota rejection: %s", rr2.Body.String())
}
