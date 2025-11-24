package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"backend/internal/api"
	"backend/internal/middleware"
	"backend/internal/services"

	"github.com/gorilla/mux"
)

func TestAuthFlow(t *testing.T) {
	_, _, dbConn := SetupTest(t)

	secret := "test-secret"
	authSvc := services.NewAuthService(dbConn, secret)
	statsSvc := services.NewStatsService(dbConn)

	// Router with /auth and /stats
	r := mux.NewRouter()
	api.AddAuthRoutes(r, authSvc)

	protected := r.PathPrefix("/").Subrouter()
	protected.Use(middleware.AuthMiddleware(middleware.AuthOptions{
		JWTSecret: secret,
		DB:        dbConn,
	}))
	protected.Handle("/stats", api.NewStatsHandler(statsSvc)).Methods("GET")

	// --- 1. Register ---
	username := "testuser_" + time.Now().Format("150405.000")
	email := "user_" + time.Now().Format("150405.000") + "@example.com"
	reqBody, _ := json.Marshal(map[string]string{
		"username": username,
		"password": "password123",
		"email":    email,
	})
	req := httptest.NewRequest("POST", "/auth/register", bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)
	if rr.Code != http.StatusCreated {
		t.Fatalf("register failed: %d %s", rr.Code, rr.Body.String())
	}

	// --- 2. Login ---
	loginBody, _ := json.Marshal(map[string]string{
		"username": username,
		"password": "password123",
	})
	loginReq := httptest.NewRequest("POST", "/auth/login", bytes.NewReader(loginBody))
	loginReq.Header.Set("Content-Type", "application/json")
	rr2 := httptest.NewRecorder()
	r.ServeHTTP(rr2, loginReq)
	if rr2.Code != http.StatusOK {
		t.Fatalf("login failed: %d %s", rr2.Code, rr2.Body.String())
	}

	var loginResp map[string]string
	if err := json.Unmarshal(rr2.Body.Bytes(), &loginResp); err != nil {
		t.Fatalf("invalid login response: %v", err)
	}
	token := loginResp["token"]
	if token == "" {
		t.Fatalf("expected token, got none")
	}
	t.Logf("Got JWT token: %s...", token[:20])

	// --- 3a. Access /stats WITHOUT token (should fail) ---
	statsReq1 := httptest.NewRequest("GET", "/stats", nil)
	rr3 := httptest.NewRecorder()
	r.ServeHTTP(rr3, statsReq1)
	if rr3.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without token, got %d", rr3.Code)
	}

	// --- 3b. Access /stats WITH token (should succeed) ---
	statsReq2 := httptest.NewRequest("GET", "/stats", nil)
	statsReq2.Header.Set("Authorization", "Bearer "+token)
	rr4 := httptest.NewRecorder()
	r.ServeHTTP(rr4, statsReq2)
	if rr4.Code != http.StatusOK {
		t.Fatalf("expected 200 with token, got %d %s", rr4.Code, rr4.Body.String())
	}
	t.Logf("Stats response: %s", rr4.Body.String())
}
