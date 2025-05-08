package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"

	// "time" // Removed unused import

	// pbContent "github.com/Acad600-TPA/WEB-PL-242/proto/content" // No longer needed here for GetThreadDetails response
	pbUser "github.com/Acad600-TPA/WEB-PL-242/proto/user"
	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/internal/client"
	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/internal/dto"
	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/internal/dto/responses" // Import responses DTO package
	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/internal/models"
	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/internal/repositories"
	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/pkg/logging"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	// "google.golang.org/protobuf/types/known/timestamppb" // No longer needed here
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
		categoryRepo:        categoryRepo,
		categoryMappingRepo: categoryMappingRepo,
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

func (s *ContentService) mapThreadToDisplayDTO(ctx context.Context, thread models.Thread, requestingUserUUID uuid.UUID) (*dto.ThreadDisplay, error) {
	logger := logging.GetLogger()
	logger.Debug("Mapping thread to DTO", zap.String("threadId", thread.ID.String()), zap.String("requestingUserId", requestingUserUUID.String()))

	userData, err := getUserSummary(ctx, thread.UserID.String())
	if err != nil {
		logger.Warn("Using fallback user data due to error", zap.String("threadId", thread.ID.String()), zap.Error(err))
		// Use fallback data but don't return error, allow partial data
		userData = &dto.UserSummary{ID: thread.UserID.String(), Name: "Unknown User", Username: "unknown", IsVerified: false}
	} else {
		logger.Debug("User data retrieved for thread", zap.String("threadId", thread.ID.String()), zap.Any("userData", userData))
	}

	threadMedias, err := s.mediaRepo.FindByThreadID(thread.ID)
	if err != nil {
		logger.Error("Error fetching media for thread", zap.String("threadId", thread.ID.String()), zap.Error(err))
		// Continue, media might be empty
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
		logger.Error("Error fetching hashtags for thread", zap.String("threadId", thread.ID.String()), zap.Error(err))
		// Continue, hashtags might be empty
	}
	var hashtagDTOs []dto.Hashtag
	for _, hashtag := range hashtags {
		hashtagDTOs = append(hashtagDTOs, dto.Hashtag{
			Text: hashtag.Hashtag.Text,
		})
	}

	likeCount, err := s.likeRepo.CountByThreadID(thread.ID)
	if err != nil {
		logger.Error("Error counting likes for thread", zap.String("threadId", thread.ID.String()), zap.Error(err))
		likeCount = 0
	}

	repostCount, err := s.repostRepo.CountByThreadID(thread.ID)
	if err != nil {
		logger.Error("Error counting reposts for thread", zap.String("threadId", thread.ID.String()), zap.Error(err))
		repostCount = 0
	}
	commentCount, err := s.threadRepo.CountReplies(thread.ID)
	if err != nil {
		logger.Error("Error counting comments for thread", zap.String("threadId", thread.ID.String()), zap.Error(err))
		commentCount = 0
	}

	isLikedByUser := false
	isBookmarkedByUser := false
	isRepostedByUser := false
	isCommentedByUser := false

	if requestingUserUUID != uuid.Nil {
		isLikedByUser, err = s.likeRepo.HasUserLikedThread(requestingUserUUID, thread.ID)
		if err != nil {
			logger.Error("Error checking if user liked thread", zap.String("userId", requestingUserUUID.String()), zap.String("threadId", thread.ID.String()), zap.Error(err))
		}

		isBookmarkedByUser, err = s.bookmarkRepo.HasUserBookmarkedThread(requestingUserUUID, thread.ID)
		if err != nil {
			logger.Error("Error checking if user bookmarked thread", zap.String("userId", requestingUserUUID.String()), zap.String("threadId", thread.ID.String()), zap.Error(err))
		}

		isRepostedByUser, err = s.repostRepo.HasUserRepostedThread(requestingUserUUID, thread.ID)
		if err != nil {
			logger.Error("Error checking if user reposted thread", zap.String("userId", requestingUserUUID.String()), zap.String("threadId", thread.ID.String()), zap.Error(err))
		}

		// Check if the user has replied *directly* to this thread (if it's a top-level thread)
		// Or if the user is the author of this thread (if it's a reply itself)
		if thread.ParentThreadID == nil { // It's a top-level thread
			isCommentedByUser, err = s.threadRepo.HasUserRepliedToThread(requestingUserUUID, thread.ID)
			if err != nil {
				logger.Error("Error checking if user replied to thread", zap.String("userId", requestingUserUUID.String()), zap.String("threadId", thread.ID.String()), zap.Error(err))
			}
		} else { // It's a reply
			isCommentedByUser = thread.UserID == requestingUserUUID
		}
	}

	var pollDisplayDTO *dto.PollDisplay
	poll, err := s.pollRepo.FindByThreadID(thread.ID)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		logger.Error("Error fetching poll for thread", zap.String("threadId", thread.ID.String()), zap.Error(err))
	} else if poll != nil {
		pollOptions, err := s.pollOptionRepo.FindByPollID(poll.ID)
		if err != nil {
			logger.Error("Error fetching poll options for poll", zap.String("pollId", poll.ID.String()), zap.Error(err))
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
					logger.Error("Error counting votes for option", zap.String("optionId", option.ID.String()), zap.Error(err))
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
					logger.Error("Error checking user vote for poll", zap.String("pollId", poll.ID.String()), zap.String("userId", requestingUserUUID.String()), zap.Error(err))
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
			} else if category != nil { // Check if category is found
				categoryNames = append(categoryNames, category.CategoryName)
			}
		}
	}

	// Handle ParentThreadID
	var parentThreadIDStr *string
	if thread.ParentThreadID != nil {
		idStr := thread.ParentThreadID.String()
		parentThreadIDStr = &idStr
	}

	newThreadDisplay := &dto.ThreadDisplay{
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
		ParentThreadID:     parentThreadIDStr,
		IsPinned:           false,
	}

	dtoBytes, _ := json.Marshal(newThreadDisplay)
	logger.Debug("Constructed ThreadDisplay DTO", zap.String("threadId", thread.ID.String()), zap.String("dtoJson", string(dtoBytes)))

	return newThreadDisplay, nil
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
			// Continue with uuid.Nil, interactions will be false
		} else {
			requestingUserUUID = parsedUUID
		}
	}

	for i, thread := range threads {
		logger.Debug("Processing thread for GetThreadDisplays", zap.Int("index", i), zap.String("threadId", thread.ID.String()))
		displayDTO, err := s.mapThreadToDisplayDTO(ctx, thread, requestingUserUUID)
		if err != nil {
			// Log the error but continue processing other threads
			logger.Error("Failed to map thread to display DTO", zap.String("threadId", thread.ID.String()), zap.Error(err))
			continue // Skip this thread if mapping fails critically (though mapThreadToDisplayDTO currently tries not to fail)
		}
		if displayDTO != nil {
			threadDisplays = append(threadDisplays, *displayDTO)
		}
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

// GetThreadDetails fetches the main thread and its replies, returning internal DTOs.
func (s *ContentService) GetThreadDetails(ctx context.Context, threadIDStr string, requestingUserIDStr string) (*responses.GetThreadDetailsResponseDTO, error) {
	logger := logging.GetLogger()
	logger.Info("GetThreadDetails service called", zap.String("threadId", threadIDStr), zap.String("requestingUserId", requestingUserIDStr))

	threadUUID, err := uuid.Parse(threadIDStr)
	if err != nil {
		logger.Error("Invalid thread ID format", zap.String("threadId", threadIDStr), zap.Error(err))
		return nil, fmt.Errorf("invalid thread ID format: %w", err)
	}

	requestingUserUUID := uuid.Nil
	if requestingUserIDStr != "" {
		parsedUUID, err := uuid.Parse(requestingUserIDStr)
		if err != nil {
			logger.Warn("Invalid requesting user ID format, proceeding without user context", zap.String("requestingUserId", requestingUserIDStr), zap.Error(err))
			// Continue with uuid.Nil, interactions will be false
		} else {
			requestingUserUUID = parsedUUID
		}
	}

	mainThread, err := s.threadRepo.FindWithAssociations(threadUUID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			logger.Warn("Thread not found", zap.String("threadId", threadIDStr))
			return nil, fmt.Errorf("thread not found") // Consider specific error type
		}
		logger.Error("Failed to fetch main thread", zap.String("threadId", threadIDStr), zap.Error(err))
		return nil, fmt.Errorf("failed to fetch thread details: %w", err)
	}

	mainThreadDTO, err := s.mapThreadToDisplayDTO(ctx, *mainThread, requestingUserUUID)
	if err != nil {
		logger.Error("Failed to map main thread to DTO", zap.String("threadId", threadIDStr), zap.Error(err))
		// Depending on requirements, you might return partial data or an error.
		// Returning error for now as the main thread mapping failed.
		return nil, fmt.Errorf("failed to process thread details: %w", err)
	}
	if mainThreadDTO == nil { // Should not happen if err is nil, but check defensively
		logger.Error("Main thread DTO is nil after mapping without error", zap.String("threadId", threadIDStr))
		return nil, fmt.Errorf("failed to process thread details: unexpected nil DTO")
	}

	page := 1
	limit := 10 // TODO: Make pagination configurable if needed
	repliesResult, err := s.threadRepo.FindReplies(threadUUID, page, limit)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		logger.Error("Failed to fetch replies", zap.String("parentThreadId", threadIDStr), zap.Error(err))
		// Log error but continue, response will have empty replies
	}

	var replyDTOs []dto.ThreadDisplay // Use internal DTO type
	if repliesResult != nil {
		for _, reply := range repliesResult.Data {
			replyDTO, err := s.mapThreadToDisplayDTO(ctx, reply, requestingUserUUID)
			if err != nil {
				logger.Error("Failed to map reply to DTO", zap.String("replyId", reply.ID.String()), zap.Error(err))
				continue // Skip this reply
			}
			if replyDTO != nil {
				replyDTOs = append(replyDTOs, *replyDTO) // Append the internal DTO
			}
		}
	}

	// Construct the response using internal DTOs
	response := &responses.GetThreadDetailsResponseDTO{
		Thread:  *mainThreadDTO, // Use the mapped internal DTO
		Replies: replyDTOs,      // Use the slice of internal DTOs
	}

	logger.Info("GetThreadDetails service finished successfully", zap.String("threadId", threadIDStr))
	return response, nil
}

