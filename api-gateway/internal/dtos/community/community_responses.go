package communitydto

// CategoryDTO represents a community category.
type CategoryDTO struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// CommunityPreviewDTO represents a preview of a community.
type CommunityPreviewDTO struct {
	ID          string        `json:"id"`
	Name        string        `json:"name"`
	Description string        `json:"description"`
	LogoURL     string        `json:"logo_url"`
	Categories  []CategoryDTO `json:"categories"`
	// Add other fields like member count, online count if needed later
}

// PaginatedCommunitiesResponse is a generic response for lists of communities with pagination.
type PaginatedCommunitiesResponse struct {
	Communities []CommunityPreviewDTO `json:"communities"`
	Total       int64                 `json:"total"`
	Page        int32                 `json:"page"`
	Limit       int32                 `json:"limit"`
}

// GetJoinedCommunitiesResponse is the response for GetJoinedCommunities endpoint.
// It uses the generic PaginatedCommunitiesResponse.
// type GetJoinedCommunitiesResponse PaginatedCommunitiesResponse - This embedding works but might be less clear for swagger/docs

type GetJoinedCommunitiesResponse struct {
	Communities []CommunityPreviewDTO `json:"communities"`
	Total       int64                 `json:"total"`
	Page        int32                 `json:"page"`
	Limit       int32                 `json:"limit"`
}

// GetPendingJoinCommunitiesResponse is the response for GetPendingJoinCommunities endpoint.
type GetPendingJoinCommunitiesResponse struct {
	Communities []CommunityPreviewDTO `json:"communities"`
	Total       int64                 `json:"total"`
	Page        int32                 `json:"page"`
	Limit       int32                 `json:"limit"`
}

// GetAllCommunitiesResponse is the response for GetAllCommunities endpoint.
type GetAllCommunitiesResponse struct {
	Communities []CommunityPreviewDTO `json:"communities"`
	Total       int64                 `json:"total"`
	Page        int32                 `json:"page"`
	Limit       int32                 `json:"limit"`
}

// GetAllCommunityCategoriesResponse is the response for getting all community categories.
type GetAllCommunityCategoriesResponse struct {
	Categories []CategoryDTO `json:"categories"`
}

// CreateJoinRequestResponse defines the response for creating a join request.
type CreateJoinRequestResponse struct {
	RequestID string `json:"request_id"`
}