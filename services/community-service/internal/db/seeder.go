package db

import (
	"log"
)

func Seed() {
	db := GetDB()
	if db == nil {
		log.Println("Database connection is nil, cannot seed data.")
		return
	}
}