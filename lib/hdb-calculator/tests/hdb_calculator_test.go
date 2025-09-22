package hdbcalculator_test

import (
	"testing"

	"github.com/shopspring/decimal"
	hdbcalculator "hdb-calculator/src"
)

// TestCalculateAffordability tests HDB affordability calculations
func TestCalculateAffordability(t *testing.T) {
	calculator := hdbcalculator.NewHDBCalculator()

	testCases := []struct {
		name               string
		input              hdbcalculator.AffordabilityInput
		expectedAffordable bool
		expectedMSR        decimal.Decimal
		expectedTDSR       decimal.Decimal
	}{
		{
			name: "Affordable HDB BTO",
			input: hdbcalculator.AffordabilityInput{
				PropertyType:        hdbcalculator.HDB_BTO,
				PropertyPrice:       decimal.NewFromInt(450000),
				HouseholdIncome:     decimal.NewFromInt(8000),
				ExistingDebts:       decimal.NewFromInt(500),
				LoanTenure:         25,
				InterestRate:       decimal.NewFromFloat(0.026), // 2.6%
				DownPaymentPercent: decimal.NewFromFloat(0.20),   // 20%
			},
			expectedAffordable: true,
			expectedMSR:        decimal.NewFromFloat(0.25), // Should be under 30%
			expectedTDSR:       decimal.NewFromFloat(0.32), // Should be under 60%
		},
		{
			name: "Unaffordable due to MSR",
			input: hdbcalculator.AffordabilityInput{
				PropertyType:        hdbcalculator.HDB_RESALE,
				PropertyPrice:       decimal.NewFromInt(800000),
				HouseholdIncome:     decimal.NewFromInt(6000),
				ExistingDebts:       decimal.Zero,
				LoanTenure:         25,
				InterestRate:       decimal.NewFromFloat(0.035), // 3.5%
				DownPaymentPercent: decimal.NewFromFloat(0.25),   // 25%
			},
			expectedAffordable: false,
			expectedMSR:        decimal.NewFromFloat(0.40), // Over 30% limit
			expectedTDSR:       decimal.NewFromFloat(0.40), // Same as MSR when no other debts
		},
		{
			name: "Unaffordable due to TDSR",
			input: hdbcalculator.AffordabilityInput{
				PropertyType:        hdbcalculator.CONDO,
				PropertyPrice:       decimal.NewFromInt(1200000),
				HouseholdIncome:     decimal.NewFromInt(10000),
				ExistingDebts:       decimal.NewFromInt(3000), // High existing debt
				LoanTenure:         30,
				InterestRate:       decimal.NewFromFloat(0.035),
				DownPaymentPercent: decimal.NewFromFloat(0.25),
			},
			expectedAffordable: false,
			expectedMSR:        decimal.NewFromFloat(0.35), // Under MSR but...
			expectedTDSR:       decimal.NewFromFloat(0.65), // Over TDSR 60% limit
		},
		{
			name: "Borderline affordable",
			input: hdbcalculator.AffordabilityInput{
				PropertyType:        hdbcalculator.HDB_BTO,
				PropertyPrice:       decimal.NewFromInt(500000),
				HouseholdIncome:     decimal.NewFromInt(9000),
				ExistingDebts:       decimal.NewFromInt(1000),
				LoanTenure:         30,
				InterestRate:       decimal.NewFromFloat(0.026),
				DownPaymentPercent: decimal.NewFromFloat(0.20),
			},
			expectedAffordable: true,
			expectedMSR:        decimal.NewFromFloat(0.29), // Just under 30%
			expectedTDSR:       decimal.NewFromFloat(0.40), // Under 60%
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := calculator.CalculateAffordability(tc.input)

			if result.IsAffordable != tc.expectedAffordable {
				t.Errorf("Expected affordable %v, got %v", tc.expectedAffordable, result.IsAffordable)
			}

			msrTolerance := decimal.NewFromFloat(0.02) // 2% tolerance
			if result.MSRRatio.Sub(tc.expectedMSR).Abs().GreaterThan(msrTolerance) {
				t.Errorf("Expected MSR %v, got %v", tc.expectedMSR, result.MSRRatio)
			}

			tdsrTolerance := decimal.NewFromFloat(0.02) // 2% tolerance
			if result.TDSRRatio.Sub(tc.expectedTDSR).Abs().GreaterThan(tdsrTolerance) {
				t.Errorf("Expected TDSR %v, got %v", tc.expectedTDSR, result.TDSRRatio)
			}
		})
	}
}

