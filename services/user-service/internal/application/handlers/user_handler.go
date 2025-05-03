package handlers

import (
	"context"
	"time"

	pb "github.com/Acad600-TPA/WEB-PL-242/proto/user"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/services"
	logging "github.com/Acad600-TPA/WEB-PL-242/services/user-service/pkg/logging" 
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
}

func NewUserHandler(securityQuestionService services.SecurityQuestionService, userService services.UserService, userFollowService services.UserFollowService) *userHandler {
	return &userHandler{
		securityQuestionService: securityQuestionService,
		userService:             userService,
		userFollowService:       userFollowService,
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
