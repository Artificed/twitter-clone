package userdto

import "time"

type FindUserByUsernameResponse struct {
	ID       string `json:"id" gorm:"primary_key;"`
	Username string `json:"username"`
	Password string `json:"password"`
}

type FindUserByIdResponse struct {
	ID       string `json:"id" gorm:"primary_key;"`
	Username string `json:"username"`
	Password string `json:"password"`
}

type RegisterUserResponse struct {
	ID                     string    `json:"id"`
	Name                   string    `json:"name"`
	Username               string    `json:"username"`
	Email                  string    `json:"email"`
	Gender                 string    `json:"gender"`
	ProfileImageUrl        string    `json:"profile_image_url"`
	BannerImageUrl         string    `json:"banner_image_url"`
	DateOfBirth            time.Time `json:"date_of_birth"`
	Bio                    string    `json:"bio"`
	IsAdmin                bool      `json:"is_admin"`
	IsVerified             bool      `json:"is_verified"`
	IsActive               bool      `json:"is_active"`
	IsBanned               bool      `json:"is_banned"`
	IsPrivate              bool      `json:"is_private"`
	PinnedThreadID         string    `json:"pinned_thread_id"`
	PinnedReplyID          string    `json:"pinned_reply_id"`
	CreatedAt              time.Time `json:"created_at"`
	UpdatedAt              time.Time `json:"updated_at"`
	LastLoginAt            time.Time `json:"last_login_at"`
	SubscribedToNewsletter bool      `json:"subscribed_to_newsletter"`
}

type SuggestedUserDTO struct {
	UserID          string `json:"user_id"`
	Name            string `json:"name"` 
	Username        string `json:"username"`
	IsVerified      bool   `json:"is_verified"` 
	ProfileImageURL string `json:"profile_image_url"`
	FollowerCount   int32  `json:"follower_count"`
}

type GetSuggestedUsersResponseDTO struct {
	SuggestedUsers []*SuggestedUserDTO `json:"suggested_users"`
}
