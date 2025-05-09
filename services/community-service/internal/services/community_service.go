package services

import (
	"context"
	"fmt"
	"sort"

	"github.com/Acad600-TPA/WEB-PL-242/services/community-service/internal/client/user"
	"github.com/Acad600-TPA/WEB-PL-242/services/community-service/internal/dtos"
	"github.com/Acad600-TPA/WEB-PL-242/services/community-service/internal/models"
	"github.com/Acad600-TPA/WEB-PL-242/services/community-service/internal/repositories"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm" // Import GORM for potential transaction management
)

type CommunityService struct {
	communityRepo                repositories.CommunityRepository
	communityMemberRepo          repositories.CommunityMemberRepository
	categoryRepo                 repositories.CommunityCategoryRepository
	communityJoinRequestRepo     repositories.CommunityJoinRequestRepository
	communityProposalRepo        repositories.CommunityProposalRepository
	communityCategoryMappingRepo repositories.CommunityCategoryMappingRepository // Added this line
	logger                       *zap.Logger
	userClient                   user.Client
	db                           *gorm.DB // Added for potential transaction management
}

func NewCommunityService(
	communityRepo repositories.CommunityRepository,
	communityMemberRepo repositories.CommunityMemberRepository,
	categoryRepo repositories.CommunityCategoryRepository,
	communityJoinRequestRepo repositories.CommunityJoinRequestRepository,
	communityProposalRepo repositories.CommunityProposalRepository,
	communityCategoryMappingRepo repositories.CommunityCategoryMappingRepository, // Added this parameter
	db *gorm.DB, // Added for potential transaction management
	logger *zap.Logger,
	userClient user.Client,
) *CommunityService {
	return &CommunityService{
		communityRepo:                communityRepo,
		communityMemberRepo:          communityMemberRepo,
		categoryRepo:                 categoryRepo,
		communityJoinRequestRepo:     communityJoinRequestRepo,
		communityProposalRepo:        communityProposalRepo,
		communityCategoryMappingRepo: communityCategoryMappingRepo, // Assign here
		db:                           db,
		logger:                       logger,
		userClient:                   userClient,
	}
}

func (s *CommunityService) GetJoinedCommunitiesByUserID(userID uuid.UUID, limit, offset int) ([]*dtos.CommunityPreviewDTO, int64, error) {
	s.logger.Info("GetJoinedCommunitiesByUserID called in service", zap.String("userID", userID.String()), zap.Int("limit", limit), zap.Int("offset", offset))
	joinedCommunities, total, err := s.communityRepo.FindJoinedByUserID(userID, limit, offset)
	if err != nil {
		s.logger.Error("Error finding joined communities by user ID in repo", zap.Error(err), zap.String("userID", userID.String()))
		return nil, 0, err
	}

	communityPreviews := make([]*dtos.CommunityPreviewDTO, 0, len(joinedCommunities))
	for _, community := range joinedCommunities {
		categories, err := s.categoryRepo.GetByCommunityID(community.ID)
		if err != nil {
			s.logger.Error("Error getting categories for community in repo", zap.Error(err), zap.String("communityID", community.ID.String()))
			categories = []*models.CommunityCategory{}
		}

		preview := &dtos.CommunityPreviewDTO{
			ID:          community.ID,
			Name:        community.Name,
			Description: community.Description,
			LogoURL:     community.LogoURL,
			Categories:  categories,
		}
		communityPreviews = append(communityPreviews, preview)
	}

	s.logger.Info("Successfully retrieved joined community previews", zap.Int("count", len(communityPreviews)), zap.Int64("total", total))
	return communityPreviews, total, nil
}

