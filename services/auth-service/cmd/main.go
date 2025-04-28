package main

import (
	"log"
	"net"

	pb "github.com/Acad600-TPA/WEB-PL-242/proto/auth"
	"github.com/Acad600-TPA/WEB-PL-242/services/auth-service/config"
	"github.com/Acad600-TPA/WEB-PL-242/services/auth-service/internal/handlers"
	"github.com/Acad600-TPA/WEB-PL-242/services/auth-service/pkg/mq"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	cfg := config.GetInstance()
	log.Printf("Configuring gRPC server on port: %s", cfg.GRPCPort)

	mq.InitRabbitMQ()
	defer mq.CloseRabbitMQConnection()

	log.Printf("Attempting to listen on :%s", cfg.GRPCPort)
	lis, err := net.Listen("tcp", ":"+cfg.GRPCPort)
	if err != nil {
		log.Fatalf("CRITICAL: Failed to listen on %s: %v", cfg.GRPCPort, err)
	}

	grpcServer := grpc.NewServer()
	authHandler := handlers.NewUserHandler()
	pb.RegisterAuthServiceServer(grpcServer, authHandler)
	reflection.Register(grpcServer)

	log.Printf("Auth gRPC server listening on :%s", cfg.GRPCPort)
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
