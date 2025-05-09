package community

import (
	"context"

	pb "github.com/Acad600-TPA/WEB-PL-242/proto/community"
)

type Client interface {
	GetJoinedCommunities(ctx context.Context, req *pb.GetJoinedCommunitiesRequest) (*pb.GetJoinedCommunitiesResponse, error)
	GetAllCommunities(ctx context.Context, req *pb.GetAllCommunitiesRequest) (*pb.GetAllCommunitiesResponse, error)
	GetPendingJoinRequestCommunities(ctx context.Context, req *pb.GetPendingJoinRequestCommunitiesRequest) (*pb.GetPendingJoinRequestCommunitiesResponse, error)
	GetAllCommunityCategories(ctx context.Context, req *pb.GetAllCommunityCategoriesRequest) (*pb.GetAllCommunityCategoriesResponse, error)
	CreateJoinRequest(ctx context.Context, req *pb.CreateJoinRequestRequest) (*pb.CreateJoinRequestResponse, error)
	GetCommunityDetails(ctx context.Context, req *pb.GetCommunityDetailsRequest) (*pb.GetCommunityDetailsResponse, error)
	GetCommunityMembers(ctx context.Context, req *pb.GetCommunityMembersRequest) (*pb.GetCommunityMembersResponse, error)
	PromoteMember(ctx context.Context, req *pb.PromoteMemberRequest) (*pb.PromoteMemberResponse, error)
	DemoteModerator(ctx context.Context, req *pb.DemoteModeratorRequest) (*pb.DemoteModeratorResponse, error)
	UpdateJoinRequestStatus(ctx context.Context, req *pb.UpdateJoinRequestStatusRequest) (*pb.UpdateJoinRequestStatusResponse, error)
	GetTopMembers(ctx context.Context, req *pb.GetTopMembersRequest) (*pb.GetTopMembersResponse, error)
	GetCommunityAbout(ctx context.Context, req *pb.GetCommunityAboutRequest) (*pb.GetCommunityAboutResponse, error)
	GetJoinRequests(ctx context.Context, req *pb.GetJoinRequestsRequest) (*pb.GetJoinRequestsResponse, error)

	// New RPCs for community category and proposals
	GetCommunityCategory(ctx context.Context, req *pb.GetCommunityCategoryRequest) (*pb.GetCommunityCategoryResponse, error)
	CreateCommunityProposal(ctx context.Context, req *pb.CreateCommunityProposalRequest) (*pb.CreateCommunityProposalResponse, error)
	GetCommunityProposal(ctx context.Context, req *pb.GetCommunityProposalRequest) (*pb.GetCommunityProposalResponse, error)
	UpdateCommunityProposal(ctx context.Context, req *pb.UpdateCommunityProposalRequest) (*pb.UpdateCommunityProposalResponse, error)
}
