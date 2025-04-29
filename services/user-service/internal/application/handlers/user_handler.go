package handlers

import (
	"context"
	"log"
	"time"

	pb "github.com/Acad600-TPA/WEB-PL-242/proto/user"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/services"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type userHandler struct {
	pb.UnimplementedUserServiceServer
	userService             services.UserService
	securityQuestionService services.SecurityQuestionService
}

func NewUserHandler(securityQuestionService services.SecurityQuestionService, userService services.UserService) *userHandler {
	return &userHandler{
		securityQuestionService: securityQuestionService,
		userService:             userService,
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
	}

	return &pb.FindUserByUsernameResponse{User: pbUser}, nil
}

func (s *userHandler) FindUserById(ctx context.Context, req *pb.FindUserByIdRequest) (*pb.FindUserByIdResponse, error) {
	user, err := s.userService.FindUserById(req.Id)
	if err != nil {
		return nil, err
	}

	pbUser := &pb.User{
		Id:           user.ID.String(),
		Username:     user.Username,
		PasswordHash: user.PasswordHash,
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
