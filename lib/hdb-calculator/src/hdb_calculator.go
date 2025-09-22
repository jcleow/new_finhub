package hdbcalculator

import (
	"errors"
	"github.com/shopspring/decimal"
)

// HDBCalculatorImpl implements the HDBCalculator interface
type HDBCalculatorImpl struct {
	prices       map[FlatType]HDBPricing
	eligibility  HDBEligibilityRules
	loanSettings HDBLoanSettings
}

// NewHDBCalculator creates a new HDB calculator instance
func NewHDBCalculator() HDBCalculator {
	calc := &HDBCalculatorImpl{
		prices:       initializeHDBPrices(),
		eligibility:  initializeEligibilityRules(),
		loanSettings: initializeLoanSettings(),
	}
	return calc
}

// initializeHDBPrices sets up typical HDB prices by flat type
func initializeHDBPrices() map[FlatType]HDBPricing {
	return map[FlatType]HDBPricing{
		TwoRoom: {
			AveragePrice: decimal.NewFromInt(200000),
			PriceRange:   PriceRange{Min: decimal.NewFromInt(150000), Max: decimal.NewFromInt(250000)},
		},
		ThreeRoom: {
			AveragePrice: decimal.NewFromInt(350000),
			PriceRange:   PriceRange{Min: decimal.NewFromInt(280000), Max: decimal.NewFromInt(420000)},
		},
		FourRoom: {
			AveragePrice: decimal.NewFromInt(500000),
			PriceRange:   PriceRange{Min: decimal.NewFromInt(400000), Max: decimal.NewFromInt(600000)},
		},
		FiveRoom: {
			AveragePrice: decimal.NewFromInt(650000),
			PriceRange:   PriceRange{Min: decimal.NewFromInt(550000), Max: decimal.NewFromInt(750000)},
		},
		Executive: {
			AveragePrice: decimal.NewFromInt(750000),
			PriceRange:   PriceRange{Min: decimal.NewFromInt(650000), Max: decimal.NewFromInt(850000)},
		},
	}
}

// initializeEligibilityRules sets up HDB eligibility criteria
func initializeEligibilityRules() HDBEligibilityRules {
	return HDBEligibilityRules{
		MinAge:              21,
		MaxAge:              65,
		MinCombinedIncome:   decimal.NewFromInt(1500),
		MaxCombinedIncome:   decimal.NewFromInt(14000), // For most flat types
		CitizenshipRequired: true,
		FirstTimeBuyer:      true,
	}
}

// initializeLoanSettings sets up HDB loan parameters
func initializeLoanSettings() HDBLoanSettings {
	return HDBLoanSettings{
		MaxLoanTenure:     25,                                     // years
		InterestRate:      decimal.NewFromFloat(0.026),            // 2.6% for HDB loan
		MaxLoanToValue:    decimal.NewFromFloat(0.80),             // 80% LTV
		MinDownPayment:    decimal.NewFromFloat(0.20),             // 20% down payment
		CPFUsageLimit:     decimal.NewFromFloat(1.0),              // Can use 100% of OA
		DebtServiceRatio:  decimal.NewFromFloat(0.30),             // 30% MSR
		TotalDebtRatio:    decimal.NewFromFloat(0.55),             // 55% TDSR
	}
}

// GetHDBPricing returns pricing information for a flat type
func (h *HDBCalculatorImpl) GetHDBPricing(flatType FlatType) HDBPricing {
	if pricing, exists := h.prices[flatType]; exists {
		return pricing
	}
	// Default to 4-room pricing
	return h.prices[FourRoom]
}

// GetEligibilityRules returns the HDB eligibility criteria
func (h *HDBCalculatorImpl) GetEligibilityRules() HDBEligibilityRules {
	return h.eligibility
}

// GetLoanSettings returns the HDB loan settings
func (h *HDBCalculatorImpl) GetLoanSettings() HDBLoanSettings {
	return h.loanSettings
}

