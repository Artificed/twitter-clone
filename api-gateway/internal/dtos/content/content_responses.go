package contentdto

import "time"

type UserSummary struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Username        string `json:"username"`
	IsVerified      bool   `json:"is_verified"`
	ProfileImageURL string `json:"profile_image_url"`
}

type ThreadMedia struct {
	MediaURL  string `json:"media_url"`
	MediaType string `json:"media_type"`
}

type Hashtag struct {
	Text string `json:"text"`
}

type PollOptionDisplay struct {
	ID         string `json:"id"`
	OptionText string `json:"option_text"`
	VoteCount  int32  `json:"vote_count"`
}

type PollDisplay struct {
	ID                string              `json:"id"`
	EndsAt            time.Time           `json:"ends_at"`
	Options           []PollOptionDisplay `json:"options"`
	TotalVotes        int32               `json:"total_votes"`
	UserHasVoted      bool                `json:"user_has_voted"`
	UserVotedOptionID *string             `json:"user_voted_option_id,omitempty"`
}

type ThreadDisplay struct {
	ID                 string        `json:"id"`
	UserID             string        `json:"user_id"`
	User               UserSummary   `json:"user"`
	Content            string        `json:"content"`
	CreatedAt          time.Time     `json:"created_at"`
	IsAdvertisement    bool          `json:"is_advertisement"`
	Medias             []ThreadMedia `json:"medias"`
	Hashtags           []Hashtag     `json:"hashtags"`
	LikeCount          int32         `json:"like_count"`
	RepostCount        int32         `json:"repost_count"`
	CommentCount       int32         `json:"comment_count"`
	PollData           *PollDisplay  `json:"poll_data,omitempty"`
	IsLikedByUser      bool          `json:"is_liked_by_user"`
	IsBookmarkedByUser bool          `json:"is_bookmarked_by_user"`
	IsRepostedByUser   bool          `json:"is_reposted_by_user"`
	IsCommentedByUser  bool          `json:"is_commented_by_user"`
	Categories         []string      `json:"categories,omitempty"`
	ParentThreadID     *string       `json:"parent_thread_id,omitempty"`
	IsPinned           bool          `json:"is_pinned"`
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

type TrendingHashtagDTO struct {
	Text        string `json:"text"`
	ThreadCount int32  `json:"thread_count"`
}

type GetTrendingHashtagsResponse struct {
	TrendingHashtags []TrendingHashtagDTO `json:"trending_hashtags"`
}

type GetThreadDetailsResponse struct {
	Thread  ThreadDisplay   `json:"thread"`
	Replies []ThreadDisplay `json:"replies"`
}

type InteractionResponse struct {
	Message string `json:"message"`
}

type LikeThreadResponse struct {
	Message string `json:"message,omitempty"`
}

type UnlikeThreadResponse struct {
	Message string `json:"message,omitempty"`
}

type RepostThreadResponse struct {
	Message string `json:"message,omitempty"`
}

type UnrepostThreadResponse struct {
	Message string `json:"message,omitempty"`
}

type BookmarkThreadResponse struct {
	Message string `json:"message,omitempty"`
}

type UnbookmarkThreadResponse struct {
	Message string `json:"message,omitempty"`
}

type DeleteThreadResponse struct {
	Message string `json:"message"`
}

// --- User Profile Content Responses ---

type GetUserPostsResponse struct {
	Threads []ThreadDisplay `json:"threads"`
}

type GetUserRepliesResponse struct {
	Threads []ThreadDisplay `json:"threads"`
}

type GetUserLikedThreadsResponse struct {
	Threads []ThreadDisplay `json:"threads"`
}

type UserThreadMediaItemDTO struct {
	ThreadID  string `json:"threadId"`
	UserID    string `json:"userId"`
	MediaType string `json:"mediaType"`
	MediaURL  string `json:"mediaUrl"`
}

type GetUserThreadsWithMediaResponse struct {
	Items []UserThreadMediaItemDTO `json:"items"`
}

type GetUserBookmarkedThreadsResponse struct {
	Threads []ThreadDisplay `json:"threads"`
}

type CommunityThreadMediaItem struct {
	ThreadID  string `json:"thread_id"`
	CommunityId    string `json:"community_id"`
	MediaType string `json:"media_type"`
	MediaURL  string `json:"media_url"`
}

type GetTopCommunityThreadsResponse struct {
	Threads []ThreadDisplay `json:"threads"`
}

type GetCommunityMediaItemResponse struct {
	Medias []CommunityThreadMediaItem `json:"medias"`
}

type GetLatestCommunityThreadsResponse struct {
	Threads []ThreadDisplay `json:"threads"`
}