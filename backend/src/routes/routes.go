package routes

import (
	"backend/src/handlers"
	"backend/src/middleware"
	"backend/src/services"

	"github.com/gin-gonic/gin"
)

// SetupRoutes configures all API routes
func SetupRoutes(
	authService *services.AuthService,
	cpfService *services.CPFAccountService,
	projectionService *services.ProjectionService,
	housingService *services.HousingService,
	cpfLifeService *services.CPFLIFEService,
) *gin.Engine {
	// Create Gin router
	router := gin.New()

	// Global middleware
	router.Use(middleware.LoggingMiddleware())
	router.Use(middleware.ErrorHandlingMiddleware())
	router.Use(middleware.CORSMiddleware())
	router.Use(middleware.SecurityHeadersMiddleware())
	router.Use(middleware.RequestIDMiddleware())
	router.Use(middleware.RequestSizeLimitMiddleware(10 << 20)) // 10MB limit

	// Health check endpoint (before rate limiting)
	router.Use(middleware.HealthCheckMiddleware())

	// Rate limiting
	router.Use(middleware.RateLimitMiddleware())

	// API versioning
	router.Use(middleware.APIVersionMiddleware())

	// Content type validation
	router.Use(middleware.ValidateContentTypeMiddleware())

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(authService)
	cpfHandler := handlers.NewCPFHandler(cpfService)
	cpfLifeHandler := handlers.NewCPFLIFEHandler(cpfLifeService)
	calculationsHandler := handlers.NewCalculationsHandler()

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		// Authentication routes (public)
		auth := v1.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.POST("/refresh", authHandler.RefreshToken)
			auth.POST("/logout", authHandler.Logout)
		}

		// Protected routes (require authentication)
		protected := v1.Group("/")
		protected.Use(middleware.AuthMiddleware(authService))
		{
			// User profile routes
			profile := protected.Group("/profile")
			{
				profile.GET("", authHandler.GetProfile)
				profile.PUT("", authHandler.UpdateProfile)
				// profile.DELETE("", authHandler.DeleteProfile) // TODO: Implement
			}

			// CPF routes
			cpf := protected.Group("/cpf")
			{
				// CPF account information
				cpf.GET("/accounts", cpfHandler.GetCPFAccounts)
				cpf.GET("/accounts/:id", cpfHandler.GetCPFAccount)
				cpf.GET("/summary", cpfHandler.GetCPFSummary)

				// CPF transactions
				cpf.POST("/contributions", cpfHandler.ProcessContribution)
				cpf.POST("/withdrawals", cpfHandler.ProcessWithdrawal)
				cpf.POST("/transfers", cpfHandler.TransferBetweenAccounts)
				cpf.GET("/transactions", cpfHandler.GetCPFTransactions)

				// CPF projections and calculations
				cpf.POST("/project", cpfHandler.ProjectCPFBalance)
			}

			// CPF LIFE routes
			cpfLife := protected.Group("/cpf-life")
			{
				cpfLife.POST("/project", cpfLifeHandler.ProjectCPFLIFE)
				cpfLife.POST("/quote", cpfLifeHandler.GetCPFLIFEQuote)
				cpfLife.POST("/optimize", cpfLifeHandler.OptimizeCPFLIFE)
			}

			// Calculation routes
			calculations := protected.Group("/calculations")
			{
				calculations.POST("/cpf-projection", calculationsHandler.CalculateCPFProjection)
				calculations.POST("/housing-affordability", calculationsHandler.CalculateHousingAffordability)
				calculations.POST("/cpf-life", calculationsHandler.CalculateCPFLife)
			}
		}
	}

	return router
}