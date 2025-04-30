package responses

import "github.com/Acad600-TPA/WEB-PL-242/services/content-service/internal/dto"

type GetThreadDisplaysResponse struct {
	Threads     []dto.ThreadDisplay `json:"threads"`
	HasMoreData bool                `json:"has_more_data"`
}
