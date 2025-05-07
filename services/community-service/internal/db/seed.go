package db

import (
	"context"

	userClient "github.com/Acad600-TPA/WEB-PL-242/services/community-service/internal/client/user"
	"github.com/Acad600-TPA/WEB-PL-242/services/community-service/pkg/logging"
	"go.uber.org/zap"

	"github.com/Acad600-TPA/WEB-PL-242/services/community-service/internal/models"
	"github.com/go-faker/faker/v4"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func truncateString(str string, maxLength int) string {
	if len(str) > maxLength {
		return str[:maxLength]
	}
	return str
}

func isSeeded(db *gorm.DB) bool {
	var count int64
	db.Model(&models.CommunityCategory{}).Count(&count)
	return count > 0
}

func SeedData(userClient userClient.Client) {
	logger := logging.GetLogger()
	users, err := userClient.GetAllUsers(context.Background())

	if err != nil {
		logger.Error("Failed to get all users for seeding", zap.Error(err))
		return
	}

	db := GetDB()

	if isSeeded(db) {
		logger.Info("Database already seeded. Skipping seeding process.")
		return
	}

	logger.Info("Seeding database...")

	var userUUIDs []uuid.UUID
	for _, u := range users {
		parsedUUID, err := uuid.Parse(u.Id)
		if err != nil {
			logger.Warn("Failed to parse user UUID during seeding, skipping user", zap.String("userID", u.Id), zap.Error(err))
			continue
		}
		userUUIDs = append(userUUIDs, parsedUUID)
	}

	var categories []models.CommunityCategory
	predefinedCategories := []string{
		"Technology",
		"Gaming",
		"Books & Literature",
		"Health & Fitness",
		"Arts & Design",
		"Music",
		"Food & Cooking",
		"Travel",
		"Movies & TV",
		"Science & Education",
		"Programming",
		"Entrepreneurship",
		"Mental Health",
		"Photography",
		"History",
		"DIY & Crafts",
		"Parenting",
		"Board Games",
		"Environment",
		"Finance & Investing",
	}
	for _, name := range predefinedCategories {
		category := models.CommunityCategory{
			CategoryName: name,
		}
		categories = append(categories, category)
	}
	if err := db.Create(&categories).Error; err != nil {
		logger.Fatal("Failed to seed community categories", zap.Error(err))
	}
	logger.Info("Seeded Community Categories.")

	predefinedCommunityNames := []string{
		"Tech Innovators Hub",
		"Gamers United HQ",
		"Bookworms Corner",
		"Fitness Fanatics Zone",
		"Artists Collective",
		"Musicians Network",
		"Foodies Paradise",
		"Travel Enthusiasts",
		"Movie Buffs Club",
		"Science Geeks Society",
		"Quantum Coders Collective",
		"AI Explorers Network",
		"Cybersecurity Watchdogs",
		"The Data Science Syndicate",
		"Full Stack Forum",
		"Code Crafters Lounge",
		"BioHackers Hub",
		"Robotics Lab Society",
		"SpaceTech ThinkTank",
		"Future Builders Union",
		"Virtual Warriors Arena",
		"Pixel Knights Guild",
		"Console Kings Circle",
		"Indie Dev Dungeon",
		"Esports Empire",
		"The Literary League",
		"Mindful Readers Club",
		"Polyglot Practice Group",
		"STEM Scholars Spot",
		"Writing Wizards Workshop",
		"Green Planet Society",
		"Digital Nomads Network",
		"Crypto Pioneers Circle",
		"Makers & Builders Den",
		"Young Entrepreneurs Lounge",
		"The Philosophy Café",
		"Mind & Meditation Circle",
		"Pet Lovers Community",
		"Photography Playground",
		"Local Historians Club",
		"DIY Dreamers",
		"Parenting Support Squad",
		"Board Game Tavern",
		"Home Brewers Union",
		"Eco Warriors Forum",
		"Urban Gardeners Club",
		"Freelancers & Founders",
		"Budget Travelers Network",
		"The Debate Arena",
		"Generative Art Collective",
	}
	var communities []models.Community
	for i := 0; i < 100; i++ {
		baseName := predefinedCommunityNames[i%len(predefinedCommunityNames)]
		prefix := faker.Word()
		communityName := prefix + " " + baseName
		description := faker.Sentence()
		rules := faker.Sentence()
		community := models.Community{
			Name:        communityName,
			Description: truncateString(description, 300),
			LogoURL:     "https://picsum.photos/200",
			BannerURL:   "https://picsum.photos/300/200",
			Rules:       truncateString(rules, 300),
		}
		communities = append(communities, community)
	}
	if err := db.Create(&communities).Error; err != nil {
		logger.Fatal("Failed to seed communities", zap.Error(err))
	}
	logger.Info("Seeded Communities.")

	var mappings []models.CommunityCategoryMapping
	if len(categories) > 0 && len(communities) > 0 {
		for _, community := range communities {
			numMappingsSlice, err := faker.RandomInt(1, 3, 1)
			if err != nil {
				logger.Fatal("Failed to generate numMappings", zap.Error(err))
			}
			numMappings := numMappingsSlice[0]
			assignedCategories := make(map[string]bool)
			for i := 0; i < numMappings; i++ {
				if len(categories) == 0 {
					break
				}
				categoryIndexSlice, err := faker.RandomInt(0, len(categories)-1, 1)
				if err != nil {
					logger.Fatal("Failed to generate categoryIndex", zap.Error(err))
				}
				categoryIndex := categoryIndexSlice[0]
				categoryID := categories[categoryIndex].ID
				if !assignedCategories[categoryID.String()] {
					mapping := models.CommunityCategoryMapping{
						CommunityID: community.ID,
						CategoryID:  categoryID,
					}
					mappings = append(mappings, mapping)
					assignedCategories[categoryID.String()] = true
				}
			}
		}
		if len(mappings) > 0 {
			if err := db.Create(&mappings).Error; err != nil {
				logger.Fatal("Failed to seed community category mappings", zap.Error(err))
			}
			logger.Info("Seeded Community Category Mappings.")
		}
	} else {
		logger.Info("Skipping community category mappings due to no categories or communities.")
	}

	if len(communities) > 0 && len(userUUIDs) > 0 {
		var members []models.CommunityMember
		roles := []string{"admin", "moderator", "member"}
		for _, community := range communities {
			numMembersSlice, err := faker.RandomInt(50, 150, 1)
			if err != nil {
				logger.Fatal("Failed to generate numMembers", zap.Error(err))
			}
			numMembers := numMembersSlice[0]
			assignedUsersInCommunity := make(map[uuid.UUID]bool) // Keep track of users in the current community

			for i := 0; i < numMembers; i++ {
				if len(userUUIDs) == 0 {
					break
				}
				// Break if all available users have been added to this community
				if len(assignedUsersInCommunity) >= len(userUUIDs) {
					break
				}

				var userID uuid.UUID
				var userIndex int
				// Try to find a user not already in this community
				for attempts := 0; attempts < len(userUUIDs)*2; attempts++ { // Limit attempts to avoid infinite loop
					userIndexSlice, err := faker.RandomInt(0, len(userUUIDs)-1, 1)
					if err != nil {
						logger.Fatal("Failed to generate userIndex for members", zap.Error(err))
					}
					userIndex = userIndexSlice[0]
					potentialUserID := userUUIDs[userIndex]
					if !assignedUsersInCommunity[potentialUserID] {
						userID = potentialUserID
						break
					}
				}

				if userID == uuid.Nil { // Could not find an unassigned user for this community slot
					continue // Skip this member slot
				}

				roleIndexSlice, err := faker.RandomInt(0, len(roles)-1, 1)
				if err != nil {
					logger.Fatal("Failed to generate roleIndex for members", zap.Error(err))
				}
				roleIndex := roleIndexSlice[0]

				member := models.CommunityMember{
					CommunityID: community.ID,
					UserID:      userID,
					Role:        roles[roleIndex],
				}
				members = append(members, member)
				assignedUsersInCommunity[userID] = true // Mark user as assigned for this community
			}
		}
		if len(members) > 0 {
			if err := db.Create(&members).Error; err != nil {
				logger.Fatal("Failed to seed community members", zap.Error(err))
			}
			logger.Info("Seeded Community Members.")
		}
	} else {
		logger.Info("Skipping community members seeding due to no communities or (valid/available) user UUIDs.")
	}

	if len(communities) > 0 && len(userUUIDs) > 0 {
		var joinRequests []models.CommunityJoinRequest
		statuses := []string{"Pending", "Approved", "Rejected"}
		assignedRequests := make(map[string]bool) 

		for i := 0; i < 500; i++ { 
			if len(communities) == 0 || len(userUUIDs) == 0 {
				break
			}

			communityIndexSlice, err := faker.RandomInt(0, len(communities)-1, 1)
			if err != nil {
				logger.Fatal("Failed to generate communityIndex for join requests", zap.Error(err))
			}
			communityIndex := communityIndexSlice[0]

			userIndexSlice, err := faker.RandomInt(0, len(userUUIDs)-1, 1)
			if err != nil {
				logger.Fatal("Failed to generate userIndex for join requests", zap.Error(err))
			}
			userIndex := userIndexSlice[0]

			statusIndexSlice, err := faker.RandomInt(0, len(statuses)-1, 1)
			if err != nil {
				logger.Fatal("Failed to generate statusIndex for join requests", zap.Error(err))
			}
			statusIndex := statusIndexSlice[0]

			key := userUUIDs[userIndex].String() + "-" + communities[communityIndex].ID.String()
			if assignedRequests[key] {
				continue 
			}

			request := models.CommunityJoinRequest{
				CommunityID: communities[communityIndex].ID,
				UserID:      userUUIDs[userIndex],
				Status:      statuses[statusIndex],
			}
			joinRequests = append(joinRequests, request)
			assignedRequests[key] = true
		}

		if len(joinRequests) > 0 {
			if err := db.Create(&joinRequests).Error; err != nil {
				logger.Fatal("Failed to seed community join requests", zap.Error(err))
			}
			logger.Info("Seeded Community Join Requests.")
		}
	} else {
		logger.Info("Skipping community join requests seeding due to no communities or (valid/available) user UUIDs.")
	}

	logger.Info("Database seeding completed successfully.")
}
