package cpfcalculator_test

import (
	"testing"

	"github.com/shopspring/decimal"
	cpfcalculator "cpf-calculator/src"
)

// TestGetContributionRates tests CPF contribution rates for different age groups
func TestGetContributionRates(t *testing.T) {
	calculator := cpfcalculator.NewCPFCalculator()

	testCases := []struct {
		name           string
		age            int
		expectedEmpRate decimal.Decimal
		expectedEmprRate decimal.Decimal
		expectedTotal   decimal.Decimal
	}{
		{
			name:            "Age 25 - Full rates",
			age:             25,
			expectedEmpRate: decimal.NewFromFloat(0.20),  // 20%
			expectedEmprRate: decimal.NewFromFloat(0.17), // 17%
			expectedTotal:   decimal.NewFromFloat(0.37),  // 37%
		},
		{
			name:            "Age 35 - Full rates",
			age:             35,
			expectedEmpRate: decimal.NewFromFloat(0.20),  // 20%
			expectedEmprRate: decimal.NewFromFloat(0.17), // 17%
			expectedTotal:   decimal.NewFromFloat(0.37),  // 37%
		},
		{
			name:            "Age 50 - Reduced rates start",
			age:             50,
			expectedEmpRate: decimal.NewFromFloat(0.20),  // 20%
			expectedEmprRate: decimal.NewFromFloat(0.15), // 15%
			expectedTotal:   decimal.NewFromFloat(0.35),  // 35%
		},
		{
			name:            "Age 55 - Further reduced",
			age:             55,
			expectedEmpRate: decimal.NewFromFloat(0.20),  // 20%
			expectedEmprRate: decimal.NewFromFloat(0.13), // 13%
			expectedTotal:   decimal.NewFromFloat(0.33),  // 33%
		},
		{
			name:            "Age 60 - Lower rates",
			age:             60,
			expectedEmpRate: decimal.NewFromFloat(0.20),  // 20%
			expectedEmprRate: decimal.NewFromFloat(0.09), // 9%
			expectedTotal:   decimal.NewFromFloat(0.29),  // 29%
		},
		{
			name:            "Age 65 - Minimal rates",
			age:             65,
			expectedEmpRate: decimal.NewFromFloat(0.05),  // 5%
			expectedEmprRate: decimal.NewFromFloat(0.075), // 7.5%
			expectedTotal:   decimal.NewFromFloat(0.125), // 12.5%
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			rates := calculator.GetContributionRates(tc.age)

			if !rates.Employee.Equal(tc.expectedEmpRate) {
				t.Errorf("Expected employee rate %v, got %v", tc.expectedEmpRate, rates.Employee)
			}
			if !rates.Employer.Equal(tc.expectedEmprRate) {
				t.Errorf("Expected employer rate %v, got %v", tc.expectedEmprRate, rates.Employer)
			}
			if !rates.Total.Equal(tc.expectedTotal) {
				t.Errorf("Expected total rate %v, got %v", tc.expectedTotal, rates.Total)
			}
		})
	}
}

// TestGetInterestRates tests CPF interest rates for all account types
func TestGetInterestRates(t *testing.T) {
	calculator := cpfcalculator.NewCPFCalculator()

	rates := calculator.GetInterestRates()

	expectedOA := decimal.NewFromFloat(0.025) // 2.5%
	expectedSA := decimal.NewFromFloat(0.04)  // 4.0%
	expectedMA := decimal.NewFromFloat(0.04)  // 4.0%

	if !rates.OA.Equal(expectedOA) {
		t.Errorf("Expected OA interest rate %v, got %v", expectedOA, rates.OA)
	}
	if !rates.SA.Equal(expectedSA) {
		t.Errorf("Expected SA interest rate %v, got %v", expectedSA, rates.SA)
	}
	if !rates.MA.Equal(expectedMA) {
		t.Errorf("Expected MA interest rate %v, got %v", expectedMA, rates.MA)
	}
}

