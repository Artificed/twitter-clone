package requests

type LikeThreadRequestDTO struct {
	ThreadID string `json:"thread_id" binding:"required"`
	UserID   string `json:"user_id" binding:"required"`
}

type UnlikeThreadRequestDTO struct {
	ThreadID string `json:"thread_id" binding:"required"`
	UserID   string `json:"user_id" binding:"required"`
}

type RepostThreadRequestDTO struct {
	ThreadID string `json:"thread_id" binding:"required"`
	UserID   string `json:"user_id" binding:"required"`
}

type UnrepostThreadRequestDTO struct {
	ThreadID string `json:"thread_id" binding:"required"`
	UserID   string `json:"user_id" binding:"required"`
}

type BookmarkThreadRequestDTO struct {
	ThreadID string `json:"thread_id" binding:"required"`
	UserID   string `json:"user_id" binding:"required"`
}

type UnbookmarkThreadRequestDTO struct {
	ThreadID string `json:"thread_id" binding:"required"`
	UserID   string `json:"user_id" binding:"required"`
}
