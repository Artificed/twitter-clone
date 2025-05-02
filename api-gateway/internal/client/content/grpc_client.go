package content

import (
	"context"
	"fmt"

	pb "github.com/Acad600-TPA/WEB-PL-242/proto/content"
	"google.golang.org/grpc"
)

type grpcClient struct {
	contentServiceClient pb.ContentServiceClient
}

func NewContentGRPCClient(conn *grpc.ClientConn) Client {
	return &grpcClient{
		contentServiceClient: pb.NewContentServiceClient(conn),
	}
}

func (c *grpcClient) GetThreadDisplays(ctx context.Context, req *pb.GetThreadDisplaysRequest) (*pb.GetThreadDisplaysResponse, error) {
	res, err := c.contentServiceClient.GetThreadDisplays(ctx, req)
	if err != nil {
		fmt.Printf("gRPC Client: GetThreadDisplays failed: %v\n", err)
		return nil, err
	}
	return res, nil
}

func (c *grpcClient) GetCategories(ctx context.Context, req *pb.GetCategoriesRequest) (*pb.GetCategoriesResponse, error) {
	res, err := c.contentServiceClient.GetCategories(ctx, req)
	if err != nil {
		fmt.Printf("gRPC Client: GetCategories failed: %v\n", err)
		return nil, err
	}
	return res, nil
}

func (c *grpcClient) CreateThread(ctx context.Context, req *pb.CreateThreadRequest) (*pb.CreateThreadResponse, error) {
	res, err := c.contentServiceClient.CreateThread(ctx, req)
	if err != nil {
		fmt.Printf("gRPC Client: CreateThread failed: %v\n", err)
		return nil, err
	}
	return res, nil
}

func (c *grpcClient) GetTrendingHashtags(ctx context.Context, req *pb.GetTrendingHashtagsRequest) (*pb.GetTrendingHashtagsResponse, error) {
    res, err := c.contentServiceClient.GetTrendingHashtags(ctx, req)
    if err != nil {
        fmt.Printf("gRPC Client: GetTrendingHashtags failed: %v\n", err)
        return nil, err
    }
    return res, nil
}