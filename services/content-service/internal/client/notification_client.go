package client

import (
	"context"
	"log"
	"time"

	pb "github.com/Acad600-TPA/WEB-PL-242/proto/chat"
	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/config"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func NewNotificationClient() (pb.ChatServiceClient, *grpc.ClientConn, error) {
	conf := config.GetInstance()

	addr := conf.ChatServiceAddress 
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, nil, err
	}
	client := pb.NewChatServiceClient(conn)
	return client, conn, nil
}

func TriggerNotification(ctx context.Context, receiverID, senderID, notificationType, message, threadID, communityID string) error {
	client, conn, err := NewNotificationClient()
	if err != nil {
		return err
	}
	defer conn.Close()

	callCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	req := &pb.TriggerNotificationRequest{
		ReceiverId: receiverID,
		SenderId:   senderID,
		Type:       notificationType,
	}

	if message != "" {
		req.Message = &message
	}

	if threadID != "" {
		req.ThreadId = &threadID
	}

	if communityID != "" {
		req.CommunityId = &communityID
	}

	log.Printf("Sending TriggerNotification request to chat-service: %+v", req)

	res, err := client.TriggerNotification(callCtx, req)
	if err != nil {
		log.Printf("Error calling TriggerNotification: %v", err)
		return err
	}

	log.Printf("Successfully triggered notification: ID=%s, Success=%t", res.NotificationId, res.Success)
	return nil
}
