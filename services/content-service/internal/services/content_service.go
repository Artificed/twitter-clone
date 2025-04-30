package services

import (
	"context"
	"fmt"

	pbUser "github.com/Acad600-TPA/WEB-PL-242/proto/user"
	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/internal/client"
	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/internal/dto"
	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/internal/models"
	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/internal/repositories"
	"gorm.io/gorm"
)

type ContentService struct {
	threadRepo        repositories.ThreadRepository
	likeRepo          repositories.LikeRepository
	repostRepo        repositories.RepostRepository
	mediaRepo         repositories.ThreadMediaRepository
	hashtagRepo       repositories.HashtagRepository
	threadHashtagRepo repositories.ThreadHashtagRepository
}

func NewContentService(
	threadRepo repositories.ThreadRepository,
	likeRepo repositories.LikeRepository,
	repostRepo repositories.RepostRepository,
	mediaRepo repositories.ThreadMediaRepository,
	hashtagRepo repositories.HashtagRepository,
	threadHashtagRepo repositories.ThreadHashtagRepository,
) *ContentService {
	return &ContentService{
		threadRepo:        threadRepo,
		likeRepo:          likeRepo,
		repostRepo:        repostRepo,
		mediaRepo:         mediaRepo,
		hashtagRepo:       hashtagRepo,
		threadHashtagRepo: threadHashtagRepo,
	}
}

func getUserSummary(ctx context.Context, userId string) (*dto.UserSummary, error) {
	userClient, _, err := client.NewUserServiceClient()
	if err != nil {
		return nil, err
	}

	req := pbUser.FindUserByIdRequest{Id: userId}
	response, err := userClient.FindUserById(ctx, &req)
	if err != nil {
		return nil, err
	}

	summary := dto.UserSummary{
		ID:              response.User.Id,
		Name:            response.User.Name,
		Username:        response.User.Username,
		ProfileImageURL: response.User.ProfileImageUrl,
	}

	return &summary, nil
}

func (s *ContentService) getReleventThreads(ctx context.Context, requestingUserID string, tab string, page int, limit int) ([]models.Thread, error) {
	const nonAdsPerPage = 4
	const adsPerPage = 1
	offset := (page - 1) * (nonAdsPerPage + adsPerPage)

	nonAdThreadsResult, err := s.threadRepo.FindNonAdvertisementsSortedByNewest(offset, nonAdsPerPage)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch non-advertisement threads: %w", err)
	}
	nonAdThreads := nonAdThreadsResult.Data

	adsResult, err := s.threadRepo.FindAdvertisements(page, adsPerPage)
	var adThread *models.Thread
	if err != nil {
		if err == gorm.ErrRecordNotFound || len(adsResult.Data) == 0 {
			adThread = nil
		} else {
			return nil, fmt.Errorf("failed to fetch advertisement threads: %w", err)
		}
	} else if len(adsResult.Data) > 0 {
		adThread = &adsResult.Data[0]
	}

	finalThreadList := []models.Thread{}
	finalThreadList = append(finalThreadList, nonAdThreads...)
	if adThread != nil {
		finalThreadList = append(finalThreadList, *adThread)
	}
	return finalThreadList, nil
}

func (s *ContentService) GetThreadDisplays(ctx context.Context, requestingUserID string, tab string, page int, limit int) (*[]dto.ThreadDisplay, error) {
	threads, err := s.getReleventThreads(ctx, requestingUserID, tab, page, limit)
	if err != nil {
		return nil, err
	}

	var threadDisplays []dto.ThreadDisplay

	for _, thread := range threads {
		userData, err := getUserSummary(ctx, thread.UserID.String())
		if err != nil {
			return nil, fmt.Errorf("failed to get user summary for thread %s: %w", thread.ID, err)
		}

		threadMedias, err := s.mediaRepo.FindByThreadID(thread.ID)
		if err != nil {
			return nil, err
		}

		var threadMediaDTOs []dto.ThreadMedia
		for _, media := range threadMedias {
			threadMediaDTOs = append(threadMediaDTOs, dto.ThreadMedia{
				MediaType: string(media.MediaType),
				MediaURL:  media.MediaURL,
			})
		}

		hashtags, err := s.threadHashtagRepo.FindByThreadID(thread.ID)
		if err != nil {
			return nil, err
		}

		var hashtagDTOs []dto.Hashtag
		for _, hashtag := range hashtags {
			hashtagDTOs = append(hashtagDTOs, dto.Hashtag{
				Text: hashtag.Hashtag.Text,
			})
		}

		likeCount, err := s.likeRepo.CountByThreadID(thread.ID)
		if err != nil {
			return nil, err
		}

		repostCount, err := s.repostRepo.CountByThreadID(thread.ID)
		if err != nil {
			return nil, err
		}

		commentCount, err := s.threadRepo.CountReplies(thread.ID)
		if err != nil {
			return nil, err
		}

		newThreadDisplay := &dto.ThreadDisplay{
			ID:              thread.ID.String(),
			UserID:          thread.UserID.String(),
			User:            *userData,
			Content:         thread.Content,
			CreatedAt:       thread.CreatedAt,
			IsAdvertisement: thread.IsAdvertisement,
			Medias:          threadMediaDTOs,
			Hashtags:        hashtagDTOs,
			LikeCount:       int32(likeCount),
			RepostCount:     int32(repostCount),
			CommentCount:    int32(commentCount),
		}
		threadDisplays = append(threadDisplays, *newThreadDisplay)
	}

	return &threadDisplays, nil
}
