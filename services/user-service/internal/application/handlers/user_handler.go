package handlers

import (
	"context"

	pb "github.com/Acad600-TPA/WEB-PL-242/proto/user"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/services"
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
		Id:       user.ID.String(),
		Username: user.Username,
		Password: user.Password,
	}

	return &pb.FindUserByUsernameResponse{User: pbUser}, nil
}
