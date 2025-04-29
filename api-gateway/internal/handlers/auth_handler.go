package handlers

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/Acad600-TPA/WEB-PL-242/api-gateway/config"
	"github.com/Acad600-TPA/WEB-PL-242/api-gateway/internal/client/auth"
	authdto "github.com/Acad600-TPA/WEB-PL-242/api-gateway/internal/dtos/auth"
	pb "github.com/Acad600-TPA/WEB-PL-242/proto/auth"
	"github.com/gin-gonic/gin"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type AuthHandler struct {
	authClient auth.Client
}

func NewAuthHandler(authClient auth.Client) *AuthHandler {
	return &AuthHandler{
		authClient: authClient,
	}
}

// LoginUser godoc
// @Summary Login user
// @Description Authenticate a user and get a JWT token after verifying reCAPTCHA
// @Tags auth
// @Accept json
// @Produce json
// @Param user body authdto.LoginUserRequest true "Login Credentials (Email, Password, Recaptcha Token)" // Updated description
// @Success 200 {object} authdto.LoginUserResponse
// @Failure 400 {object} map[string]string "error": "Invalid request body" or "error": "reCAPTCHA verification failed"
// @Failure 401 {object} map[string]string "error": "Invalid credentials"
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Failure 503 {object} map[string]string "error": "Auth service unavailable"
// @Router /login [post]
func (a *AuthHandler) LoginUser(c *gin.Context) {
	var loginData authdto.LoginUserRequest
	if err := c.BindJSON(&loginData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body: " + err.Error()})
		return
	}

	grpcRequest := &pb.LoginUserRequest{
		Email:          loginData.Email,
		Password:       loginData.Password,
		RecaptchaToken: loginData.RecaptchaToken,
	}

	resp, err := a.authClient.LoginUser(c.Request.Context(), grpcRequest)
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			switch st.Code() {
			case codes.Unauthenticated:
				c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
			case codes.InvalidArgument:
				c.JSON(http.StatusBadRequest, gin.H{"error": "reCAPTCHA verification failed"})
			case codes.Unavailable:
				c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Auth service unavailable"})
			default:
				fmt.Printf("Login failed with unexpected gRPC error: %v\n", err)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
			}
		} else {
			fmt.Printf("Login failed: %v\n", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		}
		return
	}

	// --- BEGIN ADDED LOGGING ---
	log.Printf("[DEBUG] Received gRPC response from auth-service: AccessToken=%s, RefreshToken=%s", resp.AccessToken, resp.RefreshToken)
	// --- END ADDED LOGGING ---

	loginResponse := authdto.LoginUserResponse{
		AccessToken:  resp.AccessToken,
		RefreshToken: resp.RefreshToken,
	}

	// --- BEGIN ADDED LOGGING ---
	log.Printf("[DEBUG] Mapped HTTP response DTO: %+v", loginResponse)
	// --- END ADDED LOGGING ---

	c.JSON(http.StatusOK, loginResponse)
}

