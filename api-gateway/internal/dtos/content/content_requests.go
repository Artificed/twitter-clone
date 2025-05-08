package contentdto

import (
	"encoding/json"
	"log"
	"mime/multipart"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type GetThreadDisplaysRequest struct {
	Page             int32  `form:"page" binding:"required"`
	Limit            int32  `form:"limit" binding:"required"`
	RequestingUserID string `form:"requesting_user_id"`
}

// MediaInputDTO is now primarily for the JSON string part if needed,
// but files will be handled separately.
type MediaInputDTO struct {
	// We might not need this if we just rely on the file headers,
	// but keeping it for potential future use or if metadata is sent separately.
	// MediaType string `json:"media_type"` // Example: Could be inferred or sent separately
}

type PollOptionInputDTO struct {
	OptionText string `json:"option_text" binding:"required,max=255"`
}

type PollInputDTO struct {
	DurationMinutes int32                `json:"duration_minutes" binding:"required,gt=0"`
	Options         []PollOptionInputDTO `json:"options" binding:"required,min=2,max=4,dive"`
}

type CreateThreadRequest struct {
	Content           string `form:"content" binding:"required,max=1000"`
	ReplyPermission   string `form:"reply_permission" binding:"required"`
	ScheduledPostTime *time.Time
	CommunityID       *string                 `form:"community_id"`
	MediaFiles        []*multipart.FileHeader `form:"medias"`
	CategoryIDs       []string
	Poll              *PollInputDTO

	ScheduledPostTimeString string `form:"scheduled_post_time"`
	CategoryIDsString       string `form:"category_ids"`
	PollString              string `form:"poll"`
	ParentThreadID          string `form:"parent_thread_id"`
}

func ParseCreateThreadRequest(c *gin.Context) (*CreateThreadRequest, error) {
	var req CreateThreadRequest
	if err := c.ShouldBind(&req); err != nil {
		log.Printf("Initial bind error: %v", err)
	}

	form, err := c.MultipartForm()
	if err == nil {
		req.MediaFiles = form.File["medias"]
	} else if err != http.ErrNotMultipart {
		return nil, err
	}

	if req.ScheduledPostTimeString != "" {
		parsedTime, err := time.Parse(time.RFC3339, req.ScheduledPostTimeString)
		if err == nil {
			req.ScheduledPostTime = &parsedTime
		}
	}

	if req.CategoryIDsString != "" {
		var catIDs []string
		if err := json.Unmarshal([]byte(req.CategoryIDsString), &catIDs); err == nil {
			req.CategoryIDs = catIDs
		}
	}

	if req.PollString != "" {
		var poll PollInputDTO
		if err := json.Unmarshal([]byte(req.PollString), &poll); err == nil {
			req.Poll = &poll
		}
	}

	return &req, nil
}

type GetTrendingHashtagsRequest struct {
	Limit *int32 `form:"limit"`
}

type GetThreadDetailsRequest struct {
	ThreadID         string `uri:"thread_id" binding:"required,uuid"`
	RequestingUserID string
}

type LikeThreadRequest struct {
	ThreadID string `json:"thread_id" binding:"required,uuid"`
}

type UnlikeThreadRequest struct {
	ThreadID string `json:"thread_id" binding:"required,uuid"`
}

type RepostThreadRequest struct {
	ThreadID string `json:"thread_id" binding:"required,uuid"`
}

type UnrepostThreadRequest struct {
	ThreadID string `json:"thread_id" binding:"required,uuid"`
}

type BookmarkThreadRequest struct {
	ThreadID string `json:"thread_id" binding:"required,uuid"`
}

type UnbookmarkThreadRequest struct {
	ThreadID string `json:"thread_id" binding:"required,uuid"`
}

type DeleteThreadRequest struct {
	ThreadID         string `uri:"thread_id" binding:"required,uuid"` // From path parameter
	RequestingUserID string // Set internally from middleware/context
}

// --- User Profile Content Requests ---

type GetUserPostsRequest struct {
	TargetUserID     string `uri:"user_id" binding:"required,uuid"` // From path parameter
	RequestingUserID string // Set internally from middleware/context
}

type GetUserRepliesRequest struct {
	TargetUserID     string `uri:"user_id" binding:"required,uuid"` // From path parameter
	RequestingUserID string // Set internally from middleware/context
}

type GetUserLikedThreadsRequest struct {
	TargetUserID     string `uri:"user_id" binding:"required,uuid"` // From path parameter
	RequestingUserID string // Set internally from middleware/context
}

type GetUserThreadsWithMediaRequest struct {
	TargetUserID string `uri:"user_id" binding:"required,uuid"` // From path parameter
}

type GetUserBookmarkedThreadsRequest struct {
	TargetUserID     string `uri:"user_id" binding:"required,uuid"` // From path parameter
	RequestingUserID string // Set internally from middleware/context
}

// GetTopCommunityThreadsRequest defines parameters for fetching top threads in a community.
type GetTopCommunityThreadsRequest struct {
	CommunityID string `json:"community_id" binding:"required"`
}

// GetCommunityMediaItemRequest defines parameters for fetching media items in a community.
type GetCommunityMediaItemRequest struct {
	CommunityID string `json:"community_id" binding:"required"`
	Limit       int32  `json:"limit" binding:"omitempty,gte=1,lte=100"`
	Offset      int32  `json:"offset" binding:"omitempty,gte=0"`
}

// GetLatestCommunityThreadsRequest defines parameters for fetching the latest threads in a community.
type GetLatestCommunityThreadsRequest struct {
	CommunityID string `json:"community_id" binding:"required"`
}