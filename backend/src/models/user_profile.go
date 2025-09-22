package models

import (
	"time"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// UserProfile represents a user's basic profile information
type UserProfile struct {
	ID        uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Basic Information
	Email     string `gorm:"uniqueIndex;not null" json:"email"`
	FirstName string `gorm:"not null" json:"first_name"`
	LastName  string `gorm:"not null" json:"last_name"`

	// Personal Details
	DateOfBirth   *time.Time `json:"date_of_birth,omitempty"`
	Gender        string     `gorm:"type:varchar(10)" json:"gender,omitempty"` // Male, Female
	MaritalStatus string     `gorm:"type:varchar(20)" json:"marital_status,omitempty"` // Single, Married, Divorced, Widowed
	Nationality   string     `gorm:"type:varchar(50)" json:"nationality,omitempty"`
	ResidencyStatus string   `gorm:"type:varchar(30)" json:"residency_status,omitempty"` // Citizen, PR, Foreigner

	// Contact Information
	PhoneNumber string `json:"phone_number,omitempty"`
	Address     string `json:"address,omitempty"`
	PostalCode  string `gorm:"type:varchar(10)" json:"postal_code,omitempty"`

	// Employment Information
	EmploymentStatus string          `gorm:"type:varchar(30)" json:"employment_status,omitempty"` // Employed, Self-employed, Unemployed, Retired
	Occupation       string          `json:"occupation,omitempty"`
	Industry         string          `json:"industry,omitempty"`
	MonthlySalary    decimal.Decimal `gorm:"type:decimal(15,2)" json:"monthly_salary"`
	AnnualBonus      decimal.Decimal `gorm:"type:decimal(15,2)" json:"annual_bonus"`

	// Spouse Information (if applicable)
	SpouseName         string          `json:"spouse_name,omitempty"`
	SpouseAge          *int            `json:"spouse_age,omitempty"`
	SpouseMonthlySalary decimal.Decimal `gorm:"type:decimal(15,2)" json:"spouse_monthly_salary"`
	SpouseAnnualBonus   decimal.Decimal `gorm:"type:decimal(15,2)" json:"spouse_annual_bonus"`

	// Dependents
	NumberOfChildren        int `json:"number_of_children"`
	NumberOfElderlyParents  int `json:"number_of_elderly_parents"`

	// Financial Goals & Risk Profile
	RetirementAge           int             `json:"retirement_age"`
	ExpectedRetirementYears int             `json:"expected_retirement_years"`
	RiskTolerance          string          `gorm:"type:varchar(20)" json:"risk_tolerance"` // Conservative, Moderate, Aggressive
	InvestmentExperience   string          `gorm:"type:varchar(30)" json:"investment_experience"` // Beginner, Intermediate, Advanced
	FinancialGoals         []string        `gorm:"type:json" json:"financial_goals,omitempty"` // ["retirement", "property", "education", "emergency"]
	MonthlyExpenses        decimal.Decimal `gorm:"type:decimal(15,2)" json:"monthly_expenses"`

	// Privacy & Compliance
	DataConsentGiven      bool      `gorm:"not null;default:false" json:"data_consent_given"`
	DataConsentDate       *time.Time `json:"data_consent_date,omitempty"`
	MarketingConsentGiven bool      `gorm:"default:false" json:"marketing_consent_given"`
	LastLoginAt           *time.Time `json:"last_login_at,omitempty"`

	// Security
	PasswordHash       string `gorm:"not null" json:"-"` // Never include in JSON responses
	IsEmailVerified    bool   `gorm:"default:false" json:"is_email_verified"`
	EmailVerifiedAt    *time.Time `json:"email_verified_at,omitempty"`
	TwoFactorEnabled   bool   `gorm:"default:false" json:"two_factor_enabled"`
	AccountStatus      string `gorm:"type:varchar(20);default:'active'" json:"account_status"` // active, suspended, pending

	// Relationships
	CPFAccounts       []CPFAccount       `gorm:"foreignKey:UserID" json:"cpf_accounts,omitempty"`
	ProjectionScenarios []ProjectionScenario `gorm:"foreignKey:UserID" json:"projection_scenarios,omitempty"`
	HousingOptions    []HousingOption    `gorm:"foreignKey:UserID" json:"housing_options,omitempty"`
}

// BeforeCreate hook to set UUID if not provided
func (u *UserProfile) BeforeCreate(tx *gorm.DB) error {
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	return nil
}

// GetAge calculates the user's age from date of birth
func (u *UserProfile) GetAge() int {
	if u.DateOfBirth == nil {
		return 0
	}

	now := time.Now()
	age := now.Year() - u.DateOfBirth.Year()

	// Adjust if birthday hasn't occurred this year
	if now.YearDay() < u.DateOfBirth.YearDay() {
		age--
	}

	return age
}

// GetCombinedMonthlySalary returns combined salary of user and spouse
func (u *UserProfile) GetCombinedMonthlySalary() decimal.Decimal {
	return u.MonthlySalary.Add(u.SpouseMonthlySalary)
}

// GetCombinedAnnualSalary returns combined annual salary including bonuses
func (u *UserProfile) GetCombinedAnnualSalary() decimal.Decimal {
	userAnnual := u.MonthlySalary.Mul(decimal.NewFromInt(12)).Add(u.AnnualBonus)
	spouseAnnual := u.SpouseMonthlySalary.Mul(decimal.NewFromInt(12)).Add(u.SpouseAnnualBonus)
	return userAnnual.Add(spouseAnnual)
}

// IsMarried checks if user is married
func (u *UserProfile) IsMarried() bool {
	return u.MaritalStatus == "Married"
}

// IsSingaporean checks if user is a Singapore citizen
func (u *UserProfile) IsSingaporean() bool {
	return u.ResidencyStatus == "Citizen"
}

// HasDependents checks if user has any dependents
func (u *UserProfile) HasDependents() bool {
	return u.NumberOfChildren > 0 || u.NumberOfElderlyParents > 0
}

// YearsToRetirement calculates years remaining until retirement
func (u *UserProfile) YearsToRetirement() int {
	currentAge := u.GetAge()
	if currentAge >= u.RetirementAge {
		return 0
	}
	return u.RetirementAge - currentAge
}

// IsEligibleForCPF checks basic CPF eligibility (age and residency)
func (u *UserProfile) IsEligibleForCPF() bool {
	age := u.GetAge()
	return age >= 16 && (u.IsSingaporean() || u.ResidencyStatus == "PR")
}

// IsEligibleForHDB checks basic HDB eligibility
func (u *UserProfile) IsEligibleForHDB() bool {
	age := u.GetAge()
	isEligibleAge := age >= 21
	isEligibleStatus := u.IsSingaporean() || u.ResidencyStatus == "PR"

	// Additional criteria would be checked elsewhere (income ceiling, etc.)
	return isEligibleAge && isEligibleStatus
}

// GetRiskProfile returns a structured risk profile
func (u *UserProfile) GetRiskProfile() map[string]interface{} {
	return map[string]interface{}{
		"risk_tolerance":         u.RiskTolerance,
		"investment_experience":  u.InvestmentExperience,
		"years_to_retirement":    u.YearsToRetirement(),
		"has_dependents":         u.HasDependents(),
		"employment_stability":   u.EmploymentStatus == "Employed",
	}
}

// Validate performs basic validation on user profile data
func (u *UserProfile) Validate() error {
	if u.Email == "" {
		return ErrEmailRequired
	}

	if u.FirstName == "" {
		return ErrFirstNameRequired
	}

	if u.LastName == "" {
		return ErrLastNameRequired
	}

	if u.MonthlySalary.LessThan(decimal.Zero) {
		return ErrInvalidSalary
	}

	if u.SpouseMonthlySalary.LessThan(decimal.Zero) {
		return ErrInvalidSpouseSalary
	}

	if u.RetirementAge < 55 || u.RetirementAge > 70 {
		return ErrInvalidRetirementAge
	}

	// Validate risk tolerance
	validRiskLevels := []string{"Conservative", "Moderate", "Aggressive"}
	if u.RiskTolerance != "" && !contains(validRiskLevels, u.RiskTolerance) {
		return ErrInvalidRiskTolerance
	}

	return nil
}

// Helper function to check if slice contains a string
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}