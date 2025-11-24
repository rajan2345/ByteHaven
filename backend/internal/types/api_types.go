package types

import (
	"time"

	"github.com/google/uuid"
)

// ShareResponse is a leaner struct for API responses.
type ShareResponse struct {
	ID         uuid.UUID `json:"id"`
	FileID     uuid.UUID `json:"file_id"`
	FileName   string    `json:"file_name"`
	IsPublic   bool      `json:"is_public"`
	SharedWith *string   `json:"shared_with,omitempty"`
	Downloads  int       `json:"downloads"`
	CreatedAt  time.Time `json:"created_at"`
}
