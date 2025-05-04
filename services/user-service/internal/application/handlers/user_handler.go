package handlers

import (
	"context"
	"log"
	"time"

	pb "github.com/Acad600-TPA/WEB-PL-242/proto/user"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/models" // Import models
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/services"
	logging "github.com/Acad600-TPA/WEB-PL-242/services/user-service/pkg/logging"
	"github.com/google/uuid" // Import uuid
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type userHandler struct {
	pb.UnimplementedUserServiceServer
	userService             services.UserService
	securityQuestionService services.SecurityQuestionService
	userFollowService       services.UserFollowService
	blockService            services.BlockService
	reportService           services.ReportService // Added ReportService
}

// Updated NewUserHandler to accept ReportService
func NewUserHandler(
	securityQuestionService services.SecurityQuestionService,
	userService services.UserService,
	userFollowService services.UserFollowService,
	blockService services.BlockService,
	reportService services.ReportService, // Added ReportService parameter
) *userHandler {
	return &userHandler{
		securityQuestionService: securityQuestionService,
		userService:             userService,
		userFollowService:       userFollowService,
		blockService:            blockService,
		reportService:           reportService, // Initialize ReportService
	}
}

func (s *userHandler) FindUserByUsername(ctx context.Context, req *pb.FindUserByUsernameRequest) (*pb.FindUserByUsernameResponse, error) {
	logger := logging.GetLogger()
	logger.Debug("FindUserByUsername handler called", zap.String("username", req.Username))
	user, err := s.userService.FindUserByUsername(req.Username)
	if err != nil {
		logger.Error("FindUserByUsername handler error", zap.Error(err))
		return nil, err
	}

	pbUser := &pb.User{
		Id:           user.ID.String(),
		Username:     user.Username,
		PasswordHash: user.PasswordHash,
		IsVerified:   user.IsVerified,
	}

	logger.Debug("FindUserByUsername handler success", zap.String("username", req.Username))
	return &pb.FindUserByUsernameResponse{User: pbUser}, nil
}

func (s *userHandler) FindUserById(ctx context.Context, req *pb.FindUserByIdRequest) (*pb.FindUserByIdResponse, error) {
	logger := logging.GetLogger()
	logger.Debug("FindUserById handler called", zap.String("id", req.Id))
	user, err := s.userService.FindUserById(req.Id)
	if err != nil {
		logger.Error("FindUserById handler error", zap.Error(err))
		return nil, err
	}

	pbUser := &pb.User{
		Id:                     user.ID.String(),
		Name:                   user.Name,
		Username:               user.Username,
		Email:                  user.Email,
		Gender:                 user.Gender,
		ProfileImageUrl:        user.ProfileImage,
		BannerImageUrl:         user.BannerImage,
		Bio:                    user.Bio,
		IsAdmin:                user.IsAdmin,
		IsVerified:             user.IsVerified,
		IsActive:               user.IsActive,
		IsBanned:               user.IsBanned,
		IsPrivate:              user.IsPrivate,
		SubscribedToNewsletter: user.SubscribedToNewsletter,
	}
	if user.PinnedThreadID != nil {
		pbUser.PinnedThreadId = user.PinnedThreadID.String()
	}
	if user.PinnedReplyID != nil {
		pbUser.PinnedReplyId = user.PinnedReplyID.String()
	}

	if !user.DateOfBirth.IsZero() {
		pbUser.DateOfBirth = timestamppb.New(user.DateOfBirth)
	}

	logger.Debug("FindUserById handler success", zap.String("id", req.Id))
	return &pb.FindUserByIdResponse{User: pbUser}, nil
}

func (s *userHandler) FindUserByEmail(ctx context.Context, req *pb.FindUserByEmailRequest) (*pb.FindUserByEmailResponse, error) {
	logger := logging.GetLogger()
	logger.Debug("FindUserByEmail handler called", zap.String("email", req.Email))
	user, err := s.userService.FindUserByEmail(req.Email)
	if err != nil {
		logger.Error("FindUserByEmail handler error", zap.Error(err))
		return nil, err
	}

	pbUser := &pb.User{
		Id:                     user.ID.String(),
		Name:                   user.Name,
		Username:               user.Username,
		Email:                  user.Email,
		PasswordHash:           user.PasswordHash,
		Gender:                 user.Gender,
		ProfileImageUrl:        user.ProfileImage,
		BannerImageUrl:         user.BannerImage,
		SubscribedToNewsletter: user.SubscribedToNewsletter,
		IsActive:               user.IsActive,
		IsAdmin:                user.IsAdmin,
		IsBanned:               user.IsBanned,
		IsVerified:             user.IsVerified,
	}
	if !user.DateOfBirth.IsZero() {
		pbUser.DateOfBirth = timestamppb.New(user.DateOfBirth)
	}

	logger.Debug("FindUserByEmail handler success", zap.String("email", req.Email))
	return &pb.FindUserByEmailResponse{User: pbUser}, nil
}

func (s *userHandler) RegisterUser(ctx context.Context, req *pb.RegisterUserRequest) (*pb.RegisterUserResponse, error) {
	logger := logging.GetLogger()
	logger.Debug("RegisterUser handler called", zap.String("username", req.Username), zap.String("email", req.Email))
	var dateOfBirth *time.Time
	t := req.DateOfBirth.AsTime()
	dateOfBirth = &t

	createdUser, err := s.userService.RegisterUser(
		req.Name,
		req.Username,
		req.Email,
		req.Password,
		req.Gender,
		req.ProfileImageUrl,
		req.BannerImageUrl,
		dateOfBirth,
		req.SubscribedToNewsletter,
		req.VerificationCode,
	)
	if err != nil {
		logger.Error("RegisterUser handler: userService.RegisterUser error", zap.Error(err))
		return nil, err
	}

	logger.Debug("RegisterUser handler: user created", zap.Any("createdUser", createdUser))
	logger.Debug("RegisterUser handler: security question data length", zap.Int("length", len(req.SecurityQuestionData)))

	for _, data := range req.SecurityQuestionData {
		logger.Debug("Creating security question", zap.String("userID", createdUser.ID.String()), zap.String("question", data.Question))
		_, err := s.securityQuestionService.CreateSecurityQuestion(
			createdUser.ID.String(),
			data.Question,
			data.Answer,
		)
		if err != nil {
			logger.Error("Error creating security question", zap.Error(err))
			return nil, err
		}
	}

	pbUser := &pb.User{
		Id:                     createdUser.ID.String(),
		Name:                   createdUser.Name,
		Username:               createdUser.Username,
		Email:                  createdUser.Email,
		PasswordHash:           createdUser.PasswordHash,
		Gender:                 createdUser.Gender,
		ProfileImageUrl:        createdUser.ProfileImage,
		BannerImageUrl:         createdUser.BannerImage,
		SubscribedToNewsletter: createdUser.SubscribedToNewsletter,
	}
	if !createdUser.DateOfBirth.IsZero() {
		pbUser.DateOfBirth = timestamppb.New(createdUser.DateOfBirth)
	}
	logger.Debug("RegisterUser handler success", zap.String("userID", createdUser.ID.String()))
	return &pb.RegisterUserResponse{User: pbUser}, nil
}

func (s *userHandler) GetAllUsers(ctx context.Context, req *pb.GetAllUsersRequest) (*pb.GetAllUsersResponse, error) {
	logger := logging.GetLogger()
	logger.Debug("GetAllUsers handler called")
	users, err := s.userService.GetAllUsers()
	if err != nil {
		logger.Error("GetAllUsers handler error", zap.Error(err))
		return nil, err
	}

	var pbUsers []*pb.User
	for _, user := range users {
		pbUser := &pb.User{
			Id:                     user.ID.String(),
			Name:                   user.Name,
			Username:               user.Username,
			Email:                  user.Email,
			PasswordHash:           user.PasswordHash,
			Gender:                 user.Gender,
			ProfileImageUrl:        user.ProfileImage,
			BannerImageUrl:         user.BannerImage,
			Bio:                    user.Bio,
			IsAdmin:                user.IsAdmin,
			IsVerified:             user.IsVerified,
			IsActive:               user.IsActive,
			IsBanned:               user.IsBanned,
			IsPrivate:              user.IsPrivate,
			SubscribedToNewsletter: user.SubscribedToNewsletter,
		}
		if user.PinnedThreadID != nil {
			pbUser.PinnedThreadId = user.PinnedThreadID.String()
		}
		if user.PinnedReplyID != nil {
			pbUser.PinnedReplyId = user.PinnedReplyID.String()
		}
		if !user.DateOfBirth.IsZero() {
			pbUser.DateOfBirth = timestamppb.New(user.DateOfBirth)
		}
		if !user.CreatedAt.IsZero() {
			pbUser.CreatedAt = timestamppb.New(user.CreatedAt)
		}
		if !user.UpdatedAt.IsZero() {
			pbUser.UpdatedAt = timestamppb.New(user.UpdatedAt)
		}
		if user.LastLoginAt != nil && !user.LastLoginAt.IsZero() {
			pbUser.LastLoginAt = timestamppb.New(*user.LastLoginAt)
		}
		pbUsers = append(pbUsers, pbUser)
	}

	logger.Debug("GetAllUsers handler success", zap.Int("userCount", len(users)))
	return &pb.GetAllUsersResponse{Users: pbUsers}, nil
}

func (h *userHandler) GetSuggestedUsers(ctx context.Context, req *pb.GetSuggestedUsersRequest) (*pb.GetSuggestedUsersResponse, error) {
	logger := logging.GetLogger()
	limit := int(req.Limit)
	if limit <= 0 {
		limit = 3
	}

	logger.Debug("GetSuggestedUsers handler called", zap.Int("limit", limit))

	suggestedUserDtos, err := h.userFollowService.GetTopUsersByFollowerCount(limit)
	if err != nil {
		logger.Error("GetSuggestedUsers handler error", zap.Error(err))
		return nil, status.Errorf(codes.Internal, "Failed to get suggested users: %v", err)
	}

	var pbSuggestedUsers []*pb.SuggestedUser
	for _, dto := range suggestedUserDtos {
		pbSuggestedUsers = append(pbSuggestedUsers, &pb.SuggestedUser{
			UserId:          dto.UserID,
			Name:            dto.Name,
			Username:        dto.Username,
			IsVerified:      dto.IsVerified,
			ProfileImageUrl: dto.ProfileImageUrl,
			FollowerCount:   int32(dto.FollowerCount),
		})
	}

	response := &pb.GetSuggestedUsersResponse{
		SuggestedUsers: pbSuggestedUsers,
	}

	logger.Debug("GetSuggestedUsers handler success", zap.Int("suggestedCount", len(pbSuggestedUsers)))
	return response, nil
}

func (h *userHandler) GetUserProfile(ctx context.Context, req *pb.GetUserProfileRequest) (*pb.GetUserProfileResponse, error) {
	logger := logging.GetLogger()
	profileUserID := req.GetProfileUserId()
	viewerUserID := req.GetViewerUserId()

	if profileUserID == "" {
		return nil, status.Errorf(codes.InvalidArgument, "Profile User ID cannot be empty")
	}

	logger.Debug("GetUserProfile handler called", zap.String("profileUserID", profileUserID), zap.String("viewerUserID", viewerUserID))

	if profileUserID == viewerUserID {
		logger.Debug("GetUserProfile handler: Detected request for own profile")
		response, err := h.userService.GetOwnProfile(profileUserID)
		if err != nil {
			logger.Error("GetUserProfile handler: Error calling GetOwnProfile", zap.String("userID", profileUserID), zap.Error(err))
			if _, ok := status.FromError(err); ok {
				return nil, err
			}
			return nil, status.Errorf(codes.Internal, "Failed to get own profile data: %v", err)
		}
		logger.Debug("GetUserProfile handler: Successfully retrieved own profile", zap.String("userID", profileUserID))
		return response, nil
	}

	logger.Debug("GetUserProfile handler: Detected request for other's profile")
	response, err := h.userService.GetOtherUserProfile(profileUserID, viewerUserID)
	if err != nil {
		logger.Error("GetUserProfile handler: Error calling GetOtherUserProfile", zap.String("profileUserID", profileUserID), zap.String("viewerUserID", viewerUserID), zap.Error(err))
		if _, ok := status.FromError(err); ok {
			return nil, err
		}
		return nil, status.Errorf(codes.Internal, "Failed to get other user profile data: %v", err)
	}
	logger.Debug("GetUserProfile handler: Successfully retrieved other user profile", zap.String("profileUserID", profileUserID), zap.String("viewerUserID", viewerUserID))
	return response, nil
}

func (h *userHandler) UpdateUser(ctx context.Context, req *pb.UpdateUserRequest) (*pb.UpdateUserResponse, error) {
	logger := logging.GetLogger()
	logger.Debug("UpdateUser gRPC handler called", zap.String("userID", req.GetId()))

	userID, err := uuid.Parse(req.GetId())
	if err != nil {
		logger.Error("Invalid UUID format for user ID", zap.String("userID", req.GetId()), zap.Error(err))
		return nil, status.Errorf(codes.InvalidArgument, "Invalid user ID format: %v", err)
	}

	userUpdate := &models.User{
		ID: userID,
	}
	var newPassword *string

	if req.Name != nil {
		userUpdate.Name = *req.Name
	}
	if req.Username != nil {
		userUpdate.Username = *req.Username
	}
	if req.Email != nil {
		userUpdate.Email = *req.Email
	}
	if req.Bio != nil {
		userUpdate.Bio = *req.Bio
	}
	if req.ProfileImageUrl != nil {
		userUpdate.ProfileImage = *req.ProfileImageUrl
	}
	if req.BannerImageUrl != nil {
		userUpdate.BannerImage = *req.BannerImageUrl
	}
	if req.DateOfBirth != nil {
		if req.DateOfBirth.IsValid() {
			userUpdate.DateOfBirth = req.DateOfBirth.AsTime()
		} else {
			logger.Warn("Received invalid timestamp for DateOfBirth during update", zap.String("userID", req.GetId()))
			// Optionally return an error or just ignore
			// return nil, status.Errorf(codes.InvalidArgument, "Invalid DateOfBirth timestamp")
		}
	}
	if req.Gender != nil {
		userUpdate.Gender = *req.Gender
	}
	if req.IsPrivate != nil {
		userUpdate.IsPrivate = *req.IsPrivate
	}
	if req.SubscribedToNewsletter != nil {
		userUpdate.SubscribedToNewsletter = *req.SubscribedToNewsletter
	}
	if req.Password != nil {
		if *req.Password == "" {
			return nil, status.Errorf(codes.InvalidArgument, "Password cannot be empty if provided for update")
		}
		newPassword = req.Password
	}

	updatedUser, err := h.userService.UpdateUser(userUpdate, newPassword)
	if err != nil {
		logger.Error("Failed to update user via service", zap.String("userID", req.GetId()), zap.Error(err))
		if st, ok := status.FromError(err); ok {
			return nil, status.Errorf(st.Code(), "Failed to update user: %v", st.Message())
		}
		return nil, status.Errorf(codes.Internal, "Failed to update user: %v", err)
	}

	profileResp, err := h.userService.GetOwnProfile(updatedUser.ID.String())
	if err != nil {
		logger.Error("Failed to fetch updated user profile after update", zap.String("userID", updatedUser.ID.String()), zap.Error(err))
		return nil, status.Errorf(codes.Internal, "User updated, but failed to retrieve updated profile data: %v", err)
	}

	updateResp := &pb.UpdateUserResponse{
		User: profileResp,
	}

	logger.Info("User updated successfully via gRPC", zap.String("userID", updatedUser.ID.String()))
	return updateResp, nil
}

// UpdateUserPinnedThread handles the gRPC request to update a user's pinned thread.
func (h *userHandler) UpdateUserPinnedItem(ctx context.Context, req *pb.UpdateUserPinnedItemRequest) (*pb.UpdateUserPinnedItemResponse, error) {
	if req.UserId == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}
	// thread_id can be empty if unpinning, handle validation in service layer if needed

	err := h.userService.UpdateUserPinnedItem(ctx, req.UserId, req.ItemId)
	if err != nil {
		// TODO: Add more specific error handling based on service errors (e.g., NotFound)
		log.Printf("Error calling UpdateUserPinnedThread service: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to update pinned thread: %v", err)
	}

	return &pb.UpdateUserPinnedItemResponse{}, nil
}

