package models

import (
	"errors"
	"time"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// ProjectionScenario represents a financial projection scenario
type ProjectionScenario struct {
	ID        uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Foreign Key
	UserID uuid.UUID `gorm:"type:uuid;not null;index" json:"user_id"`

	// Scenario Details
	Name        string `gorm:"type:varchar(100);not null" json:"name"`
	Description string `gorm:"type:text" json:"description,omitempty"`
	IsDefault   bool   `gorm:"default:false" json:"is_default"`
	IsActive    bool   `gorm:"default:true" json:"is_active"`

	// Base Financial Data (starting point)
	CurrentAge           int             `gorm:"not null" json:"current_age"`
	CurrentMonthlySalary decimal.Decimal `gorm:"type:decimal(15,2);not null" json:"current_monthly_salary"`
	CurrentOABalance     decimal.Decimal `gorm:"type:decimal(15,2);not null" json:"current_oa_balance"`
	CurrentSABalance     decimal.Decimal `gorm:"type:decimal(15,2);not null" json:"current_sa_balance"`
	CurrentMABalance     decimal.Decimal `gorm:"type:decimal(15,2);not null" json:"current_ma_balance"`
	CurrentSavings       decimal.Decimal `gorm:"type:decimal(15,2);not null" json:"current_savings"`
	CurrentInvestments   decimal.Decimal `gorm:"type:decimal(15,2);not null" json:"current_investments"`

	// Projection Assumptions
	ProjectionYears      int             `gorm:"not null" json:"projection_years"`
	TargetRetirementAge  int             `gorm:"not null" json:"target_retirement_age"`
	SalaryGrowthRate     decimal.Decimal `gorm:"type:decimal(5,4);not null" json:"salary_growth_rate"` // e.g., 0.03 for 3%
	InvestmentReturnRate decimal.Decimal `gorm:"type:decimal(5,4);not null" json:"investment_return_rate"`
	InflationRate        decimal.Decimal `gorm:"type:decimal(5,4);not null" json:"inflation_rate"`
	AdditionalSavingsRate decimal.Decimal `gorm:"type:decimal(5,4);not null" json:"additional_savings_rate"` // as % of salary

	// Voluntary Contributions
	VoluntaryOATopUp   decimal.Decimal `gorm:"type:decimal(15,2);default:0" json:"voluntary_oa_top_up"`   // annual
	VoluntarySATopUp   decimal.Decimal `gorm:"type:decimal(15,2);default:0" json:"voluntary_sa_top_up"`   // annual
	SRSContributions   decimal.Decimal `gorm:"type:decimal(15,2);default:0" json:"srs_contributions"`    // annual

	// Lifestyle and Expenses
	CurrentMonthlyExpenses  decimal.Decimal `gorm:"type:decimal(15,2);not null" json:"current_monthly_expenses"`
	RetirementExpensesRatio decimal.Decimal `gorm:"type:decimal(3,2);default:0.70" json:"retirement_expenses_ratio"` // 70% of current expenses

	// Property Planning
	PropertyPurchasePlan    bool            `gorm:"default:false" json:"property_purchase_plan"`
	PropertyPurchaseYear    *int            `json:"property_purchase_year,omitempty"`
	PropertyPrice          decimal.Decimal `gorm:"type:decimal(15,2)" json:"property_price"`
	PropertyDownPayment    decimal.Decimal `gorm:"type:decimal(15,2)" json:"property_down_payment"`
	PropertyLoanTenure     int             `json:"property_loan_tenure,omitempty"`
	PropertyLoanRate       decimal.Decimal `gorm:"type:decimal(5,4)" json:"property_loan_rate"`

	// Children Planning
	NumberOfChildren       int             `gorm:"default:0" json:"number_of_children"`
	EducationCostPerChild  decimal.Decimal `gorm:"type:decimal(15,2)" json:"education_cost_per_child"`
	ChildEducationYears    []int           `gorm:"type:json" json:"child_education_years,omitempty"`

	// Healthcare Planning
	HealthcareInflationRate decimal.Decimal `gorm:"type:decimal(5,4);default:0.05" json:"healthcare_inflation_rate"`
	LongTermCareReserve    decimal.Decimal `gorm:"type:decimal(15,2)" json:"long_term_care_reserve"`

	// Risk Management
	RiskTolerance          string          `gorm:"type:varchar(20)" json:"risk_tolerance"` // Conservative, Moderate, Aggressive
	EmergencyFundMonths    int             `gorm:"default:6" json:"emergency_fund_months"`
	InsuranceCoverageRatio decimal.Decimal `gorm:"type:decimal(3,2);default:0.10" json:"insurance_coverage_ratio"` // % of salary

	// Calculation Metadata
	LastCalculatedAt       *time.Time `json:"last_calculated_at,omitempty"`
	CalculationVersion     string     `gorm:"type:varchar(20)" json:"calculation_version,omitempty"`

	// Relationships
	User             UserProfile        `gorm:"foreignKey:UserID" json:"user,omitempty"`
	ProjectionResults []ProjectionResult `gorm:"foreignKey:ScenarioID" json:"projection_results,omitempty"`
}

// BeforeCreate hook to set UUID if not provided
func (p *ProjectionScenario) BeforeCreate(tx *gorm.DB) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	return nil
}