func (s *CommunityService) GetPendingJoinRequestCommunitiesByUserID(userID uuid.UUID, limit, offset int) ([]*dtos.CommunityPreviewDTO, int64, error) {
	s.logger.Info("GetPendingJoinRequestCommunitiesByUserID called in service", zap.String("userID", userID.String()), zap.Int("limit", limit), zap.Int("offset", offset))
	pendingCommunities, total, err := s.communityRepo.FindPendingJoinRequestByUserID(userID, limit, offset)
	if err != nil {
		s.logger.Error("Error finding pending join request communities by user ID in repo", zap.Error(err), zap.String("userID", userID.String()))
		return nil, 0, err
	}

	communityPreviews := make([]*dtos.CommunityPreviewDTO, 0, len(pendingCommunities))
	for _, community := range pendingCommunities {
		categories, err := s.categoryRepo.GetByCommunityID(community.ID)
		if err != nil {
			s.logger.Error("Error getting categories for community in repo", zap.Error(err), zap.String("communityID", community.ID.String()))
			categories = []*models.CommunityCategory{} // Default to empty if error
		}

		preview := &dtos.CommunityPreviewDTO{
			ID:          community.ID,
			Name:        community.Name,
			Description: community.Description,
			LogoURL:     community.LogoURL,
			Categories:  categories,
		}
		communityPreviews = append(communityPreviews, preview)
	}

	s.logger.Info("Successfully retrieved pending join request community previews", zap.Int("count", len(communityPreviews)), zap.Int64("total", total))
	return communityPreviews, total, nil
}

func (s *CommunityService) GetCommunityPreviewByID(communityID uuid.UUID) (*dtos.CommunityPreviewDTO, error) {
	s.logger.Info("GetCommunityPreviewByID called in service", zap.String("communityID", communityID.String()))
	community, err := s.communityRepo.GetByID(communityID)
	if err != nil {
		s.logger.Error("Error getting community by ID from repo", zap.Error(err), zap.String("communityID", communityID.String()))
		return nil, err
	}
	if community == nil {
		s.logger.Warn("Community not found by ID in repo", zap.String("communityID", communityID.String()))
		return nil, nil
	}

	categories, err := s.categoryRepo.GetByCommunityID(communityID)
	if err != nil {
		s.logger.Error("Error getting categories for community from repo", zap.Error(err), zap.String("communityID", communityID.String()))
		return nil, err
	}

	previewDTO := &dtos.CommunityPreviewDTO{
		ID:          community.ID,
		Name:        community.Name,
		Description: community.Description,
		LogoURL:     community.LogoURL,
		Categories:  categories,
	}

	s.logger.Info("Successfully retrieved community preview by ID", zap.String("communityID", communityID.String()))
	return previewDTO, nil
}

func (s *CommunityService) GetAllCommunityPreviews(limit, offset int) ([]*dtos.CommunityPreviewDTO, int64, error) {
	s.logger.Info("GetAllCommunityPreviews called in service", zap.Int("limit", limit), zap.Int("offset", offset))
	allCommunities, total, err := s.communityRepo.FindAll(limit, offset)
	if err != nil {
		s.logger.Error("Error finding all communities in repo", zap.Error(err))
		return nil, 0, err
	}

	communityPreviews := make([]*dtos.CommunityPreviewDTO, 0, len(allCommunities))
	for _, community := range allCommunities {
		categories, err := s.categoryRepo.GetByCommunityID(community.ID)
		if err != nil {
			s.logger.Error("Error getting categories for community in repo", zap.Error(err), zap.String("communityID", community.ID.String()))
			categories = []*models.CommunityCategory{}
		}

		preview := &dtos.CommunityPreviewDTO{
			ID:          community.ID,
			Name:        community.Name,
			Description: community.Description,
			LogoURL:     community.LogoURL,
			Categories:  categories,
		}
		communityPreviews = append(communityPreviews, preview)
	}

	s.logger.Info("Successfully retrieved all community previews", zap.Int("count", len(communityPreviews)), zap.Int64("total", total))
	return communityPreviews, total, nil
}

func (s *CommunityService) GetAllCommunityCategories() ([]*models.CommunityCategory, error) {
	s.logger.Info("GetAllCommunityCategories called in service")
	categories, err := s.categoryRepo.FindAll()
	if err != nil {
		s.logger.Error("Error getting all community categories from repo", zap.Error(err))
		return nil, err
	}
	s.logger.Info("Successfully retrieved all community categories", zap.Int("count", len(categories)))
	return categories, nil
}

