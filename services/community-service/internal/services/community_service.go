package services

import "github.com/Acad600-TPA/WEB-PL-242/services/community-service/internal/repositories"

type CommunityService struct {
	communityRepo repositories.CommunityRepository
}

func NewCommunityService(
	communityRepo repositories.CommunityRepository,
) *CommunityService {
	return &CommunityService{
		communityRepo: communityRepo,
	}
}
