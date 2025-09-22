package database

import (
	"fmt"
	"log"
	"os"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"backend/src/models"
)

// Database configuration structure
type Config struct {
	Host            string
	Port            string
	User            string
	Password        string
	DBName          string
	SSLMode         string
	TimeZone        string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration
}

// Global database instance
var DB *gorm.DB

// LoadConfig loads database configuration from environment variables
func LoadConfig() *Config {
	return &Config{
		Host:            getEnv("DB_HOST", "localhost"),
		Port:            getEnv("DB_PORT", "5432"),
		User:            getEnv("DB_USER", "finhub"),
		Password:        getEnv("DB_PASSWORD", ""),
		DBName:          getEnv("DB_NAME", "finhub_dev"),
		SSLMode:         getEnv("DB_SSL_MODE", "disable"),
		TimeZone:        getEnv("DB_TIMEZONE", "Asia/Singapore"),
		MaxOpenConns:    25,
		MaxIdleConns:    5,
		ConnMaxLifetime: time.Hour,
		ConnMaxIdleTime: time.Minute * 10,
	}
}

// getEnv gets environment variable with fallback
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// Connect establishes database connection with GORM
func Connect() error {
	config := LoadConfig()

	// Build connection string
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s TimeZone=%s",
		config.Host,
		config.Port,
		config.User,
		config.Password,
		config.DBName,
		config.SSLMode,
		config.TimeZone,
	)

	// Configure GORM logger
	var gormLogger logger.Interface
	if os.Getenv("APP_ENV") == "production" {
		gormLogger = logger.Default.LogMode(logger.Error)
	} else {
		gormLogger = logger.Default.LogMode(logger.Info)
	}

	// Open database connection
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: gormLogger,
		NowFunc: func() time.Time {
			return time.Now().In(time.FixedZone("SGT", 8*3600)) // Singapore timezone
		},
	})

	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}

	// Get underlying SQL database for connection pool configuration
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}

	// Configure connection pool
	sqlDB.SetMaxOpenConns(config.MaxOpenConns)
	sqlDB.SetMaxIdleConns(config.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(config.ConnMaxLifetime)
	sqlDB.SetConnMaxIdleTime(config.ConnMaxIdleTime)

	// Test connection
	if err := sqlDB.Ping(); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}

	// Set global database instance
	DB = db

	log.Printf("Database connected successfully to %s:%s/%s", config.Host, config.Port, config.DBName)
	return nil
}

// AutoMigrate performs automatic database migrations
func AutoMigrate() error {
	if DB == nil {
		return fmt.Errorf("database connection not initialized")
	}

	// Enable UUID extension
	if err := DB.Exec("CREATE EXTENSION IF NOT EXISTS \"uuid-ossp\"").Error; err != nil {
		log.Printf("Warning: Could not enable uuid-ossp extension: %v", err)
	}

	// Enable crypto extension for encryption functions
	if err := DB.Exec("CREATE EXTENSION IF NOT EXISTS \"pgcrypto\"").Error; err != nil {
		log.Printf("Warning: Could not enable pgcrypto extension: %v", err)
	}

	// Perform auto-migration for all models
	err := DB.AutoMigrate(
		&models.UserProfile{},
		&models.CPFAccount{},
		&models.CPFTransaction{},
		&models.ProjectionScenario{},
		&models.ProjectionResult{},
		&models.HousingOption{},
	)

	if err != nil {
		return fmt.Errorf("failed to auto-migrate database: %w", err)
	}

	log.Println("Database auto-migration completed successfully")
	return nil
}

// CreateUpdateTriggers creates triggers for updated_at columns
func CreateUpdateTriggers() error {
	if DB == nil {
		return fmt.Errorf("database connection not initialized")
	}

	// Create trigger function
	triggerFunc := `
	CREATE OR REPLACE FUNCTION update_updated_at_column()
	RETURNS TRIGGER AS $$
	BEGIN
		NEW.updated_at = NOW();
		RETURN NEW;
	END;
	$$ language 'plpgsql';`

	if err := DB.Exec(triggerFunc).Error; err != nil {
		return fmt.Errorf("failed to create trigger function: %w", err)
	}

	// List of tables that need updated_at triggers
	tables := []string{
		"user_profiles",
		"cpf_accounts",
		"cpf_transactions",
		"projection_scenarios",
		"projection_results",
		"housing_options",
	}

	// Create triggers for each table
	for _, table := range tables {
		triggerSQL := fmt.Sprintf(`
		DROP TRIGGER IF EXISTS update_%s_updated_at ON %s;
		CREATE TRIGGER update_%s_updated_at
		BEFORE UPDATE ON %s
		FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();`,
			table, table, table, table)

		if err := DB.Exec(triggerSQL).Error; err != nil {
			log.Printf("Warning: Could not create trigger for %s: %v", table, err)
		}
	}

	log.Println("Database triggers created successfully")
	return nil
}

