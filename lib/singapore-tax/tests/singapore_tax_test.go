package singaporetax_test

import (
	"testing"

	"github.com/shopspring/decimal"
	singaporetax "singapore-tax/src"
)

// TestGetTaxBrackets tests Singapore IRAS progressive tax brackets
func TestGetTaxBrackets(t *testing.T) {
	calculator := singaporetax.NewSingaporeTaxCalculator()

	brackets := calculator.GetTaxBrackets()

	// Verify 2024 tax brackets structure
	expectedBrackets := []struct {
		minIncome decimal.Decimal
		maxIncome decimal.Decimal
		rate      decimal.Decimal
	}{
		{decimal.Zero, decimal.NewFromInt(20000), decimal.Zero},                                    // 0%
		{decimal.NewFromInt(20000), decimal.NewFromInt(30000), decimal.NewFromFloat(0.02)},        // 2%
		{decimal.NewFromInt(30000), decimal.NewFromInt(40000), decimal.NewFromFloat(0.035)},       // 3.5%
		{decimal.NewFromInt(40000), decimal.NewFromInt(80000), decimal.NewFromFloat(0.07)},        // 7%
		{decimal.NewFromInt(80000), decimal.NewFromInt(120000), decimal.NewFromFloat(0.115)},      // 11.5%
		{decimal.NewFromInt(120000), decimal.NewFromInt(160000), decimal.NewFromFloat(0.15)},      // 15%
		{decimal.NewFromInt(160000), decimal.NewFromInt(200000), decimal.NewFromFloat(0.18)},      // 18%
		{decimal.NewFromInt(200000), decimal.NewFromInt(240000), decimal.NewFromFloat(0.19)},      // 19%
		{decimal.NewFromInt(240000), decimal.NewFromInt(280000), decimal.NewFromFloat(0.195)},     // 19.5%
		{decimal.NewFromInt(280000), decimal.NewFromInt(320000), decimal.NewFromFloat(0.20)},      // 20%
		{decimal.NewFromInt(320000), decimal.NewFromInt(-1), decimal.NewFromFloat(0.22)},          // 22% (highest)
	}

	if len(brackets) != len(expectedBrackets) {
		t.Errorf("Expected %d tax brackets, got %d", len(expectedBrackets), len(brackets))
	}

	for i, bracket := range brackets {
		expected := expectedBrackets[i]
		if !bracket.MinIncome.Equal(expected.minIncome) {
			t.Errorf("Bracket %d: Expected min income %v, got %v", i, expected.minIncome, bracket.MinIncome)
		}
		if !bracket.Rate.Equal(expected.rate) {
			t.Errorf("Bracket %d: Expected rate %v, got %v", i, expected.rate, bracket.Rate)
		}
	}
}

// TestCalculateIncomeTax tests progressive income tax calculations
func TestCalculateIncomeTax(t *testing.T) {
	calculator := singaporetax.NewSingaporeTaxCalculator()

	testCases := []struct {
		name           string
		taxableIncome  decimal.Decimal
		expectedTax    decimal.Decimal
		expectedRate   decimal.Decimal
	}{
		{
			name:           "No tax - $15,000 income",
			taxableIncome:  decimal.NewFromInt(15000),
			expectedTax:    decimal.Zero,
			expectedRate:   decimal.Zero,
		},
		{
			name:           "Low bracket - $25,000 income",
			taxableIncome:  decimal.NewFromInt(25000),
			expectedTax:    decimal.NewFromInt(100), // (25000-20000)*2% = $100
			expectedRate:   decimal.NewFromFloat(0.004), // $100/$25000 = 0.4%
		},
		{
			name:           "Multiple brackets - $50,000 income",
			taxableIncome:  decimal.NewFromInt(50000),
			expectedTax:    decimal.NewFromFloat(900), // $0 + $200 + $350 + $700 = $1,250
			expectedRate:   decimal.NewFromFloat(0.018), // $900/$50000 = 1.8%
		},
		{
			name:           "High income - $150,000",
			taxableIncome:  decimal.NewFromInt(150000),
			expectedTax:    decimal.NewFromFloat(15350), // Progressive calculation
			expectedRate:   decimal.NewFromFloat(0.1023), // ~10.23%
		},
		{
			name:           "Very high income - $500,000",
			taxableIncome:  decimal.NewFromInt(500000),
			expectedTax:    decimal.NewFromFloat(78950), // Progressive calculation
			expectedRate:   decimal.NewFromFloat(0.1579), // ~15.79%
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := calculator.CalculateIncomeTax(tc.taxableIncome)

			if !result.TotalTax.Equal(tc.expectedTax) {
				t.Errorf("Expected tax %v, got %v", tc.expectedTax, result.TotalTax)
			}
			if !result.EffectiveRate.Equal(tc.expectedRate) {
				t.Errorf("Expected effective rate %v, got %v", tc.expectedRate, result.EffectiveRate)
			}
		})
	}
}