// GetTotalCurrentCPF returns the total current CPF balance across all accounts
func (p *ProjectionScenario) GetTotalCurrentCPF() decimal.Decimal {
	return p.CurrentOABalance.Add(p.CurrentSABalance).Add(p.CurrentMABalance)
}

// GetTotalCurrentWealth returns the total current wealth including CPF, savings, and investments
func (p *ProjectionScenario) GetTotalCurrentWealth() decimal.Decimal {
	return p.GetTotalCurrentCPF().Add(p.CurrentSavings).Add(p.CurrentInvestments)
}

// GetAnnualSalary returns the current annual salary
func (p *ProjectionScenario) GetAnnualSalary() decimal.Decimal {
	return p.CurrentMonthlySalary.Mul(decimal.NewFromInt(12))
}

// GetAnnualExpenses returns the current annual expenses
func (p *ProjectionScenario) GetAnnualExpenses() decimal.Decimal {
	return p.CurrentMonthlyExpenses.Mul(decimal.NewFromInt(12))
}

// GetYearsToRetirement calculates years from current age to target retirement age
func (p *ProjectionScenario) GetYearsToRetirement() int {
	if p.CurrentAge >= p.TargetRetirementAge {
		return 0
	}
	return p.TargetRetirementAge - p.CurrentAge
}

// GetSavingsRate calculates the current savings rate as percentage of salary
func (p *ProjectionScenario) GetSavingsRate() decimal.Decimal {
	if p.CurrentMonthlySalary.Equal(decimal.Zero) {
		return decimal.Zero
	}

	monthlySavings := p.CurrentMonthlySalary.Sub(p.CurrentMonthlyExpenses)
	if monthlySavings.LessThan(decimal.Zero) {
		return decimal.Zero
	}

	return monthlySavings.Div(p.CurrentMonthlySalary).Mul(decimal.NewFromInt(100))
}

// IsPropertyPurchasePlanned checks if property purchase is planned within projection period
func (p *ProjectionScenario) IsPropertyPurchasePlanned() bool {
	if !p.PropertyPurchasePlan || p.PropertyPurchaseYear == nil {
		return false
	}

	currentYear := time.Now().Year()
	projectionEndYear := currentYear + p.ProjectionYears

	return *p.PropertyPurchaseYear >= currentYear && *p.PropertyPurchaseYear <= projectionEndYear
}

// GetRequiredEmergencyFund calculates the required emergency fund
func (p *ProjectionScenario) GetRequiredEmergencyFund() decimal.Decimal {
	return p.CurrentMonthlyExpenses.Mul(decimal.NewFromInt(int64(p.EmergencyFundMonths)))
}

