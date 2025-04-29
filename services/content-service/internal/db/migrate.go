package db

import "github.com/Acad600-TPA/WEB-PL-242/services/content-service/internal/models"

func Migrate() {
	db := GetDB()
	db.AutoMigrate(
		&models.Thread{},
		&models.ThreadMedia{},
		&models.ThreadCategory{},
		&models.Hashtag{},
		&models.ThreadHashtag{},
		&models.Poll{},
		&models.PollOption{},
		&models.PollVote{},
		&models.ThreadCategoryMapping{},
	)
}
