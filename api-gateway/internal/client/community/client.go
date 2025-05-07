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
}
