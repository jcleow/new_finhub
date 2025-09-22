package scenarioprojector

import (
	"errors"
	"github.com/shopspring/decimal"
	"sort"
)

// ScenarioProjectorImpl implements the ScenarioProjector interface
type ScenarioProjectorImpl struct {
	scenarios map[string]*FinancialScenario
	nextID    int
}

// NewScenarioProjector creates a new scenario projector instance
func NewScenarioProjector() ScenarioProjector {
	return &ScenarioProjectorImpl{
		scenarios: make(map[string]*FinancialScenario),
		nextID:    1,
	}
}

// CreateScenario creates a new financial scenario
func (s *ScenarioProjectorImpl) CreateScenario(input ScenarioInput) (*FinancialScenario, error) {
	if err := s.validateScenarioInput(input); err != nil {
		return nil, err
	}

	scenarioID := s.generateScenarioID()

	scenario := &FinancialScenario{
		ID:          scenarioID,
		Name:        input.Name,
		Description: input.Description,
		BaseData:    input.BaseData,
		Assumptions: input.Assumptions,
		CreatedAt:   input.CreatedAt,
		UpdatedAt:   input.CreatedAt,
	}

	s.scenarios[scenarioID] = scenario
	return scenario, nil
}

// GetScenario retrieves a scenario by ID
func (s *ScenarioProjectorImpl) GetScenario(scenarioID string) (*FinancialScenario, error) {
	scenario, exists := s.scenarios[scenarioID]
	if !exists {
		return nil, errors.New("scenario not found")
	}
	return scenario, nil
}

// UpdateScenario updates an existing scenario
func (s *ScenarioProjectorImpl) UpdateScenario(scenarioID string, input ScenarioInput) (*FinancialScenario, error) {
	scenario, exists := s.scenarios[scenarioID]
	if !exists {
		return nil, errors.New("scenario not found")
	}

	if err := s.validateScenarioInput(input); err != nil {
		return nil, err
	}

	scenario.Name = input.Name
	scenario.Description = input.Description
	scenario.BaseData = input.BaseData
	scenario.Assumptions = input.Assumptions
	scenario.UpdatedAt = input.CreatedAt // Use input timestamp as update time

	return scenario, nil
}

// DeleteScenario removes a scenario
func (s *ScenarioProjectorImpl) DeleteScenario(scenarioID string) error {
	if _, exists := s.scenarios[scenarioID]; !exists {
		return errors.New("scenario not found")
	}
	delete(s.scenarios, scenarioID)
	return nil
}

// ListScenarios returns all scenarios
func (s *ScenarioProjectorImpl) ListScenarios() []*FinancialScenario {
	scenarios := make([]*FinancialScenario, 0, len(s.scenarios))
	for _, scenario := range s.scenarios {
		scenarios = append(scenarios, scenario)
	}

	// Sort by creation date (newest first)
	sort.Slice(scenarios, func(i, j int) bool {
		return scenarios[i].CreatedAt.After(scenarios[j].CreatedAt)
	})

	return scenarios
}

