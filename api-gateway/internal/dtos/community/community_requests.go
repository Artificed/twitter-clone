package communitydto

// PaginationRequest is a common DTO for pagination parameters.
type PaginationRequest struct {
	Page  int32 `form:"page" binding:"omitempty,gte=1"`
	Limit int32 `form:"limit" binding:"omitempty,gte=1,lte=100"` // Max limit 100, default can be set in handler
}

// GetJoinedCommunitiesRequest defines parameters for fetching communities joined by a user.
// UserID will typically be extracted from the authenticated user's token in the handler.
type GetJoinedCommunitiesRequest struct {
	PaginationRequest
}

// GetPendingJoinCommunitiesRequest defines parameters for fetching communities
// for which the user has pending join requests.
// UserID will typically be extracted from the authenticated user's token in the handler.
type GetPendingJoinCommunitiesRequest struct {
	PaginationRequest
}

// GetAllCommunitiesRequest defines parameters for fetching all communities.
type GetAllCommunitiesRequest struct {
	PaginationRequest
}

// GetAllCommunityCategoriesRequest is currently empty as it doesn't require parameters.
// Pagination could be added here if the number of categories grows significantly.
type GetAllCommunityCategoriesRequest struct {
	// No parameters needed for now
}

// CreateJoinRequestRequest defines the payload for creating a join request.
type CreateJoinRequestRequest struct {
	CommunityID string `json:"community_id" binding:"required"`
}