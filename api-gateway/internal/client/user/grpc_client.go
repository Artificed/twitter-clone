package user

import (
	"context"
	"fmt"

	pbsecurity "github.com/Acad600-TPA/WEB-PL-242/proto/security_question"
	pb "github.com/Acad600-TPA/WEB-PL-242/proto/user"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type grpcClient struct {
	userServiceClient             pb.UserServiceClient
	securityQuestionServiceClient pbsecurity.SecurityQuestionServiceClient // Added security question service client
}

func NewUserGRPCClient(conn *grpc.ClientConn) Client {
	return &grpcClient{
		userServiceClient:             pb.NewUserServiceClient(conn),
		securityQuestionServiceClient: pbsecurity.NewSecurityQuestionServiceClient(conn), // Initialize security question service client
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
	req := &pb.UpdateUserPinnedItemRequest{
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

// ToggleFollow calls the user service to toggle the follow status.
func (c *grpcClient) ToggleFollow(ctx context.Context, req *pb.ToggleFollowRequest) (*pb.ToggleFollowResponse, error) {
	res, err := c.userServiceClient.ToggleFollow(ctx, req)
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			fmt.Printf("gRPC Client: ToggleFollow failed with code %s: %v\n", st.Code(), st.Message())
		} else {
			fmt.Printf("gRPC Client: ToggleFollow failed with non-gRPC error: %v\n", err)
		}
		return nil, err
	}
	fmt.Printf("gRPC Client: Successfully called ToggleFollow for follower %s, following %s\n", req.FollowerId, req.FollowingId)
	return res, nil
}

// ToggleBlock calls the user service to toggle the block status.
func (c *grpcClient) ToggleBlock(ctx context.Context, req *pb.ToggleBlockRequest) (*pb.ToggleBlockResponse, error) {
	res, err := c.userServiceClient.ToggleBlock(ctx, req)
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			fmt.Printf("gRPC Client: ToggleBlock failed with code %s: %v\n", st.Code(), st.Message())
		} else {
			fmt.Printf("gRPC Client: ToggleBlock failed with non-gRPC error: %v\n", err)
		}
		return nil, err
	}
	fmt.Printf("gRPC Client: Successfully called ToggleBlock for blocker %s, blocked %s\n", req.BlockerId, req.BlockedUserId)
	return res, nil
}

func (c *grpcClient) ReportUser(ctx context.Context, req *pb.ReportUserRequest) (*pb.ReportUserResponse, error) {
	res, err := c.userServiceClient.ReportUser(ctx, req)
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			fmt.Printf("gRPC Client: ReportUser failed with code %s: %v\n", st.Code(), st.Message())
		} else {
			fmt.Printf("gRPC Client: ReportUser failed with non-gRPC error: %v\n", err)
		}
		return nil, err
	}
	fmt.Printf("gRPC Client: Successfully called ReportUser by %s against %s\n", req.ReporterId, req.ReportedUserId)
	return res, nil
}

func (c *grpcClient) GetAllUsers(ctx context.Context, req *pb.GetAllUsersRequest) (*pb.GetUsersSummaryResponse, error) {
	res, err := c.userServiceClient.GetAllUsers(ctx, req)
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			fmt.Printf("gRPC Client: GetAllUsers failed with code %s: %v\n", st.Code(), st.Message())
		} else {
			fmt.Printf("gRPC Client: GetAllUsers failed with non-gRPC error: %v\n", err)
		}
		return nil, err
	}
	fmt.Printf("gRPC Client: Successfully called GetAllUsers, received %d users\n", len(res.GetUsers()))
	return res, nil
}

func (c *grpcClient) GetUsersSummary(ctx context.Context, req *pb.GetUsersSummaryRequest) (*pb.GetUsersSummaryResponse, error) {
	res, err := c.userServiceClient.GetUsersSummary(ctx, req)
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			fmt.Printf("gRPC Client: GetUsersSummary failed with code %s: %v\n", st.Code(), st.Message())
		} else {
			fmt.Printf("gRPC Client: GetUsersSummary failed with non-gRPC error: %v\n", err)
		}
		return nil, err
	}
	fmt.Printf("gRPC Client: Successfully called GetUsersSummary for %d users\n", len(req.GetUserIds()))
	return res, nil
}

func (c *grpcClient) CheckUsersBlocked(ctx context.Context, req *pb.CheckUsersBlockedRequest) (*pb.CheckUsersBlockedResponse, error) {
	res, err := c.userServiceClient.CheckUsersBlocked(ctx, req)
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			fmt.Printf("gRPC Client: CheckUsersBlocked failed with code %s: %v\n", st.Code(), st.Message())
		} else {
			fmt.Printf("gRPC Client: CheckUsersBlocked failed with non-gRPC error: %v\n", err)
		}
		return nil, err
	}
	fmt.Printf("gRPC Client: Successfully called CheckUsersBlocked for users %s and %s\n", req.GetUserIdA(), req.GetUserIdB())
	return res, nil
}

