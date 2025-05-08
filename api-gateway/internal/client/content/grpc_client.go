package content

import (
	"context"

	"github.com/Acad600-TPA/WEB-PL-242/api-gateway/pkg/logging"
	pb "github.com/Acad600-TPA/WEB-PL-242/proto/content"
	"go.uber.org/zap"
	"google.golang.org/grpc"
)

type grpcClient struct {
	contentServiceClient pb.ContentServiceClient
	logger               *zap.Logger
}

func NewContentGRPCClient(conn *grpc.ClientConn) Client {
	return &grpcClient{
		contentServiceClient: pb.NewContentServiceClient(conn),
		logger:               logging.GetLogger(),
	}
}

func (c *grpcClient) GetThreadDisplays(ctx context.Context, req *pb.GetThreadDisplaysRequest) (*pb.GetThreadDisplaysResponse, error) {
	res, err := c.contentServiceClient.GetThreadDisplays(ctx, req)
	if err != nil {
		c.logger.Error("gRPC Client: GetThreadDisplays failed", zap.Error(err))
		return nil, err
	}
	return res, nil
}

func (c *grpcClient) GetCategories(ctx context.Context, req *pb.GetCategoriesRequest) (*pb.GetCategoriesResponse, error) {
	res, err := c.contentServiceClient.GetCategories(ctx, req)
	if err != nil {
		c.logger.Error("gRPC Client: GetCategories failed", zap.Error(err))
		return nil, err
	}
	return res, nil
}

func (c *grpcClient) CreateThread(ctx context.Context, req *pb.CreateThreadRequest) (*pb.CreateThreadResponse, error) {
	res, err := c.contentServiceClient.CreateThread(ctx, req)
	if err != nil {
		c.logger.Error("gRPC Client: CreateThread failed", zap.Error(err))
		return nil, err
	}
	return res, nil
}

func (c *grpcClient) GetTrendingHashtags(ctx context.Context, req *pb.GetTrendingHashtagsRequest) (*pb.GetTrendingHashtagsResponse, error) {
	res, err := c.contentServiceClient.GetTrendingHashtags(ctx, req)
	if err != nil {
		c.logger.Error("gRPC Client: GetTrendingHashtags failed", zap.Error(err))
		return nil, err
	}
	return res, nil
}

// --- Thread Detail Client Method ---

func (c *grpcClient) GetThreadDetails(ctx context.Context, req *pb.GetThreadDetailsRequest) (*pb.GetThreadDetailsResponse, error) {
	res, err := c.contentServiceClient.GetThreadDetails(ctx, req)
	if err != nil {
		c.logger.Error("gRPC Client: GetThreadDetails failed", zap.Error(err), zap.String("threadID", req.ThreadId))
		return nil, err
	}
	return res, nil
}

// --- Interaction Client Methods ---

func (c *grpcClient) LikeThread(ctx context.Context, req *pb.LikeThreadRequest) (*pb.LikeThreadResponse, error) {
	res, err := c.contentServiceClient.LikeThread(ctx, req)
	if err != nil {
		c.logger.Error("gRPC Client: LikeThread failed", zap.Error(err), zap.String("threadID", req.ThreadId), zap.String("userID", req.UserId))
		return nil, err
	}
	return res, nil
}

func (c *grpcClient) UnlikeThread(ctx context.Context, req *pb.UnlikeThreadRequest) (*pb.UnlikeThreadResponse, error) {
	res, err := c.contentServiceClient.UnlikeThread(ctx, req)
	if err != nil {
		c.logger.Error("gRPC Client: UnlikeThread failed", zap.Error(err), zap.String("threadID", req.ThreadId), zap.String("userID", req.UserId))
		return nil, err
	}
	return res, nil
}

func (c *grpcClient) RepostThread(ctx context.Context, req *pb.RepostThreadRequest) (*pb.RepostThreadResponse, error) {
	res, err := c.contentServiceClient.RepostThread(ctx, req)
	if err != nil {
		c.logger.Error("gRPC Client: RepostThread failed", zap.Error(err), zap.String("threadID", req.ThreadId), zap.String("userID", req.UserId))
		return nil, err
	}
	return res, nil
}

func (c *grpcClient) UnrepostThread(ctx context.Context, req *pb.UnrepostThreadRequest) (*pb.UnrepostThreadResponse, error) {
	res, err := c.contentServiceClient.UnrepostThread(ctx, req)
	if err != nil {
		c.logger.Error("gRPC Client: UnrepostThread failed", zap.Error(err), zap.String("threadID", req.ThreadId), zap.String("userID", req.UserId))
		return nil, err
	}
	return res, nil
}

func (c *grpcClient) BookmarkThread(ctx context.Context, req *pb.BookmarkThreadRequest) (*pb.BookmarkThreadResponse, error) {
	res, err := c.contentServiceClient.BookmarkThread(ctx, req)
	if err != nil {
		c.logger.Error("gRPC Client: BookmarkThread failed", zap.Error(err), zap.String("threadID", req.ThreadId), zap.String("userID", req.UserId))
		return nil, err
	}
	return res, nil
}