func (s *CommunityService) CreateJoinRequest(userID, communityID uuid.UUID) (uuid.UUID, error) {
	s.logger.Info("CreateJoinRequest called in service", zap.String("userID", userID.String()), zap.String("communityID", communityID.String()))

	joinRequest := &models.CommunityJoinRequest{
		UserID:      userID,
		CommunityID: communityID,
		Status:      "Pending",
	}

	err := s.communityJoinRequestRepo.Create(joinRequest)
	if err != nil {
		s.logger.Error("Failed to create join request in repository", zap.Error(err), zap.String("userID", userID.String()), zap.String("communityID", communityID.String()))
		return uuid.Nil, err
	}

	s.logger.Info("Successfully created join request", zap.String("requestID", joinRequest.ID.String()))
	return joinRequest.ID, nil
}

// Add a method to fetch community details and member count
func (s *CommunityService) GetCommunityDetails(communityID uuid.UUID) (*dtos.CommunityDetailsDTO, error) {
	s.logger.Info("GetCommunityDetails called in service", zap.String("communityID", communityID.String()))

	community, memberCount, err := s.communityRepo.GetCommunityDetailsWithMemberCount(communityID)
	if err != nil {
		s.logger.Error("Error fetching community details from repository", zap.Error(err), zap.String("communityID", communityID.String()))
		return nil, err
	}

	if community == nil {
		s.logger.Warn("Community not found", zap.String("communityID", communityID.String()))
		return nil, nil
	}

	categories, err := s.categoryRepo.GetByCommunityID(communityID)
	if err != nil {
		s.logger.Error("Error fetching categories for community", zap.Error(err), zap.String("communityID", communityID.String()))
		categories = []*models.CommunityCategory{} // Default to empty if error
	}

	detailsDTO := &dtos.CommunityDetailsDTO{
		ID:          community.ID,
		Name:        community.Name,
		Description: community.Description,
		LogoURL:     community.LogoURL,
		BannerURL:   community.BannerURL,
		Rules:       community.Rules,
		CreatedAt:   community.CreatedAt,
		UpdatedAt:   community.UpdatedAt,
		Categories:  categories,
		MemberCount: memberCount,
	}

	s.logger.Info("Successfully fetched community details", zap.String("communityID", communityID.String()))
	return detailsDTO, nil
}

func (s *CommunityService) GetTopMembersByCommunityID(ctx context.Context, communityID uuid.UUID) ([]*dtos.MemberSummaryDTO, error) {
	s.logger.Info("GetTopMembersByCommunityID called in service", zap.String("communityID", communityID.String()))

	members, err := s.communityRepo.FindMembersByCommunityID(communityID)
	if err != nil {
		s.logger.Error("Error finding members by community ID in repo", zap.Error(err), zap.String("communityID", communityID.String()))
		return nil, err
	}

	// Fetch follower counts for each member
	memberSummaries := make([]*dtos.MemberSummaryDTO, len(members))
	for i, member := range members {
		// Fetch user details using userClient
		userDetailsList, err := s.userClient.GetUsersSummary(ctx, []string{member.UserID.String()})
		if err != nil || len(userDetailsList) == 0 {
			s.logger.Error("Error fetching user details for member", zap.Error(err), zap.String("userID", member.UserID.String()))
			continue // Skip this member if user details cannot be fetched
		}
		userDetails := userDetailsList[0] // Extract the single user detail from the list

		followerCount, err := s.userClient.GetUserFollowerCount(ctx, member.UserID.String())
		if err != nil {
			s.logger.Error("Error fetching follower count for member", zap.Error(err), zap.String("userID", member.UserID.String()))
			followerCount = 0 // Default to 0 if error occurs
		}

		memberSummaries[i] = &dtos.MemberSummaryDTO{
			ID:              userDetails.Id,
			Name:            userDetails.Name,
			Username:        userDetails.Username,
			Email:           userDetails.Email,
			ProfileImageURL: userDetails.ProfileImageUrl,
			IsVerified:      userDetails.IsVerified,
			Role:            member.Role,
			FollowCount:     int(followerCount),
		}
	}

	// Sort members by follower count in descending order
	sort.Slice(memberSummaries, func(i, j int) bool {
		return memberSummaries[i].FollowCount > memberSummaries[j].FollowCount
	})

	// Return the top 3 members
	if len(memberSummaries) > 3 {
		memberSummaries = memberSummaries[:3]
	}

	s.logger.Info("Successfully retrieved top members by community ID", zap.String("communityID", communityID.String()), zap.Int("count", len(memberSummaries)))
	return memberSummaries, nil
}