// ProjectScenario projects a scenario over multiple years
func (s *ScenarioProjectorImpl) ProjectScenario(scenarioID string, yearsToProject int) (*ScenarioProjectionResult, error) {
	scenario, err := s.GetScenario(scenarioID)
	if err != nil {
		return nil, err
	}

	if yearsToProject < 1 || yearsToProject > 50 {
		return nil, errors.New("years to project must be between 1 and 50")
	}

	projections := make([]YearlyProjection, yearsToProject)

	// Initialize starting values
	currentAge := scenario.BaseData.Age
	currentSalary := scenario.BaseData.CurrentSalary
	currentCPFOA := scenario.BaseData.CPFOABalance
	currentCPFSA := scenario.BaseData.CPFSABalance
	currentCPFMA := scenario.BaseData.CPFMABalance
	currentSavings := scenario.BaseData.Savings
	currentInvestments := scenario.BaseData.Investments

	// Growth rates
	salaryGrowthRate := decimal.NewFromInt(1).Add(scenario.Assumptions.SalaryGrowthRate)
	inflationRate := decimal.NewFromInt(1).Add(scenario.Assumptions.InflationRate)

	// CPF interest rates (simplified)
	cpfOARate := decimal.NewFromFloat(0.025)  // 2.5%
	cpfSARate := decimal.NewFromFloat(0.04)   // 4.0%
	cpfMARate := decimal.NewFromFloat(0.04)   // 4.0%

	for year := 0; year < yearsToProject; year++ {
		currentAge++

		// Calculate CPF contributions for this year
		annualSalary := currentSalary.Mul(decimal.NewFromInt(12))
		cpfContributions := s.calculateCPFContributions(annualSalary, currentAge)

		// Apply investment returns
		investmentReturns := currentInvestments.Mul(scenario.Assumptions.InvestmentReturnRate)
		currentInvestments = currentInvestments.Add(investmentReturns)

		// Add additional savings
		additionalSavings := scenario.Assumptions.AdditionalSavingsRate.Mul(annualSalary)
		currentSavings = currentSavings.Add(additionalSavings)

		// Apply CPF interest
		cpfOAInterest := currentCPFOA.Mul(cpfOARate)
		cpfSAInterest := currentCPFSA.Mul(cpfSARate)
		cpfMAInterest := currentCPFMA.Mul(cpfMARate)

		// Update CPF balances
		currentCPFOA = currentCPFOA.Add(cpfContributions.OA).Add(cpfOAInterest)
		currentCPFSA = currentCPFSA.Add(cpfContributions.SA).Add(cpfSAInterest)
		currentCPFMA = currentCPFMA.Add(cpfContributions.MA).Add(cpfMAInterest)

		// Calculate expenses adjusted for inflation
		adjustedExpenses := scenario.Assumptions.AnnualExpenses.Mul(inflationRate.Pow(decimal.NewFromInt(int64(year + 1))))

		// Calculate net worth
		totalCPF := currentCPFOA.Add(currentCPFSA).Add(currentCPFMA)
		netWorth := totalCPF.Add(currentSavings).Add(currentInvestments)

		projections[year] = YearlyProjection{
			Year:               year + 1,
			Age:                currentAge,
			Salary:             currentSalary.Mul(decimal.NewFromInt(12)).Round(2),
			CPFOABalance:       currentCPFOA.Round(2),
			CPFSABalance:       currentCPFSA.Round(2),
			CPFMABalance:       currentCPFMA.Round(2),
			TotalCPF:           totalCPF.Round(2),
			Savings:            currentSavings.Round(2),
			Investments:        currentInvestments.Round(2),
			NetWorth:           netWorth.Round(2),
			CPFContributions:   CPFContributionBreakdown{
				OA: cpfContributions.OA.Round(2),
				SA: cpfContributions.SA.Round(2),
				MA: cpfContributions.MA.Round(2),
			},
			InvestmentReturns:  investmentReturns.Round(2),
			AdjustedExpenses:   adjustedExpenses.Round(2),
		}

		// Grow salary for next year
		currentSalary = currentSalary.Mul(salaryGrowthRate)
	}

	// Calculate summary statistics
	summary := s.calculateProjectionSummary(projections, scenario)

	return &ScenarioProjectionResult{
		ScenarioID:          scenarioID,
		ScenarioName:        scenario.Name,
		ProjectionYears:     yearsToProject,
		YearlyProjections:   projections,
		Summary:             summary,
	}, nil
}

// CompareScenarios compares multiple scenarios
func (s *ScenarioProjectorImpl) CompareScenarios(scenarioIDs []string, yearsToProject int) (*ScenarioComparisonResult, error) {
	if len(scenarioIDs) < 2 {
		return nil, errors.New("at least 2 scenarios required for comparison")
	}

	if len(scenarioIDs) > 5 {
		return nil, errors.New("maximum 5 scenarios can be compared at once")
	}

	comparisons := make(map[string]*ScenarioProjectionResult)

	for _, scenarioID := range scenarioIDs {
		projection, err := s.ProjectScenario(scenarioID, yearsToProject)
		if err != nil {
			return nil, err
		}
		comparisons[scenarioID] = projection
	}

	// Find best performing scenario
	bestScenario := s.findBestScenario(comparisons)

	// Generate comparison insights
	insights := s.generateComparisonInsights(comparisons)

	return &ScenarioComparisonResult{
		ScenarioProjections: comparisons,
		BestScenario:        bestScenario,
		ComparisonInsights:  insights,
		ProjectionYears:     yearsToProject,
	}, nil
}

