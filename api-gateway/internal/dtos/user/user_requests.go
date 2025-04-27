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
	Name                 string                `form:"name" binding:"required"`
	Username             string                `form:"username" binding:"required"`
	Email                string                `form:"email" binding:"required,email"`
	Password             string                `form:"password" binding:"required"`
	ConfirmPassword      string                `form:"confirm_password" binding:"required,eqfield=Password"`
	Gender               string                `form:"gender"`
	ProfileImage         *multipart.FileHeader `form:"profile_image"`
	BannerImage          *multipart.FileHeader `form:"banner_image"`
	DateOfBirth          time.Time             `form:"date_of_birth" time_format:"2006-01-02"`
	SecurityQuestionData []SecurityQuestionData
}

// Helper function to parse security questions from form
func ParseRegisterUserRequest(c *gin.Context) (*RegisterUserRequest, error) {
	var req RegisterUserRequest
	// Bind the basic fields
	if err := c.ShouldBind(&req); err != nil {
		return nil, err
	}
	// Parse the security_question_data field as JSON array
	securityQuestionsStr := c.PostForm("security_question_data")
	if securityQuestionsStr != "" {
		var sqs []SecurityQuestionData
		if err := json.Unmarshal([]byte(securityQuestionsStr), &sqs); err != nil {
			return nil, err
		}
		req.SecurityQuestionData = sqs
	}
	return &req, nil
}
