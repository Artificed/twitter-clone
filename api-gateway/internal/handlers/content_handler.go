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
// @Description Retrieves a paginated list of threads, including advertisements.
// @Tags content
// @Accept json
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(5)
// @Success 200 {object} contentdto.GetThreadDisplaysResponse
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Security BearerAuth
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

		threadDTO := contentdto.ThreadDisplay{ // Renamed 'threads' to 'threadDTO' for clarity in this scope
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
			IsPinned:           t.IsPinned, // Map IsPinned
		}

		// Map ParentThreadID if it exists
		if t.ParentThreadId != nil {
			threadDTO.ParentThreadID = t.ParentThreadId // Assign pointer directly
		}

		threads = append(threads, threadDTO) // Append the constructed DTO
	}
	c.JSON(http.StatusOK, contentdto.GetThreadDisplaysResponse{
		Threads:     threads,
		HasMoreData: resp.HasMoreData,
	})
}

// GetCategories godoc
// @Summary Get all categories
// @Description Retrieves a list of all available content categories.
// @Tags content
// @Accept json
// @Produce json
// @Success 200 {object} contentdto.GetCategoriesResponse
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Security BearerAuth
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
// @Description Creates a new thread, potentially with media, poll, categories, etc.
// @Tags content
// @Accept json
// @Produce json
// @Param thread body contentdto.CreateThreadRequest true "Thread creation payload"
// @Success 201 {object} contentdto.CreateThreadResponse
// @Failure 400 {object} map[string]string "error": "Invalid input"
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Security BearerAuth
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
		ParentThreadId:  &req.ParentThreadID,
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
// @Description Retrieves a list of currently trending hashtags based on usage.
// @Tags content
// @Accept json
// @Produce json
// @Param limit query int false "Maximum number of hashtags to return" default(5)
// @Success 200 {object} contentdto.GetTrendingHashtagsResponse
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Security BearerAuth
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
// @Description Marks a thread as liked by the current user.
// @Tags content, interaction
// @Accept json
// @Produce json
// @Param like body contentdto.LikeThreadRequest true "Like request payload"
// @Success 200 {object} map[string]string "message": "Thread liked successfully"
// @Failure 400 {object} map[string]string "error": "Invalid input"
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Security BearerAuth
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
// @Description Removes the like mark from a thread for the current user.
// @Tags content, interaction
// @Accept json
// @Produce json
// @Param unlike body contentdto.UnlikeThreadRequest true "Unlike request payload"
// @Success 200 {object} map[string]string "message": "Thread unliked successfully"
// @Failure 400 {object} map[string]string "error": "Invalid input"
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Security BearerAuth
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
// @Description Marks a thread as reposted by the current user.
// @Tags content, interaction
// @Accept json
// @Produce json
// @Param repost body contentdto.RepostThreadRequest true "Repost request payload"
// @Success 200 {object} map[string]string "message": "Thread reposted successfully"
// @Failure 400 {object} map[string]string "error": "Invalid input"
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Security BearerAuth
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
// @Description Removes the repost mark from a thread for the current user.
// @Tags content, interaction
// @Accept json
// @Produce json
// @Param unrepost body contentdto.UnrepostThreadRequest true "Unrepost request payload"
// @Success 200 {object} map[string]string "message": "Thread unreposted successfully"
// @Failure 400 {object} map[string]string "error": "Invalid input"
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Security BearerAuth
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
// @Description Adds a thread to the current user's bookmarks.
// @Tags content, interaction
// @Accept json
// @Produce json
// @Param bookmark body contentdto.BookmarkThreadRequest true "Bookmark request payload"
// @Success 200 {object} map[string]string "message": "Thread bookmarked successfully"
// @Failure 400 {object} map[string]string "error": "Invalid input"
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Security BearerAuth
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
// @Description Removes a thread from the current user's bookmarks.
// @Tags content, interaction
// @Accept json
// @Produce json
// @Param unbookmark body contentdto.UnbookmarkThreadRequest true "Unbookmark request payload"
// @Success 200 {object} map[string]string "message": "Thread unbookmarked successfully"
// @Failure 400 {object} map[string]string "error": "Invalid input"
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Security BearerAuth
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
// @Description Retrieves details for a specific thread, including its replies.
// @Tags content
// @Accept json
// @Produce json
// @Param thread_id path string true "Thread ID (UUID)"
// @Success 200 {object} contentdto.GetThreadDetailsResponse
// @Failure 400 {object} map[string]string "error": "Invalid thread ID format"
// @Failure 404 {object} map[string]string "error": "Thread not found"
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Security BearerAuth
// @Router /content/threads/{thread_id} [get]
func (h *ContentHandler) GetThreadDetails(c *gin.Context) {
	thread_id := c.Param("thread_id")

	requestingUserID := ""
	if userID, exists := c.Get("user_id"); exists {
		if userIDStr, ok := userID.(string); ok {
			requestingUserID = userIDStr
		}
	}

	grpcReq := &pb.GetThreadDetailsRequest{
		ThreadId:         thread_id,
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
		IsPinned:           t.IsPinned, // Map IsPinned
	}

	// Map ParentThreadID if it exists
	if t.ParentThreadId != nil {
		threadDTO.ParentThreadID = t.ParentThreadId // Assign pointer directly
	}

	return threadDTO, nil
}

