package hdbcalculator

import (
	"github.com/shopspring/decimal"
)

// PropertyType represents different types of HDB properties
type PropertyType string

const (
	HDB_BTO    PropertyType = "HDB_BTO"
	HDB_RESALE PropertyType = "HDB_RESALE"
)

// FlatType represents different types of HDB flats
type FlatType string

const (
	TwoRoom   FlatType = "2-room"
	ThreeRoom FlatType = "3-room"
	FourRoom  FlatType = "4-room"
	FiveRoom  FlatType = "5-room"
	Executive FlatType = "executive"
)

// PriceRange represents min and max prices for a flat type
type PriceRange struct {
	Min decimal.Decimal
	Max decimal.Decimal
}

// HDBPricing represents pricing information for HDB flats
type HDBPricing struct {
	AveragePrice decimal.Decimal
	PriceRange   PriceRange
}

// HDBEligibilityRules represents HDB eligibility criteria
type HDBEligibilityRules struct {
	MinAge              int
	MaxAge              int
	MinCombinedIncome   decimal.Decimal
	MaxCombinedIncome   decimal.Decimal
	CitizenshipRequired bool
	FirstTimeBuyer      bool
}

// HDBLoanSettings represents HDB loan parameters
type HDBLoanSettings struct {
	MaxLoanTenure    int             // years
	InterestRate     decimal.Decimal // annual rate
	MaxLoanToValue   decimal.Decimal // LTV ratio
	MinDownPayment   decimal.Decimal // down payment ratio
	CPFUsageLimit    decimal.Decimal // CPF usage ratio
	DebtServiceRatio decimal.Decimal // MSR
	TotalDebtRatio   decimal.Decimal // TDSR
}

// EligibilityInput represents input for eligibility checking
type EligibilityInput struct {
	ApplicantAge     int
	SpouseAge        int
	ApplicantIncome  decimal.Decimal
	SpouseIncome     decimal.Decimal
	FlatType         FlatType
	IsCitizen        bool
	IsFirstTime      bool
}

// EligibilityResult represents eligibility assessment result
type EligibilityResult struct {
	Eligible         bool
	Issues           []string
	CombinedIncome   decimal.Decimal
	IncomeLimit      decimal.Decimal
	MeetsAge         bool
	MeetsIncome      bool
	MeetsCitizenship bool
}

// AffordabilityInput represents input for affordability calculation
type AffordabilityInput struct {
	PropertyType        PropertyType
	FlatType            FlatType
	PropertyPrice       decimal.Decimal // 0 = use average price
	HouseholdIncome     decimal.Decimal
	MonthlyIncome       decimal.Decimal
	SpouseMonthlyIncome decimal.Decimal
	CPFOABalance        decimal.Decimal
	SpouseCPFOABalance  decimal.Decimal
	CashSavings         decimal.Decimal
	ExistingDebts       decimal.Decimal
	LoanTenure          int
	InterestRate        decimal.Decimal
	DownPaymentPercent  decimal.Decimal
}

// AffordabilityResult represents affordability calculation result
type AffordabilityResult struct {
	PropertyPrice      decimal.Decimal
	LoanAmount         decimal.Decimal
	DownPayment        decimal.Decimal
	CPFUsage          decimal.Decimal
	CashRequired       decimal.Decimal
	MonthlyPayment     decimal.Decimal
	DebtServiceRatio   decimal.Decimal // as percentage
	MeetsAffordability bool
	MaxAffordablePrice decimal.Decimal
	RemainingCPFOA     decimal.Decimal
	RemainingCash      decimal.Decimal
}

// LoanComparisonInput represents input for loan comparison
type LoanComparisonInput struct {
	PropertyPrice     decimal.Decimal
	LoanTenure        int // years
	BankInterestRate  decimal.Decimal
}

// LoanOption represents details of a loan option
type LoanOption struct {
	InterestRate   decimal.Decimal
	MonthlyPayment decimal.Decimal
	TotalPayment   decimal.Decimal
	TotalInterest  decimal.Decimal
}

// LoanComparisonResult represents comparison between HDB and bank loans
type LoanComparisonResult struct {
	PropertyPrice  decimal.Decimal
	LoanAmount     decimal.Decimal
	HDBLoan        LoanOption
	BankLoan       LoanOption
	MonthlySavings decimal.Decimal
	TotalSavings   decimal.Decimal
	BetterOption   string
}

// HDBCalculator interface defines the public API for HDB calculations
type HDBCalculator interface {
	// GetHDBPricing returns pricing information for a flat type
	GetHDBPricing(flatType FlatType) HDBPricing

	// GetEligibilityRules returns the HDB eligibility criteria
	GetEligibilityRules() HDBEligibilityRules

	// GetLoanSettings returns the HDB loan settings
	GetLoanSettings() HDBLoanSettings

	// CheckEligibility checks if applicants meet HDB eligibility criteria
	CheckEligibility(input EligibilityInput) EligibilityResult

	// CalculateAffordability calculates HDB affordability based on income and financial situation
	CalculateAffordability(input AffordabilityInput) AffordabilityResult

	// CalculateLoanComparison compares HDB loan vs bank loan options
	CalculateLoanComparison(input LoanComparisonInput) LoanComparisonResult

	// ValidateInput validates the affordability calculation input
	ValidateInput(input AffordabilityInput) error
}