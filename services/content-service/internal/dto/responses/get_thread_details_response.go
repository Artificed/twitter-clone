package responses

import "github.com/Acad600-TPA/WEB-PL-242/services/content-service/internal/dto"

type GetThreadDetailsResponseDTO struct {
	Thread  dto.ThreadDisplay   `json:"thread"`
	Replies []dto.ThreadDisplay `json:"replies"`
}