// CheckEligibility checks if applicants meet HDB eligibility criteria
func (h *HDBCalculatorImpl) CheckEligibility(input EligibilityInput) EligibilityResult {
	rules := h.eligibility
	issues := []string{}
	eligible := true

	// Check age requirements
	if input.ApplicantAge < rules.MinAge {
		issues = append(issues, "Applicant must be at least 21 years old")
		eligible = false
	}

	if input.SpouseAge > 0 && input.SpouseAge < rules.MinAge {
		issues = append(issues, "Spouse must be at least 21 years old")
		eligible = false
	}

	// Check income requirements
	totalIncome := input.ApplicantIncome.Add(input.SpouseIncome)
	if totalIncome.LessThan(rules.MinCombinedIncome) {
		issues = append(issues, "Combined income is below minimum requirement")
		eligible = false
	}

	// Income ceiling varies by flat type
	maxIncome := rules.MaxCombinedIncome
	if input.FlatType == Executive {
		maxIncome = decimal.NewFromInt(21000) // Higher ceiling for executive flats
	}

	if totalIncome.GreaterThan(maxIncome) {
		issues = append(issues, "Combined income exceeds maximum for selected flat type")
		eligible = false
	}

	// Check citizenship (simplified check)
	if rules.CitizenshipRequired && !input.IsCitizen {
		issues = append(issues, "Singapore citizenship or PR required")
		eligible = false
	}

	return EligibilityResult{
		Eligible:        eligible,
		Issues:          issues,
		CombinedIncome:  totalIncome.Round(2),
		IncomeLimit:     maxIncome,
		MeetsAge:        input.ApplicantAge >= rules.MinAge,
		MeetsIncome:     totalIncome.GreaterThanOrEqual(rules.MinCombinedIncome) && totalIncome.LessThanOrEqual(maxIncome),
		MeetsCitizenship: input.IsCitizen || !rules.CitizenshipRequired,
	}
}

// CalculateAffordability calculates HDB affordability based on income and financial situation
func (h *HDBCalculatorImpl) CalculateAffordability(input AffordabilityInput) AffordabilityResult {
	// Get pricing for the flat type
	pricing := h.GetHDBPricing(input.FlatType)
	propertyPrice := input.PropertyPrice
	if propertyPrice.Equal(decimal.Zero) {
		propertyPrice = pricing.AveragePrice
	}

	// Calculate down payment (20% minimum)
	downPayment := propertyPrice.Mul(h.loanSettings.MinDownPayment)

	// Calculate loan amount
	maxLoanAmount := propertyPrice.Mul(h.loanSettings.MaxLoanToValue)
	loanAmount := propertyPrice.Sub(downPayment)
	if loanAmount.GreaterThan(maxLoanAmount) {
		loanAmount = maxLoanAmount
		downPayment = propertyPrice.Sub(loanAmount)
	}

	// Calculate CPF usage
	totalCPF := input.CPFOABalance.Add(input.SpouseCPFOABalance)
	cpfForDownPayment := decimal.Min(downPayment, totalCPF)
	cashForDownPayment := downPayment.Sub(cpfForDownPayment)

	// Calculate monthly payment
	monthlyPayment := h.calculateMonthlyPayment(loanAmount, h.loanSettings.InterestRate, h.loanSettings.MaxLoanTenure)

	// Calculate affordability ratios
	monthlyIncome := input.MonthlyIncome.Add(input.SpouseMonthlyIncome)
	debtServiceRatio := decimal.Zero
	if monthlyIncome.GreaterThan(decimal.Zero) {
		debtServiceRatio = monthlyPayment.Div(monthlyIncome).Mul(decimal.NewFromInt(100))
	}

	// Check MSR (30%) and TDSR (55%)
	meetsRatios := debtServiceRatio.LessThanOrEqual(h.loanSettings.DebtServiceRatio.Mul(decimal.NewFromInt(100)))

	// Calculate available budget
	maxAffordablePayment := monthlyIncome.Mul(h.loanSettings.DebtServiceRatio)
	maxAffordablePrice := h.calculateMaxPrice(maxAffordablePayment, h.loanSettings.InterestRate, h.loanSettings.MaxLoanTenure)

	return AffordabilityResult{
		PropertyPrice:           propertyPrice.Round(2),
		LoanAmount:             loanAmount.Round(2),
		DownPayment:            downPayment.Round(2),
		CPFUsage:               cpfForDownPayment.Round(2),
		CashRequired:           cashForDownPayment.Round(2),
		MonthlyPayment:         monthlyPayment.Round(2),
		DebtServiceRatio:       debtServiceRatio.Round(2),
		MeetsAffordability:     meetsRatios && cashForDownPayment.LessThanOrEqual(input.CashSavings),
		MaxAffordablePrice:     maxAffordablePrice.Round(2),
		RemainingCPFOA:         totalCPF.Sub(cpfForDownPayment).Round(2),
		RemainingCash:          input.CashSavings.Sub(cashForDownPayment).Round(2),
	}
}

