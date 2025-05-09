package db

import (
	"log"

	"github.com/Acad600-TPA/WEB-PL-242/services/community-service/internal/models"
)

func Migrate() {
	err := GetDB().AutoMigrate(
		&models.CommunityCategory{},
		&models.Community{},
		&models.CommunityCategoryMapping{},
		&models.CommunityMember{},
		&models.CommunityJoinRequest{},
		&models.CommunityProposal{},
		&models.CommunityProposalCategoryMapping{},
	)
	if err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}
	log.Println("Database migration completed successfully.")
}
