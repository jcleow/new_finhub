package models

import (
	"errors"
	"time"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// ProjectionResult represents the calculated result for a specific year in a financial projection
type ProjectionResult struct {
	ID        uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// Foreign Keys
	ScenarioID uuid.UUID `gorm:"type:uuid;not null;index" json:"scenario_id"`
	UserID     uuid.UUID `gorm:"type:uuid;not null;index" json:"user_id"`

	// Projection Metadata
	ProjectionYear int `gorm:"not null;index" json:"projection_year"` // Year 1, 2, 3, etc.
	AgeAtYear      int `gorm:"not null" json:"age_at_year"`
	CalendarYear   int `gorm:"not null" json:"calendar_year"`

	// Income and Salary
	MonthlySalary  decimal.Decimal `gorm:"type:decimal(15,2);not null" json:"monthly_salary"`
	AnnualSalary   decimal.Decimal `gorm:"type:decimal(15,2);not null" json:"annual_salary"`
	AnnualBonus    decimal.Decimal `gorm:"type:decimal(15,2)" json:"annual_bonus"`
	TotalIncome    decimal.Decimal `gorm:"type:decimal(15,2);not null" json:"total_income"`

	// CPF Balances
	OABalance    decimal.Decimal `gorm:"type:decimal(15,2);not null" json:"oa_balance"`
	SABalance    decimal.Decimal `gorm:"type:decimal(15,2);not null" json:"sa_balance"`
	MABalance    decimal.Decimal `gorm:"type:decimal(15,2);not null" json:"ma_balance"`
	TotalCPF     decimal.Decimal `gorm:"type:decimal(15,2);not null" json:"total_cpf"`

	// CPF Contributions (Annual)
	OAContribution       decimal.Decimal `gorm:"type:decimal(15,2)" json:"oa_contribution"`
	SAContribution       decimal.Decimal `gorm:"type:decimal(15,2)" json:"sa_contribution"`
	MAContribution       decimal.Decimal `gorm:"type:decimal(15,2)" json:"ma_contribution"`
	TotalCPFContribution decimal.Decimal `gorm:"type:decimal(15,2)" json:"total_cpf_contribution"`
	VoluntaryContribution decimal.Decimal `gorm:"type:decimal(15,2)" json:"voluntary_contribution"`

	// CPF Interest Earned (Annual)
	OAInterest    decimal.Decimal `gorm:"type:decimal(15,2)" json:"oa_interest"`
	SAInterest    decimal.Decimal `gorm:"type:decimal(15,2)" json:"sa_interest"`
	MAInterest    decimal.Decimal `gorm:"type:decimal(15,2)" json:"ma_interest"`
	TotalInterest decimal.Decimal `gorm:"type:decimal(15,2)" json:"total_interest"`

	// Other Savings and Investments
	CashSavings      decimal.Decimal `gorm:"type:decimal(15,2)" json:"cash_savings"`
	Investments      decimal.Decimal `gorm:"type:decimal(15,2)" json:"investments"`
	SRSBalance       decimal.Decimal `gorm:"type:decimal(15,2)" json:"srs_balance"`
	PropertyValue    decimal.Decimal `gorm:"type:decimal(15,2)" json:"property_value"`
	PropertyDebt     decimal.Decimal `gorm:"type:decimal(15,2)" json:"property_debt"`
	PropertyEquity   decimal.Decimal `gorm:"type:decimal(15,2)" json:"property_equity"`

	// Investment Returns
	CashSavingsGrowth  decimal.Decimal `gorm:"type:decimal(15,2)" json:"cash_savings_growth"`
	InvestmentReturns  decimal.Decimal `gorm:"type:decimal(15,2)" json:"investment_returns"`
	PropertyAppreciation decimal.Decimal `gorm:"type:decimal(15,2)" json:"property_appreciation"`
	TotalInvestmentGains decimal.Decimal `gorm:"type:decimal(15,2)" json:"total_investment_gains"`

	// Expenses and Cash Flow
	MonthlyExpenses    decimal.Decimal `gorm:"type:decimal(15,2)" json:"monthly_expenses"`
	AnnualExpenses     decimal.Decimal `gorm:"type:decimal(15,2)" json:"annual_expenses"`
	AdditionalSavings  decimal.Decimal `gorm:"type:decimal(15,2)" json:"additional_savings"`
	NetCashFlow        decimal.Decimal `gorm:"type:decimal(15,2)" json:"net_cash_flow"`

	// Tax Calculations
	TaxableIncome      decimal.Decimal `gorm:"type:decimal(15,2)" json:"taxable_income"`
	IncomeTax          decimal.Decimal `gorm:"type:decimal(15,2)" json:"income_tax"`
	EffectiveTaxRate   decimal.Decimal `gorm:"type:decimal(5,4)" json:"effective_tax_rate"`

	// Insurance and Protection
	InsurancePremiums  decimal.Decimal `gorm:"type:decimal(15,2)" json:"insurance_premiums"`
	HealthcareCosts    decimal.Decimal `gorm:"type:decimal(15,2)" json:"healthcare_costs"`

	// Education Costs (if applicable)
	EducationExpenses  decimal.Decimal `gorm:"type:decimal(15,2)" json:"education_expenses"`

	// Net Worth Calculation
	TotalAssets        decimal.Decimal `gorm:"type:decimal(15,2);not null" json:"total_assets"`
	TotalLiabilities   decimal.Decimal `gorm:"type:decimal(15,2)" json:"total_liabilities"`
	NetWorth           decimal.Decimal `gorm:"type:decimal(15,2);not null" json:"net_worth"`

	// Growth Metrics
	NetWorthGrowth     decimal.Decimal `gorm:"type:decimal(15,2)" json:"net_worth_growth"`
	NetWorthGrowthRate decimal.Decimal `gorm:"type:decimal(5,4)" json:"net_worth_growth_rate"`

	// Retirement Readiness Indicators
	RetirementProgress decimal.Decimal `gorm:"type:decimal(5,4)" json:"retirement_progress"` // % towards retirement goal
	MonthsOfExpensesCovered int        `json:"months_of_expenses_covered"`

	// Milestone Flags
	ReachedBRS         bool `gorm:"default:false" json:"reached_brs"`         // Basic Retirement Sum
	ReachedFRS         bool `gorm:"default:false" json:"reached_frs"`         // Full Retirement Sum
	ReachedERS         bool `gorm:"default:false" json:"reached_ers"`         // Enhanced Retirement Sum
	HasEmergencyFund   bool `gorm:"default:false" json:"has_emergency_fund"`
	IsRetirementReady  bool `gorm:"default:false" json:"is_retirement_ready"`

	// Calculation Metadata
	CalculatedAt       time.Time `gorm:"not null" json:"calculated_at"`
	CalculationVersion string    `gorm:"type:varchar(20)" json:"calculation_version"`

	// Relationships
	Scenario ProjectionScenario `gorm:"foreignKey:ScenarioID" json:"scenario,omitempty"`
	User     UserProfile       `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

// BeforeCreate hook to set UUID if not provided
func (p *ProjectionResult) BeforeCreate(tx *gorm.DB) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}

	if p.CalculatedAt.IsZero() {
		p.CalculatedAt = time.Now()
	}

	return nil
}

// IsRetirementYear checks if this is the retirement year
func (p *ProjectionResult) IsRetirementYear(retirementAge int) bool {
	return p.AgeAtYear == retirementAge
}

// GetLiquidAssets returns the total liquid assets (excluding property)
func (p *ProjectionResult) GetLiquidAssets() decimal.Decimal {
	return p.TotalCPF.Add(p.CashSavings).Add(p.Investments).Add(p.SRSBalance)
}

// GetRetirementSum returns the combined CPF retirement sum (OA + SA)
func (p *ProjectionResult) GetRetirementSum() decimal.Decimal {
	return p.OABalance.Add(p.SABalance)
}

// GetEmergencyFundCoverage calculates how many months of expenses can be covered
func (p *ProjectionResult) GetEmergencyFundCoverage() int {
	if p.MonthlyExpenses.LessThanOrEqual(decimal.Zero) {
		return 0
	}

	// Only count liquid non-CPF assets for emergency fund
	emergencyFund := p.CashSavings
	return int(emergencyFund.Div(p.MonthlyExpenses).IntPart())
}

// GetRetirementReadinessPercentage calculates retirement readiness as a percentage
func (p *ProjectionResult) GetRetirementReadinessPercentage(targetNetWorth decimal.Decimal) decimal.Decimal {
	if targetNetWorth.LessThanOrEqual(decimal.Zero) {
		return decimal.Zero
	}

	percentage := p.NetWorth.Div(targetNetWorth).Mul(decimal.NewFromInt(100))
	if percentage.GreaterThan(decimal.NewFromInt(100)) {
		return decimal.NewFromInt(100)
	}

	return percentage.Round(2)
}

// CalculateRetirementSumProgress calculates progress towards retirement sum milestones
func (p *ProjectionResult) CalculateRetirementSumProgress() {
	retirementSum := p.GetRetirementSum()

	// 2024 retirement sum amounts
	basicRetirementSum := decimal.NewFromInt(198800)     // BRS
	fullRetirementSum := decimal.NewFromInt(205800)      // FRS
	enhancedRetirementSum := decimal.NewFromInt(308700)  // ERS

	p.ReachedBRS = retirementSum.GreaterThanOrEqual(basicRetirementSum)
	p.ReachedFRS = retirementSum.GreaterThanOrEqual(fullRetirementSum)
	p.ReachedERS = retirementSum.GreaterThanOrEqual(enhancedRetirementSum)
}

// UpdateRetirementReadiness updates retirement readiness indicators
func (p *ProjectionResult) UpdateRetirementReadiness(targetRetirementAge int, targetNetWorth decimal.Decimal) {
	// Update retirement sum progress
	p.CalculateRetirementSumProgress()

	// Update emergency fund status
	p.MonthsOfExpensesCovered = p.GetEmergencyFundCoverage()
	p.HasEmergencyFund = p.MonthsOfExpensesCovered >= 6 // 6 months minimum

	// Calculate retirement progress
	p.RetirementProgress = p.GetRetirementReadinessPercentage(targetNetWorth).Div(decimal.NewFromInt(100))

	// Determine if retirement ready (simplified criteria)
	if p.AgeAtYear >= targetRetirementAge {
		p.IsRetirementReady = p.ReachedBRS && p.HasEmergencyFund && p.RetirementProgress.GreaterThanOrEqual(decimal.NewFromFloat(0.80))
	} else {
		// On track for retirement if making good progress
		yearsToRetirement := decimal.NewFromInt(int64(targetRetirementAge - p.AgeAtYear))
		if yearsToRetirement.GreaterThan(decimal.Zero) {
			expectedProgress := decimal.NewFromInt(1).Sub(yearsToRetirement.Div(decimal.NewFromInt(int64(targetRetirementAge - 25)))) // Assume starting work at 25
			p.IsRetirementReady = p.RetirementProgress.GreaterThanOrEqual(expectedProgress)
		}
	}
}

// CalculateGrowthMetrics calculates growth metrics compared to previous year
func (p *ProjectionResult) CalculateGrowthMetrics(previousResult *ProjectionResult) {
	if previousResult == nil {
		p.NetWorthGrowth = decimal.Zero
		p.NetWorthGrowthRate = decimal.Zero
		return
	}

	p.NetWorthGrowth = p.NetWorth.Sub(previousResult.NetWorth)

	if previousResult.NetWorth.GreaterThan(decimal.Zero) {
		p.NetWorthGrowthRate = p.NetWorthGrowth.Div(previousResult.NetWorth)
	} else {
		p.NetWorthGrowthRate = decimal.Zero
	}
}

// GetCPFLifeEligibleAmount returns the amount eligible for CPF LIFE
func (p *ProjectionResult) GetCPFLifeEligibleAmount() decimal.Decimal {
	// CPF LIFE uses combined OA and SA balances
	combinedBalance := p.OABalance.Add(p.SABalance)

	// Minimum amount for CPF LIFE is $60,000
	minCPFLife := decimal.NewFromInt(60000)

	if combinedBalance.LessThan(minCPFLife) {
		return decimal.Zero
	}

	return combinedBalance
}

// EstimateCPFLifePayout estimates monthly CPF LIFE payout (simplified calculation)
func (p *ProjectionResult) EstimateCPFLifePayout(plan string) decimal.Decimal {
	eligibleAmount := p.GetCPFLifeEligibleAmount()

	if eligibleAmount.LessThanOrEqual(decimal.Zero) {
		return decimal.Zero
	}

	// Simplified payout rates based on plan type
	var annualPayoutRate decimal.Decimal
	switch plan {
	case "Standard":
		annualPayoutRate = decimal.NewFromFloat(0.065) // 6.5%
	case "Basic":
		annualPayoutRate = decimal.NewFromFloat(0.055) // 5.5%
	case "Escalating":
		annualPayoutRate = decimal.NewFromFloat(0.045) // 4.5% starting
	default:
		annualPayoutRate = decimal.NewFromFloat(0.06)  // Default 6%
	}

	annualPayout := eligibleAmount.Mul(annualPayoutRate)
	return annualPayout.Div(decimal.NewFromInt(12)).Round(2)
}

// GetFinancialHealthScore calculates a financial health score (0-100)
func (p *ProjectionResult) GetFinancialHealthScore() decimal.Decimal {
	score := decimal.Zero

	// Emergency fund coverage (25 points max)
	if p.HasEmergencyFund {
		emergencyScore := decimal.NewFromInt(25)
		if p.MonthsOfExpensesCovered >= 12 {
			emergencyScore = decimal.NewFromInt(25)
		} else {
			emergencyScore = decimal.NewFromFloat(25.0).Mul(decimal.NewFromInt(int64(p.MonthsOfExpensesCovered))).Div(decimal.NewFromInt(12))
		}
		score = score.Add(emergencyScore)
	}

	// CPF retirement sum progress (30 points max)
	if p.ReachedERS {
		score = score.Add(decimal.NewFromInt(30))
	} else if p.ReachedFRS {
		score = score.Add(decimal.NewFromInt(25))
	} else if p.ReachedBRS {
		score = score.Add(decimal.NewFromInt(20))
	}

	// Investment diversification (20 points max)
	totalAssets := p.TotalAssets
	if totalAssets.GreaterThan(decimal.Zero) {
		investmentRatio := p.Investments.Div(totalAssets)
		if investmentRatio.GreaterThan(decimal.NewFromFloat(0.30)) {
			score = score.Add(decimal.NewFromInt(20))
		} else {
			score = score.Add(investmentRatio.Mul(decimal.NewFromFloat(20.0)).Div(decimal.NewFromFloat(0.30)))
		}
	}

	// Debt management (15 points max) - higher score for lower debt
	if p.TotalLiabilities.LessThanOrEqual(decimal.Zero) {
		score = score.Add(decimal.NewFromInt(15))
	} else {
		debtToAssets := p.TotalLiabilities.Div(p.TotalAssets)
		if debtToAssets.LessThan(decimal.NewFromFloat(0.30)) {
			debtScore := decimal.NewFromInt(15).Sub(debtToAssets.Mul(decimal.NewFromInt(50)))
			if debtScore.GreaterThan(decimal.Zero) {
				score = score.Add(debtScore)
			}
		}
	}

	// Net worth growth (10 points max)
	if p.NetWorthGrowthRate.GreaterThan(decimal.NewFromFloat(0.05)) { // 5% growth
		score = score.Add(decimal.NewFromInt(10))
	} else if p.NetWorthGrowthRate.GreaterThan(decimal.Zero) {
		score = score.Add(p.NetWorthGrowthRate.Mul(decimal.NewFromInt(200))) // Scale to 10 points
	}

	// Cap at 100
	if score.GreaterThan(decimal.NewFromInt(100)) {
		score = decimal.NewFromInt(100)
	}

	return score.Round(1)
}

// Validate performs validation on projection result data
func (p *ProjectionResult) Validate() error {
	if p.ScenarioID == uuid.Nil {
		return errors.New("scenario ID is required")
	}

	if p.UserID == uuid.Nil {
		return errors.New("user ID is required")
	}

	if p.ProjectionYear < 1 {
		return errors.New("projection year must be positive")
	}

	if p.AgeAtYear < 0 || p.AgeAtYear > 150 {
		return errors.New("age at year must be realistic")
	}

	// Validate that all financial amounts are non-negative where applicable
	if p.TotalCPF.LessThan(decimal.Zero) ||
	   p.CashSavings.LessThan(decimal.Zero) ||
	   p.Investments.LessThan(decimal.Zero) ||
	   p.NetWorth.LessThan(decimal.Zero) {
		return errors.New("financial amounts cannot be negative")
	}

	return nil
}