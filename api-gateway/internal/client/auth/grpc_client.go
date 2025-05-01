package auth

import (
	"context"
	"fmt"

	authdto "github.com/Acad600-TPA/WEB-PL-242/api-gateway/internal/dtos/auth"
	pb "github.com/Acad600-TPA/WEB-PL-242/proto/auth"
	"google.golang.org/grpc"
)

type grpcClient struct {
	authServiceClient pb.AuthServiceClient
}

func NewAuthGRPCClient(conn *grpc.ClientConn) Client {
	return &grpcClient{
		authServiceClient: pb.NewAuthServiceClient(conn),
	}
}

func (c *grpcClient) LoginUser(ctx context.Context, req *pb.LoginUserRequest) (*pb.LoginUserResponse, error) {
	return c.authServiceClient.LoginUser(ctx, req)
}

func (c *grpcClient) RefreshToken(ctx context.Context, req *pb.RefreshTokenRequest) (*pb.RefreshTokenResponse, error) {
	return c.authServiceClient.RefreshToken(ctx, req)
}

func (c *grpcClient) GetOtp(ctx context.Context, req *pb.GetOtpRequest) (*pb.GetOtpResponse, error) {
	return c.authServiceClient.GetOtp(ctx, req)
}

func (c *grpcClient) GoogleAuth(ctx context.Context, req *pb.GoogleAuthRequest) (*pb.GoogleAuthResponse, error) {
	return c.authServiceClient.GoogleAuth(ctx, req)
}

func (c *grpcClient) VerifyToken(ctx context.Context, req *pb.VerifyTokenRequest) (*pb.VerifyTokenResponse, error) {
	return c.authServiceClient.VerifyToken(ctx, req)
}

func (c *grpcClient) GetGoogleAuthURL(ctx context.Context, req *authdto.GoogleAuthURLRequest) (*authdto.GoogleAuthURLResponse, error) {
	grpcReq := &pb.GetGoogleAuthURLRequest{
		RedirectUrl: req.RedirectURL,
	}

	resp, err := c.authServiceClient.GetGoogleAuthURL(ctx, grpcReq)
	if err != nil {
		return nil, fmt.Errorf("failed to get Google auth URL: %v", err)
	}

	return &authdto.GoogleAuthURLResponse{
		URL: resp.Url,
	}, nil
}

func (c *grpcClient) GetCurrentUser(ctx context.Context, req *pb.GetCurrentUserRequest) (*pb.GetCurrentUserResponse, error) {
    return c.authServiceClient.GetCurrentUser(ctx, req)
}