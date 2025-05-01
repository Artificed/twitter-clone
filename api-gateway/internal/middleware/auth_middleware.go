package middleware

import (
	"fmt"
	"net/http"
	"strings"

	"context"

	"github.com/Acad600-TPA/WEB-PL-242/api-gateway/internal/client/auth"
	pb "github.com/Acad600-TPA/WEB-PL-242/proto/auth"
	"github.com/gin-gonic/gin"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func AuthRequiredMiddleware(authClient auth.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		authTokenHeader := c.GetHeader("Authorization")
		refreshToken := c.GetHeader("X-Refresh-Token")

		if authTokenHeader == "" || !strings.HasPrefix(authTokenHeader, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Authorization header missing or invalid (Bearer token required)"})
			return
		}
		authToken := strings.TrimPrefix(authTokenHeader, "Bearer ")

		if refreshToken == "" {
			fmt.Println("[AuthMiddleware] Warning: X-Refresh-Token header missing. Token refresh will not be attempted.")
		}

		grpcReq := &pb.VerifyTokenRequest{
			AuthToken:    authToken,
			RefreshToken: refreshToken,
		}

		resp, err := authClient.VerifyToken(context.Background(), grpcReq)
		if err != nil {
			st, ok := status.FromError(err)
			if ok && st.Code() == codes.Unauthenticated {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token, or refresh failed: " + st.Message()})
				return
			}
			fmt.Printf("[AuthMiddleware] VerifyToken gRPC error: %v\n", err)
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Auth service communication error"})
			return
		}

		if !resp.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Token validation failed"})
			return
		}

		c.Set("user_id", resp.UserId)
		c.Set("is_admin", resp.IsAdmin)

		if resp.NewAuthToken != "" && resp.NewRefreshToken != "" {
			c.Header("X-New-Auth-Token", resp.NewAuthToken)
			c.Header("X-New-Refresh-Token", resp.NewRefreshToken)
			fmt.Printf("[AuthMiddleware] Tokens refreshed for user %s. New tokens sent in headers.\n", resp.UserId)
		}

		c.Next()
	}
}

func AuthNotRequiredMiddleware(authClient auth.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		authTokenHeader := c.GetHeader("Authorization")

		if authTokenHeader == "" || !strings.HasPrefix(authTokenHeader, "Bearer ") {
			c.Next() 
			return
		}

		authToken := strings.TrimPrefix(authTokenHeader, "Bearer ")

		grpcReq := &pb.VerifyTokenRequest{
			AuthToken: authToken,
		}

		resp, err := authClient.VerifyToken(context.Background(), grpcReq)

		if err != nil {
			st, ok := status.FromError(err)
			if ok && st.Code() == codes.Unauthenticated {
				c.Next() 
				return
			}
			fmt.Printf("[AuthNotRequiredMiddleware] VerifyToken gRPC error: %v. Allowing request.\n", err)
			c.Next()
			return
		}

		if resp.Valid {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Already authenticated"})
			return
		}

		c.Next()
	}
}
