package singaporetax

import (
	"errors"
	"github.com/shopspring/decimal"
)

// TaxCalculatorImpl implements the TaxCalculator interface
type TaxCalculatorImpl struct {
	taxBrackets []TaxBracket
	reliefs     TaxReliefs
}

// NewTaxCalculator creates a new Singapore tax calculator instance
func NewTaxCalculator() TaxCalculator {
	calc := &TaxCalculatorImpl{
		taxBrackets: initializeTaxBrackets(),
		reliefs:     initializeTaxReliefs(),
	}
	return calc
}

// NewSingaporeTaxCalculator creates a new Singapore tax calculator instance (alias for tests)
func NewSingaporeTaxCalculator() TaxCalculator {
	calc := &TaxCalculatorImpl{
		taxBrackets: initializeTaxBrackets(),
		reliefs:     initializeTaxReliefs(),
	}
	return calc
}

// initializeTaxBrackets sets up Singapore tax brackets for 2024
func initializeTaxBrackets() []TaxBracket {
	return []TaxBracket{
		{MinIncome: decimal.Zero, MaxIncome: decimal.NewFromInt(20000), Rate: decimal.Zero},
		{MinIncome: decimal.NewFromInt(20000), MaxIncome: decimal.NewFromInt(30000), Rate: decimal.NewFromFloat(0.02)},
		{MinIncome: decimal.NewFromInt(30000), MaxIncome: decimal.NewFromInt(40000), Rate: decimal.NewFromFloat(0.035)},
		{MinIncome: decimal.NewFromInt(40000), MaxIncome: decimal.NewFromInt(80000), Rate: decimal.NewFromFloat(0.07)},
		{MinIncome: decimal.NewFromInt(80000), MaxIncome: decimal.NewFromInt(120000), Rate: decimal.NewFromFloat(0.115)},
		{MinIncome: decimal.NewFromInt(120000), MaxIncome: decimal.NewFromInt(160000), Rate: decimal.NewFromFloat(0.15)},
		{MinIncome: decimal.NewFromInt(160000), MaxIncome: decimal.NewFromInt(200000), Rate: decimal.NewFromFloat(0.18)},
		{MinIncome: decimal.NewFromInt(200000), MaxIncome: decimal.NewFromInt(240000), Rate: decimal.NewFromFloat(0.19)},
		{MinIncome: decimal.NewFromInt(240000), MaxIncome: decimal.NewFromInt(280000), Rate: decimal.NewFromFloat(0.195)},
		{MinIncome: decimal.NewFromInt(280000), MaxIncome: decimal.NewFromInt(320000), Rate: decimal.NewFromFloat(0.20)},
		{MinIncome: decimal.NewFromInt(320000), MaxIncome: decimal.NewFromInt(-1), Rate: decimal.NewFromFloat(0.22)}, // -1 means no upper limit
	}
}

// initializeTaxReliefs sets up standard tax reliefs for Singapore
func initializeTaxReliefs() TaxReliefs {
	return TaxReliefs{
		Earned:           decimal.NewFromInt(1000),
		CPF:              decimal.NewFromInt(37740), // Max CPF contribution relief
		Life:             decimal.NewFromInt(5000),
		Supplementary:    decimal.NewFromInt(15300), // SRS relief
		Spouse:           decimal.NewFromInt(2000),
		HandicappedSpouse: decimal.NewFromInt(5500),
		Child:            decimal.NewFromInt(4000),
		HandicappedChild: decimal.NewFromInt(7500),
		Parent:           decimal.NewFromInt(9000),
		HandicappedParent: decimal.NewFromInt(14000),
		NSman:            decimal.NewFromInt(5000),
	}
}

// GetTaxBrackets returns the current tax brackets
func (t *TaxCalculatorImpl) GetTaxBrackets() []TaxBracket {
	return t.taxBrackets
}

// GetTaxReliefs returns the standard tax reliefs
func (t *TaxCalculatorImpl) GetTaxReliefs() TaxReliefs {
	return t.reliefs
}

