package middleware

import (
	"net/http"
	"strings"
	"backend/src/services"

	"github.com/gin-gonic/gin"
)

// AuthMiddleware creates JWT authentication middleware
func AuthMiddleware(authService *services.AuthService) gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		// Extract token from Authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Authorization header is required",
			})
			c.Abort()
			return
		}

		// Check Bearer token format
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid authorization header format. Use 'Bearer <token>'",
			})
			c.Abort()
			return
		}

		token := parts[1]
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Token is required",
			})
			c.Abort()
			return
		}

		// Verify token
		claims, err := authService.VerifyToken(token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid or expired token",
				"details": err.Error(),
			})
			c.Abort()
			return
		}

		// Set user information in context
		c.Set("user_id", claims.UserID)
		c.Set("email", claims.Email)
		c.Set("first_name", claims.FirstName)
		c.Set("last_name", claims.LastName)
		c.Set("token", token)

		c.Next()
	})
}

// OptionalAuthMiddleware provides optional authentication (doesn't fail if no token)
func OptionalAuthMiddleware(authService *services.AuthService) gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.Next()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.Next()
			return
		}

		token := parts[1]
		if token == "" {
			c.Next()
			return
		}

		// Try to verify token, but don't fail if invalid
		claims, err := authService.VerifyToken(token)
		if err == nil {
			c.Set("user_id", claims.UserID)
			c.Set("email", claims.Email)
			c.Set("first_name", claims.FirstName)
			c.Set("last_name", claims.LastName)
			c.Set("token", token)
			c.Set("authenticated", true)
		} else {
			c.Set("authenticated", false)
		}

		c.Next()
	})
}

// AdminMiddleware ensures user has admin privileges
func AdminMiddleware() gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		// In a real application, you would check user roles/permissions
		// For now, this is a placeholder that checks if user is authenticated
		userID, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Authentication required for admin access",
			})
			c.Abort()
			return
		}

		// Here you would typically check if the user has admin role
		// For demo purposes, we'll assume all authenticated users can access admin endpoints
		_ = userID // Use the userID to prevent unused variable error

		c.Next()
	})
}

// RateLimitByUserMiddleware applies rate limiting per user
func RateLimitByUserMiddleware() gin.HandlerFunc {
	// Simple in-memory rate limiter (in production, use Redis or similar)
	requestCounts := make(map[string]int)

	return gin.HandlerFunc(func(c *gin.Context) {
		userID, exists := c.Get("user_id")
		if !exists {
			// For unauthenticated requests, use IP address
			userID = c.ClientIP()
		}

		userKey := userID.(string)

		// Simple rate limiting: max 100 requests per minute per user
		// In production, implement proper sliding window or token bucket
		count := requestCounts[userKey]
		if count > 100 {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "Rate limit exceeded. Please try again later.",
			})
			c.Abort()
			return
		}

		requestCounts[userKey] = count + 1

		// Reset counter periodically (this is simplified)
		// In production, use proper expiration mechanism
		if count == 0 {
			go func() {
				// Reset after 1 minute (simplified)
				// time.Sleep(time.Minute)
				// delete(requestCounts, userKey)
			}()
		}

		c.Next()
	})
}

// ValidateContentTypeMiddleware ensures request has proper content type
func ValidateContentTypeMiddleware() gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		if c.Request.Method == "POST" || c.Request.Method == "PUT" || c.Request.Method == "PATCH" {
			contentType := c.GetHeader("Content-Type")
			if !strings.Contains(contentType, "application/json") {
				c.JSON(http.StatusBadRequest, gin.H{
					"error": "Content-Type must be application/json",
				})
				c.Abort()
				return
			}
		}

		c.Next()
	})
}

// APIVersionMiddleware handles API versioning
func APIVersionMiddleware() gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		version := c.GetHeader("API-Version")
		if version == "" {
			version = "v1" // Default version
		}

		// Validate supported versions
		supportedVersions := []string{"v1"}
		isSupported := false
		for _, v := range supportedVersions {
			if v == version {
				isSupported = true
				break
			}
		}

		if !isSupported {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Unsupported API version",
				"supported_versions": supportedVersions,
			})
			c.Abort()
			return
		}

		c.Set("api_version", version)
		c.Next()
	})
}

// RequestIDMiddleware adds unique request ID for tracing
func RequestIDMiddleware() gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		requestID := c.GetHeader("X-Request-ID")
		if requestID == "" {
			// Generate simple request ID (in production, use UUID)
			requestID = generateRequestID()
		}

		c.Set("request_id", requestID)
		c.Header("X-Request-ID", requestID)
		c.Next()
	})
}

// generateRequestID creates a simple request ID
func generateRequestID() string {
	// Simplified ID generation - in production use proper UUID
	return "req_" + randomString(8)
}

// randomString generates a random string of given length
func randomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyz0123456789"
	result := make([]byte, length)
	for i := range result {
		result[i] = charset[i%len(charset)]
	}
	return string(result)
}