package db

import (
	"fmt"

	"github.com/Acad600-TPA/WEB-PL-242/services/community-service/config"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var db *gorm.DB

func GetDB() *gorm.DB {
	if db != nil {
		return db
	}

	conf := config.GetInstance()
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=Asia/Shanghai", conf.PostgresHost, conf.PostgresUsername, conf.PostgresPassword, conf.PostgresDB, conf.PostgresPort)
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("Error when connecting to DB: " + err.Error())
	}

	return db
}
