package cpflife

import (
	"errors"
	"github.com/shopspring/decimal"
)

// CPFLifeCalculatorImpl implements the CPFLifeCalculator interface
type CPFLifeCalculatorImpl struct {
	plans         map[CPFLifePlan]CPFLifePlanDetails
	payoutRates   map[CPFLifePlan]PayoutRates
	minBalances   map[CPFLifePlan]decimal.Decimal
}

// NewCPFLifeCalculator creates a new CPF LIFE calculator instance
func NewCPFLifeCalculator() CPFLifeCalculator {
	calc := &CPFLifeCalculatorImpl{
		plans:       initializeCPFLifePlans(),
		payoutRates: initializePayoutRates(),
		minBalances: initializeMinBalances(),
	}
	return calc
}

// initializeCPFLifePlans sets up the three CPF LIFE plan details
func initializeCPFLifePlans() map[CPFLifePlan]CPFLifePlanDetails {
	return map[CPFLifePlan]CPFLifePlanDetails{
		StandardPlan: {
			Name:        "Standard Plan",
			Description: "Provides higher monthly payouts with a lower bequest",
			MinAge:      65,
			MaxAge:      95,
			Features: []string{
				"Higher monthly payouts",
				"Lower bequest amount",
				"Suitable for those who prioritize income over inheritance",
			},
		},
		BasicPlan: {
			Name:        "Basic Plan",
			Description: "Provides lower monthly payouts with a higher bequest",
			MinAge:      65,
			MaxAge:      95,
			Features: []string{
				"Lower monthly payouts",
				"Higher bequest amount",
				"Suitable for those who want to leave more for beneficiaries",
			},
		},
		EscalatePlan: {
			Name:        "Escalating Plan",
			Description: "Provides payouts that increase over time with moderate bequest",
			MinAge:      65,
			MaxAge:      95,
			Features: []string{
				"Payouts increase by 2% annually",
				"Moderate bequest amount",
				"Suitable for those concerned about inflation",
			},
		},
	}
}

// initializePayoutRates sets up payout rates for different plans and ages
func initializePayoutRates() map[CPFLifePlan]PayoutRates {
	return map[CPFLifePlan]PayoutRates{
		StandardPlan: {
			BaseRate:      decimal.NewFromFloat(0.065), // 6.5% annual payout rate
			AgeAdjustment: decimal.NewFromFloat(0.001), // 0.1% increase per year after 65
			GenderAdjustment: map[Gender]decimal.Decimal{
				Male:   decimal.Zero,
				Female: decimal.NewFromFloat(-0.002), // 0.2% lower for females (longer life expectancy)
			},
		},
		BasicPlan: {
			BaseRate:      decimal.NewFromFloat(0.055), // 5.5% annual payout rate
			AgeAdjustment: decimal.NewFromFloat(0.001),
			GenderAdjustment: map[Gender]decimal.Decimal{
				Male:   decimal.Zero,
				Female: decimal.NewFromFloat(-0.002),
			},
		},
		EscalatePlan: {
			BaseRate:      decimal.NewFromFloat(0.045), // 4.5% initial rate, escalates 2% annually
			AgeAdjustment: decimal.NewFromFloat(0.001),
			GenderAdjustment: map[Gender]decimal.Decimal{
				Male:   decimal.Zero,
				Female: decimal.NewFromFloat(-0.002),
			},
		},
	}
}

// initializeMinBalances sets up minimum CPF LIFE balances required
func initializeMinBalances() map[CPFLifePlan]decimal.Decimal {
	return map[CPFLifePlan]decimal.Decimal{
		StandardPlan: decimal.NewFromInt(60000),  // $60,000 minimum
		BasicPlan:    decimal.NewFromInt(60000),  // $60,000 minimum
		EscalatePlan: decimal.NewFromInt(60000),  // $60,000 minimum
	}
}

// GetCPFLifePlans returns details of all available CPF LIFE plans
func (c *CPFLifeCalculatorImpl) GetCPFLifePlans() map[CPFLifePlan]CPFLifePlanDetails {
	return c.plans
}

// GetPayoutRates returns payout rates for all plans
func (c *CPFLifeCalculatorImpl) GetPayoutRates() map[CPFLifePlan]PayoutRates {
	return c.payoutRates
}

// GetMinimumBalance returns the minimum balance required for CPF LIFE
func (c *CPFLifeCalculatorImpl) GetMinimumBalance(plan CPFLifePlan) decimal.Decimal {
	if balance, exists := c.minBalances[plan]; exists {
		return balance
	}
	return decimal.NewFromInt(60000) // Default minimum
}

