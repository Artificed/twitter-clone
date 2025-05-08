package dto

type CommunityThreadMediaItem struct {
	ThreadID    string `json:"thread_id"`
	CommunityID string `json:"community_id"`
	MediaType   string `json:"media_type"`
	MediaURL    string `json:"media_url"`
}
