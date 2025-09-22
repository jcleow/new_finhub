package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// CalculationsHandler handles calculation-related HTTP requests
type CalculationsHandler struct{}

// NewCalculationsHandler creates a new calculations handler
func NewCalculationsHandler() *CalculationsHandler {
	return &CalculationsHandler{}
}

// CPF Calculation Input structures
type CPFCalculationInput struct {
	MonthlySalary    float64 `json:"monthly_salary"`
	Age              int     `json:"age"`
	RetirementAge    int     `json:"retirement_age"`
	CurrentOA        float64 `json:"current_oa"`
	CurrentSA        float64 `json:"current_sa"`
	CurrentMA        float64 `json:"current_ma"`
	BonusMonths      float64 `json:"bonus_months"`
	SalaryIncreaseRate float64 `json:"salary_increase_rate"`
}

type CPFProjectionResult struct {
	ProjectionData []ProjectionDataPoint `json:"projection_data"`
	TotalBalance   float64               `json:"total_balance"`
	OABalance      float64               `json:"oa_balance"`
	SABalance      float64               `json:"sa_balance"`
	MABalance      float64               `json:"ma_balance"`
}

type ProjectionDataPoint struct {
	Age                    int     `json:"age"`
	TotalBalance          float64 `json:"total_balance"`
	OABalance             float64 `json:"oa_balance"`
	SABalance             float64 `json:"sa_balance"`
	MABalance             float64 `json:"ma_balance"`
	CumulativeContributions float64 `json:"cumulative_contributions"`
	CumulativeInterest     float64 `json:"cumulative_interest"`
}

// Housing Calculation Input structures
type HousingAffordabilityInput struct {
	MonthlySalary       float64 `json:"monthly_salary"`
	SpouseSalary        float64 `json:"spouse_salary"`
	MonthlyDebts        float64 `json:"monthly_debts"`
	PropertyPrice       float64 `json:"property_price"`
	LoanTenure          int     `json:"loan_tenure"`
	InterestRate        float64 `json:"interest_rate"`
	DownPaymentPercent  float64 `json:"down_payment_percent"`
	CPFOABalance        float64 `json:"cpf_oa_balance"`
	SpouseCPFOABalance  float64 `json:"spouse_cpf_oa_balance"`
	PropertyType        string  `json:"property_type"`
	IsFirstTime         bool    `json:"is_first_time"`
}

type HousingAffordabilityResult struct {
	MaxAffordablePrice  float64 `json:"max_affordable_price"`
	MonthlyRepayment    float64 `json:"monthly_repayment"`
	MSRCompliant        bool    `json:"msr_compliant"`
	TDSRCompliant       bool    `json:"tdsr_compliant"`
	LTVRatio            float64 `json:"ltv_ratio"`
	CPFUsage            CPFUsageBreakdown `json:"cpf_usage"`
	EligibilityStatus   string  `json:"eligibility_status"`
	Recommendations     []string `json:"recommendations"`
}

type CPFUsageBreakdown struct {
	DownPayment     float64 `json:"down_payment"`
	MonthlyPayment  float64 `json:"monthly_payment"`
	RemainingOA     float64 `json:"remaining_oa"`
}

// CPF LIFE Calculation Input structures
type CPFLifeInput struct {
	CurrentSABalance   float64 `json:"current_sa_balance"`
	Age               int     `json:"age"`
	RetirementAge     int     `json:"retirement_age"`
	PayoutScheme      string  `json:"payout_scheme"`
	BequeathAmount    float64 `json:"bequeath_amount"`
	MonthlySalary     float64 `json:"monthly_salary"`
}

type CPFLifeResult struct {
	MonthlyPayout      float64 `json:"monthly_payout"`
	PayoutProjection   []PayoutDataPoint `json:"payout_projection"`
	TotalPayout        float64 `json:"total_payout"`
	BequeathAmount     float64 `json:"bequeath_amount"`
	BreakEvenAge       int     `json:"break_even_age"`
	PremiumAmount      float64 `json:"premium_amount"`
}

type PayoutDataPoint struct {
	Age           int     `json:"age"`
	MonthlyPayout float64 `json:"monthly_payout"`
	AnnualPayout  float64 `json:"annual_payout"`
	CumulativePayout float64 `json:"cumulative_payout"`
}

