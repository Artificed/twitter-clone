package communitydto

import (
	"encoding/json"
	"fmt"
	"log"
	"mime/multipart"
	"net/http"

	"github.com/gin-gonic/gin"
)

type PaginationRequest struct {
	Page  int32 `form:"page" binding:"omitempty,gte=1"`
	Limit int32 `form:"limit" binding:"omitempty,gte=1,lte=100"` 
}

type GetJoinedCommunitiesRequest struct {
	PaginationRequest
}

type GetPendingJoinCommunitiesRequest struct {
	PaginationRequest
}

type GetAllCommunitiesRequest struct {
	PaginationRequest
}

type GetAllCommunityCategoriesRequest struct {
}

type CreateJoinRequestRequest struct {
	CommunityID string `json:"community_id" binding:"required"`
}

type GetCommunityDetailsRequest struct {
	CommunityID string `json:"community_id" binding:"required"`
}

type GetCommunityMembersRequest struct {
	CommunityID string `json:"community_id" binding:"required"`
	Limit       int32  `json:"limit" binding:"omitempty,gte=1,lte=100"`
	Offset      int32  `json:"offset" binding:"omitempty,gte=0"`
}

type PromoteMemberRequest struct {
	CommunityID string `json:"community_id" binding:"required"`
	UserID      string `json:"user_id" binding:"required"`
}

type DemoteModeratorRequest struct {
	CommunityID string `json:"community_id" binding:"required"`
	UserID      string `json:"user_id" binding:"required"`
}

type UpdateJoinRequestStatusRequest struct {
	RequestID string `json:"request_id" binding:"required"`
	Status    string `json:"status" binding:"required"`
}

type GetTopMembersRequest struct {
	CommunityID string `json:"community_id" binding:"required"`
}

type GetCommunityAboutRequest struct {
	CommunityID string `json:"community_id" binding:"required"`
}

type GetJoinRequestsRequest struct {
	CommunityID string `json:"community_id" binding:"required"`
}

type GetCommunityCategoryRequest struct {
}

type CreateCommunityProposalRequest struct {
	Name        string `form:"name" binding:"required"`
	Description string `form:"description" binding:"required"`
	Rules       string `form:"rules" binding:"required"`

	LogoFile   *multipart.FileHeader `form:"logo_file"`
	BannerFile *multipart.FileHeader `form:"banner_file"`

	CategoryIDsString string `form:"category_ids_string" binding:"required"`

	CategoryIDs []string
	LogoURL     string 
	BannerURL   string 
}

func ParseCreateCommunityProposalRequest(c *gin.Context) (*CreateCommunityProposalRequest, error) {
	var req CreateCommunityProposalRequest

	_ = c.ShouldBind(&req) 

	req.Name = c.PostForm("name")
	req.Description = c.PostForm("description")
	req.Rules = c.PostForm("rules")
	req.CategoryIDsString = c.PostForm("category_ids_string")

	form, err := c.MultipartForm()
	if err == nil {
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

type GetCommunityProposalRequest struct {
}

type UpdateCommunityProposalRequest struct {
	ProposalID string `json:"proposal_id" binding:"required"`
	Approved   bool   `json:"approved"`
}
