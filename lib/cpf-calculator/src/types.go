package cpfcalculator

import (
	"github.com/shopspring/decimal"
)

// AccountType represents the type of CPF account
type AccountType string

const (
	OrdinaryAccount  AccountType = "OA"
	SpecialAccount   AccountType = "SA"
	MedisaveAccount  AccountType = "MA"
)

// ContributionRates holds the contribution rates for different age groups
type ContributionRates struct {
	Employee decimal.Decimal
	Employer decimal.Decimal
	Total    decimal.Decimal
}

// InterestRates holds the interest rates for different account types
type InterestRates struct {
	OA decimal.Decimal // Ordinary Account (2.5%)
	SA decimal.Decimal // Special Account (4.0%)
	MA decimal.Decimal // Medisave Account (4.0%)
}

// CPFCalculationInput represents input for CPF calculations
type CPFCalculationInput struct {
	Age                 int
	MonthlySalary      decimal.Decimal
	CurrentOABalance   decimal.Decimal
	CurrentSABalance   decimal.Decimal
	CurrentMABalance   decimal.Decimal
	YearsToProject     int
	SalaryGrowthRate   decimal.Decimal
	VoluntaryTopUpOA   decimal.Decimal
	VoluntaryTopUpSA   decimal.Decimal
}

// CPFProjectionResult represents the result of CPF projection calculations
type CPFProjectionResult struct {
	Year             int
	Age              int
	AnnualSalary     decimal.Decimal
	OABalance        decimal.Decimal
	SABalance        decimal.Decimal
	MABalance        decimal.Decimal
	TotalBalance     decimal.Decimal
	YearlyOAContrib  decimal.Decimal
	YearlySAContrib  decimal.Decimal
	YearlyMAContrib  decimal.Decimal
	TotalContrib     decimal.Decimal
	OAInterestEarned decimal.Decimal
	SAInterestEarned decimal.Decimal
	MAInterestEarned decimal.Decimal
	TotalInterest    decimal.Decimal
}

// CPFCalculator interface defines the public API for CPF calculations
type CPFCalculator interface {
	// GetContributionRates returns the contribution rates for a given age
	GetContributionRates(age int) ContributionRates

	// GetInterestRates returns the current interest rates for all accounts
	GetInterestRates() InterestRates

	// CalculateMonthlyContribution calculates monthly CPF contributions
	CalculateMonthlyContribution(salary decimal.Decimal, age int) (oa, sa, ma decimal.Decimal)

	// CalculateAnnualContribution calculates yearly CPF contributions
	CalculateAnnualContribution(annualSalary decimal.Decimal, age int) (oa, sa, ma decimal.Decimal)

	// ProjectCPFBalance projects CPF balances over time
	ProjectCPFBalance(input CPFCalculationInput) []CPFProjectionResult

	// CalculateInterest calculates monthly interest for each account
	CalculateInterest(balance decimal.Decimal, accountType AccountType) decimal.Decimal

	// ValidateInput validates the calculation input parameters
	ValidateInput(input CPFCalculationInput) error
}