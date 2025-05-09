package user

import (
	"context"

	pbsecurity "github.com/Acad600-TPA/WEB-PL-242/proto/security_question"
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
	ToggleFollow(ctx context.Context, req *pb.ToggleFollowRequest) (*pb.ToggleFollowResponse, error)
	ToggleBlock(ctx context.Context, req *pb.ToggleBlockRequest) (*pb.ToggleBlockResponse, error)
	ReportUser(ctx context.Context, req *pb.ReportUserRequest) (*pb.ReportUserResponse, error)
	GetAllUsers(ctx context.Context, req *pb.GetAllUsersRequest) (*pb.GetUsersSummaryResponse, error)
	GetUsersSummary(ctx context.Context, req *pb.GetUsersSummaryRequest) (*pb.GetUsersSummaryResponse, error)
	CheckUsersBlocked(ctx context.Context, req *pb.CheckUsersBlockedRequest) (*pb.CheckUsersBlockedResponse, error)
	GetUserSettings(ctx context.Context, req *pb.GetUserSettingsRequest) (*pb.GetUserSettingsResponse, error)

	ToggleNotifyOnLike(ctx context.Context, req *pb.ToggleNotifyOnLikeRequest) (*pb.ToggleNotifyOnLikeResponse, error)
	ToggleNotifyOnRepost(ctx context.Context, req *pb.ToggleNotifyOnRepostRequest) (*pb.ToggleNotifyOnRepostResponse, error)
	ToggleNotifyOnFollow(ctx context.Context, req *pb.ToggleNotifyOnFollowRequest) (*pb.ToggleNotifyOnFollowResponse, error)
	ToggleNotifyOnMention(ctx context.Context, req *pb.ToggleNotifyOnMentionRequest) (*pb.ToggleNotifyOnMentionResponse, error)
	ToggleNotifyOnCommunity(ctx context.Context, req *pb.ToggleNotifyOnCommunityRequest) (*pb.ToggleNotifyOnCommunityResponse, error)

	ToggleAccountActivation(ctx context.Context, req *pb.ToggleAccountActivationRequest) (*pb.ToggleAccountActivationResponse, error)
	ToggleAccountPrivacy(ctx context.Context, req *pb.ToggleAccountPrivacyRequest) (*pb.ToggleAccountPrivacyResponse, error)

	// --- Premium Request Client Methods ---
	CreatePremiumRequest(ctx context.Context, req *pb.CreatePremiumRequestRequest) (*pb.CreatePremiumRequestResponse, error)
	GetPremiumRequestByID(ctx context.Context, req *pb.GetPremiumRequestByIDRequest) (*pb.GetPremiumRequestByIDResponse, error)
	GetPremiumRequestsByUserID(ctx context.Context, req *pb.GetPremiumRequestsByUserIDRequest) (*pb.GetPremiumRequestsResponse, error)
	GetPremiumRequestsByStatus(ctx context.Context, req *pb.GetPremiumRequestsByStatusRequest) (*pb.GetPremiumRequestsResponse, error)
	GetAllPremiumRequests(ctx context.Context, req *pb.GetAllPremiumRequestsRequest) (*pb.GetPremiumRequestsResponse, error)
	ApprovePremiumRequest(ctx context.Context, req *pb.ApprovePremiumRequestRequest) (*pb.ApprovePremiumRequestResponse, error)
	RejectPremiumRequest(ctx context.Context, req *pb.RejectPremiumRequestRequest) (*pb.RejectPremiumRequestResponse, error)

	GetBlockedUserSummaries(ctx context.Context, req *pb.GetBlockedUserSummariesRequest) (*pb.GetBlockedUserSummariesResponse, error)
	GetSecurityQuestionByUserID(ctx context.Context, req *pbsecurity.GetSecurityQuestionByUserIdRequest) (*pbsecurity.GetSecurityQuestionByUserIdResponse, error)
	UpdatePassword(ctx context.Context, req *pb.UpdatePasswordRequest) (*pb.UpdatePasswordResponse, error)
	GetAllUserDetails(ctx context.Context, req *pb.GetAllUserDetailsRequest) (*pb.GetAllUserDetailsResponse, error)
	UpdateUserBan(ctx context.Context, req *pb.UpdateUserBanRequest) (*pb.UpdateUserBanResponse, error)
}
