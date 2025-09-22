package scenarioprojector_test

import (
	"testing"

	"github.com/shopspring/decimal"
	scenarioprojector "scenario-projector/src"
)

// TestCreateScenario tests scenario creation and validation
func TestCreateScenario(t *testing.T) {
	projector := scenarioprojector.NewScenarioProjector()

	scenario := scenarioprojector.Scenario{
		Name:             "Conservative Retirement",
		Description:      "Conservative growth assumptions for retirement planning",
		CurrentAge:       30,
		RetirementAge:    65,
		CurrentIncome:    decimal.NewFromInt(60000),
		SalaryGrowthRate: decimal.NewFromFloat(0.02), // 2%
		InflationRate:    decimal.NewFromFloat(0.02), // 2%
		InvestmentReturn: decimal.NewFromFloat(0.05), // 5%
		MonteCarloRuns:   1000,
	}

	result := projector.CreateScenario(scenario)

	if result.ScenarioID == "" {
		t.Error("Expected scenario ID to be generated")
	}
	if !result.IsValid {
		t.Error("Expected valid scenario")
	}
	if len(result.ValidationErrors) > 0 {
		t.Errorf("Unexpected validation errors: %v", result.ValidationErrors)
	}
}

// TestProjectMultipleScenarios tests projecting multiple scenarios
func TestProjectMultipleScenarios(t *testing.T) {
	projector := scenarioprojector.NewScenarioProjector()

	scenarios := []scenarioprojector.Scenario{
		{
			Name:             "Conservative",
			CurrentAge:       30,
			RetirementAge:    65,
			CurrentIncome:    decimal.NewFromInt(60000),
			SalaryGrowthRate: decimal.NewFromFloat(0.02),
			InvestmentReturn: decimal.NewFromFloat(0.04),
		},
		{
			Name:             "Moderate",
			CurrentAge:       30,
			RetirementAge:    65,
			CurrentIncome:    decimal.NewFromInt(60000),
			SalaryGrowthRate: decimal.NewFromFloat(0.03),
			InvestmentReturn: decimal.NewFromFloat(0.06),
		},
		{
			Name:             "Aggressive",
			CurrentAge:       30,
			RetirementAge:    65,
			CurrentIncome:    decimal.NewFromInt(60000),
			SalaryGrowthRate: decimal.NewFromFloat(0.04),
			InvestmentReturn: decimal.NewFromFloat(0.08),
		},
	}

	comparison := projector.ProjectMultipleScenarios(scenarios)

	if len(comparison.ScenarioResults) != 3 {
		t.Errorf("Expected 3 scenario results, got %d", len(comparison.ScenarioResults))
	}

	// Verify aggressive scenario has highest projected values
	conservative := comparison.ScenarioResults[0]
	aggressive := comparison.ScenarioResults[2]

	if !aggressive.FinalNetWorth.GreaterThan(conservative.FinalNetWorth) {
		t.Errorf("Aggressive scenario final net worth (%v) should exceed conservative (%v)",
			aggressive.FinalNetWorth, conservative.FinalNetWorth)
	}
}

// TestMonteCarloSimulation tests Monte Carlo analysis
func TestMonteCarloSimulation(t *testing.T) {
	projector := scenarioprojector.NewScenarioProjector()

	scenario := scenarioprojector.Scenario{
		Name:               "Monte Carlo Test",
		CurrentAge:         35,
		RetirementAge:      65,
		CurrentIncome:      decimal.NewFromInt(80000),
		SalaryGrowthRate:   decimal.NewFromFloat(0.03),
		InvestmentReturn:   decimal.NewFromFloat(0.07),
		ReturnVolatility:   decimal.NewFromFloat(0.15), // 15% volatility
		MonteCarloRuns:     500,
		ConfidenceInterval: decimal.NewFromFloat(0.90), // 90% confidence
	}

	result := projector.RunMonteCarloSimulation(scenario)

	// Verify simulation results
	if result.TotalRuns != 500 {
		t.Errorf("Expected 500 runs, got %d", result.TotalRuns)
	}

	if result.SuccessRate.LessThan(decimal.Zero) || result.SuccessRate.GreaterThan(decimal.NewFromInt(1)) {
		t.Errorf("Success rate %v should be between 0 and 1", result.SuccessRate)
	}

	// Verify percentile ordering
	if !result.Percentile90.GreaterThan(result.Percentile50) {
		t.Errorf("90th percentile (%v) should exceed median (%v)",
			result.Percentile90, result.Percentile50)
	}
	if !result.Percentile50.GreaterThan(result.Percentile10) {
		t.Errorf("Median (%v) should exceed 10th percentile (%v)",
			result.Percentile50, result.Percentile10)
	}
}

