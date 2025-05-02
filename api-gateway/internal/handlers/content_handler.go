package handlers

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/Acad600-TPA/WEB-PL-242/api-gateway/internal/client/content"
	contentdto "github.com/Acad600-TPA/WEB-PL-242/api-gateway/internal/dtos/content"
	"github.com/Acad600-TPA/WEB-PL-242/api-gateway/internal/utils"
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

	requestingUserID := ""
	if userID, exists := c.Get("user_id"); exists {
		if userIDStr, ok := userID.(string); ok {
			requestingUserID = userIDStr
		}
	}

	grpcReq := &pb.GetThreadDisplaysRequest{
		Page:             int32(page),
		Limit:            int32(limit),
		RequestingUserId: requestingUserID,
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
			IsVerified:      t.User.IsVerified,
		}
		var createdAt time.Time
		if t.CreatedAt != nil {
			createdAt = t.CreatedAt.AsTime()
		}

		var pollDataDTO *contentdto.PollDisplay
		if t.PollData != nil {
			pollDataDTO = &contentdto.PollDisplay{
				ID:           t.PollData.Id,
				EndsAt:       t.PollData.EndsAt.AsTime(),
				Options:      []contentdto.PollOptionDisplay{},
				TotalVotes:   t.PollData.TotalVotes,
				UserHasVoted: t.PollData.UserHasVoted,
			}
			if t.PollData.UserVotedOptionId != "" {
				userVotedOptionID := t.PollData.UserVotedOptionId
				pollDataDTO.UserVotedOptionID = &userVotedOptionID
			}

			for _, optionPB := range t.PollData.Options {
				pollDataDTO.Options = append(pollDataDTO.Options, contentdto.PollOptionDisplay{
					ID:         optionPB.Id,
					OptionText: optionPB.OptionText,
					VoteCount:  optionPB.VoteCount,
				})
			}
		}

		threads = append(threads, contentdto.ThreadDisplay{
			ID:                 t.Id,
			UserID:             t.UserId,
			User:               user,
			Content:            t.Content,
			CreatedAt:          createdAt,
			IsAdvertisement:    t.IsAdvertisement,
			Medias:             medias,
			Hashtags:           hashtags,
			LikeCount:          t.LikeCount,
			RepostCount:        t.RepostCount,
			CommentCount:       t.CommentCount,
			PollData:           pollDataDTO,
			IsLikedByUser:      t.IsLikedByUser,
			IsBookmarkedByUser: t.IsBookmarkedByUser,
			IsRepostedByUser:   t.IsRepostedByUser,
			IsCommentedByUser:  t.IsCommentedByUser,
			Categories:         t.Categories,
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
// @Description Creates a new thread with optional media, categories, and poll. User ID is extracted from the auth token. Handles media uploads via multipart/form-data.
// @Tags content
// @Accept mpfd
// @Produce json
// @Param content formData string true "Thread content"
// @Param reply_permission formData string true "Reply permission (Everyone, Following, Verified)"
// @Param medias formData file false "Media files (up to 4)"
// @Param scheduled_post_time formData string false "Scheduled post time (ISO 8601 format: YYYY-MM-DDTHH:MM:SSZ)"
// @Param community_id formData string false "Community ID (UUID)"
// @Param category_ids formData string false "JSON array of category IDs (e.g., [\"uuid1\", \"uuid2\"])"
// @Param poll formData string false "JSON object for the poll (see PollInputDTO structure)"
// @Success 201 {object} contentdto.CreateThreadResponse
// @Failure 400 {object} map[string]string "error": "Invalid request body or parameters"
// @Failure 401 {object} map[string]string "error": "Unauthorized"
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Router /content/create-thread [post]
func (h *ContentHandler) CreateThread(c *gin.Context) {
	// Use the custom parser for multipart form data
	req, err := contentdto.ParseCreateThreadRequest(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request format: " + err.Error()})
		return
	}

	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID not found in context"})
		return
	}
	userIDStr, ok := userID.(string)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid User ID format in context"})
		return
	}

	var uploadedMedia []*pb.ThreadMediaInput
	if len(req.MediaFiles) > 0 {
		uploadedMedia = make([]*pb.ThreadMediaInput, 0, len(req.MediaFiles))
		for _, fileHeader := range req.MediaFiles {
			mediaType := utils.InferMediaType(fileHeader.Filename)
			destinationPath := fmt.Sprintf("threads/%s", fileHeader.Filename)
			fileURL, err := utils.UploadImageToSupabase(fileHeader, destinationPath)
			if err != nil {
				log.Printf("Error uploading file %s: %v", fileHeader.Filename, err)
				continue
			}

			uploadedMedia = append(uploadedMedia, &pb.ThreadMediaInput{
				MediaUrl:  fileURL,
				MediaType: mediaType,
			})
		}
	}

	grpcReq := &pb.CreateThreadRequest{
		UserId:          userIDStr,
		Content:         req.Content,
		ReplyPermission: req.ReplyPermission,
		CategoryIds:     req.CategoryIDs,
		CommunityId:     req.CommunityID,
		Medias:          uploadedMedia,
	}

	if req.ScheduledPostTime != nil {
		grpcReq.ScheduledPostTime = timestamppb.New(*req.ScheduledPostTime)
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
		log.Printf("gRPC CreateThread failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create thread: " + err.Error()})
		return
	}

	httpResp := contentdto.CreateThreadResponse{
		ThreadID: resp.ThreadId,
	}

	c.JSON(http.StatusCreated, httpResp)
}