func (h *userHandler) ToggleFollow(ctx context.Context, req *pb.ToggleFollowRequest) (*pb.ToggleFollowResponse, error) {
	logger := logging.GetLogger()
	followerID := req.GetFollowerId()
	followingID := req.GetFollowingId()

	if followerID == "" || followingID == "" {
		logger.Error("ToggleFollow handler: FollowerID and FollowingID are required")
		return nil, status.Errorf(codes.InvalidArgument, "FollowerID and FollowingID are required")
	}

	logger.Debug("ToggleFollow handler called", zap.String("followerID", followerID), zap.String("followingID", followingID))

	isNowFollowing, err := h.userFollowService.ToggleFollow(ctx, followerID, followingID)
	if err != nil {
		logger.Error("ToggleFollow handler: Error calling userFollowService.ToggleFollow", zap.Error(err))
		if st, ok := status.FromError(err); ok {
			return nil, status.Errorf(st.Code(), "Failed to toggle follow: %v", st.Message())
		}
		return nil, status.Errorf(codes.Internal, "Failed to toggle follow: %v", err)
	}

	logger.Info("ToggleFollow handler success", zap.String("followerID", followerID), zap.String("followingID", followingID), zap.Bool("isNowFollowing", isNowFollowing))
	return &pb.ToggleFollowResponse{IsFollowing: isNowFollowing}, nil
}

