package db

import (
	"log"
	"math/rand"
	"time"

	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/models"
	"github.com/go-faker/faker/v4"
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
		name := faker.Name()
		username := faker.Username()
		email := faker.Email()
		bio := faker.Paragraph()
		gender := faker.Gender()
		dateOfBirthStr := faker.Date()
		dateOfBirth, err := time.Parse("2006-01-02", dateOfBirthStr)
		if err != nil {
			log.Printf("Error parsing date of birth: %v\n", err)
			dateOfBirth = randomTimePastYear() // fallback
		}
		user := models.User{
			ID:                     userID,
			Name:                   name,
			Username:               username,
			Email:                  email,
			PasswordHash:           passwordHashStr,
			Gender:                 gender,
			ProfileImage:           "https://nhtfogyygmdmovhpbnta.supabase.co/storage/v1/object/public/tpa-web-files/banners/default-profile.png",
			BannerImage:            "https://nhtfogyygmdmovhpbnta.supabase.co/storage/v1/object/public/tpa-web-files/banners/default-banner.png",
			DateOfBirth:            dateOfBirth,
			Bio:                    bio,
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
			log.Printf("Error creating user %s (%s): %v\n", username, email, result.Error)
		}

		if i%100 == 0 && i > 0 {
			log.Printf("Seeded %d users...\n", i)
		}
	}

	log.Printf("Finished seeding %d users.\n", numUsers)
	return nil
}

func randomTimePastYear() time.Time {
	daysAgo := rand.Intn(365)
	return time.Now().Add(-time.Duration(daysAgo) * 24 * time.Hour)
}