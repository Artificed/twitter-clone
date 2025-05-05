package handlers

import (
	"net/http"
	"net/url"

	"github.com/Acad600-TPA/WEB-PL-242/api-gateway/config"
	"github.com/Acad600-TPA/WEB-PL-242/api-gateway/internal/client/chat"
	chatdto "github.com/Acad600-TPA/WEB-PL-242/api-gateway/internal/dtos/chats"
	"github.com/Acad600-TPA/WEB-PL-242/api-gateway/internal/utils"
	chatpb "github.com/Acad600-TPA/WEB-PL-242/proto/chat"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ChatHandler struct {
	chatClient     chat.Client
	chatServiceURL *url.URL
	logger         *zap.Logger
}

func NewChatHandler(conf *config.Config, chatClient chat.Client, logger *zap.Logger) *ChatHandler {
	chatURL, err := url.Parse(conf.ChatServiceAddress)
	if err != nil {
		logger.Fatal("Failed to parse chat service address", zap.Error(err), zap.String("address", conf.ChatServiceAddress))
	}
	return &ChatHandler{
		chatClient:     chatClient,
		chatServiceURL: chatURL,
		logger:         logger,
	}
}

// GetChatParticipants godoc
// @Summary Get Chat Participants
// @Description Retrieves the list of participants for a specific chat.
// @Tags chats
// @Produce json
// @Param chat_id path string true "The UUID of the chat"
// @Security BearerAuth
// @Success 200 {object} chatdto.GetChatParticipantsResponse "List of chat participants"
// @Failure 400 {object} map[string]string "error": "Invalid chat ID format" or gRPC InvalidArgument
// @Failure 401 {object} map[string]string "error": "Unauthorized" // If viewer ID is missing or user is not a participant
// @Failure 404 {object} map[string]string "error": "Chat not found" // From gRPC NotFound
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Failure 503 {object} map[string]string "error": "Chat service unavailable"
// @Router /chats/{chat_id}/participants [get]
func (h *ChatHandler) GetChatParticipants(c *gin.Context) {
	chatID := c.Param("chat_id")
	if chatID == "" {
		h.logger.Warn("GetChatParticipants: Missing chat_id parameter")
		c.JSON(http.StatusBadRequest, gin.H{"error": "Chat ID path parameter is required"})
		return
	}

	grpcReq := &chatpb.GetChatParticipantsRequest{
		ChatId: chatID,
	}

	res, err := h.chatClient.GetChatParticipants(c.Request.Context(), grpcReq)
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			switch st.Code() {
			case codes.InvalidArgument:
				h.logger.Warn("GetChatParticipants: Invalid argument", zap.String("chatID", chatID), zap.String("grpcMessage", st.Message()))
				c.JSON(http.StatusBadRequest, gin.H{"error": st.Message()})
			case codes.NotFound:
				h.logger.Info("GetChatParticipants: Chat not found", zap.String("chatID", chatID))
				c.JSON(http.StatusNotFound, gin.H{"error": "Chat not found"})
			case codes.PermissionDenied:
				h.logger.Warn("GetChatParticipants: Permission denied", zap.String("chatID", chatID))
				c.JSON(http.StatusForbidden, gin.H{"error": "Access denied: You are not a participant of this chat"})
			case codes.Unauthenticated:
				h.logger.Warn("GetChatParticipants: Unauthenticated", zap.String("chatID", chatID))
				c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			case codes.Unavailable:
				h.logger.Error("GetChatParticipants: Chat service unavailable", zap.String("chatID", chatID), zap.Error(err))
				c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Chat service is temporarily unavailable"})
			default:
				h.logger.Error("GetChatParticipants: Unexpected gRPC error", zap.String("chatID", chatID), zap.Error(err), zap.String("grpcCode", st.Code().String()))
				c.JSON(http.StatusInternalServerError, gin.H{"error": "An unexpected error occurred communicating with the chat service"})
			}
		} else {
			h.logger.Error("GetChatParticipants: Non-gRPC error", zap.String("chatID", chatID), zap.Error(err))
			c.JSON(http.StatusInternalServerError, gin.H{"error": "An internal server error occurred"})
		}
		return
	}

	participantsDTO := make([]chatdto.UserSummary, 0, len(res.Participants))
	for _, participantProto := range res.Participants {
		participantsDTO = append(participantsDTO, chatdto.UserSummary{
			ID:              participantProto.Id,
			Name:            participantProto.Name,
			Username:        participantProto.Username,
			ProfileImageUrl: participantProto.ProfileImageUrl,
			IsVerified:      participantProto.IsVerified,
		})
	}

	responseDTO := chatdto.GetChatParticipantsResponse{
		Participants: participantsDTO,
	}

	h.logger.Info("GetChatParticipants: Successfully retrieved participants", zap.String("chatID", chatID), zap.Int("count", len(participantsDTO)))
	c.JSON(http.StatusOK, responseDTO)
}

func (h *ChatHandler) UploadMedia(c *gin.Context) {
	userIDVal, exists := c.Get("user_id")
	if !exists {
		h.logger.Warn("UploadMedia: User ID not found in context")
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized: User ID missing."})
		return
	}
	userIDStr, ok := userIDVal.(string)
	if !ok || userIDStr == "" {
		h.logger.Warn("UploadMedia: Invalid User ID type in context", zap.Any("userIDValue", userIDVal))
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized: Invalid User ID."})
		return
	}

	chatID := c.Param("chat_id")
	if chatID == "" {
		h.logger.Warn("UploadMedia: Missing chat_id parameter", zap.String("userID", userIDStr))
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "Bad Request: Missing chat_id parameter."})
		return
	}

	file, err := c.FormFile("mediaFile")
	if err != nil {
		h.logger.Warn("UploadMedia: Failed to retrieve mediaFile", zap.Error(err))
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "Bad Request: Media file is required."})
		return
	}

	h.logger.Info("chat_id: ", zap.String("id: ", chatID))
	h.logger.Info("user_id: ", zap.String("id: ", userIDStr))
	h.logger.Info("file: ", zap.String("id: ", file.Filename))

	fileType := utils.InferMediaType(file.Filename)
	h.logger.Info("fileType: ", zap.String("fileType: ", fileType))

	url, err := utils.UploadImageToSupabase(file, file.Filename)
	if err != nil {
		h.logger.Warn("Failed to upload to supabase", zap.Error(err))
	}
	h.logger.Info("URL: ", zap.String("URL: ", url))

	sendMessageReq := &chatpb.SendMessageRequest{
		ChatId:    chatID,
		SenderId:  userIDStr,
		MediaUrl:  url,
		MediaType: fileType,
	}

	ctx := c.Request.Context()
	res, err := h.chatClient.SendMessage(ctx, sendMessageReq)
	if err != nil {
		h.logger.Error("UploadMedia: Failed to send message via gRPC",
			zap.String("chatID", chatID),
			zap.String("userID", userIDStr),
			zap.Error(err),
		)
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Failed to send media message."})
		return
	}

	h.logger.Info("UploadMedia: Successfully sent media message via gRPC",
		zap.String("chatID", chatID),
		zap.String("userID", userIDStr),
		zap.String("messageID", res.GetMessageId()),
	)

	c.JSON(http.StatusOK, gin.H{
		"message":   "Media uploaded and message sent successfully.",
		"messageId": res.GetMessageId(),
		"mediaUrl":  url,
	})
}
