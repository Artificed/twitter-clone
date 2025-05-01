package services

import (
	"context"
	"log"

	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/internal/dto"
	dto_responses "github.com/Acad600-TPA/WEB-PL-242/services/content-service/internal/dto/responses"
	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/internal/repositories"
)

type ThreadCategoryService struct {
	repo *repositories.ThreadCategoryRepository
}

func NewThreadCategoryService(repo *repositories.ThreadCategoryRepository) *ThreadCategoryService {
	return &ThreadCategoryService{repo: repo}
}

func (s *ThreadCategoryService) GetAllCategories(ctx context.Context) (*dto_responses.GetThreadCategoriesResponse, error) {
	log.Println("Fetching all thread categories from repository")
	categories, err := s.repo.FindAll()
	if err != nil {
		log.Printf("Error fetching categories from repository: %v", err)
		return nil, err
	}

	categoryDTOs := make([]dto.ThreadCategoryDTO, 0, len(categories))
	for _, category := range categories {
		categoryDTOs = append(categoryDTOs, dto.ThreadCategoryDTO{
			ID:   category.ID.String(),
			Name: category.CategoryName,
		})
	}

	response := &dto_responses.GetThreadCategoriesResponse{
		Categories: categoryDTOs,
	}

	log.Printf("Successfully fetched and mapped %d categories", len(categoryDTOs))
	return response, nil
}
