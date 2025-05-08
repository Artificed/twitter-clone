package main

import (
	"log"
	"net"

	pb "github.com/Acad600-TPA/WEB-PL-242/proto/content"
	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/config"
	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/internal/client"
	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/internal/db"
	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/internal/handlers"
	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/internal/repositories"
	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/internal/services"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	log.Printf("Content service is running")
	conf := config.GetInstance()
	log.Printf("Listening on port %s", conf.GRPCPort)

	log.Println("Attempting database migration...")
	db.Migrate()
	log.Println("Migration attempted.")

	communityClient, conn, err := client.NewCommunityServiceClient()
	if err != nil {
		log.Println("Can't connect to Community Service")
	}
	defer conn.Close()
	log.Println("Successfully connected to Community Service")

	log.Println("Attempting database seeding...")
	db.Seed(communityClient)
	log.Println("Seeding attempted.")

	dbInstance := db.GetDB()

	threadRepo := repositories.NewThreadRepository(dbInstance)
	likeRepo := repositories.NewLikeRepository(dbInstance)
	repostRepo := repositories.NewRepostRepository(dbInstance)
	mediaRepo := repositories.NewThreadMediaRepository(dbInstance)
	hashtagRepo := repositories.NewHashtagRepository(dbInstance)
	threadHashtagRepo := repositories.NewThreadHashtagRepository(dbInstance)
	categoryRepo := repositories.NewThreadCategoryRepository(dbInstance)
	pollRepo := repositories.NewPollRepository(dbInstance)
	pollOptionRepo := repositories.NewPollOptionRepository(dbInstance)
	pollVoteRepo := repositories.NewPollVoteRepository(dbInstance)
	bookmarkRepo := repositories.NewBookmarkRepository(dbInstance)
	categoryMappingRepo := repositories.NewThreadCategoryMappingRepository(dbInstance)

	userClient, conn, err := client.NewUserServiceClient()
	if err != nil {
		log.Println("Can't connect to User Service")
	}
	defer conn.Close()
	log.Println("Successfully connected to User Service")

	contentService := services.NewContentService(
		*threadRepo,
		*likeRepo,
		*repostRepo,
		*mediaRepo,
		*hashtagRepo,
		*threadHashtagRepo,
		*pollRepo,
		*pollOptionRepo,
		pollVoteRepo,
		*bookmarkRepo,
		*categoryRepo,
		*categoryMappingRepo,
	)
	threadCategoryService := services.NewThreadCategoryService(
		categoryRepo,
	)
	threadService := services.NewThreadService(
		dbInstance,
		*threadRepo,
		*likeRepo,
		*repostRepo,
		*mediaRepo,
		*hashtagRepo,
		*threadHashtagRepo,
		*categoryRepo,
		*pollRepo,
		*pollOptionRepo,
		userClient,
	)
	interactionService := services.NewInteractionService(
		likeRepo,
		repostRepo,
		bookmarkRepo,
		threadRepo,
	)

	contentGRPCHandler := handlers.NewContentGRPCHandler(
		*contentService,
		*threadCategoryService,
		threadService,
		interactionService,
	)

	grpcServer := grpc.NewServer()
	pb.RegisterContentServiceServer(grpcServer, contentGRPCHandler)
	reflection.Register(grpcServer)

	lis, err := net.Listen("tcp", ":"+conf.GRPCPort)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	log.Printf("gRPC server listening at %v", lis.Addr())
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
