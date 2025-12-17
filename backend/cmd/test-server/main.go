package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	// Simple test server without external dependencies
	gin.SetMode(gin.ReleaseMode)
	router := gin.Default()

	// Add CORS middleware
	router.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, X-Request-ID")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "healthy",
			"version": "1.0.0-test",
			"mode":    "standalone-test",
		})
	})

	// API v1 routes - mock implementations
	v1 := router.Group("/api/v1")
	{
		// Mock extranet endpoints
		extranet := v1.Group("/extranet")
		{
			extranet.POST("/files", func(c *gin.Context) {
				c.JSON(200, gin.H{
					"status":  "success",
					"message": "Files fetched successfully",
					"data": []gin.H{
						{
							"name":        "test-file-1.csv",
							"lastUpdated": "2025-11-04T12:00:00Z",
							"size":        1024,
							"is_download": false,
						},
						{
							"name":        "test-file-2.zip",
							"lastUpdated": "2025-11-04T11:30:00Z",
							"size":        2048,
							"is_download": false,
						},
					},
				})
			})

			extranet.GET("/download/:fileId", func(c *gin.Context) {
				fileID := c.Param("fileId")
				c.Header("Content-Type", "application/octet-stream")
				c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", fileID))
				c.String(200, "Mock file content for %s", fileID)
			})
		}

		// Mock SFTP endpoints
		sftp := v1.Group("/sftp")
		{
			sftp.POST("/browse", func(c *gin.Context) {
				c.JSON(200, gin.H{
					"status":  "success",
					"message": "SFTP files fetched successfully",
					"data": []gin.H{
						{
							"name":        "remote-file-1.txt",
							"type":        "file",
							"is_download": false,
						},
						{
							"name":        "remote-folder",
							"type":        "folder",
							"is_download": false,
						},
					},
				})
			})

			sftp.GET("/download", func(c *gin.Context) {
				fileName := c.Query("file_name")
				c.Header("Content-Type", "application/octet-stream")
				c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", fileName))
				c.String(200, "Mock SFTP file content for %s", fileName)
			})
		}

		// Mock BhavCopy endpoints
		bhavcopy := v1.Group("/bhavcopy")
		{
			bhavcopy.GET("/process", func(c *gin.Context) {
				flag := c.Query("flag")
				c.JSON(200, gin.H{
					"status":  "success",
					"message": "BhavCopy data processed successfully",
					"data": gin.H{
						"flag":              flag,
						"processed_records": 1500,
						"timestamp":         "2025-11-04T12:00:00Z",
					},
				})
			})

			bhavcopy.GET("/fetch", func(c *gin.Context) {
				flag := c.Query("flag")
				c.JSON(200, gin.H{
					"status":  "success",
					"message": "BhavCopy data fetched successfully",
					"data": gin.H{
						"flag":    flag,
						"records": []gin.H{},
					},
				})
			})
		}

		// Detailed health check
		v1.GET("/health", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"healthy": true,
				"version": "1.0.0-test",
				"dependencies": gin.H{
					"database": gin.H{"status": "mocked"},
					"redis":    gin.H{"status": "mocked"},
					"extranet": gin.H{"status": "mocked"},
					"sftp":     gin.H{"status": "mocked"},
				},
			})
		})
	}

	// Start server
	port := 8080
	fmt.Printf("🚀 Starting test server on port %d\n", port)
	fmt.Printf("📡 Health check: http://localhost:%d/health\n", port)
	fmt.Printf("📖 API base: http://localhost:%d/api/v1\n", port)
	fmt.Println("📝 This is a standalone test server with mocked responses")
	fmt.Println("Press Ctrl+C to stop")

	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%d", port), router))
}
