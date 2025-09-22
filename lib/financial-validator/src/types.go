package financialvalidator

import (
	"github.com/shopspring/decimal"
)

// ValidationRuleSet represents financial validation rules
type ValidationRuleSet struct {
	MaxSalary          decimal.Decimal
	MinSalary          decimal.Decimal
	MaxCPFBalance      decimal.Decimal
	MaxAge             int
	MinAge             int
	MaxProjectionYears int
	MinProjectionYears int
	MaxGrowthRate      decimal.Decimal
	MinGrowthRate      decimal.Decimal
	PrecisionPlaces    int
}

// AccuracyTestCase represents a test case for accuracy validation
type AccuracyTestCase struct {
	Description string
	Expected    decimal.Decimal
	Actual      decimal.Decimal
}

// AccuracyValidationInput represents input for accuracy validation
type AccuracyValidationInput struct {
	TestCases        []AccuracyTestCase
	RequiredAccuracy decimal.Decimal // percentage (e.g., 99.99)
}

// AccuracyIssue represents an accuracy validation issue
type AccuracyIssue struct {
	TestCase      string
	Expected      decimal.Decimal
	Actual        decimal.Decimal
	Difference    decimal.Decimal
	RelativeError decimal.Decimal // as percentage
	Severity      string          // LOW, MEDIUM, HIGH
}

// AccuracyValidationResult represents the result of accuracy validation
type AccuracyValidationResult struct {
	MeetsRequirement   bool
	AccuracyPercentage decimal.Decimal
	TotalTests         int
	PassedTests        int
	FailedTests        int
	Issues             []AccuracyIssue
	PrecisionTolerance decimal.Decimal
}

// FinancialDataInput represents financial data for validation
type FinancialDataInput struct {
	Age               int
	MonthlySalary     decimal.Decimal
	CPFOABalance      decimal.Decimal
	CPFSABalance      decimal.Decimal
	CPFMABalance      decimal.Decimal
	YearsToProject    int
	SalaryGrowthRate  decimal.Decimal
}

// ValidationIssue represents a data validation issue
type ValidationIssue struct {
	Field    string
	Value    decimal.Decimal
	Issue    string
	Severity string
}

// ValidationWarning represents a data validation warning
type ValidationWarning struct {
	Field      string
	Value      decimal.Decimal
	Warning    string
	Suggestion string
}

// FinancialDataValidationResult represents the result of financial data validation
type FinancialDataValidationResult struct {
	IsValid           bool
	Issues            []ValidationIssue
	Warnings          []ValidationWarning
	ValidationSummary string
}

// BusinessRuleInput represents input for business rule validation
type BusinessRuleInput struct {
	Age              int
	MonthlySalary    decimal.Decimal
	CPFContribution  decimal.Decimal
	CPFOABalance     decimal.Decimal
	CPFSABalance     decimal.Decimal
	CPFMABalance     decimal.Decimal
}

// BusinessRuleViolation represents a business rule violation
type BusinessRuleViolation struct {
	Rule        string
	Description string
	Value       decimal.Decimal
	Limit       decimal.Decimal
	Severity    string
}

// BusinessRuleValidationResult represents the result of business rule validation
type BusinessRuleValidationResult struct {
	MeetsRequirements bool
	Violations        []BusinessRuleViolation
	ComplianceScore   decimal.Decimal
	Summary           string
}

// DataIntegrityInput represents input for data integrity validation
type DataIntegrityInput struct {
	DataFields map[string]decimal.Decimal
}

// DataIntegrityIssue represents a data integrity issue
type DataIntegrityIssue struct {
	Field    string
	Issue    string
	Severity string
}

// DataIntegrityValidationResult represents the result of data integrity validation
type DataIntegrityValidationResult struct {
	IsDataIntact    bool
	Issues          []DataIntegrityIssue
	IntegrityScore  decimal.Decimal
	Recommendations []string
}

// FinancialValidator interface defines the public API for financial validation
type FinancialValidator interface {
	// GetValidationRules returns the current validation rules
	GetValidationRules() ValidationRuleSet

	// SetPrecisionTolerance sets the precision tolerance for financial calculations
	SetPrecisionTolerance(tolerance decimal.Decimal)

	// ValidateCalculationAccuracy validates that calculation results meet precision requirements
	ValidateCalculationAccuracy(input AccuracyValidationInput) AccuracyValidationResult

	// ValidateFinancialData validates financial data for consistency and reasonableness
	ValidateFinancialData(input FinancialDataInput) FinancialDataValidationResult

	// ValidateBusinessRules validates business-specific financial rules
	ValidateBusinessRules(input BusinessRuleInput) BusinessRuleValidationResult

	// ValidateDataIntegrity validates data integrity and consistency
	ValidateDataIntegrity(input DataIntegrityInput) DataIntegrityValidationResult
}