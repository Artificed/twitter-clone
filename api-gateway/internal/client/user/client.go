package user

import (
	"context"

	pb "github.com/Acad600-TPA/WEB-PL-242/pkg/proto/user"
)

type Client interface {
	FindUserByUsername(ctx context.Context, req *pb.FindUserByUsernameRequest) (*pb.User, error)
}
