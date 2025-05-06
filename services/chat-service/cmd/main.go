package main

import (
	"fmt"
	"net"
	"net/http" 
	"os"       
	"os/signal" 
	"syscall"  

	pb "github.com/Acad600-TPA/WEB-PL-242/proto/chat"
	userPb "github.com/Acad600-TPA/WEB-PL-242/proto/user"
	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/config"
	userClient "github.com/Acad600-TPA/WEB-PL-242/services/chat-service/internal/client/user"
	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/internal/db"
	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/internal/handlers"
	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/internal/repositories"
	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/internal/services"
	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/internal/websocket"
	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/pkg/logging"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/reflection"
)

func main() {
	logger := logging.GetLogger()
	defer func() {
		_ = logger.Sync()
	}()

	conf := config.GetInstance()

	logger.Info("Attempting database migration...")
	db.Migrate()
	logger.Info("Migration attempted.")

	chatRepo := repositories.NewChatRepository()
	messageRepo := repositories.NewMessageRepository()

	logger.Info("Connecting to User Service", zap.String("address", conf.UserServiceAddress))

	userConn, err := grpc.NewClient(conf.UserServiceAddress,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		logger.Fatal("Failed to connect to User Service", zap.Error(err), zap.String("address", conf.UserServiceAddress))
	}
	defer func() {
		if err := userConn.Close(); err != nil {
			logger.Error("Error closing User Service connection", zap.Error(err))
		}
	}()
	logger.Info("Successfully connected to User Service")

	userPbClient := userPb.NewUserServiceClient(userConn)

	usrClient, err := userClient.NewClient(conf.UserServiceAddress)
	if err != nil {
		logger.Fatal("Failed to create abstracted user client", zap.Error(err), zap.String("address", conf.UserServiceAddress))
	}
	defer func() {
		if err := usrClient.Close(); err != nil {
			logger.Error("Error closing abstracted User Service client connection", zap.Error(err))
		}
	}()

	chatService := services.NewChatService(chatRepo, messageRepo, userPbClient)

	notificationRepo := repositories.NewNotificationRepository()
	notificationService := services.NewNotificationService(notificationRepo, usrClient)

	hub := websocket.NewHub(usrClient, chatRepo, messageRepo, notificationRepo, notificationService)
	go hub.Run()

	httpMux := http.NewServeMux()
	httpMux.HandleFunc("/ws/chat", func(w http.ResponseWriter, r *http.Request) {
		handlers.ServeWs(hub, w, r)
	})

	websocketServerAddr := fmt.Sprintf(":%s", conf.WebsocketPort)
	logger.Info("Starting WebSocket server", zap.String("address", websocketServerAddr))
	go func() {
		if err := http.ListenAndServe(websocketServerAddr, httpMux); err != nil && err != http.ErrServerClosed {
			logger.Fatal("WebSocket ListenAndServe error", zap.Error(err))
		}
	}()

	grpcServerAddr := fmt.Sprintf(":%s", conf.GRPCPort)
	lis, err := net.Listen("tcp", grpcServerAddr)
	if err != nil {
		logger.Fatal("Failed to listen for gRPC", zap.Error(err), zap.String("address", grpcServerAddr))
	}
	logger.Info("Starting gRPC server", zap.String("address", grpcServerAddr))

	grpcServer := grpc.NewServer()

	grpcHandler := handlers.NewGrpcHandler(chatService, notificationService, usrClient, hub)
	pb.RegisterChatServiceServer(grpcServer, grpcHandler)

	reflection.Register(grpcServer)

	go func() {
		if err := grpcServer.Serve(lis); err != nil { 
			logger.Error("Failed to serve gRPC", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info("Shutting down servers...")

	grpcServer.GracefulStop()
	logger.Info("gRPC server stopped.")
	logger.Info("Servers shut down gracefully.")
}