// --- User Profile Content Handlers ---

// GetUserPosts godoc
// @Summary Get a user's posts
// @Description Get all top-level posts created by a specific user.
// @Tags content, user-profile
// @Accept json
// @Produce json
// @Param user_id path string true "Target User ID (UUID)"
// @Success 200 {object} contentdto.GetUserPostsResponse
// @Failure 400 {object} map[string]string "error": "Invalid user ID format"
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Security BearerAuth
// @Router /users/{user_id}/posts [get]
func (h *ContentHandler) GetUserPosts(c *gin.Context) {
	targetUserID := c.Param("user_id")
	if targetUserID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Target user ID is required"})
		return
	}

	requestingUserID := ""
	if userID, exists := c.Get("user_id"); exists {
		if userIDStr, ok := userID.(string); ok {
			requestingUserID = userIDStr
		}
	}

	grpcReq := &pb.GetUserPostsRequest{
		TargetUserId:     targetUserID,
		RequestingUserId: requestingUserID,
	}

	resp, err := h.contentClient.GetUserPosts(c.Request.Context(), grpcReq)
	if err != nil {
		log.Printf("gRPC GetUserPosts failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch user posts: " + err.Error()})
		return
	}

	var threadsDTO []contentdto.ThreadDisplay
	for _, threadProto := range resp.Threads {
		threadDTO, err := convertProtoToThreadDisplayDTO(threadProto)
		if err != nil {
			log.Printf("Error converting user post proto to DTO: %v", err)
			continue // Skip problematic thread
		}
		threadsDTO = append(threadsDTO, *threadDTO)
	}

	httpResp := contentdto.GetUserPostsResponse{
		Threads: threadsDTO,
	}
	c.JSON(http.StatusOK, httpResp)
}

// GetUserReplies godoc
// @Summary Get a user's replies
// @Description Get all replies created by a specific user.
// @Tags content, user-profile
// @Accept json
// @Produce json
// @Param user_id path string true "Target User ID (UUID)"
// @Success 200 {object} contentdto.GetUserRepliesResponse
// @Failure 400 {object} map[string]string "error": "Invalid user ID format"
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Security BearerAuth
// @Router /users/{user_id}/replies [get]
func (h *ContentHandler) GetUserReplies(c *gin.Context) {
	targetUserID := c.Param("user_id")
	if targetUserID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Target user ID is required"})
		return
	}

	requestingUserID := ""
	if userID, exists := c.Get("user_id"); exists {
		if userIDStr, ok := userID.(string); ok {
			requestingUserID = userIDStr
		}
	}

	grpcReq := &pb.GetUserRepliesRequest{
		TargetUserId:     targetUserID,
		RequestingUserId: requestingUserID,
	}

	resp, err := h.contentClient.GetUserReplies(c.Request.Context(), grpcReq)
	if err != nil {
		log.Printf("gRPC GetUserReplies failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch user replies: " + err.Error()})
		return
	}

	var repliesDTO []contentdto.ThreadDisplay
	for _, replyProto := range resp.Threads {
		replyDTO, err := convertProtoToThreadDisplayDTO(replyProto)
		if err != nil {
			log.Printf("Error converting user reply proto to DTO: %v", err)
			continue // Skip problematic reply
		}
		repliesDTO = append(repliesDTO, *replyDTO)
	}

	httpResp := contentdto.GetUserRepliesResponse{
		Threads: repliesDTO,
	}
	c.JSON(http.StatusOK, httpResp)
}