// TestRetirementReadinessAnalysis tests retirement readiness calculations
func TestRetirementReadinessAnalysis(t *testing.T) {
	projector := scenarioprojector.NewScenarioProjector()

	input := scenarioprojector.RetirementAnalysisInput{
		CurrentAge:             35,
		RetirementAge:          65,
		CurrentIncome:          decimal.NewFromInt(80000),
		DesiredReplacementRate: decimal.NewFromFloat(0.80), // 80% of current income
		CurrentSavings:         decimal.NewFromInt(100000),
		MonthlySavingsRate:     decimal.NewFromFloat(0.15), // 15% savings rate
		ExpectedReturn:         decimal.NewFromFloat(0.07),
		InflationRate:         decimal.NewFromFloat(0.025),
	}

	analysis := projector.AnalyzeRetirementReadiness(input)

	// Verify readiness assessment
	if analysis.IsOnTrack && analysis.ProjectedShortfall.GreaterThan(decimal.Zero) {
		t.Error("Cannot be on track with positive shortfall")
	}

	// Verify recommendations are provided
	if len(analysis.Recommendations) == 0 {
		t.Error("Expected retirement recommendations")
	}

	// Verify required savings calculation
	if analysis.RequiredMonthlySavings.LessThan(decimal.Zero) {
		t.Errorf("Required monthly savings cannot be negative: %v", analysis.RequiredMonthlySavings)
	}
}

// TestScenarioComparison tests side-by-side scenario comparison
func TestScenarioComparison(t *testing.T) {
	projector := scenarioprojector.NewScenarioProjector()

	scenarios := map[string]scenarioprojector.Scenario{
		"Early Retirement": {
			Name:          "Early Retirement",
			CurrentAge:    30,
			RetirementAge: 55,
			CurrentIncome: decimal.NewFromInt(100000),
		},
		"Normal Retirement": {
			Name:          "Normal Retirement",
			CurrentAge:    30,
			RetirementAge: 65,
			CurrentIncome: decimal.NewFromInt(100000),
		},
	}

	comparison := projector.CompareScenarios(scenarios)

	// Verify comparison structure
	if len(comparison.Scenarios) != 2 {
		t.Errorf("Expected 2 scenarios in comparison, got %d", len(comparison.Scenarios))
	}

	// Find scenarios
	var earlyRetirement, normalRetirement *scenarioprojector.ScenarioComparison
	for name, result := range comparison.Scenarios {
		if name == "Early Retirement" {
			earlyRetirement = &result
		} else if name == "Normal Retirement" {
			normalRetirement = &result
		}
	}

	if earlyRetirement == nil || normalRetirement == nil {
		t.Fatal("Could not find both scenarios in comparison")
	}

	// Normal retirement should have higher accumulation due to more years
	if !normalRetirement.AccumulatedWealth.GreaterThan(earlyRetirement.AccumulatedWealth) {
		t.Errorf("Normal retirement wealth (%v) should exceed early retirement (%v)",
			normalRetirement.AccumulatedWealth, earlyRetirement.AccumulatedWealth)
	}
}

// TestLifeEventImpact tests major life event impact analysis
func TestLifeEventImpact(t *testing.T) {
	projector := scenarioprojector.NewScenarioProjector()

	baseScenario := scenarioprojector.Scenario{
		Name:          "Base Case",
		CurrentAge:    28,
		RetirementAge: 65,
		CurrentIncome: decimal.NewFromInt(70000),
	}

	lifeEvents := []scenarioprojector.LifeEvent{
		{
			EventType:   scenarioprojector.Marriage,
			Age:         30,
			Impact:      scenarioprojector.IncomeIncrease,
			Amount:      decimal.NewFromInt(20000), // Partner's income
			Description: "Marriage - dual income",
		},
		{
			EventType:   scenarioprojector.ChildBirth,
			Age:         32,
			Impact:      scenarioprojector.ExpenseIncrease,
			Amount:      decimal.NewFromInt(15000), // Child expenses
			Description: "First child expenses",
		},
		{
			EventType:   scenarioprojector.HousePurchase,
			Age:         35,
			Impact:      scenarioprojector.AssetAcquisition,
			Amount:      decimal.NewFromInt(500000), // House value
			Description: "Purchase family home",
		},
	}

	impact := projector.AnalyzeLifeEventImpact(baseScenario, lifeEvents)

	// Verify events are processed
	if len(impact.EventImpacts) != 3 {
		t.Errorf("Expected 3 event impacts, got %d", len(impact.EventImpacts))
	}

	// Verify timeline adjustments
	if impact.AdjustedProjection.TotalNetWorth.Equal(impact.BaseProjection.TotalNetWorth) {
		t.Error("Life events should change net worth projection")
	}
}