// GetUserPosts fetches all top-level posts created by a specific user.
func (s *ContentService) GetUserPosts(ctx context.Context, targetUserIDStr string, requestingUserIDStr string) ([]dto.ThreadDisplay, error) {
	logger := logging.GetLogger()
	logger.Info("GetUserPosts service called", zap.String("targetUserId", targetUserIDStr), zap.String("requestingUserId", requestingUserIDStr))

	targetUserUUID, err := uuid.Parse(targetUserIDStr)
	if err != nil {
		logger.Error("Invalid target user ID format", zap.String("targetUserId", targetUserIDStr), zap.Error(err))
		return nil, fmt.Errorf("invalid target user ID format: %w", err)
	}

	requestingUserUUID := uuid.Nil
	if requestingUserIDStr != "" {
		parsedUUID, err := uuid.Parse(requestingUserIDStr)
		if err != nil {
			logger.Warn("Invalid requesting user ID format, proceeding without user context", zap.String("requestingUserId", requestingUserIDStr), zap.Error(err))
			// Continue with uuid.Nil, interactions will be false
		} else {
			requestingUserUUID = parsedUUID
		}
	}

	// --- Fetch User Info including Pinned Thread ID ---
	userClient, conn, err := client.NewUserServiceClient()
	if err != nil {
		logger.Error("Failed to connect to user service", zap.Error(err))
		return nil, fmt.Errorf("failed to connect to user service: %v", err)
	}
	defer conn.Close() // Ensure connection is closed

	findUserReq := &pbUser.FindUserByIdRequest{Id: targetUserIDStr}
	findUserRes, err := userClient.FindUserById(ctx, findUserReq) // Use ctx from function arguments
	if err != nil {
		st, ok := status.FromError(err)
		if ok && st.Code() == codes.NotFound {
			logger.Warn("User not found via user service", zap.String("targetUserId", targetUserIDStr))
			return nil, errors.New("user not found")
		}
		logger.Error("Error finding user by ID via gRPC", zap.String("targetUserId", targetUserIDStr), zap.Error(err))
		return nil, fmt.Errorf("error finding user by Id: %v", err)
	}

	user := findUserRes.GetUser()
	if user == nil {
		logger.Error("User data is nil in response from user service", zap.String("targetUserId", targetUserIDStr))
		return nil, errors.New("user data not found")
	}

	pinnedThreadIdStr := user.PinnedThreadId
	var pinnedThreadUUID uuid.UUID
	// var pinnedThreadDTO *dto.ThreadDisplay // No longer need to store the DTO separately here
	hasPinnedThread := false

	// --- Handle Pinned Thread ID (if exists) ---
	if pinnedThreadIdStr != "" {
		parsedPinnedUUID, err := uuid.Parse(pinnedThreadIdStr)
		if err != nil {
			logger.Warn("Invalid pinned thread ID format received from user service", zap.String("pinnedThreadId", pinnedThreadIdStr), zap.Error(err))
		} else {
			// Verify the pinned thread actually exists and belongs to the user (optional but good practice)
			_, err := s.threadRepo.FindByID(parsedPinnedUUID) // Check existence
			if err != nil {
				logger.Warn("Pinned thread specified by user service not found or error fetching", zap.String("pinnedThreadId", pinnedThreadIdStr), zap.Error(err))
			} else {
				pinnedThreadUUID = parsedPinnedUUID
				hasPinnedThread = true
				logger.Info("User has a valid pinned thread ID", zap.String("targetUserId", targetUserIDStr), zap.String("pinnedThreadId", pinnedThreadIdStr))
			}
		}
	}

	threads, err := s.threadRepo.FindAllByUserID(targetUserUUID)
	if err != nil {
		logger.Error("Failed to fetch user posts from repository", zap.String("targetUserId", targetUserIDStr), zap.Error(err))
		return nil, fmt.Errorf("failed to fetch user posts: %w", err)
	}

	var threadDisplays []dto.ThreadDisplay
	var pinnedThreadIndex = -1

	for i, thread := range threads {
		logger.Debug("Processing thread for GetUserPosts", zap.Int("index", i), zap.String("threadId", thread.ID.String()))
		displayDTO, err := s.mapThreadToDisplayDTO(ctx, thread, requestingUserUUID)
		if err != nil {
			logger.Error("Failed to map thread to display DTO for GetUserPosts", zap.String("threadId", thread.ID.String()), zap.Error(err))
			continue
		}
		if displayDTO != nil {
			if hasPinnedThread && thread.ID == pinnedThreadUUID {
				displayDTO.IsPinned = true
				pinnedThreadIndex = len(threadDisplays)
				logger.Debug("Marked thread as pinned", zap.String("threadId", thread.ID.String()))
			}
			threadDisplays = append(threadDisplays, *displayDTO)
		}
	}

	if hasPinnedThread && pinnedThreadIndex != -1 && len(threadDisplays) > 1 {
		pinnedDTO := threadDisplays[pinnedThreadIndex]
		threadDisplays = append(threadDisplays[:pinnedThreadIndex], threadDisplays[pinnedThreadIndex+1:]...)
		threadDisplays = append([]dto.ThreadDisplay{pinnedDTO}, threadDisplays...)
		logger.Debug("Moved pinned thread to the top", zap.String("threadId", pinnedDTO.ID))
	}

	logger.Info("GetUserPosts finished successfully", zap.String("targetUserId", targetUserIDStr), zap.Int("postCount", len(threadDisplays)))
	return threadDisplays, nil
}