func (c *grpcClient) GetUserSettings(ctx context.Context, req *pb.GetUserSettingsRequest) (*pb.GetUserSettingsResponse, error) {
	res, err := c.userServiceClient.GetUserSettings(ctx, req)
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			fmt.Printf("gRPC Client: GetUserSettings failed with code %s: %v\n", st.Code(), st.Message())
		} else {
			fmt.Printf("gRPC Client: GetUserSettings failed with non-gRPC error: %v\n", err)
		}
		return nil, err
	}
	fmt.Printf("gRPC Client: Successfully called GetUserSettings for user %s\n", req.GetUserId())
	return res, nil
}

func (c *grpcClient) ToggleNotifyOnLike(ctx context.Context, req *pb.ToggleNotifyOnLikeRequest) (*pb.ToggleNotifyOnLikeResponse, error) {
	res, err := c.userServiceClient.ToggleNotifyOnLike(ctx, req)
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			fmt.Printf("gRPC Client: ToggleNotifyOnLike failed with code %s: %v\n", st.Code(), st.Message())
		} else {
			fmt.Printf("gRPC Client: ToggleNotifyOnLike failed with non-gRPC error: %v\n", err)
		}
		return nil, err
	}
	fmt.Printf("gRPC Client: Successfully called ToggleNotifyOnLike for user %s\n", req.GetUserId())
	return res, nil
}

func (c *grpcClient) ToggleNotifyOnRepost(ctx context.Context, req *pb.ToggleNotifyOnRepostRequest) (*pb.ToggleNotifyOnRepostResponse, error) {
	res, err := c.userServiceClient.ToggleNotifyOnRepost(ctx, req)
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			fmt.Printf("gRPC Client: ToggleNotifyOnRepost failed with code %s: %v\n", st.Code(), st.Message())
		} else {
			fmt.Printf("gRPC Client: ToggleNotifyOnRepost failed with non-gRPC error: %v\n", err)
		}
		return nil, err
	}
	fmt.Printf("gRPC Client: Successfully called ToggleNotifyOnRepost for user %s\n", req.GetUserId())
	return res, nil
}

func (c *grpcClient) ToggleNotifyOnFollow(ctx context.Context, req *pb.ToggleNotifyOnFollowRequest) (*pb.ToggleNotifyOnFollowResponse, error) {
	res, err := c.userServiceClient.ToggleNotifyOnFollow(ctx, req)
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			fmt.Printf("gRPC Client: ToggleNotifyOnFollow failed with code %s: %v\n", st.Code(), st.Message())
		} else {
			fmt.Printf("gRPC Client: ToggleNotifyOnFollow failed with non-gRPC error: %v\n", err)
		}
		return nil, err
	}
	fmt.Printf("gRPC Client: Successfully called ToggleNotifyOnFollow for user %s\n", req.GetUserId())
	return res, nil
}

func (c *grpcClient) ToggleNotifyOnMention(ctx context.Context, req *pb.ToggleNotifyOnMentionRequest) (*pb.ToggleNotifyOnMentionResponse, error) {
	res, err := c.userServiceClient.ToggleNotifyOnMention(ctx, req)
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			fmt.Printf("gRPC Client: ToggleNotifyOnMention failed with code %s: %v\n", st.Code(), st.Message())
		} else {
			fmt.Printf("gRPC Client: ToggleNotifyOnMention failed with non-gRPC error: %v\n", err)
		}
		return nil, err
	}
	fmt.Printf("gRPC Client: Successfully called ToggleNotifyOnMention for user %s\n", req.GetUserId())
	return res, nil
}

func (c *grpcClient) ToggleNotifyOnCommunity(ctx context.Context, req *pb.ToggleNotifyOnCommunityRequest) (*pb.ToggleNotifyOnCommunityResponse, error) {
	res, err := c.userServiceClient.ToggleNotifyOnCommunity(ctx, req)
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			fmt.Printf("gRPC Client: ToggleNotifyOnCommunity failed with code %s: %v\n", st.Code(), st.Message())
		} else {
			fmt.Printf("gRPC Client: ToggleNotifyOnCommunity failed with non-gRPC error: %v\n", err)
		}
		return nil, err
	}
	fmt.Printf("gRPC Client: Successfully called ToggleNotifyOnCommunity for user %s\n", req.GetUserId())
	return res, nil
}

// --- Other Toggle Implementations ---

