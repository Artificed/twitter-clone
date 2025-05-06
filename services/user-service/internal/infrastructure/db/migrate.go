package db

import "github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/models"

func Migrate() {
	db := GetDB()
	db.AutoMigrate(&models.User{}, &models.UserFollow{}, &models.SecurityQuestion{}, &models.Block{}, &models.Report{}, &models.PremiumRequest{})
}
