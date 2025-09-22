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

// HousingService handles housing-related calculations and affordability analysis
type HousingService struct {
	db           *gorm.DB
	hdbCalc      *HDBCalculator
	cpfService   *CPFAccountService
}

// NewHousingService creates a new housing service
func NewHousingService(cpfService *CPFAccountService) *HousingService {
	return &HousingService{
		db:         database.GetDB(),
		hdbCalc:    NewHDBCalculator(),
		cpfService: cpfService,
	}
}

// HousingAffordabilityRequest represents request for housing affordability analysis
type HousingAffordabilityRequest struct {
	PropertyPrice       float64 `json:"property_price" binding:"required,gt=0"`
	PropertyType        string  `json:"property_type" binding:"required"`
	Location            string  `json:"location" binding:"required"`
	MonthlyHouseholdIncome float64 `json:"monthly_household_income" binding:"required,gt=0"`
	LoanTenure          int     `json:"loan_tenure" binding:"required,min=5,max=30"`
	InterestRate        float64 `json:"interest_rate" binding:"required,gt=0"`
	DownPaymentPercent  float64 `json:"down_payment_percent" binding:"required,min=5,max=100"`
	CPFOAUsage          float64 `json:"cpf_oa_usage"`
	HasExistingProperty bool    `json:"has_existing_property"`
	IsFirstTimeHDBBuyer bool    `json:"is_first_time_hdb_buyer"`
}

// HousingAffordabilityResponse represents housing affordability analysis result
type HousingAffordabilityResponse struct {
	Affordable           bool                      `json:"affordable"`
	PropertyDetails      PropertyDetails           `json:"property_details"`
	LoanDetails          LoanDetails               `json:"loan_details"`
	AffordabilityChecks  AffordabilityChecks       `json:"affordability_checks"`
	MonthlyBreakdown     MonthlyBreakdown          `json:"monthly_breakdown"`
	CPFUtilization       CPFUtilization            `json:"cpf_utilization"`
	ComplianceChecks     ComplianceChecks          `json:"compliance_checks"`
	Recommendations      []string                  `json:"recommendations"`
	AlternativeScenarios []AlternativeScenario     `json:"alternative_scenarios"`
}

type PropertyDetails struct {
	Price            float64 `json:"price"`
	Type             string  `json:"type"`
	Location         string  `json:"location"`
	EstimatedValuation float64 `json:"estimated_valuation"`
	AppreciationRate   float64 `json:"appreciation_rate"`
}

type LoanDetails struct {
	LoanAmount          float64 `json:"loan_amount"`
	DownPayment         float64 `json:"down_payment"`
	InterestRate        float64 `json:"interest_rate"`
	LoanTenure          int     `json:"loan_tenure"`
	MonthlyInstallment  float64 `json:"monthly_installment"`
	TotalInterest       float64 `json:"total_interest"`
	TotalCost           float64 `json:"total_cost"`
}

type AffordabilityChecks struct {
	MSRCompliant    bool    `json:"msr_compliant"`
	MSRRatio        float64 `json:"msr_ratio"`
	MSRLimit        float64 `json:"msr_limit"`
	TDSRCompliant   bool    `json:"tdsr_compliant"`
	TDSRRatio       float64 `json:"tdsr_ratio"`
	TDSRLimit       float64 `json:"tdsr_limit"`
	WithinBudget    bool    `json:"within_budget"`
	SafetyMargin    float64 `json:"safety_margin"`
}

type MonthlyBreakdown struct {
	HouseholdIncome     float64 `json:"household_income"`
	HousingInstallment  float64 `json:"housing_installment"`
	OtherDebtPayments   float64 `json:"other_debt_payments"`
	EstimatedExpenses   float64 `json:"estimated_expenses"`
	RemainingIncome     float64 `json:"remaining_income"`
	SavingsCapacity     float64 `json:"savings_capacity"`
}