// TestCalculateHDBGrants tests HDB grant eligibility and amounts
func TestCalculateHDBGrants(t *testing.T) {
	calculator := hdbcalculator.NewHDBCalculator()

	testCases := []struct {
		name                string
		input               hdbcalculator.GrantInput
		expectedTotalGrants decimal.Decimal
		expectedGrants      map[string]decimal.Decimal
	}{
		{
			name: "First-time citizen buyers - BTO",
			input: hdbcalculator.GrantInput{
				PropertyType:     hdbcalculator.HDB_BTO,
				HouseholdIncome:  decimal.NewFromInt(7000),
				IsFirstTime:      true,
				CitizenshipStatus: hdbcalculator.BothCitizens,
				FlatType:         hdbcalculator.FourRoom,
				PropertyPrice:    decimal.NewFromInt(450000),
			},
			expectedTotalGrants: decimal.NewFromInt(80000),
			expectedGrants: map[string]decimal.Decimal{
				"CPF Housing Grant": decimal.NewFromInt(50000),
				"Family Grant":      decimal.NewFromInt(30000),
			},
		},
		{
			name: "Lower income - Enhanced CPF Grant",
			input: hdbcalculator.GrantInput{
				PropertyType:     hdbcalculator.HDB_BTO,
				HouseholdIncome:  decimal.NewFromInt(4000),
				IsFirstTime:      true,
				CitizenshipStatus: hdbcalculator.BothCitizens,
				FlatType:         hdbcalculator.ThreeRoom,
				PropertyPrice:    decimal.NewFromInt(350000),
			},
			expectedTotalGrants: decimal.NewFromInt(105000),
			expectedGrants: map[string]decimal.Decimal{
				"Enhanced CPF Grant": decimal.NewFromInt(80000),
				"Family Grant":       decimal.NewFromInt(25000),
			},
		},
		{
			name: "Resale flat - Step-Up CPF Grant",
			input: hdbcalculator.GrantInput{
				PropertyType:     hdbcalculator.HDB_RESALE,
				HouseholdIncome:  decimal.NewFromInt(8000),
				IsFirstTime:      false,
				CitizenshipStatus: hdbcalculator.BothCitizens,
				FlatType:         hdbcalculator.FiveRoom,
				PropertyPrice:    decimal.NewFromInt(600000),
				IsSecondTimer:    true,
			},
			expectedTotalGrants: decimal.NewFromInt(25000),
			expectedGrants: map[string]decimal.Decimal{
				"Step-Up CPF Grant": decimal.NewFromInt(25000),
			},
		},
		{
			name: "Income too high - No grants",
			input: hdbcalculator.GrantInput{
				PropertyType:     hdbcalculator.HDB_BTO,
				HouseholdIncome:  decimal.NewFromInt(15000),
				IsFirstTime:      true,
				CitizenshipStatus: hdbcalculator.BothCitizens,
				FlatType:         hdbcalculator.FourRoom,
				PropertyPrice:    decimal.NewFromInt(500000),
			},
			expectedTotalGrants: decimal.Zero,
			expectedGrants:      map[string]decimal.Decimal{},
		},
		{
			name: "Mixed citizenship - Reduced grants",
			input: hdbcalculator.GrantInput{
				PropertyType:     hdbcalculator.HDB_BTO,
				HouseholdIncome:  decimal.NewFromInt(6000),
				IsFirstTime:      true,
				CitizenshipStatus: hdbcalculator.OneCitizenOnePR,
				FlatType:         hdbcalculator.FourRoom,
				PropertyPrice:    decimal.NewFromInt(450000),
			},
			expectedTotalGrants: decimal.NewFromInt(40000),
			expectedGrants: map[string]decimal.Decimal{
				"CPF Housing Grant": decimal.NewFromInt(25000), // Reduced for mixed couple
				"Family Grant":      decimal.NewFromInt(15000), // Reduced for mixed couple
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := calculator.CalculateHDBGrants(tc.input)

			if !result.TotalGrantAmount.Equal(tc.expectedTotalGrants) {
				t.Errorf("Expected total grants %v, got %v", tc.expectedTotalGrants, result.TotalGrantAmount)
			}

			for grantName, expectedAmount := range tc.expectedGrants {
				found := false
				for _, grant := range result.EligibleGrants {
					if grant.GrantName == grantName {
						found = true
						if !grant.Amount.Equal(expectedAmount) {
							t.Errorf("Expected %s amount %v, got %v", grantName, expectedAmount, grant.Amount)
						}
						break
					}
				}
				if !found {
					t.Errorf("Expected grant %s not found in results", grantName)
				}
			}
		})
	}
}

