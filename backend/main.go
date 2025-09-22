package main

import (
	"log"
	"os"
	"backend/src/database"
	"backend/src/routes"
	"backend/src/services"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: Could not load .env file: %v", err)
	}

	// Set Gin mode based on environment
	if os.Getenv("APP_ENV") == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Initialize database
	if err := database.InitializeDatabase(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer database.Close()

	// Initialize services
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "your-super-secret-jwt-key-change-this-in-production"
		log.Printf("Warning: Using default JWT secret. Set JWT_SECRET environment variable for production.")
	}

	authService := services.NewAuthService(jwtSecret)
	cpfService := services.NewCPFAccountService()
	projectionService := services.NewProjectionService()
	housingService := services.NewHousingService(cpfService)
	cpfLifeService := services.NewCPFLIFEService(cpfService)

	// Setup routes
	router := routes.SetupRoutes(
		authService,
		cpfService,
		projectionService,
		housingService,
		cpfLifeService,
	)

	// Development routes disabled for now
	// if os.Getenv("APP_ENV") != "production" {
	//	routes.SetupDevRoutes(router)
	//	routes.SetupTestRoutes(router)
	// }

	// Get port from environment or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Start server
	log.Printf("Starting FinHub API server on port %s", port)
	log.Printf("Environment: %s", os.Getenv("APP_ENV"))
	log.Printf("Database connected successfully")

	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}