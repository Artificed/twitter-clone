package db

import "github.com/Acad600-TPA/WEB-PL-242/services/content-service/internal/models"

func Migrate() {
	db := GetDB()
	db.AutoMigrate(
		&models.ThreadCategory{},
		&models.Hashtag{},
		&models.Thread{},
		&models.ThreadMedia{},
		&models.Poll{},
		&models.PollOption{},
		&models.PollVote{},
		&models.ThreadCategoryMapping{},
		&models.ThreadHashtag{},
		&models.Repost{},
		&models.Like{},
		&models.Bookmark{},
	)
}
