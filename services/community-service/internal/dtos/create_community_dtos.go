package dtos

import (
	"time"

	"github.com/Acad600-TPA/WEB-PL-242/services/community-service/internal/models"
	"github.com/google/uuid"
)

type CategoryDTO struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type CreateCommunityProposalDTO struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	LogoURL     string   `json:"logo_url"`
	BannerURL   string   `json:"banner_url"`
	Rules       string   `json:"rules"`
	CategoryIDs []string `json:"category_ids"`
}

type CommunityProposalDTO struct {
	ID          uuid.UUID                      `json:"id"`
	Name        string                         `json:"name"`
	Description string                         `json:"description"`
	LogoURL     string                         `json:"logo_url"`
	BannerURL   string                         `json:"banner_url"`
	Rules       string                         `json:"rules"`
	Status      models.CommunityProposalStatus `json:"status"`
	Categories  []*CategoryDTO                 `json:"categories"`
	CreatedAt   time.Time                      `json:"created_at"`
	UpdatedAt   time.Time                      `json:"updated_at"`
}
