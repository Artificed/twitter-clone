package chat

import (
	"context"

	chatpb "github.com/Acad600-TPA/WEB-PL-242/proto/chat"
)

type Client interface {
	GetChatParticipants(ctx context.Context, req *chatpb.GetChatParticipantsRequest) (*chatpb.GetChatParticipantsResponse, error)
}
