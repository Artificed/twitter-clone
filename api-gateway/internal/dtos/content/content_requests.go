package contentdto

type GetThreadDisplaysRequest struct {
	Page  int32 `form:"page" binding:"required"`
	Limit int32 `form:"limit" binding:"required"`
}
