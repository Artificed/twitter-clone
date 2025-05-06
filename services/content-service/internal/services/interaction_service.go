package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/internal/client"
	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/internal/models"
	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/internal/repositories"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// InteractionService defines the interface for thread interaction operations.
type InteractionService interface {
	LikeThread(ctx context.Context, userIDStr, threadIDStr string) error
	UnlikeThread(ctx context.Context, userIDStr, threadIDStr string) error
	RepostThread(ctx context.Context, userIDStr, threadIDStr string) error
	UnrepostThread(ctx context.Context, userIDStr, threadIDStr string) error
	BookmarkThread(ctx context.Context, userIDStr, threadIDStr string) error
	UnbookmarkThread(ctx context.Context, userIDStr, threadIDStr string) error
}

// interactionService implements the InteractionService interface.
type interactionService struct {
	likeRepo     *repositories.LikeRepository
	repostRepo   *repositories.RepostRepository
	bookmarkRepo *repositories.BookmarkRepository
	threadRepo   *repositories.ThreadRepository // Needed to validate thread existence
}

// NewInteractionService creates a new InteractionService.
func NewInteractionService(
	likeRepo *repositories.LikeRepository,
	repostRepo *repositories.RepostRepository,
	bookmarkRepo *repositories.BookmarkRepository,
	threadRepo *repositories.ThreadRepository,
) InteractionService {
	return &interactionService{
		likeRepo:     likeRepo,
		repostRepo:   repostRepo,
		bookmarkRepo: bookmarkRepo,
		threadRepo:   threadRepo,
	}
}

func (s *interactionService) validateInteractionInput(ctx context.Context, userIDStr, threadIDStr string) (uuid.UUID, uuid.UUID, error) {
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return uuid.Nil, uuid.Nil, fmt.Errorf("invalid user ID format: %w", err)
	}
	threadID, err := uuid.Parse(threadIDStr)
	if err != nil {
		return uuid.Nil, uuid.Nil, fmt.Errorf("invalid thread ID format: %w", err)
	}

	// Check if thread exists
	_, err = s.threadRepo.FindByID(threadID) // Using FindByID as the existence check
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return uuid.Nil, uuid.Nil, fmt.Errorf("thread with ID %s not found", threadIDStr)
		}
		return uuid.Nil, uuid.Nil, fmt.Errorf("failed to check thread existence: %w", err)
	}

	return userID, threadID, nil
}

func (s *interactionService) LikeThread(ctx context.Context, userIDStr, threadIDStr string) error {
	userID, threadID, err := s.validateInteractionInput(ctx, userIDStr, threadIDStr)
	if err != nil {
		return err
	}

	exists, err := s.likeRepo.HasUserLikedThread(userID, threadID)
	if err != nil {
		return fmt.Errorf("failed to check existing like: %w", err)
	}
	if exists {
		return nil
	}

	thread, err := s.threadRepo.FindByID(threadID)

	if err != nil {
		return fmt.Errorf("failed to get thread: %w", err)
	}

	err = client.TriggerNotification(ctx, thread.UserID.String(), userIDStr, "Like", "Your post has been liked!", threadIDStr, "")

	if err != nil {
		return fmt.Errorf("failed to trigger notification: %w", err)
	}

	like := &models.Like{
		UserID:   userID,
		ThreadID: threadID,
	}
	_, err = s.likeRepo.Create(like)
	if err != nil {
		return fmt.Errorf("failed to create like: %w", err)
	}
	return nil
}

func (s *interactionService) UnlikeThread(ctx context.Context, userIDStr, threadIDStr string) error {
	userID, threadID, err := s.validateInteractionInput(ctx, userIDStr, threadIDStr)
	if err != nil {
		return err
	}

	err = s.likeRepo.DeleteByUserAndThread(userID, threadID)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) { // Ignore not found error for idempotency
		return fmt.Errorf("failed to delete like: %w", err)
	}
	// TODO: Consider decrementing like_count on the Thread model (potentially requires transaction)
	return nil
}

func (s *interactionService) RepostThread(ctx context.Context, userIDStr, threadIDStr string) error {
	userID, threadID, err := s.validateInteractionInput(ctx, userIDStr, threadIDStr)
	if err != nil {
		return err
	}

	exists, err := s.repostRepo.HasUserRepostedThread(userID, threadID)
	if err != nil {
		return fmt.Errorf("failed to check existing repost: %w", err)
	}
	if exists {
		return nil
	}

	thread, err := s.threadRepo.FindByID(threadID)

	if err != nil {
		return fmt.Errorf("failed to get thread: %w", err)
	}

	err = client.TriggerNotification(ctx, thread.UserID.String(), userIDStr, "Repost", "Your post has been reposted", threadIDStr, "")

	if err != nil {
		return fmt.Errorf("failed to trigger notification: %w", err)
	}

	repost := &models.Repost{
		UserID:   userID,
		ThreadID: threadID,
	}
	_, err = s.repostRepo.Create(repost)
	if err != nil {
		return fmt.Errorf("failed to create repost: %w", err)
	}
	// TODO: Consider incrementing repost_count
	return nil
}

func (s *interactionService) UnrepostThread(ctx context.Context, userIDStr, threadIDStr string) error {
	userID, threadID, err := s.validateInteractionInput(ctx, userIDStr, threadIDStr)
	if err != nil {
		return err
	}

	err = s.repostRepo.DeleteByUserAndThread(userID, threadID)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return fmt.Errorf("failed to delete repost: %w", err)
	}
	// TODO: Consider decrementing repost_count
	return nil
}

func (s *interactionService) BookmarkThread(ctx context.Context, userIDStr, threadIDStr string) error {
	userID, threadID, err := s.validateInteractionInput(ctx, userIDStr, threadIDStr)
	if err != nil {
		return err
	}

	exists, err := s.bookmarkRepo.HasUserBookmarkedThread(userID, threadID)
	if err != nil {
		return fmt.Errorf("failed to check existing bookmark: %w", err)
	}
	if exists {
		return nil // Already bookmarked
	}

	bookmark := &models.Bookmark{
		UserID:   userID,
		ThreadID: threadID,
	}
	_, err = s.bookmarkRepo.Create(bookmark)
	if err != nil {
		return fmt.Errorf("failed to create bookmark: %w", err)
	}
	return nil
}

func (s *interactionService) UnbookmarkThread(ctx context.Context, userIDStr, threadIDStr string) error {
	userID, threadID, err := s.validateInteractionInput(ctx, userIDStr, threadIDStr)
	if err != nil {
		return err
	}

	err = s.bookmarkRepo.DeleteByUserAndThread(userID, threadID)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return fmt.Errorf("failed to delete bookmark: %w", err)
	}
	return nil
}
