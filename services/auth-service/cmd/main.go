package main

import (
	"log"
	"net"

	"github.com/Artificed/TPA-Web/services/auth-service/config"
	"google.golang.org/grpc"
)

func main() {
	cfg := config.GetInstance()
	log.Printf("Configuring gRPC server on port: %s", cfg.GRPCPort)

	log.Printf("Attempting to listen on :%s", cfg.GRPCPort)
	lis, err := net.Listen("tcp", ":"+cfg.GRPCPort)
	if err != nil {
		log.Fatalf("CRITICAL: Failed to listen on %s: %v", cfg.GRPCPort, err)
	}

	grpcServer := grpc.NewServer()

	log.Printf("Auth gRPC server listening on :%s", cfg.GRPCPort)
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
