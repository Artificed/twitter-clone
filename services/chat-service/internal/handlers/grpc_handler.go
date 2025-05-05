package handlers

import (
	"context"

	pb "github.com/Acad600-TPA/WEB-PL-242/proto/chat"
	userClient "github.com/Acad600-TPA/WEB-PL-242/services/chat-service/internal/client/user"
	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/internal/services"
	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/pkg/logging"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ChatGRPCHandler struct {
	pb.UnimplementedChatServiceServer
	chatService *services.ChatService
	userClient  userClient.Client
	logger      *zap.Logger
}

func NewGrpcHandler(chatService *services.ChatService, userClient userClient.Client) *ChatGRPCHandler {
	return &ChatGRPCHandler{
		chatService: chatService,
		userClient:  userClient,
		logger:      logging.GetLogger().Named("GrpcHandler"),
	}
}

func (h *ChatGRPCHandler) GetChatParticipants(ctx context.Context, req *pb.GetChatParticipantsRequest) (*pb.GetChatParticipantsResponse, error) {
	chatID := req.GetChatId()
	h.logger.Info("gRPC GetChatParticipants called", zap.String("chatID", chatID))

	if chatID == "" {
		return nil, status.Error(codes.InvalidArgument, "chat_id is required")
	}

	participants, err := h.chatService.GetChatParticipants(ctx, chatID)
	if err != nil {
		h.logger.Error("Failed to get participants from repository", zap.Error(err), zap.String("chatID", chatID))
		return nil, status.Error(codes.Internal, "Failed to retrieve chat participants")
	}

	if len(participants) == 0 {
		h.logger.Info("No participants found for chat", zap.String("chatID", chatID))
		return &pb.GetChatParticipantsResponse{Participants: []*pb.UserSummary{}}, nil
	}

	userIDs := make([]string, 0, len(participants))
	for _, p := range participants {
		userIDs = append(userIDs, p.UserID)
	}

	if h.userClient == nil {
		h.logger.Error("User service client is not initialized")
		return nil, status.Error(codes.Internal, "Internal configuration error: user service client unavailable")
	}

	userSummariesFromClient, err := h.userClient.GetUsersSummary(ctx, userIDs)
	if err != nil {
		return nil, status.Error(codes.Internal, "Failed to retrieve participant details")
	}

	userSummaryMap := make(map[string]*pb.UserSummary, len(userSummariesFromClient))
	for _, summaryFromClient := range userSummariesFromClient {
		if summaryFromClient != nil {
			chatProtoSummary := &pb.UserSummary{
				Id:              summaryFromClient.Id,
				Name:            summaryFromClient.Name,
				Username:        summaryFromClient.Username,
				ProfileImageUrl: summaryFromClient.ProfileImageUrl,
				IsVerified:      summaryFromClient.IsVerified,
			}
			userSummaryMap[summaryFromClient.Id] = chatProtoSummary
		}
	}

	responseParticipants := make([]*pb.UserSummary, 0, len(participants))
	for _, p := range participants {
		if summary, ok := userSummaryMap[p.UserID]; ok {
			responseParticipants = append(responseParticipants, &pb.UserSummary{
				Id:              summary.Id,
				Name:            summary.Name,
				Username:        summary.Username,
				ProfileImageUrl: summary.ProfileImageUrl,
				IsVerified:      summary.IsVerified,
			})
		} else {
			h.logger.Warn("User summary not found for participant", zap.String("userID", p.UserID), zap.String("chatID", chatID))
		}
	}

	h.logger.Info("Successfully retrieved chat participants", zap.String("chatID", chatID), zap.Int("count", len(responseParticipants)))
	return &pb.GetChatParticipantsResponse{Participants: responseParticipants}, nil
}