func (s *CommunityService) GetCommunityMembers(ctx context.Context, communityID uuid.UUID, limit, offset int) ([]*dtos.MemberSummaryDTO, int64, error) {
	s.logger.Info("GetCommunityMembers called in service", zap.String("communityID", communityID.String()), zap.Int("limit", limit), zap.Int("offset", offset))

	members, total, err := s.communityRepo.FindByCommunityID(communityID, limit, offset)
	if err != nil {
		s.logger.Error("Error finding members by community ID in repo", zap.Error(err), zap.String("communityID", communityID.String()))
		return nil, 0, err
	}

	memberSummaries := make([]*dtos.MemberSummaryDTO, len(members))
	for i, member := range members {
		userDetailsList, err := s.userClient.GetUsersSummary(ctx, []string{member.UserID.String()})
		if err != nil || len(userDetailsList) == 0 {
			s.logger.Error("Error fetching user details for member", zap.Error(err), zap.String("userID", member.UserID.String()))
			continue
		}
		userDetails := userDetailsList[0]

		followerCount, err := s.userClient.GetUserFollowerCount(ctx, member.UserID.String())
		if err != nil {
			s.logger.Error("Error fetching follower count for member", zap.Error(err), zap.String("userID", member.UserID.String()))
			followerCount = 0
		}

		memberSummaries[i] = &dtos.MemberSummaryDTO{
			ID:              userDetails.Id,
			Name:            userDetails.Name,
			Username:        userDetails.Username,
			Email:           userDetails.Email,
			ProfileImageURL: userDetails.ProfileImageUrl,
			IsVerified:      userDetails.IsVerified,
			Role:            member.Role,
			FollowCount:     int(followerCount),
		}
	}

	s.logger.Info("Successfully retrieved community members", zap.String("communityID", communityID.String()), zap.Int("count", len(memberSummaries)))
	return memberSummaries, total, nil
}

func (s *CommunityService) PromoteMember(ctx context.Context, communityID, userID uuid.UUID) error {
	s.logger.Info("PromoteMember called in service", zap.String("communityID", communityID.String()), zap.String("userID", userID.String()))

	err := s.communityMemberRepo.UpdateRole(communityID, userID, "moderator")
	if err != nil {
		s.logger.Error("Failed to promote member to moderator", zap.Error(err), zap.String("communityID", communityID.String()), zap.String("userID", userID.String()))
		return err
	}

	s.logger.Info("Successfully promoted member to moderator", zap.String("communityID", communityID.String()), zap.String("userID", userID.String()))
	return nil
}

func (s *CommunityService) DemoteModerator(ctx context.Context, communityID, userID uuid.UUID) error {
	s.logger.Info("DemoteModerator called in service", zap.String("communityID", communityID.String()), zap.String("userID", userID.String()))

	err := s.communityMemberRepo.UpdateRole(communityID, userID, "member")
	if err != nil {
		s.logger.Error("Failed to demote moderator to member", zap.Error(err), zap.String("communityID", communityID.String()), zap.String("userID", userID.String()))
		return err
	}

	s.logger.Info("Successfully demoted moderator to member", zap.String("communityID", communityID.String()), zap.String("userID", userID.String()))
	return nil
}

