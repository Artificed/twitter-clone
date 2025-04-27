package user

import (
	"context"
	"fmt"

	pb "github.com/Acad600-TPA/WEB-PL-242/proto/user"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type grpcClient struct {
	userServiceClient pb.UserServiceClient
}

func NewGRPCClient(conn *grpc.ClientConn) Client {
	return &grpcClient{
		userServiceClient: pb.NewUserServiceClient(conn),
	}
}

func (c *grpcClient) FindUserByUsername(ctx context.Context, req *pb.FindUserByUsernameRequest) (*pb.User, error) {
	res, err := c.userServiceClient.FindUserByUsername(ctx, req)
	if err != nil {
		fmt.Printf("gRPC Client: GetUser failed: %v\n", err)
		return nil, err
	}

	if res == nil || res.User == nil {
		return nil, status.Errorf(codes.NotFound, "gRPC returned nil user for ID %s", req.Username)
	}

	return res.User, nil
}

func (c *grpcClient) RegisterUser(ctx context.Context, req *pb.RegisterUserRequest) (*pb.RegisterUserResponse, error) {
    res, err := c.userServiceClient.RegisterUser(ctx, req)
    if err != nil {
        fmt.Printf("gRPC Client: RegisterUser failed: %v\n", err)
        return nil, err
    }
    return res, nil
}