func (h *userHandler) ToggleBlock(ctx context.Context, req *pb.ToggleBlockRequest) (*pb.ToggleBlockResponse, error) {
	logger := logging.GetLogger()
	blockerIDStr := req.GetBlockerId()
	blockedUserIDStr := req.GetBlockedUserId()

	if blockerIDStr == "" || blockedUserIDStr == "" {
		logger.Error("ToggleBlock handler: BlockerID and BlockedUserID are required")
		return nil, status.Errorf(codes.InvalidArgument, "BlockerID and BlockedUserID are required")
	}

	logger.Debug("ToggleBlock handler called", zap.String("blockerID", blockerIDStr), zap.String("blockedUserID", blockedUserIDStr))

	// Parse UUIDs
	blockerID, err := uuid.Parse(blockerIDStr)
	if err != nil {
		logger.Error("ToggleBlock handler: Invalid BlockerID format", zap.String("blockerID", blockerIDStr), zap.Error(err))
		return nil, status.Errorf(codes.InvalidArgument, "Invalid BlockerID format: %v", err)
	}
	blockedUserID, err := uuid.Parse(blockedUserIDStr)
	if err != nil {
		logger.Error("ToggleBlock handler: Invalid BlockedUserID format", zap.String("blockedUserID", blockedUserIDStr), zap.Error(err))
		return nil, status.Errorf(codes.InvalidArgument, "Invalid BlockedUserID format: %v", err)
	}

	// Call the service method
	isNowBlocking, err := h.blockService.ToggleBlock(ctx, blockerID, blockedUserID)
	if err != nil {
		logger.Error("ToggleBlock handler: Error calling blockService.ToggleBlock", zap.Error(err))
		// Check for specific service errors if needed
		if st, ok := status.FromError(err); ok {
			return nil, status.Errorf(st.Code(), "Failed to toggle block: %v", st.Message())
		}
		return nil, status.Errorf(codes.Internal, "Failed to toggle block: %v", err)
	}

	logger.Info("ToggleBlock handler success", zap.String("blockerID", blockerIDStr), zap.String("blockedUserID", blockedUserIDStr), zap.Bool("isNowBlocking", isNowBlocking))
	return &pb.ToggleBlockResponse{IsBlocking: isNowBlocking}, nil
}

