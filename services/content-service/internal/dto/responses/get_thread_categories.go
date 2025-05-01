package responses

import "github.com/Acad600-TPA/WEB-PL-242/services/content-service/internal/dto"

type GetThreadCategoriesResponse struct {
	Categories []dto.ThreadCategoryDTO `json:"categories"`
}
