package userdto

import (
	"mime/multipart"
	"time"
)

type RegisterUserRequest struct {
	Name            string                `form:"name" binding:"required"`
	Username        string                `form:"username" binding:"required"`
	Email           string                `form:"email" binding:"required,email"`
	Password        string                `form:"password" binding:"required"`
	ConfirmPassword string                `form:"confirm_password" binding:"required,eqfield=Password"`
	Gender          string                `form:"gender"`
	ProfileImage    *multipart.FileHeader `form:"profile_image"`
	BannerImage     *multipart.FileHeader `form:"banner_image"`
	DateOfBirth     time.Time             `form:"date_of_birth" time_format:"2006-01-02"`
}
