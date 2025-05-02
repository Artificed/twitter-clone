package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"

	pbUser "github.com/Acad600-TPA/WEB-PL-242/proto/user"
	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/internal/client"
	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/internal/dto"
	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/internal/models"
	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/internal/repositories"
	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/pkg/logging"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type ContentService struct {
	threadRepo          repositories.ThreadRepository
	likeRepo            repositories.LikeRepository
	repostRepo          repositories.RepostRepository
	mediaRepo           repositories.ThreadMediaRepository
	hashtagRepo         repositories.HashtagRepository
	threadHashtagRepo   repositories.ThreadHashtagRepository
	pollRepo            repositories.PollRepository
	pollOptionRepo      repositories.PollOptionRepository
	pollVoteRepo        repositories.IPollVoteRepository
	bookmarkRepo        repositories.BookmarkRepository
	categoryRepo        repositories.ThreadCategoryRepository 
	categoryMappingRepo repositories.ThreadCategoryMappingRepository
}

func NewContentService(
	threadRepo repositories.ThreadRepository,
	likeRepo repositories.LikeRepository,
	repostRepo repositories.RepostRepository,
	mediaRepo repositories.ThreadMediaRepository,
	hashtagRepo repositories.HashtagRepository,
	threadHashtagRepo repositories.ThreadHashtagRepository,
	pollRepo repositories.PollRepository,
	pollOptionRepo repositories.PollOptionRepository,
	pollVoteRepo repositories.IPollVoteRepository,
	bookmarkRepo repositories.BookmarkRepository,
	categoryRepo repositories.ThreadCategoryRepository,
	categoryMappingRepo repositories.ThreadCategoryMappingRepository,
) *ContentService {
	return &ContentService{
		threadRepo:          threadRepo,
		likeRepo:            likeRepo,
		repostRepo:          repostRepo,
		mediaRepo:           mediaRepo,
		hashtagRepo:         hashtagRepo,
		threadHashtagRepo:   threadHashtagRepo,
		pollRepo:            pollRepo,
		pollOptionRepo:      pollOptionRepo,
		pollVoteRepo:        pollVoteRepo,
		bookmarkRepo:        bookmarkRepo,
		categoryRepo:        categoryRepo,        // Added category repo
		categoryMappingRepo: categoryMappingRepo, // Added category mapping repo
	}
}

func getUserSummary(ctx context.Context, userId string) (*dto.UserSummary, error) {
	logger := logging.GetLogger()
	logger.Debug("Fetching user summary", zap.String("userId", userId))

	userClient, _, err := client.NewUserServiceClient()
	if err != nil {
		logger.Error("Failed to create user service client", zap.Error(err))
		return nil, err
	}

	req := pbUser.FindUserByIdRequest{Id: userId}
	response, err := userClient.FindUserById(ctx, &req)
	if err != nil {
		logger.Error("Failed to find user by ID via gRPC", zap.String("userId", userId), zap.Error(err))
		return nil, err
	}

	logger.Debug("Received user data from user-service",
		zap.String("userId", userId),
		zap.Bool("isVerified", response.User.IsVerified),
		zap.Any("rawUserResponse", response.User),
	)

	summary := dto.UserSummary{
		ID:              response.User.Id,
		Name:            response.User.Name,
		Username:        response.User.Username,
		ProfileImageURL: response.User.ProfileImageUrl,
		IsVerified:      response.User.IsVerified,
	}

	logger.Debug("Mapped user summary DTO", zap.Any("summary", summary))

	return &summary, nil
}

func (s *ContentService) getReleventThreads(ctx context.Context, requestingUserID string, tab string, page int, limit int) ([]models.Thread, int64, error) {
	const nonAdsPerPage = 4
	const adsPerPage = 1
	offset := (page - 1) * nonAdsPerPage

	nonAdThreadsResult, err := s.threadRepo.FindNonAdvertisementsSortedByNewest(offset, nonAdsPerPage)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to fetch non-advertisement threads: %w", err)
	}
	nonAdThreads := nonAdThreadsResult.Data
	totalNonAds := nonAdThreadsResult.Total

	adsResult, err := s.threadRepo.FindAdvertisements(page, adsPerPage)
	var adThread *models.Thread
	if err != nil {
		if err == gorm.ErrRecordNotFound || len(adsResult.Data) == 0 {
			adThread = nil
		} else {
			return nil, totalNonAds, fmt.Errorf("failed to fetch advertisement threads: %w", err)
		}
	} else if len(adsResult.Data) > 0 {
		adThread = &adsResult.Data[0]
	}

	finalThreadList := []models.Thread{}
	finalThreadList = append(finalThreadList, nonAdThreads...)
	if adThread != nil {
		finalThreadList = append(finalThreadList, *adThread)
	}

	return finalThreadList, totalNonAds, nil
}

