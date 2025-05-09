package router

import (
	"github.com/Acad600-TPA/WEB-PL-242/api-gateway/config"
	"github.com/Acad600-TPA/WEB-PL-242/api-gateway/docs"
	"github.com/Acad600-TPA/WEB-PL-242/api-gateway/internal/client/auth"
	"github.com/Acad600-TPA/WEB-PL-242/api-gateway/internal/client/user"
	"github.com/Acad600-TPA/WEB-PL-242/api-gateway/internal/handlers"
	"github.com/Acad600-TPA/WEB-PL-242/api-gateway/internal/middleware"
	auth_service "github.com/Acad600-TPA/WEB-PL-242/proto/auth"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title API Gateway
// @version 1.0
// @description API Gateway for WEB-PL-242
// @host localhost:8080
// @BasePath /
// @schemes http https

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and the access token. Example: "Bearer {token}"

// @securityDefinitions.apikey RefreshTokenAuth
// @in header
// @name X-Refresh-Token
// @description The refresh token. Used primarily for the /auth/refresh endpoint.
func NewRouter(userHandler *handlers.UserHandler, authHandler *handlers.AuthHandler, contentHandler *handlers.ContentHandler, chatHandler *handlers.ChatHandler, communityHandler *handlers.CommunityHandler, authClient auth.Client, userClient user.Client, authServiceClient auth_service.AuthServiceClient) *gin.Engine {
	router := gin.Default()

	conf := config.GetInstance()
	corsConfig := cors.New(cors.Config{
		AllowOrigins:     []string{conf.FrontendUrl, "http://localhost:8080"},
		AllowMethods:     []string{"GET", "POST", "DELETE", "PATCH", "PUT"},
		AllowHeaders:     []string{"Content-Type", "Authorization", "X-Refresh-Token"},
		ExposeHeaders:    []string{"X-New-Auth-Token", "X-New-Refresh-Token"},
		AllowCredentials: true,
	})

	router.Use(corsConfig)

	websocketHandler := handlers.NewWebsocketHandler(conf, authServiceClient)
	router.GET("/ws/chat", websocketHandler.HandleChatConnection)

	guestRoutes := router.Group("/")
	guestRoutes.Use(middleware.AuthNotRequiredMiddleware(authClient))
	{
		guestRoutes.POST("/register", userHandler.RegisterUser)
		guestRoutes.POST("/auth/login", authHandler.LoginUser)
		guestRoutes.POST("/auth/get-otp", authHandler.GetOtp)
		guestRoutes.GET("/auth/google/login", authHandler.InitiateGoogleAuth)
		guestRoutes.GET("/:user_id/security-question", userHandler.GetSecurityQuestionByUserID)
		router.GET("/users/verify-email", userHandler.VerifyEmail)
		router.POST("/users/verify-security-answer", userHandler.VerifySecurityAnswer)
		router.PATCH("/users/update-password", userHandler.UpdatePassword)
	}

	router.GET("/find-user-by-username/:username", userHandler.FindUserByUsername)
	router.GET("/find-user-by-id/:id", userHandler.FindUserById)

	authRoutes := router.Group("/auth")
	{
		authRoutes.POST("/refresh", authHandler.RefreshToken)
		authRoutes.GET("/google/callback", authHandler.GoogleAuthCallback)
	}

	protected := router.Group("/")
	protected.Use(middleware.AuthRequiredMiddleware(authClient))
	{
		contentRoutes := protected.Group("/content")
		{
			contentRoutes.GET("/threads", contentHandler.GetThreadDisplays)
			contentRoutes.GET("/categories", contentHandler.GetCategories)
			contentRoutes.POST("/create-thread", contentHandler.CreateThread)
			contentRoutes.GET("/trending-hashtags", contentHandler.GetTrendingHashtags)
			contentRoutes.GET("/threads/:thread_id", contentHandler.GetThreadDetails)
			contentRoutes.DELETE("/threads/:thread_id", contentHandler.DeleteThread)

			contentRoutes.GET("/top-community-threads", contentHandler.GetTopCommunityThreads)
			contentRoutes.GET("/community-media-items", contentHandler.GetCommunityMediaItems)
			contentRoutes.GET("/latest-community-threads", contentHandler.GetLatestCommunityThreads)

			interactionRoutes := contentRoutes.Group("/threads")
			{
				interactionRoutes.POST("/like", contentHandler.LikeThread)
				interactionRoutes.POST("/unlike", contentHandler.UnlikeThread)
				interactionRoutes.POST("/repost", contentHandler.RepostThread)
				interactionRoutes.POST("/unrepost", contentHandler.UnrepostThread)
				interactionRoutes.POST("/bookmark", contentHandler.BookmarkThread)
				interactionRoutes.POST("/unbookmark", contentHandler.UnbookmarkThread)
			}
		}

		userRoutes := protected.Group("/users")
		{
			userRoutes.GET("/all", userHandler.GetAllUsers)
			userRoutes.GET("/me", userHandler.GetCurrentUserProfile)
			userRoutes.POST("/update-profile", userHandler.UpdateUser)
			userRoutes.GET("/suggested", userHandler.GetSuggestedUsers)
			userRoutes.GET("/profile/:user_id", userHandler.GetUserProfile)

			userRoutes.PATCH("/me/pin", userHandler.UpdateUserPinnedItem)

			settingsRoutes := userRoutes.Group("/me/settings")
			{
				settingsRoutes.GET("/all", userHandler.GetUserSettings)
				settingsRoutes.PATCH("/privacy", userHandler.ToggleAccountPrivacy)
				settingsRoutes.PATCH("/activation", userHandler.ToggleAccountActivation)

				notifyRoutes := settingsRoutes.Group("/notify")
				{
					notifyRoutes.PATCH("/like", userHandler.ToggleNotifyOnLike)
					notifyRoutes.PATCH("/repost", userHandler.ToggleNotifyOnRepost)
					notifyRoutes.PATCH("/follow", userHandler.ToggleNotifyOnFollow)
					notifyRoutes.PATCH("/mention", userHandler.ToggleNotifyOnMention)
					notifyRoutes.PATCH("/community", userHandler.ToggleNotifyOnCommunity)
				}
			}

			userRoutes.GET("/:user_id/posts", contentHandler.GetUserPosts)
			userRoutes.GET("/:user_id/replies", contentHandler.GetUserReplies)
			userRoutes.GET("/:user_id/likes", contentHandler.GetUserLikedThreads)
			userRoutes.GET("/:user_id/media", contentHandler.GetUserThreadsWithMedia)
			userRoutes.GET("/:user_id/bookmarks", contentHandler.GetUserBookmarkedThreads)

			userRoutes.POST("/:target_user_id/toggle-follow", userHandler.ToggleFollow)
			userRoutes.POST("/:target_user_id/toggle-block", userHandler.ToggleBlock)
			userRoutes.POST("/:target_user_id/report", userHandler.ReportUser)

			userRoutes.GET("/all/details", userHandler.GetAllUserDetails)
			userRoutes.PATCH("/:user_id/ban", userHandler.UpdateUserBan)

			userRoutes.GET("/get-all-premium-requests", userHandler.GetAllPremiumRequestsHandler)
			userRoutes.POST("/approve-premium", userHandler.ApprovePremiumRequestHandler)
			userRoutes.POST("/reject-premium", userHandler.RejectPremiumRequestHandler)

			premiumRoutes := userRoutes.Group("/me/premium")
			{
				premiumRoutes.POST("/request", userHandler.CreatePremiumRequestHandler)
			}

			userRoutes.GET("/me/blocked-users", userHandler.GetBlockedUserSummariesAPI)
		}

		communityRoutes := protected.Group("/communities")
		{
			communityRoutes.GET("/joined", communityHandler.GetJoinedCommunities)
			communityRoutes.GET("/pending", communityHandler.GetPendingJoinCommunities)
			communityRoutes.GET("/all", communityHandler.GetAllCommunities)
			communityRoutes.GET("/categories", communityHandler.GetAllCommunityCategories)
			communityRoutes.POST("/join-request", communityHandler.CreateJoinRequest)

			communityRoutes.GET("/details/:community_id", communityHandler.GetCommunityDetails)
			communityRoutes.GET("/members/:community_id", communityHandler.GetCommunityMembers)
			communityRoutes.POST("/promote", communityHandler.PromoteMember)
			communityRoutes.POST("/demote", communityHandler.DemoteModerator)
			communityRoutes.POST("/join-requests/status", communityHandler.UpdateJoinRequestStatus)
			communityRoutes.GET("/top-members/:community_id", communityHandler.GetTopMembers)
			communityRoutes.GET("/about/:community_id", communityHandler.GetCommunityAbout)
			communityRoutes.GET("/join-requests/:community_id", communityHandler.GetJoinRequests)

			communityRoutes.GET("/community-category", communityHandler.GetCommunityCategory)
			communityRoutes.POST("/proposals", communityHandler.CreateCommunityProposal)
			communityRoutes.GET("/proposals", communityHandler.GetCommunityProposal)
			communityRoutes.PATCH("/proposals/:proposal_id/status", communityHandler.UpdateCommunityProposal)
		}

		chatRoutes := protected.Group("/chats")
		{
			chatRoutes.GET("/:chat_id/participants", chatHandler.GetChatParticipants)
			chatRoutes.POST("/:chat_id/media", chatHandler.UploadMedia)
		}
	}

	docs.SwaggerInfo.Title = "API Gateway"
	docs.SwaggerInfo.Description = "API Gateway for WEB-PL-242"
	docs.SwaggerInfo.Version = "1.0"
	docs.SwaggerInfo.Host = "localhost:8080"
	docs.SwaggerInfo.BasePath = ""
	docs.SwaggerInfo.Schemes = []string{"http", "https"}

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	return router
}