// GetUserLikedThreads godoc
// @Summary Get threads liked by a user
// @Description Get all threads liked by a specific user.
// @Tags content, user-profile
// @Accept json
// @Produce json
// @Param user_id path string true "Target User ID (UUID)"
// @Success 200 {object} contentdto.GetUserLikedThreadsResponse
// @Failure 400 {object} map[string]string "error": "Invalid user ID format"
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Security BearerAuth
// @Router /users/{user_id}/likes [get]
func (h *ContentHandler) GetUserLikedThreads(c *gin.Context) {
	targetUserID := c.Param("user_id")
	if targetUserID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Target user ID is required"})
		return
	}

	requestingUserID := ""
	if userID, exists := c.Get("user_id"); exists {
		if userIDStr, ok := userID.(string); ok {
			requestingUserID = userIDStr
		}
	}

	grpcReq := &pb.GetUserLikedThreadsRequest{
		TargetUserId:     targetUserID,
		RequestingUserId: requestingUserID,
	}

	resp, err := h.contentClient.GetUserLikedThreads(c.Request.Context(), grpcReq)
	if err != nil {
		log.Printf("gRPC GetUserLikedThreads failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch user liked threads: " + err.Error()})
		return
	}

	var likedThreadsDTO []contentdto.ThreadDisplay
	for _, threadProto := range resp.Threads {
		threadDTO, err := convertProtoToThreadDisplayDTO(threadProto)
		if err != nil {
			log.Printf("Error converting liked thread proto to DTO: %v", err)
			continue // Skip problematic thread
		}
		likedThreadsDTO = append(likedThreadsDTO, *threadDTO)
	}

	httpResp := contentdto.GetUserLikedThreadsResponse{
		Threads: likedThreadsDTO,
	}
	c.JSON(http.StatusOK, httpResp)
}

// GetUserThreadsWithMedia godoc
// @Summary Get user's threads with media
// @Description Get a list of media items from threads created by a specific user.
// @Tags content, user-profile
// @Accept json
// @Produce json
// @Param user_id path string true "Target User ID (UUID)"
// @Success 200 {object} contentdto.GetUserThreadsWithMediaResponse
// @Failure 400 {object} map[string]string "error": "Invalid user ID format"
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Security BearerAuth
// @Router /users/{user_id}/media [get]
func (h *ContentHandler) GetUserThreadsWithMedia(c *gin.Context) {
	targetUserID := c.Param("user_id")
	if targetUserID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Target user ID is required"})
		return
	}

	grpcReq := &pb.GetUserThreadsWithMediaRequest{
		TargetUserId: targetUserID,
	}

	resp, err := h.contentClient.GetUserThreadsWithMedia(c.Request.Context(), grpcReq)
	if err != nil {
		log.Printf("gRPC GetUserThreadsWithMedia failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch user threads with media: " + err.Error()})
		return
	}

	var mediaItemsDTO []contentdto.UserThreadMediaItemDTO
	for _, itemProto := range resp.Items {
		mediaItemsDTO = append(mediaItemsDTO, contentdto.UserThreadMediaItemDTO{
			ThreadID:  itemProto.ThreadId,
			UserID:    itemProto.UserId,
			MediaType: itemProto.MediaType,
			MediaURL:  itemProto.MediaUrl,
		})
	}

	httpResp := contentdto.GetUserThreadsWithMediaResponse{
		Items: mediaItemsDTO,
	}
	c.JSON(http.StatusOK, httpResp)
}

