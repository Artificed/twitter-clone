package handlers

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/Acad600-TPA/WEB-PL-242/api-gateway/internal/client/community"
	communitydto "github.com/Acad600-TPA/WEB-PL-242/api-gateway/internal/dtos/community"
	"github.com/Acad600-TPA/WEB-PL-242/api-gateway/internal/utils"
	"github.com/Acad600-TPA/WEB-PL-242/api-gateway/pkg/logging"
	pb "github.com/Acad600-TPA/WEB-PL-242/proto/community"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

const (
	defaultPage  = 1
	defaultLimit = 25
)

type CommunityHandler struct {
	communityClient community.Client
	logger          *zap.Logger
}

func NewCommunityHandler(communityClient community.Client) *CommunityHandler {
	return &CommunityHandler{
		communityClient: communityClient,
		logger:          logging.GetLogger(),
	}
}

func (h *CommunityHandler) parsePagination(c *gin.Context) (page, limit int32) {
	pageStr := c.DefaultQuery("page", strconv.Itoa(defaultPage))
	limitStr := c.DefaultQuery("limit", strconv.Itoa(defaultLimit))

	pageInt, err := strconv.Atoi(pageStr)
	if err != nil || pageInt < 1 {
		pageInt = defaultPage
	}

	limitInt, err := strconv.Atoi(limitStr)
	if err != nil || limitInt < 1 {
		limitInt = defaultLimit
	}
	// You might want to add a max limit check here, e.g., if limitInt > 100 { limitInt = 100 }

	return int32(pageInt), int32(limitInt)
}

func convertProtoCategoriesToDTO(protoCategories []*pb.CategoryProto) []communitydto.CategoryDTO {
	dtoCategories := make([]communitydto.CategoryDTO, len(protoCategories))
	for i, pc := range protoCategories {
		dtoCategories[i] = communitydto.CategoryDTO{
			ID:   pc.Id,
			Name: pc.Name,
		}
	}
	return dtoCategories
}

func convertProtoCommunityToPreviewDTO(pc *pb.Community) communitydto.CommunityPreviewDTO {
	return communitydto.CommunityPreviewDTO{
		ID:          pc.Id,
		Name:        pc.Name,
		Description: pc.Description,
		LogoURL:     pc.LogoUrl,
		Categories:  convertProtoCategoriesToDTO(pc.Categories),
	}
}

// Helper function to convert proto community to CommunityDTO
func convertProtoCommunityToDTO(pc *pb.Community) communitydto.CommunityDTO {
	return communitydto.CommunityDTO{
		ID:          pc.Id,
		Name:        pc.Name,
		Description: pc.Description,
		LogoURL:     pc.LogoUrl,
		BannerURL:   pc.BannerUrl,
		Rules:       pc.Rules,
		CreatedAt:   pc.CreatedAt.AsTime().Format("2006-01-02"),
		UpdatedAt:   pc.UpdatedAt.AsTime().Format("2006-01-02"),
		Categories:  convertProtoCategoriesToDTO(pc.Categories),
	}
}

// Helper function to convert proto members to DTO
func convertProtoMembersToDTO(protoMembers []*pb.MemberSummary) []communitydto.MemberSummary {
	members := make([]communitydto.MemberSummary, len(protoMembers))
	for i, pm := range protoMembers {
		members[i] = communitydto.MemberSummary{
			ID:              pm.Id,
			Name:            pm.Name,
			Username:        pm.Username,
			Email:           pm.Email,
			ProfileImageURL: pm.ProfileImageUrl,
			IsVerified:      pm.IsVerified,
			Role:            pm.Role,
			FollowCount:     pm.FollowCount,
		}
	}
	return members
}

// Helper function to convert proto join requests to DTO
func convertProtoJoinRequestsToDTO(protoJoinRequests []*pb.JoinRequest) []communitydto.JoinRequest {
	joinRequests := make([]communitydto.JoinRequest, len(protoJoinRequests))
	for i, pj := range protoJoinRequests {
		joinRequests[i] = communitydto.JoinRequest{
			ID: pj.Id,
			Community: communitydto.CommunityDTO{
				ID:          pj.Community.Id,
				Name:        pj.Community.Name,
				Description: pj.Community.Description,
				LogoURL:     pj.Community.LogoUrl,
				BannerURL:   pj.Community.BannerUrl,
				Rules:       pj.Community.Rules,
				CreatedAt:   pj.Community.CreatedAt.AsTime().Format("2006-01-02"),
				UpdatedAt:   pj.Community.UpdatedAt.AsTime().Format("2006-01-02"),
				Categories:  convertProtoCategoriesToDTO(pj.Community.Categories),
			},
			UserSummary: communitydto.UserSummary{
				ID:              pj.UserSummary.Id,
				Name:            pj.UserSummary.Name,
				Username:        pj.UserSummary.Username,
				ProfileImageURL: pj.UserSummary.ProfileImageUrl,
				IsVerified:      pj.UserSummary.IsVerified,
			},
		}
	}
	return joinRequests
}

