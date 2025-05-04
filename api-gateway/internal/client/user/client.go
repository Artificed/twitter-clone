package user

import (
	"context"

	pb "github.com/Acad600-TPA/WEB-PL-242/proto/user"
)

type Client interface {
	RegisterUser(ctx context.Context, req *pb.RegisterUserRequest) (*pb.RegisterUserResponse, error)
	FindUserByUsername(ctx context.Context, req *pb.FindUserByUsernameRequest) (*pb.User, error)
	FindUserById(ctx context.Context, req *pb.FindUserByIdRequest) (*pb.User, error)
	FindUserByEmail(ctx context.Context, req *pb.FindUserByEmailRequest) (*pb.User, error)
	GetSuggestedUsers(ctx context.Context, req *pb.GetSuggestedUsersRequest) (*pb.GetSuggestedUsersResponse, error)
	GetUserProfile(ctx context.Context, req *pb.GetUserProfileRequest) (*pb.GetUserProfileResponse, error)
	UpdateUser(ctx context.Context, req *pb.UpdateUserRequest) (*pb.UpdateUserResponse, error)
	UpdateUserPinnedItem(ctx context.Context, userID string, itemID string) error

	// Add new method
	ToggleFollow(ctx context.Context, req *pb.ToggleFollowRequest) (*pb.ToggleFollowResponse, error)
	ToggleBlock(ctx context.Context, req *pb.ToggleBlockRequest) (*pb.ToggleBlockResponse, error)
	ReportUser(ctx context.Context, req *pb.ReportUserRequest) (*pb.ReportUserResponse, error)

	GetAllUsers(ctx context.Context, req *pb.GetAllUsersRequest) (*pb.GetUsersSummaryResponse, error)
}
