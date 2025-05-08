package dtos

import (
	"time"

	"github.com/google/uuid"
)

type CommunityDTO struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	LogoURL     string    `json:"logo_url"`
	BannerURL   string    `json:"banner_url"`
	Rules       string    `json:"rules"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type UserSummaryDTO struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Username        string `json:"username"`
	Email           string `json:"email"`
	ProfileImageURL string `json:"profile_image_url"`
	IsVerified      bool   `json:"is_verified"`
}

type JoinRequestDTO struct {
	ID          string          `json:"id"`
	Community   *CommunityDTO   `json:"community"`
	UserSummary *UserSummaryDTO `json:"user_summary"`
}
