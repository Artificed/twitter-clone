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

// GetCommunityDetailsRequest defines parameters for fetching community details.
type GetCommunityDetailsRequest struct {
	CommunityID string `json:"community_id" binding:"required"`
}

// GetCommunityMembersRequest defines parameters for fetching community members.
type GetCommunityMembersRequest struct {
	CommunityID string `json:"community_id" binding:"required"`
	Limit       int32  `json:"limit" binding:"omitempty,gte=1,lte=100"`
	Offset      int32  `json:"offset" binding:"omitempty,gte=0"`
}

// PromoteMemberRequest defines parameters for promoting a member.
type PromoteMemberRequest struct {
	CommunityID string `json:"community_id" binding:"required"`
	UserID      string `json:"user_id" binding:"required"`
}

// DemoteModeratorRequest defines parameters for demoting a moderator.
type DemoteModeratorRequest struct {
	CommunityID string `json:"community_id" binding:"required"`
	UserID      string `json:"user_id" binding:"required"`
}

// UpdateJoinRequestStatusRequest defines parameters for updating join request status.
type UpdateJoinRequestStatusRequest struct {
	RequestID string `json:"request_id" binding:"required"`
	Status    string `json:"status" binding:"required"`
}

// GetTopMembersRequest defines parameters for fetching top members in a community.
type GetTopMembersRequest struct {
	CommunityID string `json:"community_id" binding:"required"`
}

// GetCommunityAboutRequest defines parameters for fetching community about details.
type GetCommunityAboutRequest struct {
	CommunityID string `json:"community_id" binding:"required"`
}

// GetJoinRequestsRequest defines parameters for fetching join requests in a community.
type GetJoinRequestsRequest struct {
	CommunityID string `json:"community_id" binding:"required"`
}

// GetCommunityCategoryRequest defines parameters for fetching community categories.
// Currently empty, but could be extended with pagination or filtering.
type GetCommunityCategoryRequest struct {
	// No parameters needed for now
}

// CreateCommunityProposalRequest defines the payload for creating a community proposal.
type CreateCommunityProposalRequest struct {
	Name        string   `json:"name" binding:"required"`
	Description string   `json:"description" binding:"required"`
	LogoURL     string   `json:"logo_url" binding:"omitempty,url"`
	BannerURL   string   `json:"banner_url" binding:"omitempty,url"`
	Rules       string   `json:"rules" binding:"required"`
	CategoryIDs []string `json:"category_ids" binding:"required,min=1"` // Expecting a list of category UUIDs
}

// GetCommunityProposalRequest defines parameters for fetching community proposals.
// Could be extended with pagination or filtering by status.
type GetCommunityProposalRequest struct {
	// No parameters needed for now, assuming fetching all proposals.
	// Add pagination if needed: PaginationRequest
}

// UpdateCommunityProposalRequest defines the payload for updating a community proposal's status.
type UpdateCommunityProposalRequest struct {
	ProposalID string `json:"proposal_id" binding:"required"`
	Approved   bool   `json:"approved"` // true for approve, false for reject
}
