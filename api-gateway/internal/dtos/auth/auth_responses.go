package authdto

type LoginUserResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

type RefreshTokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

type GetOtpResponse struct {
	Success bool `json:"success"`
}

type UserProfileResponse struct {
    Name            string `json:"name"`
    Username        string `json:"username"`
    ProfileImageUrl string `json:"profile_image_url"`
}