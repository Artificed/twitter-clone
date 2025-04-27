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
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token": resp.TokenString,
	})
}
