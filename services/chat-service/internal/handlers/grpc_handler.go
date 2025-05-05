package handlers

import (
	"context"
	"time"

	pb "github.com/Acad600-TPA/WEB-PL-242/proto/chat"
	userClient "github.com/Acad600-TPA/WEB-PL-242/services/chat-service/internal/client/user"
	dbModels "github.com/Acad600-TPA/WEB-PL-242/services/chat-service/internal/models"
	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/internal/services"
	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/internal/websocket"
	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/pkg/logging"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ChatGRPCHandler struct {
	pb.UnimplementedChatServiceServer
	chatService *services.ChatService
	userClient  userClient.Client
	hub         *websocket.Hub
	logger      *zap.Logger
}

func NewGrpcHandler(chatService *services.ChatService, userClient userClient.Client, hub *websocket.Hub) *ChatGRPCHandler {
	return &ChatGRPCHandler{
		chatService: chatService,
		userClient:  userClient,
		hub:         hub,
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
		h.logger.Error("Failed to get participants via service", zap.Error(err), zap.String("chatID", chatID))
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
		h.logger.Error("Failed to get user summaries from user client", zap.Error(err), zap.Strings("userIDs", userIDs))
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
			responseParticipants = append(responseParticipants, summary)
		} else {
			h.logger.Warn("User summary not found for participant during gRPC response construction", zap.String("userID", p.UserID), zap.String("chatID", chatID))
		}
	}

	h.logger.Info("Successfully retrieved chat participants", zap.String("chatID", chatID), zap.Int("count", len(responseParticipants)))
	return &pb.GetChatParticipantsResponse{Participants: responseParticipants}, nil
}

func (h *ChatGRPCHandler) SendMessage(ctx context.Context, req *pb.SendMessageRequest) (*pb.SendMessageResponse, error) {
	chatID := req.GetChatId()
	senderID := req.GetSenderId()
	mediaURL := req.GetMediaUrl()
	mediaTypeStr := req.GetMediaType()
	content := req.GetContent()

	h.logger.Info("gRPC SendMessage called",
		zap.String("chatID", chatID),
		zap.String("senderID", senderID),
		zap.String("mediaURL", mediaURL),
		zap.String("mediaType", mediaTypeStr),
		zap.String("content", content),
	)

	if chatID == "" || senderID == "" {
		return nil, status.Error(codes.InvalidArgument, "chat_id and sender_id are required")
	}
	if mediaURL == "" || mediaTypeStr == "" {
		return nil, status.Error(codes.InvalidArgument, "media_url and media_type are required for media messages")
	}

	var mediaType dbModels.MediaType
	switch mediaTypeStr {
	case string(dbModels.MediaTypeImage):
		mediaType = dbModels.MediaTypeImage
	case string(dbModels.MediaTypeVideo):
		mediaType = dbModels.MediaTypeVideo
	case string(dbModels.MediaTypeGIF):
		mediaType = dbModels.MediaTypeGIF
	default:
		return nil, status.Errorf(codes.InvalidArgument, "invalid media_type: %s", mediaTypeStr)
	}

	isParticipant, err := h.chatService.IsUserParticipant(ctx, chatID, senderID)
	if err != nil {
		h.logger.Error("Failed to check participant status", zap.Error(err), zap.String("chatID", chatID), zap.String("userID", senderID))
		return nil, status.Error(codes.Internal, "Failed to validate chat participation")
	}
	if !isParticipant {
		h.logger.Warn("User attempted to send message to chat they are not part of", zap.String("chatID", chatID), zap.String("userID", senderID))
		return nil, status.Error(codes.PermissionDenied, "Sender is not a participant in this chat")
	}

	newMessage := &dbModels.Message{
		ChatID:    chatID,
		SenderID:  senderID,
		MediaURL:  &mediaURL,
		MediaType: &mediaType,
	}
	if content != "" {
		newMessage.Content = &content
	}

	savedMessage, err := h.chatService.SaveMessage(ctx, newMessage)
	if err != nil {
		h.logger.Error("Failed to save message", zap.Error(err), zap.String("chatID", chatID), zap.String("senderID", senderID))
		return nil, status.Error(codes.Internal, "Failed to save message")
	}
	h.logger.Debug("Message saved successfully via gRPC", zap.String("messageID", savedMessage.ID))

	go func() {
		bgCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		err := h.chatService.UpdateLastMessageTimestamp(bgCtx, chatID, savedMessage.CreatedAt)
		if err != nil {
			h.logger.Error("Failed to update chat last message timestamp (async)", zap.Error(err), zap.String("chatID", chatID))
		} else {
			h.logger.Debug("Updated chat last message timestamp (async)", zap.String("chatID", chatID))
		}
	}()

	senderSummaries, err := h.userClient.GetUsersSummary(ctx, []string{senderID})
	if err != nil {
		h.logger.Error("Failed to get sender summary for broadcast", zap.Error(err), zap.String("senderID", senderID))
	}

	var wsSenderSummary *websocket.UserSummary
	if len(senderSummaries) > 0 && senderSummaries[0] != nil {
		s := senderSummaries[0]
		wsSenderSummary = &websocket.UserSummary{
			ID:              s.Id,
			Name:            s.Name,
			Username:        s.Username,
			ProfileImageURL: s.ProfileImageUrl,
			IsVerified:      s.IsVerified,
		}
	} else {
		h.logger.Warn("Sender summary not found for broadcast", zap.String("senderID", senderID))
		wsSenderSummary = &websocket.UserSummary{ID: senderID, Username: "Unknown"}
	}

	h.hub.BroadcastNewMessage(ctx, savedMessage, wsSenderSummary)

	return &pb.SendMessageResponse{
		MessageId: savedMessage.ID,
		Timestamp: savedMessage.CreatedAt.Format(time.RFC3339),
	}, nil
}
