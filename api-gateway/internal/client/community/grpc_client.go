package community

import (
	"context"

	"github.com/Acad600-TPA/WEB-PL-242/api-gateway/pkg/logging"
	pb "github.com/Acad600-TPA/WEB-PL-242/proto/community"
	"go.uber.org/zap"
	"google.golang.org/grpc"
)

type grpcClient struct {
	communityServiceClient pb.CommunityServiceClient
	logger                 *zap.Logger
}

// NewCommunityGRPCClient creates a new gRPC client for the community service.
func NewCommunityGRPCClient(conn *grpc.ClientConn) Client {
	return &grpcClient{
		communityServiceClient: pb.NewCommunityServiceClient(conn),
		logger:                 logging.GetLogger(),
	}
}

func (c *grpcClient) GetJoinedCommunities(ctx context.Context, req *pb.GetJoinedCommunitiesRequest) (*pb.GetJoinedCommunitiesResponse, error) {
	res, err := c.communityServiceClient.GetJoinedCommunities(ctx, req)
	if err != nil {
		c.logger.Error("gRPC Client: GetJoinedCommunities failed", zap.Error(err), zap.String("user_id", req.GetUserId()))
		return nil, err
	}
	return res, nil
}

func (c *grpcClient) GetAllCommunities(ctx context.Context, req *pb.GetAllCommunitiesRequest) (*pb.GetAllCommunitiesResponse, error) {
	res, err := c.communityServiceClient.GetAllCommunities(ctx, req)
	if err != nil {
		c.logger.Error("gRPC Client: GetAllCommunities failed", zap.Error(err))
		return nil, err
	}
	return res, nil
}

func (c *grpcClient) GetPendingJoinRequestCommunities(ctx context.Context, req *pb.GetPendingJoinRequestCommunitiesRequest) (*pb.GetPendingJoinRequestCommunitiesResponse, error) {
	res, err := c.communityServiceClient.GetPendingJoinRequestCommunities(ctx, req)
	if err != nil {
		c.logger.Error("gRPC Client: GetPendingJoinRequestCommunities failed", zap.Error(err), zap.String("user_id", req.GetUserId()))
		return nil, err
	}
	return res, nil
}

func (c *grpcClient) GetAllCommunityCategories(ctx context.Context, req *pb.GetAllCommunityCategoriesRequest) (*pb.GetAllCommunityCategoriesResponse, error) {
	res, err := c.communityServiceClient.GetAllCommunityCategories(ctx, req)
	if err != nil {
		c.logger.Error("gRPC Client: GetAllCommunityCategories failed", zap.Error(err))
		return nil, err
	}
	return res, nil
}

func (c *grpcClient) CreateJoinRequest(ctx context.Context, req *pb.CreateJoinRequestRequest) (*pb.CreateJoinRequestResponse, error) {
	res, err := c.communityServiceClient.CreateJoinRequest(ctx, req)
	if err != nil {
		c.logger.Error("gRPC Client: CreateJoinRequest failed", zap.Error(err), zap.String("user_id", req.GetUserId()), zap.String("community_id", req.GetCommunityId()))
		return nil, err
	}
	return res, nil
}