// GetUserReplies fetches all replies created by a specific user.
func (s *ContentService) GetUserReplies(ctx context.Context, targetUserIDStr string, requestingUserIDStr string) ([]dto.ThreadDisplay, error) {
	logger := logging.GetLogger()
	logger.Info("GetUserReplies service called", zap.String("targetUserId", targetUserIDStr), zap.String("requestingUserId", requestingUserIDStr))

	targetUserUUID, err := uuid.Parse(targetUserIDStr)
	if err != nil {
		logger.Error("Invalid target user ID format", zap.String("targetUserId", targetUserIDStr), zap.Error(err))
		return nil, fmt.Errorf("invalid target user ID format: %w", err)
	}

	requestingUserUUID := uuid.Nil
	if requestingUserIDStr != "" {
		parsedUUID, err := uuid.Parse(requestingUserIDStr)
		if err != nil {
			logger.Warn("Invalid requesting user ID format, proceeding without user context", zap.String("requestingUserId", requestingUserIDStr), zap.Error(err))
		} else {
			requestingUserUUID = parsedUUID
		}
	}

	userClient, conn, err := client.NewUserServiceClient()
	if err != nil {
		logger.Error("Failed to connect to user service", zap.Error(err))
		return nil, fmt.Errorf("failed to connect to user service: %v", err)
	}
	defer conn.Close()

	findUserReq := &pbUser.FindUserByIdRequest{Id: targetUserIDStr}
	findUserRes, err := userClient.FindUserById(ctx, findUserReq)
	if err != nil {
		st, ok := status.FromError(err)
		if ok && st.Code() == codes.NotFound {
			logger.Warn("User not found via user service", zap.String("targetUserId", targetUserIDStr))
			return nil, errors.New("user not found")
		}
		logger.Error("Error finding user by ID via gRPC", zap.String("targetUserId", targetUserIDStr), zap.Error(err))
		return nil, fmt.Errorf("error finding user by Id: %v", err)
	}

	user := findUserRes.GetUser()
	if user == nil {
		logger.Error("User data is nil in response from user service", zap.String("targetUserId", targetUserIDStr))
		return nil, errors.New("user data not found")
	}

	pinnedReplyIdStr := user.PinnedReplyId
	var pinnedReplyUUID uuid.UUID
	hasPinnedReply := false

	if pinnedReplyIdStr != "" {
		parsedPinnedUUID, err := uuid.Parse(pinnedReplyIdStr)
		if err != nil {
			logger.Warn("Invalid pinned reply ID format received from user service", zap.String("pinnedReplyId", pinnedReplyIdStr), zap.Error(err))
		} else {
			pinnedReplyModel, err := s.threadRepo.FindByID(parsedPinnedUUID)
			if err != nil {
				logger.Warn("Pinned reply specified by user service not found or error fetching", zap.String("pinnedReplyId", pinnedReplyIdStr), zap.Error(err))
			} else if pinnedReplyModel.ParentThreadID == nil || pinnedReplyModel.UserID != targetUserUUID {
				logger.Warn("Pinned thread ID does not correspond to a valid reply for this user", zap.String("pinnedReplyId", pinnedReplyIdStr), zap.String("targetUserId", targetUserIDStr))
			} else {
				pinnedReplyUUID = parsedPinnedUUID
				hasPinnedReply = true
				logger.Info("User has a valid pinned reply ID", zap.String("targetUserId", targetUserIDStr), zap.String("pinnedReplyId", pinnedReplyIdStr))
			}
		}
	}

	replies, err := s.threadRepo.FindAllRepliesByUserID(targetUserUUID)
	if err != nil {
		logger.Error("Failed to fetch user replies from repository", zap.String("targetUserId", targetUserIDStr), zap.Error(err))
		return nil, fmt.Errorf("failed to fetch user replies: %w", err)
	}

	var replyDisplays []dto.ThreadDisplay
	var pinnedReplyIndex = -1

	for i, reply := range replies {
		logger.Debug("Processing reply for GetUserReplies", zap.Int("index", i), zap.String("replyId", reply.ID.String()))
		displayDTO, err := s.mapThreadToDisplayDTO(ctx, reply, requestingUserUUID)
		if err != nil {
			logger.Error("Failed to map reply to display DTO for GetUserReplies", zap.String("replyId", reply.ID.String()), zap.Error(err))
			continue
		}
		if displayDTO != nil {
			if hasPinnedReply && reply.ID == pinnedReplyUUID {
				displayDTO.IsPinned = true
				pinnedReplyIndex = len(replyDisplays)
				logger.Debug("Marked reply as pinned", zap.String("replyId", reply.ID.String()))
			}
			replyDisplays = append(replyDisplays, *displayDTO)
		}
	}

	if hasPinnedReply && pinnedReplyIndex != -1 && len(replyDisplays) > 1 {
		pinnedDTO := replyDisplays[pinnedReplyIndex]
		replyDisplays = append(replyDisplays[:pinnedReplyIndex], replyDisplays[pinnedReplyIndex+1:]...)
		replyDisplays = append([]dto.ThreadDisplay{pinnedDTO}, replyDisplays...)
		logger.Debug("Moved pinned reply to the top", zap.String("replyId", pinnedDTO.ID))
	}

	logger.Info("GetUserReplies finished successfully", zap.String("targetUserId", targetUserIDStr), zap.Int("replyCount", len(replyDisplays)))
	return replyDisplays, nil
}

