package auth

import (
	"context"

	pb "github.com/Acad600-TPA/WEB-PL-242/proto/auth"
)

type Client interface {
	LoginUser(ctx context.Context, req *pb.LoginUserRequest) (*pb.LoginUserResponse, error)
	RefreshToken(ctx context.Context, req *pb.RefreshTokenRequest) (*pb.RefreshTokenResponse, error)
	GetOtp(ctx context.Context, req *pb.GetOtpRequest) (*pb.GetOtpResponse, error)
}
