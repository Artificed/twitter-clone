package auth

import (
	"context"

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
