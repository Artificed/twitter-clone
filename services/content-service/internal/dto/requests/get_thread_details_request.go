package requests

type GetThreadDetailsRequestDTO struct {
	ThreadID         string `json:"thread_id" binding:"required"`
	RequestingUserID string `json:"requesting_user_id" binding:"required"`
}