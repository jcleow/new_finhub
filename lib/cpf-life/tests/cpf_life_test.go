package cpflife_test

import (
	"testing"

	"github.com/shopspring/decimal"
	cpflife "cpf-life/src"
)

// TestCalculateMonthlyPayout tests CPF LIFE monthly payout calculations
func TestCalculateMonthlyPayout(t *testing.T) {
	calculator := cpflife.NewCPFLIFECalculator()

	testCases := []struct {
		name                string
		retirementSum       decimal.Decimal
		planType           cpflife.PlanType
		startAge           int
		expectedMonthlyPayout decimal.Decimal
		expectedBequestAmount decimal.Decimal
	}{
		{
			name:                  "Standard Plan - Full Retirement Sum at 65",
			retirementSum:         decimal.NewFromInt(198000), // 2024 Full Retirement Sum
			planType:             cpflife.StandardPlan,
			startAge:             65,
			expectedMonthlyPayout: decimal.NewFromFloat(1680), // Approximate payout
			expectedBequestAmount: decimal.NewFromInt(99000),   // 50% of retirement sum
		},
		{
			name:                  "Basic Plan - Higher monthly payout",
			retirementSum:         decimal.NewFromInt(198000),
			planType:             cpflife.BasicPlan,
			startAge:             65,
			expectedMonthlyPayout: decimal.NewFromFloat(1850), // Higher than Standard
			expectedBequestAmount: decimal.NewFromInt(39600),   // 20% of retirement sum
		},
		{
			name:                  "Escalating Plan - Lower initial payout",
			retirementSum:         decimal.NewFromInt(198000),
			planType:             cpflife.EscalatingPlan,
			startAge:             65,
			expectedMonthlyPayout: decimal.NewFromFloat(1450), // Lower initial, grows 2% annually
			expectedBequestAmount: decimal.NewFromInt(99000),   // 50% of retirement sum
		},
		{
			name:                  "Standard Plan - Enhanced Retirement Sum",
			retirementSum:         decimal.NewFromInt(297000), // 1.5x Full Retirement Sum
			planType:             cpflife.StandardPlan,
			startAge:             65,
			expectedMonthlyPayout: decimal.NewFromFloat(2520), // 1.5x the standard payout
			expectedBequestAmount: decimal.NewFromInt(148500), // 50% of enhanced sum
		},
		{
			name:                  "Start at 70 - Higher payout due to delay",
			retirementSum:         decimal.NewFromInt(198000),
			planType:             cpflife.StandardPlan,
			startAge:             70,
			expectedMonthlyPayout: decimal.NewFromFloat(1900), // Higher due to delayed start
			expectedBequestAmount: decimal.NewFromInt(99000),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			input := cpflife.PayoutInput{
				RetirementSum: tc.retirementSum,
				PlanType:     tc.planType,
				StartAge:     tc.startAge,
				Gender:       cpflife.Male, // Use male for consistent testing
			}

			result := calculator.CalculateMonthlyPayout(input)

			payoutTolerance := decimal.NewFromFloat(100) // $100 tolerance
			if result.MonthlyPayout.Sub(tc.expectedMonthlyPayout).Abs().GreaterThan(payoutTolerance) {
				t.Errorf("Expected monthly payout %v, got %v (tolerance: %v)",
					tc.expectedMonthlyPayout, result.MonthlyPayout, payoutTolerance)
			}

			bequestTolerance := decimal.NewFromFloat(5000) // $5000 tolerance
			if result.BequestAmount.Sub(tc.expectedBequestAmount).Abs().GreaterThan(bequestTolerance) {
				t.Errorf("Expected bequest amount %v, got %v (tolerance: %v)",
					tc.expectedBequestAmount, result.BequestAmount, bequestTolerance)
			}
		})
	}
}

