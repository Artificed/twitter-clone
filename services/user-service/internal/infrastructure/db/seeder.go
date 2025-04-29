package db

import (
	"log"
	"math/rand"
	"time"

	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/models"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func SeedUsers(db *gorm.DB, numUsers int) error {
	var count int64
	db.Model(&models.User{}).Count(&count)

	if count > 0 {
		log.Println("User table is not empty. Skipping seeding.")
		return nil 
	}

	log.Printf("User table is empty. Starting user seeding for %d users...\n", numUsers)

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("Error hashing default password: %v\n", err)
		return err
	}
	passwordHashStr := string(hashedPassword)

	for i := 0; i < numUsers; i++ {
		userID := uuid.New()
		userName := randomString(8)
		user := models.User{
			ID:                     userID,
			Name:                   userName,
			Username:               userName,
			Email:                  userName + "@example.com",
			PasswordHash:           passwordHashStr,
			Gender:                 randomGender(),
			ProfileImage:           "https://nhtfogyygmdmovhpbnta.supabase.co/storage/v1/object/public/tpa-web-files/banners/default-profile.png",
			BannerImage:            "https://nhtfogyygmdmovhpbnta.supabase.co/storage/v1/object/public/tpa-web-files/banners/default-banner.png",
			DateOfBirth:            randomDateOfBirth(),
			Bio:                    randomContent(100),
			IsAdmin:                false,
			IsVerified:             rand.Intn(10) == 0,
			IsActive:               true,
			IsBanned:               false,
			IsPrivate:              rand.Intn(5) == 0,
			CreatedAt:              randomTimePastYear(),
			UpdatedAt:              time.Now(),
			SubscribedToNewsletter: rand.Intn(2) == 0,
		}

		if result := db.Create(&user); result.Error != nil {
			log.Printf("Error creating user %s (%s): %v\n", userName, user.Email, result.Error)
		}

		if i%100 == 0 && i > 0 {
			log.Printf("Seeded %d users...\n", i)
		}
	}

	log.Printf("Finished seeding %d users.\n", numUsers)
	return nil
}

func randomString(length int) string {
	letters := []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ")
	result := make([]rune, length)
	for i := range result {
		result[i] = letters[rand.Intn(len(letters))]
	}
	return string(result)
}

func randomContent(length int) string {
	letters := []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789,!?'")
	result := make([]rune, length)
	for i := range result {
		result[i] = letters[rand.Intn(len(letters))]
	}
	return string(result)
}

func randomGender() string {
	genders := []string{"Male", "Female"}
	return genders[rand.Intn(len(genders))]
}

func randomDateOfBirth() time.Time {
	yearsAgo := 18 + rand.Intn(63)
	return time.Now().AddDate(-yearsAgo, 0, -rand.Intn(365))
}

func randomTimePastYear() time.Time {
	daysAgo := rand.Intn(365)
	return time.Now().Add(-time.Duration(daysAgo) * 24 * time.Hour)
}
