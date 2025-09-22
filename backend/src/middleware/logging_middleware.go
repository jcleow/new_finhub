package middleware

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"time"

	"github.com/gin-gonic/gin"
)

// LoggingMiddleware provides comprehensive request/response logging
func LoggingMiddleware() gin.HandlerFunc {
	// Create or open log file
	logFile, err := os.OpenFile("logs/api.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		log.Printf("Failed to open log file: %v", err)
		logFile = os.Stdout // Fallback to stdout
	}

	_ = log.New(logFile, "", 0)

	return gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		logEntry := map[string]interface{}{
			"timestamp":    param.TimeStamp.Format(time.RFC3339),
			"status":       param.StatusCode,
			"latency":      param.Latency.String(),
			"client_ip":    param.ClientIP,
			"method":       param.Method,
			"path":         param.Path,
			"user_agent":   param.Request.UserAgent(),
			"error":        param.ErrorMessage,
			"request_size": param.Request.ContentLength,
		}

		// Add request ID if available
		if requestID := param.Keys["request_id"]; requestID != nil {
			logEntry["request_id"] = requestID
		}

		// Add user ID if available (authenticated requests)
		if userID := param.Keys["user_id"]; userID != nil {
			logEntry["user_id"] = userID
		}

		logJSON, _ := json.Marshal(logEntry)
		return string(logJSON) + "\n"
	})
}

// ErrorHandlingMiddleware provides centralized error handling
func ErrorHandlingMiddleware() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered interface{}) {
		if err, ok := recovered.(string); ok {
			logError(c, fmt.Errorf("panic recovered: %s", err))
			c.JSON(500, gin.H{
				"error": "Internal server error",
				"request_id": c.GetString("request_id"),
			})
		}
		c.Abort()
	})
}

// RequestResponseLoggingMiddleware logs detailed request/response data
func RequestResponseLoggingMiddleware() gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		// Skip logging for health checks and static files
		if c.Request.URL.Path == "/health" ||
		   c.Request.URL.Path == "/favicon.ico" {
			c.Next()
			return
		}

		startTime := time.Now()

		// Log request
		logRequest(c)

		// Capture response
		blw := &bodyLogWriter{body: bytes.NewBufferString(""), ResponseWriter: c.Writer}
		c.Writer = blw

		c.Next()

		// Log response
		logResponse(c, blw, startTime)
	})
}

// AuditLoggingMiddleware logs security-sensitive operations
func AuditLoggingMiddleware() gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		// Log sensitive operations
		if isSensitiveOperation(c) {
			logAuditEvent(c, "request_started")
		}

		c.Next()

		// Log completion of sensitive operations
		if isSensitiveOperation(c) {
			logAuditEvent(c, "request_completed")
		}
	})
}

// Helper types and functions

type bodyLogWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (w bodyLogWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

func logRequest(c *gin.Context) {
	logEntry := map[string]interface{}{
		"type":       "request",
		"timestamp":  time.Now().Format(time.RFC3339),
		"method":     c.Request.Method,
		"path":       c.Request.URL.Path,
		"query":      c.Request.URL.RawQuery,
		"client_ip":  c.ClientIP(),
		"user_agent": c.Request.UserAgent(),
		"headers":    getFilteredHeaders(c.Request.Header),
	}

	// Add request ID if available
	if requestID := c.GetString("request_id"); requestID != "" {
		logEntry["request_id"] = requestID
	}

	// Add user ID if available
	if userID, exists := c.Get("user_id"); exists {
		logEntry["user_id"] = userID
	}

	// Log request body for POST/PUT/PATCH (excluding sensitive data)
	if c.Request.Method == "POST" || c.Request.Method == "PUT" || c.Request.Method == "PATCH" {
		if body, err := io.ReadAll(c.Request.Body); err == nil {
			// Restore body for further processing
			c.Request.Body = io.NopCloser(bytes.NewBuffer(body))

			// Filter sensitive data before logging
			logEntry["body"] = filterSensitiveData(string(body))
		}
	}

	logJSON, _ := json.Marshal(logEntry)
	log.Printf("REQUEST: %s", string(logJSON))
}

func logResponse(c *gin.Context, blw *bodyLogWriter, startTime time.Time) {
	logEntry := map[string]interface{}{
		"type":         "response",
		"timestamp":    time.Now().Format(time.RFC3339),
		"status":       c.Writer.Status(),
		"latency_ms":   time.Since(startTime).Milliseconds(),
		"response_size": blw.body.Len(),
	}

	// Add request ID if available
	if requestID := c.GetString("request_id"); requestID != "" {
		logEntry["request_id"] = requestID
	}

	// Add user ID if available
	if userID, exists := c.Get("user_id"); exists {
		logEntry["user_id"] = userID
	}

	// Log response body for errors or specific endpoints
	if c.Writer.Status() >= 400 || shouldLogResponseBody(c) {
		logEntry["body"] = blw.body.String()
	}

	logJSON, _ := json.Marshal(logEntry)
	log.Printf("RESPONSE: %s", string(logJSON))
}

func logError(c *gin.Context, err error) {
	logEntry := map[string]interface{}{
		"type":      "error",
		"timestamp": time.Now().Format(time.RFC3339),
		"error":     err.Error(),
		"method":    c.Request.Method,
		"path":      c.Request.URL.Path,
		"client_ip": c.ClientIP(),
	}

	// Add request ID if available
	if requestID := c.GetString("request_id"); requestID != "" {
		logEntry["request_id"] = requestID
	}

	// Add user ID if available
	if userID, exists := c.Get("user_id"); exists {
		logEntry["user_id"] = userID
	}

	logJSON, _ := json.Marshal(logEntry)
	log.Printf("ERROR: %s", string(logJSON))
}

func logAuditEvent(c *gin.Context, eventType string) {
	logEntry := map[string]interface{}{
		"type":       "audit",
		"event":      eventType,
		"timestamp":  time.Now().Format(time.RFC3339),
		"method":     c.Request.Method,
		"path":       c.Request.URL.Path,
		"client_ip":  c.ClientIP(),
		"user_agent": c.Request.UserAgent(),
	}

	// Add request ID if available
	if requestID := c.GetString("request_id"); requestID != "" {
		logEntry["request_id"] = requestID
	}

	// Add user ID if available
	if userID, exists := c.Get("user_id"); exists {
		logEntry["user_id"] = userID
	}

	// Add operation details
	logEntry["operation"] = determineOperation(c)

	logJSON, _ := json.Marshal(logEntry)
	log.Printf("AUDIT: %s", string(logJSON))
}

func getFilteredHeaders(headers map[string][]string) map[string][]string {
	filtered := make(map[string][]string)

	// List of headers to exclude from logs
	excludeHeaders := map[string]bool{
		"Authorization": true,
		"Cookie":        true,
		"X-Api-Key":     true,
	}

	for key, values := range headers {
		if !excludeHeaders[key] {
			filtered[key] = values
		} else {
			filtered[key] = []string{"[REDACTED]"}
		}
	}

	return filtered
}

func filterSensitiveData(body string) string {
	// Parse JSON and filter sensitive fields
	var data map[string]interface{}
	if err := json.Unmarshal([]byte(body), &data); err != nil {
		return "[INVALID_JSON]"
	}

	// List of sensitive fields to redact
	sensitiveFields := []string{
		"password", "confirm_password", "current_password", "new_password",
		"token", "refresh_token", "api_key", "secret",
		"ssn", "nric", "credit_card", "bank_account",
	}

	for _, field := range sensitiveFields {
		if _, exists := data[field]; exists {
			data[field] = "[REDACTED]"
		}
	}

	filtered, _ := json.Marshal(data)
	return string(filtered)
}

func isSensitiveOperation(c *gin.Context) bool {
	sensitiveEndpoints := []string{
		"/api/v1/auth/register",
		"/api/v1/auth/login",
		"/api/v1/auth/change-password",
		"/api/v1/auth/reset-password",
		"/api/v1/users/profile",
		"/api/v1/cpf/transactions",
		"/api/v1/projections",
	}

	path := c.Request.URL.Path
	for _, endpoint := range sensitiveEndpoints {
		if path == endpoint || (len(path) > len(endpoint) && path[:len(endpoint)] == endpoint) {
			return true
		}
	}

	return false
}

func shouldLogResponseBody(c *gin.Context) bool {
	// Log response body for specific endpoints or error cases
	return c.Writer.Status() >= 400 ||
		   c.Request.URL.Path == "/api/v1/auth/login" ||
		   c.Request.URL.Path == "/api/v1/auth/register"
}

func determineOperation(c *gin.Context) string {
	path := c.Request.URL.Path
	method := c.Request.Method

	switch {
	case path == "/api/v1/auth/register" && method == "POST":
		return "user_registration"
	case path == "/api/v1/auth/login" && method == "POST":
		return "user_login"
	case path == "/api/v1/auth/change-password" && method == "POST":
		return "password_change"
	case path == "/api/v1/users/profile" && method == "PUT":
		return "profile_update"
	case path == "/api/v1/cpf/transactions" && method == "POST":
		return "cpf_transaction"
	case path == "/api/v1/projections" && method == "POST":
		return "create_projection"
	default:
		return fmt.Sprintf("%s_%s", method, path)
	}
}