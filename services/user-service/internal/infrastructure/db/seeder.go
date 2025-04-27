package db

import (
	"time"

	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/models"
	"golang.org/x/crypto/bcrypt"
)

func Seed() {
	seedUsers()
}

func seedUsers() {
	db := GetDB()

	defaultPassword := []byte("default")
	encryptedPassword, err := bcrypt.GenerateFromPassword(defaultPassword, bcrypt.DefaultCost)
	if err != nil {
		panic("Error when seeding users: " + err.Error())
	}

	users := []models.User{
		{
			Name:         "Alice Example",
			Username:     "alice",
			Email:        "alice@example.com",
			PasswordHash: string(encryptedPassword),
			Gender:       "female",
			ProfileImage: "https://example.com/alice.jpg",
			BannerImage:  "https://example.com/banner1.jpg",
			DateOfBirth:  time.Date(1995, 5, 10, 0, 0, 0, 0, time.UTC),
			Bio:          "Hello, I'm Alice!",
			IsAdmin:      false,
			IsVerified:   true,
			IsActive:     true,
			IsBanned:     false,
			IsPrivate:    false,
		},
		{
			Name:         "Bob Example",
			Username:     "bob",
			Email:        "bob@example.com",
			PasswordHash: string(encryptedPassword),
			Gender:       "male",
			ProfileImage: "https://example.com/bob.jpg",
			BannerImage:  "https://example.com/banner2.jpg",
			DateOfBirth:  time.Date(1990, 8, 20, 0, 0, 0, 0, time.UTC),
			Bio:          "Bob here.",
			IsAdmin:      true,
			IsVerified:   true,
			IsActive:     true,
			IsBanned:     false,
			IsPrivate:    false,
		},
		{
			Name:         "Charlie Example",
			Username:     "charlie",
			Email:        "charlie@example.com",
			PasswordHash: string(encryptedPassword),
			Gender:       "other",
			ProfileImage: "https://example.com/charlie.jpg",
			BannerImage:  "https://example.com/banner3.jpg",
			DateOfBirth:  time.Date(2000, 1, 15, 0, 0, 0, 0, time.UTC),
			Bio:          "Charlie's bio.",
			IsAdmin:      false,
			IsVerified:   false,
			IsActive:     true,
			IsBanned:     false,
			IsPrivate:    true,
		},
		{
			Name:         "Dana Example",
			Username:     "dana",
			Email:        "dana@example.com",
			PasswordHash: string(encryptedPassword),
			Gender:       "female",
			ProfileImage: "https://example.com/dana.jpg",
			BannerImage:  "https://example.com/banner4.jpg",
			DateOfBirth:  time.Date(1988, 12, 5, 0, 0, 0, 0, time.UTC),
			Bio:          "Dana's profile.",
			IsAdmin:      false,
			IsVerified:   true,
			IsActive:     true,
			IsBanned:     false,
			IsPrivate:    false,
		},
	}

	for _, user := range users {
		result := db.Create(&user)
		if result.Error != nil {
			panic("Error when seeding users: " + result.Error.Error())
		}
	}
}
