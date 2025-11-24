package api

import (
	"encoding/json"

	"backend/internal/db"
	"backend/internal/middleware"
	"backend/internal/services"
	"backend/internal/types"

	"net/http"

	"github.com/google/uuid"
)

type CreateShareRequest struct {
	FileID     string  `json:"file_id"`
	IsPublic   bool    `json:"is_public"`
	SharedWith *string `json:"shared_with,omitempty"`
}

// NewShareHandler dispatches share-related requests based on the HTTP method.
func NewShareHandler(svc *services.ShareService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			createShareHandler(svc, w, r)
		case http.MethodGet:
			// A GET to /shares could be a list or a specific item
			if r.URL.Query().Get("id") != "" {
				NewGetShareHandler(svc)(w, r)
			} else {
				listSharesHandler(svc, w, r)
			}
		case http.MethodDelete:
			deleteShareHandler(svc, w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}
}

func createShareHandler(svc *services.ShareService, w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUser(r.Context())
	if user == nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var req CreateShareRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	fileID, err := uuid.Parse(req.FileID)
	if err != nil {
		http.Error(w, "invalid file ID", http.StatusBadRequest)
		return
	}

	share, err := svc.CreateShare(user.ID, fileID, req.IsPublic, req.SharedWith)
	if err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}

	// Find the UserFile to get the correct filename for the response
	var userFile db.UserFile
	db.DB.Where("user_id = ? AND file_id = ?", user.ID, fileID).First(&userFile)
	fileName := share.File.ObjectName // Fallback to object name
	if userFile.FileName != "" {
		fileName = userFile.FileName
	}

	w.Header().Set("Content-Type", "application/json")
	// Transform to the lean response type for consistency with the list endpoint
	response := types.ShareResponse{
		ID:         share.ID,
		FileID:     share.FileID,
		FileName:   fileName,
		IsPublic:   share.IsPublic,
		SharedWith: share.SharedWith,
		Downloads:  share.Downloads,
		CreatedAt:  share.CreatedAt,
	}
	json.NewEncoder(w).Encode(response)
}

func deleteShareHandler(svc *services.ShareService, w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUser(r.Context())
	if user == nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	shareIDstr := r.URL.Query().Get("id")
	if shareIDstr == "" {
		http.Error(w, "missing share id", http.StatusBadRequest)
		return
	}

	shareID, err := uuid.Parse(shareIDstr)
	if err != nil {
		http.Error(w, "invalid share id", http.StatusBadRequest)
		return
	}

	if err := svc.DeleteShare(user.ID, shareID); err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Share deleted successfully"))
}

func listSharesHandler(svc *services.ShareService, w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUser(r.Context())
	if user == nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	shares, err := svc.ListUserShares(user.ID)
	if err != nil {
		http.Error(w, "failed to list shares", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	// The service now returns the lean response directly, so we can just encode it.
	json.NewEncoder(w).Encode(shares)
}

// NewGetShareHandler returns a handler for fetching a single share. This is intended to be a public endpoint.
func NewGetShareHandler(svc *services.ShareService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		shareIDstr := r.URL.Query().Get("id")
		shareID, err := uuid.Parse(shareIDstr)
		if err != nil {
			http.Error(w, "invalid share id", http.StatusBadRequest)
			return
		}

		share, err := svc.GetShare(shareID)
		if err != nil {
			http.Error(w, "share not found", http.StatusNotFound)
			return
		}

		// Increment download counter for public files
		if share.IsPublic {
			_ = svc.IncrementDownloads(share.ID)
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(share)
	}
}