// DeleteThread godoc
// @Summary Delete a thread
// @Description Deletes a thread and all associated data (likes, reposts, replies, etc.) if the requesting user is the owner.
// @Tags content
// @Accept json
// @Produce json
// @Param thread_id path string true "Thread ID (UUID) to delete"
// @Success 200 {object} contentdto.DeleteThreadResponse "message": "Thread deleted successfully"
// @Failure 400 {object} map[string]string "error": "Invalid thread ID format"
// @Failure 401 {object} map[string]string "error": "User ID not found in context"
// @Failure 403 {object} map[string]string "error": "User does not have permission to delete this thread"
// @Failure 404 {object} map[string]string "error": "Thread not found"
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Security BearerAuth
// @Router /content/threads/{thread_id} [delete]
func (h *ContentHandler) DeleteThread(c *gin.Context) {
	var req contentdto.DeleteThreadRequest
	if err := c.ShouldBindUri(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid thread ID format: " + err.Error()})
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
	req.RequestingUserID = userIDStr // Set the user ID from context

	grpcReq := &pb.DeleteThreadRequest{
		ThreadId: req.ThreadID,
		UserId:   req.RequestingUserID,
	}

	resp, err := h.contentClient.DeleteThread(c.Request.Context(), grpcReq)
	if err != nil {
		log.Printf("gRPC DeleteThread failed: %v", err)
		// TODO: Map specific gRPC error codes (NotFound, PermissionDenied) to HTTP status codes
		// For now, using a generic error message, but ideally check err details
		if err.Error() == "rpc error: code = NotFound desc = thread not found" { // Example check
			c.JSON(http.StatusNotFound, gin.H{"error": "Thread not found"})
		} else if err.Error() == "rpc error: code = PermissionDenied desc = user does not have permission to delete this thread" { // Example check
			c.JSON(http.StatusForbidden, gin.H{"error": "User does not have permission to delete this thread"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete thread: " + err.Error()})
		}
		return
	}

	if !resp.Success {
		// This case might be redundant if errors are handled above, but included for completeness
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete thread, operation reported unsuccessful"})
		return
	}

	c.JSON(http.StatusOK, contentdto.DeleteThreadResponse{Message: "Thread deleted successfully"})
}

// GetUserBookmarkedThreads godoc
// @Summary Get threads bookmarked by a user
// @Description Retrieves all threads bookmarked by a specific user.
// @Tags content, user-profile
// @Accept json
// @Produce json
// @Param user_id path string true "Target User ID (UUID)"
// @Success 200 {object} contentdto.GetUserBookmarkedThreadsResponse
// @Failure 400 {object} map[string]string "error": "Invalid user ID format"
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Security BearerAuth
// @Router /users/{user_id}/bookmarks [get]
func (h *ContentHandler) GetUserBookmarkedThreads(c *gin.Context) {
	var req contentdto.GetUserBookmarkedThreadsRequest
	if err := c.ShouldBindUri(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid target user ID format: " + err.Error()})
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
	req.RequestingUserID = userIDStr

	if req.TargetUserID != req.RequestingUserID {
		c.JSON(http.StatusForbidden, gin.H{"error": "You can only view your own bookmarked threads"})
		return
	}

	grpcReq := &pb.GetUserBookmarkedThreadsRequest{
		UserId: req.TargetUserID,
	}

	resp, err := h.contentClient.GetUserBookmarkedThreads(c.Request.Context(), grpcReq)
	if err != nil {
		log.Printf("gRPC GetUserBookmarkedThreads failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch user bookmarked threads: " + err.Error()})
		return
	}

	var bookmarkedThreadsDTO []contentdto.ThreadDisplay
	for _, threadProto := range resp.Threads {
		threadDTO, err := convertProtoToThreadDisplayDTO(threadProto)
		if err != nil {
			log.Printf("Error converting bookmarked thread proto to DTO: %v", err)
			continue
		}
		bookmarkedThreadsDTO = append(bookmarkedThreadsDTO, *threadDTO)
	}

	httpResp := contentdto.GetUserBookmarkedThreadsResponse{
		Threads: bookmarkedThreadsDTO,
	}
	c.JSON(http.StatusOK, httpResp)
}

// GetTopCommunityThreads godoc
// @Summary Get top threads in a community
// @Description Retrieves a list of top threads in a specific community.
// @Tags content
// @Accept json
// @Produce json
// @Param community_id query string true "Community ID"
// @Success 200 {object} contentdto.GetTopCommunityThreadsResponse
// @Failure 400 {object} map[string]string "error": "Invalid input"
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Security BearerAuth
// @Router /content/top-community-threads [get]
func (h *ContentHandler) GetTopCommunityThreads(c *gin.Context) {
	communityID := c.Query("community_id")
	if communityID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Community ID is required"})
		return
	}

	grpcReq := &pb.GetTopCommunityThreadsRequest{
		CommunityId: communityID,
	}

	resp, err := h.contentClient.GetTopCommunityThreads(c.Request.Context(), grpcReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch top threads: " + err.Error()})
		return
	}

	var threads []contentdto.ThreadDisplay
	for _, threadProto := range resp.Threads {
		dto, err := convertProtoToThreadDisplayDTO(threadProto) 
		if err != nil {
			log.Printf("Error converting top community thread proto to DTO: %v for thread ID %s", err, threadProto.GetId())
			continue
		}
		if dto != nil {
			threads = append(threads, *dto)
		}
	}

	c.JSON(http.StatusOK, contentdto.GetTopCommunityThreadsResponse{
		Threads: threads,
	})
}

// GetCommunityMediaItems godoc
// @Summary Get media items in a community
// @Description Retrieves a list of media items in a specific community.
// @Tags content
// @Accept json
// @Produce json
// @Param community_id query string true "Community ID"
// @Param limit query int false "Limit"
// @Param offset query int false "Offset"
// @Success 200 {object} contentdto.GetCommunityMediaItemResponse
// @Failure 400 {object} map[string]string "error": "Invalid input"
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Security BearerAuth
// @Router /content/community-media-items [get]
func (h *ContentHandler) GetCommunityMediaItems(c *gin.Context) {
	communityID := c.Query("community_id")
	if communityID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Community ID is required"})
		return
	}

	limitStr := c.DefaultQuery("limit", "10")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid limit"})
		return
	}

	offsetStr := c.DefaultQuery("offset", "0")
	offset, err := strconv.Atoi(offsetStr)
	if err != nil || offset < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid offset"})
		return
	}

	grpcReq := &pb.GetCommunityMediaItemRequest{
		CommunityId: communityID,
		Limit:       int32(limit),
		Offset:      int32(offset),
	}

	resp, err := h.contentClient.GetCommunityMediaItems(c.Request.Context(), grpcReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch media items: " + err.Error()})
		return
	}

	medias := mapMediaItemsToDTO(resp.Medias)

	c.JSON(http.StatusOK, contentdto.GetCommunityMediaItemResponse{
		Medias: medias,
	})
}

