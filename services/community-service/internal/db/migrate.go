package db

// import "github.com/Acad600-TPA/WEB-PL-242/services/community-service/internal/models"

func Migrate() {
	db := GetDB()

	db.AutoMigrate()
}
