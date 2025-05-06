package services

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	userpb "github.com/Acad600-TPA/WEB-PL-242/proto/user"
	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/internal/client"
	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/internal/dto/requests"
	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/internal/dto/responses"
	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/internal/models"
	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/internal/repositories"
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type ThreadService struct {
	db                *gorm.DB
	threadRepo        repositories.ThreadRepository
	likeRepo          repositories.LikeRepository
	repostRepo        repositories.RepostRepository
	mediaRepo         repositories.ThreadMediaRepository
	hashtagRepo       repositories.HashtagRepository
	threadHashtagRepo repositories.ThreadHashtagRepository
	categoryRepo      repositories.ThreadCategoryRepository
	pollRepo          repositories.PollRepository
	pollOptionRepo    repositories.PollOptionRepository
	userClient        userpb.UserServiceClient
}

func NewThreadService(
	db *gorm.DB,
	threadRepo repositories.ThreadRepository,
	likeRepo repositories.LikeRepository,
	repostRepo repositories.RepostRepository,
	mediaRepo repositories.ThreadMediaRepository,
	hashtagRepo repositories.HashtagRepository,
	threadHashtagRepo repositories.ThreadHashtagRepository,
	categoryRepo repositories.ThreadCategoryRepository,
	pollRepo repositories.PollRepository,
	pollOptionRepo repositories.PollOptionRepository,
	userClient userpb.UserServiceClient,
) *ThreadService {
	return &ThreadService{
		db:                db,
		threadRepo:        threadRepo,
		likeRepo:          likeRepo,
		repostRepo:        repostRepo,
		mediaRepo:         mediaRepo,
		hashtagRepo:       hashtagRepo,
		threadHashtagRepo: threadHashtagRepo,
		categoryRepo:      categoryRepo,
		pollRepo:          pollRepo,
		pollOptionRepo:    pollOptionRepo,
		userClient:        userClient,
	}
}

func (s *ThreadService) associateMedia(thread *models.Thread, medias []requests.ThreadMediaInputDTO) error {
	if len(medias) == 0 {
		return nil
	}

	var accumulatedErrors []error
	for _, mediaDTO := range medias {
		var mediaType models.MediaType
		switch mediaDTO.MediaType {
		case string(models.Image):
			mediaType = models.Image
		case string(models.GIF):
			mediaType = models.GIF
		case string(models.Video):
			mediaType = models.Video
		default:
			fmt.Printf("Skipping media for thread %s with invalid type: %s\n", thread.ID, mediaDTO.MediaType)
			continue
		}

		mediaToCreate := &models.ThreadMedia{
			ThreadID:  thread.ID,
			MediaType: mediaType,
			MediaURL:  mediaDTO.MediaURL,
		}

		_, err := s.mediaRepo.Create(mediaToCreate)
		if err != nil {
			errMessage := fmt.Errorf("failed to create media (URL: %s) for thread %s: %w", mediaDTO.MediaURL, thread.ID, err)
			fmt.Println(errMessage)
			accumulatedErrors = append(accumulatedErrors, errMessage)
		}
	}

	if len(accumulatedErrors) > 0 {
		return fmt.Errorf("one or more media items failed to be created for thread %s", thread.ID)
	}

	return nil
}

func (s *ThreadService) associateCategories(thread *models.Thread, categoryIDs []string) error {
	if len(categoryIDs) == 0 {
		return nil
	}

	var categoriesToAssociate []*models.ThreadCategory
	var accumulatedErrors []error

	for _, catIDStr := range categoryIDs {
		catID, err := uuid.Parse(catIDStr)
		if err != nil {
			fmt.Printf("Skipping category for thread %s with invalid ID format: %s\n", thread.ID, catIDStr)
			continue
		}

		category, err := s.categoryRepo.FindByID(catID)
		if err != nil {
			fmt.Printf("Skipping category association for thread %s: category not found with ID: %s, error: %v\n", thread.ID, catIDStr, err)
			accumulatedErrors = append(accumulatedErrors, fmt.Errorf("category not found: %s", catIDStr))
			continue
		}
		categoriesToAssociate = append(categoriesToAssociate, category)
	}

	if len(categoriesToAssociate) > 0 {
		err := s.db.Model(thread).Association("Categories").Append(categoriesToAssociate)
		if err != nil {
			errMessage := fmt.Errorf("failed to associate categories with thread %s: %w", thread.ID, err)
			fmt.Println(errMessage)
			accumulatedErrors = append(accumulatedErrors, errMessage)
		}
	}

	if len(accumulatedErrors) > 0 {
		return fmt.Errorf("one or more category associations failed for thread %s", thread.ID)
	}

	return nil
}