// CalculateLoanComparison compares HDB loan vs bank loan options
func (h *HDBCalculatorImpl) CalculateLoanComparison(input LoanComparisonInput) LoanComparisonResult {
	propertyPrice := input.PropertyPrice
	loanAmount := propertyPrice.Mul(decimal.NewFromFloat(0.80)) // 80% LTV

	// HDB Loan calculation
	hdbMonthlyPayment := h.calculateMonthlyPayment(loanAmount, h.loanSettings.InterestRate, input.LoanTenure)
	hdbTotalPayment := hdbMonthlyPayment.Mul(decimal.NewFromInt(int64(input.LoanTenure * 12)))
	hdbTotalInterest := hdbTotalPayment.Sub(loanAmount)

	// Bank Loan calculation
	bankMonthlyPayment := h.calculateMonthlyPayment(loanAmount, input.BankInterestRate, input.LoanTenure)
	bankTotalPayment := bankMonthlyPayment.Mul(decimal.NewFromInt(int64(input.LoanTenure * 12)))
	bankTotalInterest := bankTotalPayment.Sub(loanAmount)

	// Calculate savings
	monthlySavings := hdbMonthlyPayment.Sub(bankMonthlyPayment)
	totalSavings := hdbTotalPayment.Sub(bankTotalPayment)

	return LoanComparisonResult{
		PropertyPrice: propertyPrice.Round(2),
		LoanAmount:    loanAmount.Round(2),
		HDBLoan: LoanOption{
			InterestRate:     h.loanSettings.InterestRate.Mul(decimal.NewFromInt(100)),
			MonthlyPayment:   hdbMonthlyPayment.Round(2),
			TotalPayment:     hdbTotalPayment.Round(2),
			TotalInterest:    hdbTotalInterest.Round(2),
		},
		BankLoan: LoanOption{
			InterestRate:     input.BankInterestRate.Mul(decimal.NewFromInt(100)),
			MonthlyPayment:   bankMonthlyPayment.Round(2),
			TotalPayment:     bankTotalPayment.Round(2),
			TotalInterest:    bankTotalInterest.Round(2),
		},
		MonthlySavings: monthlySavings.Round(2),
		TotalSavings:   totalSavings.Round(2),
		BetterOption:   h.determineBetterOption(hdbTotalPayment, bankTotalPayment),
	}
}

// calculateMonthlyPayment calculates monthly loan payment using standard formula
func (h *HDBCalculatorImpl) calculateMonthlyPayment(principal, annualRate decimal.Decimal, years int) decimal.Decimal {
	if annualRate.Equal(decimal.Zero) {
		// If no interest, simple division
		return principal.Div(decimal.NewFromInt(int64(years * 12)))
	}

	monthlyRate := annualRate.Div(decimal.NewFromInt(12))
	numPayments := decimal.NewFromInt(int64(years * 12))

	// Monthly payment formula: P * [r(1+r)^n] / [(1+r)^n - 1]
	onePlusR := decimal.NewFromInt(1).Add(monthlyRate)
	onePlusRToN := onePlusR.Pow(numPayments)

	numerator := principal.Mul(monthlyRate).Mul(onePlusRToN)
	denominator := onePlusRToN.Sub(decimal.NewFromInt(1))

	return numerator.Div(denominator)
}

// calculateMaxPrice calculates maximum affordable property price
func (h *HDBCalculatorImpl) calculateMaxPrice(maxPayment, annualRate decimal.Decimal, years int) decimal.Decimal {
	if annualRate.Equal(decimal.Zero) {
		// If no interest, simple multiplication
		return maxPayment.Mul(decimal.NewFromInt(int64(years * 12)))
	}

	monthlyRate := annualRate.Div(decimal.NewFromInt(12))
	numPayments := decimal.NewFromInt(int64(years * 12))

	// Reverse of monthly payment formula to get principal
	onePlusR := decimal.NewFromInt(1).Add(monthlyRate)
	onePlusRToN := onePlusR.Pow(numPayments)

	numerator := maxPayment.Mul(onePlusRToN.Sub(decimal.NewFromInt(1)))
	denominator := monthlyRate.Mul(onePlusRToN)

	maxLoan := numerator.Div(denominator)

	// Convert loan amount to property price (assuming 80% LTV)
	return maxLoan.Div(decimal.NewFromFloat(0.80))
}

// determineBetterOption determines which loan option is better
func (h *HDBCalculatorImpl) determineBetterOption(hdbTotal, bankTotal decimal.Decimal) string {
	if hdbTotal.LessThan(bankTotal) {
		return "HDB Loan"
	} else if bankTotal.LessThan(hdbTotal) {
		return "Bank Loan"
	}
	return "Similar"
}

// ValidateInput validates the affordability calculation input
func (h *HDBCalculatorImpl) ValidateInput(input AffordabilityInput) error {
	if input.MonthlyIncome.LessThan(decimal.Zero) {
		return errors.New("monthly income cannot be negative")
	}

	if input.SpouseMonthlyIncome.LessThan(decimal.Zero) {
		return errors.New("spouse monthly income cannot be negative")
	}

	if input.CPFOABalance.LessThan(decimal.Zero) {
		return errors.New("CPF OA balance cannot be negative")
	}

	if input.SpouseCPFOABalance.LessThan(decimal.Zero) {
		return errors.New("spouse CPF OA balance cannot be negative")
	}

	if input.CashSavings.LessThan(decimal.Zero) {
		return errors.New("cash savings cannot be negative")
	}

	if input.PropertyPrice.LessThan(decimal.Zero) {
		return errors.New("property price cannot be negative")
	}

	return nil
}