package handlers

import (
	"context"
	"fmt"

	pb "github.com/Acad600-TPA/WEB-PL-242/proto/auth"
	"github.com/Acad600-TPA/WEB-PL-242/services/auth-service/internal/services"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type loginHandler struct {
	pb.UnimplementedAuthServiceServer
}

func NewUserHandler() *loginHandler {
	return &loginHandler{}
}

func (s *loginHandler) LoginUser(ctx context.Context, req *pb.LoginUserRequest) (*pb.LoginUserResponse, error) {
	accessToken, refreshToken, err := services.Login(req.Email, req.Password, req.RecaptchaToken)
	if err != nil {
		if err.Error() == "invalid reCAPTCHA token" || err.Error() == "failed to verify reCAPTCHA" {
			return nil, status.Errorf(codes.InvalidArgument, "login failed: %v", err)
		} else if err.Error() == "user not found" || err.Error() == "incorrect password" || err.Error() == "account is not active" || err.Error() == "account is banned" {
			return nil, status.Errorf(codes.Unauthenticated, "login failed: %v", err)
		}
		return nil, status.Errorf(codes.Internal, "login failed: %v", err)
	}

	return &pb.LoginUserResponse{AccessToken: *accessToken, RefreshToken: *refreshToken}, nil
}

func (s *loginHandler) RefreshToken(ctx context.Context, req *pb.RefreshTokenRequest) (*pb.RefreshTokenResponse, error) {
	accessToken, refreshToken, err := services.RefreshToken(req.RefreshToken)
	if err != nil {
		return nil, err
	}

	return &pb.RefreshTokenResponse{AccessToken: *accessToken, RefreshToken: *refreshToken}, nil
}

func (s *loginHandler) GetOtp(ctx context.Context, req *pb.GetOtpRequest) (*pb.GetOtpResponse, error) {
	success, err := services.GetOtp(req.Email, req.RecaptchaToken)
	if err != nil {
		return nil, err
	}

	return &pb.GetOtpResponse{Success: success}, nil
}

func (s *loginHandler) VerifyOtp(ctx context.Context, req *pb.VerifyOtpRequest) (*pb.VerifyOtpResponse, error) {
	success, err := services.VerifyOtp(req.Email, req.VerificationCode)
	if err != nil {
		return nil, err
	}

	return &pb.VerifyOtpResponse{Success: success}, nil
}

func (s *loginHandler) GoogleAuth(ctx context.Context, req *pb.GoogleAuthRequest) (*pb.GoogleAuthResponse, error) {
	accessToken, refreshToken, userData, err := services.ProcessGoogleAuth(req.Code)
	if err != nil {
		return nil, err
	}

	return &pb.GoogleAuthResponse{
		AccessToken:  *accessToken,
		RefreshToken: *refreshToken,
		UserInfo: &pb.GoogleUserInfo{
			Id:            userData.ID,
			Email:         userData.Email,
			Name:          userData.Name,
			Picture:       userData.Picture,
			VerifiedEmail: userData.VerifiedEmail,
		},
	}, nil
}

func (h *loginHandler) GetGoogleAuthURL(ctx context.Context, req *pb.GetGoogleAuthURLRequest) (*pb.GetGoogleAuthURLResponse, error) {
	authURL, err := services.GetGoogleAuthURL(req.RedirectUrl)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to generate Google auth URL: %v", err)
	}

	return &pb.GetGoogleAuthURLResponse{
		Url: authURL,
	}, nil
}

func (h *loginHandler) VerifyToken(ctx context.Context, req *pb.VerifyTokenRequest) (*pb.VerifyTokenResponse, error) {
	valid, userId, isAdmin, newAuthToken, newRefreshToken, err := services.VerifyToken(req.AuthToken, req.RefreshToken)
	if err != nil {
		return nil, status.Errorf(codes.Unauthenticated, "token verification failed: %v", err)
	}

	return &pb.VerifyTokenResponse{
		Valid:           valid,
		UserId:          userId,
		IsAdmin:         isAdmin,
		NewAuthToken:    newAuthToken,
		NewRefreshToken: newRefreshToken,
	}, nil
}

func (h *loginHandler) GetCurrentUser(ctx context.Context, req *pb.GetCurrentUserRequest) (*pb.GetCurrentUserResponse, error) {
	name, username, profileImageURL, err := services.GetCurrentUser(req.AuthToken, req.RefreshToken)

	if err != nil {
		fmt.Printf("[ERROR] GetCurrentUser failed: %v\n", err)
		return nil, status.Errorf(codes.Unauthenticated, "Failed to get current user: %v", err)
	}

	response := &pb.GetCurrentUserResponse{
		Name:            *name,
		Username:        *username,
		ProfileImageUrl: *profileImageURL,
	}

	return response, nil
}
