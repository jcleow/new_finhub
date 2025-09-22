package models

import (
	"errors"
	"time"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// PropertyType represents the type of property
type PropertyType string

const (
	HDBFlat        PropertyType = "HDB"
	Condominium    PropertyType = "Condo"
	LandedProperty PropertyType = "Landed"
	ExecutiveFlat  PropertyType = "Executive"
)

// HDBFlatType represents specific HDB flat types
type HDBFlatType string

const (
	TwoRoom   HDBFlatType = "2-room"
	ThreeRoom HDBFlatType = "3-room"
	FourRoom  HDBFlatType = "4-room"
	FiveRoom  HDBFlatType = "5-room"
	Executive HDBFlatType = "executive"
)

// PropertySubType represents whether property is new or resale
type PropertySubType string

const (
	BTO    PropertySubType = "BTO"    // Build-to-Order
	Resale PropertySubType = "Resale"
	New    PropertySubType = "New"    // New launch
)

// LoanType represents the type of housing loan
type LoanType string

const (
	HDBLoan  LoanType = "HDB"
	BankLoan LoanType = "Bank"
)

// HousingOption represents a housing purchase option being considered
type HousingOption struct {
	ID        uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Foreign Key
	UserID uuid.UUID `gorm:"type:uuid;not null;index" json:"user_id"`

	// Property Details
	Name             string          `gorm:"type:varchar(200);not null" json:"name"`
	PropertyType     PropertyType    `gorm:"type:varchar(20);not null" json:"property_type"`
	PropertySubType  PropertySubType `gorm:"type:varchar(20)" json:"property_sub_type"`
	HDBFlatType      HDBFlatType     `gorm:"type:varchar(20)" json:"hdb_flat_type,omitempty"`
	Address          string          `gorm:"type:text" json:"address,omitempty"`
	PostalCode       string          `gorm:"type:varchar(10)" json:"postal_code,omitempty"`
	District         string          `gorm:"type:varchar(50)" json:"district,omitempty"`
	FloorArea        decimal.Decimal `gorm:"type:decimal(8,2)" json:"floor_area"` // square feet
	Bedrooms         int             `json:"bedrooms"`
	Bathrooms        int             `json:"bathrooms"`

	// Pricing
	PropertyPrice    decimal.Decimal `gorm:"type:decimal(15,2);not null" json:"property_price"`
	ValuationPrice   decimal.Decimal `gorm:"type:decimal(15,2)" json:"valuation_price,omitempty"`
	PricePerSqft     decimal.Decimal `gorm:"type:decimal(10,2)" json:"price_per_sqft"`

	// Grants and Subsidies (HDB specific)
	CPFHousingGrant  decimal.Decimal `gorm:"type:decimal(15,2)" json:"cpf_housing_grant"`
	FamilyGrant      decimal.Decimal `gorm:"type:decimal(15,2)" json:"family_grant"`
	ProximityGrant   decimal.Decimal `gorm:"type:decimal(15,2)" json:"proximity_grant"`
	OtherGrants      decimal.Decimal `gorm:"type:decimal(15,2)" json:"other_grants"`
	TotalGrants      decimal.Decimal `gorm:"type:decimal(15,2)" json:"total_grants"`

	// Down Payment and Initial Costs
	DownPaymentAmount decimal.Decimal `gorm:"type:decimal(15,2);not null" json:"down_payment_amount"`
	DownPaymentPercent decimal.Decimal `gorm:"type:decimal(5,4);not null" json:"down_payment_percent"`
	CPFUsageOA        decimal.Decimal `gorm:"type:decimal(15,2)" json:"cpf_usage_oa"`
	CashPayment       decimal.Decimal `gorm:"type:decimal(15,2)" json:"cash_payment"`

	// Additional Costs
	StampDuty         decimal.Decimal `gorm:"type:decimal(15,2)" json:"stamp_duty"`
	LegalFees         decimal.Decimal `gorm:"type:decimal(15,2)" json:"legal_fees"`
	SurveyFees        decimal.Decimal `gorm:"type:decimal(15,2)" json:"survey_fees"`
	RenovationCosts   decimal.Decimal `gorm:"type:decimal(15,2)" json:"renovation_costs"`
	TotalUpfrontCosts decimal.Decimal `gorm:"type:decimal(15,2)" json:"total_upfront_costs"`

	// Loan Details
	LoanType         LoanType        `gorm:"type:varchar(20);not null" json:"loan_type"`
	LoanAmount       decimal.Decimal `gorm:"type:decimal(15,2);not null" json:"loan_amount"`
	LoanTenure       int             `gorm:"not null" json:"loan_tenure"` // years
	InterestRate     decimal.Decimal `gorm:"type:decimal(5,4);not null" json:"interest_rate"`
	MonthlyPayment   decimal.Decimal `gorm:"type:decimal(15,2);not null" json:"monthly_payment"`
	TotalInterest    decimal.Decimal `gorm:"type:decimal(15,2)" json:"total_interest"`
	TotalLoanPayment decimal.Decimal `gorm:"type:decimal(15,2)" json:"total_loan_payment"`

	// Affordability Analysis
	HouseholdIncome     decimal.Decimal `gorm:"type:decimal(15,2)" json:"household_income"`
	MonthlyExpenses     decimal.Decimal `gorm:"type:decimal(15,2)" json:"monthly_expenses"`
	MSR                 decimal.Decimal `gorm:"type:decimal(5,4)" json:"msr"` // Mortgage Servicing Ratio
	TDSR                decimal.Decimal `gorm:"type:decimal(5,4)" json:"tdsr"` // Total Debt Servicing Ratio
	MSRCompliant        bool            `gorm:"default:false" json:"msr_compliant"`
	TDSRCompliant       bool            `gorm:"default:false" json:"tdsr_compliant"`
	IsAffordable        bool            `gorm:"default:false" json:"is_affordable"`

	// Timeline
	ExpectedPurchaseDate *time.Time `json:"expected_purchase_date,omitempty"`
	CompletionDate       *time.Time `json:"completion_date,omitempty"`
	MoveInDate           *time.Time `json:"move_in_date,omitempty"`

	// Status and Notes
	Status      string `gorm:"type:varchar(30);default:'considering'" json:"status"` // considering, shortlisted, offered, purchased, rejected
	Priority    int    `gorm:"default:0" json:"priority"` // 1-5 priority ranking
	Notes       string `gorm:"type:text" json:"notes,omitempty"`
	IsBookmarked bool  `gorm:"default:false" json:"is_bookmarked"`

	// Future Projections
	PropertyAppreciationRate decimal.Decimal `gorm:"type:decimal(5,4)" json:"property_appreciation_rate"`
	ProjectedValue5Years     decimal.Decimal `gorm:"type:decimal(15,2)" json:"projected_value_5_years"`
	ProjectedValue10Years    decimal.Decimal `gorm:"type:decimal(15,2)" json:"projected_value_10_years"`

	// Relationships
	User UserProfile `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

// BeforeCreate hook to set UUID and calculate derived fields
func (h *HousingOption) BeforeCreate(tx *gorm.DB) error {
	if h.ID == uuid.Nil {
		h.ID = uuid.New()
	}

	// Calculate derived fields
	h.calculateDerivedFields()

	return nil
}

// BeforeUpdate hook to recalculate derived fields
func (h *HousingOption) BeforeUpdate(tx *gorm.DB) error {
	h.calculateDerivedFields()
	return nil
}

// calculateDerivedFields calculates fields that depend on other fields
func (h *HousingOption) calculateDerivedFields() {
	// Calculate price per square foot
	if h.FloorArea.GreaterThan(decimal.Zero) {
		h.PricePerSqft = h.PropertyPrice.Div(h.FloorArea).Round(2)
	}

	// Calculate total grants
	h.TotalGrants = h.CPFHousingGrant.Add(h.FamilyGrant).Add(h.ProximityGrant).Add(h.OtherGrants)

	// Calculate down payment percentage
	if h.PropertyPrice.GreaterThan(decimal.Zero) {
		h.DownPaymentPercent = h.DownPaymentAmount.Div(h.PropertyPrice)
	}

	// Calculate cash payment (down payment minus CPF usage)
	h.CashPayment = h.DownPaymentAmount.Sub(h.CPFUsageOA)
	if h.CashPayment.LessThan(decimal.Zero) {
		h.CashPayment = decimal.Zero
	}

	// Calculate total upfront costs
	h.TotalUpfrontCosts = h.DownPaymentAmount.Add(h.StampDuty).Add(h.LegalFees).Add(h.SurveyFees).Add(h.RenovationCosts)

	// Calculate total loan payment and interest
	if h.LoanTenure > 0 {
		totalPayments := h.MonthlyPayment.Mul(decimal.NewFromInt(int64(h.LoanTenure * 12)))
		h.TotalLoanPayment = totalPayments
		h.TotalInterest = totalPayments.Sub(h.LoanAmount)
	}

	// Calculate affordability ratios
	if h.HouseholdIncome.GreaterThan(decimal.Zero) {
		h.MSR = h.MonthlyPayment.Div(h.HouseholdIncome)

		// TDSR includes other debt obligations (simplified here)
		totalMonthlyDebt := h.MonthlyPayment // In reality, would include other loans
		h.TDSR = totalMonthlyDebt.Div(h.HouseholdIncome)
	}

	// Check compliance with MSR and TDSR limits
	h.checkAffordabilityCompliance()

	// Calculate future property values
	h.calculateFutureProjections()
}

// checkAffordabilityCompliance checks MSR and TDSR compliance
func (h *HousingOption) checkAffordabilityCompliance() {
	// MSR limits vary by property type
	var msrLimit decimal.Decimal
	if h.PropertyType == HDBFlat {
		msrLimit = decimal.NewFromFloat(0.30) // 30% for HDB
	} else {
		msrLimit = decimal.NewFromFloat(0.30) // 30% for private property
	}

	// TDSR limit is 60% for all property types
	tdsrLimit := decimal.NewFromFloat(0.60)

	h.MSRCompliant = h.MSR.LessThanOrEqual(msrLimit)
	h.TDSRCompliant = h.TDSR.LessThanOrEqual(tdsrLimit)
	h.IsAffordable = h.MSRCompliant && h.TDSRCompliant
}

// calculateFutureProjections calculates projected property values
func (h *HousingOption) calculateFutureProjections() {
	if h.PropertyAppreciationRate.IsZero() {
		// Use default appreciation rates by property type
		switch h.PropertyType {
		case HDBFlat:
			h.PropertyAppreciationRate = decimal.NewFromFloat(0.02) // 2% for HDB
		case Condominium:
			h.PropertyAppreciationRate = decimal.NewFromFloat(0.03) // 3% for private
		case LandedProperty:
			h.PropertyAppreciationRate = decimal.NewFromFloat(0.035) // 3.5% for landed
		default:
			h.PropertyAppreciationRate = decimal.NewFromFloat(0.025) // 2.5% default
		}
	}

	// Calculate compound appreciation
	appreciationFactor5Years := decimal.NewFromInt(1).Add(h.PropertyAppreciationRate).Pow(decimal.NewFromInt(5))
	appreciationFactor10Years := decimal.NewFromInt(1).Add(h.PropertyAppreciationRate).Pow(decimal.NewFromInt(10))

	h.ProjectedValue5Years = h.PropertyPrice.Mul(appreciationFactor5Years).Round(2)
	h.ProjectedValue10Years = h.PropertyPrice.Mul(appreciationFactor10Years).Round(2)
}

// GetEffectivePrice returns the property price after grants
func (h *HousingOption) GetEffectivePrice() decimal.Decimal {
	return h.PropertyPrice.Sub(h.TotalGrants)
}

// GetLoanToValue calculates the loan-to-value ratio
func (h *HousingOption) GetLoanToValue() decimal.Decimal {
	if h.PropertyPrice.Equal(decimal.Zero) {
		return decimal.Zero
	}
	return h.LoanAmount.Div(h.PropertyPrice)
}

// GetTotalCostOfOwnership calculates total cost including loan interest
func (h *HousingOption) GetTotalCostOfOwnership() decimal.Decimal {
	return h.TotalUpfrontCosts.Add(h.TotalLoanPayment)
}

// GetMonthlyTotalCost calculates total monthly housing cost including maintenance
func (h *HousingOption) GetMonthlyTotalCost() decimal.Decimal {
	// Estimate maintenance costs based on property type
	var maintenanceFactor decimal.Decimal
	switch h.PropertyType {
	case HDBFlat:
		maintenanceFactor = decimal.NewFromFloat(0.005) // 0.5% of property value annually
	case Condominium:
		maintenanceFactor = decimal.NewFromFloat(0.008) // 0.8% including condo fees
	case LandedProperty:
		maintenanceFactor = decimal.NewFromFloat(0.01) // 1% for landed property
	default:
		maintenanceFactor = decimal.NewFromFloat(0.006)
	}

	monthlyMaintenance := h.PropertyPrice.Mul(maintenanceFactor).Div(decimal.NewFromInt(12))
	return h.MonthlyPayment.Add(monthlyMaintenance)
}

// GetROI calculates return on investment for the property
func (h *HousingOption) GetROI(yearsHeld int) decimal.Decimal {
	if yearsHeld <= 0 || h.TotalUpfrontCosts.Equal(decimal.Zero) {
		return decimal.Zero
	}

	// Calculate future value based on years held
	appreciationFactor := decimal.NewFromInt(1).Add(h.PropertyAppreciationRate).Pow(decimal.NewFromInt(int64(yearsHeld)))
	futureValue := h.PropertyPrice.Mul(appreciationFactor)

	// Calculate total cost (upfront + loan payments for years held)
	loanPayments := h.MonthlyPayment.Mul(decimal.NewFromInt(int64(yearsHeld * 12)))
	totalInvestment := h.TotalUpfrontCosts.Add(loanPayments)

	// Calculate remaining loan balance (simplified)
	remainingLoanBalance := h.LoanAmount // Simplified - should calculate actual remaining balance

	// Net gain = Future value - Remaining loan balance - Total investment
	netGain := futureValue.Sub(remainingLoanBalance).Sub(totalInvestment)

	// ROI = (Net gain / Total investment) * 100
	if totalInvestment.GreaterThan(decimal.Zero) {
		return netGain.Div(totalInvestment).Mul(decimal.NewFromInt(100)).Round(2)
	}

	return decimal.Zero
}

// IsHDBEligible checks basic HDB eligibility criteria
func (h *HousingOption) IsHDBEligible(age int, citizenship string, householdIncome decimal.Decimal) bool {
	if h.PropertyType != HDBFlat {
		return true // Non-HDB properties don't have these restrictions
	}

	// Basic age requirement
	if age < 21 {
		return false
	}

	// Citizenship requirement
	if citizenship != "Citizen" && citizenship != "PR" {
		return false
	}

	// Income ceiling (varies by flat type)
	var incomeLimit decimal.Decimal
	switch h.HDBFlatType {
	case TwoRoom, ThreeRoom, FourRoom, FiveRoom:
		incomeLimit = decimal.NewFromInt(14000) // $14,000 for most flat types
	case Executive:
		incomeLimit = decimal.NewFromInt(21000) // $21,000 for executive flats
	default:
		incomeLimit = decimal.NewFromInt(14000)
	}

	if householdIncome.GreaterThan(incomeLimit) {
		return false
	}

	return true
}

// CompareWith compares this housing option with another
func (h *HousingOption) CompareWith(other *HousingOption) map[string]interface{} {
	comparison := map[string]interface{}{
		"price_difference":          h.PropertyPrice.Sub(other.PropertyPrice),
		"monthly_payment_difference": h.MonthlyPayment.Sub(other.MonthlyPayment),
		"total_cost_difference":     h.GetTotalCostOfOwnership().Sub(other.GetTotalCostOfOwnership()),
		"area_difference":           h.FloorArea.Sub(other.FloorArea),
		"price_per_sqft_difference": h.PricePerSqft.Sub(other.PricePerSqft),
		"better_affordability":      h.IsAffordable && !other.IsAffordable,
		"better_location":           "", // Would need location scoring logic
		"better_value":              h.PricePerSqft.LessThan(other.PricePerSqft),
	}

	return comparison
}

// GetAffordabilityScore calculates an affordability score (0-100)
func (h *HousingOption) GetAffordabilityScore() decimal.Decimal {
	score := decimal.Zero

	// MSR score (40 points max)
	if h.MSRCompliant {
		msrScore := decimal.NewFromInt(40).Sub(h.MSR.Mul(decimal.NewFromInt(100)))
		if msrScore.GreaterThan(decimal.Zero) {
			score = score.Add(msrScore)
		}
	}

	// TDSR score (30 points max)
	if h.TDSRCompliant {
		tdsrScore := decimal.NewFromInt(30).Sub(h.TDSR.Mul(decimal.NewFromInt(50)))
		if tdsrScore.GreaterThan(decimal.Zero) {
			score = score.Add(tdsrScore)
		}
	}

	// Down payment score (20 points max) - lower down payment is better
	downPaymentRatio := h.DownPaymentPercent
	if downPaymentRatio.LessThan(decimal.NewFromFloat(0.20)) {
		score = score.Add(decimal.NewFromInt(20))
	} else {
		downPaymentScore := decimal.NewFromInt(20).Sub(downPaymentRatio.Mul(decimal.NewFromInt(50)))
		if downPaymentScore.GreaterThan(decimal.Zero) {
			score = score.Add(downPaymentScore)
		}
	}

	// Grant benefits (10 points max)
	if h.TotalGrants.GreaterThan(decimal.Zero) {
		grantRatio := h.TotalGrants.Div(h.PropertyPrice)
		if grantRatio.GreaterThan(decimal.NewFromFloat(0.10)) {
			score = score.Add(decimal.NewFromInt(10))
		} else {
			score = score.Add(grantRatio.Mul(decimal.NewFromInt(100)))
		}
	}

	// Cap at 100
	if score.GreaterThan(decimal.NewFromInt(100)) {
		score = decimal.NewFromInt(100)
	}

	return score.Round(1)
}

// Validate performs validation on housing option data
func (h *HousingOption) Validate() error {
	if h.UserID == uuid.Nil {
		return errors.New("user ID is required")
	}

	if h.Name == "" {
		return errors.New("property name is required")
	}

	if h.PropertyPrice.LessThanOrEqual(decimal.Zero) {
		return ErrInvalidPropertyPrice
	}

	if h.DownPaymentAmount.LessThan(decimal.Zero) {
		return ErrInvalidDownPayment
	}

	if h.LoanTenure < 5 || h.LoanTenure > 35 {
		return ErrInvalidLoanTenure
	}

	if h.InterestRate.LessThan(decimal.Zero) || h.InterestRate.GreaterThan(decimal.NewFromFloat(0.20)) {
		return errors.New("interest rate must be between 0% and 20%")
	}

	// Validate property type
	validPropertyTypes := []PropertyType{HDBFlat, Condominium, LandedProperty, ExecutiveFlat}
	validType := false
	for _, validPropType := range validPropertyTypes {
		if h.PropertyType == validPropType {
			validType = true
			break
		}
	}
	if !validType {
		return errors.New("invalid property type")
	}

	// Validate loan type
	validLoanTypes := []LoanType{HDBLoan, BankLoan}
	validLoan := false
	for _, validLoanType := range validLoanTypes {
		if h.LoanType == validLoanType {
			validLoan = true
			break
		}
	}
	if !validLoan {
		return errors.New("invalid loan type")
	}

	return nil
}