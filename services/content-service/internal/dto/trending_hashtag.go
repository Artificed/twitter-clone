package dto

type TrendingHashtag struct {
	Text        string `json:"text" gorm:"column:text"`
	ThreadCount int32  `json:"thread_count" gorm:"column:usage_count"`
}