func (s *ContentService) GetUserLikedThreads(ctx context.Context, targetUserIDStr string, requestingUserIDStr string) ([]dto.ThreadDisplay, error) {
	logger := logging.GetLogger()
	logger.Info("GetUserLikedThreads service called", zap.String("targetUserId", targetUserIDStr), zap.String("requestingUserId", requestingUserIDStr))

	targetUserUUID, err := uuid.Parse(targetUserIDStr)
	if err != nil {
		logger.Error("Invalid target user ID format", zap.String("targetUserId", targetUserIDStr), zap.Error(err))
		return nil, fmt.Errorf("invalid target user ID format: %w", err)
	}

	requestingUserUUID := uuid.Nil
	if requestingUserIDStr != "" {
		parsedUUID, err := uuid.Parse(requestingUserIDStr)
		if err != nil {
			logger.Warn("Invalid requesting user ID format, proceeding without user context", zap.String("requestingUserId", requestingUserIDStr), zap.Error(err))
		} else {
			requestingUserUUID = parsedUUID
		}
	}

	likedThreadIDs, err := s.likeRepo.FindThreadIDsByUserID(targetUserUUID)
	if err != nil {
		logger.Error("Failed to fetch liked thread IDs from repository", zap.String("targetUserId", targetUserIDStr), zap.Error(err))
		return nil, fmt.Errorf("failed to fetch liked threads: %w", err)
	}

	if len(likedThreadIDs) == 0 {
		logger.Info("User has not liked any threads", zap.String("targetUserId", targetUserIDStr))
		return []dto.ThreadDisplay{}, nil
	}

	threads, err := s.threadRepo.FindAllByIDs(likedThreadIDs)
	if err != nil {
		logger.Error("Failed to fetch liked threads from repository using IDs", zap.String("targetUserId", targetUserIDStr), zap.Any("threadIds", likedThreadIDs), zap.Error(err))
		return nil, fmt.Errorf("failed to fetch liked threads: %w", err)
	}

	var threadDisplays []dto.ThreadDisplay
	for i, thread := range threads {
		logger.Debug("Processing liked thread for GetUserLikedThreads", zap.Int("index", i), zap.String("threadId", thread.ID.String()))
		displayDTO, err := s.mapThreadToDisplayDTO(ctx, thread, requestingUserUUID)
		if err != nil {
			logger.Error("Failed to map liked thread to display DTO for GetUserLikedThreads", zap.String("threadId", thread.ID.String()), zap.Error(err))
			continue
		}
		if displayDTO != nil {
			threadDisplays = append(threadDisplays, *displayDTO)
		}
	}

	logger.Info("GetUserLikedThreads finished successfully", zap.String("targetUserId", targetUserIDStr), zap.Int("likedThreadCount", len(threadDisplays)))
	return threadDisplays, nil
}

