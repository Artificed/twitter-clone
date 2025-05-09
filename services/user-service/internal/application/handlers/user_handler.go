package handlers

import (
	"context"
	"fmt"
	"log"
	"time"

	pbquestion "github.com/Acad600-TPA/WEB-PL-242/proto/security_question"
	pb "github.com/Acad600-TPA/WEB-PL-242/proto/user"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/models"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/services"
	logging "github.com/Acad600-TPA/WEB-PL-242/services/user-service/pkg/logging"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type userHandler struct {
	pb.UnimplementedUserServiceServer
	pbquestion.UnimplementedSecurityQuestionServiceServer
	userService             services.UserService
	securityQuestionService services.SecurityQuestionService
	userFollowService       services.UserFollowService
	blockService            services.BlockService
	reportService           services.ReportService
	premiumRequestService   services.PremiumRequestService
}

func NewUserHandler(
	securityQuestionService services.SecurityQuestionService,
	userService services.UserService,
	userFollowService services.UserFollowService,
	blockService services.BlockService,
	reportService services.ReportService,
	premiumRequestService services.PremiumRequestService,
) *userHandler {
	return &userHandler{
		securityQuestionService: securityQuestionService,
		userService:             userService,
		userFollowService:       userFollowService,
		blockService:            blockService,
		reportService:           reportService,
		premiumRequestService:   premiumRequestService,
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
		DisplayFontSize:        user.DisplayFontSize,
		DisplayFontColor:       user.DisplayFontColor,
		NotifyOnLike:           user.NotifyOnLike,
		NotifyOnRepost:         user.NotifyOnRepost,
		NotifyOnFollow:         user.NotifyOnFollow,
		NotifyOnMention:        user.NotifyOnMention,
		NotifyOnCommunity:      user.NotifyOnCommunity,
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
		IsPrivate:              user.IsPrivate,
		DisplayFontSize:        user.DisplayFontSize,
		DisplayFontColor:       user.DisplayFontColor,
		NotifyOnLike:           user.NotifyOnLike,
		NotifyOnRepost:         user.NotifyOnRepost,
		NotifyOnFollow:         user.NotifyOnFollow,
		NotifyOnMention:        user.NotifyOnMention,
		NotifyOnCommunity:      user.NotifyOnCommunity,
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

func (s *userHandler) GetAllUsers(ctx context.Context, req *pb.GetAllUsersRequest) (*pb.GetUsersSummaryResponse, error) {
	logger := logging.GetLogger()
	logger.Debug("GetAllUsers handler called")
	users, err := s.userService.GetAllUsers()
	if err != nil {
		logger.Error("GetAllUsers handler error", zap.Error(err))
		return nil, err
	}

	var pbUsers []*pb.UserSummary
	for _, user := range users {
		pbUser := &pb.UserSummary{
			Id:              user.ID.String(),
			Name:            user.Name,
			Username:        user.Username,
			ProfileImageUrl: user.ProfileImage,
			IsVerified:      user.IsVerified,
		}
		pbUsers = append(pbUsers, pbUser)
	}

	logger.Debug("GetAllUsers handler success", zap.Int("userCount", len(users)))
	return &pb.GetUsersSummaryResponse{Users: pbUsers}, nil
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

func (h *userHandler) UpdateUserPinnedItem(ctx context.Context, req *pb.UpdateUserPinnedItemRequest) (*pb.UpdateUserPinnedItemResponse, error) {
	if req.UserId == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}

	err := h.userService.UpdateUserPinnedItem(ctx, req.UserId, req.ItemId)
	if err != nil {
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

	isNowBlocking, err := h.blockService.ToggleBlock(ctx, blockerID, blockedUserID)
	if err != nil {
		logger.Error("ToggleBlock handler: Error calling blockService.ToggleBlock", zap.Error(err))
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

func (h *userHandler) GetUsersSummary(ctx context.Context, req *pb.GetUsersSummaryRequest) (*pb.GetUsersSummaryResponse, error) {
	logger := logging.GetLogger()
	userIDs := req.GetUserIds()
	logger.Debug("GetUsersSummary handler called", zap.Strings("userIDs", userIDs))

	if len(userIDs) == 0 {
		logger.Debug("GetUsersSummary handler: No user IDs provided, returning empty response.")
		return &pb.GetUsersSummaryResponse{Users: []*pb.UserSummary{}}, nil
	}

	for _, id := range userIDs {
		if _, err := uuid.Parse(id); err != nil {
			logger.Error("Invalid UUID format in request", zap.String("userID", id), zap.Error(err))
			return nil, status.Errorf(codes.InvalidArgument, "invalid user ID format provided: %s", id)
		}
	}

	summaries, err := h.userService.GetUsersSummary(ctx, userIDs)
	if err != nil {
		logger.Error("GetUsersSummary handler: Error calling userService.GetUsersSummary", zap.Error(err), zap.Strings("userIDs", userIDs))
		return nil, err
	}

	pbSummaries := make([]*pb.UserSummary, len(summaries))
	for i, summary := range summaries {
		pbSummaries[i] = &pb.UserSummary{
			Id:              summary.ID.String(),
			Name:            summary.Name,
			Username:        summary.Username,
			Email:           summary.Email,
			ProfileImageUrl: summary.ProfileImageURL,
			IsVerified:      summary.IsVerified,
		}
	}

	logger.Debug("GetUsersSummary handler success", zap.Int("count", len(pbSummaries)), zap.Strings("userIDs", userIDs))
	return &pb.GetUsersSummaryResponse{Users: pbSummaries}, nil
}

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
		return nil, err
	}

	logger.Debug("CheckUsersBlocked handler success", zap.String("userID_a", userID_a), zap.String("userID_b", userID_b), zap.Bool("aBlocksB", aBlocksB), zap.Bool("bBlocksA", bBlocksA))
	return &pb.CheckUsersBlockedResponse{
		ABlocksB: aBlocksB,
		BBlocksA: bBlocksA,
	}, nil
}

func (h *userHandler) GetUserSettings(ctx context.Context, req *pb.GetUserSettingsRequest) (*pb.GetUserSettingsResponse, error) {
	logger := logging.GetLogger()
	userID := req.GetUserId()
	logger.Debug("GetUserSettings handler called", zap.String("userID", userID))

	if userID == "" {
		return nil, status.Errorf(codes.InvalidArgument, "User ID cannot be empty")
	}

	settings, err := h.userService.GetUserSettings(ctx, userID)
	if err != nil {
		logger.Error("Error getting user settings from service", zap.Error(err), zap.String("userID", userID))
		return nil, err
	}

	pbSettings := &pb.UserSettings{
		UserId:            userID,
		IsPrivate:         settings.IsPrivate,
		IsActive:          settings.IsActive,
		DisplayFontSize:   settings.DisplayFontSize,
		DisplayFontColor:  settings.DisplayFontColor,
		NotifyOnLike:      settings.NotifyOnLike,
		NotifyOnRepost:    settings.NotifyOnRepost,
		NotifyOnFollow:    settings.NotifyOnFollow,
		NotifyOnMention:   settings.NotifyOnMention,
		NotifyOnCommunity: settings.NotifyOnCommunity,
	}

	return &pb.GetUserSettingsResponse{Settings: pbSettings}, nil
}

func (h *userHandler) toggleHandlerHelper(
	ctx context.Context,
	userID string,
	handlerName string,
	serviceCall func(context.Context, string) (bool, error),
) (bool, error) {
	logger := logging.GetLogger()
	if userID == "" {
		return false, status.Errorf(codes.InvalidArgument, "User ID cannot be empty")
	}
	logger.Debug(handlerName+" handler called", zap.String("userID", userID))

	newState, err := serviceCall(ctx, userID)
	if err != nil {
		logger.Error("Error in "+handlerName+" service call", zap.String("userID", userID), zap.Error(err))
		return false, err
	}

	logger.Info(handlerName+" handler success", zap.String("userID", userID), zap.Bool("newState", newState))
	return newState, nil
}

func (h *userHandler) ToggleNotifyOnLike(ctx context.Context, req *pb.ToggleNotifyOnLikeRequest) (*pb.ToggleNotifyOnLikeResponse, error) {
	newState, err := h.toggleHandlerHelper(ctx, req.GetUserId(), "ToggleNotifyOnLike", h.userService.ToggleNotifyOnLike)
	if err != nil {
		return nil, err
	}
	return &pb.ToggleNotifyOnLikeResponse{IsEnabled: newState}, nil
}

func (h *userHandler) ToggleNotifyOnRepost(ctx context.Context, req *pb.ToggleNotifyOnRepostRequest) (*pb.ToggleNotifyOnRepostResponse, error) {
	newState, err := h.toggleHandlerHelper(ctx, req.GetUserId(), "ToggleNotifyOnRepost", h.userService.ToggleNotifyOnRepost)
	if err != nil {
		return nil, err
	}
	return &pb.ToggleNotifyOnRepostResponse{IsEnabled: newState}, nil
}

func (h *userHandler) ToggleNotifyOnFollow(ctx context.Context, req *pb.ToggleNotifyOnFollowRequest) (*pb.ToggleNotifyOnFollowResponse, error) {
	newState, err := h.toggleHandlerHelper(ctx, req.GetUserId(), "ToggleNotifyOnFollow", h.userService.ToggleNotifyOnFollow)
	if err != nil {
		return nil, err
	}
	return &pb.ToggleNotifyOnFollowResponse{IsEnabled: newState}, nil
}

func (h *userHandler) ToggleNotifyOnMention(ctx context.Context, req *pb.ToggleNotifyOnMentionRequest) (*pb.ToggleNotifyOnMentionResponse, error) {
	newState, err := h.toggleHandlerHelper(ctx, req.GetUserId(), "ToggleNotifyOnMention", h.userService.ToggleNotifyOnMention)
	if err != nil {
		return nil, err
	}
	return &pb.ToggleNotifyOnMentionResponse{IsEnabled: newState}, nil
}

func (h *userHandler) ToggleNotifyOnCommunity(ctx context.Context, req *pb.ToggleNotifyOnCommunityRequest) (*pb.ToggleNotifyOnCommunityResponse, error) {
	newState, err := h.toggleHandlerHelper(ctx, req.GetUserId(), "ToggleNotifyOnCommunity", h.userService.ToggleNotifyOnCommunity)
	if err != nil {
		return nil, err
	}
	return &pb.ToggleNotifyOnCommunityResponse{IsEnabled: newState}, nil
}

// --- Other Toggle Handlers ---

func (h *userHandler) ToggleAccountActivation(ctx context.Context, req *pb.ToggleAccountActivationRequest) (*pb.ToggleAccountActivationResponse, error) {
	newState, err := h.toggleHandlerHelper(ctx, req.GetUserId(), "ToggleAccountActivation", h.userService.ToggleAccountActivation)
	if err != nil {
		return nil, err
	}
	return &pb.ToggleAccountActivationResponse{IsActive: newState}, nil
}

func (h *userHandler) ToggleAccountPrivacy(ctx context.Context, req *pb.ToggleAccountPrivacyRequest) (*pb.ToggleAccountPrivacyResponse, error) {
	newState, err := h.toggleHandlerHelper(ctx, req.GetUserId(), "ToggleAccountPrivacy", h.userService.ToggleAccountPrivacy)
	if err != nil {
		return nil, err
	}
	return &pb.ToggleAccountPrivacyResponse{IsPrivate: newState}, nil
}

// --- Premium Request Handlers ---

func (h *userHandler) CreatePremiumRequest(ctx context.Context, req *pb.CreatePremiumRequestRequest) (*pb.CreatePremiumRequestResponse, error) {
	logger := logging.GetLogger().Named("CreatePremiumRequestHandler")
	logger.Debug("Handler called", zap.String("userID", req.GetUserId()))

	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		logger.Error("Invalid UserID format", zap.String("userID", req.GetUserId()), zap.Error(err))
		return nil, status.Errorf(codes.InvalidArgument, "Invalid UserID format: %v", err)
	}

	if req.GetIdentityCardNumber() == 0 {
		logger.Error("Identity card number is required")
		return nil, status.Errorf(codes.InvalidArgument, "Identity card number is required")
	}
	if req.GetReason() == "" {
		logger.Error("Reason is required")
		return nil, status.Errorf(codes.InvalidArgument, "Reason is required")
	}
	if req.GetFaceImageUrl() == "" {
		logger.Error("Face image URL is required")
		return nil, status.Errorf(codes.InvalidArgument, "Face image URL is required")
	}

	createdReq, err := h.premiumRequestService.CreatePremiumRequest(
		ctx,
		userID,
		int(req.GetIdentityCardNumber()),
		req.GetReason(),
		req.GetFaceImageUrl(),
	)

	if err != nil {
		logger.Error("Failed to create premium request via service", zap.Error(err))
		if err.Error() == "user already has a Pending premium request" || err.Error() == "user already has a Approved premium request" {
			return nil, status.Errorf(codes.AlreadyExists, "%s", err.Error()) // Replaced err.Error() with %s format specifier
		}
		return nil, status.Errorf(codes.Internal, "Failed to create premium request: %v", err)
	}

	pbPremiumRequest := &pb.PremiumRequestInfo{
		Id:                 createdReq.ID.String(),
		UserId:             createdReq.UserID.String(),
		IdentityCardNumber: int32(createdReq.IdentityCardNumber),
		Reason:             createdReq.Reason,
		FaceImageUrl:       createdReq.FaceImageURL,
		Status:             string(createdReq.Status),
		CreatedAt:          timestamppb.New(createdReq.CreatedAt),
		UpdatedAt:          timestamppb.New(createdReq.UpdatedAt),
	}

	if createdReq.ApproveAt != nil {
		pbPremiumRequest.ApproveAt = timestamppb.New(*createdReq.ApproveAt)
	}

	logger.Info("Premium request created successfully", zap.String("requestID", createdReq.ID.String()))
	return &pb.CreatePremiumRequestResponse{PremiumRequest: pbPremiumRequest}, nil
}

func (h *userHandler) GetBlockedUserSummaries(ctx context.Context, req *pb.GetBlockedUserSummariesRequest) (*pb.GetBlockedUserSummariesResponse, error) {
	logger := logging.GetLogger()
	userID := req.GetUserId()
	logger.Debug("GetBlockedUserSummaries handler called", zap.String("userID", userID))

	if userID == "" {
		logger.Error("GetBlockedUserSummaries handler: UserID is required")
		return nil, status.Errorf(codes.InvalidArgument, "UserID is required")
	}

	summaries, err := h.userService.GetBlockedUserSummaries(ctx, userID)
	if err != nil {
		logger.Error("GetBlockedUserSummaries handler: Error calling userService.GetBlockedUserSummaries", zap.Error(err), zap.String("userID", userID))
		return nil, err
	}

	pbSummaries := make([]*pb.UserSummary, len(summaries))
	for i, summary := range summaries {
		pbSummaries[i] = &pb.UserSummary{
			Id:              summary.ID.String(),
			Name:            summary.Name,
			Username:        summary.Username,
			Email:           summary.Email,
			ProfileImageUrl: summary.ProfileImageURL,
			IsVerified:      summary.IsVerified,
		}
	}

	logger.Debug("GetBlockedUserSummaries handler success", zap.Int("count", len(pbSummaries)), zap.String("userID", userID))
	return &pb.GetBlockedUserSummariesResponse{BlockedUsers: pbSummaries}, nil
}

func (s *userHandler) GetSecurityQuestionByUserID(ctx context.Context, req *pbquestion.GetSecurityQuestionByUserIdRequest) (*pbquestion.GetSecurityQuestionByUserIdResponse, error) {
	logger := logging.GetLogger()
	logger.Debug("GetSecurityQuestionByUserID handler called", zap.String("userID", req.UserId))

	if req.UserId == "" {
		logger.Error("UserID is required")
		return nil, status.Errorf(codes.InvalidArgument, "UserID is required")
	}

	sq, err := s.securityQuestionService.GetSecurityQuestionByUserID(req.UserId)
	if err != nil {
		logger.Error("Error getting security question from service", zap.Error(err), zap.String("userID", req.UserId))
		return nil, err
	}

	if sq == nil {
		logger.Warn("Security question not found for user", zap.String("userID", req.UserId))
		return nil, status.Errorf(codes.NotFound, "Security question not found for user ID: %s", req.UserId)
	}

	pbSQ := &pbquestion.SecurityQuestion{
		Id:        sq.ID,
		UserId:    sq.UserID,
		Question:  sq.Question,
		Answer:    sq.Answer,
		CreatedAt: timestamppb.New(sq.CreatedAt),
		UpdatedAt: timestamppb.New(sq.UpdatedAt),
	}

	logger.Info("Successfully retrieved security question", zap.String("userID", req.UserId), zap.String("securityQuestionID", pbSQ.Id))
	return &pbquestion.GetSecurityQuestionByUserIdResponse{SecurityQuestion: pbSQ}, nil
}

func (h *userHandler) UpdatePassword(ctx context.Context, req *pb.UpdatePasswordRequest) (*pb.UpdatePasswordResponse, error) {
	logger := logging.GetLogger().Named("UpdatePasswordHandler")
	logger.Debug("Handler called", zap.String("email", req.GetEmail()))

	email := req.GetEmail()
	newPassword := req.GetNewPassword()

	if email == "" {
		logger.Error("Email is required")
		return nil, status.Errorf(codes.InvalidArgument, "Email is required")
	}
	if newPassword == "" {
		logger.Error("New password is required")
		return nil, status.Errorf(codes.InvalidArgument, "New password is required")
	}

	err := h.userService.UpdatePassword(ctx, email, newPassword)
	if err != nil {
		logger.Error("Failed to update password via service", zap.String("email", email), zap.Error(err))
		if st, ok := status.FromError(err); ok {
			return &pb.UpdatePasswordResponse{Success: false, Message: st.Message()}, st.Err()
		}
		return &pb.UpdatePasswordResponse{Success: false, Message: "Failed to update password due to an internal error"}, status.Errorf(codes.Internal, "Failed to update password: %v", err)
	}

	logger.Info("Password updated successfully for email", zap.String("email", email))
	return &pb.UpdatePasswordResponse{Success: true, Message: "Password updated successfully"}, nil
}

func (h *userHandler) GetUserFollowerCount(ctx context.Context, req *pb.GetUserFollowerCountRequest) (*pb.GetUserFollowerCountResponse, error) {
	logger := logging.GetLogger()
	logger.Debug("GetUserFollowerCount handler called", zap.String("userID", req.GetUserId()))

	if req.GetUserId() == "" {
		logger.Error("GetUserFollowerCount handler: UserID is required")
		return nil, status.Errorf(codes.InvalidArgument, "UserID is required")
	}

	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		logger.Error("GetUserFollowerCount handler: Invalid UserID format", zap.String("userID", req.GetUserId()), zap.Error(err))
		return nil, status.Errorf(codes.InvalidArgument, "Invalid UserID format: %v", err)
	}

	followerCount, err := h.userService.GetFollowerCount(ctx, userID)
	if err != nil {
		logger.Error("GetUserFollowerCount handler: Error calling userService.GetFollowerCount", zap.Error(err))
		return nil, status.Errorf(codes.Internal, "Failed to get follower count: %v", err)
	}

	logger.Info("GetUserFollowerCount handler success", zap.String("userID", req.GetUserId()), zap.Int64("followerCount", followerCount))
	return &pb.GetUserFollowerCountResponse{FollowerCount: int32(followerCount)}, nil
}

func (h *userHandler) GetAllUserDetails(ctx context.Context, req *pb.GetAllUserDetailsRequest) (*pb.GetAllUserDetailsResponse, error) {
	logger := logging.GetLogger().Named("GetAllUserDetailsHandler")
	logger.Debug("Handler called")

	details, err := h.userService.GetAllUserDetails(ctx)
	if err != nil {
		logger.Error("Failed to get all user details via service", zap.Error(err))
		return nil, err
	}

	pbUserDetails := make([]*pb.UserDetails, len(details))
	for i, d := range details {
		pbUserDetails[i] = &pb.UserDetails{
			Id:                     d.ID.String(),
			Name:                   d.Name,
			Username:               d.Username,
			Email:                  d.Email,
			ProfileImageUrl:        d.ProfileImageURL,
			IsVerified:             d.IsVerified,
			IsBanned:               d.IsBanned,
			SubscribedToNewsletter: d.SubscribedToNewsletter,
		}
	}

	logger.Info("Successfully retrieved all user details", zap.Int("count", len(pbUserDetails)))
	return &pb.GetAllUserDetailsResponse{UserDetails: pbUserDetails}, nil
}

func (h *userHandler) UpdateUserBan(ctx context.Context, req *pb.UpdateUserBanRequest) (*pb.UpdateUserBanResponse, error) {
	logger := logging.GetLogger().Named("UpdateUserBanHandler")
	userID := req.GetId()
	isBanned := req.GetIsBanned()

	logger.Debug("Handler called", zap.String("userID", userID), zap.Bool("isBanned", isBanned))

	if userID == "" {
		logger.Error("UserID is required")
		return nil, status.Errorf(codes.InvalidArgument, "UserID is required")
	}

	err := h.userService.UpdateUserBanStatus(ctx, userID, isBanned)
	if err != nil {
		logger.Error("Failed to update user ban status via service", zap.String("userID", userID), zap.Bool("isBanned", isBanned), zap.Error(err))
		return &pb.UpdateUserBanResponse{Success: false, Message: err.Error()}, err
	}

	message := "User ban status updated successfully."
	if isBanned {
		message = fmt.Sprintf("User %s has been banned.", userID)
	} else {
		message = fmt.Sprintf("User %s has been unbanned.", userID)
	}

	logger.Info("User ban status updated successfully", zap.String("userID", userID), zap.Bool("isBanned", isBanned))
	return &pb.UpdateUserBanResponse{Success: true, Message: message}, nil
}

func (h *userHandler) ApprovePremiumRequest(ctx context.Context, req *pb.ApprovePremiumRequestRequest) (*pb.ApprovePremiumRequestResponse, error) {
	logger := logging.GetLogger().Named("ApprovePremiumRequestHandler")
	logger.Info("ApprovePremiumRequest handler called", zap.String("requestID", req.Id))

	requestID, err := uuid.Parse(req.Id)
	if err != nil {
		logger.Error("Failed to parse request ID", zap.String("requestID", req.Id), zap.Error(err))
		return nil, status.Error(codes.InvalidArgument, "Invalid premium request ID format")
	}

	updatedReq, err := h.premiumRequestService.ApprovePremiumRequest(ctx, requestID)
	if err != nil {
		logger.Error("Failed to approve premium request", zap.String("requestID", req.Id), zap.Error(err))
		return nil, status.Error(codes.Internal, fmt.Sprintf("Failed to approve premium request: %v", err))
	}

	pbPremiumRequest := &pb.PremiumRequestInfo{
		Id:                 updatedReq.ID.String(),
		UserId:             updatedReq.UserID.String(),
		IdentityCardNumber: int32(updatedReq.IdentityCardNumber),
		Reason:             updatedReq.Reason,
		FaceImageUrl:       updatedReq.FaceImageURL,
		Status:             string(updatedReq.Status),
		CreatedAt:          timestamppb.New(updatedReq.CreatedAt),
	}

	if updatedReq.ApproveAt != nil {
		pbPremiumRequest.ApproveAt = timestamppb.New(*updatedReq.ApproveAt)
	}

	logger.Info("Premium request approved successfully", zap.String("requestID", req.Id))
	return &pb.ApprovePremiumRequestResponse{PremiumRequest: pbPremiumRequest}, nil
}

func (h *userHandler) RejectPremiumRequest(ctx context.Context, req *pb.RejectPremiumRequestRequest) (*pb.RejectPremiumRequestResponse, error) {
	logger := logging.GetLogger().Named("RejectPremiumRequestHandler")
	logger.Info("RejectPremiumRequest handler called", zap.String("requestID", req.Id))

	requestID, err := uuid.Parse(req.Id)
	if err != nil {
		logger.Error("Failed to parse request ID", zap.String("requestID", req.Id), zap.Error(err))
		return nil, status.Error(codes.InvalidArgument, "Invalid premium request ID format")
	}

	updatedReq, err := h.premiumRequestService.RejectPremiumRequest(ctx, requestID)
	if err != nil {
		logger.Error("Failed to reject premium request", zap.String("requestID", req.Id), zap.Error(err))
		return nil, status.Error(codes.Internal, fmt.Sprintf("Failed to reject premium request: %v", err))
	}

	pbPremiumRequest := &pb.PremiumRequestInfo{
		Id:                 updatedReq.ID.String(),
		UserId:             updatedReq.UserID.String(),
		IdentityCardNumber: int32(updatedReq.IdentityCardNumber),
		Reason:             updatedReq.Reason,
		FaceImageUrl:       updatedReq.FaceImageURL,
		Status:             string(updatedReq.Status),
		CreatedAt:          timestamppb.New(updatedReq.CreatedAt),
	}

	if updatedReq.ApproveAt != nil {
		pbPremiumRequest.ApproveAt = timestamppb.New(*updatedReq.ApproveAt)
	}

	logger.Info("Premium request rejected successfully", zap.String("requestID", req.Id))
	return &pb.RejectPremiumRequestResponse{PremiumRequest: pbPremiumRequest}, nil
}

func (h *userHandler) GetAllPremiumRequests(ctx context.Context, req *pb.GetAllPremiumRequestsRequest) (*pb.GetPremiumRequestsResponse, error) {
	logger := logging.GetLogger().Named("GetAllPremiumRequestsHandler")
	logger.Info("GetAllPremiumRequests handler called")

	premiumRequests, err := h.premiumRequestService.GetAllPremiumRequests(ctx)
	if err != nil {
		logger.Error("Failed to get all premium requests", zap.Error(err))
		return nil, status.Error(codes.Internal, fmt.Sprintf("Failed to get all premium requests: %v", err))
	}

	pbPremiumRequests := make([]*pb.PremiumRequestInfo, 0, len(premiumRequests))
	for _, pr := range premiumRequests {
		pbPremiumRequest := &pb.PremiumRequestInfo{
			Id:                 pr.ID.String(),
			UserId:             pr.UserID.String(),
			IdentityCardNumber: int32(pr.IdentityCardNumber),
			Reason:             pr.Reason,
			FaceImageUrl:       pr.FaceImageURL,
			Status:             string(pr.Status),
			CreatedAt:          timestamppb.New(pr.CreatedAt),
		}

		if pr.ApproveAt != nil {
			pbPremiumRequest.ApproveAt = timestamppb.New(*pr.ApproveAt)
		}

		pbPremiumRequests = append(pbPremiumRequests, pbPremiumRequest)
	}

	logger.Info("Returning all premium requests", zap.Int("count", len(pbPremiumRequests)))
	return &pb.GetPremiumRequestsResponse{
		PremiumRequests: pbPremiumRequests,
	}, nil
}

func (h *userHandler) GetPremiumRequestsByStatus(ctx context.Context, req *pb.GetPremiumRequestsByStatusRequest) (*pb.GetPremiumRequestsResponse, error) {
	logger := logging.GetLogger().Named("GetPremiumRequestsByStatusHandler")
	logger.Info("GetPremiumRequestsByStatus handler called", zap.String("status", req.Status))

	statusEnum := models.PremiumRequestStatus(req.Status)
	premiumRequests, err := h.premiumRequestService.GetPremiumRequestsByStatus(ctx, statusEnum)
	if err != nil {
		logger.Error("Failed to get premium requests by status", zap.String("status", req.Status), zap.Error(err))
		return nil, status.Error(codes.Internal, fmt.Sprintf("Failed to get premium requests: %v", err))
	}

	pbPremiumRequests := make([]*pb.PremiumRequestInfo, 0, len(premiumRequests))
	for _, pr := range premiumRequests {
		pbPremiumRequest := &pb.PremiumRequestInfo{
			Id:                 pr.ID.String(),
			UserId:             pr.UserID.String(),
			IdentityCardNumber: int32(pr.IdentityCardNumber),
			Reason:             pr.Reason,
			FaceImageUrl:       pr.FaceImageURL,
			Status:             string(pr.Status),
			CreatedAt:          timestamppb.New(pr.CreatedAt),
		}

		if pr.ApproveAt != nil {
			pbPremiumRequest.ApproveAt = timestamppb.New(*pr.ApproveAt)
		}

		pbPremiumRequests = append(pbPremiumRequests, pbPremiumRequest)
	}

	logger.Info("Returning premium requests by status", zap.String("status", req.Status), zap.Int("count", len(pbPremiumRequests)))
	return &pb.GetPremiumRequestsResponse{
		PremiumRequests: pbPremiumRequests,
	}, nil
}
