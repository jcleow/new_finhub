package models

import (
	"errors"
	"time"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// CPFAccountType represents the type of CPF account
type CPFAccountType string

const (
	OrdinaryAccount  CPFAccountType = "OA"  // Ordinary Account
	SpecialAccount   CPFAccountType = "SA"  // Special Account
	MedisaveAccount  CPFAccountType = "MA"  // Medisave Account
)

// CPFAccount represents a user's CPF account balances and details
type CPFAccount struct {
	ID        uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// Foreign Key
	UserID uuid.UUID `gorm:"type:uuid;not null;index;uniqueIndex:idx_user_account_type" json:"user_id"`

	// Account Details
	AccountType    CPFAccountType  `gorm:"type:varchar(2);not null;uniqueIndex:idx_user_account_type" json:"account_type"`
	CurrentBalance decimal.Decimal `gorm:"type:decimal(15,2);not null" json:"current_balance"`
	InterestRate   decimal.Decimal `gorm:"type:decimal(5,4);not null" json:"interest_rate"` // e.g., 0.025 for 2.5%

	// Contribution Tracking
	TotalContributions     decimal.Decimal `gorm:"type:decimal(15,2);default:0" json:"total_contributions"`
	EmployeeContributions  decimal.Decimal `gorm:"type:decimal(15,2);default:0" json:"employee_contributions"`
	EmployerContributions  decimal.Decimal `gorm:"type:decimal(15,2);default:0" json:"employer_contributions"`
	VoluntaryContributions decimal.Decimal `gorm:"type:decimal(15,2);default:0" json:"voluntary_contributions"`
	GovernmentTopUps       decimal.Decimal `gorm:"type:decimal(15,2);default:0" json:"government_top_ups"`

	// Interest Tracking
	TotalInterestEarned    decimal.Decimal `gorm:"type:decimal(15,2);default:0" json:"total_interest_earned"`
	YearToDateInterest     decimal.Decimal `gorm:"type:decimal(15,2);default:0" json:"ytd_interest"`

	// Withdrawals and Usage
	TotalWithdrawals       decimal.Decimal `gorm:"type:decimal(15,2);default:0" json:"total_withdrawals"`
	HousingWithdrawals     decimal.Decimal `gorm:"type:decimal(15,2);default:0" json:"housing_withdrawals"`
	EducationWithdrawals   decimal.Decimal `gorm:"type:decimal(15,2);default:0" json:"education_withdrawals"`
	InvestmentWithdrawals  decimal.Decimal `gorm:"type:decimal(15,2);default:0" json:"investment_withdrawals"`
	MedicalWithdrawals     decimal.Decimal `gorm:"type:decimal(15,2);default:0" json:"medical_withdrawals"`

	// Account Status and Compliance
	IsActive               bool      `gorm:"default:true" json:"is_active"`
	LastContributionDate   *time.Time `json:"last_contribution_date,omitempty"`
	LastWithdrawalDate     *time.Time `json:"last_withdrawal_date,omitempty"`
	MeetsMinimumSum        bool      `gorm:"default:false" json:"meets_minimum_sum"`
	MinimumSumShortfall    decimal.Decimal `gorm:"type:decimal(15,2);default:0" json:"minimum_sum_shortfall"`

	// Relationships
	User         UserProfile      `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Transactions []CPFTransaction `gorm:"foreignKey:CPFAccountID" json:"transactions,omitempty"`
}

// BeforeCreate hook to set UUID if not provided
func (c *CPFAccount) BeforeCreate(tx *gorm.DB) error {
	if c.ID == uuid.Nil {
		c.ID = uuid.New()
	}
	return nil
}

// GetAccountTypeName returns the full name of the account type
func (c *CPFAccount) GetAccountTypeName() string {
	switch c.AccountType {
	case OrdinaryAccount:
		return "Ordinary Account"
	case SpecialAccount:
		return "Special Account"
	case MedisaveAccount:
		return "Medisave Account"
	default:
		return "Unknown Account"
	}
}

// GetMinimumSum returns the required minimum sum for this account type
func (c *CPFAccount) GetMinimumSum(userAge int) decimal.Decimal {
	switch c.AccountType {
	case MedisaveAccount:
		if userAge >= 55 {
			return decimal.NewFromInt(68500) // 2024 Medisave Minimum Sum
		}
		return decimal.Zero
	case SpecialAccount:
		if userAge >= 55 {
			return decimal.NewFromInt(198800) // 2024 Basic Retirement Sum (part from SA)
		}
		return decimal.Zero
	case OrdinaryAccount:
		if userAge >= 55 {
			return decimal.NewFromInt(0) // OA can be used to top up retirement sum
		}
		return decimal.Zero
	default:
		return decimal.Zero
	}
}

// CalculateMonthlyInterest calculates the monthly interest for this account
func (c *CPFAccount) CalculateMonthlyInterest() decimal.Decimal {
	monthlyRate := c.InterestRate.Div(decimal.NewFromInt(12))
	return c.CurrentBalance.Mul(monthlyRate).Round(2)
}

// CalculateAnnualInterest calculates the projected annual interest
func (c *CPFAccount) CalculateAnnualInterest() decimal.Decimal {
	return c.CurrentBalance.Mul(c.InterestRate).Round(2)
}

// GetWithdrawalLimit returns the maximum amount that can be withdrawn
func (c *CPFAccount) GetWithdrawalLimit(userAge int, purpose string) decimal.Decimal {
	switch c.AccountType {
	case OrdinaryAccount:
		switch purpose {
		case "housing":
			// Can use up to 100% for property purchase (with conditions)
			return c.CurrentBalance
		case "education":
			// Can use up to 40% for approved education
			return c.CurrentBalance.Mul(decimal.NewFromFloat(0.40))
		case "investment":
			// Can invest up to 35% (with conditions)
			investableAmount := c.CurrentBalance.Sub(decimal.NewFromInt(20000)) // Keep $20,000
			if investableAmount.LessThan(decimal.Zero) {
				return decimal.Zero
			}
			return investableAmount.Mul(decimal.NewFromFloat(0.35))
		case "retirement":
			if userAge >= 55 {
				minSum := c.GetMinimumSum(userAge)
				withdrawable := c.CurrentBalance.Sub(minSum)
				if withdrawable.LessThan(decimal.Zero) {
					return decimal.Zero
				}
				return withdrawable
			}
			return decimal.Zero
		}
	case SpecialAccount:
		switch purpose {
		case "investment":
			// Can invest up to 35% in approved instruments
			investableAmount := c.CurrentBalance.Sub(decimal.NewFromInt(40000)) // Keep $40,000
			if investableAmount.LessThan(decimal.Zero) {
				return decimal.Zero
			}
			return investableAmount.Mul(decimal.NewFromFloat(0.35))
		case "retirement":
			if userAge >= 55 {
				minSum := c.GetMinimumSum(userAge)
				withdrawable := c.CurrentBalance.Sub(minSum)
				if withdrawable.LessThan(decimal.Zero) {
					return decimal.Zero
				}
				return withdrawable
			}
			return decimal.Zero
		}
	case MedisaveAccount:
		switch purpose {
		case "medical":
			// Subject to withdrawal limits and approved treatments
			return c.CurrentBalance
		case "insurance":
			// For approved health insurance premiums
			return c.CurrentBalance.Mul(decimal.NewFromFloat(0.10)) // Simplified limit
		}
	}

	return decimal.Zero
}

// IsEligibleForCPFLife checks if account holder is eligible for CPF LIFE
func (c *CPFAccount) IsEligibleForCPFLife(userAge int, combinedRetirementBalance decimal.Decimal) bool {
	if userAge < 55 {
		return false
	}

	minCPFLifeAmount := decimal.NewFromInt(60000)
	return combinedRetirementBalance.GreaterThanOrEqual(minCPFLifeAmount)
}

// UpdateMinimumSumCompliance updates the minimum sum compliance status
func (c *CPFAccount) UpdateMinimumSumCompliance(userAge int) {
	requiredMinSum := c.GetMinimumSum(userAge)

	if requiredMinSum.GreaterThan(decimal.Zero) {
		if c.CurrentBalance.GreaterThanOrEqual(requiredMinSum) {
			c.MeetsMinimumSum = true
			c.MinimumSumShortfall = decimal.Zero
		} else {
			c.MeetsMinimumSum = false
			c.MinimumSumShortfall = requiredMinSum.Sub(c.CurrentBalance)
		}
	} else {
		c.MeetsMinimumSum = true
		c.MinimumSumShortfall = decimal.Zero
	}
}

// AddContribution adds a contribution to the account
func (c *CPFAccount) AddContribution(amount decimal.Decimal, contributionType string) {
	c.CurrentBalance = c.CurrentBalance.Add(amount)
	c.TotalContributions = c.TotalContributions.Add(amount)

	switch contributionType {
	case "employee":
		c.EmployeeContributions = c.EmployeeContributions.Add(amount)
	case "employer":
		c.EmployerContributions = c.EmployerContributions.Add(amount)
	case "voluntary":
		c.VoluntaryContributions = c.VoluntaryContributions.Add(amount)
	case "government":
		c.GovernmentTopUps = c.GovernmentTopUps.Add(amount)
	}

	now := time.Now()
	c.LastContributionDate = &now
}

// ProcessWithdrawal processes a withdrawal from the account
func (c *CPFAccount) ProcessWithdrawal(amount decimal.Decimal, purpose string) error {
	if amount.GreaterThan(c.CurrentBalance) {
		return errors.New("insufficient balance")
	}

	userAge := 35 // This should be passed from the user context
	withdrawalLimit := c.GetWithdrawalLimit(userAge, purpose)

	if amount.GreaterThan(withdrawalLimit) {
		return errors.New("withdrawal amount exceeds limit")
	}

	c.CurrentBalance = c.CurrentBalance.Sub(amount)
	c.TotalWithdrawals = c.TotalWithdrawals.Add(amount)

	// Track withdrawals by purpose
	switch purpose {
	case "housing":
		c.HousingWithdrawals = c.HousingWithdrawals.Add(amount)
	case "education":
		c.EducationWithdrawals = c.EducationWithdrawals.Add(amount)
	case "investment":
		c.InvestmentWithdrawals = c.InvestmentWithdrawals.Add(amount)
	case "medical":
		c.MedicalWithdrawals = c.MedicalWithdrawals.Add(amount)
	}

	now := time.Now()
	c.LastWithdrawalDate = &now

	return nil
}

// AddInterest adds monthly interest to the account
func (c *CPFAccount) AddInterest() {
	monthlyInterest := c.CalculateMonthlyInterest()
	c.CurrentBalance = c.CurrentBalance.Add(monthlyInterest)
	c.TotalInterestEarned = c.TotalInterestEarned.Add(monthlyInterest)
	c.YearToDateInterest = c.YearToDateInterest.Add(monthlyInterest)
}

// Validate performs validation on CPF account data
func (c *CPFAccount) Validate() error {
	if c.UserID == uuid.Nil {
		return errors.New("user ID is required")
	}

	if c.CurrentBalance.LessThan(decimal.Zero) {
		return ErrInvalidCPFBalance
	}

	validAccountTypes := []CPFAccountType{OrdinaryAccount, SpecialAccount, MedisaveAccount}
	validType := false
	for _, validAccType := range validAccountTypes {
		if c.AccountType == validAccType {
			validType = true
			break
		}
	}
	if !validType {
		return ErrInvalidCPFAccountType
	}

	if c.InterestRate.LessThan(decimal.Zero) || c.InterestRate.GreaterThan(decimal.NewFromFloat(0.10)) {
		return errors.New("interest rate must be between 0% and 10%")
	}

	return nil
}