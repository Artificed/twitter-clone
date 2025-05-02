package requests

type GetThreadDisplaysRequest struct {
	Page             int32  `json:"page"`
	Limit            int32  `json:"limit"`
	RequestingUserID string `json:"requesting_user_id"`
}