func (c *grpcClient) ToggleAccountActivation(ctx context.Context, req *pb.ToggleAccountActivationRequest) (*pb.ToggleAccountActivationResponse, error) {
	res, err := c.userServiceClient.ToggleAccountActivation(ctx, req)
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			fmt.Printf("gRPC Client: ToggleAccountActivation failed with code %s: %v\n", st.Code(), st.Message())
		} else {
			fmt.Printf("gRPC Client: ToggleAccountActivation failed with non-gRPC error: %v\n", err)
		}
		return nil, err
	}
	fmt.Printf("gRPC Client: Successfully called ToggleAccountActivation for user %s\n", req.GetUserId())
	return res, nil
}

func (c *grpcClient) ToggleAccountPrivacy(ctx context.Context, req *pb.ToggleAccountPrivacyRequest) (*pb.ToggleAccountPrivacyResponse, error) {
	res, err := c.userServiceClient.ToggleAccountPrivacy(ctx, req)
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			fmt.Printf("gRPC Client: ToggleAccountPrivacy failed with code %s: %v\n", st.Code(), st.Message())
		} else {
			fmt.Printf("gRPC Client: ToggleAccountPrivacy failed with non-gRPC error: %v\n", err)
		}
		return nil, err
	}
	fmt.Printf("gRPC Client: Successfully called ToggleAccountPrivacy for user %s\n", req.GetUserId())
	return res, nil
}

// --- Premium Request gRPC Client Implementations ---

func (c *grpcClient) CreatePremiumRequest(ctx context.Context, req *pb.CreatePremiumRequestRequest) (*pb.CreatePremiumRequestResponse, error) {
	res, err := c.userServiceClient.CreatePremiumRequest(ctx, req)
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			fmt.Printf("gRPC Client: CreatePremiumRequest failed with code %s: %v\n", st.Code(), st.Message())
		} else {
			fmt.Printf("gRPC Client: CreatePremiumRequest failed with non-gRPC error: %v\n", err)
		}
		return nil, err
	}
	fmt.Printf("gRPC Client: Successfully called CreatePremiumRequest for user %s\n", req.GetUserId())
	return res, nil
}

func (c *grpcClient) GetPremiumRequestByID(ctx context.Context, req *pb.GetPremiumRequestByIDRequest) (*pb.GetPremiumRequestByIDResponse, error) {
	res, err := c.userServiceClient.GetPremiumRequestByID(ctx, req)
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			fmt.Printf("gRPC Client: GetPremiumRequestByID failed with code %s: %v\n", st.Code(), st.Message())
		} else {
			fmt.Printf("gRPC Client: GetPremiumRequestByID failed with non-gRPC error: %v\n", err)
		}
		return nil, err
	}
	fmt.Printf("gRPC Client: Successfully called GetPremiumRequestByID for ID %s\n", req.GetId())
	return res, nil
}

func (c *grpcClient) GetPremiumRequestsByUserID(ctx context.Context, req *pb.GetPremiumRequestsByUserIDRequest) (*pb.GetPremiumRequestsResponse, error) {
	res, err := c.userServiceClient.GetPremiumRequestsByUserID(ctx, req)
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			fmt.Printf("gRPC Client: GetPremiumRequestsByUserID failed with code %s: %v\n", st.Code(), st.Message())
		} else {
			fmt.Printf("gRPC Client: GetPremiumRequestsByUserID failed with non-gRPC error: %v\n", err)
		}
		return nil, err
	}
	fmt.Printf("gRPC Client: Successfully called GetPremiumRequestsByUserID for user %s\n", req.GetUserId())
	return res, nil
}

func (c *grpcClient) GetPremiumRequestsByStatus(ctx context.Context, req *pb.GetPremiumRequestsByStatusRequest) (*pb.GetPremiumRequestsResponse, error) {
	res, err := c.userServiceClient.GetPremiumRequestsByStatus(ctx, req)
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			fmt.Printf("gRPC Client: GetPremiumRequestsByStatus failed with code %s: %v\n", st.Code(), st.Message())
		} else {
			fmt.Printf("gRPC Client: GetPremiumRequestsByStatus failed with non-gRPC error: %v\n", err)
		}
		return nil, err
	}
	fmt.Printf("gRPC Client: Successfully called GetPremiumRequestsByStatus for status %s\n", req.GetStatus())
	return res, nil
}

func (c *grpcClient) GetAllPremiumRequests(ctx context.Context, req *pb.GetAllPremiumRequestsRequest) (*pb.GetPremiumRequestsResponse, error) {
	res, err := c.userServiceClient.GetAllPremiumRequests(ctx, req)
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			fmt.Printf("gRPC Client: GetAllPremiumRequests failed with code %s: %v\n", st.Code(), st.Message())
		} else {
			fmt.Printf("gRPC Client: GetAllPremiumRequests failed with non-gRPC error: %v\n", err)
		}
		return nil, err
	}
	fmt.Printf("gRPC Client: Successfully called GetAllPremiumRequests\n")
	return res, nil
}

