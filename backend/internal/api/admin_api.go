package api

import (
	"encoding/json"
	"net/http"

	"backend/internal/middleware"
	"backend/internal/services"
)

// NewAdminHandler returns an http.Handler handling /admin/... endpoints.
// NOTE: this handler expects to be mounted with something like
//
//	r.PathPrefix("/admin/").Handler(mwChain(api.NewAdminHandler(adminSvc)))
//
// so we strip the "/admin" prefix here and register sub-paths on the internal mux.
func NewAdminHandler(svc *services.AdminService) http.Handler {
	mux := http.NewServeMux()

	// GET  /admin/users       -> list users
	mux.Handle("/users", middleware.AdminOnly(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		users, err := svc.ListUsers()
		if err != nil {
			http.Error(w, "failed to fetch users", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(users)
	})))

	// DELETE /admin/users/delete?id=UUID -> delete user (admin only)
	mux.Handle("/users/delete", middleware.AdminOnly(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		userID := r.URL.Query().Get("id")
		if userID == "" {
			http.Error(w, "missing user id", http.StatusBadRequest)
			return
		}
		if err := svc.DeleteUser(userID); err != nil {
			http.Error(w, "failed to delete user: "+err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("user deleted"))
	})))

	// GET /admin/stats -> system storage stats
	mux.Handle("/stats", middleware.AdminOnly(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		stats, err := svc.GetSystemStats()
		if err != nil {
			http.Error(w, "failed to fetch stats", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(stats)
	})))

	// strip the /api/admin prefix so mux sees "/users", "/stats", etc.
	return http.StripPrefix("/api/admin", mux)
}
