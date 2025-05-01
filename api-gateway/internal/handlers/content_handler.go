package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/Acad600-TPA/WEB-PL-242/api-gateway/internal/client/content"
	contentdto "github.com/Acad600-TPA/WEB-PL-242/api-gateway/internal/dtos/content"
	pb "github.com/Acad600-TPA/WEB-PL-242/proto/content"
	"github.com/gin-gonic/gin"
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
