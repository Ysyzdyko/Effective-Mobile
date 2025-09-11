package router

import (
	"effective-mobile/internal/service"
	"effective-mobile/internal/transport/http/middleware"
	v1 "effective-mobile/internal/transport/http/v1"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func NewRouter(
	subscriptionService service.SubscriptionService,
	logger zerolog.Logger,
	isDevelopment bool,
) *gin.Engine {
	if !isDevelopment {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()

	router.Use(middleware.Logger(logger))
	router.Use(middleware.Recovery(logger))
	router.Use(middleware.CORS(&middleware.CORSConfig{}))

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
		})
	})

	router.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "endpoint not found",
			"path":  c.Request.URL.Path,
		})
	})

	router.NoMethod(func(c *gin.Context) {
		c.JSON(http.StatusMethodNotAllowed, gin.H{
			"error":  "method not allowed",
			"path":   c.Request.URL.Path,
			"method": c.Request.Method,
		})
	})

	if isDevelopment {
		router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	}

	apiV1 := router.Group("/api/v1")
	{
		subscriptionHandler := v1.NewSubscriptionHandler(subscriptionService, logger)
		subscriptionHandler.RegisterRoutes(apiV1)
	}

	return router
}
