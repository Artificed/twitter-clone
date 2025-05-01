package contentdto

import "time"

type UserSummary struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Username        string `json:"username"`
	ProfileImageURL string `json:"profile_image_url"`
}

type ThreadMedia struct {
	MediaURL  string `json:"media_url"`
	MediaType string `json:"media_type"`
}

type Hashtag struct {
	Text string `json:"text"`
}

type ThreadDisplay struct {
	ID              string        `json:"id"`
	UserID          string        `json:"user_id"`
	User            UserSummary   `json:"user"`
	Content         string        `json:"content"`
	CreatedAt       time.Time     `json:"created_at"`
	IsAdvertisement bool          `json:"is_advertisement"`
	Medias          []ThreadMedia `json:"medias"`
	Hashtags        []Hashtag     `json:"hashtags"`
	LikeCount       int32         `json:"like_count"`
	RepostCount     int32         `json:"repost_count"`
	CommentCount    int32         `json:"comment_count"`
}

type GetThreadDisplaysResponse struct {
	Threads     []ThreadDisplay `json:"threads"`
	HasMoreData bool            `json:"has_more_data"`
}

type CategoryDTO struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type GetCategoriesResponse struct {
	Categories []CategoryDTO `json:"categories"`
}

// --- Create Thread DTOs ---

type CreateThreadResponse struct {
	ThreadID string `json:"thread_id"`
}