var hashtagRegex = regexp.MustCompile(`#(\w+)`)

func (s *ThreadService) processHashtags(thread *models.Thread) error {
	if thread.Content == "" {
		return nil
	}

	matches := hashtagRegex.FindAllStringSubmatch(thread.Content, -1)
	if len(matches) == 0 {
		return nil
	}

	var accumulatedErrors []error
	processedTags := make(map[string]bool)

	for _, match := range matches {
		if len(match) > 1 {
			hashtagText := strings.ToLower(match[1])
			if _, alreadyProcessed := processedTags[hashtagText]; alreadyProcessed {
				continue
			}
			hashtagModel := &models.Hashtag{
				Text: hashtagText,
			}

			foundOrCreatedHashtag, err := s.hashtagRepo.FindOrCreate(hashtagModel)
			if err != nil {
				errMessage := fmt.Errorf("failed to find or create hashtag '%s' for thread %s: %w", hashtagText, thread.ID, err)
				fmt.Println(errMessage)
				accumulatedErrors = append(accumulatedErrors, errMessage)
				continue
			}

			threadHashtagMapping := &models.ThreadHashtag{
				ThreadID:  thread.ID,
				HashtagID: foundOrCreatedHashtag.ID,
			}

			err = s.threadHashtagRepo.Create(threadHashtagMapping)
			if err != nil {
				if !errors.Is(err, gorm.ErrDuplicatedKey) {
					errMessage := fmt.Errorf("failed to create thread_hashtag mapping for tag '%s' and thread %s: %w", hashtagText, thread.ID, err)
					fmt.Println(errMessage)
					accumulatedErrors = append(accumulatedErrors, errMessage)
				}
			}
			processedTags[hashtagText] = true
		}
	}

	if len(accumulatedErrors) > 0 {
		return fmt.Errorf("one or more hashtag processing errors occurred for thread %s", thread.ID)
	}

	return nil
}

func (s *ThreadService) createPoll(thread *models.Thread, pollInput *requests.PollInputDTO, replyPermission models.ReplyPermission) error {
	if pollInput == nil {
		return nil
	}

	if pollInput.DurationMinutes <= 0 {
		return fmt.Errorf("invalid poll duration: %d minutes", pollInput.DurationMinutes)
	}
	if len(pollInput.Options) < 2 || len(pollInput.Options) > 4 {
		return fmt.Errorf("invalid number of poll options: %d (must be between 2 and 4)", len(pollInput.Options))
	}

	endsAt := time.Now().Add(time.Duration(pollInput.DurationMinutes) * time.Minute)

	pollToCreate := &models.Poll{
		ThreadID:        thread.ID,
		EndsAt:          endsAt,
		ReplyPermission: replyPermission,
	}

	createdPoll, err := s.pollRepo.Create(pollToCreate)
	if err != nil {
		return fmt.Errorf("failed to create poll for thread %s: %w", thread.ID, err)
	}

	var accumulatedErrors []error
	for _, optionDTO := range pollInput.Options {
		if strings.TrimSpace(optionDTO.OptionText) == "" {
			fmt.Printf("Skipping empty poll option for poll %s\n", createdPoll.ID)
			continue
		}

		optionToCreate := &models.PollOption{
			PollID:     createdPoll.ID,
			OptionText: optionDTO.OptionText,
		}

		_, err := s.pollOptionRepo.Create(optionToCreate)
		if err != nil {
			errMessage := fmt.Errorf("failed to create poll option '%s' for poll %s: %w", optionDTO.OptionText, createdPoll.ID, err)
			fmt.Println(errMessage)
			accumulatedErrors = append(accumulatedErrors, errMessage)
		}
	}

	if len(accumulatedErrors) > 0 {
		return fmt.Errorf("one or more poll options failed to be created for poll %s", createdPoll.ID)
	}

	return nil
}

