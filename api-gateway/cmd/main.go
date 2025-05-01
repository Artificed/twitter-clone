// @title       API Gateway
// @version     1.0
// @description API Gateway for WEB-PL-242
// @host        localhost:8080
// @BasePath    /
// @schemes     http https

package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/Acad600-TPA/WEB-PL-242/api-gateway/config"
	"github.com/Acad600-TPA/WEB-PL-242/api-gateway/internal/client/auth"
	"github.com/Acad600-TPA/WEB-PL-242/api-gateway/internal/client/content"
	userclient "github.com/Acad600-TPA/WEB-PL-242/api-gateway/internal/client/user"
	"github.com/Acad600-TPA/WEB-PL-242/api-gateway/internal/handlers"
	"github.com/Acad600-TPA/WEB-PL-242/api-gateway/internal/router"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	log.Println("Starting API Gateway...")

	cfg := config.GetInstance()

	log.Printf("Attempting to connect to User Service at %s", cfg.UserServiceAddress)
	userConn, err := grpc.NewClient(
		cfg.UserServiceAddress,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatalf("CRITICAL: Failed to connect to user service: %v", err)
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
		log.Fatalf("CRITICAL: Failed to connect to auth service: %v", err)
	}
	defer authConn.Close()
	log.Println("Connected to Auth Service.")

	authGrpcClient := auth.NewAuthGRPCClient(authConn)
	authHttpHandler := handlers.NewAuthHandler(authGrpcClient)

	userHttpHandler := handlers.NewUserHandler(userGrpcClient, authGrpcClient)

	log.Printf("Attempting to connect to Content Service at %s", cfg.ContentServiceAddress)
	contentConn, err := grpc.NewClient(
		cfg.ContentServiceAddress,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatalf("CRITICAL: Failed to connect to content service: %v", err)
	}
	defer contentConn.Close()
	log.Println("Connected to Content Service.")

	contentGrpcClient := content.NewContentGRPCClient(contentConn)
	contentHttpHandler := handlers.NewContentHandler(contentGrpcClient)

	httpRouter := router.NewRouter(
		userHttpHandler,
		authHttpHandler,
		contentHttpHandler,
		authGrpcClient,
	)

	serverAddr := fmt.Sprintf(":%s", cfg.GatewayHttpPort)
	log.Printf("API Gateway listening on %s", serverAddr)

	httpServer := &http.Server{
		Addr:         serverAddr,
		Handler:      httpRouter,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("CRITICAL: Could not listen on %s: %v\n", serverAddr, err)
	}

	log.Println("API Gateway shut down.")
}