// TestCompareAllPlans tests side-by-side comparison of all CPF LIFE plans
func TestCompareAllPlans(t *testing.T) {
	calculator := cpflife.NewCPFLIFECalculator()

	input := cpflife.ComparisonInput{
		RetirementSum: decimal.NewFromInt(198000),
		StartAge:     65,
		Gender:       cpflife.Female, // Females typically get slightly lower payouts
	}

	comparison := calculator.CompareAllPlans(input)

	// Verify all three plans are included
	if len(comparison.Plans) != 3 {
		t.Errorf("Expected 3 plans in comparison, got %d", len(comparison.Plans))
	}

	var standardPlan, basicPlan, escalatingPlan *cpflife.PlanComparison
	for i := range comparison.Plans {
		switch comparison.Plans[i].PlanType {
		case cpflife.StandardPlan:
			standardPlan = &comparison.Plans[i]
		case cpflife.BasicPlan:
			basicPlan = &comparison.Plans[i]
		case cpflife.EscalatingPlan:
			escalatingPlan = &comparison.Plans[i]
		}
	}

	// Verify all plans found
	if standardPlan == nil || basicPlan == nil || escalatingPlan == nil {
		t.Error("Not all plan types found in comparison")
		return
	}

	// Basic plan should have highest initial monthly payout
	if !basicPlan.MonthlyPayout.GreaterThan(standardPlan.MonthlyPayout) {
		t.Errorf("Basic plan payout (%v) should be higher than Standard plan (%v)",
			basicPlan.MonthlyPayout, standardPlan.MonthlyPayout)
	}

	// Escalating plan should have lowest initial payout
	if !escalatingPlan.MonthlyPayout.LessThan(standardPlan.MonthlyPayout) {
		t.Errorf("Escalating plan payout (%v) should be lower than Standard plan (%v)",
			escalatingPlan.MonthlyPayout, standardPlan.MonthlyPayout)
	}

	// Basic plan should have lowest bequest
	if !basicPlan.BequestAmount.LessThan(standardPlan.BequestAmount) {
		t.Errorf("Basic plan bequest (%v) should be lower than Standard plan (%v)",
			basicPlan.BequestAmount, standardPlan.BequestAmount)
	}

	// Verify recommendation logic
	if comparison.RecommendedPlan == "" {
		t.Error("Expected a plan recommendation")
	}
}

// TestCalculateLifetimePayouts tests lifetime payout calculations
func TestCalculateLifetimePayouts(t *testing.T) {
	calculator := cpflife.NewCPFLIFECalculator()

	input := cpflife.LifetimeProjectionInput{
		RetirementSum: decimal.NewFromInt(198000),
		PlanType:     cpflife.StandardPlan,
		StartAge:     65,
		Gender:       cpflife.Male,
		ProjectToAge: 90, // Project to age 90
	}

	projection := calculator.CalculateLifetimePayouts(input)

	// Verify projection length (65 to 90 = 25 years)
	expectedYears := 25
	if len(projection.YearlyPayouts) != expectedYears {
		t.Errorf("Expected %d years of projection, got %d", expectedYears, len(projection.YearlyPayouts))
	}

	// Verify first year
	firstYear := projection.YearlyPayouts[0]
	if firstYear.Age != 65 {
		t.Errorf("Expected first year age 65, got %d", firstYear.Age)
	}

	// Verify total lifetime payouts
	calculatedTotal := decimal.Zero
	for _, yearPayout := range projection.YearlyPayouts {
		calculatedTotal = calculatedTotal.Add(yearPayout.AnnualPayout)
	}

	if !calculatedTotal.Equal(projection.TotalLifetimePayouts) {
		t.Errorf("Total lifetime payouts mismatch: calculated %v, reported %v",
			calculatedTotal, projection.TotalLifetimePayouts)
	}

	// For standard plan, total payouts should exceed retirement sum significantly
	minExpectedRatio := decimal.NewFromFloat(1.5) // At least 1.5x retirement sum
	actualRatio := projection.TotalLifetimePayouts.Div(input.RetirementSum)
	if actualRatio.LessThan(minExpectedRatio) {
		t.Errorf("Total payouts (%v) should be at least 1.5x retirement sum (%v)",
			projection.TotalLifetimePayouts, input.RetirementSum)
	}
}

// TestCalculateEscalatingPayouts tests escalating plan payout growth
func TestCalculateEscalatingPayouts(t *testing.T) {
	calculator := cpflife.NewCPFLIFECalculator()

	input := cpflife.LifetimeProjectionInput{
		RetirementSum: decimal.NewFromInt(198000),
		PlanType:     cpflife.EscalatingPlan,
		StartAge:     65,
		Gender:       cpflife.Male,
		ProjectToAge: 75, // Project 10 years
	}

	projection := calculator.CalculateLifetimePayouts(input)

	// Verify escalation (2% annual growth)
	for i := 1; i < len(projection.YearlyPayouts); i++ {
		currentYear := projection.YearlyPayouts[i]
		previousYear := projection.YearlyPayouts[i-1]

		expectedGrowth := decimal.NewFromFloat(1.02) // 2% growth
		expectedPayout := previousYear.MonthlyPayout.Mul(expectedGrowth).Mul(decimal.NewFromInt(12))

		tolerance := decimal.NewFromFloat(10) // $10 tolerance for rounding
		if currentYear.AnnualPayout.Sub(expectedPayout).Abs().GreaterThan(tolerance) {
			t.Errorf("Year %d: Expected escalated payout %v, got %v",
				currentYear.Age, expectedPayout, currentYear.AnnualPayout)
		}
	}
}

