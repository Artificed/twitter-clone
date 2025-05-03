package requests

import "time"

type ThreadMediaInputDTO struct {
	MediaURL  string `json:"media_url"`
	MediaType string `json:"media_type"`
}

type PollOptionInputDTO struct {
	OptionText string `json:"option_text"`
}

type PollInputDTO struct {
	DurationMinutes int32                `json:"duration_minutes"`
	Options         []PollOptionInputDTO `json:"options"`
}

type CreateThreadRequest struct {
	UserID            string                `json:"user_id"`
	Content           string                `json:"content"`
	ReplyPermission   string                `json:"reply_permission"`
	ScheduledPostTime *time.Time            `json:"scheduled_post_time,omitempty"`
	CommunityID       *string               `json:"community_id,omitempty"`
	Medias            []ThreadMediaInputDTO `json:"medias,omitempty"`
	CategoryIDs       []string              `json:"category_ids,omitempty"`
	Poll              *PollInputDTO         `json:"poll,omitempty"`
	ParentThreadID    string                `json:"parent_thread_id"`
}