// GetLatestCommunityThreads godoc
// @Summary Get latest threads in a community
// @Description Retrieves a list of the latest threads in a specific community.
// @Tags content
// @Accept json
// @Produce json
// @Param community_id query string true "Community ID"
// @Success 200 {object} contentdto.GetLatestCommunityThreadsResponse
// @Failure 400 {object} map[string]string "error": "Invalid input"
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Security BearerAuth
// @Router /content/latest-community-threads [get]
func (h *ContentHandler) GetLatestCommunityThreads(c *gin.Context) {
	communityID := c.Query("community_id")
	if communityID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Community ID is required"})
		return
	}

	grpcReq := &pb.GetLatestCommunityThreadsRequest{
		CommunityId: communityID,
	}

	resp, err := h.contentClient.GetLatestCommunityThreads(c.Request.Context(), grpcReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch latest threads: " + err.Error()})
		return
	}

	var threads []contentdto.ThreadDisplay
	for _, threadProto := range resp.Threads {
		dto, err := convertProtoToThreadDisplayDTO(threadProto) // Use the correct conversion function
		if err != nil {
			log.Printf("Error converting latest community thread proto to DTO: %v for thread ID %s", err, threadProto.GetId())
			// Optionally skip this thread or return an error for the whole request
			continue
		}
		if dto != nil {
			threads = append(threads, *dto)
		}
	}

	c.JSON(http.StatusOK, contentdto.GetLatestCommunityThreadsResponse{
		Threads: threads,
	})
}

// Map gRPC ThreadMedia to DTO
func mapThreadMediaToDTO(mediaItems []*pb.ThreadMedia) []contentdto.ThreadMedia {
	mapped := make([]contentdto.ThreadMedia, len(mediaItems))
	for i, media := range mediaItems {
		mapped[i] = contentdto.ThreadMedia{
			MediaURL:  media.MediaUrl,
			MediaType: media.MediaType,
		}
	}
	return mapped
}

// Updated mapThreadDisplayToDTO to use mapThreadMediaToDTO
func mapThreadDisplayToDTO(thread *pb.ThreadDisplay) contentdto.ThreadDisplay {
	return contentdto.ThreadDisplay{
		ID:                 thread.Id,
		UserID:             thread.UserId,
		Content:            thread.Content,
		CreatedAt:          thread.CreatedAt.AsTime(),
		LikeCount:          thread.LikeCount,
		RepostCount:        thread.RepostCount,
		CommentCount:       thread.CommentCount,
		IsLikedByUser:      thread.IsLikedByUser,
		IsBookmarkedByUser: thread.IsBookmarkedByUser,
		IsRepostedByUser:   thread.IsRepostedByUser,
		Medias:             mapThreadMediaToDTO(thread.Medias),
	}
}

// Map gRPC CommunityThreadMediaItem to DTO
func mapMediaItemsToDTO(mediaItems []*pb.CommunityThreadMediaItem) []contentdto.CommunityThreadMediaItem {
	mapped := make([]contentdto.CommunityThreadMediaItem, len(mediaItems))
	for i, media := range mediaItems {
		mapped[i] = contentdto.CommunityThreadMediaItem{
			ThreadID:    media.ThreadId,
			CommunityId: media.CommunityId,
			MediaType:   media.MediaType,
			MediaURL:    media.MediaUrl,
		}
	}
	return mapped
}
