package db

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"time"

	community_service "github.com/Acad600-TPA/WEB-PL-242/proto/community"
	pb "github.com/Acad600-TPA/WEB-PL-242/proto/user"
	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/internal/client"
	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/internal/models"
	faker "github.com/go-faker/faker/v4"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func Seed(communityClient community_service.CommunityServiceClient) {
	db := GetDB()
	if db == nil {
		log.Println("Database connection is nil, cannot seed data.")
		return
	}

	var threadCount int64
	db.Model(&models.Thread{}).Count(&threadCount)

	if threadCount > 0 {
		log.Println("Threads table is not empty. Skipping content seeding.")
		return
	}

	log.Println("Threads table is empty. Starting database seeding...")

	userIDs := getAllUserIDs()
	if len(userIDs) == 0 {
		log.Println("No users found, cannot seed thread data effectively.")
	}

	categories := seedCategories(db)
	hashtags := seedHashtags(db)
	threads := seedThreadsAndRepliesWithHashtags(db, categories, hashtags, userIDs, communityClient)
	seedPollsAndVotes(db, threads, userIDs)
	seedThreadData(db, threads, userIDs, communityClient)

	log.Println("Database seeding completed.")
}

func getAllUserIDs() []uuid.UUID {
	userClient, conn, err := client.NewUserServiceClient()
	if err != nil {
		return nil
	}
	defer conn.Close()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()
	resp, err := userClient.GetAllUsers(ctx, &pb.GetAllUsersRequest{})
	if err != nil {
		return nil
	}
	userIDs := make([]uuid.UUID, 0, len(resp.Users))
	for _, user := range resp.Users {
		userID, err := uuid.Parse(user.Id)
		if err == nil {
			userIDs = append(userIDs, userID)
		}
	}
	return userIDs
}

func seedCategories(db *gorm.DB) map[string]models.ThreadCategory {
	log.Println("Seeding categories...")
	categories := []string{
		"Technology", "Sports", "Food", "Travel", "News",
		"Gaming", "Fashion", "Entertainment", "Politics", "Health",
		"Education", "Business", "Science", "Art", "Music",
	}

	categoryMap := make(map[string]models.ThreadCategory)

	for _, catName := range categories {
		category := models.ThreadCategory{
			CategoryName: catName,
		}
		result := db.FirstOrCreate(&category, models.ThreadCategory{CategoryName: catName})
		if result.Error != nil {
			log.Printf("Error seeding category %s: %v\n", catName, result.Error)
		} else {
			categoryMap[catName] = category
			log.Printf("Category ensured: %s\n", catName)
		}
	}

	return categoryMap
}

func seedHashtags(db *gorm.DB) map[string]models.Hashtag {
	log.Println("Seeding hashtags...")
	hashtags := []string{"#GoLang", "#Programming", "#WebDev", "#AI", "#Svelte", "#React", "#OpenAI", "#Cloud", "#Docker", "#Kubernetes"}
	hashtagMap := make(map[string]models.Hashtag)
	for _, tag := range hashtags {
		hashtag := models.Hashtag{Text: tag}
		result := db.FirstOrCreate(&hashtag, models.Hashtag{Text: tag})
		if result.Error != nil {
			log.Printf("Error seeding hashtag %s: %v\n", tag, result.Error)
		} else {
			hashtagMap[tag] = hashtag
			log.Printf("Hashtag ensured: %s\n", tag)
		}
	}
	return hashtagMap
}

