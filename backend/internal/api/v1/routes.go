package v1

import (
	"extranet-go/internal/api/v1/handlers"
	"extranet-go/internal/middleware"
	"extranet-go/internal/pkg/logger"
	"extranet-go/internal/service"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.RouterGroup, services *service.Services, log *logger.Logger) {
	// Initialize handlers
	h := handlers.NewHandlers(services, log)

	// Extranet routes
	extranet := router.Group("/extranet")
	{
		extranet.POST("/files", h.ListExtranetFiles)
		// Allow both query param style and wildcard path style for downloads
		extranet.GET("/download", h.DownloadExtranetFile)
		// Use wildcard to capture full file path (may include slashes)
		extranet.GET("/download/*fileId", h.DownloadExtranetFile)
	}

	// SFTP routes
	sftp := router.Group("/sftp")
	sftp.Use(middleware.Auth(services.Auth)) // Require authentication for SFTP
	{
		sftp.POST("/browse", h.BrowseSFTP)
		sftp.GET("/download", h.DownloadSFTPFile)
	}

	// BhavCopy routes
	bhavcopy := router.Group("/bhavcopy")
	bhavcopy.Use(middleware.Auth(services.Auth))
	{
		bhavcopy.GET("/process", h.ProcessBhavCopy)
		bhavcopy.GET("/fetch", h.FetchBhavCopy)
	}

	// Health check with detailed status
	router.GET("/health", h.HealthCheck)
}
