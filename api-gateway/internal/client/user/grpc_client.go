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

func NewUserGRPCClient(conn *grpc.ClientConn) Client {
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

func (c *grpcClient) FindUserById(ctx context.Context, req *pb.FindUserByIdRequest) (*pb.User, error) {
	res, err := c.userServiceClient.FindUserById(ctx, req)
	if err != nil {
		fmt.Printf("gRPC Client: FindUserById failed: %v\n", err)
		return nil, err
	}

	if res == nil || res.User == nil {
		return nil, status.Errorf(codes.NotFound, "gRPC returned nil user for ID %s", req.Id)
	}

	return res.User, nil
}

func (c *grpcClient) FindUserByEmail(ctx context.Context, req *pb.FindUserByEmailRequest) (*pb.User, error) {
	res, err := c.userServiceClient.FindUserByEmail(ctx, req)
	if err != nil {
		fmt.Printf("gRPC Client: FindUserByEmail failed: %v\n", err)
		return nil, err
	}

	if res == nil || res.User == nil {
		return nil, status.Errorf(codes.NotFound, "gRPC returned nil user for email %s", req.Email)
	}

	return res.User, nil
}

func (c *grpcClient) GetSuggestedUsers(ctx context.Context, req *pb.GetSuggestedUsersRequest) (*pb.GetSuggestedUsersResponse, error) {
	res, err := c.userServiceClient.GetSuggestedUsers(ctx, req)
	if err != nil {
		fmt.Printf("gRPC Client: GetSuggestedUsers failed: %v\n", err)
		return nil, err
	}
	return res, nil
}

func (c *grpcClient) GetUserProfile(ctx context.Context, req *pb.GetUserProfileRequest) (*pb.GetUserProfileResponse, error) {
	res, err := c.userServiceClient.GetUserProfile(ctx, req)
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			fmt.Printf("gRPC Client: GetUserProfile failed with code %s: %v\n", st.Code(), st.Message())
		} else {
			fmt.Printf("gRPC Client: GetUserProfile failed with non-gRPC error: %v\n", err)
		}
		return nil, err
	}

	return res, nil
}

func (c *grpcClient) UpdateUser(ctx context.Context, req *pb.UpdateUserRequest) (*pb.UpdateUserResponse, error) {
	res, err := c.userServiceClient.UpdateUser(ctx, req)
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			fmt.Printf("gRPC Client: UpdateUser failed with code %s: %v\n", st.Code(), st.Message())
		} else {
			fmt.Printf("gRPC Client: UpdateUser failed with non-gRPC error: %v\n", err)
		}
		return nil, err
	}

	return res, nil
}

// UpdateUserPinnedItem calls the user service to pin or unpin an item.
func (c *grpcClient) UpdateUserPinnedItem(ctx context.Context, userID string, itemID string) error {
	req := &pb.UpdateUserPinnedItemRequest {
		UserId: userID,
		ItemId: itemID, // Pass the itemID (can be empty for unpinning)
	}

	_, err := c.userServiceClient.UpdateUserPinnedItem(ctx, req)
	if err != nil {
		// Log or handle the error appropriately
		st, ok := status.FromError(err)
		if ok {
			fmt.Printf("gRPC Client: UpdateUserPinnedItem failed with code %s: %v\n", st.Code(), st.Message())
		} else {
			fmt.Printf("gRPC Client: UpdateUserPinnedItem failed with non-gRPC error: %v\n", err)
		}
		return err // Return the original error for the handler to process
	}

	fmt.Printf("gRPC Client: Successfully called UpdateUserPinnedItem for user %s\n", userID)
	return nil
}