func (s *ThreadService) processMentions(ctx context.Context, thread *models.Thread, senderId string) error {
	if s.userClient == nil {
		fmt.Println("Warning: User client not initialized in ThreadService during processMentions")
		return fmt.Errorf("user client is not initialized")
	}
	mentionRegex := regexp.MustCompile(`@[a-zA-Z0-9_]+`)
	potentialMentions := mentionRegex.FindAllString(thread.Content, -1)

	if len(potentialMentions) == 0 {
		return nil
	}

	var validMentionedUserIDs []uuid.UUID
	var accumulatedErrors []string

	for _, mention := range potentialMentions {
		username := strings.TrimPrefix(mention, "@")
		if username == "" {
			continue
		}

		req := &userpb.FindUserByUsernameRequest{Username: username}
		res, err := s.userClient.FindUserByUsername(context.Background(), req)

		if err != nil {
			st, ok := status.FromError(err)
			if ok && st.Code() == codes.NotFound {
				fmt.Printf("Mentioned username '%s' not found in user service.\n", username)
			} else {
				errMsg := fmt.Sprintf("Error when trying to find user by username '%s': %v", username, err)
				fmt.Println(errMsg)
				accumulatedErrors = append(accumulatedErrors, errMsg)
			}
			continue
		}

		if res.GetUser() != nil && res.GetUser().GetId() != "" {
			mentionedUserID, err := uuid.Parse(res.GetUser().GetId())
			if err != nil {
				errMsg := fmt.Sprintf("Invalid user ID format ('%s') for username '%s': %v", res.GetUser().GetId(), username, err)
				fmt.Println(errMsg)
				accumulatedErrors = append(accumulatedErrors, errMsg)
				continue
			}

			validMentionedUserIDs = append(validMentionedUserIDs, mentionedUserID)
			fmt.Printf("Successfully validated mentioned user: %s, ID: %s\n", username, mentionedUserID.String())
		} else {
			fmt.Printf("Mentioned username '%s' was found by user service but GetUser() is nil or ID is empty.\n", username)
		}
	}

	if len(accumulatedErrors) > 0 {
		fmt.Printf("Warning: Encountered %d errors while processing mentions for thread %s: %s\n", len(accumulatedErrors), thread.ID, strings.Join(accumulatedErrors, "; "))
	}

	if len(validMentionedUserIDs) > 0 {
		fmt.Printf("Successfully processed %d valid mentions for thread %s.\n", len(validMentionedUserIDs), thread.ID)

		err := client.TriggerNotification(ctx, thread.UserID.String(), senderId, "Mention", "Your have been mentioned in a thread!", thread.ID.String(), "")

		if err != nil {
			return fmt.Errorf("failed to trigger notification: %w", err)
		}

		for _, userId := range validMentionedUserIDs {
			err := client.TriggerNotification(ctx, userId.String(), senderId, "Mention", "Your have been mentioned in a thread!", thread.ID.String(), "")

			if err != nil {
				return fmt.Errorf("failed to trigger notification: %w", err)
			}
		}
	}

	return nil
}