// GetTotalEducationCosts calculates total education costs for all children
func (p *ProjectionScenario) GetTotalEducationCosts() decimal.Decimal {
	return p.EducationCostPerChild.Mul(decimal.NewFromInt(int64(p.NumberOfChildren)))
}

// GetRetirementIncomeNeed calculates the monthly income needed in retirement
func (p *ProjectionScenario) GetRetirementIncomeNeed() decimal.Decimal {
	currentExpenses := p.CurrentMonthlyExpenses

	// Apply inflation adjustment
	yearsToRetirement := decimal.NewFromInt(int64(p.GetYearsToRetirement()))
	inflationFactor := decimal.NewFromInt(1).Add(p.InflationRate).Pow(yearsToRetirement)

	futureExpenses := currentExpenses.Mul(inflationFactor)

	// Apply retirement expenses ratio (typically 70-80% of current expenses)
	return futureExpenses.Mul(p.RetirementExpensesRatio)
}

// GetProjectedCPFAtRetirement estimates CPF balance at retirement (simplified calculation)
func (p *ProjectionScenario) GetProjectedCPFAtRetirement() decimal.Decimal {
	yearsToRetirement := decimal.NewFromInt(int64(p.GetYearsToRetirement()))

	// Simple compound growth calculation (actual calculation would be more complex)
	cpfGrowthRate := decimal.NewFromFloat(0.035) // Average CPF interest rate
	growthFactor := decimal.NewFromInt(1).Add(cpfGrowthRate).Pow(yearsToRetirement)

	currentCPF := p.GetTotalCurrentCPF()
	return currentCPF.Mul(growthFactor)
}

// IsConservativeScenario checks if this is a conservative projection scenario
func (p *ProjectionScenario) IsConservativeScenario() bool {
	return p.RiskTolerance == "Conservative" &&
		   p.InvestmentReturnRate.LessThanOrEqual(decimal.NewFromFloat(0.04)) &&
		   p.SalaryGrowthRate.LessThanOrEqual(decimal.NewFromFloat(0.03))
}

// IsOptimisticScenario checks if this is an optimistic projection scenario
func (p *ProjectionScenario) IsOptimisticScenario() bool {
	return p.RiskTolerance == "Aggressive" &&
		   p.InvestmentReturnRate.GreaterThan(decimal.NewFromFloat(0.07)) &&
		   p.SalaryGrowthRate.GreaterThan(decimal.NewFromFloat(0.05))
}

