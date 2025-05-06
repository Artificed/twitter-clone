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

// --- Responses for Settings/Toggles ---

// UserSettingsDTO mirrors pb.UserSettings
type UserSettingsDTO struct {
	IsPrivate         bool   `json:"is_private"`
	DisplayFontSize   string `json:"display_font_size"`
	DisplayFontColor  string `json:"display_font_color"`
	IsActive          bool   `json:"is_active"`
	NotifyOnLike      bool   `json:"notify_on_like"`
	NotifyOnRepost    bool   `json:"notify_on_repost"`
	NotifyOnFollow    bool   `json:"notify_on_follow"`
	NotifyOnMention   bool   `json:"notify_on_mention"`
	NotifyOnCommunity bool   `json:"notify_on_community"`
}

// GetUserSettingsResponse wraps the UserSettingsDTO
type GetUserSettingsResponse struct {
	Settings UserSettingsDTO `json:"settings"`
}

// ToggleResponse is a generic response for toggle operations
type ToggleResponse struct {
	IsEnabled bool `json:"is_enabled"` // Use IsEnabled for notification toggles
}

// ToggleAccountActivationResponse defines the response for toggling account activation
type ToggleAccountActivationResponse struct {
	IsActive bool `json:"is_active"`
}

// ToggleAccountPrivacyResponse defines the response for toggling account privacy
type ToggleAccountPrivacyResponse struct {
	IsPrivate bool `json:"is_private"`
}

// Specific toggle responses can alias the generic one if preferred,
// or be defined explicitly if they might diverge later.
// Using explicit types for clarity:

type ToggleNotifyOnLikeResponse struct {
	IsEnabled bool `json:"is_enabled"`
}

type ToggleNotifyOnRepostResponse struct {
	IsEnabled bool `json:"is_enabled"`
}

type ToggleNotifyOnFollowResponse struct {
	IsEnabled bool `json:"is_enabled"`
}

type ToggleNotifyOnMentionResponse struct {
	IsEnabled bool `json:"is_enabled"`
}

type ToggleNotifyOnCommunityResponse struct {
	IsEnabled bool `json:"is_enabled"`
}

// --- Premium Request DTOs ---

// PremiumRequestInfoDTO mirrors userProto.PremiumRequestInfo for API gateway responses.
type PremiumRequestInfoDTO struct {
	ID                 string     `json:"id"`
	UserID             string     `json:"user_id"`
	IdentityCardNumber int32      `json:"identity_card_number"`
	Reason             string     `json:"reason"`
	FaceImageURL       string     `json:"face_image_url"`
	Status             string     `json:"status"`               // e.g., "Pending", "Approved", "Rejected"
	ApproveAt          *time.Time `json:"approve_at,omitempty"` // Pointer to allow null
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

// CreatePremiumRequestResponseDTO defines the response after creating a premium request.
type CreatePremiumRequestResponseDTO struct {
	PremiumRequest PremiumRequestInfoDTO `json:"premium_request"`
}

// GetPremiumRequestByIDResponseDTO defines the response for fetching a single premium request.
type GetPremiumRequestByIDResponseDTO struct {
	PremiumRequest PremiumRequestInfoDTO `json:"premium_request"`
}

// GetPremiumRequestsResponseDTO defines the response for lists of premium requests.
type GetPremiumRequestsResponseDTO struct {
	PremiumRequests []*PremiumRequestInfoDTO `json:"premium_requests"`
}

// ApprovePremiumRequestResponseDTO defines the response after approving a premium request.
type ApprovePremiumRequestResponseDTO struct {
	PremiumRequest PremiumRequestInfoDTO `json:"premium_request"`
}

// RejectPremiumRequestResponseDTO defines the response after rejecting a premium request.
type RejectPremiumRequestResponseDTO struct {
	PremiumRequest PremiumRequestInfoDTO `json:"premium_request"`
}

type GetBlockedUserSummariesResponseDTO struct {
	BlockedUsers []*UserSummaryDTO `json:"blocked_users"`
}

// SecurityQuestionDTO mirrors the structure of userpb.SecurityQuestion for API responses.
type SecurityQuestionDTO struct {
	ID       string `json:"id"`
	UserID   string `json:"user_id"`
	Question string `json:"question"`
	// Answer is intentionally omitted for security reasons in GET responses.
	// Answer    string    `json:"answer"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// GetSecurityQuestionByUserIdResponseDTO defines the response for fetching a user's security question.
type GetSecurityQuestionByUserIdResponseDTO struct {
	SecurityQuestion SecurityQuestionDTO `json:"security_question"`
}

// VerifyEmailResponse defines the structure for the response when verifying an email.
type VerifyEmailResponse struct {
	Exists  bool   `json:"exists"`
	Message string `json:"message"`
}

// VerifySecurityAnswerResponseDTO defines the response for verifying a security answer.
type VerifySecurityAnswerResponseDTO struct {
	Verified bool   `json:"verified"`
	Message  string `json:"message"`
}