func (c *grpcClient) ApprovePremiumRequest(ctx context.Context, req *pb.ApprovePremiumRequestRequest) (*pb.ApprovePremiumRequestResponse, error) {
	res, err := c.userServiceClient.ApprovePremiumRequest(ctx, req)
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			fmt.Printf("gRPC Client: ApprovePremiumRequest failed with code %s: %v\n", st.Code(), st.Message())
		} else {
			fmt.Printf("gRPC Client: ApprovePremiumRequest failed with non-gRPC error: %v\n", err)
		}
		return nil, err
	}
	fmt.Printf("gRPC Client: Successfully called ApprovePremiumRequest for ID %s\n", req.GetId())
	return res, nil
}

func (c *grpcClient) RejectPremiumRequest(ctx context.Context, req *pb.RejectPremiumRequestRequest) (*pb.RejectPremiumRequestResponse, error) {
	res, err := c.userServiceClient.RejectPremiumRequest(ctx, req)
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			fmt.Printf("gRPC Client: RejectPremiumRequest failed with code %s: %v\n", st.Code(), st.Message())
		} else {
			fmt.Printf("gRPC Client: RejectPremiumRequest failed with non-gRPC error: %v\n", err)
		}
		return nil, err
	}
	fmt.Printf("gRPC Client: Successfully called RejectPremiumRequest for ID %s\n", req.GetId())
	return res, nil
}

func (c *grpcClient) GetBlockedUserSummaries(ctx context.Context, req *pb.GetBlockedUserSummariesRequest) (*pb.GetBlockedUserSummariesResponse, error) {
	res, err := c.userServiceClient.GetBlockedUserSummaries(ctx, req)
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			fmt.Printf("gRPC Client: GetBlockedUserSummaries failed with code %s: %v\n", st.Code(), st.Message())
		} else {
			fmt.Printf("gRPC Client: GetBlockedUserSummaries failed with non-gRPC error: %v\n", err)
		}
		return nil, err
	}
	fmt.Printf("gRPC Client: Successfully called GetBlockedUserSummaries for user %s\n", req.GetUserId())
	return res, nil
}

func (c *grpcClient) GetSecurityQuestionByUserID(ctx context.Context, req *pbsecurity.GetSecurityQuestionByUserIdRequest) (*pbsecurity.GetSecurityQuestionByUserIdResponse, error) {
	resp, err := c.securityQuestionServiceClient.GetSecurityQuestionByUserID(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to get security question by user ID: %w", err)
	}
	return resp, nil
}

func (c *grpcClient) UpdatePassword(ctx context.Context, req *pb.UpdatePasswordRequest) (*pb.UpdatePasswordResponse, error) {
	res, err := c.userServiceClient.UpdatePassword(ctx, req)
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			fmt.Printf("gRPC Client: UpdatePassword failed with code %s: %v\n", st.Code(), st.Message())
		} else {
			fmt.Printf("gRPC Client: UpdatePassword failed with non-gRPC error: %v\n", err)
		}
		return nil, err
	}
	fmt.Printf("gRPC Client: Successfully called UpdatePassword for email %s\n", req.GetEmail())
	return res, nil
}

func (c *grpcClient) GetAllUserDetails(ctx context.Context, req *pb.GetAllUserDetailsRequest) (*pb.GetAllUserDetailsResponse, error) {
	res, err := c.userServiceClient.GetAllUserDetails(ctx, req)
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			fmt.Printf("gRPC Client: GetAllUserDetails failed with code %s: %v\n", st.Code(), st.Message())
		} else {
			fmt.Printf("gRPC Client: GetAllUserDetails failed with non-gRPC error: %v\n", err)
		}
		return nil, err
	}
	fmt.Printf("gRPC Client: Successfully called GetAllUserDetails, received %d users\n", len(res.GetUserDetails()))
	return res, nil
}

func (c *grpcClient) UpdateUserBan(ctx context.Context, req *pb.UpdateUserBanRequest) (*pb.UpdateUserBanResponse, error) {
	res, err := c.userServiceClient.UpdateUserBan(ctx, req)
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			fmt.Printf("gRPC Client: UpdateUserBan failed with code %s: %v\n", st.Code(), st.Message())
		} else {
			fmt.Printf("gRPC Client: UpdateUserBan failed with non-gRPC error: %v\n", err)
		}
		return nil, err
	}
	fmt.Printf("gRPC Client: Successfully called UpdateUserBan for user %s\n", req.GetId())
	return res, nil
}
