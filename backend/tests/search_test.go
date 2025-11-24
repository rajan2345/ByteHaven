package tests

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"backend/internal/api"
	"backend/internal/middleware"
	"backend/internal/services"
)

func TestSearchAndFilter(t *testing.T) {
	fs, user, dbConn := SetupTest(t)
	searchSvc := services.NewSearchService(dbConn)

	// Upload a file to search later
	uploadReq := newUploadRequest(t, user, []byte("hello search"), "searchme.txt")
	rr := httptest.NewRecorder()
	api.NewUploadHandler(fs)(rr, uploadReq)
	if rr.Code != http.StatusOK {
		t.Fatalf("upload failed: %d %s", rr.Code, rr.Body.String())
	}

	// --- Test search ---
	req := httptest.NewRequest("GET", "/search?q=searchme", nil)
	req = req.WithContext(middleware.WithUser(req.Context(), user))
	rr2 := httptest.NewRecorder()
	api.NewSearchHandler(searchSvc)(rr2, req)

	if rr2.Code != http.StatusOK {
		t.Fatalf("search failed: %d %s", rr2.Code, rr2.Body.String())
	}
	t.Logf("Search result: %s", rr2.Body.String())

	// --- Test filter by mime-type ---
	req2 := httptest.NewRequest("GET", "/filter?mime=text/plain", nil)
	req2 = req2.WithContext(middleware.WithUser(req2.Context(), user))
	rr3 := httptest.NewRecorder()
	api.NewFilterHandler(searchSvc)(rr3, req2)

	if rr3.Code != http.StatusOK {
		t.Fatalf("filter failed: %d %s", rr3.Code, rr3.Body.String())
	}
	t.Logf("Filter result: %s", rr3.Body.String())
}
