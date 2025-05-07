package dtos

import (
	"github.com/Acad600-TPA/WEB-PL-242/services/community-service/internal/models"
	"github.com/google/uuid"
)

// CommunityPreviewDTO holds the essential details of a community including its categories.
type CommunityPreviewDTO struct {
	ID          uuid.UUID                   `json:"id"`
	Name        string                      `json:"name"`
	Description string                      `json:"description"`
	LogoURL     string                      `json:"logo_url"`
	Categories  []*models.CommunityCategory `json:"categories"`
}
