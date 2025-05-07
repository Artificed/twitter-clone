package dtos

import (
	"time"

	"github.com/Acad600-TPA/WEB-PL-242/services/community-service/internal/models"
	"github.com/google/uuid"
)

type CommunityPreviewDTO struct {
	ID          uuid.UUID                   `json:"id"`
	Name        string                      `json:"name"`
	Description string                      `json:"description"`
	LogoURL     string                      `json:"logo_url"`
	Categories  []*models.CommunityCategory `json:"categories"`
}

type CommunityDetailsDTO struct {
	ID          uuid.UUID                  `json:"id"`
	Name        string                     `json:"name"`
	Description string                     `json:"description"`
	LogoURL     string                     `json:"logo_url"`
	BannerURL   string                     `json:"banner_url"`
	Rules       string                     `json:"rules"`
	CreatedAt   time.Time                  `json:"created_at"`
	UpdatedAt   time.Time                  `json:"updated_at"`
	Categories  []*models.CommunityCategory `json:"categories"`
	MemberCount int64                      `json:"member_count"`
}