type CPFUtilization struct {
	OAAvailable        float64 `json:"oa_available"`
	OAToBeUsed         float64 `json:"oa_to_be_used"`
	OARemainingAfter   float64 `json:"oa_remaining_after"`
	InterestLoss       float64 `json:"interest_loss"`
	OpportunityCost    float64 `json:"opportunity_cost"`
}

type ComplianceChecks struct {
	EligibleForHDB     bool   `json:"eligible_for_hdb"`
	EligibleForBTO     bool   `json:"eligible_for_bto"`
	EligibleForResale  bool   `json:"eligible_for_resale"`
	IncomeEligible     bool   `json:"income_eligible"`
	CitizenshipOK      bool   `json:"citizenship_ok"`
	AgeEligible        bool   `json:"age_eligible"`
	MaritalStatusOK    bool   `json:"marital_status_ok"`
	ViolationReasons   []string `json:"violation_reasons,omitempty"`
}

type AlternativeScenario struct {
	Description        string  `json:"description"`
	PropertyPrice      float64 `json:"property_price"`
	LoanTenure         int     `json:"loan_tenure"`
	DownPayment        float64 `json:"down_payment"`
	MonthlyInstallment float64 `json:"monthly_installment"`
	MSRRatio           float64 `json:"msr_ratio"`
	TDSRRatio          float64 `json:"tdsr_ratio"`
	Affordable         bool    `json:"affordable"`
}

// AnalyzeHousingAffordability performs comprehensive housing affordability analysis
func (h *HousingService) AnalyzeHousingAffordability(userID uuid.UUID, req HousingAffordabilityRequest) (*HousingAffordabilityResponse, error) {
	// Get user profile for compliance checks
	var user models.UserProfile
	if err := h.db.Where("id = ?", userID).First(&user).Error; err != nil {
		return nil, errors.New("user not found")
	}

	// For demo purposes, use a default OA balance
	oaBalance := 50000.0 // Default OA balance for calculations

	// Calculate basic loan details
	downPayment := req.PropertyPrice * (req.DownPaymentPercent / 100)
	loanAmount := req.PropertyPrice - downPayment

	// Use HDB calculator for monthly installment
	loanDetails := h.hdbCalc.CalculateLoan(LoanRequest{
		LoanAmount:   loanAmount,
		InterestRate: req.InterestRate,
		LoanTenure:   req.LoanTenure,
	})

	// Calculate MSR and TDSR ratios
	msrRatio := (loanDetails.MonthlyInstallment / req.MonthlyHouseholdIncome) * 100
	msrLimit := h.getMSRLimit(req.PropertyType)

	// For TDSR, assume conservative 10% other debt obligations
	otherDebtPayments := req.MonthlyHouseholdIncome * 0.10
	totalDebtPayments := loanDetails.MonthlyInstallment + otherDebtPayments
	tdsrRatio := (totalDebtPayments / req.MonthlyHouseholdIncome) * 100
	tdsrLimit := 55.0 // Current TDSR limit in Singapore

	// Check compliance
	complianceChecks := h.checkHDBCompliance(&user, req)

	// Calculate CPF utilization
	cpfToUse := req.CPFOAUsage
	if cpfToUse > oaBalance {
		cpfToUse = oaBalance
	}
	if cpfToUse > downPayment {
		cpfToUse = downPayment
	}

	// Calculate opportunity cost (lost CPF interest)
	interestLoss := cpfToUse * 0.025 // 2.5% OA interest rate
	opportunityCost := interestLoss * float64(req.LoanTenure)

	// Determine affordability
	msrCompliant := msrRatio <= msrLimit
	tdsrCompliant := tdsrRatio <= tdsrLimit
	affordable := msrCompliant && tdsrCompliant && complianceChecks.EligibleForHDB

	// Calculate monthly breakdown
	monthlyBreakdown := MonthlyBreakdown{
		HouseholdIncome:    req.MonthlyHouseholdIncome,
		HousingInstallment: loanDetails.MonthlyInstallment,
		OtherDebtPayments:  otherDebtPayments,
		EstimatedExpenses:  req.MonthlyHouseholdIncome * 0.60, // Conservative 60% expenses
		RemainingIncome:    req.MonthlyHouseholdIncome - loanDetails.MonthlyInstallment - otherDebtPayments,
		SavingsCapacity:    req.MonthlyHouseholdIncome * 0.20, // Target 20% savings
	}

	// Generate recommendations
	recommendations := h.generateRecommendations(affordable, msrRatio, tdsrRatio, msrLimit, tdsrLimit, &req)

	// Generate alternative scenarios
	alternatives := h.generateAlternativeScenarios(req, msrLimit, tdsrLimit)

	response := &HousingAffordabilityResponse{
		Affordable: affordable,
		PropertyDetails: PropertyDetails{
			Price:              req.PropertyPrice,
			Type:               req.PropertyType,
			Location:           req.Location,
			EstimatedValuation: req.PropertyPrice * 0.95, // Conservative valuation
			AppreciationRate:   0.03, // 3% annual appreciation
		},
		LoanDetails: LoanDetails{
			LoanAmount:         loanAmount,
			DownPayment:        downPayment,
			InterestRate:       req.InterestRate,
			LoanTenure:         req.LoanTenure,
			MonthlyInstallment: loanDetails.MonthlyInstallment,
			TotalInterest:      loanDetails.TotalInterest,
			TotalCost:          loanDetails.TotalCost,
		},
		AffordabilityChecks: AffordabilityChecks{
			MSRCompliant: msrCompliant,
			MSRRatio:     msrRatio,
			MSRLimit:     msrLimit,
			TDSRCompliant: tdsrCompliant,
			TDSRRatio:    tdsrRatio,
			TDSRLimit:    tdsrLimit,
			WithinBudget: affordable,
			SafetyMargin: (msrLimit - msrRatio) / msrLimit * 100,
		},
		MonthlyBreakdown: monthlyBreakdown,
		CPFUtilization: CPFUtilization{
			OAAvailable:       oaBalance,
			OAToBeUsed:        cpfToUse,
			OARemainingAfter:  oaBalance - cpfToUse,
			InterestLoss:      interestLoss,
			OpportunityCost:   opportunityCost,
		},
		ComplianceChecks:     complianceChecks,
		Recommendations:      recommendations,
		AlternativeScenarios: alternatives,
	}

	return response, nil
}

