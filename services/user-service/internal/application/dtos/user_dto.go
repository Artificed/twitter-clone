package dtos

import (
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/models"
	"github.com/google/uuid"
)

type UserFollowDto struct {
	UserID          string `json:"user_id"`
	Name            string `json:"name"`
	Username        string `json:"username"`
	IsVerified      bool   `json:"is_verified"`
	ProfileImageUrl string `json:"profile_image_url"`
	FollowerCount   int    `json:"follower_count"`
}

type UserWithFollowerCount struct {
	models.User
	FollowerCount int `gorm:"column:follower_count"`
}

type UserSummary struct {
	ID              uuid.UUID `json:"id"`
	Name            string    `json:"name"`
	Username        string    `json:"username"`
	Email           string    `json:"email"`
	ProfileImageURL string    `json:"profile_image_url"`
	IsVerified      bool      `json:"is_verified"`
}

type UserDetails struct {
	ID                     uuid.UUID `json:"id"`
	Name                   string    `json:"name"`
	Username               string    `json:"username"`
	Email                  string    `json:"email"`
	ProfileImageURL        string    `json:"profile_image_url"`
	IsVerified             bool      `json:"is_verified"`
	IsBanned               bool      `json:"is_banned"`
	SubscribedToNewsletter bool      `json:"subscribed_to_newsletter"`
}

type UpdateUserBanRequest struct {
	ID       uuid.UUID `json:"id"`
	IsBanned bool      `json:"is_banned"`
}

type UpdateUserBanResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}