// GenerateDefaultScenarios creates a set of default scenarios for a user
func GenerateDefaultScenarios(userID uuid.UUID, userProfile *UserProfile) []*ProjectionScenario {
	baseScenario := &ProjectionScenario{
		UserID:                  userID,
		CurrentAge:             userProfile.GetAge(),
		CurrentMonthlySalary:   userProfile.MonthlySalary,
		CurrentOABalance:       decimal.Zero, // To be populated from actual CPF data
		CurrentSABalance:       decimal.Zero,
		CurrentMABalance:       decimal.Zero,
		CurrentSavings:         decimal.Zero,
		CurrentInvestments:     decimal.Zero,
		ProjectionYears:        userProfile.YearsToRetirement(),
		TargetRetirementAge:    userProfile.RetirementAge,
		CurrentMonthlyExpenses: userProfile.MonthlyExpenses,
		RiskTolerance:          userProfile.RiskTolerance,
	}

	// Conservative Scenario
	conservative := *baseScenario
	conservative.ID = uuid.New()
	conservative.Name = "Conservative Planning"
	conservative.Description = "Conservative assumptions for secure retirement planning"
	conservative.SalaryGrowthRate = decimal.NewFromFloat(0.025)    // 2.5%
	conservative.InvestmentReturnRate = decimal.NewFromFloat(0.04) // 4%
	conservative.InflationRate = decimal.NewFromFloat(0.025)       // 2.5%
	conservative.AdditionalSavingsRate = decimal.NewFromFloat(0.10) // 10% of salary
	conservative.RiskTolerance = "Conservative"

	// Moderate Scenario (Default)
	moderate := *baseScenario
	moderate.ID = uuid.New()
	moderate.Name = "Balanced Planning"
	moderate.Description = "Balanced assumptions for steady wealth growth"
	moderate.IsDefault = true
	moderate.SalaryGrowthRate = decimal.NewFromFloat(0.035)        // 3.5%
	moderate.InvestmentReturnRate = decimal.NewFromFloat(0.06)     // 6%
	moderate.InflationRate = decimal.NewFromFloat(0.03)            // 3%
	moderate.AdditionalSavingsRate = decimal.NewFromFloat(0.15)    // 15% of salary
	moderate.RiskTolerance = "Moderate"

	// Optimistic Scenario
	optimistic := *baseScenario
	optimistic.ID = uuid.New()
	optimistic.Name = "Growth-Focused Planning"
	optimistic.Description = "Optimistic assumptions for accelerated wealth building"
	optimistic.SalaryGrowthRate = decimal.NewFromFloat(0.05)       // 5%
	optimistic.InvestmentReturnRate = decimal.NewFromFloat(0.08)   // 8%
	optimistic.InflationRate = decimal.NewFromFloat(0.035)         // 3.5%
	optimistic.AdditionalSavingsRate = decimal.NewFromFloat(0.20)  // 20% of salary
	optimistic.RiskTolerance = "Aggressive"

	return []*ProjectionScenario{&conservative, &moderate, &optimistic}
}

// Validate performs validation on projection scenario data
func (p *ProjectionScenario) Validate() error {
	if p.UserID == uuid.Nil {
		return errors.New("user ID is required")
	}

	if p.Name == "" {
		return errors.New("scenario name is required")
	}

	if p.CurrentAge < 18 || p.CurrentAge > 70 {
		return errors.New("current age must be between 18 and 70")
	}

	if p.TargetRetirementAge <= p.CurrentAge {
		return errors.New("target retirement age must be greater than current age")
	}

	if p.TargetRetirementAge < 55 || p.TargetRetirementAge > 70 {
		return errors.New("target retirement age must be between 55 and 70")
	}

	if p.ProjectionYears < 1 || p.ProjectionYears > 50 {
		return ErrInvalidProjectionYears
	}

	if p.CurrentMonthlySalary.LessThan(decimal.Zero) {
		return ErrInvalidSalary
	}

	// Validate growth rates
	if p.SalaryGrowthRate.LessThan(decimal.NewFromFloat(-0.10)) ||
	   p.SalaryGrowthRate.GreaterThan(decimal.NewFromFloat(0.20)) {
		return errors.New("salary growth rate must be between -10% and 20%")
	}

	if p.InvestmentReturnRate.LessThan(decimal.NewFromFloat(-0.20)) ||
	   p.InvestmentReturnRate.GreaterThan(decimal.NewFromFloat(0.30)) {
		return errors.New("investment return rate must be between -20% and 30%")
	}

	if p.InflationRate.LessThan(decimal.Zero) ||
	   p.InflationRate.GreaterThan(decimal.NewFromFloat(0.10)) {
		return errors.New("inflation rate must be between 0% and 10%")
	}

	// Validate property purchase plan
	if p.PropertyPurchasePlan {
		if p.PropertyPrice.LessThanOrEqual(decimal.Zero) {
			return ErrInvalidPropertyPrice
		}

		if p.PropertyPurchaseYear != nil {
			currentYear := time.Now().Year()
			if *p.PropertyPurchaseYear < currentYear ||
			   *p.PropertyPurchaseYear > currentYear+p.ProjectionYears {
				return errors.New("property purchase year must be within projection period")
			}
		}
	}

	return nil
}