// GetUserThreadsWithMedia fetches all media items associated with a user's top-level threads.
func (s *ContentService) GetUserThreadsWithMedia(ctx context.Context, targetUserIDStr string) ([]dto.UserThreadMediaDTO, error) {
	logger := logging.GetLogger()
	logger.Info("GetUserThreadsWithMedia service called", zap.String("targetUserId", targetUserIDStr))

	targetUserUUID, err := uuid.Parse(targetUserIDStr)
	if err != nil {
		logger.Error("Invalid target user ID format", zap.String("targetUserId", targetUserIDStr), zap.Error(err))
		return nil, fmt.Errorf("invalid target user ID format: %w", err)
	}

	// Call the new repository method to get the specific DTO directly
	results, err := s.threadRepo.FindThreadsWithMediaByUserID(targetUserUUID)
	if err != nil {
		logger.Error("Failed to fetch user threads with media from repository", zap.String("targetUserId", targetUserIDStr), zap.Error(err))
		return nil, fmt.Errorf("failed to fetch user threads with media: %w", err)
	}

	logger.Info("GetUserThreadsWithMedia finished successfully", zap.String("targetUserId", targetUserIDStr), zap.Int("mediaCount", len(results)))
	return results, nil
}

// GetUserBookmarkedThreads fetches all threads bookmarked by a specific user.
func (s *ContentService) GetUserBookmarkedThreads(ctx context.Context, targetUserIDStr string, requestingUserIDStr string) ([]dto.ThreadDisplay, error) {
	logger := logging.GetLogger()
	logger.Info("GetUserBookmarkedThreads service called", zap.String("targetUserId", targetUserIDStr), zap.String("requestingUserId", requestingUserIDStr))

	targetUserUUID, err := uuid.Parse(targetUserIDStr)
	if err != nil {
		logger.Error("Invalid target user ID format", zap.String("targetUserId", targetUserIDStr), zap.Error(err))
		return nil, fmt.Errorf("invalid target user ID format: %w", err)
	}

	requestingUserUUID := uuid.Nil
	if requestingUserIDStr != "" {
		parsedUUID, err := uuid.Parse(requestingUserIDStr)
		if err != nil {
			logger.Warn("Invalid requesting user ID format, proceeding without user context for interactions", zap.String("requestingUserId", requestingUserIDStr), zap.Error(err))
			// Continue with uuid.Nil, interactions like IsLikedByUser might be affected for the bookmarked threads if requestingUser is not the targetUser
		} else {
			requestingUserUUID = parsedUUID
		}
	}

	bookmarkedThreadIDs, err := s.bookmarkRepo.FindThreadIDsByUserID(targetUserUUID)
	if err != nil {
		logger.Error("Failed to fetch bookmarked thread IDs from repository", zap.String("targetUserId", targetUserIDStr), zap.Error(err))
		return nil, fmt.Errorf("failed to fetch bookmarked threads: %w", err)
	}

	if len(bookmarkedThreadIDs) == 0 {
		logger.Info("User has not bookmarked any threads", zap.String("targetUserId", targetUserIDStr))
		return []dto.ThreadDisplay{}, nil
	}

	threads, err := s.threadRepo.FindAllByIDs(bookmarkedThreadIDs)
	if err != nil {
		logger.Error("Failed to fetch bookmarked threads from repository using IDs", zap.String("targetUserId", targetUserIDStr), zap.Any("threadIds", bookmarkedThreadIDs), zap.Error(err))
		return nil, fmt.Errorf("failed to fetch bookmarked threads: %w", err)
	}

	var threadDisplays []dto.ThreadDisplay
	for i, thread := range threads {
		logger.Debug("Processing bookmarked thread for GetUserBookmarkedThreads", zap.Int("index", i), zap.String("threadId", thread.ID.String()))
		// Pass requestingUserUUID to mapThreadToDisplayDTO to correctly determine user-specific fields like IsLikedByUser, IsBookmarkedByUser for each thread.
		displayDTO, err := s.mapThreadToDisplayDTO(ctx, thread, requestingUserUUID)
		if err != nil {
			logger.Error("Failed to map bookmarked thread to display DTO for GetUserBookmarkedThreads", zap.String("threadId", thread.ID.String()), zap.Error(err))
			continue
		}
		if displayDTO != nil {
			threadDisplays = append(threadDisplays, *displayDTO)
		}
	}

	logger.Info("GetUserBookmarkedThreads service finished successfully", zap.String("targetUserId", targetUserIDStr), zap.Int("bookmarkedThreadCount", len(threadDisplays)))
	return threadDisplays, nil
}

