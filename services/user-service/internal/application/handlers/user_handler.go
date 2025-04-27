package handlers

import (
	"context"
	"time"

	pb "github.com/Acad600-TPA/WEB-PL-242/proto/user"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/services"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type userHandler struct {
	pb.UnimplementedUserServiceServer
	userService services.UserService
}

func NewUserHandler(userService services.UserService) *userHandler {
	return &userHandler{userService: userService}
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

func (s *userHandler) RegisterUser(ctx context.Context, req *pb.RegisterUserRequest) (*pb.RegisterUserResponse, error) {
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
	)
	if err != nil {
		return nil, err
	}

	pbUser := &pb.User{
		Id:              createdUser.ID.String(),
		Name:            createdUser.Name,
		Username:        createdUser.Username,
		Email:           createdUser.Email,
		PasswordHash:    createdUser.PasswordHash,
		Gender:          createdUser.Gender,
		ProfileImageUrl: createdUser.ProfileImage,
		BannerImageUrl:  createdUser.BannerImage,
	}
	if !createdUser.DateOfBirth.IsZero() {
		pbUser.DateOfBirth = timestamppb.New(createdUser.DateOfBirth)
	}
	return &pb.RegisterUserResponse{User: pbUser}, nil
}
