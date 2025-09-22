package services

// Mock implementations of the libraries for the services to work
// In production, these would be replaced with the actual tested libraries

// CPF Calculator mock types and functions
type CPFCalculator struct{}

func NewCPFCalculator() *CPFCalculator {
	return &CPFCalculator{}
}

type CPFContributionRequest struct {
	MonthlySalary     float64
	Age               int
	EmploymentType    string
	CitizenshipStatus string
}

type CPFContributionResponse struct {
	OAContribution    float64
	SAContribution    float64
	MAContribution    float64
	TotalContribution float64
	EmployerShare     float64
	EmployeeShare     float64
}

func (c *CPFCalculator) CalculateContribution(req CPFContributionRequest) CPFContributionResponse {
	// Simplified CPF calculation - in production this would use the actual library
	totalRate := 0.37 // 37% total CPF rate for citizens under 50
	if req.Age > 50 {
		totalRate = 0.345 // Reduced rate for older workers
	}

	totalContribution := req.MonthlySalary * totalRate
	employeeShare := totalContribution * 0.54 // ~20% employee contribution
	employerShare := totalContribution * 0.46 // ~17% employer contribution

	return CPFContributionResponse{
		OAContribution:    totalContribution * 0.64, // 64% to OA
		SAContribution:    totalContribution * 0.17, // 17% to SA
		MAContribution:    totalContribution * 0.19, // 19% to MA
		TotalContribution: totalContribution,
		EmployerShare:     employerShare,
		EmployeeShare:     employeeShare,
	}
}

// HDB Calculator mock types and functions
type HDBCalculator struct{}

func NewHDBCalculator() *HDBCalculator {
	return &HDBCalculator{}
}

type LoanRequest struct {
	LoanAmount   float64
	InterestRate float64
	LoanTenure   int
}

type LoanResponse struct {
	MonthlyInstallment float64
	TotalInterest      float64
	TotalCost          float64
}

func (h *HDBCalculator) CalculateLoan(req LoanRequest) LoanResponse {
	// Simple loan calculation using PMT formula
	monthlyRate := req.InterestRate / 12
	numPayments := float64(req.LoanTenure * 12)

	// PMT = P * [r(1+r)^n] / [(1+r)^n - 1]
	monthlyInstallment := req.LoanAmount * (monthlyRate * pow(1+monthlyRate, numPayments)) / (pow(1+monthlyRate, numPayments) - 1)
	totalCost := monthlyInstallment * numPayments
	totalInterest := totalCost - req.LoanAmount

	return LoanResponse{
		MonthlyInstallment: monthlyInstallment,
		TotalInterest:      totalInterest,
		TotalCost:          totalCost,
	}
}

// CPF LIFE Calculator mock types and functions
type CPFLIFECalculator struct{}

func NewCPFLIFECalculator() *CPFLIFECalculator {
	return &CPFLIFECalculator{}
}

type PayoutRequest struct {
	RAAmount       float64
	Age            int
	PlanType       string
	LifeExpectancy int
}

type PayoutResponse struct {
	StandardPlan   float64
	BasicPlan      float64
	EscalatingPlan float64
	SelectedPlan   float64
}

func (c *CPFLIFECalculator) CalculateMonthlyPayout(req PayoutRequest) PayoutResponse {
	// Simplified CPF LIFE calculation
	standardPayout := req.RAAmount * 0.004  // ~0.4% per month
	basicPayout := req.RAAmount * 0.003     // ~0.3% per month
	escalatingPayout := req.RAAmount * 0.0035 // ~0.35% per month initially

	// Adjust for age
	ageFactor := 1 + float64(req.Age-55)*0.01
	standardPayout *= ageFactor
	basicPayout *= ageFactor
	escalatingPayout *= ageFactor

	var selectedPayout float64
	switch req.PlanType {
	case "Basic":
		selectedPayout = basicPayout
	case "Escalating":
		selectedPayout = escalatingPayout
	default:
		selectedPayout = standardPayout
	}

	return PayoutResponse{
		StandardPlan:   standardPayout,
		BasicPlan:      basicPayout,
		EscalatingPlan: escalatingPayout,
		SelectedPlan:   selectedPayout,
	}
}

// Scenario Projector mock types and functions
type ScenarioProjector struct{}

func NewScenarioProjector() *ScenarioProjector {
	return &ScenarioProjector{}
}

type ProjectionRequest struct {
	CurrentAge              int
	RetirementAge          int
	LifeExpectancy         int
	MonthlySalary          float64
	MonthlyExpenses        float64
	CurrentSavings         float64
	InvestmentReturnRate   float64
	InflationRate          float64
	SalaryGrowthRate       float64
}

type ProjectionResponse struct {
	YearlyProjections []YearlyProjection
	RetirementSummary RetirementSummary
	Recommendations   []string
}

