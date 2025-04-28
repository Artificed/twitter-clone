package handlers

import (
	"context"

	pb "github.com/Acad600-TPA/WEB-PL-242/proto/auth"
	"github.com/Acad600-TPA/WEB-PL-242/services/auth-service/internal/services"
)

type loginHandler struct {
	pb.UnimplementedAuthServiceServer
}

func NewUserHandler() *loginHandler {
	return &loginHandler{}
}

func (s *loginHandler) LoginUser(ctx context.Context, req *pb.LoginUserRequest) (*pb.LoginUserResponse, error) {
	accessToken, refreshToken, err := services.Login(req.Username, req.Password)
	if err != nil {
		return nil, err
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