// calculateCPFContributions calculates annual CPF contributions
func (s *ScenarioProjectorImpl) calculateCPFContributions(annualSalary decimal.Decimal, age int) CPFContributionBreakdown {
	// Simplified CPF contribution calculation
	// Apply salary ceiling
	monthlySalary := annualSalary.Div(decimal.NewFromInt(12))
	salaryCeiling := decimal.NewFromInt(6000)
	if monthlySalary.GreaterThan(salaryCeiling) {
		monthlySalary = salaryCeiling
	}

	var oaRate, saRate, maRate decimal.Decimal

	if age <= 35 {
		oaRate = decimal.NewFromFloat(0.2467)   // 24.67%
		saRate = decimal.NewFromFloat(0.1233)   // 12.33%
		maRate = decimal.NewFromFloat(0.0867)   // 8.67%
	} else if age <= 50 {
		oaRate = decimal.NewFromFloat(0.2467)
		saRate = decimal.NewFromFloat(0.1233)
		maRate = decimal.NewFromFloat(0.0867)
	} else if age <= 55 {
		oaRate = decimal.NewFromFloat(0.21)     // 21%
		saRate = decimal.NewFromFloat(0.105)    // 10.5%
		maRate = decimal.NewFromFloat(0.07)     // 7%
	} else if age <= 60 {
		oaRate = decimal.NewFromFloat(0.18)     // 18%
		saRate = decimal.NewFromFloat(0.09)     // 9%
		maRate = decimal.NewFromFloat(0.063)    // 6.3%
	} else if age <= 65 {
		oaRate = decimal.NewFromFloat(0.15)     // 15%
		saRate = decimal.NewFromFloat(0.075)    // 7.5%
		maRate = decimal.NewFromFloat(0.054)    // 5.4%
	} else {
		oaRate = decimal.NewFromFloat(0.065)    // 6.5%
		saRate = decimal.NewFromFloat(0.0325)   // 3.25%
		maRate = decimal.NewFromFloat(0.0275)   // 2.75%
	}

	// Calculate monthly contributions and annualize
	monthlyOA := monthlySalary.Mul(oaRate)
	monthlySA := monthlySalary.Mul(saRate)
	monthlyMA := monthlySalary.Mul(maRate)

	return CPFContributionBreakdown{
		OA: monthlyOA.Mul(decimal.NewFromInt(12)),
		SA: monthlySA.Mul(decimal.NewFromInt(12)),
		MA: monthlyMA.Mul(decimal.NewFromInt(12)),
	}
}

// calculateProjectionSummary calculates summary statistics for a projection
func (s *ScenarioProjectorImpl) calculateProjectionSummary(projections []YearlyProjection, scenario *FinancialScenario) ProjectionSummary {
	if len(projections) == 0 {
		return ProjectionSummary{}
	}

	firstYear := projections[0]
	lastYear := projections[len(projections)-1]

	// Calculate total growth
	netWorthGrowth := lastYear.NetWorth.Sub(firstYear.NetWorth)

	// Calculate percentage growth
	netWorthGrowthPercent := decimal.Zero
	if firstYear.NetWorth.GreaterThan(decimal.Zero) {
		netWorthGrowthPercent = netWorthGrowth.Div(firstYear.NetWorth).Mul(decimal.NewFromInt(100))
	}

	// Calculate total contributions
	totalCPFContributed := decimal.Zero
	totalInvestmentReturns := decimal.Zero

	for _, projection := range projections {
		totalCPFContributed = totalCPFContributed.Add(
			projection.CPFContributions.OA.Add(projection.CPFContributions.SA).Add(projection.CPFContributions.MA),
		)
		totalInvestmentReturns = totalInvestmentReturns.Add(projection.InvestmentReturns)
	}

	return ProjectionSummary{
		InitialNetWorth:        firstYear.NetWorth,
		FinalNetWorth:          lastYear.NetWorth,
		NetWorthGrowth:         netWorthGrowth.Round(2),
		NetWorthGrowthPercent:  netWorthGrowthPercent.Round(2),
		TotalCPFContributed:    totalCPFContributed.Round(2),
		TotalInvestmentReturns: totalInvestmentReturns.Round(2),
		FinalAge:               lastYear.Age,
	}
}

