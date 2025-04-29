package authdto

type GoogleAuthURLRequest struct {
	RedirectURL string `json:"redirect_url"`
}

type GoogleAuthURLResponse struct {
	URL string `json:"url"`
}

type GoogleAuthRequest struct {
	Code string `json:"code"`
}

type GoogleUserInfo struct {
	ID            string `json:"id"`
	Email         string `json:"email"`
	Name          string `json:"name"`
	Picture       string `json:"picture"`
	VerifiedEmail bool   `json:"verified_email"`
}

type GoogleAuthResponse struct {
	AccessToken  string         `json:"access_token"`
	RefreshToken string         `json:"refresh_token"`
	UserInfo     GoogleUserInfo `json:"user_info"`
}