func seedThreadsAndRepliesWithHashtags(db *gorm.DB, categories map[string]models.ThreadCategory, hashtags map[string]models.Hashtag, userIDs []uuid.UUID, communityClient community_service.CommunityServiceClient) []models.Thread { // Add userIDs parameter
	log.Println("Seeding threads, replies, and hashtags...")
	numThreadsPerUser := 10
	numRepliesPerThread := 5
	var allThreads []models.Thread
	var techCategory, sportsCategory models.ThreadCategory
	if cat, ok := categories["Technology"]; ok {
		techCategory = cat
	}
	if cat, ok := categories["Sports"]; ok {
		sportsCategory = cat
	}

	response, err := communityClient.GetAllCommunities(context.Background(), &community_service.GetAllCommunitiesRequest{})
	if err != nil {
		log.Printf("Error getting all communities: %s\n", err)
		return nil // or handle accordingly
	}

	var communityIDs []uuid.UUID
	for _, c := range response.Communities {
		id, err := uuid.Parse(c.Id)
		if err != nil {
			log.Printf("Invalid community ID: %s\n", c.Id)
			continue
		}
		communityIDs = append(communityIDs, id)
	}

	for _, userID := range userIDs {
		for j := 0; j < numThreadsPerUser; j++ {
			var communityID *uuid.UUID
			if rand.Intn(5) == 0 && len(communityIDs) > 0 {
				randomCommunityID := communityIDs[rand.Intn(len(communityIDs))]
				communityID = &randomCommunityID
			}

			thread := models.Thread{
				UserID:          userID,
				CommunityID:     communityID,
				Content:         randomContent(),
				ReplyPermission: randomReplyPermission(),
				CreatedAt:       randomTimePastYear(),
				UpdatedAt:       time.Now(),
			}
			if result := db.Create(&thread); result.Error != nil {
				log.Printf("Error creating thread for user %s: %v\n", userID, result.Error)
				continue
			}
			allThreads = append(allThreads, thread)
			associatedCategories := []*models.ThreadCategory{}
			if rand.Intn(5) == 0 && techCategory.ID != uuid.Nil {
				associatedCategories = append(associatedCategories, &techCategory)
			}
			if rand.Intn(5) == 1 && sportsCategory.ID != uuid.Nil {
				associatedCategories = append(associatedCategories, &sportsCategory)
			}
			if len(associatedCategories) > 0 {
				_ = db.Model(&thread).Association("Categories").Append(associatedCategories)
			}
			if len(hashtags) > 0 {
				for _, h := range hashtags {
					if rand.Intn(4) == 0 {
						th := models.ThreadHashtag{
							ThreadID:  thread.ID,
							HashtagID: h.ID,
							CreatedAt: time.Now(),
							UpdatedAt: time.Now(),
						}
						_ = db.Create(&th)
					}
				}
			}
			for k := 0; k < numRepliesPerThread; k++ {
				replyUserID := userIDs[rand.Intn(len(userIDs))]
				reply := models.Thread{
					UserID:          replyUserID,
					ParentThreadID:  &thread.ID,
					CommunityID:     thread.CommunityID,
					Content:         randomContent(),
					ReplyPermission: models.Everyone,
					CreatedAt:       randomTimeBetween(thread.CreatedAt, time.Now()),
					UpdatedAt:       time.Now(),
				}
				_ = db.Create(&reply)
			}

			numMedia := rand.Intn(5)
			for m := 0; m < numMedia; m++ {
				media := models.ThreadMedia{
					ThreadID:  thread.ID,
					MediaType: randomMediaType(),
					MediaURL:  fmt.Sprintf("https://picsum.photos/seed/%s%d/400/300", thread.ID.String(), m),
					CreatedAt: randomTimeBetween(thread.CreatedAt, time.Now()),
					UpdatedAt: time.Now(),
				}
				_ = db.Create(&media)
			}
		}
	}
	log.Printf("Seeded threads, replies, and hashtags for %d users.", len(userIDs))
	return allThreads
}

func seedPollsAndVotes(db *gorm.DB, threads []models.Thread, userIDs []uuid.UUID) {
	log.Println("Seeding polls and votes...")
	for i, thread := range threads {
		if i%4 == 0 {
			poll := models.Poll{
				ThreadID:        thread.ID,
				EndsAt:          randomTimeBetween(thread.CreatedAt, thread.CreatedAt.Add(7*24*time.Hour)),
				ReplyPermission: randomReplyPermission(),
				CreatedAt:       thread.CreatedAt,
				UpdatedAt:       time.Now(),
			}
			if err := db.Create(&poll).Error; err != nil {
				log.Printf("Error creating poll for thread %s: %v\n", thread.ID, err)
				continue
			}
			options := []string{"Option 1", "Option 2", "Option 3"}
			var pollOptions []models.PollOption
			for _, opt := range options {
				option := models.PollOption{
					PollID:     poll.ID,
					OptionText: opt,
					CreatedAt:  poll.CreatedAt,
					UpdatedAt:  time.Now(),
				}
				if err := db.Create(&option).Error; err == nil {
					pollOptions = append(pollOptions, option)
				}
			}
			for _, userID := range userIDs {
				if rand.Intn(3) == 0 && len(pollOptions) > 0 {
					opt := pollOptions[rand.Intn(len(pollOptions))]
					vote := models.PollVote{
						UserID:    userID,
						PollID:    poll.ID,
						OptionID:  opt.ID,
						CreatedAt: time.Now(),
						UpdatedAt: time.Now(),
					}
					_ = db.Create(&vote)
				}
			}
		}
	}
}