// TestSensitivityAnalysis tests parameter sensitivity testing
func TestSensitivityAnalysis(t *testing.T) {
	projector := scenarioprojector.NewScenarioProjector()

	baseScenario := scenarioprojector.Scenario{
		Name:             "Sensitivity Base",
		CurrentAge:       30,
		RetirementAge:    65,
		CurrentIncome:    decimal.NewFromInt(75000),
		SalaryGrowthRate: decimal.NewFromFloat(0.03),
		InvestmentReturn: decimal.NewFromFloat(0.07),
	}

	parameters := []scenarioprojector.SensitivityParameter{
		{
			ParameterName: "SalaryGrowthRate",
			BaseValue:     decimal.NewFromFloat(0.03),
			TestRange:     []decimal.Decimal{
				decimal.NewFromFloat(0.01),
				decimal.NewFromFloat(0.02),
				decimal.NewFromFloat(0.04),
				decimal.NewFromFloat(0.05),
			},
		},
		{
			ParameterName: "InvestmentReturn",
			BaseValue:     decimal.NewFromFloat(0.07),
			TestRange:     []decimal.Decimal{
				decimal.NewFromFloat(0.05),
				decimal.NewFromFloat(0.06),
				decimal.NewFromFloat(0.08),
				decimal.NewFromFloat(0.09),
			},
		},
	}

	analysis := projector.RunSensitivityAnalysis(baseScenario, parameters)

	// Verify analysis results
	if len(analysis.ParameterImpacts) != 2 {
		t.Errorf("Expected 2 parameter impacts, got %d", len(analysis.ParameterImpacts))
	}

	// Verify parameter ranges tested
	for _, impact := range analysis.ParameterImpacts {
		if len(impact.Results) != 4 {
			t.Errorf("Expected 4 test results per parameter, got %d for %s",
				len(impact.Results), impact.ParameterName)
		}
	}
}

// TestValidateScenario tests scenario validation
func TestValidateScenario(t *testing.T) {
	projector := scenarioprojector.NewScenarioProjector()

	testCases := []struct {
		name        string
		scenario    scenarioprojector.Scenario
		expectValid bool
		errorCount  int
	}{
		{
			name: "Valid scenario",
			scenario: scenarioprojector.Scenario{
				Name:             "Valid Test",
				CurrentAge:       30,
				RetirementAge:    65,
				CurrentIncome:    decimal.NewFromInt(60000),
				SalaryGrowthRate: decimal.NewFromFloat(0.03),
				InvestmentReturn: decimal.NewFromFloat(0.07),
			},
			expectValid: true,
			errorCount:  0,
		},
		{
			name: "Invalid age range",
			scenario: scenarioprojector.Scenario{
				Name:          "Invalid Age",
				CurrentAge:    65,
				RetirementAge: 60, // Earlier than current age
				CurrentIncome: decimal.NewFromInt(60000),
			},
			expectValid: false,
			errorCount:  1,
		},
		{
			name: "Unrealistic returns",
			scenario: scenarioprojector.Scenario{
				Name:             "Unrealistic",
				CurrentAge:       30,
				RetirementAge:    65,
				CurrentIncome:    decimal.NewFromInt(60000),
				InvestmentReturn: decimal.NewFromFloat(0.25), // 25% return unrealistic
			},
			expectValid: false,
			errorCount:  1,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := projector.ValidateScenario(tc.scenario)

			if result.IsValid != tc.expectValid {
				t.Errorf("Expected valid=%v, got %v", tc.expectValid, result.IsValid)
			}
			if len(result.ValidationErrors) != tc.errorCount {
				t.Errorf("Expected %d errors, got %d: %v",
					tc.errorCount, len(result.ValidationErrors), result.ValidationErrors)
			}
		})
	}
}

// Benchmark tests
func BenchmarkProjectMultipleScenarios(b *testing.B) {
	projector := scenarioprojector.NewScenarioProjector()
	scenarios := []scenarioprojector.Scenario{
		{
			Name:          "Test1",
			CurrentAge:    30,
			RetirementAge: 65,
			CurrentIncome: decimal.NewFromInt(60000),
		},
		{
			Name:          "Test2",
			CurrentAge:    30,
			RetirementAge: 65,
			CurrentIncome: decimal.NewFromInt(70000),
		},
		{
			Name:          "Test3",
			CurrentAge:    30,
			RetirementAge: 65,
			CurrentIncome: decimal.NewFromInt(80000),
		},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		projector.ProjectMultipleScenarios(scenarios)
	}
}

func BenchmarkMonteCarloSimulation(b *testing.B) {
	projector := scenarioprojector.NewScenarioProjector()
	scenario := scenarioprojector.Scenario{
		Name:               "Benchmark",
		CurrentAge:         35,
		RetirementAge:      65,
		CurrentIncome:      decimal.NewFromInt(80000),
		MonteCarloRuns:     100, // Reduced for benchmark
		ConfidenceInterval: decimal.NewFromFloat(0.90),
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		projector.RunMonteCarloSimulation(scenario)
	}
}