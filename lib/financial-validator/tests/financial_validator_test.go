package financialvalidator_test

import (
	"testing"

	"github.com/shopspring/decimal"
	financialvalidator "financial-validator/src"
)

// TestValidateFinancialAccuracy tests 99.99% precision requirement
func TestValidateFinancialAccuracy(t *testing.T) {
	validator := financialvalidator.NewFinancialValidator()

	testCases := []struct {
		name           string
		calculated     decimal.Decimal
		expected       decimal.Decimal
		toleranceType  financialvalidator.ToleranceType
		shouldPass     bool
	}{
		{
			name:          "Exact match",
			calculated:    decimal.NewFromFloat(1234.56),
			expected:      decimal.NewFromFloat(1234.56),
			toleranceType: financialvalidator.StrictPrecision,
			shouldPass:    true,
		},
		{
			name:          "Within tolerance",
			calculated:    decimal.NewFromFloat(1234.57),
			expected:      decimal.NewFromFloat(1234.56),
			toleranceType: financialvalidator.OneCentTolerance,
			shouldPass:    true,
		},
		{
			name:          "Beyond tolerance",
			calculated:    decimal.NewFromFloat(1234.58),
			expected:      decimal.NewFromFloat(1234.56),
			toleranceType: financialvalidator.OneCentTolerance,
			shouldPass:    false,
		},
		{
			name:          "Large amount precision",
			calculated:    decimal.NewFromFloat(999999.99),
			expected:      decimal.NewFromFloat(999999.99),
			toleranceType: financialvalidator.StrictPrecision,
			shouldPass:    true,
		},
		{
			name:          "Rounding error detection",
			calculated:    decimal.NewFromFloat(123.456789),
			expected:      decimal.NewFromFloat(123.46),
			toleranceType: financialvalidator.RoundingTolerance,
			shouldPass:    false, // Should detect improper rounding
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := validator.ValidateAccuracy(tc.calculated, tc.expected, tc.toleranceType)

			if result.IsValid != tc.shouldPass {
				t.Errorf("Expected validation %v, got %v. Error: %s",
					tc.shouldPass, result.IsValid, result.ErrorMessage)
			}

			if !tc.shouldPass && result.ErrorMessage == "" {
				t.Error("Expected error message for failed validation")
			}
		})
	}
}

// TestValidateCPFCalculations tests CPF-specific calculation validation
func TestValidateCPFCalculations(t *testing.T) {
	validator := financialvalidator.NewFinancialValidator()

	testCases := []struct {
		name         string
		input        financialvalidator.CPFValidationInput
		shouldPass   bool
		expectedErrors int
	}{
		{
			name: "Valid CPF calculations",
			input: financialvalidator.CPFValidationInput{
				MonthlySalary:     decimal.NewFromInt(5000),
				EmployeeContrib:   decimal.NewFromInt(1000),
				EmployerContrib:   decimal.NewFromInt(850),
				OAContribution:    decimal.NewFromInt(925),
				SAContribution:    decimal.NewFromInt(462),
				MAContribution:    decimal.NewFromInt(463),
				Age:              30,
			},
			shouldPass:     true,
			expectedErrors: 0,
		},
		{
			name: "Contribution rate mismatch",
			input: financialvalidator.CPFValidationInput{
				MonthlySalary:     decimal.NewFromInt(5000),
				EmployeeContrib:   decimal.NewFromInt(900), // Should be 1000 (20%)
				EmployerContrib:   decimal.NewFromInt(850),
				Age:              30,
			},
			shouldPass:     false,
			expectedErrors: 1,
		},
		{
			name: "Account allocation error",
			input: financialvalidator.CPFValidationInput{
				MonthlySalary:     decimal.NewFromInt(5000),
				EmployeeContrib:   decimal.NewFromInt(1000),
				EmployerContrib:   decimal.NewFromInt(850),
				OAContribution:    decimal.NewFromInt(1000), // Wrong allocation
				SAContribution:    decimal.NewFromInt(500),  // Wrong allocation
				MAContribution:    decimal.NewFromInt(350),  // Wrong allocation
				Age:              30,
			},
			shouldPass:     false,
			expectedErrors: 1,
		},
		{
			name: "Age-based rate validation",
			input: financialvalidator.CPFValidationInput{
				MonthlySalary:     decimal.NewFromInt(5000),
				EmployeeContrib:   decimal.NewFromInt(1000), // 20% for age 55+ is wrong
				EmployerContrib:   decimal.NewFromInt(850),  // Should be lower
				Age:              55,
			},
			shouldPass:     false,
			expectedErrors: 1,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := validator.ValidateCPFCalculations(tc.input)

			if result.IsValid != tc.shouldPass {
				t.Errorf("Expected validation %v, got %v", tc.shouldPass, result.IsValid)
			}

			if len(result.ValidationErrors) != tc.expectedErrors {
				t.Errorf("Expected %d errors, got %d: %v",
					tc.expectedErrors, len(result.ValidationErrors), result.ValidationErrors)
			}
		})
	}
}

