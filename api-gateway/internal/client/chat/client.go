package chat

import (
	"context"

	chatpb "github.com/Acad600-TPA/WEB-PL-242/proto/chat"
	"google.golang.org/grpc"
)

type Client interface {
	GetChatParticipants(ctx context.Context, in *chatpb.GetChatParticipantsRequest, opts ...grpc.CallOption) (*chatpb.GetChatParticipantsResponse, error)
	SendMessage(ctx context.Context, in *chatpb.SendMessageRequest, opts ...grpc.CallOption) (*chatpb.SendMessageResponse, error) 
}

type chatClient struct {
	client chatpb.ChatServiceClient
}

func NewClient(conn *grpc.ClientConn) Client {
	return &chatClient{
		client: chatpb.NewChatServiceClient(conn),
	}
}

func (c *chatClient) GetChatParticipants(ctx context.Context, in *chatpb.GetChatParticipantsRequest, opts ...grpc.CallOption) (*chatpb.GetChatParticipantsResponse, error) {
	return c.client.GetChatParticipants(ctx, in, opts...)
}

func (c *chatClient) SendMessage(ctx context.Context, in *chatpb.SendMessageRequest, opts ...grpc.CallOption) (*chatpb.SendMessageResponse, error) {
	return c.client.SendMessage(ctx, in, opts...)
}