// CalculateMonthlyPayout calculates monthly CPF LIFE payout for a given plan
func (c *CPFLifeCalculatorImpl) CalculateMonthlyPayout(input CPFLifeCalculationInput) CPFLifePayoutResult {
	// Get payout rates for the selected plan
	payoutRates, exists := c.payoutRates[input.Plan]
	if !exists {
		payoutRates = c.payoutRates[StandardPlan] // Default to Standard Plan
	}

	// Calculate age adjustment (years beyond 65)
	ageBonus := decimal.Zero
	if input.Age > 65 {
		yearsAfter65 := input.Age - 65
		ageBonus = payoutRates.AgeAdjustment.Mul(decimal.NewFromInt(int64(yearsAfter65)))
	}

	// Apply gender adjustment
	genderAdjustment := decimal.Zero
	if adjustment, exists := payoutRates.GenderAdjustment[input.Gender]; exists {
		genderAdjustment = adjustment
	}

	// Calculate effective payout rate
	effectiveRate := payoutRates.BaseRate.Add(ageBonus).Add(genderAdjustment)

	// Ensure minimum balance requirement is met
	minBalance := c.GetMinimumBalance(input.Plan)
	usableBalance := input.CPFBalance
	if usableBalance.LessThan(minBalance) {
		usableBalance = decimal.Zero // Cannot join CPF LIFE if below minimum
	}

	// Calculate annual payout
	annualPayout := usableBalance.Mul(effectiveRate)

	// Calculate monthly payout
	monthlyPayout := annualPayout.Div(decimal.NewFromInt(12))

	// Calculate bequest amount (varies by plan)
	bequestAmount := c.calculateBequest(input.Plan, usableBalance, input.Age)

	return CPFLifePayoutResult{
		Plan:                input.Plan,
		CPFBalance:          input.CPFBalance.Round(2),
		UsableBalance:       usableBalance.Round(2),
		EffectiveRate:       effectiveRate.Mul(decimal.NewFromInt(100)).Round(4), // Convert to percentage
		MonthlyPayout:       monthlyPayout.Round(2),
		AnnualPayout:        annualPayout.Round(2),
		BequestAmount:       bequestAmount.Round(2),
		MeetsMinimum:        input.CPFBalance.GreaterThanOrEqual(minBalance),
		MinimumRequired:     minBalance,
	}
}

// CompareCPFLifePlans compares all three CPF LIFE plans for the same input
func (c *CPFLifeCalculatorImpl) CompareCPFLifePlans(input CPFLifeComparisonInput) CPFLifeComparisonResult {
	plans := []CPFLifePlan{StandardPlan, BasicPlan, EscalatePlan}
	comparisons := make(map[CPFLifePlan]CPFLifePayoutResult)

	for _, plan := range plans {
		calcInput := CPFLifeCalculationInput{
			CPFBalance: input.CPFBalance,
			Age:        input.Age,
			Gender:     input.Gender,
			Plan:       plan,
		}
		comparisons[plan] = c.CalculateMonthlyPayout(calcInput)
	}

	// Find best plan for income
	bestForIncome := StandardPlan
	highestPayout := comparisons[StandardPlan].MonthlyPayout
	for plan, result := range comparisons {
		if result.MonthlyPayout.GreaterThan(highestPayout) {
			highestPayout = result.MonthlyPayout
			bestForIncome = plan
		}
	}

	// Find best plan for bequest
	bestForBequest := BasicPlan
	highestBequest := comparisons[BasicPlan].BequestAmount
	for plan, result := range comparisons {
		if result.BequestAmount.GreaterThan(highestBequest) {
			highestBequest = result.BequestAmount
			bestForBequest = plan
		}
	}

	return CPFLifeComparisonResult{
		CPFBalance:      input.CPFBalance.Round(2),
		Age:             input.Age,
		Gender:          input.Gender,
		PlanComparisons: comparisons,
		BestForIncome:   bestForIncome,
		BestForBequest:  bestForBequest,
		Recommendations: c.generateRecommendations(comparisons, input),
	}
}