// GetJoinedCommunities godoc
// @Summary Get communities joined by the current user
// @Description Retrieves a paginated list of communities that the authenticated user has joined.
// @Tags community
// @Accept json
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(25)
// @Success 200 {object} communitydto.GetJoinedCommunitiesResponse
// @Failure 401 {object} map[string]string "error": "User ID not found in context or invalid"
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Security BearerAuth
// @Router /communities/joined [get]
func (h *CommunityHandler) GetJoinedCommunities(c *gin.Context) {
	page, limit := h.parsePagination(c)

	userID, exists := c.Get("user_id")
	if !exists {
		h.logger.Warn("User ID not found in context for GetJoinedCommunities")
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID not found in context"})
		return
	}
	userIDStr, ok := userID.(string)
	if !ok {
		h.logger.Error("Invalid User ID format in context for GetJoinedCommunities", zap.Any("userID", userID))
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid User ID format in context"})
		return
	}

	grpcReq := &pb.GetJoinedCommunitiesRequest{
		UserId: userIDStr,
		Limit:  limit,
		Offset: (page - 1) * limit,
	}

	resp, err := h.communityClient.GetJoinedCommunities(c.Request.Context(), grpcReq)
	if err != nil {
		h.logger.Error("Failed to fetch joined communities from gRPC service", zap.Error(err), zap.String("userID", userIDStr))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch joined communities: " + err.Error()})
		return
	}

	communityPreviews := make([]communitydto.CommunityPreviewDTO, len(resp.Communities))
	for i, pc := range resp.Communities {
		communityPreviews[i] = convertProtoCommunityToPreviewDTO(pc)
	}

	c.JSON(http.StatusOK, communitydto.GetJoinedCommunitiesResponse{
		Communities: communityPreviews,
		Total:       resp.Total,
		Page:        page,
		Limit:       limit,
	})
}

// GetPendingJoinCommunities godoc
// @Summary Get communities with pending join requests for the current user
// @Description Retrieves a paginated list of communities for which the authenticated user has pending join requests.
// @Tags community
// @Accept json
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(25)
// @Success 200 {object} communitydto.GetPendingJoinCommunitiesResponse
// @Failure 401 {object} map[string]string "error": "User ID not found in context or invalid"
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Security BearerAuth
// @Router /communities/pending [get]
func (h *CommunityHandler) GetPendingJoinCommunities(c *gin.Context) {
	page, limit := h.parsePagination(c)

	userID, exists := c.Get("user_id")
	if !exists {
		h.logger.Warn("User ID not found in context for GetPendingJoinCommunities")
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID not found in context"})
		return
	}
	userIDStr, ok := userID.(string)
	if !ok {
		h.logger.Error("Invalid User ID format in context for GetPendingJoinCommunities", zap.Any("userID", userID))
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid User ID format in context"})
		return
	}

	grpcReq := &pb.GetPendingJoinRequestCommunitiesRequest{
		UserId: userIDStr,
		Limit:  limit,
		Offset: (page - 1) * limit,
	}

	resp, err := h.communityClient.GetPendingJoinRequestCommunities(c.Request.Context(), grpcReq)
	if err != nil {
		h.logger.Error("Failed to fetch pending join communities from gRPC service", zap.Error(err), zap.String("userID", userIDStr))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch pending join communities: " + err.Error()})
		return
	}

	communityPreviews := make([]communitydto.CommunityPreviewDTO, len(resp.Communities))
	for i, pc := range resp.Communities {
		communityPreviews[i] = convertProtoCommunityToPreviewDTO(pc)
	}

	c.JSON(http.StatusOK, communitydto.GetPendingJoinCommunitiesResponse{
		Communities: communityPreviews,
		Total:       resp.Total,
		Page:        page,
		Limit:       limit,
	})
}