// CalculateIncomeTax calculates annual income tax for a given chargeable income
func (t *TaxCalculatorImpl) CalculateIncomeTax(chargeableIncome decimal.Decimal) TaxCalculationResult {
	if chargeableIncome.LessThan(decimal.Zero) {
		chargeableIncome = decimal.Zero
	}

	totalTax := decimal.Zero
	remainingIncome := chargeableIncome
	var bracketTaxes []BracketTax

	for _, bracket := range t.taxBrackets {
		if remainingIncome.LessThanOrEqual(decimal.Zero) {
			break
		}

		var taxableInThisBracket decimal.Decimal

		if bracket.MaxIncome.Equal(decimal.NewFromInt(-1)) {
			// No upper limit - tax all remaining income
			taxableInThisBracket = remainingIncome
		} else if remainingIncome.Add(bracket.MinIncome).LessThanOrEqual(bracket.MaxIncome) {
			// All remaining income falls within this bracket
			taxableInThisBracket = remainingIncome
		} else {
			// Only part of income falls within this bracket
			taxableInThisBracket = bracket.MaxIncome.Sub(bracket.MinIncome)
		}

		taxInThisBracket := taxableInThisBracket.Mul(bracket.Rate).Round(2)
		totalTax = totalTax.Add(taxInThisBracket)

		if !taxInThisBracket.Equal(decimal.Zero) {
			bracketTaxes = append(bracketTaxes, BracketTax{
				Bracket:      bracket,
				TaxableAmount: taxableInThisBracket,
				TaxAmount:    taxInThisBracket,
			})
		}

		remainingIncome = remainingIncome.Sub(taxableInThisBracket)
	}

	effectiveRate := decimal.Zero
	if chargeableIncome.GreaterThan(decimal.Zero) {
		effectiveRate = totalTax.Div(chargeableIncome).Mul(decimal.NewFromInt(100)).Round(4)
	}

	return TaxCalculationResult{
		ChargeableIncome: chargeableIncome.Round(2),
		TotalTax:        totalTax.Round(2),
		EffectiveRate:   effectiveRate,
		BracketTaxes:    bracketTaxes,
	}
}

// CalculateChargeableIncome calculates chargeable income after applying reliefs
func (t *TaxCalculatorImpl) CalculateChargeableIncome(grossIncome decimal.Decimal, reliefs TaxReliefClaim) decimal.Decimal {
	totalReliefs := decimal.Zero

	// Apply individual reliefs
	totalReliefs = totalReliefs.Add(reliefs.Earned)
	totalReliefs = totalReliefs.Add(reliefs.CPF)
	totalReliefs = totalReliefs.Add(reliefs.Life)
	totalReliefs = totalReliefs.Add(reliefs.Supplementary)
	totalReliefs = totalReliefs.Add(reliefs.Spouse)
	totalReliefs = totalReliefs.Add(reliefs.HandicappedSpouse)
	totalReliefs = totalReliefs.Add(reliefs.Child)
	totalReliefs = totalReliefs.Add(reliefs.HandicappedChild)
	totalReliefs = totalReliefs.Add(reliefs.Parent)
	totalReliefs = totalReliefs.Add(reliefs.HandicappedParent)
	totalReliefs = totalReliefs.Add(reliefs.NSman)

	chargeableIncome := grossIncome.Sub(totalReliefs)
	if chargeableIncome.LessThan(decimal.Zero) {
		chargeableIncome = decimal.Zero
	}

	return chargeableIncome.Round(2)
}

// CalculateAnnualTax calculates annual tax including income tax and other taxes
func (t *TaxCalculatorImpl) CalculateAnnualTax(input TaxCalculationInput) AnnualTaxResult {
	// Calculate chargeable income
	chargeableIncome := t.CalculateChargeableIncome(input.GrossIncome, input.Reliefs)

	// Calculate income tax
	incomeTaxResult := t.CalculateIncomeTax(chargeableIncome)

	// For Singapore residents, no additional taxes in basic calculation
	// Property tax, GST etc. would be separate calculations
	totalTax := incomeTaxResult.TotalTax

	return AnnualTaxResult{
		GrossIncome:       input.GrossIncome.Round(2),
		TotalReliefs:      input.GrossIncome.Sub(chargeableIncome).Round(2),
		ChargeableIncome:  chargeableIncome,
		IncomeTax:         incomeTaxResult.TotalTax,
		TotalTax:          totalTax.Round(2),
		NetIncome:         input.GrossIncome.Sub(totalTax).Round(2),
		EffectiveRate:     incomeTaxResult.EffectiveRate,
		TaxCalculation:    incomeTaxResult,
	}
}

// ProjectTaxImpact projects tax impact over multiple years
func (t *TaxCalculatorImpl) ProjectTaxImpact(input TaxProjectionInput) []TaxProjectionResult {
	results := make([]TaxProjectionResult, input.YearsToProject)

	currentIncome := input.BaseIncome
	growthRate := decimal.NewFromInt(1).Add(input.IncomeGrowthRate)

	for year := 0; year < input.YearsToProject; year++ {
		// Calculate tax for this year
		taxInput := TaxCalculationInput{
			GrossIncome: currentIncome,
			Reliefs:     input.BaseReliefs,
		}

		annualTaxResult := t.CalculateAnnualTax(taxInput)

		results[year] = TaxProjectionResult{
			Year:             year + 1,
			GrossIncome:      currentIncome.Round(2),
			ChargeableIncome: annualTaxResult.ChargeableIncome,
			IncomeTax:        annualTaxResult.IncomeTax,
			NetIncome:        annualTaxResult.NetIncome,
			EffectiveRate:    annualTaxResult.EffectiveRate,
		}

		// Grow income for next year
		currentIncome = currentIncome.Mul(growthRate)
	}

	return results
}