// findBestScenario finds the scenario with the highest final net worth
func (s *ScenarioProjectorImpl) findBestScenario(comparisons map[string]*ScenarioProjectionResult) string {
	var bestScenarioID string
	var highestNetWorth decimal.Decimal

	for scenarioID, projection := range comparisons {
		finalNetWorth := projection.Summary.FinalNetWorth
		if bestScenarioID == "" || finalNetWorth.GreaterThan(highestNetWorth) {
			bestScenarioID = scenarioID
			highestNetWorth = finalNetWorth
		}
	}

	return bestScenarioID
}

// generateComparisonInsights generates insights from scenario comparison
func (s *ScenarioProjectorImpl) generateComparisonInsights(comparisons map[string]*ScenarioProjectionResult) []string {
	insights := []string{}

	// Find scenario with highest growth rate
	var highestGrowthScenario string
	var highestGrowthRate decimal.Decimal

	for scenarioID, projection := range comparisons {
		growthRate := projection.Summary.NetWorthGrowthPercent
		if highestGrowthScenario == "" || growthRate.GreaterThan(highestGrowthRate) {
			highestGrowthScenario = scenarioID
			highestGrowthRate = growthRate
		}
	}

	insights = append(insights, "Scenario '"+highestGrowthScenario+"' shows the highest net worth growth rate")

	// Compare investment returns impact
	insights = append(insights, "Higher investment return rates significantly impact long-term wealth accumulation")
	insights = append(insights, "CPF contributions provide steady but conservative growth")

	return insights
}

// generateScenarioID generates a unique scenario ID
func (s *ScenarioProjectorImpl) generateScenarioID() string {
	id := "SCENARIO_" + string(rune(s.nextID))
	s.nextID++
	return id
}

// validateScenarioInput validates scenario input data
func (s *ScenarioProjectorImpl) validateScenarioInput(input ScenarioInput) error {
	if input.Name == "" {
		return errors.New("scenario name is required")
	}

	if input.BaseData.Age < 18 || input.BaseData.Age > 67 {
		return errors.New("age must be between 18 and 67")
	}

	if input.BaseData.CurrentSalary.LessThanOrEqual(decimal.Zero) {
		return errors.New("current salary must be positive")
	}

	if input.BaseData.CPFOABalance.LessThan(decimal.Zero) ||
		input.BaseData.CPFSABalance.LessThan(decimal.Zero) ||
		input.BaseData.CPFMABalance.LessThan(decimal.Zero) {
		return errors.New("CPF balances cannot be negative")
	}

	if input.BaseData.Savings.LessThan(decimal.Zero) {
		return errors.New("savings cannot be negative")
	}

	if input.BaseData.Investments.LessThan(decimal.Zero) {
		return errors.New("investments cannot be negative")
	}

	// Validate assumption ranges
	minGrowthRate := decimal.NewFromFloat(-0.10) // -10%
	maxGrowthRate := decimal.NewFromFloat(0.50)  // 50%

	if input.Assumptions.SalaryGrowthRate.LessThan(minGrowthRate) ||
		input.Assumptions.SalaryGrowthRate.GreaterThan(maxGrowthRate) {
		return errors.New("salary growth rate must be between -10% and 50%")
	}

	if input.Assumptions.InvestmentReturnRate.LessThan(decimal.NewFromFloat(-0.50)) ||
		input.Assumptions.InvestmentReturnRate.GreaterThan(decimal.NewFromFloat(1.0)) {
		return errors.New("investment return rate must be between -50% and 100%")
	}

	return nil
}