package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/Acad600-TPA/WEB-PL-242/api-gateway/internal/client/content"
	contentdto "github.com/Acad600-TPA/WEB-PL-242/api-gateway/internal/dtos/content"
	pb "github.com/Acad600-TPA/WEB-PL-242/proto/content"
	"github.com/gin-gonic/gin"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type ContentHandler struct {
	contentClient content.Client
}

func NewContentHandler(contentClient content.Client) *ContentHandler {
	return &ContentHandler{
		contentClient: contentClient,
	}
}

// GetThreadDisplays godoc
// @Summary Get thread displays
// @Description Get a paginated list of thread displays
// @Tags content
// @Accept json
// @Produce json
// @Param page query int true "Page number"
// @Param limit query int true "Page size"
// @Success 200 {object} contentdto.GetThreadDisplaysResponse
// @Failure 400 {object} map[string]string "error": "Invalid request"
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Router /content/threads [get]
func (h *ContentHandler) GetThreadDisplays(c *gin.Context) {
	pageStr := c.DefaultQuery("page", "1")
	limitStr := c.DefaultQuery("limit", "5")

	page, err := strconv.Atoi(pageStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid page"})
		return
	}
	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid limit"})
		return
	}

	grpcReq := &pb.GetThreadDisplaysRequest{
		Page:  int32(page),
		Limit: int32(limit),
	}

	resp, err := h.contentClient.GetThreadDisplays(c.Request.Context(), grpcReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch threads: " + err.Error()})
		return
	}

	var threads []contentdto.ThreadDisplay
	for _, t := range resp.Threads {
		var medias []contentdto.ThreadMedia
		for _, m := range t.Medias {
			medias = append(medias, contentdto.ThreadMedia{
				MediaURL:  m.MediaUrl,
				MediaType: m.MediaType,
			})
		}
		var hashtags []contentdto.Hashtag
		for _, h := range t.Hashtags {
			hashtags = append(hashtags, contentdto.Hashtag{
				Text: h.Text,
			})
		}
		user := contentdto.UserSummary{
			ID:              t.User.Id,
			Name:            t.User.Name,
			Username:        t.User.Username,
			ProfileImageURL: t.User.ProfileImageUrl,
		}
		var createdAt time.Time
		if t.CreatedAt != nil {
			createdAt = t.CreatedAt.AsTime()
		}
		threads = append(threads, contentdto.ThreadDisplay{
			ID:              t.Id,
			UserID:          t.UserId,
			User:            user,
			Content:         t.Content,
			CreatedAt:       createdAt,
			IsAdvertisement: t.IsAdvertisement,
			Medias:          medias,
			Hashtags:        hashtags,
			LikeCount:       t.LikeCount,
			RepostCount:     t.RepostCount,
			CommentCount:    t.CommentCount,
		})
	}
	c.JSON(http.StatusOK, contentdto.GetThreadDisplaysResponse{
		Threads:     threads,
		HasMoreData: resp.HasMoreData,
	})
}

// GetCategories godoc
// @Summary Get all thread categories
// @Description Get a list of all available thread categories
// @Tags content
// @Accept json
// @Produce json
// @Success 200 {object} contentdto.GetCategoriesResponse
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Router /content/categories [get]
func (h *ContentHandler) GetCategories(c *gin.Context) {
	grpcReq := &pb.GetCategoriesRequest{}

	resp, err := h.contentClient.GetCategories(c.Request.Context(), grpcReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch categories: " + err.Error()})
		return
	}

	var categories []contentdto.CategoryDTO
	for _, cat := range resp.Categories {
		categories = append(categories, contentdto.CategoryDTO{
			ID:   cat.Id,
			Name: cat.Name,
		})
	}

	c.JSON(http.StatusOK, contentdto.GetCategoriesResponse{
		Categories: categories,
	})
}

// CreateThread godoc
// @Summary Create a new thread
// @Description Creates a new thread with optional media, categories, and poll. User ID is extracted from the auth token.
// @Tags content
// @Accept json
// @Produce json
// @Param thread body contentdto.CreateThreadRequest true "Thread Creation Data"
// @Success 201 {object} contentdto.CreateThreadResponse
// @Failure 400 {object} map[string]string "error": "Invalid request body or parameters"
// @Failure 401 {object} map[string]string "error": "Unauthorized"
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Router /content/create-thread [post]
func (h *ContentHandler) CreateThread(c *gin.Context) {
	var req contentdto.CreateThreadRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body: " + err.Error()})
		return
	}

	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID not found in context"})
		return
	}
	userIDStr, ok := userID.(string)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid User ID format in context"})
		return
	}

	grpcReq := &pb.CreateThreadRequest{
		UserId:          userIDStr,
		Content:         req.Content,
		ReplyPermission: req.ReplyPermission,
		CategoryIds:     req.CategoryIDs,
		CommunityId:     req.CommunityID,
	}

	if req.ScheduledPostTime != nil {
		grpcReq.ScheduledPostTime = timestamppb.New(*req.ScheduledPostTime)
	}

	if len(req.Medias) > 0 {
		grpcReq.Medias = make([]*pb.ThreadMediaInput, 0, len(req.Medias))
		for _, m := range req.Medias {
			grpcReq.Medias = append(grpcReq.Medias, &pb.ThreadMediaInput{
				MediaUrl:  m.MediaURL,
				MediaType: m.MediaType,
			})
		}
	}

	if req.Poll != nil {
		grpcPoll := &pb.PollInput{
			DurationMinutes: req.Poll.DurationMinutes,
		}
		if len(req.Poll.Options) > 0 {
			grpcPoll.Options = make([]*pb.PollOptionInput, 0, len(req.Poll.Options))
			for _, o := range req.Poll.Options {
				grpcPoll.Options = append(grpcPoll.Options, &pb.PollOptionInput{
					OptionText: o.OptionText,
				})
			}
		}
		grpcReq.Poll = grpcPoll
	}

	resp, err := h.contentClient.CreateThread(c.Request.Context(), grpcReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create thread: " + err.Error()})
		return
	}

	httpResp := contentdto.CreateThreadResponse{
		ThreadID: resp.ThreadId,
	}

	c.JSON(http.StatusCreated, httpResp)
}
