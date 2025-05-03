package dto

import "time"

type ThreadDisplay struct {
	ID                 string        `json:"id"`
	UserID             string        `json:"user_id"`
	User               UserSummary   `json:"user"`
	Content            string        `json:"content"`
	CreatedAt          time.Time     `json:"created_at"`
	IsAdvertisement    bool          `json:"is_advertisement"`
	Medias             []ThreadMedia `json:"medias,omitempty"`
	Hashtags           []Hashtag     `json:"hashtags,omitempty"`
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