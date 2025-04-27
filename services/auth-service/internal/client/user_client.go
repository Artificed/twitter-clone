package client

import (
	pb "github.com/Acad600-TPA/WEB-PL-242/proto/user"
	"github.com/Acad600-TPA/WEB-PL-242/services/auth-service/config"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func NewUserServiceClient() (pb.UserServiceClient, *grpc.ClientConn, error) {
	conf := config.GetInstance()

	// Use the service name from docker-compose instead of localhost
	addr := conf.UserServiceAddress
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, nil, err
	}
	client := pb.NewUserServiceClient(conn)
	return client, conn, nil
}
