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

// CommunityDTO represents a community with its details.
type CommunityDTO struct {
	ID          string        `json:"id"`
	Name        string        `json:"name"`
	Description string        `json:"description"`
	LogoURL     string        `json:"logo_url"`
	BannerURL   string        `json:"banner_url"`
	Rules       string        `json:"rules"`
	CreatedAt   string        `json:"created_at"`
	UpdatedAt   string        `json:"updated_at"`
	Categories  []CategoryDTO `json:"categories"`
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

// GetCommunityDetailsResponse defines the response for fetching community details.
type GetCommunityDetailsResponse struct {
	Community   CommunityDTO `json:"community"`
	MemberCount int64        `json:"member_count"`
}

// GetCommunityMembersResponse defines the response for fetching community members.
type GetCommunityMembersResponse struct {
	Members []MemberSummary `json:"members"`
	Total   int64           `json:"total"`
}

// PromoteMemberResponse defines the response for promoting a member.
type PromoteMemberResponse struct {
	Status string `json:"status"`
}

// DemoteModeratorResponse defines the response for demoting a moderator.
type DemoteModeratorResponse struct {
	Status string `json:"status"`
}

// UpdateJoinRequestStatusResponse defines the response for updating join request status.
type UpdateJoinRequestStatusResponse struct {
	Status string `json:"status"`
}

// GetTopMembersResponse defines the response for fetching top members in a community.
type GetTopMembersResponse struct {
	TopMembers []MemberSummary `json:"top_members"`
}

// GetCommunityAboutResponse defines the response for fetching community about details.
type GetCommunityAboutResponse struct {
	CreatorName  string          `json:"creator_name"`
	CreationDate string          `json:"creation_date"`
	Rules        string          `json:"rules"`
	Moderators   []MemberSummary `json:"moderators"`
}

// GetJoinRequestsResponse defines the response for fetching join requests in a community.
type GetJoinRequestsResponse struct {
	JoinRequests []JoinRequest `json:"join_requests"`
}

// GetCommunityCategoryResponse defines the response for fetching community categories.
type GetCommunityCategoryResponse struct {
	Categories []CategoryDTO `json:"categories"`
}

// CommunityProposalDTO represents a community proposal.
type CommunityProposalDTO struct {
	ID          string        `json:"id"`
	Name        string        `json:"name"`
	Description string        `json:"description"`
	LogoURL     string        `json:"logo_url"`
	BannerURL   string        `json:"banner_url"`
	Rules       string        `json:"rules"`
	Categories  []CategoryDTO `json:"categories"`
	Status      string        `json:"status"` // e.g., "pending", "approved", "rejected"
	CreatedAt   string        `json:"created_at"`
	UpdatedAt   string        `json:"updated_at"`
}

// CreateCommunityProposalResponse defines the response for creating a community proposal.
type CreateCommunityProposalResponse struct {
	ProposalID string `json:"proposal_id"`
	Status     string `json:"status"` // e.g., "pending_approval"
}

// GetCommunityProposalResponse defines the response for fetching community proposals.
type GetCommunityProposalResponse struct {
	Proposals []CommunityProposalDTO `json:"proposals"`
	// Add pagination fields if GetCommunityProposalRequest includes pagination
	// Total int64 `json:"total"`
	// Page int32 `json:"page"`
	// Limit int32 `json:"limit"`
}

// UpdateCommunityProposalResponse defines the response for updating a community proposal.
type UpdateCommunityProposalResponse struct {
	Status  string `json:"status"` // e.g., "approved", "rejected"
	Message string `json:"message,omitempty"`
}

// JoinRequest represents a join request in a community.
type JoinRequest struct {
	ID          string       `json:"id"`
	Community   CommunityDTO `json:"community"`
	UserSummary UserSummary  `json:"user_summary"`
}

// UserSummary represents a summary of a user.
type UserSummary struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Username        string `json:"username"`
	IsVerified      bool   `json:"is_verified"`
	ProfileImageURL string `json:"profile_image_url"`
}

// MemberSummary represents a summary of a community member.
type MemberSummary struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Username        string `json:"username"`
	Email           string `json:"email"`
	ProfileImageURL string `json:"profile_image_url"`
	IsVerified      bool   `json:"is_verified"`
	Role            string `json:"role"`
	FollowCount     int32  `json:"follow_count"`
}