func (s *ThreadService) CreateThread(ctx context.Context, request *requests.CreateThreadRequest) (*responses.CreateThreadResponse, error) {
	userID, err := uuid.Parse(request.UserID)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID format: %w", err)
	}

	req := &userpb.FindUserByIdRequest{Id: request.UserID}
	res, err := s.userClient.FindUserById(context.Background(), req)
	if err != nil {
		st, ok := status.FromError(err)
		if ok && st.Code() == codes.NotFound {
			return nil, errors.New("user not found")
		}
		return nil, fmt.Errorf("error finding user by ID: %v", err)
	}

	user := res.GetUser()
	if user == nil {
		return nil, errors.New("user data not found")
	}

	var replyPermission models.ReplyPermission
	switch strings.ToLower(request.ReplyPermission) {
	case strings.ToLower(string(models.Everyone)):
		replyPermission = models.Everyone
	case strings.ToLower(string(models.Following)):
		replyPermission = models.Following
	case strings.ToLower(string(models.Verified)):
		replyPermission = models.Verified
	default:
		return nil, fmt.Errorf("invalid reply permission value: %s", request.ReplyPermission)
	}

	var communityID *uuid.UUID
	if request.CommunityID != nil && *request.CommunityID != "" {
		parsedCommunityID, err := uuid.Parse(*request.CommunityID)
		if err != nil {
			return nil, fmt.Errorf("invalid community ID format: %w", err)
		}
		communityID = &parsedCommunityID
	}

	threadToCreate := &models.Thread{
		UserID:            userID,
		CommunityID:       communityID,
		ParentThreadID:    nil,
		ParentReplyID:     nil,
		Content:           request.Content,
		ReplyPermission:   replyPermission,
		IsAdvertisement:   user.IsAdmin,
		ScheduledPostTime: request.ScheduledPostTime,
	}

	if request.ParentThreadID != "" {
		parsedUuid, err := uuid.Parse(request.ParentThreadID)
		if err != nil {
			return nil, fmt.Errorf("invalid parent thread ID format: %w", err)
		}
		threadToCreate.ParentThreadID = &parsedUuid
	}

	now := time.Now()
	if request.ScheduledPostTime != nil && request.ScheduledPostTime.After(now) {
		threadToCreate.CreatedAt = *request.ScheduledPostTime
		threadToCreate.UpdatedAt = *request.ScheduledPostTime
	} else {
		threadToCreate.CreatedAt = now
		threadToCreate.UpdatedAt = now
	}

	createdThread, err := s.threadRepo.Create(threadToCreate)
	if err != nil {
		return nil, fmt.Errorf("failed to create thread: %w", err)
	}

	err = s.associateMedia(createdThread, request.Medias)
	if err != nil {
		fmt.Printf("Warning: Error associating media for thread %s: %v\n", createdThread.ID, err)
	}

	err = s.associateCategories(createdThread, request.CategoryIDs)
	if err != nil {
		fmt.Printf("Warning: Error associating categories for thread %s: %v\n", createdThread.ID, err)
	}

	err = s.processHashtags(createdThread)
	if err != nil {
		fmt.Printf("Warning: Error processing hashtags for thread %s: %v\n", createdThread.ID, err)
	}

	err = s.createPoll(createdThread, request.Poll, replyPermission)
	if err != nil {
		fmt.Printf("Warning: Error creating poll for thread %s: %v\n", createdThread.ID, err)
	}

	err = s.processMentions(ctx, createdThread, request.UserID)
	if err != nil {
		fmt.Printf("Warning: Error processing mentions for thread %s: %v\n", createdThread.ID, err)
	}

	response := &responses.CreateThreadResponse{
		ThreadID: createdThread.ID.String(),
	}

	return response, nil
}

// IsItemReply checks if a given item ID corresponds to a reply (i.e., has a parent thread).
func (s *ThreadService) IsItemReply(ctx context.Context, itemIDStr string) (bool, error) {
	itemID, err := uuid.Parse(itemIDStr)
	if err != nil {
		return false, fmt.Errorf("invalid item ID format: %w", err)
	}

	// Fetch the thread/item using the repository
	item, err := s.threadRepo.FindByID(itemID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// Consider returning a specific error type or message that the handler can check
			return false, fmt.Errorf("item not found")
		}
		// Handle other potential database errors
		return false, fmt.Errorf("failed to fetch item details: %w", err)
	}

	// Check if the ParentThreadID field is set
	isReply := item.ParentThreadID != nil

	return isReply, nil
}