// CreateHousingOption saves a housing option for future reference
func (h *HousingService) CreateHousingOption(userID uuid.UUID, req HousingAffordabilityRequest, analysis *HousingAffordabilityResponse) (*models.HousingOption, error) {
	// Convert string property type to enum
	var propType models.PropertyType
	switch req.PropertyType {
	case "HDB":
		propType = models.HDBFlat
	case "Condominium":
		propType = models.Condominium
	case "Landed":
		propType = models.LandedProperty
	default:
		propType = models.HDBFlat
	}

	housingOption := &models.HousingOption{
		UserID:                userID,
		Name:                  fmt.Sprintf("%s Property - %s", req.PropertyType, req.Location),
		PropertyType:          propType,
		Address:               req.Location,
		PropertyPrice:         decimal.NewFromFloat(req.PropertyPrice),
		LoanAmount:            decimal.NewFromFloat(analysis.LoanDetails.LoanAmount),
		DownPaymentAmount:     decimal.NewFromFloat(analysis.LoanDetails.DownPayment),
		DownPaymentPercent:    decimal.NewFromFloat(req.DownPaymentPercent / 100),
		InterestRate:          decimal.NewFromFloat(req.InterestRate),
		LoanTenure:            req.LoanTenure,
		LoanType:              models.HDBLoan,
		MonthlyPayment:        decimal.NewFromFloat(analysis.LoanDetails.MonthlyInstallment),
		CPFUsageOA:            decimal.NewFromFloat(req.CPFOAUsage),
		TotalLoanPayment:      decimal.NewFromFloat(analysis.LoanDetails.TotalCost),
		MSR:                   decimal.NewFromFloat(analysis.AffordabilityChecks.MSRRatio / 100),
		TDSR:                  decimal.NewFromFloat(analysis.AffordabilityChecks.TDSRRatio / 100),
		MSRCompliant:          analysis.AffordabilityChecks.MSRCompliant,
		TDSRCompliant:         analysis.AffordabilityChecks.TDSRCompliant,
		IsAffordable:          analysis.Affordable,
		PropertyAppreciationRate: decimal.NewFromFloat(analysis.PropertyDetails.AppreciationRate),
		Status:                "active",
		Notes:                 fmt.Sprintf("Generated on %s", time.Now().Format("2006-01-02")),
	}

	if err := h.db.Create(housingOption).Error; err != nil {
		return nil, fmt.Errorf("failed to create housing option: %w", err)
	}

	return housingOption, nil
}