// TestCalculateLoanComparison tests HDB vs bank loan comparison
func TestCalculateLoanComparison(t *testing.T) {
	calculator := hdbcalculator.NewHDBCalculator()

	input := hdbcalculator.LoanComparisonInput{
		PropertyPrice:       decimal.NewFromInt(500000),
		DownPaymentAmount:   decimal.NewFromInt(100000),
		LoanTenure:         25,
		HDBInterestRate:    decimal.NewFromFloat(0.026), // 2.6%
		BankInterestRate:   decimal.NewFromFloat(0.035), // 3.5%
		HouseholdIncome:    decimal.NewFromInt(8000),
	}

	result := calculator.CalculateLoanComparison(input)

	// Test HDB loan calculations
	expectedHDBLoan := decimal.NewFromInt(400000) // $500k - $100k
	if !result.HDBLoan.LoanAmount.Equal(expectedHDBLoan) {
		t.Errorf("Expected HDB loan amount %v, got %v", expectedHDBLoan, result.HDBLoan.LoanAmount)
	}

	// HDB monthly payment should be lower due to lower interest rate
	if result.HDBLoan.MonthlyPayment.GreaterThanOrEqual(result.BankLoan.MonthlyPayment) {
		t.Errorf("Expected HDB monthly payment (%v) to be lower than bank loan (%v)",
			result.HDBLoan.MonthlyPayment, result.BankLoan.MonthlyPayment)
	}

	// Total interest for HDB should be lower
	if result.HDBLoan.TotalInterest.GreaterThanOrEqual(result.BankLoan.TotalInterest) {
		t.Errorf("Expected HDB total interest (%v) to be lower than bank loan (%v)",
			result.HDBLoan.TotalInterest, result.BankLoan.TotalInterest)
	}

	// Test that savings calculation is correct
	expectedSavings := result.BankLoan.TotalPayment.Sub(result.HDBLoan.TotalPayment)
	if !result.TotalSavingsWithHDB.Equal(expectedSavings) {
		t.Errorf("Expected savings %v, got %v", expectedSavings, result.TotalSavingsWithHDB)
	}
}

// TestCalculateMonthlyPayment tests loan payment calculations
func TestCalculateMonthlyPayment(t *testing.T) {
	calculator := hdbcalculator.NewHDBCalculator()

	testCases := []struct {
		name               string
		loanAmount         decimal.Decimal
		interestRate       decimal.Decimal
		tenureYears        int
		expectedPayment    decimal.Decimal
	}{
		{
			name:            "Standard HDB loan",
			loanAmount:      decimal.NewFromInt(400000),
			interestRate:    decimal.NewFromFloat(0.026), // 2.6%
			tenureYears:     25,
			expectedPayment: decimal.NewFromFloat(1827.50), // Approximate calculation
		},
		{
			name:            "Bank loan higher rate",
			loanAmount:      decimal.NewFromInt(400000),
			interestRate:    decimal.NewFromFloat(0.035), // 3.5%
			tenureYears:     25,
			expectedPayment: decimal.NewFromFloat(2000.79), // Approximate calculation
		},
		{
			name:            "Shorter tenure",
			loanAmount:      decimal.NewFromInt(300000),
			interestRate:    decimal.NewFromFloat(0.026),
			tenureYears:     20,
			expectedPayment: decimal.NewFromFloat(1605.25), // Approximate calculation
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			payment := calculator.CalculateMonthlyPayment(tc.loanAmount, tc.interestRate, tc.tenureYears)

			tolerance := decimal.NewFromFloat(50.0) // $50 tolerance for approximation
			if payment.Sub(tc.expectedPayment).Abs().GreaterThan(tolerance) {
				t.Errorf("Expected monthly payment %v, got %v (tolerance: %v)",
					tc.expectedPayment, payment, tolerance)
			}
		})
	}
}

