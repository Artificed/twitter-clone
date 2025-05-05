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

func (c *grpcClient) GetChatParticipants(ctx context.Context, req *chatpb.GetChatParticipantsRequest, opts ...grpc.CallOption) (*chatpb.GetChatParticipantsResponse, error) {
	res, err := c.chatServiceClient.GetChatParticipants(ctx, req, opts...) 
	if err != nil {
		c.logger.Error("gRPC Client: GetChatParticipants failed", zap.Error(err), zap.String("chatID", req.GetChatId()))
		return nil, err
	}

	return res, nil
}

func (c *grpcClient) SendMessage(ctx context.Context, req *chatpb.SendMessageRequest, opts ...grpc.CallOption) (*chatpb.SendMessageResponse, error) {
	res, err := c.chatServiceClient.SendMessage(ctx, req)
	if err != nil {
		c.logger.Error("gRPC Client: SendMessage failed",
			zap.Error(err),
			zap.String("chatID", req.GetChatId()),
			zap.String("senderID", req.GetSenderId()),
			zap.String("mediaType", req.GetMediaType()),
		)
		return nil, err
	}

	c.logger.Info("gRPC Client: SendMessage successful",
		zap.String("chatID", req.GetChatId()),
		zap.String("senderID", req.GetSenderId()),
		zap.String("messageID", res.GetMessageId()),
	)
	return res, nil
}