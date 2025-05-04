package router

import (
	"log"               // Add log import
	"net/http"          // Add http import
	"net/http/httputil" // Add httputil import
	"net/url"           // Add url import

	"github.com/Acad600-TPA/WEB-PL-242/api-gateway/config"
	"github.com/Acad600-TPA/WEB-PL-242/api-gateway/docs"
	"github.com/Acad600-TPA/WEB-PL-242/api-gateway/internal/client/auth"
	"github.com/Acad600-TPA/WEB-PL-242/api-gateway/internal/handlers"
	"github.com/Acad600-TPA/WEB-PL-242/api-gateway/internal/middleware"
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
func NewRouter(userHandler *handlers.UserHandler, authHandler *handlers.AuthHandler, contentHandler *handlers.ContentHandler, authClient auth.Client) *gin.Engine {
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

	// --- WebSocket Proxy Setup ---
	chatServiceURLString := "http://" + conf.ChatServiceAddress // Use http, proxy handles upgrade
	chatServiceURL, err := url.Parse(chatServiceURLString)
	if err != nil {
		log.Fatalf("Failed to parse chat service URL: %v", err)
	}
	log.Printf("Proxying WebSocket requests to: %s", chatServiceURL.String())

	proxy := httputil.NewSingleHostReverseProxy(chatServiceURL)

	proxy.Director = func(req *http.Request) {
		userID, exists := req.Context().Value("user_id").(string)
		if !exists {
			log.Println("Warning: userID not found in context for WebSocket proxy")
		} else {
			req.Header.Set("X-User-Id", userID)
			log.Printf("Forwarding WebSocket request for user %s to %s", userID, chatServiceURL)
		}

		req.URL.Scheme = chatServiceURL.Scheme
		req.URL.Host = chatServiceURL.Host
		req.URL.Path = "/ws"
		req.Host = chatServiceURL.Host 

		if req.Header.Get("Connection") == "Upgrade" && req.Header.Get("Upgrade") == "websocket" {
			log.Println("Proxying WebSocket upgrade request")
		} else {
			log.Println("Proxying standard HTTP request (or non-upgrade request)")
		}
	}

	// Optional: Modify response (e.g., remove unwanted headers)
	// proxy.ModifyResponse = func(res *http.Response) error { ... }

	// Optional: Custom error handler
	// proxy.ErrorHandler = func(rw http.ResponseWriter, req *http.Request, err error) { ... }

	websocketProxyHandler := func(c *gin.Context) {
		proxy.ServeHTTP(c.Writer, c.Request.WithContext(c.Request.Context()))
	}
	// --- End WebSocket Proxy Setup ---

	guestRoutes := router.Group("/")
	guestRoutes.Use(middleware.AuthNotRequiredMiddleware(authClient))
	{
		guestRoutes.POST("/register", userHandler.RegisterUser)
		guestRoutes.POST("/auth/login", authHandler.LoginUser)
		guestRoutes.POST("/auth/get-otp", authHandler.GetOtp)
		guestRoutes.GET("/auth/google/login", authHandler.InitiateGoogleAuth)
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
		protected.GET("/ws/chat", websocketProxyHandler)

		contentRoutes := protected.Group("/content")
		{
			contentRoutes.GET("/threads", contentHandler.GetThreadDisplays)
			contentRoutes.GET("/categories", contentHandler.GetCategories)
			contentRoutes.POST("/create-thread", contentHandler.CreateThread)
			contentRoutes.GET("/trending-hashtags", contentHandler.GetTrendingHashtags)
			contentRoutes.GET("/threads/:thread_id", contentHandler.GetThreadDetails)
			contentRoutes.DELETE("/threads/:thread_id", contentHandler.DeleteThread)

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
			userRoutes.GET("/me", userHandler.GetCurrentUserProfile)
			userRoutes.POST("/update-profile", userHandler.UpdateUser)
			userRoutes.GET("/suggested", userHandler.GetSuggestedUsers)
			userRoutes.GET("/profile/:user_id", userHandler.GetUserProfile)

			userRoutes.PATCH("/me/pin", userHandler.UpdateUserPinnedItem)

			// User Content Routes (handled by ContentHandler)
			userRoutes.GET("/:user_id/posts", contentHandler.GetUserPosts)
			userRoutes.GET("/:user_id/replies", contentHandler.GetUserReplies)
			userRoutes.GET("/:user_id/likes", contentHandler.GetUserLikedThreads)
			userRoutes.GET("/:user_id/media", contentHandler.GetUserThreadsWithMedia)

			// Relationship & Moderation Routes
			userRoutes.POST("/:target_user_id/toggle-follow", userHandler.ToggleFollow)
			userRoutes.POST("/:target_user_id/toggle-block", userHandler.ToggleBlock)
			userRoutes.POST("/:target_user_id/report", userHandler.ReportUser)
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
