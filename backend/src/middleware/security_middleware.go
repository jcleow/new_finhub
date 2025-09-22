package middleware

import (
	"net/http"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// CORSMiddleware configures CORS for the API
func CORSMiddleware() gin.HandlerFunc {
	config := cors.Config{
		AllowOrigins: []string{
			"http://localhost:3000",  // Next.js development
			"http://localhost:3001",  // Alternative port
			"https://finhub.app",     // Production domain
			"https://www.finhub.app", // Production www
		},
		AllowMethods: []string{
			"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS",
		},
		AllowHeaders: []string{
			"Origin", "Content-Type", "Content-Length",
			"Accept-Encoding", "X-CSRF-Token", "Authorization",
			"Accept", "Cache-Control", "X-Requested-With",
			"API-Version", "X-Request-ID",
		},
		ExposeHeaders: []string{
			"Content-Length", "Content-Type", "X-Request-ID",
		},
		AllowCredentials: true,
		MaxAge:          12 * time.Hour,
	}

	return cors.New(config)
}

// SecurityHeadersMiddleware adds security headers to responses
func SecurityHeadersMiddleware() gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		// Prevent clickjacking
		c.Header("X-Frame-Options", "DENY")

		// Prevent MIME type sniffing
		c.Header("X-Content-Type-Options", "nosniff")

		// Enable XSS protection
		c.Header("X-XSS-Protection", "1; mode=block")

		// Strict Transport Security (HTTPS only)
		c.Header("Strict-Transport-Security", "max-age=31536000; includeSubDomains")

		// Content Security Policy
		csp := "default-src 'self'; " +
			"script-src 'self' 'unsafe-inline' 'unsafe-eval' https://cdn.jsdelivr.net; " +
			"style-src 'self' 'unsafe-inline' https://fonts.googleapis.com; " +
			"font-src 'self' https://fonts.gstatic.com; " +
			"img-src 'self' data: https:; " +
			"connect-src 'self' https://api.finhub.app; " +
			"frame-ancestors 'none';"
		c.Header("Content-Security-Policy", csp)

		// Referrer Policy
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")

		// Permission Policy (Feature Policy)
		permissionPolicy := "camera=(), " +
			"microphone=(), " +
			"geolocation=(), " +
			"payment=(), " +
			"usb=()"
		c.Header("Permissions-Policy", permissionPolicy)

		c.Next()
	})
}

// HTTPSRedirectMiddleware redirects HTTP to HTTPS in production
func HTTPSRedirectMiddleware() gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		if c.GetHeader("X-Forwarded-Proto") == "http" {
			httpsURL := "https://" + c.Request.Host + c.Request.RequestURI
			c.Redirect(http.StatusPermanentRedirect, httpsURL)
			c.Abort()
			return
		}
		c.Next()
	})
}

// RateLimitMiddleware implements basic rate limiting
func RateLimitMiddleware() gin.HandlerFunc {
	// In-memory rate limiter (use Redis in production)
	clients := make(map[string][]time.Time)

	return gin.HandlerFunc(func(c *gin.Context) {
		clientIP := c.ClientIP()

		// Rate limit: 100 requests per minute per IP
		limit := 100
		window := time.Minute

		now := time.Now()

		// Clean old requests outside the window
		if requests, exists := clients[clientIP]; exists {
			var validRequests []time.Time
			for _, requestTime := range requests {
				if now.Sub(requestTime) < window {
					validRequests = append(validRequests, requestTime)
				}
			}
			clients[clientIP] = validRequests
		}

		// Check if limit exceeded
		if len(clients[clientIP]) >= limit {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "Rate limit exceeded",
				"retry_after": int(window.Seconds()),
			})
			c.Abort()
			return
		}

		// Add current request
		clients[clientIP] = append(clients[clientIP], now)

		// Add rate limit headers
		remaining := limit - len(clients[clientIP])
		c.Header("X-RateLimit-Limit", "100")
		c.Header("X-RateLimit-Remaining", string(rune(remaining)))
		c.Header("X-RateLimit-Reset", string(rune(now.Add(window).Unix())))

		c.Next()
	})
}

// APIKeyMiddleware validates API keys for certain endpoints
func APIKeyMiddleware() gin.HandlerFunc {
	// In production, store API keys in database or secure storage
	validAPIKeys := map[string]string{
		"finhub_dev_key_123": "development",
		"finhub_prod_key_456": "production",
	}

	return gin.HandlerFunc(func(c *gin.Context) {
		apiKey := c.GetHeader("X-API-Key")
		if apiKey == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "API key is required",
			})
			c.Abort()
			return
		}

		if environment, valid := validAPIKeys[apiKey]; valid {
			c.Set("api_key_environment", environment)
			c.Next()
		} else {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid API key",
			})
			c.Abort()
		}
	})
}

// RequestSizeLimitMiddleware limits request body size
func RequestSizeLimitMiddleware(maxSize int64) gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxSize)
		c.Next()
	})
}

// HealthCheckMiddleware provides health check endpoint
func HealthCheckMiddleware() gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		if c.Request.URL.Path == "/health" {
			c.JSON(http.StatusOK, gin.H{
				"status":    "healthy",
				"timestamp": time.Now().UTC(),
				"version":   "1.0.0",
				"service":   "finhub-api",
			})
			c.Abort()
			return
		}
		c.Next()
	})
}

// IPWhitelistMiddleware restricts access to whitelisted IPs
func IPWhitelistMiddleware(allowedIPs []string) gin.HandlerFunc {
	ipMap := make(map[string]bool)
	for _, ip := range allowedIPs {
		ipMap[ip] = true
	}

	return gin.HandlerFunc(func(c *gin.Context) {
		clientIP := c.ClientIP()

		// Allow localhost for development
		if clientIP == "127.0.0.1" || clientIP == "::1" {
			c.Next()
			return
		}

		if !ipMap[clientIP] {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "Access denied from this IP address",
			})
			c.Abort()
			return
		}

		c.Next()
	})
}

// MaintenanceModeMiddleware enables maintenance mode
func MaintenanceModeMiddleware(enabled bool) gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		if enabled {
			// Allow health checks during maintenance
			if c.Request.URL.Path == "/health" {
				c.Next()
				return
			}

			c.JSON(http.StatusServiceUnavailable, gin.H{
				"error": "Service temporarily unavailable for maintenance",
				"retry_after": "Please try again later",
			})
			c.Abort()
			return
		}
		c.Next()
	})
}

// ValidateJSONMiddleware ensures request body is valid JSON
func ValidateJSONMiddleware() gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		if c.Request.Method == "POST" || c.Request.Method == "PUT" || c.Request.Method == "PATCH" {
			contentType := c.GetHeader("Content-Type")
			if contentType == "application/json" {
				var json interface{}
				if err := c.ShouldBindJSON(&json); err != nil {
					c.JSON(http.StatusBadRequest, gin.H{
						"error": "Invalid JSON format",
						"details": err.Error(),
					})
					c.Abort()
					return
				}
				// Reset the request body for further processing
				c.Set("parsed_json", json)
			}
		}
		c.Next()
	})
}