package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/config"
	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/internal/db"
)

func main() {
	log.Printf("Chat service is starting")
	conf := config.GetInstance()
	log.Printf("Listening on port %s", conf.GRPCPort)

	log.Println("Attempting database migration...")
	db.Migrate()
	log.Println("Migration attempted.")

	// log.Println("Attempting database seeding...")
	// db.Seed()
	// log.Println("Seeding attempted.")

	// dbInstance := db.GetDB()

	log.Println("Chat service started successfully.")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down chat service...")
	log.Println("Chat service shut down gracefully.")
}
