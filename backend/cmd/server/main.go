package main

import (
	"fmt"
	"log"
	"net/http"

	"backend/internal/api"
	"backend/internal/config"
	"backend/internal/db"
	"backend/internal/middleware"
	"backend/internal/services"
	"backend/internal/storage"

	"github.com/gorilla/mux"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// corsMiddleware adds CORS headers to responses.
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:3000") // Or a more restrictive origin
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, PATCH, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func main() {
	// === Load Config ===
	cfg := config.Load()

	// === Setup Database ===
	dbConn, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	// AutoMigrate models (alternative: run raw migrations)
	if err := dbConn.AutoMigrate(&db.User{}, &db.File{}, &db.UserFile{}, &db.Share{}); err != nil {
		log.Fatalf("failed to migrate DB: %v", err)
	}
	db.DB = dbConn // make global ref available

	// === Setup MinIO Storage ===
	minioClient, err := storage.NewMinioClient(
		cfg.MinioEndpoint,
		cfg.MinioAccessKey,
		cfg.MinioSecretKey,
		"files",
		cfg.MinioUseSSL,
	)
	if err != nil {
		log.Fatalf("failed to init MinIO: %v", err)
	}

	// === Setup Services ===
	authService := services.NewAuthService(dbConn, cfg.JWTSecret)
	fileService := services.NewFileService(dbConn, minioClient)
	adminService := services.NewAdminService(dbConn, minioClient)
	shareService := services.NewShareService(dbConn)
	searchService := services.NewSearchService(dbConn)
	statsService := services.NewStatsService(dbConn)

	// === Setup Router ===
	r := mux.NewRouter()
	authMw := middleware.AuthMiddleware(middleware.AuthOptions{
		JWTSecret: cfg.JWTSecret,
		DB:        dbConn,
	})
	quotaMw := middleware.QuotaMiddleware(dbConn)

	//Rate limiter instance
	rl := middleware.NewRateLimiter(2, 1) // new ratelimiter instance
	rateLimitMw := middleware.RateLimitMiddleware(rl)

	// Create a subrouter for authenticated routes
	apiRouter := r.PathPrefix("/api").Subrouter() // All API routes will be under /api
	apiRouter.Use(rateLimitMw)                    // Apply global middleware first

	// Public auth routes (under /api but without auth middleware)
	api.AddAuthRoutes(apiRouter.PathPrefix("/auth").Subrouter(), authService)

	// Admin routes need special handling due to http.StripPrefix
	// We must manually wrap it with the auth middleware first.
	r.PathPrefix("/api/admin").Handler(rateLimitMw(authMw(api.NewAdminHandler(adminService))))

	// Public route for getting a single share by ID
	apiRouter.HandleFunc("/shares", api.NewGetShareHandler(shareService)).
		Methods("GET").
		Queries("id", "{id}")

	// === Protected API Routes ===
	// Create a new subrouter for all routes that require authentication.
	protectedRouter := apiRouter.PathPrefix("/").Subrouter()
	protectedRouter.Use(authMw, quotaMw)

	// Upload
	protectedRouter.Handle("/upload", api.NewUploadHandler(fileService)).Methods("POST")

	// Files
	protectedRouter.Handle("/files", api.NewFilesHandler(fileService)).Methods("GET", "DELETE")

	// Protected share routes (list, create, delete)
	protectedRouter.Handle("/shares", api.NewShareHandler(shareService)).Methods("POST", "GET", "DELETE")

	// Search
	protectedRouter.Handle("/search", api.NewSearchHandler(searchService)).Methods("GET")

	// Filter
	protectedRouter.Handle("/filter", api.NewFilterHandler(searchService)).Methods("GET")

	// Stats
	protectedRouter.Handle("/stats", api.NewStatsHandler(statsService)).Methods("GET")

	// // Health check
	// r.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
	// 	w.Write([]byte("ok"))
	// }).Methods("GET")

	// Health check (standardized API endpoint)
	r.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status": "OK"}`))
	}).Methods("GET")

	// === Start Server ===
	addr := ":" + cfg.Port
	fmt.Printf("Server running on %s\n", addr)
	if err := http.ListenAndServe(addr, corsMiddleware(r)); err != nil {
		log.Fatal(err)
	}
}
