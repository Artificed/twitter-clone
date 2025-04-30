package router

import (
	"github.com/Acad600-TPA/WEB-PL-242/api-gateway/config"
	"github.com/Acad600-TPA/WEB-PL-242/api-gateway/docs"
	"github.com/Acad600-TPA/WEB-PL-242/api-gateway/internal/handlers"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func NewRouter(userHandler *handlers.UserHandler, authHandler *handlers.AuthHandler, contentHandler *handlers.ContentHandler) *gin.Engine {
	router := gin.Default()

	conf := config.GetInstance()
	corsConfig := cors.New(cors.Config{
		AllowOrigins:     []string{conf.FrontendUrl, "http://localhost:8080"},
		AllowMethods:     []string{"GET", "POST", "DELETE", "PATCH", "PUT"},
		AllowHeaders:     []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
	})

	router.Use(corsConfig)

	router.GET("/find-user-by-username/:username", userHandler.FindUserByUsername)
	router.GET("/find-user-by-id/:id", userHandler.FindUserById)
	router.POST("/register", userHandler.RegisterUser)

	router.POST("/login", authHandler.LoginUser)
	router.POST("/refresh", authHandler.RefreshToken)
	router.POST("/get-otp", authHandler.GetOtp)

	router.GET("/auth/google/login", authHandler.InitiateGoogleAuth)
	router.POST("/auth/google/callback", authHandler.GoogleAuthCallback)
	router.GET("/auth/google/callback", authHandler.GoogleAuthCallback)

	router.GET("/content/threads", contentHandler.GetThreadDisplays)

	docs.SwaggerInfo.Title = "API Gateway"
	docs.SwaggerInfo.Description = "API Gateway for WEB-PL-242"
	docs.SwaggerInfo.Version = "1.0"
	docs.SwaggerInfo.Host = "localhost:8080"
	docs.SwaggerInfo.BasePath = ""
	docs.SwaggerInfo.Schemes = []string{"http", "https"}

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	return router
}