// GetTrendingHashtags godoc
// @Summary Get trending hashtags
// @Description Get a list of trending hashtags based on thread usage count.
// @Tags content
// @Accept json
// @Produce json
// @Param limit query int false "Maximum number of hashtags to return (default: 5)"
// @Success 200 {object} contentdto.GetTrendingHashtagsResponse
// @Failure 400 {object} map[string]string "error": "Invalid limit parameter"
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Router /content/trending-hashtags [get]
func (h *ContentHandler) GetTrendingHashtags(c *gin.Context) {
	limitStr := c.Query("limit")
	var limit *int32

	if limitStr != "" {
		limitVal, err := strconv.Atoi(limitStr)
		if err != nil || limitVal <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid limit parameter"})
			return
		}
		limit32 := int32(limitVal)
		limit = &limit32
	}

	grpcReq := &pb.GetTrendingHashtagsRequest{
		Limit: limit,
	}

	resp, err := h.contentClient.GetTrendingHashtags(c.Request.Context(), grpcReq)
	if err != nil {
		log.Printf("gRPC GetTrendingHashtags failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch trending hashtags: " + err.Error()})
		return
	}

	var hashtagsDTO []contentdto.TrendingHashtagDTO
	if resp.TrendingHashtags != nil {
		hashtagsDTO = make([]contentdto.TrendingHashtagDTO, 0, len(resp.TrendingHashtags))
		for _, ht := range resp.TrendingHashtags {
			if ht == nil {
				continue
			}
			hashtagsDTO = append(hashtagsDTO, contentdto.TrendingHashtagDTO{
				Text:        ht.Text,
				ThreadCount: ht.ThreadCount,
			})
		}
	} else {
		hashtagsDTO = []contentdto.TrendingHashtagDTO{}
	}

	httpResp := contentdto.GetTrendingHashtagsResponse{
		TrendingHashtags: hashtagsDTO,
	}

	c.JSON(http.StatusOK, httpResp)
}

// --- Interaction Handlers ---

