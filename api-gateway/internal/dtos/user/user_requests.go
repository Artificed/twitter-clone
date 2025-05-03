package userdto

import (
	"encoding/json"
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