func (h *userHandler) ReportUser(ctx context.Context, req *pb.ReportUserRequest) (*pb.ReportUserResponse, error) {
	logger := logging.GetLogger()
	reporterIDStr := req.GetReporterId()
	reportedUserIDStr := req.GetReportedUserId()
	reason := req.GetReason()

	if reporterIDStr == "" || reportedUserIDStr == "" {
		logger.Error("ReportUser handler: ReporterID and ReportedUserID are required")
		return nil, status.Errorf(codes.InvalidArgument, "ReporterID and ReportedUserID are required")
	}
	if reason == "" {
		logger.Error("ReportUser handler: Reason is required")
		return nil, status.Errorf(codes.InvalidArgument, "Reason is required")
	}

	logger.Debug("ReportUser handler called",
		zap.String("reporterID", reporterIDStr),
		zap.String("reportedUserID", reportedUserIDStr),
		zap.String("reason", reason))

	reporterID, err := uuid.Parse(reporterIDStr)
	if err != nil {
		logger.Error("ReportUser handler: Invalid ReporterID format", zap.String("reporterID", reporterIDStr), zap.Error(err))
		return nil, status.Errorf(codes.InvalidArgument, "Invalid ReporterID format: %v", err)
	}
	reportedUserID, err := uuid.Parse(reportedUserIDStr)
	if err != nil {
		logger.Error("ReportUser handler: Invalid ReportedUserID format", zap.String("reportedUserID", reportedUserIDStr), zap.Error(err))
		return nil, status.Errorf(codes.InvalidArgument, "Invalid ReportedUserID format: %v", err)
	}

	_, err = h.reportService.CreateReport(ctx, reporterID, reportedUserID, reason)
	if err != nil {
		logger.Error("ReportUser handler: Error calling reportService.CreateReport", zap.Error(err))
		if st, ok := status.FromError(err); ok {
			return nil, status.Errorf(st.Code(), "Failed to create report: %v", st.Message())
		}
		if err.Error() == "cannot report yourself" {
			return nil, status.Errorf(codes.InvalidArgument, "Cannot report yourself")
		}
		return nil, status.Errorf(codes.Internal, "Failed to create report: %v", err)
	}

	logger.Info("ReportUser handler success", zap.String("reporterID", reporterIDStr), zap.String("reportedUserID", reportedUserIDStr))
	return &pb.ReportUserResponse{Success: true}, nil
}