// GetHousingOptions retrieves user's saved housing options
func (h *HousingService) GetHousingOptions(userID uuid.UUID) ([]models.HousingOption, error) {
	var options []models.HousingOption
	if err := h.db.Where("user_id = ? AND status = ?", userID, "active").Order("created_at DESC").Find(&options).Error; err != nil {
		return nil, fmt.Errorf("failed to get housing options: %w", err)
	}
	return options, nil
}

// CompareHousingOptions compares multiple housing options
func (h *HousingService) CompareHousingOptions(userID uuid.UUID, optionIDs []uuid.UUID) ([]models.HousingOption, error) {
	var options []models.HousingOption
	if err := h.db.Where("user_id = ? AND id IN ? AND status = ?", userID, optionIDs, "active").Find(&options).Error; err != nil {
		return nil, fmt.Errorf("failed to get housing options for comparison: %w", err)
	}

	if len(options) != len(optionIDs) {
		return nil, errors.New("some housing options not found or not accessible")
	}

	return options, nil
}

// UpdateHousingOption updates an existing housing option
func (h *HousingService) UpdateHousingOption(userID, optionID uuid.UUID, updates map[string]interface{}) (*models.HousingOption, error) {
	var option models.HousingOption
	if err := h.db.Where("id = ? AND user_id = ?", optionID, userID).First(&option).Error; err != nil {
		return nil, errors.New("housing option not found")
	}

	// Only allow certain fields to be updated
	allowedFields := []string{
		"property_price", "interest_rate", "loan_tenure", "down_payment",
		"cpf_oa_usage", "notes", "status",
	}

	updateData := make(map[string]interface{})
	for _, field := range allowedFields {
		if value, exists := updates[field]; exists {
			updateData[field] = value
		}
	}

	if len(updateData) > 0 {
		updateData["updated_at"] = time.Now()
		if err := h.db.Model(&option).Updates(updateData).Error; err != nil {
			return nil, fmt.Errorf("failed to update housing option: %w", err)
		}
	}

	// Reload with updated data
	if err := h.db.Where("id = ?", optionID).First(&option).Error; err != nil {
		return nil, fmt.Errorf("failed to reload housing option: %w", err)
	}

	return &option, nil
}

