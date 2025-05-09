// @title       API Gateway
// @version     1.0
// @description API Gateway for WEB-PL-242
// @host        localhost:8080
// @BasePath    /
// @schemes     http https

// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and the access token. Example: "Bearer {token}"

// @securityDefinitions.apikey RefreshTokenAuth
// @in header
// @name X-Refresh-Token
// @description The refresh token.

package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/Acad600-TPA/WEB-PL-242/api-gateway/config"
	_ "github.com/Acad600-TPA/WEB-PL-242/api-gateway/docs"
	"github.com/Acad600-TPA/WEB-PL-242/api-gateway/internal/client/auth"
	"github.com/Acad600-TPA/WEB-PL-242/api-gateway/internal/client/chat"
	"github.com/Acad600-TPA/WEB-PL-242/api-gateway/internal/client/community"
	"github.com/Acad600-TPA/WEB-PL-242/api-gateway/internal/client/content"
	userclient "github.com/Acad600-TPA/WEB-PL-242/api-gateway/internal/client/user"
	"github.com/Acad600-TPA/WEB-PL-242/api-gateway/internal/handlers"
	"github.com/Acad600-TPA/WEB-PL-242/api-gateway/internal/router"
	"github.com/Acad600-TPA/WEB-PL-242/api-gateway/pkg/logging"
	auth_service "github.com/Acad600-TPA/WEB-PL-242/proto/auth"
	"go.uber.org/zap"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	logger := logging.GetLogger()
	defer logger.Sync()

	cfg := config.GetInstance()

	log.Printf("Attempting to connect to User Service at %s", cfg.UserServiceAddress)
	userConn, err := grpc.NewClient(
		cfg.UserServiceAddress,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		logger.Fatal("Failed to connect to user service", zap.Error(err))
	}
	defer userConn.Close()
	log.Println("Connected to User Service.")

	userGrpcClient := userclient.NewUserGRPCClient(userConn)

	log.Printf("Attempting to connect to Auth Service at %s", cfg.AuthServiceAddress)
	authConn, err := grpc.NewClient(
		cfg.AuthServiceAddress,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		logger.Fatal("Failed to connect to auth service", zap.Error(err))
	}
	defer authConn.Close()
	log.Println("Connected to Auth Service.")

	authGrpcClient := auth.NewAuthGRPCClient(authConn)
	authPbGrpcClient := auth_service.NewAuthServiceClient(authConn)
	authHttpHandler := handlers.NewAuthHandler(authGrpcClient)

	userHttpHandler := handlers.NewUserHandler(userGrpcClient, authGrpcClient)

	log.Printf("Attempting to connect to Content Service at %s", cfg.ContentServiceAddress)
	contentConn, err := grpc.NewClient(
		cfg.ContentServiceAddress,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		logger.Fatal("Failed to connect to content service", zap.Error(err))
	}
	defer contentConn.Close()
	log.Println("Connected to Content Service.")

	contentGrpcClient := content.NewContentGRPCClient(contentConn)
	contentHttpHandler := handlers.NewContentHandler(contentGrpcClient)

	log.Printf("Attempting to connect to Chat Service at %s", cfg.ChatServiceAddress)
	chatConn, err := grpc.NewClient(
		cfg.ChatServiceAddress,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		logger.Fatal("Failed to connect to chat service", zap.Error(err))
	}
	defer chatConn.Close()
	log.Println("Connected to Chat Service.")

	chatGrpcClient := chat.NewChatGRPCClient(chatConn)
	chatHttpHandler := handlers.NewChatHandler(cfg, chatGrpcClient, logger)

	log.Printf("Attempting to connect to Community Service at %s", cfg.CommunityServiceAddress)
	communityConn, err := grpc.NewClient(
		cfg.CommunityServiceAddress,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		logger.Fatal("Failed to connect to Community service", zap.Error(err))
	}
	defer communityConn.Close()
	log.Println("Connected to Community Service.")

	communityGrpcClient := community.NewCommunityGRPCClient(communityConn)
	communityHttpHandler := handlers.NewCommunityHandler(communityGrpcClient)

	httpRouter := router.NewRouter(
		userHttpHandler,
		authHttpHandler,
		contentHttpHandler,
		chatHttpHandler,
		communityHttpHandler,
		authGrpcClient,
		userGrpcClient,
		authPbGrpcClient,
	)

	serverAddr := fmt.Sprintf(":%s", cfg.GatewayHttpPort)
	logger.Info("API Gateway started", zap.String("port", cfg.GatewayHttpPort))

	httpServer := &http.Server{
		Addr:         serverAddr,
		Handler:      httpRouter,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Fatal("Failed to run API Gateway", zap.Error(err))
	}

	log.Println("API Gateway shut down.")
}
