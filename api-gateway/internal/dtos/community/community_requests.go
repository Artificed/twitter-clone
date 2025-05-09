package communitydto

import (
	"encoding/json"
	"fmt"
	"log"
	"mime/multipart"
	"net/http"

	"github.com/gin-gonic/gin"
)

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
// This will now be parsed from a multipart form.
type CreateCommunityProposalRequest struct {
	Name        string `form:"name" binding:"required"`
	Description string `form:"description" binding:"required"`
	Rules       string `form:"rules" binding:"required"`

	// Fields for file uploads
	LogoFile   *multipart.FileHeader `form:"logo_file"`
	BannerFile *multipart.FileHeader `form:"banner_file"`

	// CategoryIDs will be sent as a JSON string and parsed
	CategoryIDsString string `form:"category_ids_string" binding:"required"`

	// Parsed fields (not directly from form binding, but populated by ParseCreateCommunityProposalRequest)
	CategoryIDs []string
	LogoURL     string // Populated after successful upload
	BannerURL   string // Populated after successful upload
}

// ParseCreateCommunityProposalRequest parses the multipart form for creating a community proposal.
func ParseCreateCommunityProposalRequest(c *gin.Context) (*CreateCommunityProposalRequest, error) {
	var req CreateCommunityProposalRequest

	// Bind basic form fields first (name, description, rules, category_ids_string)
	// It's okay if this initial c.ShouldBind(&req) has issues with multipart,
	// as we'll manually retrieve fields and files.
	_ = c.ShouldBind(&req) // We attempt binding but don't strictly fail here.

	// Explicitly get form values
	req.Name = c.PostForm("name")
	req.Description = c.PostForm("description")
	req.Rules = c.PostForm("rules")
	req.CategoryIDsString = c.PostForm("category_ids_string")

	// Handle file uploads
	form, err := c.MultipartForm()
	if err == nil { // If it is a multipart form
		if logoFiles, ok := form.File["logo_file"]; ok && len(logoFiles) > 0 {
			req.LogoFile = logoFiles[0]
		}
		if bannerFiles, ok := form.File["banner_file"]; ok && len(bannerFiles) > 0 {
			req.BannerFile = bannerFiles[0]
		}
	} else if err != http.ErrNotMultipart {
		log.Printf("Error parsing multipart form for community proposal: %v", err)
		return nil, fmt.Errorf("error parsing multipart form: %w", err)
	}
	// If err is http.ErrNotMultipart, it means it wasn't a multipart form.
	// This might be an issue if files are expected.

	// Validate required string fields that might not have been caught by ShouldBind
	if req.Name == "" {
		return nil, fmt.Errorf("name is required")
	}
	if req.Description == "" {
		return nil, fmt.Errorf("description is required")
	}
	if req.Rules == "" {
		return nil, fmt.Errorf("rules are required")
	}
	if req.CategoryIDsString == "" {
		return nil, fmt.Errorf("category_ids_string is required")
	}

	// Parse CategoryIDsString
	var catIDs []string
	if err := json.Unmarshal([]byte(req.CategoryIDsString), &catIDs); err != nil {
		log.Printf("Error unmarshalling category_ids_string: %s, error: %v", req.CategoryIDsString, err)
		return nil, fmt.Errorf("invalid format for category_ids_string: %w", err)
	}
	if len(catIDs) == 0 {
		return nil, fmt.Errorf("category_ids cannot be empty")
	}
	req.CategoryIDs = catIDs

	return &req, nil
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