// GetUsersSummary handles the gRPC request to get summaries for multiple users.
func (h *userHandler) GetUsersSummary(ctx context.Context, req *pb.GetUsersSummaryRequest) (*pb.GetUsersSummaryResponse, error) {
	logger := logging.GetLogger()
	userIDs := req.GetUserIds()
	logger.Debug("GetUsersSummary handler called", zap.Strings("userIDs", userIDs))

	if len(userIDs) == 0 {
		logger.Debug("GetUsersSummary handler: No user IDs provided, returning empty response.")
		return &pb.GetUsersSummaryResponse{Users: []*pb.UserSummary{}}, nil
	}

	// Validate UUIDs (optional but good practice)
	for _, id := range userIDs {
		if _, err := uuid.Parse(id); err != nil {
			logger.Error("Invalid UUID format in request", zap.String("userID", id), zap.Error(err))
			return nil, status.Errorf(codes.InvalidArgument, "invalid user ID format provided: %s", id)
		}
	}

	summaries, err := h.userService.GetUsersSummary(ctx, userIDs)
	if err != nil {
		logger.Error("GetUsersSummary handler: Error calling userService.GetUsersSummary", zap.Error(err), zap.Strings("userIDs", userIDs))
		// Error should already be a gRPC status error from the service layer
		return nil, err
	}

	// Convert DTOs to Protobuf messages
	pbSummaries := make([]*pb.UserSummary, len(summaries))
	for i, summary := range summaries {
		pbSummaries[i] = &pb.UserSummary{
			Id:              summary.ID.String(),
			Name:            summary.Name,
			Username:        summary.Username,
			ProfileImageUrl: summary.ProfileImageURL,
			IsVerified:      summary.IsVerified,
		}
	}

	logger.Debug("GetUsersSummary handler success", zap.Int("count", len(pbSummaries)), zap.Strings("userIDs", userIDs))
	return &pb.GetUsersSummaryResponse{Users: pbSummaries}, nil
}

