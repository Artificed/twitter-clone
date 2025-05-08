package content

import (
	"context"

	pb "github.com/Acad600-TPA/WEB-PL-242/proto/content"
)

type Client interface {
	GetThreadDisplays(ctx context.Context, req *pb.GetThreadDisplaysRequest) (*pb.GetThreadDisplaysResponse, error)
	GetCategories(ctx context.Context, req *pb.GetCategoriesRequest) (*pb.GetCategoriesResponse, error)
	CreateThread(ctx context.Context, req *pb.CreateThreadRequest) (*pb.CreateThreadResponse, error)
	GetTrendingHashtags(ctx context.Context, req *pb.GetTrendingHashtagsRequest) (*pb.GetTrendingHashtagsResponse, error)
	GetThreadDetails(ctx context.Context, req *pb.GetThreadDetailsRequest) (*pb.GetThreadDetailsResponse, error)
	DeleteThread(ctx context.Context, req *pb.DeleteThreadRequest) (*pb.DeleteThreadResponse, error)

	LikeThread(ctx context.Context, req *pb.LikeThreadRequest) (*pb.LikeThreadResponse, error)
	UnlikeThread(ctx context.Context, req *pb.UnlikeThreadRequest) (*pb.UnlikeThreadResponse, error)
	RepostThread(ctx context.Context, req *pb.RepostThreadRequest) (*pb.RepostThreadResponse, error)
	UnrepostThread(ctx context.Context, req *pb.UnrepostThreadRequest) (*pb.UnrepostThreadResponse, error)
	BookmarkThread(ctx context.Context, req *pb.BookmarkThreadRequest) (*pb.BookmarkThreadResponse, error)
	UnbookmarkThread(ctx context.Context, req *pb.UnbookmarkThreadRequest) (*pb.UnbookmarkThreadResponse, error)

	GetUserPosts(ctx context.Context, req *pb.GetUserPostsRequest) (*pb.GetUserPostsResponse, error)
	GetUserReplies(ctx context.Context, req *pb.GetUserRepliesRequest) (*pb.GetUserRepliesResponse, error)
	GetUserLikedThreads(ctx context.Context, req *pb.GetUserLikedThreadsRequest) (*pb.GetUserLikedThreadsResponse, error)
	GetUserThreadsWithMedia(ctx context.Context, req *pb.GetUserThreadsWithMediaRequest) (*pb.GetUserThreadsWithMediaResponse, error)
	GetUserBookmarkedThreads(ctx context.Context, req *pb.GetUserBookmarkedThreadsRequest) (*pb.GetUserBookmarkedThreadsResponse, error)
	IsItemReply(ctx context.Context, req *pb.IsItemReplyRequest) (*pb.IsItemReplyResponse, error)

	GetTopCommunityThreads(ctx context.Context, req *pb.GetTopCommunityThreadsRequest) (*pb.GetTopCommunityThreadsResponse, error)
	GetCommunityMediaItems(ctx context.Context, req *pb.GetCommunityMediaItemRequest) (*pb.GetCommunityMediaItemResponse, error)
	GetLatestCommunityThreads(ctx context.Context, req *pb.GetLatestCommunityThreadsRequest) (*pb.GetLatestCommunityThreadsResponse, error)
}
