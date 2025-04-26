package handlers

import (
	"context"
	"errors"

	pb "github.com/Acad600-TPA/WEB-PL-242/proto/user"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/contracts"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type UserServer struct {
	pb.UnimplementedUserServiceServer
	Repo contracts.UserRepository
}

func NewUserServer(repo contracts.UserRepository) *UserServer {
	return &UserServer{Repo: repo}
}

func (s *UserServer) FindUserByUsername(ctx context.Context, req *pb.FindUserByUsernameRequest) (*pb.FindUserByUsernameResponse, error) {
	if req.Username == "" {
		return nil, status.Errorf(codes.InvalidArgument, "User ID cannot be empty")
	}

	userModel, err := s.Repo.FindUserByUsername(req.Username)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, status.Errorf(codes.NotFound, "User with username %s not found", req.Username)
		}

		return nil, status.Errorf(codes.Internal, "Failed to retrieve user due to an internal error")
	}

	pbUser := &pb.User{
		Id:       userModel.ID.String(),
		Username: userModel.Username,
		Password: userModel.Password,
	}

	return &pb.FindUserByUsernameResponse{User: pbUser}, nil
}
