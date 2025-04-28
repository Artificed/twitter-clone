package services

import (
	"context"
	"errors"

	pb "github.com/Acad600-TPA/WEB-PL-242/proto/user"
	"github.com/Acad600-TPA/WEB-PL-242/services/auth-service/config"
	"github.com/Acad600-TPA/WEB-PL-242/services/auth-service/internal/client"
	"github.com/Acad600-TPA/WEB-PL-242/services/auth-service/pkg/utils"
)

func Login(username, password string) (*string, *string, error) {
	userClient, conn, err := client.NewUserServiceClient()
	if err != nil {
		return nil, nil, err
	}
	defer conn.Close()

	req := &pb.FindUserByUsernameRequest{Username: username}
	res, err := userClient.FindUserByUsername(context.Background(), req)
	if err != nil {
		return nil, nil, err
	}

	user := res.GetUser()
	authenticated := utils.VerifyPassword(user.PasswordHash, password)

	if !authenticated {
		return nil, nil, errors.New("incorrect password")
	}

	accessToken, refreshToken, err := utils.CreateToken(user.Id, user.IsAdmin)
	if err != nil {
		return nil, nil, err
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

	req := &pb.FindUserByIdRequest{Id: userId}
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
