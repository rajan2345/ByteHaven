package tests

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"backend/internal/api"
	// "backend/internal/db"
	"backend/internal/services"
)

func TestAdminListUsers(t *testing.T) {
	_, admin, dbConn := SetupTest(t)
	admin.IsAdmin = true
	admin.Email = "admin_list@test.com"
	admin.CreatedAt = time.Now()
	dbConn.Save(admin)

	svc := services.NewAdminService(dbConn, nil)
	handler := api.NewAdminHandler(svc)

	req := httptest.NewRequest("GET", "/admin/users", nil)
	req = WithAuthUser(req, admin) // attach admin to context
	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d %s", rr.Code, rr.Body.String())
	}

	var users []services.SafeUser
	if err := json.Unmarshal(rr.Body.Bytes(), &users); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if len(users) == 0 {
		t.Fatalf("expected at least 1 user")
	}
	if users[0].Username == "" {
		t.Errorf("expected username in SafeUser")
	}
	if users[0].ID == admin.ID && users[0].IsAdmin != true {
		t.Errorf("expected admin user to be marked IsAdmin")
	}
}