// TestValidatePayoutInput tests input validation
func TestValidatePayoutInput(t *testing.T) {
	calculator := cpflife.NewCPFLIFECalculator()

	testCases := []struct {
		name        string
		input       cpflife.PayoutInput
		expectError bool
		errorMsg    string
	}{
		{
			name: "Valid input",
			input: cpflife.PayoutInput{
				RetirementSum: decimal.NewFromInt(198000),
				PlanType:     cpflife.StandardPlan,
				StartAge:     65,
				Gender:       cpflife.Male,
			},
			expectError: false,
		},
		{
			name: "Below minimum retirement sum",
			input: cpflife.PayoutInput{
				RetirementSum: decimal.NewFromInt(95000), // Below Basic Retirement Sum
				PlanType:     cpflife.StandardPlan,
				StartAge:     65,
				Gender:       cpflife.Male,
			},
			expectError: true,
			errorMsg:    "retirement sum must meet minimum Basic Retirement Sum requirement",
		},
		{
			name: "Invalid start age - too young",
			input: cpflife.PayoutInput{
				RetirementSum: decimal.NewFromInt(198000),
				PlanType:     cpflife.StandardPlan,
				StartAge:     54, // Below 55
				Gender:       cpflife.Male,
			},
			expectError: true,
			errorMsg:    "CPF LIFE payout start age must be between 55 and 70",
		},
		{
			name: "Invalid start age - too old",
			input: cpflife.PayoutInput{
				RetirementSum: decimal.NewFromInt(198000),
				PlanType:     cpflife.StandardPlan,
				StartAge:     71, // Above 70
				Gender:       cpflife.Male,
			},
			expectError: true,
			errorMsg:    "CPF LIFE payout start age must be between 55 and 70",
		},
		{
			name: "Invalid plan type",
			input: cpflife.PayoutInput{
				RetirementSum: decimal.NewFromInt(198000),
				PlanType:     99, // Invalid plan type
				StartAge:     65,
				Gender:       cpflife.Male,
			},
			expectError: true,
			errorMsg:    "invalid CPF LIFE plan type",
		},
		{
			name: "Invalid gender",
			input: cpflife.PayoutInput{
				RetirementSum: decimal.NewFromInt(198000),
				PlanType:     cpflife.StandardPlan,
				StartAge:     65,
				Gender:       99, // Invalid gender
			},
			expectError: true,
			errorMsg:    "invalid gender specification",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := calculator.ValidatePayoutInput(tc.input)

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

// TestRetirementSumRequirements tests retirement sum requirement checks
func TestRetirementSumRequirements(t *testing.T) {
	calculator := cpflife.NewCPFLIFECalculator()

	requirements := calculator.GetRetirementSumRequirements()

	// Verify 2024 retirement sum amounts
	expectedBasic := decimal.NewFromInt(99000)   // Basic Retirement Sum
	expectedFull := decimal.NewFromInt(198000)   // Full Retirement Sum
	expectedEnhanced := decimal.NewFromInt(297000) // Enhanced Retirement Sum (1.5x Full)

	if !requirements.BasicRetirementSum.Equal(expectedBasic) {
		t.Errorf("Expected Basic Retirement Sum %v, got %v", expectedBasic, requirements.BasicRetirementSum)
	}
	if !requirements.FullRetirementSum.Equal(expectedFull) {
		t.Errorf("Expected Full Retirement Sum %v, got %v", expectedFull, requirements.FullRetirementSum)
	}
	if !requirements.EnhancedRetirementSum.Equal(expectedEnhanced) {
		t.Errorf("Expected Enhanced Retirement Sum %v, got %v", expectedEnhanced, requirements.EnhancedRetirementSum)
	}
}

// TestGenderDifferentials tests gender-based payout differences
func TestGenderDifferentials(t *testing.T) {
	calculator := cpflife.NewCPFLIFECalculator()

	baseInput := cpflife.PayoutInput{
		RetirementSum: decimal.NewFromInt(198000),
		PlanType:     cpflife.StandardPlan,
		StartAge:     65,
	}

	// Calculate for male
	maleInput := baseInput
	maleInput.Gender = cpflife.Male
	maleResult := calculator.CalculateMonthlyPayout(maleInput)

	// Calculate for female
	femaleInput := baseInput
	femaleInput.Gender = cpflife.Female
	femaleResult := calculator.CalculateMonthlyPayout(femaleInput)

	// Females typically receive slightly lower payouts due to longer life expectancy
	if !maleResult.MonthlyPayout.GreaterThanOrEqual(femaleResult.MonthlyPayout) {
		t.Errorf("Male payout (%v) should be greater than or equal to female payout (%v)",
			maleResult.MonthlyPayout, femaleResult.MonthlyPayout)
	}

	// Difference should be reasonable (within 10%)
	maxDifference := maleResult.MonthlyPayout.Mul(decimal.NewFromFloat(0.1))
	actualDifference := maleResult.MonthlyPayout.Sub(femaleResult.MonthlyPayout)
	if actualDifference.GreaterThan(maxDifference) {
		t.Errorf("Gender payout difference (%v) seems too large, expected max %v",
			actualDifference, maxDifference)
	}
}

// TestFinancialAccuracy tests precision requirements
func TestFinancialAccuracy(t *testing.T) {
	calculator := cpflife.NewCPFLIFECalculator()

	input := cpflife.PayoutInput{
		RetirementSum: decimal.NewFromFloat(201234.56), // Complex amount
		PlanType:     cpflife.StandardPlan,
		StartAge:     65,
		Gender:       cpflife.Male,
	}

	result := calculator.CalculateMonthlyPayout(input)

	// Verify precision to 2 decimal places
	if result.MonthlyPayout.Round(2).String() != result.MonthlyPayout.String() {
		t.Errorf("Monthly payout not precise to 2 decimal places: %v", result.MonthlyPayout)
	}

	if result.BequestAmount.Round(2).String() != result.BequestAmount.String() {
		t.Errorf("Bequest amount not precise to 2 decimal places: %v", result.BequestAmount)
	}
}

// TestActuarialTables tests that calculations follow actuarial principles
func TestActuarialTables(t *testing.T) {
	calculator := cpflife.NewCPFLIFECalculator()

	// Test that later start ages result in higher monthly payouts
	baseInput := cpflife.PayoutInput{
		RetirementSum: decimal.NewFromInt(198000),
		PlanType:     cpflife.StandardPlan,
		Gender:       cpflife.Male,
	}

	ages := []int{55, 60, 65, 70}
	payouts := make([]decimal.Decimal, len(ages))

	for i, age := range ages {
		input := baseInput
		input.StartAge = age
		result := calculator.CalculateMonthlyPayout(input)
		payouts[i] = result.MonthlyPayout
	}

	// Verify payouts increase with age (actuarially sound)
	for i := 1; i < len(payouts); i++ {
		if !payouts[i].GreaterThan(payouts[i-1]) {
			t.Errorf("Payout at age %d (%v) should be higher than age %d (%v)",
				ages[i], payouts[i], ages[i-1], payouts[i-1])
		}
	}
}

// Benchmark tests for performance requirements
func BenchmarkCalculateMonthlyPayout(b *testing.B) {
	calculator := cpflife.NewCPFLIFECalculator()
	input := cpflife.PayoutInput{
		RetirementSum: decimal.NewFromInt(198000),
		PlanType:     cpflife.StandardPlan,
		StartAge:     65,
		Gender:       cpflife.Male,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		calculator.CalculateMonthlyPayout(input)
	}
}

func BenchmarkCompareAllPlans(b *testing.B) {
	calculator := cpflife.NewCPFLIFECalculator()
	input := cpflife.ComparisonInput{
		RetirementSum: decimal.NewFromInt(198000),
		StartAge:     65,
		Gender:       cpflife.Female,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		calculator.CompareAllPlans(input)
	}
}

func BenchmarkCalculateLifetimePayouts(b *testing.B) {
	calculator := cpflife.NewCPFLIFECalculator()
	input := cpflife.LifetimeProjectionInput{
		RetirementSum: decimal.NewFromInt(198000),
		PlanType:     cpflife.StandardPlan,
		StartAge:     65,
		Gender:       cpflife.Male,
		ProjectToAge: 90,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		calculator.CalculateLifetimePayouts(input)
	}
}