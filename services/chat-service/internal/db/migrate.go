package db

import (
	"log"

	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/internal/models"
	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) {
	err := db.AutoMigrate(
		&models.Chat{},
		&models.ChatParticipant{},
		&models.Message{},
		&models.MessageMedia{},
	)
	if err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}
	log.Println("Database migration completed successfully.")
}
