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

// GetUserProfileResponse mirrors the structure of userProto.GetUserProfileResponse
// but uses JSON tags and standard Go types.
type GetUserProfileResponse struct {
	ID              string    `json:"id"`
	Name            string    `json:"name"`
	Username        string    `json:"username"`
	Bio             string    `json:"bio,omitempty"`
	ProfileImageURL string    `json:"profile_image_url"`
	BannerImageURL  string    `json:"banner_image_url"`
	IsVerified      bool      `json:"is_verified"`
	JoinedAt        time.Time `json:"joined_at"`
	FollowingCount  int64     `json:"following_count"`
	FollowersCount  int64     `json:"followers_count"`
	IsPrivate       bool      `json:"is_private"`

	PinnedThreadID *string `json:"pinned_thread_id"`
	PinnedReplyID  *string `json:"pinned_reply_id"`

	// Viewer-specific fields (pointers to include presence information)
	IsFollowing      *bool `json:"is_following"`
	IsBlocked        *bool `json:"is_blocked"`
	IsBlockingViewer *bool `json:"is_blocking_viewer"`

	// Fields typically only shown for Own Profile, but included here.
	// They will be null if not provided by the service (e.g., for other users).
	Email                  *string    `json:"email"`
	DateOfBirth            *time.Time `json:"date_of_birth"`
	Gender                 *string    `json:"gender"`
	SubscribedToNewsletter *bool      `json:"subscribed_to_newsletter"`
}

// UpdateUserPinnedItemResponse defines the structure for the response
// after successfully pinning or unpinning an item.
type UpdateUserPinnedItemResponse struct {
	Message string `json:"message"`
}

// ToggleFollowResponse defines the structure for the response after toggling follow status.
type ToggleFollowResponse struct {
	IsFollowing bool `json:"is_following"`
}

// ToggleBlockResponse defines the structure for the response after toggling block status.
type ToggleBlockResponse struct {
	IsBlocking bool `json:"is_blocking"`
}

// ReportUserResponse defines the structure for the response after reporting a user.
type ReportUserResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"` // Optional message
}

type UserSummaryDTO struct {
	UserID          string `json:"user_id"`
	Name            string `json:"name"`
	Username        string `json:"username"`
	IsVerified      bool   `json:"is_verified"`
	ProfileImageURL string `json:"profile_image_url"`
}

type GetAllUsersResponse struct {
	Users []*UserSummaryDTO `json:"users"`
}