// TestValidateTaxCalculations tests tax calculation validation
func TestValidateTaxCalculations(t *testing.T) {
	validator := financialvalidator.NewFinancialValidator()

	testCases := []struct {
		name       string
		input      financialvalidator.TaxValidationInput
		shouldPass bool
	}{
		{
			name: "Valid tax calculation",
			input: financialvalidator.TaxValidationInput{
				GrossIncome:    decimal.NewFromInt(80000),
				TaxableIncome:  decimal.NewFromInt(67000), // After reliefs
				CalculatedTax:  decimal.NewFromFloat(2900), // Correct progressive tax
				EffectiveRate:  decimal.NewFromFloat(0.0363), // 2900/80000
				MarginalRate:   decimal.NewFromFloat(0.07),   // 7% bracket
			},
			shouldPass: true,
		},
		{
			name: "Wrong progressive calculation",
			input: financialvalidator.TaxValidationInput{
				GrossIncome:    decimal.NewFromInt(80000),
				TaxableIncome:  decimal.NewFromInt(67000),
				CalculatedTax:  decimal.NewFromFloat(4690), // Wrong - flat rate applied
				EffectiveRate:  decimal.NewFromFloat(0.07),  // Wrong effective rate
			},
			shouldPass: false,
		},
		{
			name: "Effective rate mismatch",
			input: financialvalidator.TaxValidationInput{
				GrossIncome:    decimal.NewFromInt(50000),
				CalculatedTax:  decimal.NewFromFloat(550),
				EffectiveRate:  decimal.NewFromFloat(0.02), // Should be 0.011 (550/50000)
			},
			shouldPass: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := validator.ValidateTaxCalculations(tc.input)

			if result.IsValid != tc.shouldPass {
				t.Errorf("Expected validation %v, got %v. Errors: %v",
					tc.shouldPass, result.IsValid, result.ValidationErrors)
			}
		})
	}
}

// TestValidateHDBCalculations tests HDB affordability validation
func TestValidateHDBCalculations(t *testing.T) {
	validator := financialvalidator.NewFinancialValidator()

	testCases := []struct {
		name       string
		input      financialvalidator.HDBValidationInput
		shouldPass bool
	}{
		{
			name: "Valid HDB calculation",
			input: financialvalidator.HDBValidationInput{
				PropertyPrice:    decimal.NewFromInt(500000),
				MonthlyIncome:    decimal.NewFromInt(8000),
				MonthlyPayment:   decimal.NewFromInt(1800),
				MSRRatio:        decimal.NewFromFloat(0.225), // 1800/8000
				TDSRRatio:       decimal.NewFromFloat(0.225),
				LoanAmount:      decimal.NewFromInt(400000), // 80% LTV
				InterestRate:    decimal.NewFromFloat(0.026),
				LoanTenure:      25,
			},
			shouldPass: true,
		},
		{
			name: "MSR violation",
			input: financialvalidator.HDBValidationInput{
				PropertyPrice:    decimal.NewFromInt(600000),
				MonthlyIncome:    decimal.NewFromInt(6000),
				MonthlyPayment:   decimal.NewFromInt(2000),
				MSRRatio:        decimal.NewFromFloat(0.333), // Over 30% limit
			},
			shouldPass: false,
		},
		{
			name: "Payment calculation error",
			input: financialvalidator.HDBValidationInput{
				LoanAmount:      decimal.NewFromInt(400000),
				InterestRate:    decimal.NewFromFloat(0.026),
				LoanTenure:      25,
				MonthlyPayment:  decimal.NewFromInt(1500), // Wrong calculation
			},
			shouldPass: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := validator.ValidateHDBCalculations(tc.input)

			if result.IsValid != tc.shouldPass {
				t.Errorf("Expected validation %v, got %v. Errors: %v",
					tc.shouldPass, result.IsValid, result.ValidationErrors)
			}
		})
	}
}