func (s *ContentService) DeleteThread(ctx context.Context, threadIDStr string, userIDStr string) error {
	logger := logging.GetLogger()
	logger.Info("DeleteThread service called", zap.String("threadId", threadIDStr), zap.String("userId", userIDStr))

	threadUUID, err := uuid.Parse(threadIDStr)
	if err != nil {
		logger.Error("Invalid thread ID format", zap.String("threadId", threadIDStr), zap.Error(err))
		return fmt.Errorf("invalid thread ID format: %w", err)
	}

	userUUID, err := uuid.Parse(userIDStr)
	if err != nil {
		logger.Error("Invalid user ID format", zap.String("userId", userIDStr), zap.Error(err))
		return fmt.Errorf("invalid user ID format: %w", err)
	}

	// 1. Fetch the thread to verify ownership
	thread, err := s.threadRepo.FindByID(threadUUID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			logger.Warn("Thread not found for deletion", zap.String("threadId", threadIDStr))
			return fmt.Errorf("thread not found")
		}
		logger.Error("Failed to fetch thread for deletion check", zap.String("threadId", threadIDStr), zap.Error(err))
		return fmt.Errorf("failed to fetch thread: %w", err)
	}

	// 2. Check if the requesting user owns the thread
	if thread.UserID != userUUID {
		logger.Warn("User attempted to delete a thread they don't own", zap.String("threadId", threadIDStr), zap.String("requestingUserId", userIDStr), zap.String("ownerUserId", thread.UserID.String()))
		return fmt.Errorf("user does not have permission to delete this thread") // Return a permission error
	}

	// 3. Start transaction
	// Use the DB instance from one of the repositories (they should all share the same underlying DB pool)
	// Use the new DB() method to get the gorm.DB instance
	tx := s.threadRepo.DB().Begin()
	if tx.Error != nil {
		logger.Error("Failed to begin transaction for thread deletion", zap.String("threadId", threadIDStr), zap.Error(tx.Error))
		return fmt.Errorf("failed to start transaction: %w", tx.Error)
	}

	// Defer rollback in case of panic or error
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			panic(r) // Re-panic after rollback
		} else if err != nil {
			tx.Rollback()
		}
	}()

	// 4. Delete associated data within the transaction
	// Note: Order might matter depending on foreign key constraints.
	// Deleting dependent entities first is generally safer.

	// Find the poll associated with the thread to delete its votes/options first
	poll, findPollErr := s.pollRepo.FindByThreadID(threadUUID)
	if findPollErr != nil && !errors.Is(findPollErr, gorm.ErrRecordNotFound) {
		err = fmt.Errorf("failed to check for poll: %w", findPollErr)
		logger.Error("Error checking for poll during deletion", zap.String("threadId", threadIDStr), zap.Error(err))
		return err // Rollback will be triggered by defer
	} else if poll != nil {
		// Delete Poll Votes
		if err = s.pollVoteRepo.DeleteByPollID(poll.ID); err != nil {
			err = fmt.Errorf("failed to delete poll votes: %w", err)
			logger.Error("Error deleting poll votes", zap.String("pollId", poll.ID.String()), zap.Error(err))
			return err
		}
		// Delete Poll Options
		if err = s.pollOptionRepo.DeleteByPollID(poll.ID); err != nil {
			err = fmt.Errorf("failed to delete poll options: %w", err)
			logger.Error("Error deleting poll options", zap.String("pollId", poll.ID.String()), zap.Error(err))
			return err
		}
		// Delete Poll itself
		if err = s.pollRepo.Delete(poll.ID); err != nil { // Use Delete with the specific poll ID
			err = fmt.Errorf("failed to delete poll: %w", err)
			logger.Error("Error deleting poll", zap.String("pollId", poll.ID.String()), zap.Error(err))
			return err
		}
	}

	// Delete Likes
	if err = s.likeRepo.DeleteByThreadID(threadUUID); err != nil {
		err = fmt.Errorf("failed to delete likes: %w", err)
		logger.Error("Error deleting likes", zap.String("threadId", threadIDStr), zap.Error(err))
		return err
	}

	// Delete Reposts
	if err = s.repostRepo.DeleteByThreadID(threadUUID); err != nil {
		err = fmt.Errorf("failed to delete reposts: %w", err)
		logger.Error("Error deleting reposts", zap.String("threadId", threadIDStr), zap.Error(err))
		return err
	}

	// Delete Bookmarks
	if err = s.bookmarkRepo.DeleteByThreadID(threadUUID); err != nil {
		err = fmt.Errorf("failed to delete bookmarks: %w", err)
		logger.Error("Error deleting bookmarks", zap.String("threadId", threadIDStr), zap.Error(err))
		return err
	}

	// Delete Thread Media
	if err = s.mediaRepo.DeleteByThreadID(threadUUID); err != nil {
		err = fmt.Errorf("failed to delete thread media: %w", err)
		logger.Error("Error deleting thread media", zap.String("threadId", threadIDStr), zap.Error(err))
		return err
	}

	// Delete Thread Hashtag Mappings
	if err = s.threadHashtagRepo.DeleteByThreadID(threadUUID); err != nil {
		err = fmt.Errorf("failed to delete thread hashtag mappings: %w", err)
		logger.Error("Error deleting thread hashtag mappings", zap.String("threadId", threadIDStr), zap.Error(err))
		return err
	}

	// Delete Thread Category Mappings
	if err = s.categoryMappingRepo.DeleteByThreadID(threadUUID); err != nil {
		err = fmt.Errorf("failed to delete thread category mappings: %w", err)
		logger.Error("Error deleting thread category mappings", zap.String("threadId", threadIDStr), zap.Error(err))
		return err
	}

	// Delete Replies (Threads where this thread is the parent)
	if err = s.threadRepo.DeleteRepliesByParentID(threadUUID); err != nil {
		err = fmt.Errorf("failed to delete replies: %w", err)
		logger.Error("Error deleting replies", zap.String("parentThreadId", threadIDStr), zap.Error(err))
		return err
	}

	// Delete the main thread itself
	if err = s.threadRepo.Delete(threadUUID); err != nil {
		err = fmt.Errorf("failed to delete main thread: %w", err)
		logger.Error("Error deleting main thread", zap.String("threadId", threadIDStr), zap.Error(err))
		return err
	}

	// 5. Commit transaction
	if err = tx.Commit().Error; err != nil {
		logger.Error("Failed to commit transaction for thread deletion", zap.String("threadId", threadIDStr), zap.Error(err))
		// Rollback is handled by defer, but we still return the commit error
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	logger.Info("Thread deleted successfully", zap.String("threadId", threadIDStr))
	return nil // Success
}

