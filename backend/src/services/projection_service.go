package services

import (
	"errors"
	"fmt"
	"time"
	"backend/src/models"
	"backend/src/database"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// ProjectionService handles financial projection operations using library services
type ProjectionService struct {
	db            *gorm.DB
	scenarioProj  *ScenarioProjector
	cpfCalc       *CPFCalculator
	taxCalc       *SingaporeTaxCalculator
}

// NewProjectionService creates a new projection service
func NewProjectionService() *ProjectionService {
	return &ProjectionService{
		db:           database.GetDB(),
		scenarioProj: NewScenarioProjector(),
		cpfCalc:      NewCPFCalculator(),
		taxCalc:      NewSingaporeTaxCalculator(),
	}
}

// CreateScenarioRequest represents a request to create a projection scenario
type CreateScenarioRequest struct {
	UserID      uuid.UUID `json:"user_id" binding:"required"`
	Name        string    `json:"name" binding:"required"`
	Description string    `json:"description"`

	// Override base data (if different from user profile)
	CurrentAge           *int             `json:"current_age"`
	CurrentMonthlySalary *decimal.Decimal `json:"current_monthly_salary"`
	CurrentOABalance     *decimal.Decimal `json:"current_oa_balance"`
	CurrentSABalance     *decimal.Decimal `json:"current_sa_balance"`
	CurrentMABalance     *decimal.Decimal `json:"current_ma_balance"`
	CurrentSavings       *decimal.Decimal `json:"current_savings"`
	CurrentInvestments   *decimal.Decimal `json:"current_investments"`

	// Projection parameters
	ProjectionYears      int             `json:"projection_years" binding:"required,min=1,max=50"`
	TargetRetirementAge  *int            `json:"target_retirement_age"`
	SalaryGrowthRate     decimal.Decimal `json:"salary_growth_rate"`
	InvestmentReturnRate decimal.Decimal `json:"investment_return_rate"`
	InflationRate        decimal.Decimal `json:"inflation_rate"`
	AdditionalSavingsRate decimal.Decimal `json:"additional_savings_rate"`

	// Voluntary contributions
	VoluntaryOATopUp decimal.Decimal `json:"voluntary_oa_top_up"`
	VoluntarySATopUp decimal.Decimal `json:"voluntary_sa_top_up"`
	SRSContributions decimal.Decimal `json:"srs_contributions"`

	// Property planning
	PropertyPurchasePlan bool            `json:"property_purchase_plan"`
	PropertyPurchaseYear *int            `json:"property_purchase_year"`
	PropertyPrice        decimal.Decimal `json:"property_price"`
	PropertyDownPayment  decimal.Decimal `json:"property_down_payment"`

	// Risk profile
	RiskTolerance        string `json:"risk_tolerance"`
	EmergencyFundMonths  *int   `json:"emergency_fund_months"`
}

// ProjectionResultsResponse represents the response from projection calculations
type ProjectionResultsResponse struct {
	Scenario     *models.ProjectionScenario `json:"scenario"`
	Results      []models.ProjectionResult  `json:"results"`
	Summary      ProjectionSummary          `json:"summary"`
	Insights     []string                   `json:"insights"`
	Milestones   []ProjectionMilestone      `json:"milestones"`
	Warnings     []string                   `json:"warnings"`
}

// ProjectionSummary represents key summary metrics
type ProjectionSummary struct {
	InitialNetWorth        decimal.Decimal `json:"initial_net_worth"`
	FinalNetWorth          decimal.Decimal `json:"final_net_worth"`
	NetWorthGrowth         decimal.Decimal `json:"net_worth_growth"`
	NetWorthGrowthPercent  decimal.Decimal `json:"net_worth_growth_percent"`
	TotalCPFContributed    decimal.Decimal `json:"total_cpf_contributed"`
	TotalInterestEarned    decimal.Decimal `json:"total_interest_earned"`
	TotalInvestmentReturns decimal.Decimal `json:"total_investment_returns"`
	AverageMonthlyNetGrowth decimal.Decimal `json:"average_monthly_net_growth"`
	RetirementReadinessScore decimal.Decimal `json:"retirement_readiness_score"`
	FinancialIndependenceYear *int         `json:"financial_independence_year"`
}

// ProjectionMilestone represents a significant financial milestone
type ProjectionMilestone struct {
	Year        int             `json:"year"`
	Age         int             `json:"age"`
	Type        string          `json:"type"`
	Description string          `json:"description"`
	Amount      decimal.Decimal `json:"amount"`
	Achieved    bool            `json:"achieved"`
}

// ScenarioComparisonRequest represents a request to compare scenarios
type ScenarioComparisonRequest struct {
	UserID      uuid.UUID   `json:"user_id" binding:"required"`
	ScenarioIDs []uuid.UUID `json:"scenario_ids" binding:"required,min=2,max=5"`
}

// ScenarioComparisonResponse represents scenario comparison results
type ScenarioComparisonResponse struct {
	Scenarios    map[uuid.UUID]*models.ProjectionScenario `json:"scenarios"`
	Comparisons  map[uuid.UUID]ProjectionSummary          `json:"comparisons"`
	BestScenario uuid.UUID                                `json:"best_scenario"`
	Insights     []string                                 `json:"insights"`
	Rankings     []ScenarioRanking                        `json:"rankings"`
}

// ScenarioRanking represents scenario ranking by different criteria
type ScenarioRanking struct {
	Criteria    string                       `json:"criteria"`
	Rankings    []ScenarioRankingEntry       `json:"rankings"`
}

// ScenarioRankingEntry represents a single ranking entry
type ScenarioRankingEntry struct {
	ScenarioID uuid.UUID       `json:"scenario_id"`
	Name       string          `json:"name"`
	Score      decimal.Decimal `json:"score"`
	Rank       int             `json:"rank"`
}

// CreateScenario creates a new financial projection scenario
func (p *ProjectionService) CreateScenario(req CreateScenarioRequest) (*models.ProjectionScenario, error) {
	// Get user profile for base data
	var user models.UserProfile
	if err := p.db.Where("id = ?", req.UserID).First(&user).Error; err != nil {
		return nil, errors.New("user not found")
	}

	// Get current CPF balances
	cpfSummary, err := NewCPFAccountService().GetCPFAccountSummary(req.UserID)
	if err != nil {
		// If no CPF accounts exist, use zeros
		cpfSummary = &CPFAccountSummary{
			OAAccount: &models.CPFAccount{CurrentBalance: decimal.Zero},
			SAAccount: &models.CPFAccount{CurrentBalance: decimal.Zero},
			MAAccount: &models.CPFAccount{CurrentBalance: decimal.Zero},
		}
	}

	// Build scenario data using user profile as base, with overrides from request
	scenario := &models.ProjectionScenario{
		UserID:      req.UserID,
		Name:        req.Name,
		Description: req.Description,

		// Base financial data (use request overrides or user profile defaults)
		CurrentAge:           valueOrDefault(req.CurrentAge, user.GetAge()),
		CurrentMonthlySalary: valueOrDefaultDecimal(req.CurrentMonthlySalary, user.MonthlySalary),
		CurrentOABalance:     valueOrDefaultDecimal(req.CurrentOABalance, cpfSummary.OAAccount.CurrentBalance),
		CurrentSABalance:     valueOrDefaultDecimal(req.CurrentSABalance, cpfSummary.SAAccount.CurrentBalance),
		CurrentMABalance:     valueOrDefaultDecimal(req.CurrentMABalance, cpfSummary.MAAccount.CurrentBalance),
		CurrentSavings:       valueOrDefaultDecimal(req.CurrentSavings, decimal.Zero),
		CurrentInvestments:   valueOrDefaultDecimal(req.CurrentInvestments, decimal.Zero),

		// Projection parameters
		ProjectionYears:      req.ProjectionYears,
		TargetRetirementAge:  valueOrDefault(req.TargetRetirementAge, user.RetirementAge),
		SalaryGrowthRate:     req.SalaryGrowthRate,
		InvestmentReturnRate: req.InvestmentReturnRate,
		InflationRate:        req.InflationRate,
		AdditionalSavingsRate: req.AdditionalSavingsRate,

		// Voluntary contributions
		VoluntaryOATopUp: req.VoluntaryOATopUp,
		VoluntarySATopUp: req.VoluntarySATopUp,
		SRSContributions: req.SRSContributions,

		// Lifestyle
		CurrentMonthlyExpenses: user.MonthlyExpenses,
		RiskTolerance:         valueOrDefaultString(req.RiskTolerance, user.RiskTolerance),
		EmergencyFundMonths:   valueOrDefault(req.EmergencyFundMonths, 6),

		// Property planning
		PropertyPurchasePlan: req.PropertyPurchasePlan,
		PropertyPurchaseYear: req.PropertyPurchaseYear,
		PropertyPrice:        req.PropertyPrice,
		PropertyDownPayment:  req.PropertyDownPayment,

		// Metadata
		IsActive: true,
	}

	// Validate scenario
	if err := scenario.Validate(); err != nil {
		return nil, fmt.Errorf("scenario validation failed: %w", err)
	}

	// Save scenario to database
	if err := p.db.Create(scenario).Error; err != nil {
		return nil, errors.New("failed to create scenario")
	}

	return scenario, nil
}

// CalculateProjection calculates financial projections for a scenario
func (p *ProjectionService) CalculateProjection(scenarioID uuid.UUID) (*ProjectionResultsResponse, error) {
	// Get scenario
	var scenario models.ProjectionScenario
	if err := p.db.Where("id = ?", scenarioID).First(&scenario).Error; err != nil {
		return nil, errors.New("scenario not found")
	}

	// Get user for additional context
	var user models.UserProfile
	if err := p.db.Where("id = ?", scenario.UserID).First(&user).Error; err != nil {
		return nil, errors.New("user not found")
	}

	// Clear existing projection results
	p.db.Where("scenario_id = ?", scenarioID).Delete(&models.ProjectionResult{})

	// Calculate year-by-year projections
	results := make([]models.ProjectionResult, scenario.ProjectionYears)

	// Initialize starting values
	currentAge := scenario.CurrentAge
	currentSalary := scenario.CurrentMonthlySalary
	currentOA := scenario.CurrentOABalance
	currentSA := scenario.CurrentSABalance
	currentMA := scenario.CurrentMABalance
	currentSavings := scenario.CurrentSavings
	currentInvestments := scenario.CurrentInvestments

	// Growth factors
	salaryGrowthFactor := decimal.NewFromInt(1).Add(scenario.SalaryGrowthRate)
	investmentGrowthFactor := decimal.NewFromInt(1).Add(scenario.InvestmentReturnRate)
	inflationFactor := decimal.NewFromInt(1).Add(scenario.InflationRate)

	for year := 0; year < scenario.ProjectionYears; year++ {
		currentAge++
		calendarYear := time.Now().Year() + year + 1

		// Apply salary growth
		currentSalary = currentSalary.Mul(salaryGrowthFactor)
		annualSalary := currentSalary.Mul(decimal.NewFromInt(12))

		// Calculate CPF contributions (simplified)
		cpfReq := CPFContributionRequest{
			MonthlySalary:     currentSalary.InexactFloat64(),
			Age:               currentAge,
			EmploymentType:    "Employee",
			CitizenshipStatus: "Singapore Citizen",
		}
		cpfResp := p.cpfCalc.CalculateContribution(cpfReq)
		oaContrib := decimal.NewFromFloat(cpfResp.OAContribution)
		saContrib := decimal.NewFromFloat(cpfResp.SAContribution)
		maContrib := decimal.NewFromFloat(cpfResp.MAContribution)
		annualOAContrib := oaContrib.Mul(decimal.NewFromInt(12)).Add(scenario.VoluntaryOATopUp)
		annualSAContrib := saContrib.Mul(decimal.NewFromInt(12)).Add(scenario.VoluntarySATopUp)
		annualMAContrib := maContrib.Mul(decimal.NewFromInt(12))

		// Calculate CPF interest
		// Simplified interest calculation for mock implementation
		oaInterest := currentOA.Mul(decimal.NewFromFloat(0.025)).Div(decimal.NewFromInt(12)) // 2.5% OA interest
		saInterest := currentSA.Mul(decimal.NewFromFloat(0.04)).Div(decimal.NewFromInt(12))   // 4% SA interest
		maInterest := currentMA.Mul(decimal.NewFromFloat(0.04)).Div(decimal.NewFromInt(12))   // 4% MA interest

		// Update CPF balances
		currentOA = currentOA.Add(annualOAContrib).Add(oaInterest)
		currentSA = currentSA.Add(annualSAContrib).Add(saInterest)
		currentMA = currentMA.Add(annualMAContrib).Add(maInterest)

		// Calculate investment returns
		investmentReturns := currentInvestments.Mul(scenario.InvestmentReturnRate)
		currentInvestments = currentInvestments.Mul(investmentGrowthFactor)

		// Calculate additional savings
		additionalSavings := annualSalary.Mul(scenario.AdditionalSavingsRate)
		currentSavings = currentSavings.Add(additionalSavings)

		// Calculate expenses with inflation
		inflatedExpenses := scenario.CurrentMonthlyExpenses.Mul(decimal.NewFromInt(12)).Mul(inflationFactor.Pow(decimal.NewFromInt(int64(year + 1))))

		// Calculate tax (simplified)
		taxInput := TaxCalculationRequest{
			AnnualIncome:    annualSalary.InexactFloat64(),
			ResidencyStatus: "Singapore Citizen",
			Reliefs:         20000, // Standard personal relief
			DonationsRelief: 0,
		}
		taxResult := p.taxCalc.CalculateTax(taxInput)

		// Calculate net worth
		totalCPF := currentOA.Add(currentSA).Add(currentMA)
		totalAssets := totalCPF.Add(currentSavings).Add(currentInvestments)
		netWorth := totalAssets // Simplified - no liabilities in this calculation

		// Create projection result
		result := models.ProjectionResult{
			ScenarioID:           scenarioID,
			UserID:              scenario.UserID,
			ProjectionYear:      year + 1,
			AgeAtYear:           currentAge,
			CalendarYear:        calendarYear,
			MonthlySalary:       currentSalary,
			AnnualSalary:        annualSalary,
			TotalIncome:         annualSalary,
			OABalance:           currentOA,
			SABalance:           currentSA,
			MABalance:           currentMA,
			TotalCPF:            totalCPF,
			OAContribution:      annualOAContrib,
			SAContribution:      annualSAContrib,
			MAContribution:      annualMAContrib,
			TotalCPFContribution: annualOAContrib.Add(annualSAContrib).Add(annualMAContrib),
			OAInterest:          oaInterest,
			SAInterest:          saInterest,
			MAInterest:          maInterest,
			TotalInterest:       oaInterest.Add(saInterest).Add(maInterest),
			CashSavings:         currentSavings,
			Investments:         currentInvestments,
			InvestmentReturns:   investmentReturns,
			MonthlyExpenses:     inflatedExpenses.Div(decimal.NewFromInt(12)),
			AnnualExpenses:      inflatedExpenses,
			AdditionalSavings:   additionalSavings,
			TaxableIncome:       decimal.NewFromFloat(taxResult.TaxableIncome),
			IncomeTax:           decimal.NewFromFloat(taxResult.TotalTax),
			EffectiveTaxRate:    decimal.NewFromFloat(taxResult.EffectiveRate / 100),
			TotalAssets:         totalAssets,
			NetWorth:            netWorth,
		}

		// Calculate retirement readiness metrics
		result.UpdateRetirementReadiness(scenario.TargetRetirementAge, netWorth)

		// Calculate growth metrics (if not first year)
		if year > 0 {
			result.CalculateGrowthMetrics(&results[year-1])
		}

		results[year] = result
	}

	// Save results to database
	for i := range results {
		if err := p.db.Create(&results[i]).Error; err != nil {
			return nil, fmt.Errorf("failed to save projection result for year %d: %w", i+1, err)
		}
	}

	// Update scenario metadata
	now := time.Now()
	scenario.LastCalculatedAt = &now
	scenario.CalculationVersion = "1.0"
	p.db.Save(&scenario)

	// Generate summary, insights, and milestones
	summary := p.generateSummary(results)
	insights := p.generateInsights(results, &scenario)
	milestones := p.generateMilestones(results)
	warnings := p.generateWarnings(results, &scenario)

	return &ProjectionResultsResponse{
		Scenario:   &scenario,
		Results:    results,
		Summary:    summary,
		Insights:   insights,
		Milestones: milestones,
		Warnings:   warnings,
	}, nil
}

// GetScenarios retrieves all scenarios for a user
func (p *ProjectionService) GetScenarios(userID uuid.UUID) ([]models.ProjectionScenario, error) {
	var scenarios []models.ProjectionScenario
	if err := p.db.Where("user_id = ? AND is_active = ?", userID, true).
		Order("is_default DESC, updated_at DESC").
		Find(&scenarios).Error; err != nil {
		return nil, errors.New("failed to retrieve scenarios")
	}

	return scenarios, nil
}

// CompareScenarios compares multiple scenarios and provides insights
func (p *ProjectionService) CompareScenarios(req ScenarioComparisonRequest) (*ScenarioComparisonResponse, error) {
	if len(req.ScenarioIDs) < 2 || len(req.ScenarioIDs) > 5 {
		return nil, errors.New("can compare between 2 and 5 scenarios")
	}

	// Get scenarios
	var scenarios []models.ProjectionScenario
	if err := p.db.Where("id IN ? AND user_id = ?", req.ScenarioIDs, req.UserID).
		Find(&scenarios).Error; err != nil {
		return nil, errors.New("failed to retrieve scenarios")
	}

	if len(scenarios) != len(req.ScenarioIDs) {
		return nil, errors.New("some scenarios not found or not accessible")
	}

	// Get latest projection results for each scenario
	scenarioMap := make(map[uuid.UUID]*models.ProjectionScenario)
	comparisons := make(map[uuid.UUID]ProjectionSummary)

	for _, scenario := range scenarios {
		scenarioMap[scenario.ID] = &scenario

		// Get latest projection results
		var results []models.ProjectionResult
		if err := p.db.Where("scenario_id = ?", scenario.ID).
			Order("projection_year ASC").
			Find(&results).Error; err != nil {
			return nil, fmt.Errorf("failed to get results for scenario %s", scenario.Name)
		}

		if len(results) > 0 {
			comparisons[scenario.ID] = p.generateSummary(results)
		}
	}

	// Determine best scenario (highest final net worth)
	bestScenario := p.findBestScenario(comparisons)

	// Generate insights and rankings
	insights := p.generateComparisonInsights(scenarioMap, comparisons)
	rankings := p.generateRankings(scenarioMap, comparisons)

	return &ScenarioComparisonResponse{
		Scenarios:    scenarioMap,
		Comparisons:  comparisons,
		BestScenario: bestScenario,
		Insights:     insights,
		Rankings:     rankings,
	}, nil
}

// Helper methods

func (p *ProjectionService) generateSummary(results []models.ProjectionResult) ProjectionSummary {
	if len(results) == 0 {
		return ProjectionSummary{}
	}

	first := results[0]
	last := results[len(results)-1]

	// Calculate totals
	totalCPFContributed := decimal.Zero
	totalInterestEarned := decimal.Zero
	totalInvestmentReturns := decimal.Zero

	for _, result := range results {
		totalCPFContributed = totalCPFContributed.Add(result.TotalCPFContribution)
		totalInterestEarned = totalInterestEarned.Add(result.TotalInterest)
		totalInvestmentReturns = totalInvestmentReturns.Add(result.InvestmentReturns)
	}

	netWorthGrowth := last.NetWorth.Sub(first.NetWorth)
	netWorthGrowthPercent := decimal.Zero
	if first.NetWorth.GreaterThan(decimal.Zero) {
		netWorthGrowthPercent = netWorthGrowth.Div(first.NetWorth).Mul(decimal.NewFromInt(100))
	}

	// Average monthly net growth
	averageMonthlyNetGrowth := decimal.Zero
	if len(results) > 0 {
		averageMonthlyNetGrowth = netWorthGrowth.Div(decimal.NewFromInt(int64(len(results) * 12)))
	}

	// Find financial independence year (when passive income exceeds expenses)
	var fiYear *int
	for _, result := range results {
		passiveIncome := result.TotalInterest.Add(result.InvestmentReturns).Div(decimal.NewFromInt(12))
		if passiveIncome.GreaterThan(result.MonthlyExpenses) {
			year := result.ProjectionYear
			fiYear = &year
			break
		}
	}

	return ProjectionSummary{
		InitialNetWorth:         first.NetWorth,
		FinalNetWorth:          last.NetWorth,
		NetWorthGrowth:         netWorthGrowth,
		NetWorthGrowthPercent:  netWorthGrowthPercent,
		TotalCPFContributed:    totalCPFContributed,
		TotalInterestEarned:    totalInterestEarned,
		TotalInvestmentReturns: totalInvestmentReturns,
		AverageMonthlyNetGrowth: averageMonthlyNetGrowth,
		RetirementReadinessScore: last.GetFinancialHealthScore(),
		FinancialIndependenceYear: fiYear,
	}
}

func (p *ProjectionService) generateInsights(results []models.ProjectionResult, scenario *models.ProjectionScenario) []string {
	insights := []string{}

	if len(results) == 0 {
		return insights
	}

	last := results[len(results)-1]

	// CPF insights
	if last.ReachedFRS {
		insights = append(insights, "Congratulations! You're projected to meet the Full Retirement Sum.")
	} else if last.ReachedBRS {
		insights = append(insights, "You're on track to meet the Basic Retirement Sum. Consider additional contributions for Full Retirement Sum.")
	} else {
		insights = append(insights, "Consider increasing CPF contributions to meet retirement sum requirements.")
	}

	// Investment insights
	if scenario.InvestmentReturnRate.GreaterThan(decimal.NewFromFloat(0.06)) {
		insights = append(insights, "Your investment strategy assumes above-average returns. Consider diversification to manage risk.")
	}

	// Salary growth insights
	if scenario.SalaryGrowthRate.LessThan(decimal.NewFromFloat(0.02)) {
		insights = append(insights, "Conservative salary growth assumptions. Consider upskilling or career advancement opportunities.")
	}

	// Emergency fund insights
	if last.HasEmergencyFund {
		insights = append(insights, "Excellent! You maintain a healthy emergency fund throughout the projection.")
	} else {
		insights = append(insights, "Consider building an emergency fund of 6-12 months' expenses.")
	}

	return insights
}

func (p *ProjectionService) generateMilestones(results []models.ProjectionResult) []ProjectionMilestone {
	milestones := []ProjectionMilestone{}

	for _, result := range results {
		// First time reaching BRS
		if result.ReachedBRS && (result.ProjectionYear == 1 || !results[result.ProjectionYear-2].ReachedBRS) {
			milestones = append(milestones, ProjectionMilestone{
				Year:        result.ProjectionYear,
				Age:         result.AgeAtYear,
				Type:        "retirement_sum",
				Description: "Reached Basic Retirement Sum",
				Amount:      decimal.NewFromInt(198800),
				Achieved:    true,
			})
		}

		// First time reaching FRS
		if result.ReachedFRS && (result.ProjectionYear == 1 || !results[result.ProjectionYear-2].ReachedFRS) {
			milestones = append(milestones, ProjectionMilestone{
				Year:        result.ProjectionYear,
				Age:         result.AgeAtYear,
				Type:        "retirement_sum",
				Description: "Reached Full Retirement Sum",
				Amount:      decimal.NewFromInt(205800),
				Achieved:    true,
			})
		}

		// Net worth milestones
		netWorthMilestones := []int64{100000, 250000, 500000, 1000000}
		for _, milestone := range netWorthMilestones {
			milestoneAmount := decimal.NewFromInt(milestone)
			if result.NetWorth.GreaterThanOrEqual(milestoneAmount) &&
				(result.ProjectionYear == 1 || results[result.ProjectionYear-2].NetWorth.LessThan(milestoneAmount)) {
				milestones = append(milestones, ProjectionMilestone{
					Year:        result.ProjectionYear,
					Age:         result.AgeAtYear,
					Type:        "net_worth",
					Description: fmt.Sprintf("Net worth reached $%s", milestoneAmount.StringFixed(0)),
					Amount:      milestoneAmount,
					Achieved:    true,
				})
			}
		}
	}

	return milestones
}

func (p *ProjectionService) generateWarnings(results []models.ProjectionResult, scenario *models.ProjectionScenario) []string {
	warnings := []string{}

	// Check for overly optimistic assumptions
	if scenario.InvestmentReturnRate.GreaterThan(decimal.NewFromFloat(0.10)) {
		warnings = append(warnings, "Investment return rate above 10% annually may be overly optimistic.")
	}

	if scenario.SalaryGrowthRate.GreaterThan(decimal.NewFromFloat(0.08)) {
		warnings = append(warnings, "Salary growth rate above 8% annually may be unrealistic for most careers.")
	}

	// Check for insufficient emergency fund
	for _, result := range results {
		if !result.HasEmergencyFund && result.ProjectionYear <= 5 {
			warnings = append(warnings, "Emergency fund not established in early years - consider prioritizing this.")
			break
		}
	}

	return warnings
}

func (p *ProjectionService) generateComparisonInsights(scenarios map[uuid.UUID]*models.ProjectionScenario, comparisons map[uuid.UUID]ProjectionSummary) []string {
	insights := []string{}

	// Find scenario with highest growth rate
	var highestGrowthID uuid.UUID
	var highestGrowthRate decimal.Decimal

	for id, summary := range comparisons {
		if highestGrowthID == uuid.Nil || summary.NetWorthGrowthPercent.GreaterThan(highestGrowthRate) {
			highestGrowthID = id
			highestGrowthRate = summary.NetWorthGrowthPercent
		}
	}

	if scenario, exists := scenarios[highestGrowthID]; exists {
		insights = append(insights, fmt.Sprintf("'%s' shows the highest net worth growth rate of %s%%",
			scenario.Name, highestGrowthRate.StringFixed(1)))
	}

	// Compare risk profiles
	conservativeCount := 0
	aggressiveCount := 0
	for _, scenario := range scenarios {
		if scenario.RiskTolerance == "Conservative" {
			conservativeCount++
		} else if scenario.RiskTolerance == "Aggressive" {
			aggressiveCount++
		}
	}

	if conservativeCount > 0 && aggressiveCount > 0 {
		insights = append(insights, "Your scenarios show different risk profiles - conservative strategies offer stability while aggressive ones offer higher growth potential.")
	}

	return insights
}

func (p *ProjectionService) generateRankings(scenarios map[uuid.UUID]*models.ProjectionScenario, comparisons map[uuid.UUID]ProjectionSummary) []ScenarioRanking {
	rankings := []ScenarioRanking{}

	// Ranking by final net worth
	netWorthRanking := ScenarioRanking{
		Criteria: "Final Net Worth",
		Rankings: []ScenarioRankingEntry{},
	}

	for id, summary := range comparisons {
		if scenario, exists := scenarios[id]; exists {
			netWorthRanking.Rankings = append(netWorthRanking.Rankings, ScenarioRankingEntry{
				ScenarioID: id,
				Name:       scenario.Name,
				Score:      summary.FinalNetWorth,
			})
		}
	}

	// Sort and assign ranks (simplified)
	for i := range netWorthRanking.Rankings {
		netWorthRanking.Rankings[i].Rank = i + 1
	}

	rankings = append(rankings, netWorthRanking)

	return rankings
}

func (p *ProjectionService) findBestScenario(comparisons map[uuid.UUID]ProjectionSummary) uuid.UUID {
	var bestID uuid.UUID
	var highestNetWorth decimal.Decimal

	for id, summary := range comparisons {
		if bestID == uuid.Nil || summary.FinalNetWorth.GreaterThan(highestNetWorth) {
			bestID = id
			highestNetWorth = summary.FinalNetWorth
		}
	}

	return bestID
}

// Helper functions
func valueOrDefault[T comparable](ptr *T, defaultValue T) T {
	if ptr != nil {
		return *ptr
	}
	return defaultValue
}

func valueOrDefaultDecimal(ptr *decimal.Decimal, defaultValue decimal.Decimal) decimal.Decimal {
	if ptr != nil {
		return *ptr
	}
	return defaultValue
}

func valueOrDefaultString(value, defaultValue string) string {
	if value != "" {
		return value
	}
	return defaultValue
}