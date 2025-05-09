package communitydto

type CategoryDTO struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type CommunityPreviewDTO struct {
	ID          string        `json:"id"`
	Name        string        `json:"name"`
	Description string        `json:"description"`
	LogoURL     string        `json:"logo_url"`
	Categories  []CategoryDTO `json:"categories"`
}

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

type PaginatedCommunitiesResponse struct {
	Communities []CommunityPreviewDTO `json:"communities"`
	Total       int64                 `json:"total"`
	Page        int32                 `json:"page"`
	Limit       int32                 `json:"limit"`
}

type GetJoinedCommunitiesResponse struct {
	Communities []CommunityPreviewDTO `json:"communities"`
	Total       int64                 `json:"total"`
	Page        int32                 `json:"page"`
	Limit       int32                 `json:"limit"`
}

type GetPendingJoinCommunitiesResponse struct {
	Communities []CommunityPreviewDTO `json:"communities"`
	Total       int64                 `json:"total"`
	Page        int32                 `json:"page"`
	Limit       int32                 `json:"limit"`
}

type GetAllCommunitiesResponse struct {
	Communities []CommunityPreviewDTO `json:"communities"`
	Total       int64                 `json:"total"`
	Page        int32                 `json:"page"`
	Limit       int32                 `json:"limit"`
}

type GetAllCommunityCategoriesResponse struct {
	Categories []CategoryDTO `json:"categories"`
}

type CreateJoinRequestResponse struct {
	RequestID string `json:"request_id"`
}

type GetCommunityDetailsResponse struct {
	Community   CommunityDTO `json:"community"`
	MemberCount int64        `json:"member_count"`
}

type GetCommunityMembersResponse struct {
	Members []MemberSummary `json:"members"`
	Total   int64           `json:"total"`
}

type PromoteMemberResponse struct {
	Status string `json:"status"`
}

type DemoteModeratorResponse struct {
	Status string `json:"status"`
}

type UpdateJoinRequestStatusResponse struct {
	Status string `json:"status"`
}

type GetTopMembersResponse struct {
	TopMembers []MemberSummary `json:"top_members"`
}

type GetCommunityAboutResponse struct {
	CreatorName  string          `json:"creator_name"`
	CreationDate string          `json:"creation_date"`
	Rules        string          `json:"rules"`
	Moderators   []MemberSummary `json:"moderators"`
}

type GetJoinRequestsResponse struct {
	JoinRequests []JoinRequest `json:"join_requests"`
}

type GetCommunityCategoryResponse struct {
	Categories []CategoryDTO `json:"categories"`
}

type CommunityProposalDTO struct {
	ID          string        `json:"id"`
	Name        string        `json:"name"`
	Description string        `json:"description"`
	LogoURL     string        `json:"logo_url"`
	BannerURL   string        `json:"banner_url"`
	Rules       string        `json:"rules"`
	Categories  []CategoryDTO `json:"categories"`
	Status      string        `json:"status"` // "pending", "approved", "rejected"
	CreatedAt   string        `json:"created_at"`
	UpdatedAt   string        `json:"updated_at"`
}

type CreateCommunityProposalResponse struct {
	ProposalID string `json:"proposal_id"`
	Status     string `json:"status"`
}

type GetCommunityProposalResponse struct {
	Proposals []CommunityProposalDTO `json:"proposals"`
}

type UpdateCommunityProposalResponse struct {
	Status  string `json:"status"` 
	Message string `json:"message,omitempty"`
}

type JoinRequest struct {
	ID          string       `json:"id"`
	Community   CommunityDTO `json:"community"`
	UserSummary UserSummary  `json:"user_summary"`
}

type UserSummary struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Username        string `json:"username"`
	IsVerified      bool   `json:"is_verified"`
	ProfileImageURL string `json:"profile_image_url"`
}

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
