package chatdto

type GetChatParticipantsRequest struct {
	ChatID string `uri:"chat_id" binding:"required,uuid"`
}