// CalculateCPFProjection handles CPF projection calculations
func (h *CalculationsHandler) CalculateCPFProjection(c *gin.Context) {
	var input CPFCalculationInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Calculate CPF projections with proper rates and contribution logic
	projectionData := []ProjectionDataPoint{}

	// Current balances
	currentOA := input.CurrentOA
	currentSA := input.CurrentSA
	currentMA := input.CurrentMA

	// Interest rates for 2024
	oaRate := 0.025  // 2.5%
	saRate := 0.04   // 4.0%
	maRate := 0.04   // 4.0%

	// Contribution rates
	employeeRate := 0.20
	employerRate := 0.17
	totalContributionRate := employeeRate + employerRate

	cumulativeContributions := 0.0
	cumulativeInterest := 0.0
	currentSalary := input.MonthlySalary

	for age := input.Age; age <= input.RetirementAge; age++ {
		// Calculate annual contributions
		annualSalary := currentSalary * 12
		if input.BonusMonths > 0 {
			annualSalary += currentSalary * input.BonusMonths
		}

		// CPF contribution caps and allocation logic
		var oaContribution, saContribution, maContribution float64

		if age <= 35 {
			// Full contribution to OA, SA, MA
			totalContribution := annualSalary * totalContributionRate
			oaContribution = totalContribution * 0.6216  // 62.16%
			saContribution = totalContribution * 0.1892  // 18.92%
			maContribution = totalContribution * 0.1892  // 18.92%
		} else if age <= 45 {
			// Slightly higher SA allocation
			totalContribution := annualSalary * totalContributionRate
			oaContribution = totalContribution * 0.5946  // 59.46%
			saContribution = totalContribution * 0.2162  // 21.62%
			maContribution = totalContribution * 0.1892  // 18.92%
		} else if age <= 50 {
			// Higher SA allocation for retirement preparation
			totalContribution := annualSalary * totalContributionRate
			oaContribution = totalContribution * 0.5946  // 59.46%
			saContribution = totalContribution * 0.2432  // 24.32%
			maContribution = totalContribution * 0.1622  // 16.22%
		} else {
			// Reduced contribution rates for older workers
			contributionRate := 0.26 // Reduced rate
			totalContribution := annualSalary * contributionRate
			oaContribution = totalContribution * 0.4423  // 44.23%
			saContribution = totalContribution * 0.4038  // 40.38%
			maContribution = totalContribution * 0.1539  // 15.39%
		}

		// Apply interest
		oaInterest := currentOA * oaRate
		saInterest := currentSA * saRate
		maInterest := currentMA * maRate

		// Update balances
		currentOA += oaContribution + oaInterest
		currentSA += saContribution + saInterest
		currentMA += maContribution + maInterest

		// Track cumulative values
		cumulativeContributions += oaContribution + saContribution + maContribution
		cumulativeInterest += oaInterest + saInterest + maInterest

		projectionData = append(projectionData, ProjectionDataPoint{
			Age:                    age,
			TotalBalance:          currentOA + currentSA + currentMA,
			OABalance:             currentOA,
			SABalance:             currentSA,
			MABalance:             currentMA,
			CumulativeContributions: cumulativeContributions,
			CumulativeInterest:     cumulativeInterest,
		})

		// Apply salary increase
		if input.SalaryIncreaseRate > 0 {
			currentSalary *= (1 + input.SalaryIncreaseRate)
		}
	}

	result := CPFProjectionResult{
		ProjectionData: projectionData,
		TotalBalance:   currentOA + currentSA + currentMA,
		OABalance:      currentOA,
		SABalance:      currentSA,
		MABalance:      currentMA,
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "CPF projection calculated successfully",
		"data":    result,
	})
}

