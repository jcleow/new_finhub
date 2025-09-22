package services

import (
	"errors"
	"time"
	"crypto/rand"
	"encoding/base64"
	"backend/src/models"
	"backend/src/database"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// AuthService handles authentication and authorization
type AuthService struct {
	db        *gorm.DB
	jwtSecret []byte
}

// NewAuthService creates a new authentication service
func NewAuthService(jwtSecret string) *AuthService {
	return &AuthService{
		db:        database.GetDB(),
		jwtSecret: []byte(jwtSecret),
	}
}

// JWTClaims represents JWT token claims
type JWTClaims struct {
	UserID    uuid.UUID `json:"user_id"`
	Email     string    `json:"email"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	jwt.RegisteredClaims
}

// RegisterRequest represents user registration request
type RegisterRequest struct {
	Email           string `json:"email" binding:"required,email"`
	FirstName       string `json:"first_name" binding:"required"`
	LastName        string `json:"last_name" binding:"required"`
	Password        string `json:"password" binding:"required,min=8"`
	ConfirmPassword string `json:"confirm_password" binding:"required"`
	DataConsent     bool   `json:"data_consent" binding:"required"`
	MarketingConsent bool  `json:"marketing_consent"`
}

// LoginRequest represents user login request
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// AuthResponse represents authentication response
type AuthResponse struct {
	Token        string               `json:"token"`
	RefreshToken string               `json:"refresh_token"`
	User         *models.UserProfile  `json:"user"`
	ExpiresAt    time.Time            `json:"expires_at"`
}

// PasswordResetRequest represents password reset request
type PasswordResetRequest struct {
	Email string `json:"email" binding:"required,email"`
}

// PasswordResetConfirmRequest represents password reset confirmation
type PasswordResetConfirmRequest struct {
	Token           string `json:"token" binding:"required"`
	Password        string `json:"password" binding:"required,min=8"`
	ConfirmPassword string `json:"confirm_password" binding:"required"`
}

// Register creates a new user account
func (a *AuthService) Register(req RegisterRequest) (*AuthResponse, error) {
	// Validate password confirmation
	if req.Password != req.ConfirmPassword {
		return nil, errors.New("passwords do not match")
	}

	// Check if user already exists
	var existingUser models.UserProfile
	if err := a.db.Where("email = ?", req.Email).First(&existingUser).Error; err == nil {
		return nil, errors.New("user with this email already exists")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.New("failed to hash password")
	}

	// Create user profile
	user := models.UserProfile{
		Email:                req.Email,
		FirstName:            req.FirstName,
		LastName:             req.LastName,
		PasswordHash:         string(hashedPassword),
		DataConsentGiven:     req.DataConsent,
		MarketingConsentGiven: req.MarketingConsent,
		DataConsentDate:      timePtr(time.Now()),
		AccountStatus:        "active", // Active for MVP (no email verification required)
		RetirementAge:        65,        // Default retirement age
		ExpectedRetirementYears: 20,     // Default retirement period
		RiskTolerance:        "Moderate",
		InvestmentExperience: "Beginner",
	}

	// Validate user data
	if err := user.Validate(); err != nil {
		return nil, err
	}

	// Start transaction
	tx := a.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Create user
	if err := tx.Create(&user).Error; err != nil {
		tx.Rollback()
		return nil, errors.New("failed to create user")
	}

	// Create default CPF accounts using database function
	if err := tx.Exec("SELECT create_default_cpf_accounts(?)", user.ID).Error; err != nil {
		tx.Rollback()
		return nil, errors.New("failed to create default CPF accounts")
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return nil, errors.New("failed to complete registration")
	}

	// Generate JWT token
	token, refreshToken, expiresAt, err := a.generateTokens(&user)
	if err != nil {
		return nil, errors.New("failed to generate authentication token")
	}

	// Send verification email (in a real implementation)
	go a.sendVerificationEmail(&user)

	return &AuthResponse{
		Token:        token,
		RefreshToken: refreshToken,
		User:         &user,
		ExpiresAt:    expiresAt,
	}, nil
}

// Login authenticates a user and returns JWT token
func (a *AuthService) Login(req LoginRequest) (*AuthResponse, error) {
	var user models.UserProfile

	// Find user by email
	if err := a.db.Where("email = ?", req.Email).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("invalid email or password")
		}
		return nil, errors.New("database error")
	}

	// Check account status
	if user.AccountStatus == "suspended" {
		return nil, errors.New("account is suspended")
	}

	// Verify password
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, errors.New("invalid email or password")
	}

	// Update last login
	now := time.Now()
	user.LastLoginAt = &now
	a.db.Save(&user)

	// Generate JWT token
	token, refreshToken, expiresAt, err := a.generateTokens(&user)
	if err != nil {
		return nil, errors.New("failed to generate authentication token")
	}

	return &AuthResponse{
		Token:        token,
		RefreshToken: refreshToken,
		User:         &user,
		ExpiresAt:    expiresAt,
	}, nil
}

// RefreshToken generates a new access token using refresh token
func (a *AuthService) RefreshToken(refreshToken string) (*AuthResponse, error) {
	// Parse and validate refresh token
	claims := &JWTClaims{}
	token, err := jwt.ParseWithClaims(refreshToken, claims, func(token *jwt.Token) (interface{}, error) {
		return a.jwtSecret, nil
	})

	if err != nil || !token.Valid {
		return nil, errors.New("invalid refresh token")
	}

	// Check if token is a refresh token (longer expiration)
	if claims.RegisteredClaims.Subject != "refresh" {
		return nil, errors.New("invalid token type")
	}

	// Get user from database
	var user models.UserProfile
	if err := a.db.Where("id = ?", claims.UserID).First(&user).Error; err != nil {
		return nil, errors.New("user not found")
	}

	// Check account status
	if user.AccountStatus != "active" {
		return nil, errors.New("account is not active")
	}

	// Generate new tokens
	newToken, newRefreshToken, expiresAt, err := a.generateTokens(&user)
	if err != nil {
		return nil, errors.New("failed to generate new token")
	}

	return &AuthResponse{
		Token:        newToken,
		RefreshToken: newRefreshToken,
		User:         &user,
		ExpiresAt:    expiresAt,
	}, nil
}

// VerifyToken validates a JWT token and returns user claims
func (a *AuthService) VerifyToken(tokenString string) (*JWTClaims, error) {
	claims := &JWTClaims{}

	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		// Validate signing method
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("invalid signing method")
		}
		return a.jwtSecret, nil
	})

	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, errors.New("invalid token")
	}

	// Check if token is an access token (not refresh)
	if claims.RegisteredClaims.Subject == "refresh" {
		return nil, errors.New("refresh token cannot be used for authentication")
	}

	return claims, nil
}

// GetUserByToken retrieves user from database using JWT token
func (a *AuthService) GetUserByToken(tokenString string) (*models.UserProfile, error) {
	claims, err := a.VerifyToken(tokenString)
	if err != nil {
		return nil, err
	}

	var user models.UserProfile
	if err := a.db.Where("id = ?", claims.UserID).First(&user).Error; err != nil {
		return nil, errors.New("user not found")
	}

	if user.AccountStatus != "active" {
		return nil, errors.New("account is not active")
	}

	return &user, nil
}

// RequestPasswordReset initiates password reset process
func (a *AuthService) RequestPasswordReset(req PasswordResetRequest) error {
	var user models.UserProfile
	if err := a.db.Where("email = ?", req.Email).First(&user).Error; err != nil {
		// Don't reveal if email exists or not for security
		return nil
	}

	// Generate password reset token (simplified - in production, store in database)
	resetToken := a.generateSecureToken()

	// Send password reset email (in a real implementation)
	go a.sendPasswordResetEmail(&user, resetToken)

	return nil
}

// ConfirmPasswordReset resets user password with token
func (a *AuthService) ConfirmPasswordReset(req PasswordResetConfirmRequest) error {
	// Validate password confirmation
	if req.Password != req.ConfirmPassword {
		return errors.New("passwords do not match")
	}

	// In a real implementation, you would:
	// 1. Validate the reset token from database
	// 2. Check token expiration
	// 3. Get user associated with token
	// For now, this is a simplified implementation

	// Hash new password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return errors.New("failed to hash password")
	}

	// Update user password (simplified - in production, get user by token)
	// This would need proper token validation and user lookup
	_ = hashedPassword

	return nil
}

// VerifyEmail verifies user email address
func (a *AuthService) VerifyEmail(token string) error {
	// In a real implementation, you would:
	// 1. Parse and validate the email verification token
	// 2. Find the user associated with the token
	// 3. Mark email as verified
	// 4. Activate the account

	// For now, this is a placeholder
	return nil
}

// ChangePassword changes user password (when authenticated)
func (a *AuthService) ChangePassword(userID uuid.UUID, currentPassword, newPassword string) error {
	var user models.UserProfile
	if err := a.db.Where("id = ?", userID).First(&user).Error; err != nil {
		return errors.New("user not found")
	}

	// Verify current password
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(currentPassword)); err != nil {
		return errors.New("current password is incorrect")
	}

	// Hash new password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return errors.New("failed to hash new password")
	}

	// Update password
	user.PasswordHash = string(hashedPassword)
	if err := a.db.Save(&user).Error; err != nil {
		return errors.New("failed to update password")
	}

	return nil
}

// UpdateProfile updates user profile information
func (a *AuthService) UpdateProfile(userID uuid.UUID, updates map[string]interface{}) (*models.UserProfile, error) {
	var user models.UserProfile
	if err := a.db.Where("id = ?", userID).First(&user).Error; err != nil {
		return nil, errors.New("user not found")
	}

	// Update allowed fields
	allowedFields := []string{
		"first_name", "last_name", "phone_number", "address", "postal_code",
		"date_of_birth", "gender", "marital_status", "nationality", "residency_status",
		"employment_status", "occupation", "industry", "monthly_salary", "annual_bonus",
		"spouse_name", "spouse_age", "spouse_monthly_salary", "spouse_annual_bonus",
		"number_of_children", "number_of_elderly_parents", "retirement_age",
		"expected_retirement_years", "risk_tolerance", "investment_experience",
		"financial_goals", "monthly_expenses",
	}

	updateData := make(map[string]interface{})
	for _, field := range allowedFields {
		if value, exists := updates[field]; exists {
			updateData[field] = value
		}
	}

	if len(updateData) == 0 {
		return &user, nil
	}

	// Perform update
	if err := a.db.Model(&user).Updates(updateData).Error; err != nil {
		return nil, errors.New("failed to update profile")
	}

	// Reload user with updated data
	if err := a.db.Where("id = ?", userID).First(&user).Error; err != nil {
		return nil, errors.New("failed to reload user")
	}

	return &user, nil
}

// generateTokens creates access and refresh JWT tokens
func (a *AuthService) generateTokens(user *models.UserProfile) (string, string, time.Time, error) {
	now := time.Now()
	accessExpiry := now.Add(time.Hour * 24)      // 24 hours
	refreshExpiry := now.Add(time.Hour * 24 * 7) // 7 days

	// Access token claims
	accessClaims := JWTClaims{
		UserID:    user.ID,
		Email:     user.Email,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(accessExpiry),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			Issuer:    "finhub",
			Subject:   "access",
		},
	}

	// Refresh token claims
	refreshClaims := JWTClaims{
		UserID: user.ID,
		Email:  user.Email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(refreshExpiry),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			Issuer:    "finhub",
			Subject:   "refresh",
		},
	}

	// Generate access token
	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)
	accessTokenString, err := accessToken.SignedString(a.jwtSecret)
	if err != nil {
		return "", "", time.Time{}, err
	}

	// Generate refresh token
	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)
	refreshTokenString, err := refreshToken.SignedString(a.jwtSecret)
	if err != nil {
		return "", "", time.Time{}, err
	}

	return accessTokenString, refreshTokenString, accessExpiry, nil
}

// generateSecureToken generates a cryptographically secure random token
func (a *AuthService) generateSecureToken() string {
	bytes := make([]byte, 32)
	rand.Read(bytes)
	return base64.URLEncoding.EncodeToString(bytes)
}

// sendVerificationEmail sends email verification (placeholder)
func (a *AuthService) sendVerificationEmail(user *models.UserProfile) {
	// In a real implementation, this would send an email
	// using a service like SendGrid, AWS SES, etc.
}

// sendPasswordResetEmail sends password reset email (placeholder)
func (a *AuthService) sendPasswordResetEmail(user *models.UserProfile, token string) {
	// In a real implementation, this would send a password reset email
}

// Helper function to create time pointer
func timePtr(t time.Time) *time.Time {
	return &t
}