// TestValidateAffordabilityInput tests input validation
func TestValidateAffordabilityInput(t *testing.T) {
	calculator := hdbcalculator.NewHDBCalculator()

	testCases := []struct {
		name        string
		input       hdbcalculator.AffordabilityInput
		expectError bool
		errorMsg    string
	}{
		{
			name: "Valid input",
			input: hdbcalculator.AffordabilityInput{
				PropertyType:        hdbcalculator.HDB_BTO,
				PropertyPrice:       decimal.NewFromInt(450000),
				HouseholdIncome:     decimal.NewFromInt(8000),
				LoanTenure:         25,
				InterestRate:       decimal.NewFromFloat(0.026),
				DownPaymentPercent: decimal.NewFromFloat(0.20),
			},
			expectError: false,
		},
		{
			name: "Negative property price",
			input: hdbcalculator.AffordabilityInput{
				PropertyPrice: decimal.NewFromInt(-100000),
			},
			expectError: true,
			errorMsg:    "property price must be positive",
		},
		{
			name: "Zero household income",
			input: hdbcalculator.AffordabilityInput{
				PropertyPrice:   decimal.NewFromInt(450000),
				HouseholdIncome: decimal.Zero,
			},
			expectError: true,
			errorMsg:    "household income must be positive",
		},
		{
			name: "Invalid loan tenure",
			input: hdbcalculator.AffordabilityInput{
				PropertyPrice:   decimal.NewFromInt(450000),
				HouseholdIncome: decimal.NewFromInt(8000),
				LoanTenure:     40, // Over 35 year limit
			},
			expectError: true,
			errorMsg:    "loan tenure must be between 5 and 35 years",
		},
		{
			name: "Invalid interest rate",
			input: hdbcalculator.AffordabilityInput{
				PropertyPrice:   decimal.NewFromInt(450000),
				HouseholdIncome: decimal.NewFromInt(8000),
				LoanTenure:     25,
				InterestRate:   decimal.NewFromFloat(0.15), // 15% is unrealistic
			},
			expectError: true,
			errorMsg:    "interest rate must be between 0.1% and 10%",
		},
		{
			name: "Invalid down payment percentage",
			input: hdbcalculator.AffordabilityInput{
				PropertyPrice:       decimal.NewFromInt(450000),
				HouseholdIncome:     decimal.NewFromInt(8000),
				LoanTenure:         25,
				InterestRate:       decimal.NewFromFloat(0.026),
				DownPaymentPercent: decimal.NewFromFloat(1.5), // 150%
			},
			expectError: true,
			errorMsg:    "down payment percentage must be between 5% and 100%",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := calculator.ValidateAffordabilityInput(tc.input)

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

// TestEthnicIntegrationPolicy tests EIP compliance checks
func TestEthnicIntegrationPolicy(t *testing.T) {
	calculator := hdbcalculator.NewHDBCalculator()

	testCases := []struct {
		name               string
		buyerEthnicity     hdbcalculator.Ethnicity
		blockComposition   hdbcalculator.BlockComposition
		expectedCompliant  bool
	}{
		{
			name:           "Chinese buyer - compliant block",
			buyerEthnicity: hdbcalculator.Chinese,
			blockComposition: hdbcalculator.BlockComposition{
				ChinesePercent: decimal.NewFromFloat(0.82), // Under 84% limit
				MalayPercent:   decimal.NewFromFloat(0.10),
				IndianPercent:  decimal.NewFromFloat(0.08),
			},
			expectedCompliant: true,
		},
		{
			name:           "Chinese buyer - non-compliant block",
			buyerEthnicity: hdbcalculator.Chinese,
			blockComposition: hdbcalculator.BlockComposition{
				ChinesePercent: decimal.NewFromFloat(0.85), // Over 84% limit
				MalayPercent:   decimal.NewFromFloat(0.08),
				IndianPercent:  decimal.NewFromFloat(0.07),
			},
			expectedCompliant: false,
		},
		{
			name:           "Malay buyer - compliant block",
			buyerEthnicity: hdbcalculator.Malay,
			blockComposition: hdbcalculator.BlockComposition{
				ChinesePercent: decimal.NewFromFloat(0.75),
				MalayPercent:   decimal.NewFromFloat(0.20), // Under 22% limit
				IndianPercent:  decimal.NewFromFloat(0.05),
			},
			expectedCompliant: true,
		},
		{
			name:           "Indian buyer - non-compliant block",
			buyerEthnicity: hdbcalculator.Indian,
			blockComposition: hdbcalculator.BlockComposition{
				ChinesePercent: decimal.NewFromFloat(0.70),
				MalayPercent:   decimal.NewFromFloat(0.15),
				IndianPercent:  decimal.NewFromFloat(0.15), // Over 10% limit
			},
			expectedCompliant: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			isCompliant := calculator.CheckEthnicIntegrationPolicy(tc.buyerEthnicity, tc.blockComposition)

			if isCompliant != tc.expectedCompliant {
				t.Errorf("Expected EIP compliance %v, got %v", tc.expectedCompliant, isCompliant)
			}
		})
	}
}

// TestFinancialAccuracy tests precision requirements
func TestFinancialAccuracy(t *testing.T) {
	calculator := hdbcalculator.NewHDBCalculator()

	// Test with complex loan calculation
	loanAmount := decimal.NewFromFloat(387654.32)
	interestRate := decimal.NewFromFloat(0.02675) // 2.675%
	tenure := 27

	monthlyPayment := calculator.CalculateMonthlyPayment(loanAmount, interestRate, tenure)

	// Verify precision to 2 decimal places
	if monthlyPayment.Round(2).String() != monthlyPayment.String() {
		t.Errorf("Monthly payment not precise to 2 decimal places: %v", monthlyPayment)
	}

	// Verify payment is reasonable (basic sanity check)
	minExpectedPayment := loanAmount.Div(decimal.NewFromInt(int64(tenure * 12))) // Principal only
	if monthlyPayment.LessThan(minExpectedPayment) {
		t.Errorf("Monthly payment %v is less than principal-only payment %v",
			monthlyPayment, minExpectedPayment)
	}
}

// Benchmark tests for performance requirements
func BenchmarkCalculateAffordability(b *testing.B) {
	calculator := hdbcalculator.NewHDBCalculator()
	input := hdbcalculator.AffordabilityInput{
		PropertyType:        hdbcalculator.HDB_BTO,
		PropertyPrice:       decimal.NewFromInt(450000),
		HouseholdIncome:     decimal.NewFromInt(8000),
		ExistingDebts:       decimal.NewFromInt(500),
		LoanTenure:         25,
		InterestRate:       decimal.NewFromFloat(0.026),
		DownPaymentPercent: decimal.NewFromFloat(0.20),
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		calculator.CalculateAffordability(input)
	}
}

func BenchmarkCalculateHDBGrants(b *testing.B) {
	calculator := hdbcalculator.NewHDBCalculator()
	input := hdbcalculator.GrantInput{
		PropertyType:     hdbcalculator.HDB_BTO,
		HouseholdIncome:  decimal.NewFromInt(7000),
		IsFirstTime:      true,
		CitizenshipStatus: hdbcalculator.BothCitizens,
		FlatType:         hdbcalculator.FourRoom,
		PropertyPrice:    decimal.NewFromInt(450000),
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		calculator.CalculateHDBGrants(input)
	}
}