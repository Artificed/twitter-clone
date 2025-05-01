package contentdto

import "time"

type GetThreadDisplaysRequest struct {
	Page  int32 `form:"page" binding:"required"`
	Limit int32 `form:"limit" binding:"required"`
}

type MediaInputDTO struct {
	MediaURL  string `json:"media_url" binding:"required,url"`
	MediaType string `json:"media_type" binding:"required,oneof=Image GIF Video"`
}

type PollOptionInputDTO struct {
	OptionText string `json:"option_text" binding:"required,max=255"`
}

type PollInputDTO struct {
	DurationMinutes int32                `json:"duration_minutes" binding:"required,gt=0"`
	Options         []PollOptionInputDTO `json:"options" binding:"required,min=2,max=4,dive"`
}

type CreateThreadRequest struct {
	Content           string          `json:"content" binding:"required,max=1000"`
	ReplyPermission   string          `json:"reply_permission" binding:"required"`
	ScheduledPostTime *time.Time      `json:"scheduled_post_time,omitempty"`
	CommunityID       *string         `json:"community_id,omitempty"`
	Medias            []MediaInputDTO `json:"medias,omitempty"`
	CategoryIDs       []string        `json:"category_ids,omitempty"`
	Poll              *PollInputDTO   `json:"poll,omitempty"`
}