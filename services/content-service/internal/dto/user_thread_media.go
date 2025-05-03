package dto

import "github.com/google/uuid"

type UserThreadMediaDTO struct {
	ThreadID  uuid.UUID `json:"thread_id"`
	UserID    uuid.UUID `json:"user_id"`
	MediaType string    `json:"media_type"`
	MediaURL  string    `json:"media_url"`
}