// CreateHelperFunctions creates useful database functions
func CreateHelperFunctions() error {
	if DB == nil {
		return fmt.Errorf("database connection not initialized")
	}

	// Function to create default CPF accounts for a new user
	createCPFAccountsFunc := `
	CREATE OR REPLACE FUNCTION create_default_cpf_accounts(p_user_id UUID)
	RETURNS VOID AS $$
	BEGIN
		-- Create OA account
		INSERT INTO cpf_accounts (user_id, account_type, interest_rate, current_balance)
		VALUES (p_user_id, 'OA', 0.025, 0)
		ON CONFLICT (user_id, account_type) DO NOTHING;

		-- Create SA account
		INSERT INTO cpf_accounts (user_id, account_type, interest_rate, current_balance)
		VALUES (p_user_id, 'SA', 0.04, 0)
		ON CONFLICT (user_id, account_type) DO NOTHING;

		-- Create MA account
		INSERT INTO cpf_accounts (user_id, account_type, interest_rate, current_balance)
		VALUES (p_user_id, 'MA', 0.04, 0)
		ON CONFLICT (user_id, account_type) DO NOTHING;
	END;
	$$ LANGUAGE plpgsql;`

	if err := DB.Exec(createCPFAccountsFunc).Error; err != nil {
		return fmt.Errorf("failed to create CPF accounts function: %w", err)
	}

	// Function to get total CPF balance
	totalCPFFunc := `
	CREATE OR REPLACE FUNCTION get_total_cpf_balance(p_user_id UUID)
	RETURNS DECIMAL AS $$
	DECLARE
		total_balance DECIMAL(15,2);
	BEGIN
		SELECT COALESCE(SUM(current_balance), 0)
		INTO total_balance
		FROM cpf_accounts
		WHERE user_id = p_user_id AND is_active = true;

		RETURN total_balance;
	END;
	$$ LANGUAGE plpgsql;`

	if err := DB.Exec(totalCPFFunc).Error; err != nil {
		return fmt.Errorf("failed to create total CPF function: %w", err)
	}

	// Function to calculate user's age
	ageFunc := `
	CREATE OR REPLACE FUNCTION calculate_age(birth_date DATE)
	RETURNS INTEGER AS $$
	BEGIN
		IF birth_date IS NULL THEN
			RETURN NULL;
		END IF;

		RETURN EXTRACT(YEAR FROM AGE(birth_date));
	END;
	$$ LANGUAGE plpgsql;`

	if err := DB.Exec(ageFunc).Error; err != nil {
		return fmt.Errorf("failed to create age calculation function: %w", err)
	}

	log.Println("Database helper functions created successfully")
	return nil
}

// SetupRowLevelSecurity enables and configures row-level security
func SetupRowLevelSecurity() error {
	if DB == nil {
		return fmt.Errorf("database connection not initialized")
	}

	// Note: This is a basic setup. In production, you'd want more sophisticated policies
	tables := []string{
		"user_profiles",
		"cpf_accounts",
		"cpf_transactions",
		"projection_scenarios",
		"projection_results",
		"housing_options",
	}

	for _, table := range tables {
		// Enable RLS
		if err := DB.Exec(fmt.Sprintf("ALTER TABLE %s ENABLE ROW LEVEL SECURITY;", table)).Error; err != nil {
			log.Printf("Warning: Could not enable RLS for %s: %v", table, err)
		}

		// Create basic policy (users can only access their own data)
		policySQL := fmt.Sprintf(`
		DROP POLICY IF EXISTS user_access_policy ON %s;
		CREATE POLICY user_access_policy ON %s
		FOR ALL TO PUBLIC
		USING (user_id = current_setting('app.current_user_id', true)::UUID);`,
			table, table)

		if err := DB.Exec(policySQL).Error; err != nil {
			log.Printf("Warning: Could not create RLS policy for %s: %v", table, err)
		}
	}

	log.Println("Row-level security policies configured")
	return nil
}

// InitializeDatabase performs complete database initialization
func InitializeDatabase() error {
	// Connect to database
	if err := Connect(); err != nil {
		return fmt.Errorf("database connection failed: %w", err)
	}

	// Perform auto-migration
	if err := AutoMigrate(); err != nil {
		return fmt.Errorf("auto-migration failed: %w", err)
	}

	// Create triggers
	if err := CreateUpdateTriggers(); err != nil {
		log.Printf("Warning: Trigger creation failed: %v", err)
	}

	// Create helper functions
	if err := CreateHelperFunctions(); err != nil {
		log.Printf("Warning: Helper function creation failed: %v", err)
	}

	// Setup row-level security (optional in development)
	if os.Getenv("ENABLE_RLS") == "true" {
		if err := SetupRowLevelSecurity(); err != nil {
			log.Printf("Warning: RLS setup failed: %v", err)
		}
	}

	log.Println("Database initialization completed successfully")
	return nil
}

// GetDB returns the global database instance
func GetDB() *gorm.DB {
	return DB
}

// Close closes the database connection
func Close() error {
	if DB == nil {
		return nil
	}

	sqlDB, err := DB.DB()
	if err != nil {
		return err
	}

	if err := sqlDB.Close(); err != nil {
		return fmt.Errorf("failed to close database connection: %w", err)
	}

	log.Println("Database connection closed")
	return nil
}

// HealthCheck performs a database health check
func HealthCheck() error {
	if DB == nil {
		return fmt.Errorf("database connection not initialized")
	}

	sqlDB, err := DB.DB()
	if err != nil {
		return fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}

	if err := sqlDB.Ping(); err != nil {
		return fmt.Errorf("database ping failed: %w", err)
	}

	// Check if we can perform a simple query
	var result int
	if err := DB.Raw("SELECT 1").Scan(&result).Error; err != nil {
		return fmt.Errorf("database query test failed: %w", err)
	}

	return nil
}

// GetConnectionStats returns database connection statistics
func GetConnectionStats() map[string]interface{} {
	if DB == nil {
		return map[string]interface{}{
			"status": "disconnected",
		}
	}

	sqlDB, err := DB.DB()
	if err != nil {
		return map[string]interface{}{
			"status": "error",
			"error":  err.Error(),
		}
	}

	stats := sqlDB.Stats()
	return map[string]interface{}{
		"status":           "connected",
		"open_connections": stats.OpenConnections,
		"in_use":          stats.InUse,
		"idle":            stats.Idle,
		"wait_count":      stats.WaitCount,
		"wait_duration":   stats.WaitDuration.String(),
		"max_idle_closed": stats.MaxIdleClosed,
		"max_lifetime_closed": stats.MaxLifetimeClosed,
	}
}