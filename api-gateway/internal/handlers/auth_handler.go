package handlers

import (
	"net/http"

	"github.com/Acad600-TPA/WEB-PL-242/api-gateway/internal/client/auth"
	authdto "github.com/Acad600-TPA/WEB-PL-242/api-gateway/internal/dtos/auth"
	pb "github.com/Acad600-TPA/WEB-PL-242/proto/auth"
	"github.com/gin-gonic/gin"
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
// @Description Authenticate a user and get a JWT token
// @Tags auth
// @Accept json
// @Produce json
// @Param user body authdto.LoginUserRequest true "Login Credentials"
// @Success 200 {object} authdto.LoginUserResponse
// @Failure 400 {object} map[string]string "error": "Invalid request body"
// @Failure 401 {object} map[string]string "error": "Invalid credentials"
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Failure 503 {object} map[string]string "error": "Auth service unavailable"
// @Router /login [post]
func (a *AuthHandler) LoginUser(c *gin.Context) {
	var loginData authdto.LoginUserRequest
	if err := c.BindJSON(&loginData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	grpcRequest := &pb.LoginUserRequest{
		Username: loginData.Username,
		Password: loginData.Password,
	}

	resp, err := a.authClient.LoginUser(c.Request.Context(), grpcRequest)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	loginResponse := authdto.LoginUserResponse{
		AccessToken:  resp.AccessToken,
		RefreshToken: resp.RefreshToken,
	}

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