func (c *grpcClient) UnbookmarkThread(ctx context.Context, req *pb.UnbookmarkThreadRequest) (*pb.UnbookmarkThreadResponse, error) {
	res, err := c.contentServiceClient.UnbookmarkThread(ctx, req)
	if err != nil {
		c.logger.Error("gRPC Client: UnbookmarkThread failed", zap.Error(err), zap.String("threadID", req.ThreadId), zap.String("userID", req.UserId))
		return nil, err
	}
	return res, nil
}

func (c *grpcClient) GetUserPosts(ctx context.Context, req *pb.GetUserPostsRequest) (*pb.GetUserPostsResponse, error) {
	res, err := c.contentServiceClient.GetUserPosts(ctx, req)
	if err != nil {
		c.logger.Error("gRPC Client: GetUserPosts failed", zap.Error(err), zap.String("targetUserID", req.TargetUserId))
		return nil, err
	}
	return res, nil
}

func (c *grpcClient) GetUserReplies(ctx context.Context, req *pb.GetUserRepliesRequest) (*pb.GetUserRepliesResponse, error) {
	res, err := c.contentServiceClient.GetUserReplies(ctx, req)
	if err != nil {
		c.logger.Error("gRPC Client: GetUserReplies failed", zap.Error(err), zap.String("targetUserID", req.TargetUserId))
		return nil, err
	}
	return res, nil
}

func (c *grpcClient) GetUserLikedThreads(ctx context.Context, req *pb.GetUserLikedThreadsRequest) (*pb.GetUserLikedThreadsResponse, error) {
	res, err := c.contentServiceClient.GetUserLikedThreads(ctx, req)
	if err != nil {
		c.logger.Error("gRPC Client: GetUserLikedThreads failed", zap.Error(err), zap.String("targetUserID", req.TargetUserId))
		return nil, err
	}
	return res, nil
}

func (c *grpcClient) GetUserThreadsWithMedia(ctx context.Context, req *pb.GetUserThreadsWithMediaRequest) (*pb.GetUserThreadsWithMediaResponse, error) {
	res, err := c.contentServiceClient.GetUserThreadsWithMedia(ctx, req)
	if err != nil {
		c.logger.Error("gRPC Client: GetUserThreadsWithMedia failed", zap.Error(err), zap.String("targetUserID", req.TargetUserId))
		return nil, err
	}
	return res, nil
}

func (c *grpcClient) DeleteThread(ctx context.Context, req *pb.DeleteThreadRequest) (*pb.DeleteThreadResponse, error) {
	res, err := c.contentServiceClient.DeleteThread(ctx, req)
	if err != nil {
		c.logger.Error("gRPC Client: DeleteThread failed", zap.Error(err), zap.String("threadID", req.ThreadId), zap.String("userID", req.UserId))
		return nil, err
	}
	return res, nil
}

func (c *grpcClient) GetUserBookmarkedThreads(ctx context.Context, req *pb.GetUserBookmarkedThreadsRequest) (*pb.GetUserBookmarkedThreadsResponse, error) {
	res, err := c.contentServiceClient.GetUserBookmarkedThreads(ctx, req)
	if err != nil {
		c.logger.Error("gRPC Client: GetUserBookmarkedThreads failed", zap.Error(err), zap.String("userID", req.UserId))
		return nil, err
	}
	return res, nil
}

func (c *grpcClient) IsItemReply(ctx context.Context, req *pb.IsItemReplyRequest) (*pb.IsItemReplyResponse, error) {
	res, err := c.contentServiceClient.IsItemReply(ctx, req)
	if err != nil {
		c.logger.Error("gRPC Client: IsItemReply failed", zap.Error(err), zap.String("itemID", req.ItemId))
		return nil, err
	}
	return res, nil
}

func (c *grpcClient) GetTopCommunityThreads(ctx context.Context, req *pb.GetTopCommunityThreadsRequest) (*pb.GetTopCommunityThreadsResponse, error) {
	res, err := c.contentServiceClient.GetTopCommunityThreads(ctx, req)
	if err != nil {
		c.logger.Error("gRPC Client: GetTopCommunityThreads failed", zap.Error(err))
		return nil, err
	}
	return res, nil
}

func (c *grpcClient) GetCommunityMediaItems(ctx context.Context, req *pb.GetCommunityMediaItemRequest) (*pb.GetCommunityMediaItemResponse, error) {
	res, err := c.contentServiceClient.GetCommunityMediaItems(ctx, req)
	if err != nil {
		c.logger.Error("gRPC Client: GetCommunityMediaItems failed", zap.Error(err))
		return nil, err
	}
	return res, nil
}

func (c *grpcClient) GetLatestCommunityThreads(ctx context.Context, req *pb.GetLatestCommunityThreadsRequest) (*pb.GetLatestCommunityThreadsResponse, error) {
	res, err := c.contentServiceClient.GetLatestCommunityThreads(ctx, req)
	if err != nil {
		c.logger.Error("gRPC Client: GetLatestCommunityThreads failed", zap.Error(err))
		return nil, err
	}
	return res, nil
}
