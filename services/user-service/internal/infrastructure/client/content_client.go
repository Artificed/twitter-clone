package client

// import (
// 	"errors"

// 	contentProto "github.com/Acad600-TPA/WEB-PL-242/proto/content"
// 	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/config"
// 	"google.golang.org/grpc"
// 	"google.golang.org/grpc/credentials/insecure"
// )

// func NewContentServiceClient() (contentProto.ContentServiceClient, *grpc.ClientConn, error) {
// 	conf := config.GetInstance()

// 	addr := conf.ContentServiceAddress
// 	if addr == "" {
// 		return nil, nil, errors.New("content service address not configured")
// 	}

// 	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
// 	if err != nil {
// 		return nil, nil, err
// 	}

// 	client := contentProto.NewContentServiceClient(conn)
// 	return client, conn, nil
// }