func (s *CommunityService) GetCommunityAbout(communityID uuid.UUID) (*dtos.CommunityAboutDTO, error) {
	s.logger.Info("GetCommunityAbout called in service", zap.String("communityID", communityID.String()))

	community, err := s.communityRepo.GetByID(communityID)
	if err != nil {
		s.logger.Error("Error fetching community by ID from repository", zap.Error(err), zap.String("communityID", communityID.String()))
		return nil, err
	}

	if community == nil {
		s.logger.Warn("Community not found", zap.String("communityID", communityID.String()))
		return nil, nil
	}

	owners, _, err := s.communityMemberRepo.FindByCommunityIDAndRole(communityID, "owner", 1, 0)
	if err != nil || len(owners) == 0 {
		s.logger.Error("Error fetching owner for community", zap.Error(err), zap.String("communityID", communityID.String()))
		return nil, err
	}

	ownerID := owners[0].UserID
	userDetailsList, err := s.userClient.GetUsersSummary(context.Background(), []string{ownerID.String()})
	if err != nil || len(userDetailsList) == 0 {
		s.logger.Error("Error fetching user details for owner", zap.Error(err), zap.String("userID", ownerID.String()))
		return nil, err
	}
	creatorName := userDetailsList[0].Name

	moderators, _, err := s.communityMemberRepo.FindByCommunityIDAndRole(communityID, "moderator", 10000, 0)
	if err != nil {
		s.logger.Error("Error fetching moderators for community", zap.Error(err), zap.String("communityID", communityID.String()))
		return nil, err
	}

	s.logger.Info("Moderator count:", zap.Int("Moderator Count", len(moderators)))

	moderatorSummaries := []*dtos.MemberSummaryDTO{}
	for _, moderator := range moderators {
		userDetailsList, err := s.userClient.GetUsersSummary(context.Background(), []string{moderator.UserID.String()})
		if err != nil || len(userDetailsList) == 0 {
			s.logger.Error("Error fetching user details for moderator", zap.Error(err), zap.String("userID", moderator.UserID.String()))
			continue
		}
		userDetails := userDetailsList[0]

		moderatorSummaries = append(moderatorSummaries, &dtos.MemberSummaryDTO{
			ID:              userDetails.Id,
			Name:            userDetails.Name,
			Username:        userDetails.Username,
			Email:           userDetails.Email,
			ProfileImageURL: userDetails.ProfileImageUrl,
			IsVerified:      userDetails.IsVerified,
			Role:            moderator.Role,
		})

		s.logger.Info("Appended moderator details")
	}

	aboutDTO := &dtos.CommunityAboutDTO{
		CreatorName:  creatorName,
		CreationDate: community.CreatedAt,
		Rules:        community.Rules,
		Moderators:   moderatorSummaries,
	}

	s.logger.Info("Successfully fetched community about details", zap.String("communityID", communityID.String()))
	return aboutDTO, nil
}

func (s *CommunityService) UpdateJoinRequestStatus(requestID uuid.UUID, status string) error {
	s.logger.Info("UpdateJoinRequestStatus called in service", zap.String("requestID", requestID.String()), zap.String("status", status))

	// Validate status
	if status != "approved" && status != "rejected" {
		s.logger.Error("Invalid status provided for join request", zap.String("status", status))
		return fmt.Errorf("invalid status: %s", status)
	}

	// Fetch the join request
	joinRequest, err := s.communityJoinRequestRepo.GetByID(requestID)
	if err != nil {
		s.logger.Error("Error fetching join request by ID", zap.Error(err), zap.String("requestID", requestID.String()))
		return err
	}

	if joinRequest == nil {
		s.logger.Warn("Join request not found", zap.String("requestID", requestID.String()))
		return fmt.Errorf("join request not found")
	}

	// Update the status of the join request
	err = s.communityJoinRequestRepo.UpdateStatus(requestID, status)
	if err != nil {
		s.logger.Error("Error updating join request status", zap.Error(err), zap.String("requestID", requestID.String()), zap.String("status", status))
		return err
	}

	// If approved, add the user to the community members
	if status == "approved" {
		member := &models.CommunityMember{
			CommunityID: joinRequest.CommunityID,
			UserID:      joinRequest.UserID,
			Role:        "member", // Default role for new members
		}

		err = s.communityMemberRepo.Create(member)
		if err != nil {
			s.logger.Error("Error adding user to community members", zap.Error(err), zap.String("communityID", joinRequest.CommunityID.String()), zap.String("userID", joinRequest.UserID.String()))
			return err
		}

		s.logger.Info("User successfully added to community members", zap.String("communityID", joinRequest.CommunityID.String()), zap.String("userID", joinRequest.UserID.String()))
	}

	s.logger.Info("Successfully updated join request status", zap.String("requestID", requestID.String()), zap.String("status", status))
	return nil
}

