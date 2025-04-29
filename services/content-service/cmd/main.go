package main

import (
	"log"

	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/config"
	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/internal/db"
)

func main() {
	log.Printf("Content service is running")
	conf := config.GetInstance()
	log.Printf("Listening on port", conf.GRPCPort)

	log.Println("Attempting database migration...")
	db.Migrate()
	log.Println("Migration attempted.")

	// log.Println("Attempting database seeding...")
	// db.Seed()
	// log.Println("Migration attempted.")

	select {}
}
