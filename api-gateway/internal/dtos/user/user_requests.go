package userdto

import (
	"encoding/json"
	"errors"
	"mime/multipart"
	"time"

	"github.com/gin-gonic/gin"
)

type SecurityQuestionData struct {
	Question string `form:"question" binding:"required"`
	Answer   string `form:"answer" binding:"required"`
}

type RegisterUserRequest struct {
	Name                   string                `form:"name" binding:"required"`
	Username               string                `form:"username" binding:"required"`
	Email                  string                `form:"email" binding:"required,email"`
	Password               string                `form:"password" binding:"required"`
	ConfirmPassword        string                `form:"confirm_password" binding:"required,eqfield=Password"`
	Gender                 string                `form:"gender"`
	ProfileImage           *multipart.FileHeader `form:"profile_image"`
	BannerImage            *multipart.FileHeader `form:"banner_image"`
	DateOfBirth            time.Time             `form:"date_of_birth" time_format:"2006-01-02"`
	SecurityQuestionData   []SecurityQuestionData
	SubscribedToNewsletter bool   `form:"subscribed_to_newsletter"`
	VerificationCode       string `form:"verification_code" binding:"required"`
}

func ParseRegisterUserRequest(c *gin.Context) (*RegisterUserRequest, error) {
	var req RegisterUserRequest
	if err := c.ShouldBind(&req); err != nil {
		return nil, err
	}
	securityQuestionsStr := c.PostForm("security_question_data")
	if securityQuestionsStr != "" {
		var sqs []SecurityQuestionData
		if err := json.Unmarshal([]byte(securityQuestionsStr), &sqs); err != nil {
			return nil, err
		}
		req.SecurityQuestionData = sqs
	}

	subNewsletter := c.PostForm("subscribed_to_newsletter")
	if subNewsletter == "true" || subNewsletter == "1" || subNewsletter == "yes" {
		req.SubscribedToNewsletter = true
	} else {
		req.SubscribedToNewsletter = false
	}
	return &req, nil
}

type GetSuggestedUsersRequest struct {
	Limit int32 `json:"limit"`
}

type GetUserProfileRequest struct {
	ProfileUserID string `uri:"user_id" binding:"required,uuid"`
}

// UpdateUserRequest defines the structure for parsing the update user request form data.
type UpdateUserRequest struct {
	Name                   *string               `form:"name"`
	Username               *string               `form:"username"`
	Email                  *string               `form:"email"`
	Password               *string               `form:"password"` // New password
	Gender                 *string               `form:"gender"`
	ProfileImage           *multipart.FileHeader `form:"profile_image"`
	BannerImage            *multipart.FileHeader `form:"banner_image"`
	DateOfBirth            *string               `form:"date_of_birth"` // String to parse date
	Bio                    *string               `form:"bio"`
	IsPrivate              *bool                 `form:"is_private"`
	SubscribedToNewsletter *bool                 `form:"subscribed_to_newsletter"`

	// Parsed fields (not directly from form)
	ParsedDateOfBirth *time.Time
}

// ParseUpdateUserRequest parses the multipart form data for updating a user.
func ParseUpdateUserRequest(c *gin.Context) (*UpdateUserRequest, error) {
	var req UpdateUserRequest
	if err := c.ShouldBind(&req); err != nil {
		return nil, err
	}

	// Handle file uploads explicitly
	profileImg, _ := c.FormFile("profile_image")
	req.ProfileImage = profileImg

	bannerImg, _ := c.FormFile("banner_image")
	req.BannerImage = bannerImg

	// Parse DateOfBirth if provided
	if req.DateOfBirth != nil && *req.DateOfBirth != "" {
		dob, err := time.Parse("2006-01-02", *req.DateOfBirth) // Assuming YYYY-MM-DD format
		if err != nil {
			return nil, errors.New("invalid date_of_birth format, please use YYYY-MM-DD")
		}
		req.ParsedDateOfBirth = &dob
	}

	return &req, nil
}

// UpdateUserPinnedItemRequest defines the structure for the request body
// when pinning or unpinning an item (thread or reply) to a user's profile.
type UpdateUserPinnedItemRequest struct {
	// ItemID is the ID of the thread or reply to pin.
	// Send an empty string or omit the field to unpin the currently pinned item.
	ItemID string `json:"item_id"` // Allow empty string for unpinning
}

// ToggleFollowRequest - No body needed, IDs typically come from Auth Context and URI param.
// type ToggleFollowRequest struct {}

// ToggleBlockRequest - No body needed, IDs typically come from Auth Context and URI param.
// type ToggleBlockRequest struct {}

// ReportUserRequest defines the structure for the request body when reporting a user.
type ReportUserRequest struct {
	Reason string `json:"reason" binding:"required"`
}

// --- Premium Request DTOs ---

// CreatePremiumRequestRequest defines the structure for a user submitting a premium request.
type CreatePremiumRequestRequest struct {
	IdentityCardNumber int                   `form:"identity_card_number" binding:"required"`
	Reason             string                `form:"reason" binding:"required"`
	FaceImage          *multipart.FileHeader `form:"face_image" binding:"required"`
}

// ParseCreatePremiumRequest parses the multipart form data for creating a premium request.
func ParseCreatePremiumRequest(c *gin.Context) (*CreatePremiumRequestRequest, error) {
	var req CreatePremiumRequestRequest
	if err := c.ShouldBind(&req); err != nil {
		return nil, err
	}

	faceImage, err := c.FormFile("face_image")
	if err != nil {
		return nil, errors.New("face_image is required")
	}
	req.FaceImage = faceImage

	return &req, nil
}

// Note: For ApprovePremiumRequest and RejectPremiumRequest,
// the premium request ID will typically come from the URL path parameter,
// and the admin's UserID from the auth context (middleware).
// Thus, they might not require a specific request body DTO.
// If a reason for rejection is needed via body, a simple DTO like:
// type RejectPremiumRequestPayload struct {
//   Reason string `json:"reason"`
// }
// could be used. For now, assuming ID from path is sufficient.

// VerifyEmailRequest defines the structure for verifying if an email exists.
// The email is expected as a query parameter.
type VerifyEmailRequest struct {
	Email string `form:"email" binding:"required,email"`
}

// VerifySecurityAnswerRequestDTO defines the structure for verifying a security question answer.
type VerifySecurityAnswerRequestDTO struct {
	Email  string `json:"email" binding:"required,email"`
	Answer string `json:"answer" binding:"required"`
}
