package handlers

import (
	"net/http"
	"strconv"

	"github.com/Acad600-TPA/WEB-PL-242/api-gateway/internal/client/community"
	communitydto "github.com/Acad600-TPA/WEB-PL-242/api-gateway/internal/dtos/community"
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
