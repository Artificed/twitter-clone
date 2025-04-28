package client

import (
	pb "github.com/Acad600-TPA/WEB-PL-242/proto/auth"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/config"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func NewAuthServiceClient() (pb.AuthServiceClient, *grpc.ClientConn, error) {
	conf := config.GetInstance()

	addr := conf.AuthServiceAddress
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, nil, err
	}
	client := pb.NewAuthServiceClient(conn)
	return client, conn, nil
}
