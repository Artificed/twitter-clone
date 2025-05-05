package dtos

type UserSettings struct {
	IsPrivate         bool   `json:"is_private"`
	DisplayFontSize   string `json:"display_font_size"`
	DisplayFontColor  string `json:"display_font_color"`
	IsActive          bool   `json:"is_active"` // Added IsActive field
	NotifyOnLike      bool   `json:"notify_on_like"`
	NotifyOnRepost    bool   `json:"notify_on_repost"`
	NotifyOnFollow    bool   `json:"notify_on_follow"`
	NotifyOnMention   bool   `json:"notify_on_mention"`
	NotifyOnCommunity bool   `json:"notify_on_community"`
}
