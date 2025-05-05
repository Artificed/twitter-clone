package handlers

import (
	"fmt"
	"net/http"

	"github.com/Acad600-TPA/WEB-PL-242/api-gateway/internal/client/chat"      
	chatdto "github.com/Acad600-TPA/WEB-PL-242/api-gateway/internal/dtos/chats" 
	chatpb "github.com/Acad600-TPA/WEB-PL-242/proto/chat"                
	"github.com/gin-gonic/gin"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ChatHandler struct {
	chatClient chat.Client 
}

func NewChatHandler(chatClient chat.Client) *ChatHandler { 
	return &ChatHandler{
		chatClient: chatClient,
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
				c.JSON(http.StatusBadRequest, gin.H{"error": st.Message()})
			case codes.NotFound:
				c.JSON(http.StatusNotFound, gin.H{"error": "Chat not found"})
			case codes.PermissionDenied: // If chat service returns this for non-participants
				c.JSON(http.StatusForbidden, gin.H{"error": "Access denied: You are not a participant of this chat"})
			case codes.Unauthenticated: 
				c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			case codes.Unavailable:
				c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Chat service is temporarily unavailable"})
			default:
				fmt.Printf("GetChatParticipants failed with unexpected gRPC error: %v\n", err)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "An unexpected error occurred communicating with the chat service"})
			}
		} else {
			fmt.Printf("GetChatParticipants failed: %v\n", err)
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

	c.JSON(http.StatusOK, responseDTO)
}
