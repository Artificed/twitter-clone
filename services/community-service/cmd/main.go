package main

import (
	"log"
	"net"

	pb "github.com/Acad600-TPA/WEB-PL-242/proto/community"
	"github.com/Acad600-TPA/WEB-PL-242/services/community-service/config"
	userClient "github.com/Acad600-TPA/WEB-PL-242/services/community-service/internal/client/user"
	"github.com/Acad600-TPA/WEB-PL-242/services/community-service/internal/db"
	"github.com/Acad600-TPA/WEB-PL-242/services/community-service/internal/handlers"
	"github.com/Acad600-TPA/WEB-PL-242/services/community-service/internal/repositories"
	"github.com/Acad600-TPA/WEB-PL-242/services/community-service/internal/services"
	"github.com/Acad600-TPA/WEB-PL-242/services/community-service/pkg/logging"
	"go.uber.org/zap"
	"google.golang.org/grpc"
)

func main() {
	logger := logging.GetLogger()

	log.Printf("Content service is running")
	conf := config.GetInstance()
	log.Printf("Listening on port %s", conf.GRPCPort)

	log.Println("Attempting database migration...")
	db.Migrate()
	log.Println("Migration attempted.")

	dbInstance := db.GetDB()

	userClient, err := userClient.NewClient(conf.UserServiceAddress)
	if err != nil {
		logger.Fatal("Failed to create abstracted user client", zap.Error(err), zap.String("address", conf.UserServiceAddress))
	}
	defer func() {
		if err := userClient.Close(); err != nil {
			logger.Error("Error closing abstracted User Service client connection", zap.Error(err))
		}
	}()

	log.Println("Attempting database seeding...")
	db.SeedData(userClient)
	log.Println("Seeding attempted.")

	communityRepo := repositories.NewCommunityRepository(dbInstance)
	communityService := services.NewCommunityService(communityRepo)

	communityGRPCHandler := handlers.NewCommunityGRPCHandler(
		*communityService,
	)

	grpcServer := grpc.NewServer()
	pb.RegisterCommunityServiceServer(grpcServer, communityGRPCHandler)

	lis, err := net.Listen("tcp", ":"+conf.GRPCPort)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	log.Printf("gRPC server listening at %v", lis.Addr())
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
