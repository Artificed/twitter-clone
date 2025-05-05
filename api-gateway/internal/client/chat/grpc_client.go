package chat

import (
	"context"
	"github.com/Acad600-TPA/WEB-PL-242/api-gateway/pkg/logging"
	chatpb "github.com/Acad600-TPA/WEB-PL-242/proto/chat"
	"go.uber.org/zap" 
	"google.golang.org/grpc"
)

type grpcClient struct {
	chatServiceClient chatpb.ChatServiceClient 
	logger            *zap.Logger              
}

func NewChatGRPCClient(conn *grpc.ClientConn) Client {
	return &grpcClient{
		chatServiceClient: chatpb.NewChatServiceClient(conn),
		logger:            logging.GetLogger().Named("ChatGRPCClient"),
	}
}

func (c *grpcClient) GetChatParticipants(ctx context.Context, req *chatpb.GetChatParticipantsRequest) (*chatpb.GetChatParticipantsResponse, error) {
	res, err := c.chatServiceClient.GetChatParticipants(ctx, req)
	if err != nil {
		c.logger.Error("gRPC Client: GetChatParticipants failed", zap.Error(err), zap.String("chatID", req.GetChatId()))
		return nil, err
	}

	return res, nil
}