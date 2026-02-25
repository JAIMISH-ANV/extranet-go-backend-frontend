package middleware

import (
	"extranet-go/internal/pkg/logger"
	"extranet-go/internal/service"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// Logger middleware logs HTTP requests
func Logger(log *logger.Logger) gin.HandlerFunc {
	return gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		log.Infow("HTTP Request",
			"method", param.Method,
			"path", param.Path,
			"status", param.StatusCode,
			"latency", param.Latency,
			"client_ip", param.ClientIP,
			"user_agent", param.Request.UserAgent(),
			"request_id", param.Keys["request_id"],
		)
		return ""
	})
}

// RequestID middleware adds a unique request ID to each request
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := c.GetHeader("X-Request-ID")
		if requestID == "" {
			requestID = generateRequestID()
		}
		c.Set("request_id", requestID)
		c.Header("X-Request-ID", requestID)
		c.Next()
	}
}

// CORS middleware handles cross-origin requests
func CORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")

		// Allow all origins - use the actual origin if provided, otherwise use *
		if origin != "" {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Access-Control-Allow-Credentials", "true")
		} else {
			c.Header("Access-Control-Allow-Origin", "*")
		}

		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS, HEAD")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, X-Request-ID, Accept, Cache-Control, X-Requested-With")
		c.Header("Access-Control-Expose-Headers", "Content-Length, X-Request-ID, Content-Disposition, Content-Type")
		c.Header("Access-Control-Max-Age", "86400")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}

// SecurityHeaders middleware adds security headers
func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("X-XSS-Protection", "1; mode=block")
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Next()
	}
}

// RateLimit middleware implements rate limiting
func RateLimit(requests int, windowSeconds int) gin.HandlerFunc {
	// This is a simple in-memory rate limiter
	// In production, use Redis-based rate limiting
	return func(c *gin.Context) {
		// Implementation would go here
		c.Next()
	}
}

// Auth middleware handles authentication - mirrors Python implementation
func Auth(authService *service.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Check for api_type parameter (for scheduler/erp access)
		apiType := c.Query("api_type")
		authToken := c.GetHeader("Authorization")

		// Remove "Bearer " prefix if present
		if strings.HasPrefix(authToken, "Bearer ") {
			authToken = strings.TrimPrefix(authToken, "Bearer ")
		}

		// Both api_type and auth_token can't be null (same as Python logic)
		if apiType == "" && authToken == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"status":  "error",
				"message": "Both api_type and auth_token can't be null",
				"data":    nil,
			})
			c.Abort()
			return
		}

		var userID string
		var err error

		// Handle scheduler/erp access (same logic as Python)
		if apiType == "scheduler" || apiType == "erp" {
			userID = apiType
		} else if authToken != "" {
			// Verify user token through ERP system (same as Python)
			userID, err = authService.VerifyUser(c.Request.Context(), authToken)
			if err != nil {
				c.JSON(http.StatusUnauthorized, gin.H{
					"status":  "error",
					"message": err.Error(),
					"data":    nil,
				})
				c.Abort()
				return
			}
		} else {
			c.JSON(http.StatusUnauthorized, gin.H{
				"status":  "error",
				"message": "Invalid token",
				"data":    nil,
			})
			c.Abort()
			return
		}

		// Set user context
		c.Set("user_id", userID)
		c.Set("api_type", apiType)
		c.Next()
	}
}

func generateRequestID() string {
	// Simple timestamp-based ID generation
	// In production, use UUID or more sophisticated method
	return time.Now().Format("20060102150405.000000")
}
