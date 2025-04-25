package handlers

import (
	"context"
	"fmt"

	pb "github.com/Acad600-TPA/WEB-PL-242/pkg/proto/user"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/contracts"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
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
		fmt.Printf("Error fetching user %s: %v\n", req.Username, err)
		return nil, status.Errorf(codes.Internal, "Failed to retrieve user: %v", err)
	}

	if userModel == nil {
		return nil, status.Errorf(codes.NotFound, "User with name %s not found", req.Username)
	}

	pbUser := &pb.User{
		Id:       userModel.ID.String(),
		Username: userModel.Username,
		Password: userModel.Password,
	}

	return &pb.FindUserByUsernameResponse{User: pbUser}, nil
}
