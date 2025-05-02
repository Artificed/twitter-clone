package handlers

import (
	"context"
	"log"
	"time"

	pb "github.com/Acad600-TPA/WEB-PL-242/proto/user"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/services"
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
	user, err := s.userService.FindUserByUsername(req.Username)
	if err != nil {
		return nil, err
	}

	pbUser := &pb.User{
		Id:           user.ID.String(),
		Username:     user.Username,
		PasswordHash: user.PasswordHash,
		IsVerified:   user.IsVerified,
	}

	return &pb.FindUserByUsernameResponse{User: pbUser}, nil
}

func (s *userHandler) FindUserById(ctx context.Context, req *pb.FindUserByIdRequest) (*pb.FindUserByIdResponse, error) {
	user, err := s.userService.FindUserById(req.Id)
	if err != nil {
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

	return &pb.FindUserByIdResponse{User: pbUser}, nil
}

func (s *userHandler) FindUserByEmail(ctx context.Context, req *pb.FindUserByEmailRequest) (*pb.FindUserByEmailResponse, error) {
	user, err := s.userService.FindUserByEmail(req.Email)
	if err != nil {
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

	return &pb.FindUserByEmailResponse{User: pbUser}, nil
}

func (s *userHandler) RegisterUser(ctx context.Context, req *pb.RegisterUserRequest) (*pb.RegisterUserResponse, error) {
	log.Printf("[DEBUG] gRPC RegisterUser called with: username=%s, email=%s", req.Username, req.Email)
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
		log.Printf("[DEBUG] gRPC RegisterUser: userService.RegisterUser error: %v", err)
		return nil, err
	}

	log.Printf("[DEBUG] gRPC RegisterUser: createdUser: %+v", createdUser)
	log.Println(len(req.SecurityQuestionData))

	for _, data := range req.SecurityQuestionData {
		log.Printf("[DEBUG] Creating security question for userID=%s: Q=%s", createdUser.ID.String(), data.Question)
		_, err := s.securityQuestionService.CreateSecurityQuestion(
			createdUser.ID.String(),
			data.Question,
			data.Answer,
		)
		if err != nil {
			log.Printf("[DEBUG] Error creating security question: %v", err)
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
	return &pb.RegisterUserResponse{User: pbUser}, nil
}

func (s *userHandler) GetAllUsers(ctx context.Context, req *pb.GetAllUsersRequest) (*pb.GetAllUsersResponse, error) {
	users, err := s.userService.GetAllUsers()
	if err != nil {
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

	return &pb.GetAllUsersResponse{Users: pbUsers}, nil
}

func (h *userHandler) GetSuggestedUsers(ctx context.Context, req *pb.GetSuggestedUsersRequest) (*pb.GetSuggestedUsersResponse, error) {
	limit := int(req.Limit)
	if limit <= 0 {
		limit = 3
	}

	log.Printf("[DEBUG] GetSuggestedUsers handler: Request limit = %d", limit)

	suggestedUserDtos, err := h.userFollowService.GetTopUsersByFollowerCount(limit)
	if err != nil {
		log.Printf("[ERROR] GetSuggestedUsers handler: Error from userFollowService.GetTopUsersByFollowerCount: %v", err)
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

	log.Printf("[DEBUG] GetSuggestedUsers handler: Final response being sent = %+v", response)

	return response, nil
}
