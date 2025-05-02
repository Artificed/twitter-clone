package dtos

import "github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/models"

type UserFollowDto struct {
	UserID        string `json:"user_id"`
	Username      string `json:"username"`
	ProfileImageUrl  string `json:"profile_image_img"`
	FollowerCount int    `json:"follower_count"`
}

type UserWithFollowerCount struct {
	models.User    
	FollowerCount int `gorm:"column:follower_count"` 
}
