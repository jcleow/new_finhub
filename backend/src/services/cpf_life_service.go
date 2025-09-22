package services

import (
	"errors"
	"fmt"
	"time"
	"backend/src/models"
	"backend/src/database"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// CPFLIFEService handles CPF LIFE calculations and projections
type CPFLIFEService struct {
	db           *gorm.DB
	cpfLifeCalc  *CPFLIFECalculator
	cpfService   *CPFAccountService
}

// NewCPFLIFEService creates a new CPF LIFE service
func NewCPFLIFEService(cpfService *CPFAccountService) *CPFLIFEService {
	return &CPFLIFEService{
		db:          database.GetDB(),
		cpfLifeCalc: NewCPFLIFECalculator(),
		cpfService:  cpfService,
	}
}

// CPFLIFEProjectionRequest represents request for CPF LIFE projection
type CPFLIFEProjectionRequest struct {
	CurrentAge           int     `json:"current_age" binding:"required,min=55,max=90"`
	RetirementAge        int     `json:"retirement_age" binding:"required,min=55,max=70"`
	LifeExpectancy       int     `json:"life_expectancy" binding:"required,min=70,max=100"`
	CPFRAAmount          float64 `json:"cpf_ra_amount" binding:"required,gte=0"`
	PlanType             string  `json:"plan_type" binding:"required"` // "Standard", "Basic", "Escalating"
	HealthStatus         string  `json:"health_status"`                // "Good", "Average", "Poor"
	SpouseAge            *int    `json:"spouse_age,omitempty"`
	SpouseCPFRAAmount    *float64 `json:"spouse_cpf_ra_amount,omitempty"`
	InflationRate        float64 `json:"inflation_rate"`
	InterestRate         float64 `json:"interest_rate"`
	IncludeBequest       bool    `json:"include_bequest"`
	AdditionalSavings    float64 `json:"additional_savings"`
}

// CPFLIFEProjectionResponse represents CPF LIFE projection results
type CPFLIFEProjectionResponse struct {
	EligibilityCheck     EligibilityCheck           `json:"eligibility_check"`
	MonthlyPayouts       MonthlyPayouts             `json:"monthly_payouts"`
	PayoutProjections    []PayoutProjection         `json:"payout_projections"`
	BequeathableAmount   BequeathableAmount         `json:"bequeathable_amount"`
	Recommendations      []string                   `json:"recommendations"`
	PlanComparison       []PlanComparison           `json:"plan_comparison"`
	BreakEvenAnalysis    BreakEvenAnalysis          `json:"break_even_analysis"`
	SensitivityAnalysis  SensitivityAnalysis        `json:"sensitivity_analysis"`
	InflationImpact      InflationImpact            `json:"inflation_impact"`
}

type EligibilityCheck struct {
	EligibleForCPFLIFE   bool     `json:"eligible_for_cpf_life"`
	MeetsMinimumSum      bool     `json:"meets_minimum_sum"`
	CurrentBRS           float64  `json:"current_brs"`
	CurrentFRS           float64  `json:"current_frs"`
	CurrentERS           float64  `json:"current_ers"`
	RecommendedActions   []string `json:"recommended_actions"`
	EligibilityReasons   []string `json:"eligibility_reasons"`
}

type MonthlyPayouts struct {
	StandardPlan    float64 `json:"standard_plan"`
	BasicPlan       float64 `json:"basic_plan"`
	EscalatingPlan  float64 `json:"escalating_plan"`
	SelectedPlan    float64 `json:"selected_plan"`
	PlanType        string  `json:"plan_type"`
	StartDate       string  `json:"start_date"`
	PayoutFrequency string  `json:"payout_frequency"`
}

type PayoutProjection struct {
	Year                int     `json:"year"`
	Age                 int     `json:"age"`
	MonthlyPayout       float64 `json:"monthly_payout"`
	AnnualPayout        float64 `json:"annual_payout"`
	CumulativePayout    float64 `json:"cumulative_payout"`
	RemainingBalance    float64 `json:"remaining_balance"`
	InflationAdjusted   float64 `json:"inflation_adjusted"`
	RealPurchasingPower float64 `json:"real_purchasing_power"`
}

type BequeathableAmount struct {
	EstimatedBequest     float64 `json:"estimated_bequest"`
	BequestAtAge80       float64 `json:"bequest_at_age_80"`
	BequestAtAge90       float64 `json:"bequest_at_age_90"`
	BequestAtLifeExp     float64 `json:"bequest_at_life_expectancy"`
	BequestProbability   float64 `json:"bequest_probability"`
}

type PlanComparison struct {
	PlanType            string  `json:"plan_type"`
	MonthlyPayout       float64 `json:"monthly_payout"`
	TotalLifetimePayout float64 `json:"total_lifetime_payout"`
	BequestAmount       float64 `json:"bequest_amount"`
	BreakEvenAge        int     `json:"break_even_age"`
	Pros                []string `json:"pros"`
	Cons                []string `json:"cons"`
	RecommendedFor      string  `json:"recommended_for"`
}

type BreakEvenAnalysis struct {
	StandardVsBasic      int `json:"standard_vs_basic"`
	StandardVsEscalating int `json:"standard_vs_escalating"`
	BasicVsEscalating    int `json:"basic_vs_escalating"`
	OptimalAge           int `json:"optimal_age"`
	OptimalPlan          string `json:"optimal_plan"`
}

type SensitivityAnalysis struct {
	LifeExpectancyImpact []LifeExpectancyScenario `json:"life_expectancy_impact"`
	InterestRateImpact   []InterestRateScenario   `json:"interest_rate_impact"`
	InflationImpact      []InflationScenario      `json:"inflation_impact"`
}

type LifeExpectancyScenario struct {
	LifeExpectancy   int     `json:"life_expectancy"`
	TotalPayout      float64 `json:"total_payout"`
	BequestAmount    float64 `json:"bequest_amount"`
	NetOutcome       float64 `json:"net_outcome"`
}

type InterestRateScenario struct {
	InterestRate     float64 `json:"interest_rate"`
	MonthlyPayout    float64 `json:"monthly_payout"`
	TotalPayout      float64 `json:"total_payout"`
	BequestAmount    float64 `json:"bequest_amount"`
}

type InflationScenario struct {
	InflationRate        float64 `json:"inflation_rate"`
	RealMonthlyPayout    float64 `json:"real_monthly_payout"`
	PurchasingPowerAt80  float64 `json:"purchasing_power_at_80"`
	PurchasingPowerAt90  float64 `json:"purchasing_power_at_90"`
}

type InflationImpact struct {
	NominalVsReal        []NominalRealComparison `json:"nominal_vs_real"`
	PurchasingPowerLoss  float64                 `json:"purchasing_power_loss"`
	InflationProtection  string                  `json:"inflation_protection"`
	Recommendations      []string                `json:"recommendations"`
}

type NominalRealComparison struct {
	Year         int     `json:"year"`
	Age          int     `json:"age"`
	NominalValue float64 `json:"nominal_value"`
	RealValue    float64 `json:"real_value"`
	PowerLoss    float64 `json:"power_loss_percent"`
}

// ProjectCPFLIFE calculates comprehensive CPF LIFE projections
func (c *CPFLIFEService) ProjectCPFLIFE(userID uuid.UUID, req CPFLIFEProjectionRequest) (*CPFLIFEProjectionResponse, error) {
	// Get user profile
	var user models.UserProfile
	if err := c.db.Where("id = ?", userID).First(&user).Error; err != nil {
		return nil, errors.New("user not found")
	}

	// For demo purposes, we'll skip CPF account validation

	// Calculate current BRS, FRS, ERS (simplified for demo)
	currentBRS := 99800.0  // 2024 BRS
	currentFRS := 199600.0 // 2024 FRS
	_ = 299400.0 // 2024 ERS (unused for now)

	// Check eligibility
	eligibilityCheck := c.checkCPFLIFEEligibility(&user, req.CPFRAAmount, currentBRS, currentFRS)

	// Calculate monthly payouts for different plans
	monthlyPayouts := c.calculateMonthlyPayouts(req)

	// Generate year-by-year projections
	projections := c.generatePayoutProjections(req, monthlyPayouts.SelectedPlan)

	// Calculate bequeathable amounts
	bequestAmounts := c.calculateBequestAmounts(req, projections)

	// Compare all plans
	planComparison := c.comparePlans(req)

	// Break-even analysis
	breakEven := c.calculateBreakEven(req)

	// Sensitivity analysis
	sensitivity := c.performSensitivityAnalysis(req)

	// Inflation impact analysis
	inflationImpact := c.analyzeInflationImpact(req, projections)

	// Generate recommendations
	recommendations := c.generateCPFLIFERecommendations(&eligibilityCheck, req, planComparison)

	response := &CPFLIFEProjectionResponse{
		EligibilityCheck:    eligibilityCheck,
		MonthlyPayouts:      monthlyPayouts,
		PayoutProjections:   projections,
		BequeathableAmount:  bequestAmounts,
		Recommendations:     recommendations,
		PlanComparison:      planComparison,
		BreakEvenAnalysis:   breakEven,
		SensitivityAnalysis: sensitivity,
		InflationImpact:     inflationImpact,
	}

	return response, nil
}

// GetCPFLIFEQuote gets a quick quote without detailed projections
func (c *CPFLIFEService) GetCPFLIFEQuote(userID uuid.UUID, cpfRAAmount float64, planType string) (*MonthlyPayouts, error) {
	// Get user profile for age
	var user models.UserProfile
	if err := c.db.Where("id = ?", userID).First(&user).Error; err != nil {
		return nil, errors.New("user not found")
	}

	age := user.GetAge()
	if age < 55 {
		return nil, errors.New("CPF LIFE is only available from age 55")
	}

	// Use CPF LIFE calculator for quick quote
	quote := c.cpfLifeCalc.CalculateMonthlyPayout(PayoutRequest{
		RAAmount:      cpfRAAmount,
		Age:           age,
		PlanType:      planType,
		LifeExpectancy: 85, // Default life expectancy
	})

	payouts := &MonthlyPayouts{
		StandardPlan:    quote.StandardPlan,
		BasicPlan:       quote.BasicPlan,
		EscalatingPlan:  quote.EscalatingPlan,
		SelectedPlan:    quote.SelectedPlan,
		PlanType:        planType,
		StartDate:       fmt.Sprintf("%d-%02d-01", time.Now().Year()+max(0, 65-age), 1),
		PayoutFrequency: "Monthly",
	}

	return payouts, nil
}

// OptimizeCPFLIFE recommends optimal CPF LIFE strategy
func (c *CPFLIFEService) OptimizeCPFLIFE(userID uuid.UUID, req CPFLIFEProjectionRequest) (*PlanComparison, error) {
	// Get projections for all plans
	standardReq := req
	standardReq.PlanType = "Standard"
	standardResp, err := c.ProjectCPFLIFE(userID, standardReq)
	if err != nil {
		return nil, err
	}

	basicReq := req
	basicReq.PlanType = "Basic"
	basicResp, err := c.ProjectCPFLIFE(userID, basicReq)
	if err != nil {
		return nil, err
	}

	escalatingReq := req
	escalatingReq.PlanType = "Escalating"
	escalatingResp, err := c.ProjectCPFLIFE(userID, escalatingReq)
	if err != nil {
		return nil, err
	}

	// Determine optimal plan based on user profile and projections
	var optimal *PlanComparison
	maxScore := 0.0

	for _, plan := range []struct {
		name string
		resp *CPFLIFEProjectionResponse
	}{
		{"Standard", standardResp},
		{"Basic", basicResp},
		{"Escalating", escalatingResp},
	} {
		score := c.calculatePlanScore(plan.resp, req)
		for _, comp := range plan.resp.PlanComparison {
			if comp.PlanType == plan.name && score > maxScore {
				maxScore = score
				optimal = &comp
			}
		}
	}

	if optimal == nil {
		return nil, errors.New("unable to determine optimal plan")
	}

	return optimal, nil
}

// checkCPFLIFEEligibility validates CPF LIFE eligibility
func (c *CPFLIFEService) checkCPFLIFEEligibility(user *models.UserProfile, cpfRAAmount, currentBRS, currentFRS float64) EligibilityCheck {
	age := user.GetAge()
	eligible := age >= 55
	meetsMinSum := cpfRAAmount >= currentBRS

	reasons := []string{}
	actions := []string{}

	if !eligible {
		reasons = append(reasons, "Must be at least 55 years old to join CPF LIFE")
		actions = append(actions, fmt.Sprintf("Wait until age 55 (in %d years)", 55-age))
	}

	if !meetsMinSum {
		reasons = append(reasons, fmt.Sprintf("CPF RA amount (%.2f) is below Basic Retirement Sum (%.2f)", cpfRAAmount, currentBRS))
		actions = append(actions, fmt.Sprintf("Top up CPF RA by $%.2f to meet Basic Retirement Sum", currentBRS-cpfRAAmount))
	}

	if cpfRAAmount < currentFRS {
		actions = append(actions, fmt.Sprintf("Consider topping up to Full Retirement Sum ($%.2f) for higher payouts", currentFRS))
	}

	if eligible && meetsMinSum {
		actions = append(actions, "You are eligible for CPF LIFE! Consider your plan options carefully")
	}

	return EligibilityCheck{
		EligibleForCPFLIFE: eligible && meetsMinSum,
		MeetsMinimumSum:    meetsMinSum,
		CurrentBRS:         currentBRS,
		CurrentFRS:         currentFRS,
		CurrentERS:         299400.0, // 2024 ERS
		RecommendedActions: actions,
		EligibilityReasons: reasons,
	}
}

// calculateMonthlyPayouts calculates payouts for all plan types
func (c *CPFLIFEService) calculateMonthlyPayouts(req CPFLIFEProjectionRequest) MonthlyPayouts {
	// Use CPF LIFE calculator
	payout := c.cpfLifeCalc.CalculateMonthlyPayout(PayoutRequest{
		RAAmount:       req.CPFRAAmount,
		Age:            req.CurrentAge,
		PlanType:       req.PlanType,
		LifeExpectancy: req.LifeExpectancy,
	})

	startDate := fmt.Sprintf("%d-%02d-01", time.Now().Year()+(req.RetirementAge-req.CurrentAge), 1)

	return MonthlyPayouts{
		StandardPlan:    payout.StandardPlan,
		BasicPlan:       payout.BasicPlan,
		EscalatingPlan:  payout.EscalatingPlan,
		SelectedPlan:    payout.SelectedPlan,
		PlanType:        req.PlanType,
		StartDate:       startDate,
		PayoutFrequency: "Monthly",
	}
}

// generatePayoutProjections creates year-by-year projections
func (c *CPFLIFEService) generatePayoutProjections(req CPFLIFEProjectionRequest, monthlyPayout float64) []PayoutProjection {
	projections := []PayoutProjection{}

	remainingBalance := req.CPFRAAmount
	cumulativePayout := 0.0

	for year := 0; year <= req.LifeExpectancy-req.RetirementAge; year++ {
		currentAge := req.RetirementAge + year

		// Apply escalation if escalating plan
		currentMonthlyPayout := monthlyPayout
		if req.PlanType == "Escalating" && year > 0 {
			currentMonthlyPayout = monthlyPayout * (1 + float64(year)*0.02) // 2% annual escalation
		}

		annualPayout := currentMonthlyPayout * 12
		cumulativePayout += annualPayout

		// Simplified balance calculation
		if remainingBalance > annualPayout {
			remainingBalance -= annualPayout
		} else {
			remainingBalance = 0
		}

		// Calculate inflation-adjusted values
		inflationAdjusted := currentMonthlyPayout / (1 + req.InflationRate) * float64(year)
		realPurchasingPower := (inflationAdjusted / monthlyPayout) * 100

		projections = append(projections, PayoutProjection{
			Year:                year + 1,
			Age:                 currentAge,
			MonthlyPayout:       currentMonthlyPayout,
			AnnualPayout:        annualPayout,
			CumulativePayout:    cumulativePayout,
			RemainingBalance:    remainingBalance,
			InflationAdjusted:   inflationAdjusted,
			RealPurchasingPower: realPurchasingPower,
		})

		if currentAge >= req.LifeExpectancy {
			break
		}
	}

	return projections
}

// calculateBequestAmounts estimates bequeathable amounts
func (c *CPFLIFEService) calculateBequestAmounts(req CPFLIFEProjectionRequest, projections []PayoutProjection) BequeathableAmount {
	var bequestAt80, bequestAt90, bequestAtLifeExp float64

	for _, proj := range projections {
		switch proj.Age {
		case 80:
			bequestAt80 = proj.RemainingBalance
		case 90:
			bequestAt90 = proj.RemainingBalance
		}
		if proj.Age == req.LifeExpectancy {
			bequestAtLifeExp = proj.RemainingBalance
		}
	}

	// Estimate probability of bequest (simplified)
	bequestProbability := 70.0 // 70% probability of having some bequest
	if req.PlanType == "Basic" {
		bequestProbability = 85.0 // Higher bequest probability
	} else if req.PlanType == "Escalating" {
		bequestProbability = 55.0 // Lower bequest probability
	}

	return BequeathableAmount{
		EstimatedBequest:   bequestAtLifeExp,
		BequestAtAge80:     bequestAt80,
		BequestAtAge90:     bequestAt90,
		BequestAtLifeExp:   bequestAtLifeExp,
		BequestProbability: bequestProbability,
	}
}

// comparePlans compares all CPF LIFE plan types
func (c *CPFLIFEService) comparePlans(req CPFLIFEProjectionRequest) []PlanComparison {
	plans := []PlanComparison{}

	for _, planType := range []string{"Standard", "Basic", "Escalating"} {
		tempReq := req
		tempReq.PlanType = planType

		payouts := c.calculateMonthlyPayouts(tempReq)
		projections := c.generatePayoutProjections(tempReq, payouts.SelectedPlan)

		totalLifetimePayout := 0.0
		for _, proj := range projections {
			totalLifetimePayout += proj.AnnualPayout
		}

		var bequestAmount float64
		if len(projections) > 0 {
			bequestAmount = projections[len(projections)-1].RemainingBalance
		}

		var pros, cons []string
		var recommendedFor string

		switch planType {
		case "Standard":
			pros = []string{"Balanced approach", "Moderate bequest protection", "Predictable payouts"}
			cons = []string{"No payout escalation", "Moderate initial payout"}
			recommendedFor = "Most people seeking balanced income and bequest"
		case "Basic":
			pros = []string{"Highest bequest amount", "Lower monthly commitment"}
			cons = []string{"Lowest monthly payout", "May not cover living expenses"}
			recommendedFor = "People with other retirement income sources"
		case "Escalating":
			pros = []string{"Inflation protection", "Higher payouts in later years"}
			cons = []string{"Lower initial payouts", "Reduced bequest amount"}
			recommendedFor = "People concerned about inflation and longevity"
		}

		plans = append(plans, PlanComparison{
			PlanType:            planType,
			MonthlyPayout:       payouts.SelectedPlan,
			TotalLifetimePayout: totalLifetimePayout,
			BequestAmount:       bequestAmount,
			BreakEvenAge:        c.calculateBreakEvenAge(tempReq, payouts.SelectedPlan),
			Pros:                pros,
			Cons:                cons,
			RecommendedFor:      recommendedFor,
		})
	}

	return plans
}

// calculateBreakEven performs break-even analysis
func (c *CPFLIFEService) calculateBreakEven(req CPFLIFEProjectionRequest) BreakEvenAnalysis {
	// Simplified break-even calculation
	return BreakEvenAnalysis{
		StandardVsBasic:      82, // Age where Standard overtakes Basic in total payout
		StandardVsEscalating: 79, // Age where Escalating overtakes Standard
		BasicVsEscalating:    77, // Age where Escalating overtakes Basic
		OptimalAge:           req.LifeExpectancy,
		OptimalPlan:          "Standard", // Default recommendation
	}
}

// performSensitivityAnalysis analyzes sensitivity to key variables
func (c *CPFLIFEService) performSensitivityAnalysis(req CPFLIFEProjectionRequest) SensitivityAnalysis {
	lifeExpScenarios := []LifeExpectancyScenario{}
	interestScenarios := []InterestRateScenario{}
	inflationScenarios := []InflationScenario{}

	// Life expectancy scenarios
	for _, lifeExp := range []int{75, 80, 85, 90, 95} {
		tempReq := req
		tempReq.LifeExpectancy = lifeExp

		payouts := c.calculateMonthlyPayouts(tempReq)
		projections := c.generatePayoutProjections(tempReq, payouts.SelectedPlan)

		totalPayout := 0.0
		var bequestAmount float64
		for _, proj := range projections {
			totalPayout += proj.AnnualPayout
		}
		if len(projections) > 0 {
			bequestAmount = projections[len(projections)-1].RemainingBalance
		}

		lifeExpScenarios = append(lifeExpScenarios, LifeExpectancyScenario{
			LifeExpectancy: lifeExp,
			TotalPayout:    totalPayout,
			BequestAmount:  bequestAmount,
			NetOutcome:     totalPayout + bequestAmount - req.CPFRAAmount,
		})
	}

	// Interest rate scenarios
	for _, rate := range []float64{0.02, 0.025, 0.03, 0.035, 0.04} {
		tempReq := req
		tempReq.InterestRate = rate

		payouts := c.calculateMonthlyPayouts(tempReq)
		projections := c.generatePayoutProjections(tempReq, payouts.SelectedPlan)

		totalPayout := 0.0
		var bequestAmount float64
		for _, proj := range projections {
			totalPayout += proj.AnnualPayout
		}
		if len(projections) > 0 {
			bequestAmount = projections[len(projections)-1].RemainingBalance
		}

		interestScenarios = append(interestScenarios, InterestRateScenario{
			InterestRate:  rate,
			MonthlyPayout: payouts.SelectedPlan,
			TotalPayout:   totalPayout,
			BequestAmount: bequestAmount,
		})
	}

	// Inflation scenarios
	for _, inflation := range []float64{0.015, 0.02, 0.025, 0.03, 0.035} {
		tempReq := req
		tempReq.InflationRate = inflation

		payouts := c.calculateMonthlyPayouts(tempReq)
		_ = c.generatePayoutProjections(tempReq, payouts.SelectedPlan) // Unused for now

		realPayout := payouts.SelectedPlan
		powerAt80 := realPayout / (1 + inflation) * 15 // 15 years of inflation
		powerAt90 := realPayout / (1 + inflation) * 25 // 25 years of inflation

		inflationScenarios = append(inflationScenarios, InflationScenario{
			InflationRate:       inflation,
			RealMonthlyPayout:   realPayout,
			PurchasingPowerAt80: powerAt80,
			PurchasingPowerAt90: powerAt90,
		})
	}

	return SensitivityAnalysis{
		LifeExpectancyImpact: lifeExpScenarios,
		InterestRateImpact:   interestScenarios,
		InflationImpact:      inflationScenarios,
	}
}

// analyzeInflationImpact analyzes long-term inflation impact
func (c *CPFLIFEService) analyzeInflationImpact(req CPFLIFEProjectionRequest, projections []PayoutProjection) InflationImpact {
	comparisons := []NominalRealComparison{}

	for _, proj := range projections {
		if proj.Year <= 30 { // Limit to 30 years
			powerLoss := ((proj.MonthlyPayout - proj.InflationAdjusted) / proj.MonthlyPayout) * 100

			comparisons = append(comparisons, NominalRealComparison{
				Year:         proj.Year,
				Age:          proj.Age,
				NominalValue: proj.MonthlyPayout,
				RealValue:    proj.InflationAdjusted,
				PowerLoss:    powerLoss,
			})
		}
	}

	// Calculate total purchasing power loss over lifetime
	totalPowerLoss := 0.0
	if len(comparisons) > 0 {
		totalPowerLoss = comparisons[len(comparisons)-1].PowerLoss
	}

	var inflationProtection string
	if req.PlanType == "Escalating" {
		inflationProtection = "Partial protection through escalating payouts"
	} else {
		inflationProtection = "No built-in inflation protection"
	}

	recommendations := []string{
		"Consider the Escalating plan for better inflation protection",
		"Supplement CPF LIFE with other inflation-hedged investments",
		"Review and adjust your retirement budget regularly",
	}

	return InflationImpact{
		NominalVsReal:       comparisons,
		PurchasingPowerLoss: totalPowerLoss,
		InflationProtection: inflationProtection,
		Recommendations:     recommendations,
	}
}

// generateCPFLIFERecommendations provides personalized recommendations
func (c *CPFLIFEService) generateCPFLIFERecommendations(eligibility *EligibilityCheck, req CPFLIFEProjectionRequest, plans []PlanComparison) []string {
	recommendations := []string{}

	if !eligibility.EligibleForCPFLIFE {
		recommendations = append(recommendations, eligibility.RecommendedActions...)
		return recommendations
	}

	// General recommendations
	recommendations = append(recommendations, "CPF LIFE provides longevity insurance - you cannot outlive your payouts")

	// Plan-specific recommendations
	if req.LifeExpectancy > 85 {
		recommendations = append(recommendations, "Consider the Escalating plan due to your longer life expectancy")
	}

	if req.CPFRAAmount > eligibility.CurrentFRS {
		recommendations = append(recommendations, "You have above FRS - consider the Standard plan for balanced benefits")
	}

	if req.IncludeBequest {
		recommendations = append(recommendations, "If bequest is important, the Basic plan preserves more for your beneficiaries")
	}

	if req.InflationRate > 0.025 {
		recommendations = append(recommendations, "With higher inflation expectations, the Escalating plan provides better protection")
	}

	// Health-based recommendations
	if req.HealthStatus == "Poor" {
		recommendations = append(recommendations, "Consider the Basic plan if you have health concerns and want to preserve bequest")
	} else if req.HealthStatus == "Good" {
		recommendations = append(recommendations, "With good health, you may benefit from higher lifetime payouts with Standard or Escalating plans")
	}

	// Spouse considerations
	if req.SpouseAge != nil && req.SpouseCPFRAAmount != nil {
		recommendations = append(recommendations, "Coordinate CPF LIFE plans with your spouse for optimal household income")
	}

	return recommendations
}

// Helper functions
func (c *CPFLIFEService) calculateBreakEvenAge(req CPFLIFEProjectionRequest, monthlyPayout float64) int {
	// Simplified break-even calculation
	totalContribution := req.CPFRAAmount
	annualPayout := monthlyPayout * 12

	if annualPayout <= 0 {
		return req.LifeExpectancy
	}

	breakEvenYears := int(totalContribution / annualPayout)
	return req.RetirementAge + breakEvenYears
}

func (c *CPFLIFEService) calculatePlanScore(resp *CPFLIFEProjectionResponse, req CPFLIFEProjectionRequest) float64 {
	// Simplified scoring algorithm
	score := 0.0

	// Factor in monthly payout (40% weight)
	score += resp.MonthlyPayouts.SelectedPlan * 0.4

	// Factor in bequest amount (30% weight) if user cares about bequest
	if req.IncludeBequest {
		score += resp.BequeathableAmount.EstimatedBequest * 0.0003 // Scale down
	}

	// Factor in inflation protection (30% weight)
	if req.PlanType == "Escalating" {
		score += 100 // Bonus for inflation protection
	}

	return score
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}