// TestCalculateCPFRelief tests CPF contribution relief calculations
func TestCalculateCPFRelief(t *testing.T) {
	calculator := singaporetax.NewSingaporeTaxCalculator()

	testCases := []struct {
		name                string
		cpfContributions    decimal.Decimal
		expectedRelief      decimal.Decimal
	}{
		{
			name:             "Standard CPF contributions",
			cpfContributions: decimal.NewFromInt(6000),
			expectedRelief:   decimal.NewFromInt(6000), // Up to $7,000 relief
		},
		{
			name:             "Above relief cap",
			cpfContributions: decimal.NewFromInt(8000),
			expectedRelief:   decimal.NewFromInt(7000), // Capped at $7,000
		},
		{
			name:             "Low CPF contributions",
			cpfContributions: decimal.NewFromInt(3000),
			expectedRelief:   decimal.NewFromInt(3000),
		},
		{
			name:             "Zero contributions",
			cpfContributions: decimal.Zero,
			expectedRelief:   decimal.Zero,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			relief := calculator.CalculateCPFRelief(tc.cpfContributions)

			if !relief.Equal(tc.expectedRelief) {
				t.Errorf("Expected CPF relief %v, got %v", tc.expectedRelief, relief)
			}
		})
	}
}

// TestCalculateSRSRelief tests SRS contribution relief calculations
func TestCalculateSRSRelief(t *testing.T) {
	calculator := singaporetax.NewSingaporeTaxCalculator()

	testCases := []struct {
		name                string
		srsContributions    decimal.Decimal
		expectedRelief      decimal.Decimal
	}{
		{
			name:             "Standard SRS contributions",
			srsContributions: decimal.NewFromInt(10000),
			expectedRelief:   decimal.NewFromInt(10000),
		},
		{
			name:             "Above SRS cap - Citizens",
			srsContributions: decimal.NewFromInt(20000),
			expectedRelief:   decimal.NewFromInt(15300), // 2024 cap for citizens
		},
		{
			name:             "Low SRS contributions",
			srsContributions: decimal.NewFromInt(5000),
			expectedRelief:   decimal.NewFromInt(5000),
		},
		{
			name:             "Zero SRS contributions",
			srsContributions: decimal.Zero,
			expectedRelief:   decimal.Zero,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			relief := calculator.CalculateSRSRelief(tc.srsContributions, singaporetax.CitizenResident)

			if !relief.Equal(tc.expectedRelief) {
				t.Errorf("Expected SRS relief %v, got %v", tc.expectedRelief, relief)
			}
		})
	}
}

// TestCalculatePersonalReliefs tests personal relief calculations
func TestCalculatePersonalReliefs(t *testing.T) {
	calculator := singaporetax.NewSingaporeTaxCalculator()

	reliefs := singaporetax.PersonalReliefs{
		EarnedIncomeRelief:    decimal.NewFromInt(1000),
		SpouseRelief:         decimal.NewFromInt(2000),
		ChildRelief:          decimal.NewFromInt(4000),
		ParentRelief:         decimal.NewFromInt(5500),
		HandicappedRelief:    decimal.NewFromInt(3500),
		LifeInsuranceRelief:  decimal.NewFromInt(5000),
		CourseFeesRelief:     decimal.NewFromInt(2500),
	}

	expectedTotal := decimal.NewFromInt(23500) // Sum of all reliefs
	totalRelief := calculator.CalculatePersonalReliefs(reliefs)

	if !totalRelief.Equal(expectedTotal) {
		t.Errorf("Expected total personal relief %v, got %v", expectedTotal, totalRelief)
	}
}

// TestCalculateComprehensiveTax tests end-to-end tax calculation
func TestCalculateComprehensiveTax(t *testing.T) {
	calculator := singaporetax.NewSingaporeTaxCalculator()

	input := singaporetax.TaxCalculationInput{
		GrossAnnualIncome:   decimal.NewFromInt(80000),
		CPFContributions:    decimal.NewFromInt(6000),
		SRSContributions:    decimal.NewFromInt(5000),
		PersonalReliefs: singaporetax.PersonalReliefs{
			EarnedIncomeRelief: decimal.NewFromInt(1000),
			SpouseRelief:      decimal.NewFromInt(2000),
		},
		ResidencyStatus: singaporetax.CitizenResident,
	}

	result := calculator.CalculateComprehensiveTax(input)

	// Verify calculation flow
	expectedTaxableIncome := decimal.NewFromInt(66000) // 80000 - 6000 - 5000 - 3000
	if !result.TaxableIncome.Equal(expectedTaxableIncome) {
		t.Errorf("Expected taxable income %v, got %v", expectedTaxableIncome, result.TaxableIncome)
	}

	// Verify tax brackets are applied correctly
	if result.TotalTax.LessThanOrEqual(decimal.Zero) {
		t.Errorf("Expected positive tax amount, got %v", result.TotalTax)
	}

	// Verify effective rate is reasonable
	maxExpectedRate := decimal.NewFromFloat(0.15) // Should be well under 15%
	if result.EffectiveRate.GreaterThan(maxExpectedRate) {
		t.Errorf("Effective rate %v seems too high for income level", result.EffectiveRate)
	}
}

