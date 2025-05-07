package main

import (
	"log"
	"net"

	"github.com/Acad600-TPA/WEB-PL-242/services/community-service/config"
	"github.com/Acad600-TPA/WEB-PL-242/services/community-service/internal/db"
	"google.golang.org/grpc"
)

func main() {
	log.Printf("Content service is running")
	conf := config.GetInstance()
	log.Printf("Listening on port %s", conf.GRPCPort)

	log.Println("Attempting database migration...")
	db.Migrate()
	log.Println("Migration attempted.")

	log.Println("Attempting database seeding...")
	db.SeedData()
	log.Println("Seeding attempted.")

	// dbInstance := db.GetDB()

	// userClient, conn, err := client.NewUserServiceClient()
	// if err != nil {
	// 	log.Println("Can't connect to User Service")
	// }
	// defer conn.Close()
	// log.Println("Successfully connected to User Service")

	// grpcServer := grpc.NewServer()
	// pb.RegisterContentServiceServer(grpcServer, contentGRPCHandler)
	// reflection.Register(grpcServer)

	// lis, err := net.Listen("tcp", ":"+conf.GRPCPort)
	// if err != nil {
	// 	log.Fatalf("failed to listen: %v", err)
	// }
	// log.Printf("gRPC server listening at %v", lis.Addr())
	// if err := grpcServer.Serve(lis); err != nil {
	// 	log.Fatalf("failed to serve: %v", err)
	// }

	grpcServer := grpc.NewServer()

	lis, err := net.Listen("tcp", ":"+conf.GRPCPort)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	log.Printf("gRPC server listening at %v", lis.Addr())
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
