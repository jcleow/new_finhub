package singaporetax

import (
	"github.com/shopspring/decimal"
)

// TaxBracket represents a Singapore income tax bracket
type TaxBracket struct {
	MinIncome decimal.Decimal
	MaxIncome decimal.Decimal // -1 for no upper limit
	Rate      decimal.Decimal
}

// TaxReliefs represents standard Singapore tax reliefs
type TaxReliefs struct {
	Earned           decimal.Decimal // Earned income relief
	CPF              decimal.Decimal // CPF contribution relief
	Life             decimal.Decimal // Life insurance relief
	Supplementary    decimal.Decimal // SRS relief
	Spouse           decimal.Decimal // Spouse relief
	HandicappedSpouse decimal.Decimal // Handicapped spouse relief
	Child            decimal.Decimal // Child relief
	HandicappedChild decimal.Decimal // Handicapped child relief
	Parent           decimal.Decimal // Parent relief
	HandicappedParent decimal.Decimal // Handicapped parent relief
	NSman            decimal.Decimal // NSman relief
}

// TaxReliefClaim represents actual relief claims by a taxpayer
type TaxReliefClaim struct {
	Earned           decimal.Decimal
	CPF              decimal.Decimal
	Life             decimal.Decimal
	Supplementary    decimal.Decimal
	Spouse           decimal.Decimal
	HandicappedSpouse decimal.Decimal
	Child            decimal.Decimal
	HandicappedChild decimal.Decimal
	Parent           decimal.Decimal
	HandicappedParent decimal.Decimal
	NSman            decimal.Decimal
}

// BracketTax represents tax calculation for a specific bracket
type BracketTax struct {
	Bracket      TaxBracket
	TaxableAmount decimal.Decimal
	TaxAmount    decimal.Decimal
}

// TaxCalculationResult represents the result of tax calculations
type TaxCalculationResult struct {
	ChargeableIncome decimal.Decimal
	TotalTax        decimal.Decimal
	EffectiveRate   decimal.Decimal // Percentage
	BracketTaxes    []BracketTax
}

// ResidencyStatus represents tax residency status
type ResidencyStatus int

const (
	CitizenResident ResidencyStatus = iota
	NonResident
)

// PersonalReliefs represents personal tax reliefs
type PersonalReliefs struct {
	EarnedIncomeRelief  decimal.Decimal
	SpouseRelief       decimal.Decimal
	ChildRelief        decimal.Decimal
	ParentRelief       decimal.Decimal
	HandicappedRelief  decimal.Decimal
	LifeInsuranceRelief decimal.Decimal
	CourseFeesRelief   decimal.Decimal
}

// TaxCalculationInput represents input for tax calculations
type TaxCalculationInput struct {
	GrossIncome         decimal.Decimal
	Reliefs            TaxReliefClaim
	GrossAnnualIncome  decimal.Decimal
	CPFContributions   decimal.Decimal
	SRSContributions   decimal.Decimal
	PersonalReliefs    PersonalReliefs
	ResidencyStatus    ResidencyStatus
}

// ComprehensiveTaxResult represents detailed tax calculation result
type ComprehensiveTaxResult struct {
	TaxableIncome    decimal.Decimal
	TotalTax         decimal.Decimal
	EffectiveRate    decimal.Decimal
	BracketBreakdown []BracketTax
}

// AnnualTaxResult represents comprehensive annual tax calculation
type AnnualTaxResult struct {
	GrossIncome       decimal.Decimal
	TotalReliefs      decimal.Decimal
	ChargeableIncome  decimal.Decimal
	IncomeTax         decimal.Decimal
	TotalTax          decimal.Decimal
	NetIncome         decimal.Decimal
	EffectiveRate     decimal.Decimal
	TaxCalculation    TaxCalculationResult
}

// TaxProjectionInput represents input for multi-year tax projections
type TaxProjectionInput struct {
	BaseIncome       decimal.Decimal
	IncomeGrowthRate decimal.Decimal
	BaseReliefs      TaxReliefClaim
	YearsToProject   int
}

// TaxProjectionResult represents tax projection for a single year
type TaxProjectionResult struct {
	Year             int
	GrossIncome      decimal.Decimal
	ChargeableIncome decimal.Decimal
	IncomeTax        decimal.Decimal
	NetIncome        decimal.Decimal
	EffectiveRate    decimal.Decimal
}

// TaxCalculator interface defines the public API for Singapore tax calculations
type TaxCalculator interface {
	// GetTaxBrackets returns the current tax brackets
	GetTaxBrackets() []TaxBracket

	// GetTaxReliefs returns the standard tax reliefs
	GetTaxReliefs() TaxReliefs

	// CalculateIncomeTax calculates annual income tax for a given chargeable income
	CalculateIncomeTax(chargeableIncome decimal.Decimal) TaxCalculationResult

	// CalculateChargeableIncome calculates chargeable income after applying reliefs
	CalculateChargeableIncome(grossIncome decimal.Decimal, reliefs TaxReliefClaim) decimal.Decimal

	// CalculateAnnualTax calculates annual tax including income tax and other taxes
	CalculateAnnualTax(input TaxCalculationInput) AnnualTaxResult

	// ProjectTaxImpact projects tax impact over multiple years
	ProjectTaxImpact(input TaxProjectionInput) []TaxProjectionResult

	// ValidateInput validates the tax calculation input parameters
	ValidateInput(input TaxCalculationInput) error

	// CalculateSRSRelief calculates SRS contribution relief
	CalculateSRSRelief(srsContributions decimal.Decimal, residencyStatus ResidencyStatus) decimal.Decimal

	// CalculatePersonalReliefs calculates total personal reliefs
	CalculatePersonalReliefs(reliefs PersonalReliefs) decimal.Decimal

	// CalculateComprehensiveTax calculates comprehensive tax with all reliefs
	CalculateComprehensiveTax(input TaxCalculationInput) ComprehensiveTaxResult

	// CalculateCPFRelief calculates CPF contribution relief
	CalculateCPFRelief(cpfContributions decimal.Decimal) decimal.Decimal
}