// ProjectCPFLifePayouts projects CPF LIFE payouts over time
func (c *CPFLifeCalculatorImpl) ProjectCPFLifePayouts(input CPFLifeProjectionInput) []CPFLifeProjectionResult {
	results := make([]CPFLifeProjectionResult, input.YearsToProject)

	currentBalance := input.CPFBalance
	currentAge := input.Age

	for year := 0; year < input.YearsToProject; year++ {
		// Calculate payout for this year
		calcInput := CPFLifeCalculationInput{
			CPFBalance: currentBalance,
			Age:        currentAge,
			Gender:     input.Gender,
			Plan:       input.Plan,
		}

		payoutResult := c.CalculateMonthlyPayout(calcInput)

		// For Escalating Plan, increase payout by 2% annually
		monthlyPayout := payoutResult.MonthlyPayout
		if input.Plan == EscalatePlan && year > 0 {
			escalationFactor := decimal.NewFromFloat(1.02).Pow(decimal.NewFromInt(int64(year)))
			monthlyPayout = payoutResult.MonthlyPayout.Mul(escalationFactor)
		}

		annualPayout := monthlyPayout.Mul(decimal.NewFromInt(12))

		// Calculate remaining balance (simplified - actual CPF LIFE doesn't deplete)
		// In reality, CPF LIFE provides lifelong payouts regardless of balance
		remainingBalance := currentBalance

		results[year] = CPFLifeProjectionResult{
			Year:              year + 1,
			Age:               currentAge,
			MonthlyPayout:     monthlyPayout.Round(2),
			AnnualPayout:      annualPayout.Round(2),
			RemainingBalance:  remainingBalance.Round(2),
			CumulativePayouts: c.calculateCumulativePayouts(results, year, annualPayout),
		}

		currentAge++
	}

	return results
}

// calculateBequest calculates bequest amount based on plan and balance
func (c *CPFLifeCalculatorImpl) calculateBequest(plan CPFLifePlan, balance decimal.Decimal, age int) decimal.Decimal {
	switch plan {
	case StandardPlan:
		// Standard Plan: Lower bequest, approximately 40% of balance
		return balance.Mul(decimal.NewFromFloat(0.40))
	case BasicPlan:
		// Basic Plan: Higher bequest, approximately 70% of balance
		return balance.Mul(decimal.NewFromFloat(0.70))
	case EscalatePlan:
		// Escalating Plan: Moderate bequest, approximately 55% of balance
		return balance.Mul(decimal.NewFromFloat(0.55))
	default:
		return balance.Mul(decimal.NewFromFloat(0.50))
	}
}

// generateRecommendations provides personalized recommendations
func (c *CPFLifeCalculatorImpl) generateRecommendations(comparisons map[CPFLifePlan]CPFLifePayoutResult, input CPFLifeComparisonInput) []string {
	recommendations := []string{}

	standardPayout := comparisons[StandardPlan].MonthlyPayout
	basicPayout := comparisons[BasicPlan].MonthlyPayout

	payoutDifference := standardPayout.Sub(basicPayout)

	if input.Age < 70 {
		recommendations = append(recommendations, "Consider the Escalating Plan if concerned about inflation over a long retirement")
	}

	if payoutDifference.GreaterThan(decimal.NewFromInt(100)) {
		recommendations = append(recommendations, "Standard Plan provides significantly higher monthly income")
	}

	recommendations = append(recommendations, "Basic Plan is suitable if leaving an inheritance is important")
	recommendations = append(recommendations, "Standard Plan maximizes retirement income")

	return recommendations
}

// calculateCumulativePayouts calculates total payouts received so far
func (c *CPFLifeCalculatorImpl) calculateCumulativePayouts(results []CPFLifeProjectionResult, currentYear int, currentAnnualPayout decimal.Decimal) decimal.Decimal {
	cumulative := decimal.Zero

	// Add payouts from previous years
	for i := 0; i < currentYear; i++ {
		cumulative = cumulative.Add(results[i].AnnualPayout)
	}

	// Add current year payout
	cumulative = cumulative.Add(currentAnnualPayout)

	return cumulative.Round(2)
}

// ValidateInput validates the CPF LIFE calculation input
func (c *CPFLifeCalculatorImpl) ValidateInput(input CPFLifeCalculationInput) error {
	if input.CPFBalance.LessThan(decimal.Zero) {
		return errors.New("CPF balance cannot be negative")
	}

	if input.Age < 55 {
		return errors.New("CPF LIFE is only available from age 55")
	}

	if input.Age > 100 {
		return errors.New("age cannot exceed 100 years")
	}

	validPlans := []CPFLifePlan{StandardPlan, BasicPlan, EscalatePlan}
	validPlan := false
	for _, plan := range validPlans {
		if input.Plan == plan {
			validPlan = true
			break
		}
	}

	if !validPlan {
		return errors.New("invalid CPF LIFE plan selected")
	}

	validGenders := []Gender{Male, Female}
	validGender := false
	for _, gender := range validGenders {
		if input.Gender == gender {
			validGender = true
			break
		}
	}

	if !validGender {
		return errors.New("gender must be specified as Male or Female")
	}

	return nil
}