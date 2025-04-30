package contentdto

// GetThreadDisplaysRequest is the DTO for requesting thread displays from the API gateway
// It matches the gRPC request fields for ContentService.GetThreadDisplays
// Use binding tags for Gin query binding

type GetThreadDisplaysRequest struct {
	Page  int32 `form:"page" binding:"required"`
	Limit int32 `form:"limit" binding:"required"`
}
