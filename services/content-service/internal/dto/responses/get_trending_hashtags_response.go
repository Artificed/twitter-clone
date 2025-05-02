package responses

import "github.com/Acad600-TPA/WEB-PL-242/services/content-service/internal/dto"

type GetTrendingHashtagsResponse struct {
	TrendingHashtags []dto.TrendingHashtag `json:"trending_hashtags"`
}