// TestCalculateMonthlyContribution tests monthly CPF contribution calculations
func TestCalculateMonthlyContribution(t *testing.T) {
	calculator := cpfcalculator.NewCPFCalculator()

	testCases := []struct {
		name           string
		salary         decimal.Decimal
		age            int
		expectedOA     decimal.Decimal
		expectedSA     decimal.Decimal
		expectedMA     decimal.Decimal
	}{
		{
			name:       "Salary $3000, Age 30",
			salary:     decimal.NewFromInt(3000),
			age:        30,
			expectedOA: decimal.NewFromFloat(740),   // $740 to OA
			expectedSA: decimal.NewFromFloat(370),   // $370 to SA
			expectedMA: decimal.NewFromFloat(260),   // $260 to MA
		},
		{
			name:       "Salary $5000, Age 25",
			salary:     decimal.NewFromInt(5000),
			age:        25,
			expectedOA: decimal.NewFromFloat(1233.33), // Calculated based on allocation
			expectedSA: decimal.NewFromFloat(616.67),
			expectedMA: decimal.NewFromFloat(433.33),
		},
		{
			name:       "Salary $6000, Age 40 - At contribution ceiling",
			salary:     decimal.NewFromInt(6000),
			age:        40,
			expectedOA: decimal.NewFromFloat(1480),  // Capped at $6000 ceiling
			expectedSA: decimal.NewFromFloat(740),
			expectedMA: decimal.NewFromFloat(520),
		},
		{
			name:       "Salary $8000, Age 35 - Above ceiling",
			salary:     decimal.NewFromInt(8000),
			age:        35,
			expectedOA: decimal.NewFromFloat(1480),  // Still capped at $6000 ceiling
			expectedSA: decimal.NewFromFloat(740),
			expectedMA: decimal.NewFromFloat(520),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			oa, sa, ma := calculator.CalculateMonthlyContribution(tc.salary, tc.age)

			if !oa.Equal(tc.expectedOA) {
				t.Errorf("Expected OA contribution %v, got %v", tc.expectedOA, oa)
			}
			if !sa.Equal(tc.expectedSA) {
				t.Errorf("Expected SA contribution %v, got %v", tc.expectedSA, sa)
			}
			if !ma.Equal(tc.expectedMA) {
				t.Errorf("Expected MA contribution %v, got %v", tc.expectedMA, ma)
			}
		})
	}
}

// TestCalculateInterest tests interest calculations for each account type
func TestCalculateInterest(t *testing.T) {
	calculator := cpfcalculator.NewCPFCalculator()

	testCases := []struct {
		name            string
		balance         decimal.Decimal
		accountType     cpfcalculator.AccountType
		expectedInterest decimal.Decimal
	}{
		{
			name:            "OA Balance $50000",
			balance:         decimal.NewFromInt(50000),
			accountType:     cpfcalculator.OrdinaryAccount,
			expectedInterest: decimal.NewFromFloat(104.17), // $50000 * 2.5% / 12
		},
		{
			name:            "SA Balance $30000",
			balance:         decimal.NewFromInt(30000),
			accountType:     cpfcalculator.SpecialAccount,
			expectedInterest: decimal.NewFromFloat(100.00), // $30000 * 4% / 12
		},
		{
			name:            "MA Balance $15000",
			balance:         decimal.NewFromInt(15000),
			accountType:     cpfcalculator.MedisaveAccount,
			expectedInterest: decimal.NewFromFloat(50.00), // $15000 * 4% / 12
		},
		{
			name:            "Zero balance",
			balance:         decimal.Zero,
			accountType:     cpfcalculator.OrdinaryAccount,
			expectedInterest: decimal.Zero,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			interest := calculator.CalculateInterest(tc.balance, tc.accountType)

			if !interest.Equal(tc.expectedInterest) {
				t.Errorf("Expected interest %v, got %v", tc.expectedInterest, interest)
			}
		})
	}
}

// TestProjectCPFBalance tests CPF balance projections over time
func TestProjectCPFBalance(t *testing.T) {
	calculator := cpfcalculator.NewCPFCalculator()

	input := cpfcalculator.CPFCalculationInput{
		Age:              30,
		MonthlySalary:    decimal.NewFromInt(5000),
		CurrentOABalance: decimal.NewFromInt(50000),
		CurrentSABalance: decimal.NewFromInt(30000),
		CurrentMABalance: decimal.NewFromInt(15000),
		YearsToProject:   5,
		SalaryGrowthRate: decimal.NewFromFloat(0.03), // 3% annual growth
		VoluntaryTopUpOA: decimal.Zero,
		VoluntaryTopUpSA: decimal.Zero,
	}

	results := calculator.ProjectCPFBalance(input)

	// Test projection length
	if len(results) != 5 {
		t.Errorf("Expected 5 years of projection, got %d", len(results))
	}

	// Test first year
	firstYear := results[0]
	if firstYear.Year != 1 {
		t.Errorf("Expected first year to be 1, got %d", firstYear.Year)
	}
	if firstYear.Age != 31 {
		t.Errorf("Expected age 31 in first year, got %d", firstYear.Age)
	}

	// Test that balances increase over time
	for i := 1; i < len(results); i++ {
		prev := results[i-1]
		curr := results[i]

		if curr.TotalBalance.LessThanOrEqual(prev.TotalBalance) {
			t.Errorf("Expected total balance to increase from year %d to %d", prev.Year, curr.Year)
		}
	}

	// Test salary growth
	expectedSecondYearSalary := decimal.NewFromFloat(5150) // $5000 * 1.03
	if !results[1].AnnualSalary.Equal(expectedSecondYearSalary.Mul(decimal.NewFromInt(12))) {
		t.Errorf("Expected second year annual salary %v, got %v",
			expectedSecondYearSalary.Mul(decimal.NewFromInt(12)), results[1].AnnualSalary)
	}
}