// LikeThread godoc
// @Summary Like a thread
// @Description Marks a thread as liked by the authenticated user.
// @Tags content, interaction
// @Accept json
// @Produce json
// @Param thread body contentdto.LikeThreadRequest true "Thread ID to like"
// @Success 200 {object} contentdto.InteractionResponse "message": "Thread liked successfully"
// @Failure 400 {object} map[string]string "error": "Invalid request body or thread ID"
// @Failure 401 {object} map[string]string "error": "Unauthorized"
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Router /content/threads/like [post]
func (h *ContentHandler) LikeThread(c *gin.Context) {
	var req contentdto.LikeThreadRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body: " + err.Error()})
		return
	}

	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID not found in context"})
		return
	}
	userIDStr, ok := userID.(string)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid User ID format in context"})
		return
	}

	grpcReq := &pb.LikeThreadRequest{
		ThreadId: req.ThreadID,
		UserId:   userIDStr,
	}

	_, err := h.contentClient.LikeThread(c.Request.Context(), grpcReq)
	if err != nil {
		log.Printf("gRPC LikeThread failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to like thread: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, contentdto.InteractionResponse{Message: "Thread liked successfully"})
}

// UnlikeThread godoc
// @Summary Unlike a thread
// @Description Removes the like from a thread for the authenticated user.
// @Tags content, interaction
// @Accept json
// @Produce json
// @Param thread body contentdto.UnlikeThreadRequest true "Thread ID to unlike"
// @Success 200 {object} contentdto.InteractionResponse "message": "Thread unliked successfully"
// @Failure 400 {object} map[string]string "error": "Invalid request body or thread ID"
// @Failure 401 {object} map[string]string "error": "Unauthorized"
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Router /content/threads/unlike [post]
func (h *ContentHandler) UnlikeThread(c *gin.Context) {
	var req contentdto.UnlikeThreadRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body: " + err.Error()})
		return
	}

	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID not found in context"})
		return
	}
	userIDStr, ok := userID.(string)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid User ID format in context"})
		return
	}

	grpcReq := &pb.UnlikeThreadRequest{
		ThreadId: req.ThreadID,
		UserId:   userIDStr,
	}

	_, err := h.contentClient.UnlikeThread(c.Request.Context(), grpcReq)
	if err != nil {
		log.Printf("gRPC UnlikeThread failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to unlike thread: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, contentdto.InteractionResponse{Message: "Thread unliked successfully"})
}

// RepostThread godoc
// @Summary Repost a thread
// @Description Marks a thread as reposted by the authenticated user.
// @Tags content, interaction
// @Accept json
// @Produce json
// @Param thread body contentdto.RepostThreadRequest true "Thread ID to repost"
// @Success 200 {object} contentdto.InteractionResponse "message": "Thread reposted successfully"
// @Failure 400 {object} map[string]string "error": "Invalid request body or thread ID"
// @Failure 401 {object} map[string]string "error": "Unauthorized"
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Router /content/threads/repost [post]
func (h *ContentHandler) RepostThread(c *gin.Context) {
	var req contentdto.RepostThreadRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body: " + err.Error()})
		return
	}

	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID not found in context"})
		return
	}
	userIDStr, ok := userID.(string)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid User ID format in context"})
		return
	}

	grpcReq := &pb.RepostThreadRequest{
		ThreadId: req.ThreadID,
		UserId:   userIDStr,
	}

	_, err := h.contentClient.RepostThread(c.Request.Context(), grpcReq)
	if err != nil {
		log.Printf("gRPC RepostThread failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to repost thread: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, contentdto.InteractionResponse{Message: "Thread reposted successfully"})
}

// UnrepostThread godoc
// @Summary Unrepost a thread
// @Description Removes the repost from a thread for the authenticated user.
// @Tags content, interaction
// @Accept json
// @Produce json
// @Param thread body contentdto.UnrepostThreadRequest true "Thread ID to unrepost"
// @Success 200 {object} contentdto.InteractionResponse "message": "Thread unreposted successfully"
// @Failure 400 {object} map[string]string "error": "Invalid request body or thread ID"
// @Failure 401 {object} map[string]string "error": "Unauthorized"
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Router /content/threads/unrepost [post]
func (h *ContentHandler) UnrepostThread(c *gin.Context) {
	var req contentdto.UnrepostThreadRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body: " + err.Error()})
		return
	}

	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID not found in context"})
		return
	}
	userIDStr, ok := userID.(string)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid User ID format in context"})
		return
	}

	grpcReq := &pb.UnrepostThreadRequest{
		ThreadId: req.ThreadID,
		UserId:   userIDStr,
	}

	_, err := h.contentClient.UnrepostThread(c.Request.Context(), grpcReq)
	if err != nil {
		log.Printf("gRPC UnrepostThread failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to unrepost thread: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, contentdto.InteractionResponse{Message: "Thread unreposted successfully"})
}

// BookmarkThread godoc
// @Summary Bookmark a thread
// @Description Adds a thread to the authenticated user's bookmarks.
// @Tags content, interaction
// @Accept json
// @Produce json
// @Param thread body contentdto.BookmarkThreadRequest true "Thread ID to bookmark"
// @Success 200 {object} contentdto.InteractionResponse "message": "Thread bookmarked successfully"
// @Failure 400 {object} map[string]string "error": "Invalid request body or thread ID"
// @Failure 401 {object} map[string]string "error": "Unauthorized"
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Router /content/threads/bookmark [post]
func (h *ContentHandler) BookmarkThread(c *gin.Context) {
	var req contentdto.BookmarkThreadRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body: " + err.Error()})
		return
	}

	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID not found in context"})
		return
	}
	userIDStr, ok := userID.(string)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid User ID format in context"})
		return
	}

	grpcReq := &pb.BookmarkThreadRequest{
		ThreadId: req.ThreadID,
		UserId:   userIDStr,
	}

	_, err := h.contentClient.BookmarkThread(c.Request.Context(), grpcReq)
	if err != nil {
		log.Printf("gRPC BookmarkThread failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to bookmark thread: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, contentdto.InteractionResponse{Message: "Thread bookmarked successfully"})
}

// UnbookmarkThread godoc
// @Summary Unbookmark a thread
// @Description Removes a thread from the authenticated user's bookmarks.
// @Tags content, interaction
// @Accept json
// @Produce json
// @Param thread body contentdto.UnbookmarkThreadRequest true "Thread ID to unbookmark"
// @Success 200 {object} contentdto.InteractionResponse "message": "Thread unbookmarked successfully"
// @Failure 400 {object} map[string]string "error": "Invalid request body or thread ID"
// @Failure 401 {object} map[string]string "error": "Unauthorized"
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Router /content/threads/unbookmark [post]
func (h *ContentHandler) UnbookmarkThread(c *gin.Context) {
	var req contentdto.UnbookmarkThreadRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body: " + err.Error()})
		return
	}

	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID not found in context"})
		return
	}
	userIDStr, ok := userID.(string)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid User ID format in context"})
		return
	}

	grpcReq := &pb.UnbookmarkThreadRequest{
		ThreadId: req.ThreadID,
		UserId:   userIDStr,
	}

	_, err := h.contentClient.UnbookmarkThread(c.Request.Context(), grpcReq)
	if err != nil {
		log.Printf("gRPC UnbookmarkThread failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to unbookmark thread: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, contentdto.InteractionResponse{Message: "Thread unbookmarked successfully"})
}

// GetThreadDetails godoc
// @Summary Get thread details
// @Description Get the details of a specific thread, including its replies.
// @Tags content
// @Accept json
// @Produce json
// @Param thread_id path string true "Thread ID (UUID)"
// @Success 200 {object} contentdto.GetThreadDetailsResponse
// @Failure 400 {object} map[string]string "error": "Invalid thread ID format"
// @Failure 401 {object} map[string]string "error": "Unauthorized" // If requesting_user_id is needed and not found
// @Failure 404 {object} map[string]string "error": "Thread not found"
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Router /content/threads/{thread_id} [get]
func (h *ContentHandler) GetThreadDetails(c *gin.Context) {
	var req contentdto.GetThreadDetailsRequest
	if err := c.ShouldBindUri(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid thread ID format: " + err.Error()})
		return
	}

	requestingUserID := ""
	if userID, exists := c.Get("user_id"); exists {
		if userIDStr, ok := userID.(string); ok {
			requestingUserID = userIDStr
		}
	}

	grpcReq := &pb.GetThreadDetailsRequest{
		ThreadId:         req.ThreadID,
		RequestingUserId: requestingUserID,
	}

	resp, err := h.contentClient.GetThreadDetails(c.Request.Context(), grpcReq)
	if err != nil {
		log.Printf("gRPC GetThreadDetails failed: %v", err)
		if err.Error() == "rpc error: code = NotFound desc = thread not found" { 
			c.JSON(http.StatusNotFound, gin.H{"error": "Thread not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch thread details: " + err.Error()})
		}
		return
	}

	mainThreadDTO, err := convertProtoToThreadDisplayDTO(resp.Thread)
	if err != nil {
		log.Printf("Error converting main thread proto to DTO: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process thread data"})
		return
	}

	var replyDTOs []contentdto.ThreadDisplay
	for _, replyProto := range resp.Replies {
		replyDTO, err := convertProtoToThreadDisplayDTO(replyProto)
		if err != nil {
			log.Printf("Error converting reply proto to DTO: %v", err)
			continue // Skip problematic reply
		}
		replyDTOs = append(replyDTOs, *replyDTO)
	}

	httpResp := contentdto.GetThreadDetailsResponse{
		Thread:  *mainThreadDTO,
		Replies: replyDTOs,
	}

	c.JSON(http.StatusOK, httpResp)
}