// RefreshToken godoc
// @Summary Refresh token
// @Description Refresh access token using a valid refresh token
// @Tags auth
// @Accept json
// @Produce json
// @Param refreshRequest body authdto.RefreshTokenRequest true "Refresh Token"
// @Success 200 {object} authdto.RefreshTokenResponse
// @Failure 400 {object} map[string]string "error": "Invalid request body"
// @Failure 401 {object} map[string]string "error": "Invalid refresh token"
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Failure 503 {object} map[string]string "error": "Auth service unavailable"
// @Router /refresh [post]
func (a *AuthHandler) RefreshToken(c *gin.Context) {
	var refreshData authdto.RefreshTokenRequest
	if err := c.BindJSON(&refreshData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	grpcRequest := &pb.RefreshTokenRequest{
		RefreshToken: refreshData.RefreshToken,
	}

	resp, err := a.authClient.RefreshToken(c.Request.Context(), grpcRequest)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	refreshResponse := authdto.RefreshTokenResponse{
		AccessToken:  resp.AccessToken,
		RefreshToken: resp.RefreshToken,
	}

	c.JSON(http.StatusOK, refreshResponse)
}

// GetOtp godoc
// @Summary Request OTP for registration
// @Description Sends a verification code (OTP) to the user's email after validating reCAPTCHA
// @Tags auth
// @Accept json
// @Produce json
// @Param getOtpRequest body authdto.GetOtpRequest true "Email and reCAPTCHA token"
// @Success 200 {object} authdto.GetOtpResponse
// @Failure 400 {object} map[string]string "error": "Invalid request body"
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Router /get-otp [post]
func (h *AuthHandler) GetOtp(c *gin.Context) {
	var req authdto.GetOtpRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	grpcReq := &pb.GetOtpRequest{
		Email:          req.Email,
		RecaptchaToken: req.RecaptchaToken,
	}

	resp, err := h.authClient.GetOtp(c.Request.Context(), grpcReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, authdto.GetOtpResponse{Success: resp.Success})
}

// GoogleAuthCallback godoc
// @Summary Process Google OAuth callback
// @Description Processes the OAuth callback from Google, exchanging the code for tokens
// @Tags auth
// @Accept json
// @Produce json
// @Param code query string false "Authorization Code (in query param for redirects)"
// @Param authRequest body authdto.GoogleAuthRequest false "Authorization Code (in JSON body for API calls)"
// @Success 200 {object} authdto.GoogleAuthResponse
// @Failure 400 {object} map[string]string "error": "Invalid request"
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Router /auth/google/callback [post]
func (h *AuthHandler) GoogleAuthCallback(c *gin.Context) {
	var code string

	codeParam := c.Query("code")
	if codeParam != "" {
		code = codeParam
	} else {
		var req authdto.GoogleAuthRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "No authorization code provided"})
			return
		}
		code = req.Code
	}

	if code == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Authorization code is required"})
		return
	}

	grpcReq := &pb.GoogleAuthRequest{
		Code: code,
	}

	resp, err := h.authClient.GoogleAuth(c.Request.Context(), grpcReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	authResponse := authdto.GoogleAuthResponse{
		AccessToken:  resp.AccessToken,
		RefreshToken: resp.RefreshToken,
		UserInfo: authdto.GoogleUserInfo{
			ID:            resp.UserInfo.Id,
			Email:         resp.UserInfo.Email,
			Name:          resp.UserInfo.Name,
			Picture:       resp.UserInfo.Picture,
			VerifiedEmail: resp.UserInfo.VerifiedEmail,
		},
	}

	if codeParam != "" {
		frontendURL := os.Getenv("FRONTEND_URL")

		redirectURL := fmt.Sprintf("%s/auth/callback?access_token=%s&refresh_token=%s",
			frontendURL,
			authResponse.AccessToken,
			authResponse.RefreshToken)

		c.Redirect(http.StatusTemporaryRedirect, redirectURL)
		return
	}

	c.JSON(http.StatusOK, authResponse)
}

// InitiateGoogleAuth godoc
// @Summary Initiate Google OAuth flow
// @Description Redirects the user to Google's OAuth consent screen
// @Tags auth
// @Produce json
// @Success 302 {string} string "Redirects to Google"
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Router /auth/google/login [get]
func (h *AuthHandler) InitiateGoogleAuth(c *gin.Context) {
	conf := config.GetInstance()

	apiBaseUrl := conf.ApiBaseUrl
	redirectURL := fmt.Sprintf("%s/auth/google/callback", apiBaseUrl)

	fmt.Printf("Google OAuth redirect URL: %s\n", redirectURL)

	authURL, err := h.authClient.GetGoogleAuthURL(c.Request.Context(), &authdto.GoogleAuthURLRequest{
		RedirectURL: redirectURL,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Redirect(http.StatusFound, authURL.URL)
}