// TestValidateInput tests input validation
func TestValidateInput(t *testing.T) {
	calculator := cpfcalculator.NewCPFCalculator()

	testCases := []struct {
		name        string
		input       cpfcalculator.CPFCalculationInput
		expectError bool
		errorMsg    string
	}{
		{
			name: "Valid input",
			input: cpfcalculator.CPFCalculationInput{
				Age:              30,
				MonthlySalary:    decimal.NewFromInt(5000),
				CurrentOABalance: decimal.NewFromInt(50000),
				CurrentSABalance: decimal.NewFromInt(30000),
				CurrentMABalance: decimal.NewFromInt(15000),
				YearsToProject:   10,
				SalaryGrowthRate: decimal.NewFromFloat(0.03),
			},
			expectError: false,
		},
		{
			name: "Invalid age - too young",
			input: cpfcalculator.CPFCalculationInput{
				Age:           17,
				MonthlySalary: decimal.NewFromInt(3000),
			},
			expectError: true,
			errorMsg:    "age must be between 18 and 67",
		},
		{
			name: "Invalid age - too old",
			input: cpfcalculator.CPFCalculationInput{
				Age:           68,
				MonthlySalary: decimal.NewFromInt(3000),
			},
			expectError: true,
			errorMsg:    "age must be between 18 and 67",
		},
		{
			name: "Negative salary",
			input: cpfcalculator.CPFCalculationInput{
				Age:           30,
				MonthlySalary: decimal.NewFromInt(-1000),
			},
			expectError: true,
			errorMsg:    "monthly salary must be positive",
		},
		{
			name: "Negative balance",
			input: cpfcalculator.CPFCalculationInput{
				Age:              30,
				MonthlySalary:    decimal.NewFromInt(5000),
				CurrentOABalance: decimal.NewFromInt(-1000),
			},
			expectError: true,
			errorMsg:    "account balances must be non-negative",
		},
		{
			name: "Invalid projection years",
			input: cpfcalculator.CPFCalculationInput{
				Age:            30,
				MonthlySalary:  decimal.NewFromInt(5000),
				YearsToProject: 0,
			},
			expectError: true,
			errorMsg:    "years to project must be between 1 and 50",
		},
		{
			name: "Invalid growth rate - too high",
			input: cpfcalculator.CPFCalculationInput{
				Age:              30,
				MonthlySalary:    decimal.NewFromInt(5000),
				YearsToProject:   10,
				SalaryGrowthRate: decimal.NewFromFloat(0.60), // 60%
			},
			expectError: true,
			errorMsg:    "salary growth rate must be between -10% and 50%",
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

// TestFinancialAccuracy tests 99.99% calculation precision requirement
func TestFinancialAccuracy(t *testing.T) {
	calculator := cpfcalculator.NewCPFCalculator()

	// Test precision with complex calculations
	salary := decimal.NewFromFloat(4567.89)
	age := 33

	oa, sa, ma := calculator.CalculateMonthlyContribution(salary, age)
	total := oa.Add(sa).Add(ma)

	// Verify precision to 2 decimal places (Singapore currency standard)
	if oa.Round(2).String() != oa.String() {
		t.Errorf("OA contribution not precise to 2 decimal places: %v", oa)
	}
	if sa.Round(2).String() != sa.String() {
		t.Errorf("SA contribution not precise to 2 decimal places: %v", sa)
	}
	if ma.Round(2).String() != ma.String() {
		t.Errorf("MA contribution not precise to 2 decimal places: %v", ma)
	}

	// Test that contributions add up correctly (no rounding errors)
	expectedTotal := salary.Mul(decimal.NewFromFloat(0.37)) // 37% total contribution
	tolerance := decimal.NewFromFloat(0.01) // 1 cent tolerance

	if total.Sub(expectedTotal).Abs().GreaterThan(tolerance) {
		t.Errorf("Total contributions %v differ from expected %v by more than tolerance",
			total, expectedTotal)
	}
}

// Benchmark tests for performance requirements (<200ms)
func BenchmarkCalculateMonthlyContribution(b *testing.B) {
	calculator := cpfcalculator.NewCPFCalculator()
	salary := decimal.NewFromInt(5000)
	age := 30

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		calculator.CalculateMonthlyContribution(salary, age)
	}
}

func BenchmarkProjectCPFBalance(b *testing.B) {
	calculator := cpfcalculator.NewCPFCalculator()
	input := cpfcalculator.CPFCalculationInput{
		Age:              30,
		MonthlySalary:    decimal.NewFromInt(5000),
		CurrentOABalance: decimal.NewFromInt(50000),
		CurrentSABalance: decimal.NewFromInt(30000),
		CurrentMABalance: decimal.NewFromInt(15000),
		YearsToProject:   25,
		SalaryGrowthRate: decimal.NewFromFloat(0.03),
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		calculator.ProjectCPFBalance(input)
	}
}