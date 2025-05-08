package client

import (
	pb "github.com/Acad600-TPA/WEB-PL-242/proto/community"
	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/config"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func NewCommunityServiceClient() (pb.CommunityServiceClient, *grpc.ClientConn, error) {
	conf := config.GetInstance()

	addr := conf.CommunityServiceAddress
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, nil, err
	}
	client := pb.NewCommunityServiceClient(conn)
	return client, conn, nil
}
