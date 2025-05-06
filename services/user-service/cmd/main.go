package main

import (
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	pbUser "github.com/Acad600-TPA/WEB-PL-242/proto/user"
	pbsecurityquestion "github.com/Acad600-TPA/WEB-PL-242/proto/security_question"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/config"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/application/handlers"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/application/services"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/infrastructure/cache"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/infrastructure/client"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/infrastructure/db"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/infrastructure/repositories"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	log.Println("Starting user-service...")

	log.Println("Initializing database connection (via db.GetDB)...")
	dbConn := db.GetDB()
	log.Println("Database connection should be established.")

	defer func() {
		log.Println("Attempting to close database connection...")
		dbInstanceToClose := db.GetDB()
		sqlDB, err := dbInstanceToClose.DB()
		if err != nil {
			log.Printf("WARNING: Failed to get underlying sql.DB to close connection: %v", err)
			return
		}
		if sqlDB != nil {
			err = sqlDB.Close()
			if err != nil {
				log.Printf("WARNING: Error closing database connection: %v", err)
			} else {
				log.Println("Database connection closed.")
			}
		} else {
			log.Println("WARNING: Underlying sql.DB instance was nil, could not close.")
		}
	}()

	log.Println("Attempting database migration...")
	db.Migrate()
	log.Println("Migration attempted.")

	log.Println("Attempting database seeding...")
	db.Seed(dbConn, 100, 10)
	log.Println("Migration attempted.")

	log.Println("Fetching redis instance...")
	redis := cache.GetRedisClient()

	log.Println("Initializing Content Service Client...")
	contentClient, contentConn, err := client.NewContentServiceClient()
	if err != nil {
		log.Fatalf("CRITICAL: Failed to connect to content service: %v", err)
	}
	defer func() {
		log.Println("Closing content service connection")
		if err := contentConn.Close(); err != nil {
			log.Printf("WARNING: Error closing content service connection: %v", err)
		}
	}()
	log.Println("Successfully connected to content service")

	log.Println("Initializing repositories and services...")
	securityQuestionRepository := repositories.NewSecurityQuestionRepository(dbConn)
	securityQuestionRepositoryCache := repositories.NewSecurityQuestionRepositoryCache(&securityQuestionRepository, redis)
	securityQuestionService := services.NewSecurityQuestionService(securityQuestionRepositoryCache)

	userRepository := repositories.NewUserRepository(dbConn)
	userRepositoryCache := repositories.NewUserRepositoryCache(userRepository, redis)

	userFollowRepository := repositories.NewUserFollowRepository(dbConn)

	blockRepository := repositories.NewBlockRepository(dbConn)
	blockRepositoryCache := repositories.NewBlockRepositoryCache(blockRepository, redis)

	reportRepository := repositories.NewReportRepository(dbConn)
	reportRepositoryCache := repositories.NewReportRepositoryCache(reportRepository, redis)

	// Initialize PremiumRequestRepository and PremiumRequestService
	premiumRequestRepository := repositories.NewPremiumRequestRepository(dbConn)
	// Assuming you don't have a cache for premium requests yet, if you do, wrap it here.
	premiumRequestService := services.NewPremiumRequestService(premiumRequestRepository, userRepositoryCache) // userRepositoryCache is already initialized

	userService := services.NewUserService(
		securityQuestionRepositoryCache,
		userRepositoryCache,
		userFollowRepository,
		blockRepositoryCache,
		contentClient,
	)

	userFollowService := services.NewUserFollowService(userRepositoryCache, userFollowRepository)

	blockService := services.NewBlockService(blockRepositoryCache)

	reportService := services.NewReportService(reportRepositoryCache)

	log.Println("Initializing gRPC handlers...")
	userGrpcHandler := handlers.NewUserHandler(
		securityQuestionService,
		userService,
		userFollowService,
		blockService,
		reportService,
		premiumRequestService, // Add premiumRequestService here
	)

	cfg := config.GetInstance()
	log.Printf("Configuring gRPC server on port: %s", cfg.GRPCPort)
	grpcServer := grpc.NewServer()

	pbUser.RegisterUserServiceServer(grpcServer, userGrpcHandler)
	pbsecurityquestion.RegisterSecurityQuestionServiceServer(grpcServer, userGrpcHandler)

	reflection.Register(grpcServer)
	log.Println("gRPC server configured.")

	listenAddr := fmt.Sprintf(":%s", cfg.GRPCPort)
	log.Printf("Attempting to listen on %s", listenAddr)
	lis, err := net.Listen("tcp", listenAddr)
	if err != nil {
		log.Fatalf("CRITICAL: Failed to listen on %s: %v", listenAddr, err)
	}
	log.Printf("gRPC server listening on %s", listenAddr)

	go func() {
		log.Println("Starting gRPC server goroutine...")
		if err := grpcServer.Serve(lis); err != nil {
			log.Printf("ERROR: gRPC server ended: %v", err)
		}
	}()

	log.Println("User service initialization complete. Waiting for stop signal...")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutdown signal received, attempting graceful stop...")

	stopped := make(chan struct{})
	go func() {
		grpcServer.GracefulStop()
		close(stopped)
	}()

	t := time.NewTimer(5 * time.Second)
	select {
	case <-t.C:
		log.Println("WARNING: Graceful stop timed out. Forcing stop.")
		grpcServer.Stop()
	case <-stopped:
		t.Stop()
		log.Println("gRPC server stopped gracefully.")
	}

	log.Println("User service shut down complete.")
}
