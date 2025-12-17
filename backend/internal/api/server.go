package api

import (
	v1 "extranet-go/internal/api/v1"
	"extranet-go/internal/config"
	"extranet-go/internal/middleware"
	"extranet-go/internal/pkg/logger"
	"extranet-go/internal/repository"
	"extranet-go/internal/service"

	"github.com/gin-gonic/gin"
)

type Server struct {
	router   *gin.Engine
	services *service.Services
	logger   *logger.Logger
}

func NewServer(cfg *config.Config, log *logger.Logger) (*gin.Engine, func(), error) {
	// Initialize repositories
	repos, cleanup, err := repository.NewRepositories(cfg, log)
	if err != nil {
		return nil, nil, err
	}

	// Initialize services
	services := service.NewServices(repos, cfg, log)

	// Create Gin router
	router := gin.New()

	// Global middleware
	router.Use(gin.Recovery())
	router.Use(middleware.RequestID())
	router.Use(middleware.Logger(log))
	router.Use(middleware.CORS())
	router.Use(middleware.SecurityHeaders())

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "healthy",
			"version": "1.0.0",
		})
	})

	// API v1 routes
	v1Group := router.Group("/api/v1")
	v1Group.Use(middleware.RateLimit(100, 60)) // 100 requests per minute
	{
		v1.RegisterRoutes(v1Group, services, log)
	}

	return router, cleanup, nil
}