func convertProtoToThreadDisplayDTO(t *pb.ThreadDisplay) (*contentdto.ThreadDisplay, error) {
	if t == nil {
		return nil, fmt.Errorf("input thread display proto is nil")
	}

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
		IsVerified:      t.User.IsVerified,
	}
	var createdAt time.Time
	if t.CreatedAt != nil {
		createdAt = t.CreatedAt.AsTime()
	}

	var pollDataDTO *contentdto.PollDisplay
	if t.PollData != nil {
		pollDataDTO = &contentdto.PollDisplay{
			ID:           t.PollData.Id,
			EndsAt:       t.PollData.EndsAt.AsTime(),
			Options:      []contentdto.PollOptionDisplay{},
			TotalVotes:   t.PollData.TotalVotes,
			UserHasVoted: t.PollData.UserHasVoted,
		}
		if t.PollData.UserVotedOptionId != "" {
			userVotedOptionID := t.PollData.UserVotedOptionId
			pollDataDTO.UserVotedOptionID = &userVotedOptionID
		}

		for _, optionPB := range t.PollData.Options {
			pollDataDTO.Options = append(pollDataDTO.Options, contentdto.PollOptionDisplay{
				ID:         optionPB.Id,
				OptionText: optionPB.OptionText,
				VoteCount:  optionPB.VoteCount,
			})
		}
	}

	threadDTO := &contentdto.ThreadDisplay{
		ID:                 t.Id,
		UserID:             t.UserId,
		User:               user,
		Content:            t.Content,
		CreatedAt:          createdAt,
		IsAdvertisement:    t.IsAdvertisement,
		Medias:             medias,
		Hashtags:           hashtags,
		LikeCount:          t.LikeCount,
		RepostCount:        t.RepostCount,
		CommentCount:       t.CommentCount,
		PollData:           pollDataDTO,
		IsLikedByUser:      t.IsLikedByUser,
		IsBookmarkedByUser: t.IsBookmarkedByUser,
		IsRepostedByUser:   t.IsRepostedByUser,
		IsCommentedByUser:  t.IsCommentedByUser,
		Categories:         t.Categories,
	}
	return threadDTO, nil
}