// CheckUsersBlocked handles the gRPC request to check block status between two users.
func (h *userHandler) CheckUsersBlocked(ctx context.Context, req *pb.CheckUsersBlockedRequest) (*pb.CheckUsersBlockedResponse, error) {
	logger := logging.GetLogger()
	userID_a := req.GetUserIdA()
	userID_b := req.GetUserIdB()
	logger.Debug("CheckUsersBlocked handler called", zap.String("userID_a", userID_a), zap.String("userID_b", userID_b))

	if userID_a == "" || userID_b == "" {
		logger.Error("CheckUsersBlocked handler: Both user IDs are required")
		return nil, status.Errorf(codes.InvalidArgument, "both user_id_a and user_id_b are required")
	}

	aBlocksB, bBlocksA, err := h.userService.CheckUsersBlocked(ctx, userID_a, userID_b)
	if err != nil {
		logger.Error("CheckUsersBlocked handler: Error calling userService.CheckUsersBlocked", zap.Error(err), zap.String("userID_a", userID_a), zap.String("userID_b", userID_b))
		// Error should already be a gRPC status error from the service layer
		return nil, err
	}

	logger.Debug("CheckUsersBlocked handler success", zap.String("userID_a", userID_a), zap.String("userID_b", userID_b), zap.Bool("aBlocksB", aBlocksB), zap.Bool("bBlocksA", bBlocksA))
	return &pb.CheckUsersBlockedResponse{
		ABlocksB: aBlocksB,
		BBlocksA: bBlocksA,
	}, nil
}
