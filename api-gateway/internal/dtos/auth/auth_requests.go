package authdto

type LoginUserRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type GetOtpRequest struct {
	Email          string `json:"email" binding:"required,email"`
	RecaptchaToken string `json:"recaptcha_token" binding:"required"`
}