func (s *ContentService) GetLatestCommunityThreads(ctx context.Context, communityID string) ([]dto.ThreadDisplay, error) {
	logger := logging.GetLogger()
	logger.Info("GetLatestCommunityThreads service called", zap.String("communityID", communityID))

	communityUUID, err := uuid.Parse(communityID)
	if err != nil {
		logger.Error("Invalid community ID format", zap.String("communityID", communityID), zap.Error(err))
		return nil, fmt.Errorf("invalid community ID format: %w", err)
	}

	threads, err := s.threadRepo.FindByCommunityID(communityUUID)
	if err != nil {
		logger.Error("Failed to fetch threads for community", zap.String("communityID", communityID), zap.Error(err))
		return nil, fmt.Errorf("failed to fetch threads for community: %w", err)
	}

	var threadDisplays []dto.ThreadDisplay
	for _, thread := range threads {
		threadDisplay, err := s.mapThreadToDisplayDTO(ctx, thread, uuid.Nil)
		if err != nil {
			logger.Error("Failed to map thread to display DTO", zap.String("threadID", thread.ID.String()), zap.Error(err))
			continue
		}
		threadDisplays = append(threadDisplays, *threadDisplay)
	}

	logger.Info("GetLatestCommunityThreads service finished", zap.String("communityID", communityID), zap.Int("threadCount", len(threadDisplays)))
	return threadDisplays, nil
}

