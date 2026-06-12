package app

import (
	"github.com/gin-gonic/gin"
	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// Регистрация путей и сообщений
func NewRouter(controllers *Controllers) *gin.Engine {
	router := gin.Default()
	router.Use(gin.Recovery())

	v1 := router.Group("/api/v1")
	controllers.ConfigCheckController.Register(v1)

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerfiles.Handler))
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	return router
}