// GetAllCommunities godoc
// @Summary Get all available communities
// @Description Retrieves a paginated list of all communities available on the platform.
// @Tags community
// @Accept json
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(25)
// @Success 200 {object} communitydto.GetAllCommunitiesResponse
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Router /communities/all [get]
func (h *CommunityHandler) GetAllCommunities(c *gin.Context) {
	page, limit := h.parsePagination(c)

	grpcReq := &pb.GetAllCommunitiesRequest{
		Limit:  limit,
		Offset: (page - 1) * limit,
	}

	resp, err := h.communityClient.GetAllCommunities(c.Request.Context(), grpcReq)
	if err != nil {
		h.logger.Error("Failed to fetch all communities from gRPC service", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch all communities: " + err.Error()})
		return
	}

	communityPreviews := make([]communitydto.CommunityPreviewDTO, len(resp.Communities))
	for i, pc := range resp.Communities {
		communityPreviews[i] = convertProtoCommunityToPreviewDTO(pc)
	}

	c.JSON(http.StatusOK, communitydto.GetAllCommunitiesResponse{
		Communities: communityPreviews,
		Total:       resp.Total,
		Page:        page,
		Limit:       limit,
	})
}

// GetAllCommunityCategories godoc
// @Summary Get all community categories
// @Description Retrieves a list of all available community categories.
// @Tags community
// @Accept json
// @Produce json
// @Success 200 {object} communitydto.GetAllCommunityCategoriesResponse
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Router /communities/categories [get]
func (h *CommunityHandler) GetAllCommunityCategories(c *gin.Context) {
	grpcReq := &pb.GetAllCommunityCategoriesRequest{}

	resp, err := h.communityClient.GetAllCommunityCategories(c.Request.Context(), grpcReq)
	if err != nil {
		h.logger.Error("Failed to fetch all community categories from gRPC service", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch all community categories: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, communitydto.GetAllCommunityCategoriesResponse{
		Categories: convertProtoCategoriesToDTO(resp.Categories),
	})
}

// CreateJoinRequest godoc
// @Summary Create a join request for a community
// @Description Allows an authenticated user to create a join request for a specific community.
// @Tags community
// @Accept json
// @Produce json
// @Param request body communitydto.CreateJoinRequestRequest true "Join Request Payload"
// @Success 200 {object} communitydto.CreateJoinRequestResponse
// @Failure 400 {object} map[string]string "error: Invalid request payload"
// @Failure 401 {object} map[string]string "error: User ID not found in context or invalid"
// @Failure 500 {object} map[string]string "error: Failed to create join request"
// @Security BearerAuth
// @Router /communities/join-request [post]
func (h *CommunityHandler) CreateJoinRequest(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		h.logger.Warn("User ID not found in context for CreateJoinRequest")
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID not found in context"})
		return
	}

	userIDStr, ok := userID.(string)
	if !ok {
		h.logger.Error("Invalid User ID format in context for CreateJoinRequest", zap.Any("userID", userID))
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid User ID format in context"})
		return
	}

	var req communitydto.CreateJoinRequestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("Invalid request payload for CreateJoinRequest", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload"})
		return
	}

	grpcReq := &pb.CreateJoinRequestRequest{
		UserId:      userIDStr,
		CommunityId: req.CommunityID,
	}

	resp, err := h.communityClient.CreateJoinRequest(c.Request.Context(), grpcReq)
	if err != nil {
		h.logger.Error("Failed to create join request via gRPC", zap.Error(err), zap.String("userID", userIDStr), zap.String("communityID", req.CommunityID))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create join request"})
		return
	}

	c.JSON(http.StatusOK, communitydto.CreateJoinRequestResponse{
		RequestID: resp.RequestId,
	})
}

// GetCommunityDetails godoc
// @Summary Get community details
// @Description Fetches details of a specific community
// @Tags community
// @Accept json
// @Produce json
// @Param community_id path string true "Community ID"
// @Success 200 {object} communitydto.GetCommunityDetailsResponse
// @Failure 400 {object} map[string]string "error": "Community ID is required"
// @Failure 500 {object} map[string]string "error": "Failed to fetch community details"
// @Router /communities/details/{community_id} [get]
func (h *CommunityHandler) GetCommunityDetails(c *gin.Context) {
	communityID := c.Param("community_id")
	if communityID == "" {
		h.logger.Warn("Community ID not provided for GetCommunityDetails")
		c.JSON(http.StatusBadRequest, gin.H{"error": "Community ID is required"})
		return
	}

	grpcReq := &pb.GetCommunityDetailsRequest{
		CommunityId: communityID,
	}

	resp, err := h.communityClient.GetCommunityDetails(c.Request.Context(), grpcReq)
	if err != nil {
		h.logger.Error("Failed to fetch community details from gRPC service", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch community details: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, communitydto.GetCommunityDetailsResponse{
		Community:   convertProtoCommunityToDTO(resp.Community),
		MemberCount: resp.MemberCount,
	})
}

// GetCommunityMembers godoc
// @Summary Get community members
// @Description Fetches members of a specific community
// @Tags community
// @Accept json
// @Produce json
// @Param community_id path string true "Community ID"
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(25)
// @Success 200 {object} communitydto.GetCommunityMembersResponse
// @Failure 400 {object} map[string]string "error": "Community ID is required"
// @Failure 500 {object} map[string]string "error": "Failed to fetch community members"
// @Router /communities/members/{community_id} [get]
func (h *CommunityHandler) GetCommunityMembers(c *gin.Context) {
	communityID := c.Param("community_id")
	if communityID == "" {
		h.logger.Warn("Community ID not provided for GetCommunityMembers")
		c.JSON(http.StatusBadRequest, gin.H{"error": "Community ID is required"})
		return
	}

	page, limit := h.parsePagination(c)

	grpcReq := &pb.GetCommunityMembersRequest{
		CommunityId: communityID,
		Limit:       limit,
		Offset:      (page - 1) * limit,
	}

	resp, err := h.communityClient.GetCommunityMembers(c.Request.Context(), grpcReq)
	if err != nil {
		h.logger.Error("Failed to fetch community members from gRPC service", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch community members: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, communitydto.GetCommunityMembersResponse{
		Members: convertProtoMembersToDTO(resp.Members),
		Total:   resp.Total,
	})
}

// PromoteMember godoc
// @Summary Promote a community member
// @Description Promotes a member to a higher role in the community
// @Tags community
// @Accept json
// @Produce json
// @Param request body communitydto.PromoteMemberRequest true "Promote Member Payload"
// @Success 200 {object} communitydto.PromoteMemberResponse
// @Failure 400 {object} map[string]string "error": "Invalid request payload"
// @Failure 500 {object} map[string]string "error": "Failed to promote member"
// @Router /communities/promote [post]
func (h *CommunityHandler) PromoteMember(c *gin.Context) {
	var req communitydto.PromoteMemberRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("Invalid request payload for PromoteMember", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload"})
		return
	}

	grpcReq := &pb.PromoteMemberRequest{
		CommunityId: req.CommunityID,
		UserId:      req.UserID,
	}

	resp, err := h.communityClient.PromoteMember(c.Request.Context(), grpcReq)
	if err != nil {
		h.logger.Error("Failed to promote member via gRPC", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to promote member"})
		return
	}

	c.JSON(http.StatusOK, communitydto.PromoteMemberResponse{
		Status: resp.Status,
	})
}

// DemoteModerator godoc
// @Summary Demote a community moderator
// @Description Demotes a moderator to a lower role in the community
// @Tags community
// @Accept json
// @Produce json
// @Param request body communitydto.DemoteModeratorRequest true "Demote Moderator Payload"
// @Success 200 {object} communitydto.DemoteModeratorResponse
// @Failure 400 {object} map[string]string "error": "Invalid request payload"
// @Failure 500 {object} map[string]string "error": "Failed to demote moderator"
// @Router /communities/demote [post]
func (h *CommunityHandler) DemoteModerator(c *gin.Context) {
	var req communitydto.DemoteModeratorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("Invalid request payload for DemoteModerator", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload"})
		return
	}

	grpcReq := &pb.DemoteModeratorRequest{
		CommunityId: req.CommunityID,
		UserId:      req.UserID,
	}

	resp, err := h.communityClient.DemoteModerator(c.Request.Context(), grpcReq)
	if err != nil {
		h.logger.Error("Failed to demote moderator via gRPC", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to demote moderator"})
		return
	}

	c.JSON(http.StatusOK, communitydto.DemoteModeratorResponse{
		Status: resp.Status,
	})
}

// UpdateJoinRequestStatus godoc
// @Summary Update join request status
// @Description Updates the status of a join request for a community
// @Tags community
// @Accept json
// @Produce json
// @Param request body communitydto.UpdateJoinRequestStatusRequest true "Update Join Request Status Payload"
// @Success 200 {object} communitydto.UpdateJoinRequestStatusResponse
// @Failure 400 {object} map[string]string "error": "Invalid request payload"
// @Failure 500 {object} map[string]string "error": "Failed to update join request status"
// @Router /communities/join-requests/status [post]
func (h *CommunityHandler) UpdateJoinRequestStatus(c *gin.Context) {
	var req communitydto.UpdateJoinRequestStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("Invalid request payload for UpdateJoinRequestStatus", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload"})
		return
	}

	grpcReq := &pb.UpdateJoinRequestStatusRequest{
		RequestId: req.RequestID,
		Status:    req.Status,
	}

	resp, err := h.communityClient.UpdateJoinRequestStatus(c.Request.Context(), grpcReq)
	if err != nil {
		h.logger.Error("Failed to update join request status via gRPC", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update join request status"})
		return
	}

	c.JSON(http.StatusOK, communitydto.UpdateJoinRequestStatusResponse{
		Status: resp.Status,
	})
}

// GetTopMembers godoc
// @Summary Get top community members
// @Description Fetches the top members of a specific community
// @Tags community
// @Accept json
// @Produce json
// @Param community_id path string true "Community ID"
// @Success 200 {object} communitydto.GetTopMembersResponse
// @Failure 400 {object} map[string]string "error": "Community ID is required"
// @Failure 500 {object} map[string]string "error": "Failed to fetch top members"
// @Router /communities/top-members/{community_id} [get]
func (h *CommunityHandler) GetTopMembers(c *gin.Context) {
	communityID := c.Param("community_id")
	if communityID == "" {
		h.logger.Warn("Community ID not provided for GetTopMembers")
		c.JSON(http.StatusBadRequest, gin.H{"error": "Community ID is required"})
		return
	}

	grpcReq := &pb.GetTopMembersRequest{
		CommunityId: communityID,
	}

	resp, err := h.communityClient.GetTopMembers(c.Request.Context(), grpcReq)
	if err != nil {
		h.logger.Error("Failed to fetch top members from gRPC service", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch top members: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, communitydto.GetTopMembersResponse{
		TopMembers: convertProtoMembersToDTO(resp.TopMembers),
	})
}

// GetCommunityAbout godoc
// @Summary Get community about details
// @Description Fetches about details of a specific community
// @Tags community
// @Accept json
// @Produce json
// @Param community_id path string true "Community ID"
// @Success 200 {object} communitydto.GetCommunityAboutResponse
// @Failure 400 {object} map[string]string "error": "Community ID is required"
// @Failure 500 {object} map[string]string "error": "Failed to fetch community about details"
// @Router /communities/about/{community_id} [get]
func (h *CommunityHandler) GetCommunityAbout(c *gin.Context) {
	communityID := c.Param("community_id")
	if communityID == "" {
		h.logger.Warn("Community ID not provided for GetCommunityAbout")
		c.JSON(http.StatusBadRequest, gin.H{"error": "Community ID is required"})
		return
	}

	grpcReq := &pb.GetCommunityAboutRequest{
		CommunityId: communityID,
	}

	resp, err := h.communityClient.GetCommunityAbout(c.Request.Context(), grpcReq)
	if err != nil {
		h.logger.Error("Failed to fetch community about details from gRPC service", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch community about details: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, communitydto.GetCommunityAboutResponse{
		CreatorName:  resp.CreatorName,
		CreationDate: resp.CreationDate.AsTime().Format("2006-01-02"),
		Rules:        resp.Rules,
		Moderators:   convertProtoMembersToDTO(resp.Moderators),
	})
}

// GetJoinRequests godoc
// @Summary Get join requests for a community
// @Description Fetches join requests for a specific community
// @Tags community
// @Accept json
// @Produce json
// @Param community_id path string true "Community ID"
// @Success 200 {object} communitydto.GetJoinRequestsResponse
// @Failure 400 {object} map[string]string "error": "Community ID is required"
// @Failure 500 {object} map[string]string "error": "Failed to fetch join requests"
// @Router /communities/join-requests/{community_id} [get]
func (h *CommunityHandler) GetJoinRequests(c *gin.Context) {
	communityID := c.Param("community_id")
	if communityID == "" {
		h.logger.Warn("Community ID not provided for GetJoinRequests")
		c.JSON(http.StatusBadRequest, gin.H{"error": "Community ID is required"})
		return
	}

	grpcReq := &pb.GetJoinRequestsRequest{
		CommunityId: communityID,
	}

	resp, err := h.communityClient.GetJoinRequests(c.Request.Context(), grpcReq)
	if err != nil {
		h.logger.Error("Failed to fetch join requests from gRPC service", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch join requests: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, communitydto.GetJoinRequestsResponse{
		JoinRequests: convertProtoJoinRequestsToDTO(resp.JoinRequests),
	})
}

// GetCommunityCategory godoc
// @Summary Get all community categories (alternative endpoint)
// @Description Retrieves a list of all available community categories. This is an alternative to /communities/categories.
// @Tags community
// @Accept json
// @Produce json
// @Success 200 {object} communitydto.GetCommunityCategoryResponse
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Router /communities/community-category [get]
func (h *CommunityHandler) GetCommunityCategory(c *gin.Context) {
	grpcReq := &pb.GetCommunityCategoryRequest{} // Assuming no params for now

	resp, err := h.communityClient.GetCommunityCategory(c.Request.Context(), grpcReq)
	if err != nil {
		h.logger.Error("Failed to fetch community categories from gRPC service", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch community categories: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, communitydto.GetCommunityCategoryResponse{
		Categories: convertProtoCategoriesToDTO(resp.Categories),
	})
}

// CreateCommunityProposal godoc
// @Summary Create a new community proposal
// @Description Allows an authenticated user to create a new community proposal. Accepts multipart/form-data for details and optional logo/banner images.
// @Tags community
// @Accept mpfd // mpfd is short for multipart/form-data
// @Produce json
// @Param name formData string true "Name of the community"
// @Param description formData string true "Description of the community"
// @Param rules formData string true "Rules for the community"
// @Param category_ids_string formData string true "JSON string array of category UUIDs. e.g., [\"uuid1\", \"uuid2\"]"
// @Param logo_file formData file false "Logo image for the community"
// @Param banner_file formData file false "Banner image for the community"
// @Success 201 {object} communitydto.CreateCommunityProposalResponse
// @Failure 400 {object} map[string]string "error: Invalid request payload or format"
// @Failure 401 {object} map[string]string "error: User ID not found in context or invalid"
// @Failure 500 {object} map[string]string "error: Failed to create community proposal"
// @Security BearerAuth
// @Router /communities/proposals [post]
func (h *CommunityHandler) CreateCommunityProposal(c *gin.Context) {
	_, exists := c.Get("user_id") // Assuming user_id is needed for authorization/logging
	if !exists {
		h.logger.Warn("User ID not found in context for CreateCommunityProposal")
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID not found in context"})
		return
	}

	req, err := communitydto.ParseCreateCommunityProposalRequest(c)
	if err != nil {
		h.logger.Error("Invalid request for CreateCommunityProposal", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}

	if req.LogoFile != nil {
		destinationPath := fmt.Sprintf("community_proposals/logos/%s", req.LogoFile.Filename)
		fileURL, err := utils.UploadImageToSupabase(req.LogoFile, destinationPath) 
		if err != nil {
			h.logger.Error("Failed to upload logo for community proposal", zap.Error(err))
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upload logo: " + err.Error()})
			return
		}
		req.LogoURL = fileURL
	}

	if req.BannerFile != nil {
		destinationPath := fmt.Sprintf("community_proposals/banners/%s", req.BannerFile.Filename)
		fileURL, err := utils.UploadImageToSupabase(req.BannerFile, destinationPath)
		if err != nil {
			h.logger.Error("Failed to upload banner for community proposal", zap.Error(err))
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upload banner: " + err.Error()})
			return
		}
		req.BannerURL = fileURL
	}

	protoCategories := make([]*pb.CategoryProto, len(req.CategoryIDs))
	for i, catID := range req.CategoryIDs {
		protoCategories[i] = &pb.CategoryProto{Id: catID}
	}

	grpcReq := &pb.CreateCommunityProposalRequest{
		Name:        req.Name,
		Description: req.Description,
		LogoUrl:     req.LogoURL,   // Use the uploaded URL
		BannerUrl:   req.BannerURL, // Use the uploaded URL
		Rules:       req.Rules,
		Categories:  protoCategories,
	}

	_, err = h.communityClient.CreateCommunityProposal(c.Request.Context(), grpcReq)
	if err != nil {
		h.logger.Error("Failed to create community proposal via gRPC", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create community proposal"})
		return
	}

	c.JSON(http.StatusCreated, communitydto.CreateCommunityProposalResponse{
		Status:     "created",
	})
}

// Helper function to convert proto CommunityProposalProto to DTO
func convertProtoCommunityProposalToDTO(pcp *pb.CommunityProposalProto) communitydto.CommunityProposalDTO {
	return communitydto.CommunityProposalDTO{
		ID:          pcp.Id,
		Name:        pcp.Name,
		Description: pcp.Description,
		LogoURL:     pcp.LogoUrl,
		BannerURL:   pcp.BannerUrl,
		Rules:       pcp.Rules,
		Categories:  convertProtoCategoriesToDTO(pcp.Categories),
		Status:      pcp.Status,
		CreatedAt:   pcp.CreatedAt.AsTime().Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:   pcp.UpdatedAt.AsTime().Format("2006-01-02T15:04:05Z07:00"),
	}
}

// GetCommunityProposal godoc
// @Summary Get all community proposals
// @Description Retrieves a list of all community proposals.
// @Tags community
// @Accept json
// @Produce json
// @Success 200 {object} communitydto.GetCommunityProposalResponse
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Router /communities/proposals [get]
func (h *CommunityHandler) GetCommunityProposal(c *gin.Context) {
	grpcReq := &pb.GetCommunityProposalRequest{} // Assuming no params for now

	resp, err := h.communityClient.GetCommunityProposal(c.Request.Context(), grpcReq)
	if err != nil {
		h.logger.Error("Failed to fetch community proposals from gRPC service", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch community proposals: " + err.Error()})
		return
	}

	proposalsDTO := make([]communitydto.CommunityProposalDTO, len(resp.Proposals))
	for i, pcp := range resp.Proposals {
		proposalsDTO[i] = convertProtoCommunityProposalToDTO(pcp)
	}

	c.JSON(http.StatusOK, communitydto.GetCommunityProposalResponse{
		Proposals: proposalsDTO,
	})
}

// UpdateCommunityProposal godoc
// @Summary Update a community proposal's status (approve/reject)
// @Description Allows an authorized user (e.g., admin) to approve or reject a community proposal.
// @Tags community
// @Accept json
// @Produce json
// @Param proposal_id path string true "Community Proposal ID"
// @Param request body communitydto.UpdateCommunityProposalRequest true "Update Proposal Payload (only 'approved' field is used from body, proposal_id from path)"
// @Success 200 {object} communitydto.UpdateCommunityProposalResponse
// @Failure 400 {object} map[string]string "error: Invalid request payload or Proposal ID is required"
// @Failure 401 {object} map[string]string "error: Unauthorized"
// @Failure 404 {object} map[string]string "error: Proposal not found"
// @Failure 500 {object} map[string]string "error: Failed to update community proposal"
// @Security BearerAuth
// @Router /communities/proposals/{proposal_id}/status [patch]
func (h *CommunityHandler) UpdateCommunityProposal(c *gin.Context) {
	proposalID := c.Param("proposal_id")
	if proposalID == "" {
		h.logger.Warn("Proposal ID not provided for UpdateCommunityProposal")
		c.JSON(http.StatusBadRequest, gin.H{"error": "Proposal ID is required"})
		return
	}

	var req communitydto.UpdateCommunityProposalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("Invalid request payload for UpdateCommunityProposal", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload: " + err.Error()})
		return
	}

	grpcReq := &pb.UpdateCommunityProposalRequest{
		Id:       proposalID,
		Approved: req.Approved,
	}

	_, err := h.communityClient.UpdateCommunityProposal(c.Request.Context(), grpcReq) // resp is not used as per proto def
	if err != nil {
		h.logger.Error("Failed to update community proposal via gRPC", zap.Error(err), zap.String("proposalID", proposalID))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update community proposal"})
		return
	}

	statusMsg := "rejected"
	if req.Approved {
		statusMsg = "approved"
	}

	c.JSON(http.StatusOK, communitydto.UpdateCommunityProposalResponse{
		Status:  statusMsg,
		Message: "Community proposal status updated successfully.",
	})
}
