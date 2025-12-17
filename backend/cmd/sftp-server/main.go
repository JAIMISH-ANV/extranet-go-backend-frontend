package main

import (
	"context"
	"extranet-go/internal/config"
	"extranet-go/internal/middleware"
	"extranet-go/internal/pkg/logger"
	"extranet-go/internal/repository"
	"extranet-go/internal/service"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
)

// Minimal handlers for SFTP-only server
type SFTPHandlers struct {
	sftpService *service.SFTPService
	logger      *logger.Logger
}

type BrowseSFTPRequest struct {
	Path string `json:"path"` // Allow empty string for root
}

type DownloadSFTPRequest struct {
	Path     string `form:"path" binding:"required"`
	FileName string `form:"file_name" binding:"required"`
}

type APIResponse struct {
	Status  string      `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func (h *SFTPHandlers) BrowseSFTP(c *gin.Context) {
	var req BrowseSFTPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Errorw("Failed to bind SFTP browse request", "error", err)
		c.JSON(http.StatusBadRequest, APIResponse{
			Status:  "error",
			Message: "Invalid request payload: " + err.Error(),
		})
		return
	}

	// Use a default user ID for development
	userID := "development"
	if apiType := c.Query("api_type"); apiType != "" {
		userID = apiType
	}

	files, err := h.sftpService.ListFiles(c.Request.Context(), req.Path, userID)
	if err != nil {
		h.logger.WithUserID(userID).Errorw("Failed to browse SFTP", "path", req.Path, "error", err)
		c.JSON(http.StatusInternalServerError, APIResponse{
			Status:  "error",
			Message: "Failed to browse directory: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, APIResponse{
		Status:  "success",
		Message: "Directory listed successfully",
		Data:    files,
	})
}

func (h *SFTPHandlers) DownloadSFTPFile(c *gin.Context) {
	var req DownloadSFTPRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, APIResponse{
			Status:  "error",
			Message: "Invalid request parameters: " + err.Error(),
		})
		return
	}

	userID := "development"
	if apiType := c.Query("api_type"); apiType != "" {
		userID = apiType
	}

	err := h.sftpService.DownloadFile(c.Request.Context(), req.Path, req.FileName, userID, c.Writer)
	if err != nil {
		h.logger.WithUserID(userID).Errorw("Failed to download SFTP file",
			"path", req.Path, "file_name", req.FileName, "error", err)
		c.JSON(http.StatusInternalServerError, APIResponse{
			Status:  "error",
			Message: "Failed to download file: " + err.Error(),
		})
		return
	}
}

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize logger
	log := logger.New(cfg.Logger)
	defer log.Sync()

	// Set Gin mode
	if cfg.Server.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	// Initialize SFTP repository (no database needed)
	sftpRepo := repository.NewSFTPRepository(cfg, log)

	// Create minimal repositories struct
	repos := &repository.Repositories{
		SFTP:  sftpRepo,
		DB:    nil, // No database
		Redis: nil, // No Redis
	}

	// Initialize SFTP service
	sftpService := service.NewSFTPService(repos, cfg, log)

	// Initialize handlers
	handlers := &SFTPHandlers{
		sftpService: sftpService,
		logger:      log,
	}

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
			"version": "1.0.0-sftp-only",
			"service": "BSE SFTP Server",
		})
	})

	// SFTP routes (no auth required for development)
	v1 := router.Group("/api/v1")
	{
		sftp := v1.Group("/sftp")
		{
			sftp.POST("/browse", handlers.BrowseSFTP)
			sftp.GET("/download", handlers.DownloadSFTPFile)
		}
	}

	// Create HTTP server
	srv := &http.Server{
		Addr:           fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:        router,
		ReadTimeout:    cfg.Server.ReadTimeout,
		WriteTimeout:   cfg.Server.WriteTimeout,
		IdleTimeout:    cfg.Server.IdleTimeout,
		MaxHeaderBytes: cfg.Server.MaxHeaderBytes,
	}

	// Start server in goroutine
	go func() {
		log.Info("Starting SFTP-only HTTP server",
			"port", cfg.Server.Port,
			"environment", cfg.Server.Environment)

		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("Failed to start server", "error", err)
		}
	}()

	log.Info("SFTP-only server started successfully",
		"endpoints", []string{"/api/v1/sftp/browse", "/api/v1/sftp/download"},
		"note", "No database or authentication required")

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("Shutting down server...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Error("Server forced to shutdown", "error", err)
	}

	log.Info("Server exited")
}
