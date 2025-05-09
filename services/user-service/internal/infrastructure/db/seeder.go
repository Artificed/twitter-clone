package db

import (
	"errors"
	"log"
	"math/rand"
	"time"

	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/models"
	"github.com/go-faker/faker/v4"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func Seed(db *gorm.DB, numUsers int, numFollowsPerUser int) {
	if err := SeedUsers(db, numUsers); err != nil {
		log.Printf("Error seeding users: %v", err)
		return
	}
	if err := SeedUserFollows(db, numFollowsPerUser); err != nil {
		log.Printf("Error seeding user follows: %v", err)
	}
}

func SeedUsers(db *gorm.DB, numUsers int) error {
	var count int64
	db.Model(&models.User{}).Count(&count)

	if count > 0 {
		log.Println("User table is not empty. Skipping user seeding.")
		return nil
	}

	log.Printf("User table is empty. Starting user seeding for %d users...\n", numUsers)

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("Error hashing default password: %v\n", err)
		return err
	}
	passwordHashStr := string(hashedPassword)

	var userIDs []uuid.UUID
	for i := 0; i < numUsers; i++ {
		userID := uuid.New()
		name := faker.Name()
		username := faker.Username()
		email := faker.Word() + "@gmail.com"
		bio := faker.Paragraph()
		gender := faker.Gender()
		dateOfBirthStr := faker.Date()
		dateOfBirth, err := time.Parse("2006-01-02", dateOfBirthStr)
		if err != nil {
			log.Printf("Error parsing date of birth: %v\n", err)
			dateOfBirth = randomTimePastYear()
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
			IsVerified:             rand.Intn(2) == 0,
			IsActive:               true,
			IsBanned:               rand.Intn(4) == 0,
			IsPrivate:              rand.Intn(5) == 0,
			CreatedAt:              randomTimePastYear(),
			UpdatedAt:              time.Now(),
			SubscribedToNewsletter: rand.Intn(2) == 0,
		}

		if result := db.Create(&user); result.Error != nil {
			log.Printf("Error creating user %s (%s): %v\n", username, email, result.Error)
		} else {
			userIDs = append(userIDs, userID)
		}

		if i%100 == 0 && i > 0 {
			log.Printf("Seeded %d users...\n", i)
		}
	}

	log.Printf("Finished seeding %d users.\n", len(userIDs))
	return nil
}

func SeedUserFollows(db *gorm.DB, numFollowsPerUser int) error {
	var followCount int64
	db.Model(&models.UserFollow{}).Count(&followCount)

	if followCount > 0 {
		log.Println("UserFollow table is not empty. Skipping follow seeding.")
		return nil
	}

	var users []models.User
	if result := db.Select("id").Find(&users); result.Error != nil {
		log.Printf("Error fetching users for follow seeding: %v\n", result.Error)
		return result.Error
	}

	if len(users) < 2 {
		log.Println("Not enough users (< 2) to create follow relationships. Skipping follow seeding.")
		return nil
	}

	log.Printf("Starting user follow seeding...\n")

	totalFollowsCreated := 0
	for _, user := range users {
		followsToCreate := rand.Intn(numFollowsPerUser + 1)

		alreadyFollowing := make(map[string]bool)
		alreadyFollowing[user.ID.String()] = true

		for i := 0; i < followsToCreate; i++ {
			targetUserIndex := rand.Intn(len(users))
			targetUserID := users[targetUserIndex].ID.String()

			if alreadyFollowing[targetUserID] {
				continue
			}

			var existingFollow models.UserFollow
			err := db.Where("user_id = ? AND follower_id = ?", targetUserID, user.ID.String()).First(&existingFollow).Error
			if err == nil {
				// Already exists in DB
				alreadyFollowing[targetUserID] = true
				continue
			} else if !errors.Is(err, gorm.ErrRecordNotFound) {
				// Actual DB error
				log.Printf("Error checking existing follow: %v", err)
				continue // Skip this attempt
			}

			// Create the follow relationship
			follow := models.UserFollow{
				UserID:     targetUserID,     // The user being followed
				FollowerID: user.ID.String(), // The user initiating the follow
				CreatedAt:  randomTimePastYear(),
				UpdatedAt:  time.Now(),
			}

			if result := db.Create(&follow); result.Error != nil {
				log.Printf("Error creating follow relationship (%s -> %s): %v\n", user.ID.String(), targetUserID, result.Error)
			} else {
				alreadyFollowing[targetUserID] = true // Mark as followed in this batch
				totalFollowsCreated++
			}
		}
	}

	log.Printf("Finished seeding %d user follow relationships.\n", totalFollowsCreated)
	return nil
}

func randomTimePastYear() time.Time {
	daysAgo := rand.Intn(365)
	hoursAgo := rand.Intn(24)
	minutesAgo := rand.Intn(60)
	randomDuration := time.Duration(daysAgo)*24*time.Hour + time.Duration(hoursAgo)*time.Hour + time.Duration(minutesAgo)*time.Minute
	return time.Now().Add(-randomDuration)
}
