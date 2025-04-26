package db

import (
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/models"
	"golang.org/x/crypto/bcrypt"
)

func Seed() {
	seedUsers()
}

func seedUsers() {
	db := GetDB()

	for i := 0; i < 4; i++ {
		defaultPassword := []byte("default")
		encryptedPassword, err := bcrypt.GenerateFromPassword([]byte(defaultPassword), bcrypt.DefaultCost)
		if err != nil {
			panic("Error when seeding users: " + err.Error())
		}

		user := &models.User{Username: "user1", Password: string(encryptedPassword)}
		result := db.Create(user)

		user = &models.User{Username: "user2", Password: string(encryptedPassword)}
		result = db.Create(user)

		if result.Error != nil {
			panic("Error when seeding users: " + result.Error.Error())
		}
	}
}
