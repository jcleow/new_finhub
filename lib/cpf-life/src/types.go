package cpflife

import (
	"github.com/shopspring/decimal"
)

// CPFLifePlan represents the different CPF LIFE plans available
type CPFLifePlan string

const (
	StandardPlan CPFLifePlan = "Standard"
	BasicPlan    CPFLifePlan = "Basic"
	EscalatePlan CPFLifePlan = "Escalating"
)

// Gender represents gender for CPF LIFE calculations
type Gender string

const (
	Male   Gender = "Male"
	Female Gender = "Female"
)

// CPFLifePlanDetails represents details of a CPF LIFE plan
type CPFLifePlanDetails struct {
	Name        string
	Description string
	MinAge      int
	MaxAge      int
	Features    []string
}

// PayoutRates represents payout calculation rates for CPF LIFE plans
type PayoutRates struct {
	BaseRate         decimal.Decimal
	AgeAdjustment    decimal.Decimal
	GenderAdjustment map[Gender]decimal.Decimal
}

// CPFLifeCalculationInput represents input for CPF LIFE calculations
type CPFLifeCalculationInput struct {
	CPFBalance decimal.Decimal
	Age        int
	Gender     Gender
	Plan       CPFLifePlan
}

// CPFLifePayoutResult represents the result of CPF LIFE payout calculations
type CPFLifePayoutResult struct {
	Plan            CPFLifePlan
	CPFBalance      decimal.Decimal
	UsableBalance   decimal.Decimal
	EffectiveRate   decimal.Decimal // as percentage
	MonthlyPayout   decimal.Decimal
	AnnualPayout    decimal.Decimal
	BequestAmount   decimal.Decimal
	MeetsMinimum    bool
	MinimumRequired decimal.Decimal
}

// CPFLifeComparisonInput represents input for comparing CPF LIFE plans
type CPFLifeComparisonInput struct {
	CPFBalance decimal.Decimal
	Age        int
	Gender     Gender
}

// CPFLifeComparisonResult represents comparison of all CPF LIFE plans
type CPFLifeComparisonResult struct {
	CPFBalance      decimal.Decimal
	Age             int
	Gender          Gender
	PlanComparisons map[CPFLifePlan]CPFLifePayoutResult
	BestForIncome   CPFLifePlan
	BestForBequest  CPFLifePlan
	Recommendations []string
}

// CPFLifeProjectionInput represents input for multi-year CPF LIFE projections
type CPFLifeProjectionInput struct {
	CPFBalance     decimal.Decimal
	Age            int
	Gender         Gender
	Plan           CPFLifePlan
	YearsToProject int
}

// CPFLifeProjectionResult represents projection for a single year
type CPFLifeProjectionResult struct {
	Year              int
	Age               int
	MonthlyPayout     decimal.Decimal
	AnnualPayout      decimal.Decimal
	RemainingBalance  decimal.Decimal
	CumulativePayouts decimal.Decimal
}

// CPFLifeCalculator interface defines the public API for CPF LIFE calculations
type CPFLifeCalculator interface {
	// GetCPFLifePlans returns details of all available CPF LIFE plans
	GetCPFLifePlans() map[CPFLifePlan]CPFLifePlanDetails

	// GetPayoutRates returns payout rates for all plans
	GetPayoutRates() map[CPFLifePlan]PayoutRates

	// GetMinimumBalance returns the minimum balance required for CPF LIFE
	GetMinimumBalance(plan CPFLifePlan) decimal.Decimal

	// CalculateMonthlyPayout calculates monthly CPF LIFE payout for a given plan
	CalculateMonthlyPayout(input CPFLifeCalculationInput) CPFLifePayoutResult

	// CompareCPFLifePlans compares all three CPF LIFE plans for the same input
	CompareCPFLifePlans(input CPFLifeComparisonInput) CPFLifeComparisonResult

	// ProjectCPFLifePayouts projects CPF LIFE payouts over time
	ProjectCPFLifePayouts(input CPFLifeProjectionInput) []CPFLifeProjectionResult

	// ValidateInput validates the CPF LIFE calculation input
	ValidateInput(input CPFLifeCalculationInput) error
}