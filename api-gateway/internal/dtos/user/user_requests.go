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

type UpdateUserRequest struct {
	Name                   *string               `form:"name"`
	Username               *string               `form:"username"`
	Email                  *string               `form:"email"`
	Password               *string               `form:"password"`
	Gender                 *string               `form:"gender"`
	ProfileImage           *multipart.FileHeader `form:"profile_image"`
	BannerImage            *multipart.FileHeader `form:"banner_image"`
	DateOfBirth            *string               `form:"date_of_birth"`
	Bio                    *string               `form:"bio"`
	IsPrivate              *bool                 `form:"is_private"`
	SubscribedToNewsletter *bool                 `form:"subscribed_to_newsletter"`

	ParsedDateOfBirth *time.Time
}

func ParseUpdateUserRequest(c *gin.Context) (*UpdateUserRequest, error) {
	var req UpdateUserRequest
	if err := c.ShouldBind(&req); err != nil {
		return nil, err
	}

	profileImg, _ := c.FormFile("profile_image")
	req.ProfileImage = profileImg

	bannerImg, _ := c.FormFile("banner_image")
	req.BannerImage = bannerImg

	if req.DateOfBirth != nil && *req.DateOfBirth != "" {
		dob, err := time.Parse("2006-01-02", *req.DateOfBirth)
		if err != nil {
			return nil, errors.New("invalid date_of_birth format, please use YYYY-MM-DD")
		}
		req.ParsedDateOfBirth = &dob
	}

	return &req, nil
}

type UpdateUserPinnedItemRequest struct {
	ItemID string `json:"item_id"`
}
type ReportUserRequest struct {
	Reason string `json:"reason" binding:"required"`
}

type CreatePremiumRequestRequest struct {
	IdentityCardNumber int                   `form:"identity_card_number" binding:"required"`
	Reason             string                `form:"reason" binding:"required"`
	FaceImage          *multipart.FileHeader `form:"face_image" binding:"required"`
}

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

type VerifyEmailRequest struct {
	Email string `form:"email" binding:"required,email"`
}

type VerifySecurityAnswerRequestDTO struct {
	Email  string `json:"email" binding:"required,email"`
	Answer string `json:"answer" binding:"required"`
}

type UpdatePasswordRequest struct {
	Email       string `json:"email" binding:"required,email"`
	NewPassword string `json:"new_password" binding:"required"`
}

type GetAllUserDetailsRequest struct {
}

type UpdateUserBanRequestDTO struct {
	IsBanned bool `json:"is_banned"`
}

type ApprovePremiumRequestRequest struct {
	RequestID string `json:"request_id" binding:"required"`
}

type RejectPremiumRequestRequest struct {
	RequestID string `json:"request_id" binding:"required"`
}