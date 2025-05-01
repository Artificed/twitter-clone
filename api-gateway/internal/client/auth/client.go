package auth

import (
	"context"

	authdto "github.com/Acad600-TPA/WEB-PL-242/api-gateway/internal/dtos/auth"
	pb "github.com/Acad600-TPA/WEB-PL-242/proto/auth"
)

type Client interface {
	LoginUser(ctx context.Context, req *pb.LoginUserRequest) (*pb.LoginUserResponse, error)
	RefreshToken(ctx context.Context, req *pb.RefreshTokenRequest) (*pb.RefreshTokenResponse, error)
	GetOtp(ctx context.Context, req *pb.GetOtpRequest) (*pb.GetOtpResponse, error)
	GoogleAuth(ctx context.Context, req *pb.GoogleAuthRequest) (*pb.GoogleAuthResponse, error)
	GetGoogleAuthURL(ctx context.Context, req *authdto.GoogleAuthURLRequest) (*authdto.GoogleAuthURLResponse, error)
	VerifyToken(ctx context.Context, req *pb.VerifyTokenRequest) (*pb.VerifyTokenResponse, error) 
	GetCurrentUser(ctx context.Context, req *pb.GetCurrentUserRequest) (*pb.GetCurrentUserResponse, error)
}