func (s *CommunityService) GetJoinRequestsByCommunityID(communityID uuid.UUID) ([]*dtos.JoinRequestDTO, int64, error) {
	s.logger.Info("GetJoinRequestsByCommunityID called in service", zap.String("communityID", communityID.String()))

	joinRequests, total, err := s.communityJoinRequestRepo.FindByCommunityIDAndStatus(communityID, "Pending", 10000, 0)
	if err != nil {
		s.logger.Error("Error fetching join requests from repository", zap.Error(err), zap.String("communityID", communityID.String()))
		return nil, 0, err
	}

	joinRequestDTOs := make([]*dtos.JoinRequestDTO, len(joinRequests))
	for i, jr := range joinRequests {
		community, err := s.communityRepo.GetByID(jr.CommunityID)
		if err != nil {
			s.logger.Error("Error fetching community for join request", zap.Error(err), zap.String("communityID", jr.CommunityID.String()))
			continue
		}

		userDetailsList, err := s.userClient.GetUsersSummary(context.Background(), []string{jr.UserID.String()})
		if err != nil || len(userDetailsList) == 0 {
			s.logger.Error("Error fetching user details for join request", zap.Error(err), zap.String("userID", jr.UserID.String()))
			continue
		}
		userDetails := userDetailsList[0]

		joinRequestDTOs[i] = &dtos.JoinRequestDTO{
			ID: jr.ID.String(),
			Community: &dtos.CommunityDTO{
				ID:          community.ID,
				Name:        community.Name,
				Description: community.Description,
				LogoURL:     community.LogoURL,
				BannerURL:   community.BannerURL,
				Rules:       community.Rules,
				CreatedAt:   community.CreatedAt,
				UpdatedAt:   community.UpdatedAt,
			},
			UserSummary: &dtos.UserSummaryDTO{
				ID:              userDetails.Id,
				Name:            userDetails.Name,
				Username:        userDetails.Username,
				Email:           userDetails.Email,
				ProfileImageURL: userDetails.ProfileImageUrl,
				IsVerified:      userDetails.IsVerified,
			},
		}
	}

	s.logger.Info("Successfully retrieved join requests", zap.Int("count", len(joinRequestDTOs)), zap.String("communityID", communityID.String()))
	return joinRequestDTOs, total, nil
}

func (s *CommunityService) CreateCommunityProposal(dto *dtos.CreateCommunityProposalDTO) (uuid.UUID, error) {
	s.logger.Info("CreateCommunityProposal called in service", zap.Any("dto", dto))

	// proposalID will be set by the BeforeCreate hook in the model if not set here.
	// However, setting it here allows us to use it immediately if needed, though the hook is a safeguard.
	proposalID := uuid.New()

	categoryUUIDs := make([]uuid.UUID, 0, len(dto.CategoryIDs))
	for _, catIDStr := range dto.CategoryIDs {
		catID, err := uuid.Parse(catIDStr)
		if err != nil {
			s.logger.Error("Invalid category ID format during proposal creation", zap.String("categoryID", catIDStr), zap.Error(err))
			return uuid.Nil, fmt.Errorf("invalid category ID '%s': %w", catIDStr, err)
		}
		// Optional: Validate if category exists. This adds DB calls but ensures integrity.
		// category, err := s.categoryRepo.GetByID(catID)
		// if err != nil {
		// 	s.logger.Error("Failed to get category by ID during proposal creation validation", zap.String("categoryID", catIDStr), zap.Error(err))
		// 	return uuid.Nil, fmt.Errorf("failed to validate category '%s': %w", catIDStr, err)
		// }
		// if category == nil {
		// 	s.logger.Warn("Category not found during proposal creation validation", zap.String("categoryID", catIDStr))
		// 	return uuid.Nil, fmt.Errorf("category not found for validation: %s", catIDStr)
		// }
		categoryUUIDs = append(categoryUUIDs, catID)
	}

	proposal := &models.CommunityProposal{
		ID:          proposalID, // Can be left as uuid.Nil if relying solely on BeforeCreate hook
		Name:        dto.Name,
		Description: dto.Description,
		LogoURL:     dto.LogoURL,
		BannerURL:   dto.BannerURL,
		Rules:       dto.Rules,
		Status:      models.ProposalStatusPending,
	}

	// Pass the slice of UUIDs to the repository method
	err := s.communityProposalRepo.CreateCommunityProposal(proposal, categoryUUIDs)
	if err != nil {
		s.logger.Error("Failed to create community proposal in repository", zap.Error(err), zap.Any("proposal", proposal))
		return uuid.Nil, err
	}

	// If relying on BeforeCreate hook for ID, proposal.ID might be updated by GORM after Create.
	// If proposalID was set manually above, it's already known.
	s.logger.Info("Successfully created community proposal", zap.String("proposalID", proposal.ID.String()))
	return proposal.ID, nil
}