func seedThreadData(db *gorm.DB, threads []models.Thread, userIDs []uuid.UUID, communityClient community_service.CommunityServiceClient) {
	log.Println("Seeding likes, reposts, and bookmarks...")
	if len(userIDs) == 0 || len(threads) == 0 {
		log.Println("Cannot seed interactions: No users or threads available.")
		return
	}

	likeProbability := 2
	repostProbability := 4
	bookmarkProbability := 6

	for _, thread := range threads {
		for _, userID := range userIDs {
			if rand.Intn(likeProbability) == 0 {
				like := models.Like{
					UserID:    userID,
					ThreadID:  thread.ID,
					CreatedAt: randomTimeBetween(thread.CreatedAt, time.Now()),
					UpdatedAt: time.Now(),
				}
				_ = db.Create(&like)
			}

			if rand.Intn(repostProbability) == 0 && userID != thread.UserID {
				repost := models.Repost{
					UserID:    userID,
					ThreadID:  thread.ID,
					CreatedAt: randomTimeBetween(thread.CreatedAt, time.Now()),
					UpdatedAt: time.Now(),
				}
				_ = db.Create(&repost)
			}

			if rand.Intn(bookmarkProbability) == 0 {
				bookmark := models.Bookmark{
					UserID:    userID,
					ThreadID:  thread.ID,
					CreatedAt: randomTimeBetween(thread.CreatedAt, time.Now()),
					UpdatedAt: time.Now(),
				}
				_ = db.Create(&bookmark)
			}
		}
	}

	response, err := communityClient.GetAllCommunities(context.Background(), &community_service.GetAllCommunitiesRequest{})
	if err != nil {
		log.Printf("Error getting all communities: %s\n", err)
		return
	}

	var communityIDs []uuid.UUID
	for _, c := range response.Communities {
		id, err := uuid.Parse(c.Id)
		if err != nil {
			log.Printf("Invalid community ID: %s\n", c.Id)
			continue
		}
		communityIDs = append(communityIDs, id)
	}

	adCount := 1500
	for i := 0; i < adCount; i++ {
		var communityID *uuid.UUID
		if rand.Intn(10) == 0 && len(communityIDs) > 0 {
			randomCommunityID := communityIDs[rand.Intn(len(communityIDs))]
			communityID = &randomCommunityID
		}

		adThread := models.Thread{
			UserID:          userIDs[rand.Intn(len(userIDs))],
			CommunityID:     communityID,
			Content:         "[AD] " + randomContent(),
			ReplyPermission: models.Everyone,
			IsAdvertisement: true,
			CreatedAt:       randomTimePastYear(),
			UpdatedAt:       time.Now(),
		}
		if result := db.Create(&adThread); result.Error != nil {
			log.Printf("Error creating advertisement thread: %v\n", result.Error)
		} else {
			log.Printf("Seeded advertisement thread: %s (Community: %v)\n", adThread.ID, adThread.CommunityID)

			numMedia := rand.Intn(5)
			for m := 0; m < numMedia; m++ {
				media := models.ThreadMedia{
					ThreadID:  adThread.ID,
					MediaType: randomMediaType(),
					MediaURL:  fmt.Sprintf("https://picsum.photos/seed/%s%d/400/300", adThread.ID.String(), m),
					CreatedAt: randomTimeBetween(adThread.CreatedAt, time.Now()),
					UpdatedAt: time.Now(),
				}
				_ = db.Create(&media)
			}
		}
	}
	log.Println("Seeded likes, reposts, and bookmarks.")
}

func randomContent() string {
	content := faker.Paragraph()
	if len(content) > 255 {
		content = content[:253]
	}
	return content
}

func randomReplyPermission() models.ReplyPermission {
	permissions := []models.ReplyPermission{models.Everyone, models.Following, models.Verified}
	return permissions[rand.Intn(len(permissions))]
}

func randomTimePastYear() time.Time {
	daysAgo := rand.Intn(365)
	return time.Now().Add(-time.Duration(daysAgo) * 24 * time.Hour)
}

func randomTimeBetween(start, end time.Time) time.Time {
	diff := end.Sub(start)
	if diff <= 0 {
		return start
	}
	add := time.Duration(rand.Int63n(int64(diff)))
	return start.Add(add)
}

func randomMediaType() models.MediaType {
	types := []models.MediaType{models.Image, models.GIF, models.Video}
	return types[rand.Intn(len(types))]
}