// TestValidateScenarioProjections tests scenario projection validation
func TestValidateScenarioProjections(t *testing.T) {
	validator := financialvalidator.NewFinancialValidator()

	projection := financialvalidator.ScenarioProjection{
		StartingAge:      30,
		RetirementAge:    65,
		InitialSalary:    decimal.NewFromInt(60000),
		SalaryGrowthRate: decimal.NewFromFloat(0.03),
		YearlyProjections: []financialvalidator.YearlyProjection{
			{
				Age:           31,
				AnnualSalary:  decimal.NewFromFloat(61800), // 60000 * 1.03
				CPFBalance:    decimal.NewFromInt(25000),
				NetWorth:      decimal.NewFromInt(30000),
			},
			{
				Age:           32,
				AnnualSalary:  decimal.NewFromFloat(63654), // 61800 * 1.03
				CPFBalance:    decimal.NewFromInt(50000),
				NetWorth:      decimal.NewFromInt(65000),
			},
		},
	}

	result := validator.ValidateScenarioProjections(projection)

	if !result.IsValid {
		t.Errorf("Expected valid projection, got errors: %v", result.ValidationErrors)
	}

	// Test with invalid growth
	invalidProjection := projection
	invalidProjection.YearlyProjections[1].AnnualSalary = decimal.NewFromFloat(70000) // Wrong growth

	invalidResult := validator.ValidateScenarioProjections(invalidProjection)
	if invalidResult.IsValid {
		t.Error("Expected invalid projection due to salary growth error")
	}
}

// TestDetectCalculationAnomalies tests anomaly detection
func TestDetectCalculationAnomalies(t *testing.T) {
	validator := financialvalidator.NewFinancialValidator()

	testCases := []struct {
		name               string
		calculationResults []financialvalidator.CalculationResult
		expectedAnomalies  int
	}{
		{
			name: "Normal calculations",
			calculationResults: []financialvalidator.CalculationResult{
				{
					InputValue:     decimal.NewFromInt(5000),
					CalculatedValue: decimal.NewFromInt(1000),
					CalculationType: "CPFContribution",
				},
				{
					InputValue:     decimal.NewFromInt(6000),
					CalculatedValue: decimal.NewFromInt(1200),
					CalculationType: "CPFContribution",
				},
			},
			expectedAnomalies: 0,
		},
		{
			name: "Anomalous calculation",
			calculationResults: []financialvalidator.CalculationResult{
				{
					InputValue:     decimal.NewFromInt(5000),
					CalculatedValue: decimal.NewFromInt(1000),
					CalculationType: "CPFContribution",
				},
				{
					InputValue:     decimal.NewFromInt(5000),
					CalculatedValue: decimal.NewFromInt(2000), // Should be same as above
					CalculationType: "CPFContribution",
				},
			},
			expectedAnomalies: 1,
		},
		{
			name: "Extreme outlier",
			calculationResults: []financialvalidator.CalculationResult{
				{
					InputValue:     decimal.NewFromInt(5000),
					CalculatedValue: decimal.NewFromInt(1000000), // Clearly wrong
					CalculationType: "CPFContribution",
				},
			},
			expectedAnomalies: 1,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			anomalies := validator.DetectCalculationAnomalies(tc.calculationResults)

			if len(anomalies) != tc.expectedAnomalies {
				t.Errorf("Expected %d anomalies, got %d: %v",
					tc.expectedAnomalies, len(anomalies), anomalies)
			}
		})
	}
}

// TestValidateRegulatoryCompliance tests regulatory compliance validation
func TestValidateRegulatoryCompliance(t *testing.T) {
	validator := financialvalidator.NewFinancialValidator()

	complianceInput := financialvalidator.ComplianceValidationInput{
		Country:         "Singapore",
		CalculationType: "CPF",
		Parameters: map[string]decimal.Decimal{
			"employee_rate":     decimal.NewFromFloat(0.20),
			"employer_rate":     decimal.NewFromFloat(0.17),
			"salary_ceiling":    decimal.NewFromInt(6000),
			"minimum_wage":      decimal.NewFromInt(1400),
		},
		CalculationDate: "2024-01-01",
	}

	result := validator.ValidateRegulatoryCompliance(complianceInput)

	if !result.IsCompliant {
		t.Errorf("Expected compliant calculation, got errors: %v", result.ComplianceErrors)
	}

	// Test with outdated rates
	outdatedInput := complianceInput
	outdatedInput.Parameters["employee_rate"] = decimal.NewFromFloat(0.15) // Old rate

	outdatedResult := validator.ValidateRegulatoryCompliance(outdatedInput)
	if outdatedResult.IsCompliant {
		t.Error("Expected non-compliant result for outdated rates")
	}
}

