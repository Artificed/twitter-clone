package router

import (
	"github.com/Acad600-TPA/WEB-PL-242/api-gateway/config"
	"github.com/Acad600-TPA/WEB-PL-242/api-gateway/internal/handlers"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func NewRouter(userHandler *handlers.UserHandler) *gin.Engine {
	router := gin.Default()

	conf := config.GetInstance()
	corsConfig := cors.New(cors.Config{
		AllowOrigins:     []string{"http://" + conf.FrontendUrl},
		AllowMethods:     []string{"GET", "POST", "DELETE", "PATCH", "PUT"},
		AllowHeaders:     []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
	})

	router.Use(corsConfig)
	router.GET("/find-user/:username", userHandler.FindUserByUsername)

	return router
}