func (s *ContentService) GetThreadDisplays(ctx context.Context, requestingUserID string, tab string, page int, limit int) (*[]dto.ThreadDisplay, bool, error) {
	logger := logging.GetLogger()
	logger.Info("GetThreadDisplays called",
		zap.String("requestingUserID", requestingUserID),
		zap.String("tab", tab),
		zap.Int("page", page),
		zap.Int("limit", limit),
	)

	const nonAdsPerPage = 4

	threads, totalNonAds, err := s.getReleventThreads(ctx, requestingUserID, tab, page, limit)
	if err != nil {
		logger.Error("Failed to get relevant threads", zap.Error(err))
		return nil, false, err
	}

	var threadDisplays []dto.ThreadDisplay

	requestingUserUUID := uuid.Nil
	if requestingUserID != "" {
		parsedUUID, err := uuid.Parse(requestingUserID)
		if err != nil {
			logger.Warn("Invalid requesting user ID format", zap.String("requestingUserID", requestingUserID), zap.Error(err))
		} else {
			requestingUserUUID = parsedUUID
		}
	}

	for i, thread := range threads {
		logger.Debug("Processing thread", zap.Int("index", i), zap.String("threadId", thread.ID.String()))
		userData, err := getUserSummary(ctx, thread.UserID.String())
		if err != nil {
			logger.Warn("Using fallback user data due to error", zap.String("threadId", thread.ID.String()), zap.Error(err))
			userData = &dto.UserSummary{ID: thread.UserID.String(), Name: "Unknown User", Username: "unknown", IsVerified: false}
		} else {
			logger.Debug("User data retrieved for thread",
				zap.String("threadId", thread.ID.String()),
				zap.Bool("isVerified", userData.IsVerified),
				zap.Any("userData", userData),
			)
		}

		threadMedias, err := s.mediaRepo.FindByThreadID(thread.ID)
		if err != nil {
			log.Printf("Error fetching media for thread %s: %v", thread.ID, err)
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
			log.Printf("Error fetching hashtags for thread %s: %v", thread.ID, err)
		}

		var hashtagDTOs []dto.Hashtag
		for _, hashtag := range hashtags {
			hashtagDTOs = append(hashtagDTOs, dto.Hashtag{
				Text: hashtag.Hashtag.Text,
			})
		}

		likeCount, err := s.likeRepo.CountByThreadID(thread.ID)
		if err != nil {
			log.Printf("Error counting likes for thread %s: %v", thread.ID, err)
			likeCount = 0
		}

		repostCount, err := s.repostRepo.CountByThreadID(thread.ID)
		if err != nil {
			log.Printf("Error counting reposts for thread %s: %v\n", thread.ID, err)
			repostCount = 0
		}
		commentCount, err := s.threadRepo.CountReplies(thread.ID)
		if err != nil {
			log.Printf("Error counting comments for thread %s: %v\n", thread.ID, err)
			commentCount = 0
		}

		isLikedByUser := false
		isBookmarkedByUser := false
		isRepostedByUser := false
		isCommentedByUser := false

		if requestingUserUUID != uuid.Nil {
			isLikedByUser, err = s.likeRepo.HasUserLikedThread(requestingUserUUID, thread.ID)
			if err != nil {
				log.Printf("Error checking if user %s liked thread %s: %v", requestingUserID, thread.ID, err)
			}

			isBookmarkedByUser, err = s.bookmarkRepo.HasUserBookmarkedThread(requestingUserUUID, thread.ID)
			if err != nil {
				log.Printf("Error checking if user %s bookmarked thread %s: %v", requestingUserID, thread.ID, err)
			}

			isRepostedByUser, err = s.repostRepo.HasUserRepostedThread(requestingUserUUID, thread.ID)
			if err != nil {
				log.Printf("Error checking if user %s reposted thread %s: %v", requestingUserID, thread.ID, err)
			}

			isCommentedByUser, err = s.threadRepo.HasUserRepliedToThread(requestingUserUUID, thread.ID)
			if err != nil {
				log.Printf("Error checking if user %s replied to thread %s: %v", requestingUserID, thread.ID, err)
			}
		}

		var pollDisplayDTO *dto.PollDisplay
		poll, err := s.pollRepo.FindByThreadID(thread.ID)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			fmt.Printf("Error fetching poll for thread %s: %v\n", thread.ID, err)
		} else if poll != nil {
			pollOptions, err := s.pollOptionRepo.FindByPollID(poll.ID)
			if err != nil {
				fmt.Printf("Error fetching poll options for poll %s: %v\n", poll.ID, err)
			} else {
				pollDisplayDTO = &dto.PollDisplay{
					ID:           poll.ID.String(),
					EndsAt:       poll.EndsAt,
					Options:      []dto.PollOptionDisplay{},
					TotalVotes:   0,
					UserHasVoted: false,
				}

				var totalVotes int64 = 0
				for _, option := range pollOptions {
					optionVoteCount, err := s.pollVoteRepo.CountByOptionID(option.ID)
					if err != nil {
						fmt.Printf("Error counting votes for option %s: %v\n", option.ID, err)
					}
					totalVotes += optionVoteCount
					pollDisplayDTO.Options = append(pollDisplayDTO.Options, dto.PollOptionDisplay{
						ID:         option.ID.String(),
						OptionText: option.OptionText,
						VoteCount:  int32(optionVoteCount),
					})
				}
				pollDisplayDTO.TotalVotes = int32(totalVotes)

				if requestingUserUUID != uuid.Nil {
					userVote, err := s.pollVoteRepo.FindByUserAndPoll(requestingUserUUID, poll.ID)
					if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
						fmt.Printf("Error checking user vote for poll %s, user %s: %v\n", poll.ID, requestingUserID, err)
					} else if userVote != nil {
						pollDisplayDTO.UserHasVoted = true
						userVotedOptionIDStr := userVote.OptionID.String()
						pollDisplayDTO.UserVotedOptionID = &userVotedOptionIDStr
					}
				}
			}
		}

		categoryMappings, err := s.categoryMappingRepo.FindByThreadID(thread.ID)
		var categoryNames []string
		if err != nil {
			logger.Error("Error fetching category mappings for thread", zap.String("threadId", thread.ID.String()), zap.Error(err))
		} else {
			for _, mapping := range categoryMappings {
				category, err := s.categoryRepo.FindByID(mapping.CategoryID)
				if err != nil {
					logger.Error("Error fetching category details", zap.String("categoryId", mapping.CategoryID.String()), zap.Error(err))
				} else {
					categoryNames = append(categoryNames, category.CategoryName)
				}
			}
		}

		newThreadDisplay := dto.ThreadDisplay{
			ID:                 thread.ID.String(),
			UserID:             thread.UserID.String(),
			User:               *userData,
			Content:            thread.Content,
			CreatedAt:          thread.CreatedAt,
			IsAdvertisement:    thread.IsAdvertisement,
			Medias:             threadMediaDTOs,
			Hashtags:           hashtagDTOs,
			LikeCount:          int32(likeCount),
			RepostCount:        int32(repostCount),
			CommentCount:       int32(commentCount),
			PollData:           pollDisplayDTO,
			IsLikedByUser:      isLikedByUser,
			IsBookmarkedByUser: isBookmarkedByUser,
			IsRepostedByUser:   isRepostedByUser,
			IsCommentedByUser:  isCommentedByUser,
			Categories:         categoryNames, 
		}

		dtoBytes, _ := json.Marshal(newThreadDisplay)
		logger.Debug("Constructed ThreadDisplay DTO", zap.String("threadId", thread.ID.String()), zap.String("dtoJson", string(dtoBytes)))

		threadDisplays = append(threadDisplays, newThreadDisplay)
	}

	hasMoreData := page*nonAdsPerPage < int(totalNonAds)
	logger.Info("GetThreadDisplays finished", zap.Int("threadCount", len(threadDisplays)), zap.Bool("hasMoreData", hasMoreData))

	return &threadDisplays, hasMoreData, nil
}

func (s *ContentService) GetTrendingHashtags(ctx context.Context, limit *int32) ([]dto.TrendingHashtag, error) {
	const defaultLimit = 5
	actualLimit := defaultLimit

	if limit != nil && *limit > 0 {
		actualLimit = int(*limit)
	}

	trendingResults, err := s.hashtagRepo.FindTrending(actualLimit)
	if err != nil {
		log.Printf("Error fetching trending hashtags from repository: %v", err)
		return nil, fmt.Errorf("failed to get trending hashtags")
	}

	if len(trendingResults) > actualLimit {
		trendingResults = trendingResults[:actualLimit]
	}

	var trendingDTOs []dto.TrendingHashtag
	for _, result := range trendingResults {
		trendingDTOs = append(trendingDTOs, dto.TrendingHashtag{
			Text:        result.Text,
			ThreadCount: result.ThreadCount,
		})
	}

	return trendingDTOs, nil
}