// TestValidateInput tests tax calculation input validation
func TestValidateInput(t *testing.T) {
	calculator := singaporetax.NewSingaporeTaxCalculator()

	testCases := []struct {
		name        string
		input       singaporetax.TaxCalculationInput
		expectError bool
		errorMsg    string
	}{
		{
			name: "Valid input",
			input: singaporetax.TaxCalculationInput{
				GrossAnnualIncome: decimal.NewFromInt(50000),
				CPFContributions:  decimal.NewFromInt(5000),
				ResidencyStatus:   singaporetax.CitizenResident,
			},
			expectError: false,
		},
		{
			name: "Negative gross income",
			input: singaporetax.TaxCalculationInput{
				GrossAnnualIncome: decimal.NewFromInt(-10000),
			},
			expectError: true,
			errorMsg:    "gross annual income must be non-negative",
		},
		{
			name: "CPF contributions exceed income",
			input: singaporetax.TaxCalculationInput{
				GrossAnnualIncome: decimal.NewFromInt(30000),
				CPFContributions:  decimal.NewFromInt(40000),
			},
			expectError: true,
			errorMsg:    "CPF contributions cannot exceed gross income",
		},
		{
			name: "Invalid residency status",
			input: singaporetax.TaxCalculationInput{
				GrossAnnualIncome: decimal.NewFromInt(50000),
				ResidencyStatus:   99, // Invalid status
			},
			expectError: true,
			errorMsg:    "invalid residency status",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := calculator.ValidateInput(tc.input)

			if tc.expectError {
				if err == nil {
					t.Errorf("Expected error but got none")
				} else if err.Error() != tc.errorMsg {
					t.Errorf("Expected error message '%s', got '%s'", tc.errorMsg, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error but got: %v", err)
				}
			}
		})
	}
}

// TestTaxRateAccuracy tests precision requirements for tax calculations
func TestTaxRateAccuracy(t *testing.T) {
	calculator := singaporetax.NewSingaporeTaxCalculator()

	// Test with complex income that requires precise calculations
	income := decimal.NewFromFloat(87654.32)
	result := calculator.CalculateIncomeTax(income)

	// Verify precision to 2 decimal places
	if result.TotalTax.Round(2).String() != result.TotalTax.String() {
		t.Errorf("Tax amount not precise to 2 decimal places: %v", result.TotalTax)
	}

	// Verify effective rate precision
	if result.EffectiveRate.Round(6).String() != result.EffectiveRate.String() {
		t.Errorf("Effective rate not precise to 6 decimal places: %v", result.EffectiveRate)
	}
}

// TestNonResidentTax tests non-resident tax calculations
func TestNonResidentTax(t *testing.T) {
	calculator := singaporetax.NewSingaporeTaxCalculator()

	testCases := []struct {
		name           string
		income         decimal.Decimal
		expectedRate   decimal.Decimal
		residencyStatus singaporetax.ResidencyStatus
	}{
		{
			name:            "Non-resident - Standard rate",
			income:          decimal.NewFromInt(100000),
			expectedRate:    decimal.NewFromFloat(0.15), // 15% flat rate
			residencyStatus: singaporetax.NonResident,
		},
		{
			name:            "Non-resident - High income",
			income:          decimal.NewFromInt(300000),
			expectedRate:    decimal.NewFromFloat(0.22), // 22% for high earners
			residencyStatus: singaporetax.NonResident,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			input := singaporetax.TaxCalculationInput{
				GrossAnnualIncome: tc.income,
				ResidencyStatus:   tc.residencyStatus,
			}

			result := calculator.CalculateComprehensiveTax(input)
			expectedTax := tc.income.Mul(tc.expectedRate)

			if !result.TotalTax.Equal(expectedTax) {
				t.Errorf("Expected tax %v, got %v", expectedTax, result.TotalTax)
			}
		})
	}
}

// Benchmark tests for performance requirements
func BenchmarkCalculateIncomeTax(b *testing.B) {
	calculator := singaporetax.NewSingaporeTaxCalculator()
	income := decimal.NewFromInt(75000)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		calculator.CalculateIncomeTax(income)
	}
}

func BenchmarkCalculateComprehensiveTax(b *testing.B) {
	calculator := singaporetax.NewSingaporeTaxCalculator()
	input := singaporetax.TaxCalculationInput{
		GrossAnnualIncome: decimal.NewFromInt(80000),
		CPFContributions:  decimal.NewFromInt(6000),
		SRSContributions:  decimal.NewFromInt(5000),
		PersonalReliefs: singaporetax.PersonalReliefs{
			EarnedIncomeRelief: decimal.NewFromInt(1000),
			SpouseRelief:      decimal.NewFromInt(2000),
		},
		ResidencyStatus: singaporetax.CitizenResident,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		calculator.CalculateComprehensiveTax(input)
	}
}