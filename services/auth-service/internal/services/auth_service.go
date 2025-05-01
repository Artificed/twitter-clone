package services

import (
	"context"
	"errors"
	"fmt"
	"log"

	userpb "github.com/Acad600-TPA/WEB-PL-242/proto/user"
	"github.com/Acad600-TPA/WEB-PL-242/services/auth-service/config"
	"github.com/Acad600-TPA/WEB-PL-242/services/auth-service/internal/client"
	"github.com/Acad600-TPA/WEB-PL-242/services/auth-service/pkg/utils"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func Login(email, password, recaptchaToken string) (*string, *string, error) {
	cfg := config.GetInstance()
	recaptchaSecret := cfg.RecaptchaSecretKey
	ok, err := utils.VerifyRecaptcha(recaptchaSecret, recaptchaToken)
	if err != nil {
		return nil, nil, errors.New("failed to verify reCAPTCHA")
	}
	if !ok {
		return nil, nil, errors.New("invalid reCAPTCHA token")
	}

	userClient, conn, err := client.NewUserServiceClient()
	if err != nil {
		return nil, nil, fmt.Errorf("failed to connect to user service: %v", err)
	}
	defer conn.Close()

	req := &userpb.FindUserByEmailRequest{Email: email}
	res, err := userClient.FindUserByEmail(context.Background(), req)
	if err != nil {
		st, ok := status.FromError(err)
		if ok && st.Code() == codes.NotFound {
			return nil, nil, errors.New("user not found")
		}
		return nil, nil, fmt.Errorf("error finding user by email: %v", err)
	}

	user := res.GetUser()
	if user == nil {
		return nil, nil, errors.New("user data not found")
	}

	// --- BEGIN ADDED LOGGING ---
	log.Printf("[DEBUG] Received user data from user-service for email %s: ID=%s, IsActive=%t, IsBanned=%t", email, user.Id, user.IsActive, user.IsBanned)
	// --- END ADDED LOGGING ---

	if user.IsBanned {
		return nil, nil, errors.New("account is banned")
	}

	if !user.IsActive {
		// Log the failure point specifically
		log.Printf("[ERROR] Account inactive check failed for email %s: user.IsActive is %t", email, user.IsActive)
		return nil, nil, errors.New("account is not active")
	}

	authenticated := utils.VerifyPassword(user.PasswordHash, password)
	if !authenticated {
		return nil, nil, errors.New("incorrect password")
	}

	accessToken, refreshToken, err := utils.CreateToken(user.Id, user.IsAdmin)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create token: %v", err)
	}

	return accessToken, refreshToken, nil
}

func RefreshToken(refreshToken string) (*string, *string, error) {
	userClient, conn, err := client.NewUserServiceClient()
	if err != nil {
		return nil, nil, err
	}
	defer conn.Close()

	userId, err := utils.ParseRefreshToken(refreshToken)
	if err != nil {
		return nil, nil, err
	}

	req := &userpb.FindUserByIdRequest{Id: userId}
	res, err := userClient.FindUserById(context.Background(), req)
	if err != nil {
		return nil, nil, err
	}

	if res.User == nil {
		return nil, nil, errors.New("invalid refresh token")
	}

	newAccessToken, newRefreshToken, err := utils.CreateToken(res.User.Id, res.User.IsAdmin)
	if err != nil {
		return nil, nil, err
	}

	return newAccessToken, newRefreshToken, nil
}

func VerifyToken(authToken string, refreshToken string) (valid bool, userId string, isAdmin bool, newAuthToken string, newRefreshToken string, err error) {
	uid, admin, parseErr := utils.ParseJwtToken(authToken)

	if parseErr == nil {
		return true, uid, admin, "", "", nil
	}

	log.Printf("Auth token invalid/expired: %v. Attempting refresh.", parseErr)
	if refreshToken == "" {
		log.Println("No refresh token provided.")
		return false, "", false, "", "", fmt.Errorf("auth token invalid and no refresh token provided: %w", parseErr)
	}

	newAT, newRT, refreshErr := RefreshToken(refreshToken)
	if refreshErr != nil {
		log.Printf("Refresh token failed: %v", refreshErr)
		return false, "", false, "", "", fmt.Errorf("auth token invalid (%v) and refresh failed: %w", parseErr, refreshErr)
	}

	newUid, newAdmin, finalParseErr := utils.ParseJwtToken(*newAT)
	if finalParseErr != nil {
		log.Printf("[ERROR] Failed to parse newly created access token: %v", finalParseErr)
		return false, "", false, "", "", fmt.Errorf("failed to parse newly generated token: %w", finalParseErr)
	}

	log.Printf("Token refreshed successfully for user %s", newUid)
	return true, newUid, newAdmin, *newAT, *newRT, nil
}


func GetCurrentUser(authToken string, refreshToken string) (*string, *string, *string, error) {
	valid, userId, _, _, _, err := VerifyToken(authToken, refreshToken)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("authentication failed: %w", err)
	}
	if !valid {
		return nil, nil, nil, errors.New("authentication failed: token invalid")
	}

	userClient, conn, err := client.NewUserServiceClient()
	if err != nil {
		return nil, nil, nil, fmt.Errorf("failed to connect to user service: %w", err)
	}
	defer conn.Close()

	req := &userpb.FindUserByIdRequest{Id: userId}
	res, err := userClient.FindUserById(context.Background(), req)
	if err != nil {
		st, ok := status.FromError(err)
		if ok && st.Code() == codes.NotFound {
			return nil, nil, nil, fmt.Errorf("user not found for id %s: %w", userId, err)
		}
		return nil, nil, nil, fmt.Errorf("error finding user by id: %w", err)
	}

	user := res.GetUser()
	if user == nil {
		return nil, nil, nil, fmt.Errorf("user data not found for id %s", userId)
	}

	return &user.Name, &user.Username, &user.ProfileImageUrl, nil
}

func GetOtp(email, recaptchaToken string) (bool, error) {
	cfg := config.GetInstance()
	recaptchaSecret := cfg.RecaptchaSecretKey

	ok, err := utils.VerifyRecaptcha(recaptchaSecret, recaptchaToken)
	if err != nil {
		return false, errors.New("failed to verify reCAPTCHA")
	}
	if !ok {
		return false, errors.New("invalid reCAPTCHA token")
	}

	_, err = sendVerificationCode(email)
	if err != nil {
		return false, err
	}

	return true, nil
}

func VerifyOtp(email string, code int32) (bool, error) {
	verified, err := VerifyCodeInRedis(email, int(code))
	if err != nil {
		return false, err
	}

	return verified, nil
}