// ValidateInput validates the tax calculation input parameters
func (t *TaxCalculatorImpl) ValidateInput(input TaxCalculationInput) error {
	if input.GrossIncome.LessThan(decimal.Zero) {
		return errors.New("gross income cannot be negative")
	}

	// Validate relief amounts are non-negative
	reliefs := []decimal.Decimal{
		input.Reliefs.Earned,
		input.Reliefs.CPF,
		input.Reliefs.Life,
		input.Reliefs.Supplementary,
		input.Reliefs.Spouse,
		input.Reliefs.HandicappedSpouse,
		input.Reliefs.Child,
		input.Reliefs.HandicappedChild,
		input.Reliefs.Parent,
		input.Reliefs.HandicappedParent,
		input.Reliefs.NSman,
	}

	for _, relief := range reliefs {
		if relief.LessThan(decimal.Zero) {
			return errors.New("relief amounts cannot be negative")
		}
	}

	// Check relief limits
	maxReliefs := t.GetTaxReliefs()

	if input.Reliefs.Earned.GreaterThan(maxReliefs.Earned) {
		return errors.New("earned income relief exceeds maximum allowed")
	}

	if input.Reliefs.CPF.GreaterThan(maxReliefs.CPF) {
		return errors.New("CPF relief exceeds maximum allowed")
	}

	return nil
}

// CalculateSRSRelief calculates SRS contribution relief
func (t *TaxCalculatorImpl) CalculateSRSRelief(srsContributions decimal.Decimal, residencyStatus ResidencyStatus) decimal.Decimal {
	if residencyStatus != CitizenResident {
		return decimal.Zero // SRS relief only for residents
	}

	maxSRSRelief := decimal.NewFromInt(15300) // 2024 limit
	if srsContributions.LessThan(maxSRSRelief) {
		return srsContributions
	}
	return maxSRSRelief
}

// CalculatePersonalReliefs calculates total personal reliefs
func (t *TaxCalculatorImpl) CalculatePersonalReliefs(reliefs PersonalReliefs) decimal.Decimal {
	total := decimal.Zero
	total = total.Add(reliefs.EarnedIncomeRelief)
	total = total.Add(reliefs.SpouseRelief)
	total = total.Add(reliefs.ChildRelief)
	total = total.Add(reliefs.ParentRelief)
	total = total.Add(reliefs.HandicappedRelief)
	total = total.Add(reliefs.LifeInsuranceRelief)
	total = total.Add(reliefs.CourseFeesRelief)
	return total
}

// CalculateComprehensiveTax calculates comprehensive tax with all reliefs
func (t *TaxCalculatorImpl) CalculateComprehensiveTax(input TaxCalculationInput) ComprehensiveTaxResult {
	// Use GrossAnnualIncome if provided, otherwise GrossIncome
	grossIncome := input.GrossIncome
	if !input.GrossAnnualIncome.IsZero() {
		grossIncome = input.GrossAnnualIncome
	}

	// Calculate total reliefs
	totalReliefs := decimal.Zero
	totalReliefs = totalReliefs.Add(input.CPFContributions)
	totalReliefs = totalReliefs.Add(input.SRSContributions)
	totalReliefs = totalReliefs.Add(t.CalculatePersonalReliefs(input.PersonalReliefs))

	// Calculate taxable income
	taxableIncome := grossIncome.Sub(totalReliefs)
	if taxableIncome.LessThan(decimal.Zero) {
		taxableIncome = decimal.Zero
	}

	// Calculate tax based on residency status
	var taxResult TaxCalculationResult
	if input.ResidencyStatus == NonResident {
		// Non-resident flat rates
		var rate decimal.Decimal
		if grossIncome.GreaterThan(decimal.NewFromInt(200000)) {
			rate = decimal.NewFromFloat(0.22) // 22% for high earners
		} else {
			rate = decimal.NewFromFloat(0.15) // 15% standard rate
		}
		totalTax := grossIncome.Mul(rate)
		effectiveRate := rate.Mul(decimal.NewFromInt(100))

		taxResult = TaxCalculationResult{
			ChargeableIncome: grossIncome,
			TotalTax:        totalTax,
			EffectiveRate:   effectiveRate,
		}
	} else {
		// Resident progressive tax
		taxResult = t.CalculateIncomeTax(taxableIncome)
	}

	return ComprehensiveTaxResult{
		TaxableIncome:    taxableIncome.Round(2),
		TotalTax:         taxResult.TotalTax,
		EffectiveRate:    taxResult.EffectiveRate,
		BracketBreakdown: taxResult.BracketTaxes,
	}
}

// CalculateCPFRelief calculates CPF contribution relief
func (t *TaxCalculatorImpl) CalculateCPFRelief(cpfContributions decimal.Decimal) decimal.Decimal {
	maxCPFRelief := decimal.NewFromInt(37740) // 2024 limit
	if cpfContributions.LessThan(maxCPFRelief) {
		return cpfContributions
	}
	return maxCPFRelief
}