func (s *ContentService) GetCommunityMediaItems(ctx context.Context, communityID string, limit, offset int) ([]dto.CommunityThreadMediaItem, error) {
	logger := logging.GetLogger()
	logger.Info("GetCommunityMediaItems service called", zap.String("communityID", communityID), zap.Int("limit", limit), zap.Int("offset", offset))

	communityUUID, err := uuid.Parse(communityID)
	if err != nil {
		logger.Error("Invalid community ID format", zap.String("communityID", communityID), zap.Error(err))
		return nil, fmt.Errorf("invalid community ID format: %w", err)
	}

	medias, err := s.mediaRepo.FindByCommunityID(communityUUID, limit, offset)
	if err != nil {
		logger.Error("Failed to fetch media items for community", zap.String("communityID", communityID), zap.Error(err))
		return nil, fmt.Errorf("failed to fetch media items for community: %w", err)
	}

	var mediaItems []dto.CommunityThreadMediaItem
	for _, media := range medias {
		mediaItems = append(mediaItems, dto.CommunityThreadMediaItem{
			ThreadID:    media.ThreadID.String(),
			CommunityID: communityID,
			MediaType:   string(media.MediaType),
			MediaURL:    media.MediaURL,
		})
	}

	logger.Info("GetCommunityMediaItems service finished", zap.String("communityID", communityID), zap.Int("mediaCount", len(mediaItems)))
	return mediaItems, nil
}

func (s *ContentService) GetTopCommunityThreads(ctx context.Context, communityID string) ([]dto.ThreadDisplay, error) {
	logger := logging.GetLogger()
	logger.Info("GetTopCommunityThreads service called", zap.String("communityID", communityID))

	communityUUID, err := uuid.Parse(communityID)
	if err != nil {
		logger.Error("Invalid community ID", zap.Error(err))
		return nil, err
	}

	threads, err := s.threadRepo.FindThreadsByCommunityIDSortedByLikes(communityUUID)
	if err != nil {
		logger.Error("Failed to fetch threads", zap.Error(err))
		return nil, err
	}

	var threadDTOs []dto.ThreadDisplay
	for _, thread := range threads {
		threadDTO, err := s.mapThreadToDisplayDTO(ctx, thread, uuid.Nil)
		if err != nil {
			logger.Error("Failed to map thread to DTO", zap.Error(err), zap.String("threadID", thread.ID.String()))
			continue
		}
		threadDTOs = append(threadDTOs, *threadDTO)
	}

	logger.Info("GetTopCommunityThreads service finished", zap.String("communityID", communityID), zap.Int("threadCount", len(threadDTOs)))
	return threadDTOs, nil
}