type YearlyProjection struct {
	Year                int
	Age                 int
	AnnualIncome        float64
	AnnualExpenses      float64
	AnnualSavings       float64
	TotalSavings        float64
	CPFBalance          float64
	InvestmentReturns   float64
}

type RetirementSummary struct {
	ProjectedRetirementFund float64
	MonthlyRetirementIncome float64
	YearsOfSustainability   int
	IsRetirementReady       bool
}

func (s *ScenarioProjector) ProjectScenario(req ProjectionRequest) ProjectionResponse {
	projections := []YearlyProjection{}

	currentSavings := req.CurrentSavings
	currentSalary := req.MonthlySalary * 12

	for year := 0; year <= req.LifeExpectancy-req.CurrentAge; year++ {
		age := req.CurrentAge + year

		// Grow salary
		annualIncome := currentSalary * pow(1+req.SalaryGrowthRate, float64(year))

		// Grow expenses with inflation
		annualExpenses := req.MonthlyExpenses * 12 * pow(1+req.InflationRate, float64(year))

		// Calculate savings and returns
		annualSavings := annualIncome - annualExpenses
		if annualSavings < 0 {
			annualSavings = 0
		}

		currentSavings += annualSavings
		investmentReturns := currentSavings * req.InvestmentReturnRate
		currentSavings += investmentReturns

		// Simplified CPF calculation
		cpfBalance := annualIncome * 0.37 * float64(year) // Accumulate CPF

		projections = append(projections, YearlyProjection{
			Year:              year + 1,
			Age:               age,
			AnnualIncome:      annualIncome,
			AnnualExpenses:    annualExpenses,
			AnnualSavings:     annualSavings,
			TotalSavings:      currentSavings,
			CPFBalance:        cpfBalance,
			InvestmentReturns: investmentReturns,
		})
	}

	// Calculate retirement summary
	retirementFund := currentSavings
	monthlyRetirementIncome := retirementFund * 0.04 / 12 // 4% withdrawal rule
	yearsOfSustainability := int(retirementFund / (req.MonthlyExpenses * 12))
	isReady := yearsOfSustainability >= (req.LifeExpectancy - req.RetirementAge)

	return ProjectionResponse{
		YearlyProjections: projections,
		RetirementSummary: RetirementSummary{
			ProjectedRetirementFund: retirementFund,
			MonthlyRetirementIncome: monthlyRetirementIncome,
			YearsOfSustainability:   yearsOfSustainability,
			IsRetirementReady:       isReady,
		},
		Recommendations: []string{
			"Consider increasing your savings rate",
			"Review your investment portfolio allocation",
			"Plan for healthcare costs in retirement",
		},
	}
}

// Singapore Tax Calculator mock types and functions
type SingaporeTaxCalculator struct{}

func NewSingaporeTaxCalculator() *SingaporeTaxCalculator {
	return &SingaporeTaxCalculator{}
}

type TaxCalculationRequest struct {
	AnnualIncome      float64
	ResidencyStatus   string
	Reliefs           float64
	DonationsRelief   float64
}

type TaxCalculationResponse struct {
	TaxableIncome    float64
	TotalTax         float64
	EffectiveRate    float64
	MarginalRate     float64
	NetIncome        float64
}

func (t *SingaporeTaxCalculator) CalculateTax(req TaxCalculationRequest) TaxCalculationResponse {
	// Simplified Singapore tax calculation
	taxableIncome := req.AnnualIncome - req.Reliefs - req.DonationsRelief
	if taxableIncome < 0 {
		taxableIncome = 0
	}

	// Progressive tax brackets (simplified)
	var tax float64
	if taxableIncome <= 20000 {
		tax = 0
	} else if taxableIncome <= 40000 {
		tax = (taxableIncome - 20000) * 0.02
	} else if taxableIncome <= 80000 {
		tax = 400 + (taxableIncome - 40000) * 0.035
	} else if taxableIncome <= 120000 {
		tax = 1800 + (taxableIncome - 80000) * 0.07
	} else {
		tax = 4600 + (taxableIncome - 120000) * 0.115
	}

	effectiveRate := tax / req.AnnualIncome
	marginalRate := 0.115 // Top bracket
	if taxableIncome <= 120000 {
		marginalRate = 0.07
	}

	return TaxCalculationResponse{
		TaxableIncome: taxableIncome,
		TotalTax:      tax,
		EffectiveRate: effectiveRate,
		MarginalRate:  marginalRate,
		NetIncome:     req.AnnualIncome - tax,
	}
}

// Helper function for power calculation
func pow(base, exp float64) float64 {
	if exp == 0 {
		return 1
	}
	result := 1.0
	for i := 0; i < int(exp); i++ {
		result *= base
	}
	return result
}