// CalculateHousingAffordability handles housing affordability calculations
func (h *CalculationsHandler) CalculateHousingAffordability(c *gin.Context) {
	var input HousingAffordabilityInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Calculate combined monthly income
	combinedIncome := input.MonthlySalary + input.SpouseSalary

	// MSR (Mortgage Servicing Ratio) - 30% of gross monthly income
	msrLimit := combinedIncome * 0.30

	// TDSR (Total Debt Servicing Ratio) - 60% of gross monthly income
	tdsr := (input.MonthlyDebts) / combinedIncome
	tdsr = tdsr * 100 // Convert to percentage

	// Calculate loan amount
	loanAmount := input.PropertyPrice * (1 - input.DownPaymentPercent/100)

	// Calculate monthly repayment using loan formula
	monthlyRate := input.InterestRate / 100 / 12
	numPayments := float64(input.LoanTenure * 12)

	var monthlyRepayment float64
	if monthlyRate > 0 {
		monthlyRepayment = loanAmount * (monthlyRate * (1 + monthlyRate) * numPayments) / (((1 + monthlyRate) * numPayments) - 1)
	} else {
		monthlyRepayment = loanAmount / numPayments
	}

	// Calculate maximum affordable price based on MSR
	maxMonthlyPayment := msrLimit
	var maxAffordablePrice float64

	if monthlyRate > 0 {
		maxLoanAmount := maxMonthlyPayment * (((1 + monthlyRate) * numPayments) - 1) / (monthlyRate * (1 + monthlyRate) * numPayments)
		maxAffordablePrice = maxLoanAmount / (1 - input.DownPaymentPercent/100)
	} else {
		maxLoanAmount := maxMonthlyPayment * numPayments
		maxAffordablePrice = maxLoanAmount / (1 - input.DownPaymentPercent/100)
	}

	// Check compliance
	msrCompliant := monthlyRepayment <= msrLimit
	tdsr += (monthlyRepayment / combinedIncome) * 100
	tdsrCompliant := tdsr <= 60.0

	// Calculate LTV ratio
	ltvRatio := (loanAmount / input.PropertyPrice) * 100

	// Calculate CPF usage
	downPaymentAmount := input.PropertyPrice * (input.DownPaymentPercent / 100)
	cpfDownPayment := min(downPaymentAmount, input.CPFOABalance + input.SpouseCPFOABalance)
	cpfMonthlyPayment := min(monthlyRepayment * 0.6, (input.CPFOABalance + input.SpouseCPFOABalance) / (float64(input.LoanTenure * 12))) // Estimate monthly CPF usage
	remainingOA := (input.CPFOABalance + input.SpouseCPFOABalance) - cpfDownPayment

	cpfUsage := CPFUsageBreakdown{
		DownPayment:    cpfDownPayment,
		MonthlyPayment: cpfMonthlyPayment,
		RemainingOA:    remainingOA,
	}

	// Determine eligibility status
	var eligibilityStatus string
	var recommendations []string

	if msrCompliant && tdsrCompliant && ltvRatio <= 75 {
		eligibilityStatus = "Eligible"
		recommendations = append(recommendations, "You meet all requirements for housing loan approval")
	} else {
		eligibilityStatus = "Requires Review"
		if !msrCompliant {
			recommendations = append(recommendations, "Monthly repayment exceeds 30% MSR limit - consider a lower property price or higher down payment")
		}
		if !tdsrCompliant {
			recommendations = append(recommendations, "Total debt servicing ratio exceeds 60% - consider reducing existing debts")
		}
		if ltvRatio > 75 {
			recommendations = append(recommendations, "Loan-to-Value ratio exceeds 75% - increase your down payment")
		}
	}

	if input.PropertyType == "private" && input.IsFirstTime {
		recommendations = append(recommendations, "As a first-time buyer, consider HDB resale or new BTO options for better affordability")
	}

	result := HousingAffordabilityResult{
		MaxAffordablePrice: maxAffordablePrice,
		MonthlyRepayment:   monthlyRepayment,
		MSRCompliant:       msrCompliant,
		TDSRCompliant:      tdsrCompliant,
		LTVRatio:          ltvRatio,
		CPFUsage:          cpfUsage,
		EligibilityStatus: eligibilityStatus,
		Recommendations:   recommendations,
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Housing affordability calculated successfully",
		"data":    result,
	})
}

// CalculateCPFLife handles CPF LIFE payout calculations
func (h *CalculationsHandler) CalculateCPFLife(c *gin.Context) {
	var input CPFLifeInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// CPF LIFE calculation logic
	var monthlyPayout float64
	var premiumAmount float64

	// Simplified CPF LIFE calculation based on current SA balance and age
	lifeExpectancy := 85 // Assume life expectancy of 85
	payoutYears := lifeExpectancy - input.RetirementAge

	// Different payout schemes
	switch input.PayoutScheme {
	case "standard":
		// Standard Plan - balanced payout and bequest
		premiumAmount = input.CurrentSABalance * 0.95
		monthlyPayout = premiumAmount / float64(payoutYears * 12) * 1.1 // 10% bonus for pooling
	case "income":
		// Income Plan - higher payout, lower bequest
		premiumAmount = input.CurrentSABalance * 0.98
		monthlyPayout = premiumAmount / float64(payoutYears * 12) * 1.15 // 15% bonus for higher risk
	case "basic":
		// Basic Plan - lower payout, higher bequest
		premiumAmount = input.CurrentSABalance * 0.85
		monthlyPayout = premiumAmount / float64(payoutYears * 12) * 1.05 // 5% bonus
	default:
		premiumAmount = input.CurrentSABalance * 0.95
		monthlyPayout = premiumAmount / float64(payoutYears * 12) * 1.1
	}

	// Calculate break-even age (when total payouts equal premium)
	breakEvenMonths := premiumAmount / monthlyPayout
	breakEvenAge := input.RetirementAge + int(breakEvenMonths/12)

	// Generate payout projection
	payoutProjection := []PayoutDataPoint{}
	cumulativePayout := 0.0

	for age := input.RetirementAge; age <= lifeExpectancy; age++ {
		annualPayout := monthlyPayout * 12
		cumulativePayout += annualPayout

		payoutProjection = append(payoutProjection, PayoutDataPoint{
			Age:              age,
			MonthlyPayout:    monthlyPayout,
			AnnualPayout:     annualPayout,
			CumulativePayout: cumulativePayout,
		})
	}

	// Calculate bequest amount (simplified)
	bequeathAmount := input.CurrentSABalance - premiumAmount + input.BequeathAmount

	result := CPFLifeResult{
		MonthlyPayout:    monthlyPayout,
		PayoutProjection: payoutProjection,
		TotalPayout:      cumulativePayout,
		BequeathAmount:   bequeathAmount,
		BreakEvenAge:     breakEvenAge,
		PremiumAmount:    premiumAmount,
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "CPF LIFE calculation completed successfully",
		"data":    result,
	})
}

// Helper function for min
func min(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}