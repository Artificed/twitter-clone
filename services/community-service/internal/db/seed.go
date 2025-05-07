package db

import (
	"log"

	"github.com/Acad600-TPA/WEB-PL-242/services/community-service/internal/models"
	"github.com/go-faker/faker/v4"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Helper function to truncate strings to a max length
func truncateString(str string, maxLength int) string {
	if len(str) > maxLength {
		// Consider rune-based truncation for multi-byte character safety if needed
		return str[:maxLength]
	}
	return str
}

func isSeeded(db *gorm.DB) bool {
	var count int64
	db.Model(&models.CommunityCategory{}).Count(&count)
	return count > 0
}

func SeedData() {
	db := GetDB()

	if isSeeded(db) {
		log.Println("Database already seeded. Skipping seeding process.")
		return
	}

	log.Println("Seeding database...")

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
		log.Fatalf("Failed to seed community categories: %v", err)
	}
	log.Println("Seeded Community Categories.")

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
	for i := 0; i < 200; i++ {
		baseName := predefinedCommunityNames[i%len(predefinedCommunityNames)]
		prefix := faker.Word()
		communityName := prefix + " " + baseName
		description := faker.Sentence()
		rules := faker.Sentence()
		community := models.Community{
			Name:        communityName,
			Description: truncateString(description, 300),
			LogoURL:     faker.URL(),
			BannerURL:   faker.URL(),
			Rules:       truncateString(rules, 300),
		}
		communities = append(communities, community)
	}
	if err := db.Create(&communities).Error; err != nil {
		log.Fatalf("Failed to seed communities: %v", err)
	}
	log.Println("Seeded Communities.")

	var mappings []models.CommunityCategoryMapping
	if len(categories) > 0 && len(communities) > 0 {
		for _, community := range communities {
			numMappingsSlice, err := faker.RandomInt(1, 3, 1)
			if err != nil {
				log.Fatalf("Failed to generate numMappings: %v", err)
			}
			numMappings := numMappingsSlice[0]
			assignedCategories := make(map[string]bool)
			for i := 0; i < numMappings; i++ {
				if len(categories) == 0 {
					break
				}
				categoryIndexSlice, err := faker.RandomInt(0, len(categories)-1, 1)
				if err != nil {
					log.Fatalf("Failed to generate categoryIndex: %v", err)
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
				log.Fatalf("Failed to seed community category mappings: %v", err)
			}
			log.Println("Seeded Community Category Mappings.")
		}
	} else {
		log.Println("Skipping community category mappings due to no categories or communities.")
	}

	userUUIDs := make([]uuid.UUID, 5)
	for i := 0; i < 5; i++ {
		parsedUUID, err := uuid.Parse(faker.UUIDHyphenated())
		if err != nil {
			log.Fatalf("Failed to generate and parse fake UUID for seeding: %v", err)
		}
		userUUIDs[i] = parsedUUID
	}

	if len(communities) > 0 && len(userUUIDs) > 0 {
		var members []models.CommunityMember
		roles := []string{"admin", "moderator", "member"}
		for _, community := range communities {
			numMembersSlice, err := faker.RandomInt(1, 5, 1)
			if err != nil {
				log.Fatalf("Failed to generate numMembers: %v", err)
			}
			numMembers := numMembersSlice[0]
			for i := 0; i < numMembers; i++ {
				if len(userUUIDs) == 0 {
					break
				} // Should not happen
				userIndexSlice, err := faker.RandomInt(0, len(userUUIDs)-1, 1)
				if err != nil {
					log.Fatalf("Failed to generate userIndex for members: %v", err)
				}
				userIndex := userIndexSlice[0]

				roleIndexSlice, err := faker.RandomInt(0, len(roles)-1, 1)
				if err != nil {
					log.Fatalf("Failed to generate roleIndex for members: %v", err)
				}
				roleIndex := roleIndexSlice[0]

				member := models.CommunityMember{
					CommunityID: community.ID,
					UserID:      userUUIDs[userIndex],
					Role:        roles[roleIndex],
				}
				members = append(members, member)
			}
		}
		if len(members) > 0 {
			if err := db.Create(&members).Error; err != nil {
				log.Fatalf("Failed to seed community members: %v", err)
			}
			log.Println("Seeded Community Members.")
		}
	} else {
		log.Println("Skipping community members seeding due to no communities or generated user UUIDs.")
	}

	if len(communities) > 0 && len(userUUIDs) > 0 {
		var joinRequests []models.CommunityJoinRequest
		statuses := []string{"pending", "approved", "rejected"}
		for i := 0; i < 5; i++ {
			if len(communities) == 0 || len(userUUIDs) == 0 {
				break
			}
			communityIndexSlice, err := faker.RandomInt(0, len(communities)-1, 1)
			if err != nil {
				log.Fatalf("Failed to generate communityIndex for join requests: %v", err)
			}
			communityIndex := communityIndexSlice[0]

			userIndexSlice, err := faker.RandomInt(0, len(userUUIDs)-1, 1)
			if err != nil {
				log.Fatalf("Failed to generate userIndex for join requests: %v", err)
			}
			userIndex := userIndexSlice[0]

			statusIndexSlice, err := faker.RandomInt(0, len(statuses)-1, 1)
			if err != nil {
				log.Fatalf("Failed to generate statusIndex for join requests: %v", err)
			}
			statusIndex := statusIndexSlice[0]

			request := models.CommunityJoinRequest{
				CommunityID: communities[communityIndex].ID,
				UserID:      userUUIDs[userIndex],
				Status:      statuses[statusIndex],
			}
			joinRequests = append(joinRequests, request)
		}
		if len(joinRequests) > 0 {
			if err := db.Create(&joinRequests).Error; err != nil {
				log.Fatalf("Failed to seed community join requests: %v", err)
			}
			log.Println("Seeded Community Join Requests.")
		}
	} else {
		log.Println("Skipping community join requests seeding due to no communities or generated user UUIDs.")
	}

	log.Println("Database seeding completed successfully.")
}