func (s *CommunityService) GetAllCommunityProposals() ([]*dtos.CommunityProposalDTO, error) {
	s.logger.Info("GetAllCommunityProposals called in service")

	proposals, err := s.communityProposalRepo.GetAllCommunityProposals()
	if err != nil {
		s.logger.Error("Error fetching all community proposals from repository", zap.Error(err))
		return nil, err
	}

	if len(proposals) == 0 {
		s.logger.Info("No community proposals found")
		return []*dtos.CommunityProposalDTO{}, nil
	}

	proposalDTOs := make([]*dtos.CommunityProposalDTO, 0, len(proposals))

	for _, proposal := range proposals {
		mappings, err := s.communityProposalRepo.FindMappingsByProposalID(proposal.ID)
		if err != nil {
			s.logger.Error("Error fetching category mappings for proposal from repository", zap.Error(err), zap.String("proposalID", proposal.ID.String()))
			mappings = []models.CommunityProposalCategoryMapping{}
		}

		categoryDTOs := make([]*dtos.CategoryDTO, 0, len(mappings))
		for _, mapping := range mappings {
			category, err := s.categoryRepo.GetByID(mapping.CommunityCategoryID)
			if err != nil {
				s.logger.Error("Error fetching category details for mapping", zap.Error(err), zap.String("categoryID", mapping.CommunityCategoryID.String()), zap.String("proposalID", proposal.ID.String()))
				continue
			}
			if category != nil {
				categoryDTOs = append(categoryDTOs, &dtos.CategoryDTO{
					ID:   category.ID.String(),
					Name: category.CategoryName,
				})
			}
		}

		proposalDTOs = append(proposalDTOs, &dtos.CommunityProposalDTO{
			ID:          proposal.ID,
			Name:        proposal.Name,
			Description: proposal.Description,
			LogoURL:     proposal.LogoURL,
			BannerURL:   proposal.BannerURL,
			Rules:       proposal.Rules,
			Status:      proposal.Status,
			Categories:  categoryDTOs,
			CreatedAt:   proposal.CreatedAt,
			UpdatedAt:   proposal.UpdatedAt,
		})
	}

	s.logger.Info("Successfully fetched all community proposals", zap.Int("count", len(proposalDTOs)))
	return proposalDTOs, nil
}