// TestCrossCalculationValidation tests validation across multiple calculations
func TestCrossCalculationValidation(t *testing.T) {
	validator := financialvalidator.NewFinancialValidator()

	crossValidation := financialvalidator.CrossValidationInput{
		CPFCalculation: financialvalidator.CPFValidationInput{
			MonthlySalary:     decimal.NewFromInt(5000),
			EmployeeContrib:   decimal.NewFromInt(1000),
			EmployerContrib:   decimal.NewFromInt(850),
		},
		TaxCalculation: financialvalidator.TaxValidationInput{
			GrossIncome:       decimal.NewFromInt(60000), // Should match 5000*12
			CalculatedTax:     decimal.NewFromFloat(550),
		},
		HDBCalculation: financialvalidator.HDBValidationInput{
			MonthlyIncome:     decimal.NewFromInt(5000), // Should match CPF salary
			MSRRatio:         decimal.NewFromFloat(0.25),
		},
	}

	result := validator.ValidateCrossCalculations(crossValidation)

	if !result.IsValid {
		t.Errorf("Expected valid cross-calculation, got errors: %v", result.ValidationErrors)
	}

	// Test with inconsistent data
	inconsistentInput := crossValidation
	inconsistentInput.TaxCalculation.GrossIncome = decimal.NewFromInt(70000) // Doesn't match CPF

	inconsistentResult := validator.ValidateCrossCalculations(inconsistentInput)
	if inconsistentResult.IsValid {
		t.Error("Expected invalid result for inconsistent income data")
	}
}

// TestPerformanceValidation tests calculation performance requirements
func TestPerformanceValidation(t *testing.T) {
	validator := financialvalidator.NewFinancialValidator()

	// Test large dataset validation performance
	largeDataset := make([]financialvalidator.CalculationResult, 10000)
	for i := 0; i < 10000; i++ {
		largeDataset[i] = financialvalidator.CalculationResult{
			InputValue:     decimal.NewFromInt(int64(5000 + i)),
			CalculatedValue: decimal.NewFromInt(int64(1000 + i/5)),
			CalculationType: "CPFContribution",
		}
	}

	// Validation should complete quickly
	anomalies := validator.DetectCalculationAnomalies(largeDataset)

	// Should find some anomalies in the pattern but process efficiently
	if len(anomalies) > 1000 {
		t.Errorf("Too many anomalies detected: %d", len(anomalies))
	}
}

// Benchmark tests for performance requirements
func BenchmarkValidateFinancialAccuracy(b *testing.B) {
	validator := financialvalidator.NewFinancialValidator()
	calculated := decimal.NewFromFloat(1234.56)
	expected := decimal.NewFromFloat(1234.57)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		validator.ValidateAccuracy(calculated, expected, financialvalidator.OneCentTolerance)
	}
}

func BenchmarkValidateCPFCalculations(b *testing.B) {
	validator := financialvalidator.NewFinancialValidator()
	input := financialvalidator.CPFValidationInput{
		MonthlySalary:     decimal.NewFromInt(5000),
		EmployeeContrib:   decimal.NewFromInt(1000),
		EmployerContrib:   decimal.NewFromInt(850),
		OAContribution:    decimal.NewFromInt(925),
		SAContribution:    decimal.NewFromInt(462),
		MAContribution:    decimal.NewFromInt(463),
		Age:              30,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		validator.ValidateCPFCalculations(input)
	}
}

func BenchmarkDetectCalculationAnomalies(b *testing.B) {
	validator := financialvalidator.NewFinancialValidator()

	// Create test dataset
	results := make([]financialvalidator.CalculationResult, 1000)
	for i := 0; i < 1000; i++ {
		results[i] = financialvalidator.CalculationResult{
			InputValue:     decimal.NewFromInt(int64(5000 + i)),
			CalculatedValue: decimal.NewFromInt(int64(1000 + i/5)),
			CalculationType: "CPFContribution",
		}
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		validator.DetectCalculationAnomalies(results)
	}
}