// DeleteHousingOption soft deletes a housing option
func (h *HousingService) DeleteHousingOption(userID, optionID uuid.UUID) error {
	result := h.db.Model(&models.HousingOption{}).
		Where("id = ? AND user_id = ?", optionID, userID).
		Update("status", "deleted")

	if result.Error != nil {
		return fmt.Errorf("failed to delete housing option: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return errors.New("housing option not found")
	}

	return nil
}

// getMSRLimit returns the MSR limit based on property type
func (h *HousingService) getMSRLimit(propertyType string) float64 {
	switch propertyType {
	case "HDB":
		return 30.0 // 30% for HDB flats
	case "Executive Condominium", "EC":
		return 30.0 // 30% for Executive Condominiums
	case "Private", "Condominium", "Landed":
		return 30.0 // 30% for private properties (when using HDB loan)
	default:
		return 30.0 // Default to 30%
	}
}

// checkHDBCompliance checks HDB eligibility requirements
func (h *HousingService) checkHDBCompliance(user *models.UserProfile, req HousingAffordabilityRequest) ComplianceChecks {
	violations := []string{}

	// Age eligibility (21 years old)
	age := user.GetAge()
	ageEligible := age >= 21
	if !ageEligible {
		violations = append(violations, "Must be at least 21 years old")
	}

	// Citizenship requirement
	citizenshipOK := user.Nationality == "Singapore Citizen" || user.Nationality == "Singapore PR"
	if !citizenshipOK {
		violations = append(violations, "Must be Singapore Citizen or Permanent Resident")
	}

	// Income eligibility (varies by scheme)
	monthlyIncome := req.MonthlyHouseholdIncome
	incomeEligible := true
	if req.PropertyType == "HDB" {
		if req.IsFirstTimeHDBBuyer {
			// BTO income ceiling
			if monthlyIncome > 14000 { // Current BTO income ceiling
				incomeEligible = false
				violations = append(violations, "Household income exceeds BTO limit of $14,000")
			}
		} else {
			// Resale income ceiling
			if monthlyIncome > 14000 { // Current resale income ceiling
				incomeEligible = false
				violations = append(violations, "Household income exceeds resale limit of $14,000")
			}
		}
	}

	// Marital status for certain schemes
	maritalStatusOK := true
	if req.PropertyType == "HDB" && req.IsFirstTimeHDBBuyer {
		// For BTO, must be married or forming family nucleus
		if user.MaritalStatus != "Married" {
			maritalStatusOK = false
			violations = append(violations, "Must be married for BTO application")
		}
	}

	// Existing property ownership
	if req.HasExistingProperty && req.IsFirstTimeHDBBuyer {
		violations = append(violations, "Cannot be first-time buyer if you own existing property")
	}

	eligibleForHDB := ageEligible && citizenshipOK && incomeEligible && maritalStatusOK
	eligibleForBTO := eligibleForHDB && req.IsFirstTimeHDBBuyer && !req.HasExistingProperty
	eligibleForResale := eligibleForHDB

	return ComplianceChecks{
		EligibleForHDB:   eligibleForHDB,
		EligibleForBTO:   eligibleForBTO,
		EligibleForResale: eligibleForResale,
		IncomeEligible:   incomeEligible,
		CitizenshipOK:    citizenshipOK,
		AgeEligible:      ageEligible,
		MaritalStatusOK:  maritalStatusOK,
		ViolationReasons: violations,
	}
}

// generateRecommendations provides actionable recommendations
func (h *HousingService) generateRecommendations(affordable bool, msrRatio, tdsrRatio, msrLimit, tdsrLimit float64, req *HousingAffordabilityRequest) []string {
	recommendations := []string{}

	if !affordable {
		if msrRatio > msrLimit {
			recommendations = append(recommendations, fmt.Sprintf("Consider reducing property price by %.0f%% to meet MSR requirements", (msrRatio-msrLimit)/msrLimit*100))
			recommendations = append(recommendations, "Increase down payment to reduce loan amount and monthly installments")
			recommendations = append(recommendations, "Consider extending loan tenure to reduce monthly payments")
		}

		if tdsrRatio > tdsrLimit {
			recommendations = append(recommendations, "Reduce existing debt obligations before applying for housing loan")
			recommendations = append(recommendations, "Consider increasing household income through additional income sources")
		}
	} else {
		recommendations = append(recommendations, "Congratulations! This property appears affordable based on current regulations")

		if msrRatio > msrLimit*0.8 {
			recommendations = append(recommendations, "Consider maintaining a safety buffer - you're using most of your borrowing capacity")
		}

		recommendations = append(recommendations, "Review and optimize CPF OA usage for down payment vs. keeping for retirement")
		recommendations = append(recommendations, "Consider property appreciation potential and rental yield if applicable")
	}

	// CPF-specific recommendations
	if req.CPFOAUsage > 0 {
		recommendations = append(recommendations, "Remember that CPF used for housing will accrue interest when you sell the property")
		recommendations = append(recommendations, "Consider the opportunity cost of using CPF OA vs. cash for down payment")
	}

	return recommendations
}

// generateAlternativeScenarios creates alternative scenarios for comparison
func (h *HousingService) generateAlternativeScenarios(req HousingAffordabilityRequest, msrLimit, tdsrLimit float64) []AlternativeScenario {
	scenarios := []AlternativeScenario{}

	// Scenario 1: Reduce property price by 10%
	price1 := req.PropertyPrice * 0.9
	downPayment1 := price1 * (req.DownPaymentPercent / 100)
	loanAmount1 := price1 - downPayment1

	loanDetails1 := h.hdbCalc.CalculateLoan(LoanRequest{
		LoanAmount:   loanAmount1,
		InterestRate: req.InterestRate,
		LoanTenure:   req.LoanTenure,
	})

	msr1 := (loanDetails1.MonthlyInstallment / req.MonthlyHouseholdIncome) * 100
	tdsr1 := ((loanDetails1.MonthlyInstallment + req.MonthlyHouseholdIncome*0.10) / req.MonthlyHouseholdIncome) * 100

	scenarios = append(scenarios, AlternativeScenario{
		Description:        "Reduce property price by 10%",
		PropertyPrice:      price1,
		LoanTenure:         req.LoanTenure,
		DownPayment:        downPayment1,
		MonthlyInstallment: loanDetails1.MonthlyInstallment,
		MSRRatio:           msr1,
		TDSRRatio:          tdsr1,
		Affordable:         msr1 <= msrLimit && tdsr1 <= tdsrLimit,
	})

	// Scenario 2: Extend loan tenure by 5 years
	if req.LoanTenure < 25 {
		tenure2 := req.LoanTenure + 5
		loanDetails2 := h.hdbCalc.CalculateLoan(LoanRequest{
			LoanAmount:   req.PropertyPrice - (req.PropertyPrice * req.DownPaymentPercent / 100),
			InterestRate: req.InterestRate,
			LoanTenure:   tenure2,
		})

		msr2 := (loanDetails2.MonthlyInstallment / req.MonthlyHouseholdIncome) * 100
		tdsr2 := ((loanDetails2.MonthlyInstallment + req.MonthlyHouseholdIncome*0.10) / req.MonthlyHouseholdIncome) * 100

		scenarios = append(scenarios, AlternativeScenario{
			Description:        "Extend loan tenure by 5 years",
			PropertyPrice:      req.PropertyPrice,
			LoanTenure:         tenure2,
			DownPayment:        req.PropertyPrice * (req.DownPaymentPercent / 100),
			MonthlyInstallment: loanDetails2.MonthlyInstallment,
			MSRRatio:           msr2,
			TDSRRatio:          tdsr2,
			Affordable:         msr2 <= msrLimit && tdsr2 <= tdsrLimit,
		})
	}

	// Scenario 3: Increase down payment by 10%
	if req.DownPaymentPercent < 50 {
		downPercent3 := req.DownPaymentPercent + 10
		downPayment3 := req.PropertyPrice * (downPercent3 / 100)
		loanAmount3 := req.PropertyPrice - downPayment3

		loanDetails3 := h.hdbCalc.CalculateLoan(LoanRequest{
			LoanAmount:   loanAmount3,
			InterestRate: req.InterestRate,
			LoanTenure:   req.LoanTenure,
		})

		msr3 := (loanDetails3.MonthlyInstallment / req.MonthlyHouseholdIncome) * 100
		tdsr3 := ((loanDetails3.MonthlyInstallment + req.MonthlyHouseholdIncome*0.10) / req.MonthlyHouseholdIncome) * 100

		scenarios = append(scenarios, AlternativeScenario{
			Description:        fmt.Sprintf("Increase down payment to %.0f%%", downPercent3),
			PropertyPrice:      req.PropertyPrice,
			LoanTenure:         req.LoanTenure,
			DownPayment:        downPayment3,
			MonthlyInstallment: loanDetails3.MonthlyInstallment,
			MSRRatio:           msr3,
			TDSRRatio:          tdsr3,
			Affordable:         msr3 <= msrLimit && tdsr3 <= tdsrLimit,
		})
	}

	return scenarios
}