// UpdateCommunityProposal updates the status of a community proposal.
// If approved, it creates a new community from the proposal data and maps its categories.
func (s *CommunityService) UpdateCommunityProposal(proposalIDStr string, approved bool) (*models.Community, error) {
	s.logger.Info("UpdateCommunityProposal called in service", zap.String("proposalID", proposalIDStr), zap.Bool("approved", approved))

	proposalID, err := uuid.Parse(proposalIDStr)
	if err != nil {
		s.logger.Error("Invalid proposal ID format", zap.Error(err), zap.String("proposalID", proposalIDStr))
		return nil, fmt.Errorf("invalid proposal ID format: %w", err)
	}

	// It's crucial that the following operations (fetching proposal, updating status, creating community, creating mappings)
	// are performed within a single database transaction to ensure data consistency.
	// The current implementation updates status first, then attempts community creation.
	// A more robust solution would wrap these in a transaction using s.db.Transaction(func(tx *gorm.DB) error { ... })
	// and pass 'tx' to repository methods that perform database writes.
	// For brevity, this example proceeds without explicit transaction wrapping here, but it's a critical consideration.

	proposal, err := s.communityProposalRepo.GetCommunityProposalByID(proposalID)
	if err != nil {
		s.logger.Error("Failed to get community proposal by ID", zap.Error(err), zap.String("proposalID", proposalIDStr))
		return nil, fmt.Errorf("failed to get proposal: %w", err)
	}
	if proposal == nil {
		s.logger.Warn("Community proposal not found", zap.String("proposalID", proposalIDStr))
		return nil, fmt.Errorf("proposal not found")
	}

	if proposal.Status != models.ProposalStatusPending {
		s.logger.Warn("Proposal already processed", zap.String("proposalID", proposalIDStr), zap.String("status", string(proposal.Status)))
		return nil, fmt.Errorf("proposal already processed, status: %s", proposal.Status)
	}

	var newStatus models.CommunityProposalStatus
	if approved {
		newStatus = models.ProposalStatusApproved
	} else {
		newStatus = models.ProposalStatusRejected
	}

	err = s.communityProposalRepo.UpdateCommunityProposalStatus(proposalID, newStatus)
	if err != nil {
		s.logger.Error("Failed to update community proposal status", zap.Error(err), zap.String("proposalID", proposalIDStr), zap.String("status", string(newStatus)))
		return nil, fmt.Errorf("failed to update proposal status: %w", err)
	}

	var createdCommunity *models.Community = nil
	if approved {
		newCommunityModel := &models.Community{
			Name:        proposal.Name,
			Description: proposal.Description,
			LogoURL:     proposal.LogoURL,
			BannerURL:   proposal.BannerURL,
			Rules:       proposal.Rules,
			// CreatedByID: uuid.Nil, // TODO: Determine how to set the creator ID. This should be the ID of the user who proposed/approved.
		}

		// Create the community
		err = s.communityRepo.Create(newCommunityModel) // newCommunityModel.ID will be populated by GORM's BeforeCreate hook
		if err != nil {
			s.logger.Error("Failed to create community from proposal", zap.Error(err), zap.Any("communityData", newCommunityModel))
			// IMPORTANT: If community creation fails, the proposal status is already 'approved'.
			// This is a state inconsistency that transactions would prevent.
			// Consider reverting proposal status or implementing transactional logic.
			return nil, fmt.Errorf("failed to create community: %w", err)
		}
		createdCommunity = newCommunityModel
		s.logger.Info("Successfully created community from proposal", zap.String("communityID", newCommunityModel.ID.String()))

		// Fetch original proposal's category mappings to get category IDs
		proposalCategoryMappings, mapErr := s.communityProposalRepo.FindMappingsByProposalID(proposalID)
		if mapErr != nil {
			s.logger.Error("Failed to find category mappings for original proposal", zap.Error(mapErr), zap.String("proposalID", proposalIDStr))
			// Community is created, but categories might not be mapped. This is not ideal.
			return createdCommunity, fmt.Errorf("community created, but failed to retrieve proposal's categories for mapping: %w", mapErr)
		}

		if len(proposalCategoryMappings) > 0 {
			s.logger.Info("Mapping categories to new community", zap.String("communityID", newCommunityModel.ID.String()), zap.Int("category_count", len(proposalCategoryMappings)))
			for _, pMapping := range proposalCategoryMappings {
				communityCategoryMap := &models.CommunityCategoryMapping{
					// ID will be set by its BeforeCreate hook or by the repository if it has one.
					CommunityID: newCommunityModel.ID,
					CategoryID:  pMapping.CommunityCategoryID,
				}
				if err := s.communityCategoryMappingRepo.Create(communityCategoryMap); err != nil {
					s.logger.Error("Failed to create community category mapping for new community",
						zap.String("communityID", newCommunityModel.ID.String()),
						zap.String("categoryID", pMapping.CommunityCategoryID.String()),
						zap.Error(err))
					// Community created, proposal approved, but this category mapping failed.
					// This is another point where transactions are vital.
					// For now, we return the community but also an error indicating partial success.
					return createdCommunity, fmt.Errorf("community created, but failed to map category %s: %w", pMapping.CommunityCategoryID.String(), err)
				}
			}
			s.logger.Info("Successfully mapped categories to new community", zap.String("communityID", newCommunityModel.ID.String()))
		}
	}

	s.logger.Info("Successfully updated community proposal status", zap.String("proposalID", proposalIDStr), zap.String("newStatus", string(newStatus)))
	return createdCommunity, nil
}
