package api

import (
	"encoding/json"
	"net/http"

	// "balkanid-capstone/backend/internal/db"
	"backend/internal/middleware"
	"backend/internal/services"

	"github.com/google/uuid"
)

// NewFilesHandler dispatches file-related requests based on the HTTP method.
func NewFilesHandler(fs *services.FileService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			ListUserFiles(w, r)
		case http.MethodDelete:
			NewDeleteFileHandler(fs)(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}
}

// List user files
// GET `/files`
func ListUserFiles(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUser(r.Context())
	if user == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	files, err := services.ListUserFiles(user.ID)
	if err != nil {
		http.Error(w, "Error fetching files", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(files)
}

// DELETE /files/:id -> delete a file reference
// DELETE /files/:id -> delete a file reference
func NewDeleteFileHandler(fs *services.FileService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := middleware.GetUser(r.Context())
		if user == nil {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		fileIDstr := r.URL.Query().Get("id")
		if fileIDstr == "" {
			http.Error(w, "Missing file ID", http.StatusBadRequest)
			return
		}
		fileID, err := uuid.Parse(fileIDstr)
		if err != nil {
			http.Error(w, "Invalid file ID", http.StatusBadRequest)
			return
		}

		err = fs.DeleteUserFile(user.ID, fileID) // ✅ call method
		if err != nil {
			http.Error(w, err.Error(), http.StatusForbidden)
			return
		}

		w.WriteHeader(http.StatusOK)
		w.Write([]byte("File deleted successfully"))
	}
}
