package handlers

import (
	"net/http"
	"strconv"
	"backend/src/services"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// CPFLIFEHandler handles CPF LIFE-related HTTP requests
type CPFLIFEHandler struct {
	cpfLifeService *services.CPFLIFEService
}

// NewCPFLIFEHandler creates a new CPF LIFE handler
func NewCPFLIFEHandler(cpfLifeService *services.CPFLIFEService) *CPFLIFEHandler {
	return &CPFLIFEHandler{
		cpfLifeService: cpfLifeService,
	}
}

// ProjectCPFLIFE handles comprehensive CPF LIFE projections
func (h *CPFLIFEHandler) ProjectCPFLIFE(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "User not authenticated",
		})
		return
	}

	var req services.CPFLIFEProjectionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request data",
			"details": err.Error(),
		})
		return
	}

	projection, err := h.cpfLifeService.ProjectCPFLIFE(userID.(uuid.UUID), req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "CPF LIFE projection completed successfully",
		"data":    projection,
	})
}

// GetCPFLIFEQuote handles quick CPF LIFE payout quotes
func (h *CPFLIFEHandler) GetCPFLIFEQuote(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "User not authenticated",
		})
		return
	}

	// Parse query parameters
	cpfRAAmountStr := c.Query("cpf_ra_amount")
	planType := c.DefaultQuery("plan_type", "Standard")

	if cpfRAAmountStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "CPF RA amount is required",
		})
		return
	}

	cpfRAAmount, err := strconv.ParseFloat(cpfRAAmountStr, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid CPF RA amount",
		})
		return
	}

	if cpfRAAmount <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "CPF RA amount must be greater than 0",
		})
		return
	}

	quote, err := h.cpfLifeService.GetCPFLIFEQuote(userID.(uuid.UUID), cpfRAAmount, planType)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "CPF LIFE quote retrieved successfully",
		"data":    quote,
	})
}

// OptimizeCPFLIFE handles CPF LIFE plan optimization
func (h *CPFLIFEHandler) OptimizeCPFLIFE(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "User not authenticated",
		})
		return
	}

	var req services.CPFLIFEProjectionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request data",
			"details": err.Error(),
		})
		return
	}

	optimal, err := h.cpfLifeService.OptimizeCPFLIFE(userID.(uuid.UUID), req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "CPF LIFE optimization completed successfully",
		"data":    optimal,
	})
}

// CompareCPFLIFEPlans handles comparing different CPF LIFE plans
func (h *CPFLIFEHandler) CompareCPFLIFEPlans(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "User not authenticated",
		})
		return
	}

	var req services.CPFLIFEProjectionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request data",
			"details": err.Error(),
		})
		return
	}

	// Get projections for all plan types
	planTypes := []string{"Standard", "Basic", "Escalating"}
	comparisons := make(map[string]interface{})

	for _, planType := range planTypes {
		tempReq := req
		tempReq.PlanType = planType

		projection, err := h.cpfLifeService.ProjectCPFLIFE(userID.(uuid.UUID), tempReq)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Failed to project " + planType + " plan: " + err.Error(),
			})
			return
		}

		comparisons[planType] = gin.H{
			"monthly_payout":       projection.MonthlyPayouts.SelectedPlan,
			"total_lifetime_payout": calculateTotalPayout(projection.PayoutProjections),
			"bequest_amount":       projection.BequeathableAmount.EstimatedBequest,
			"break_even_analysis":  projection.BreakEvenAnalysis,
			"recommendations":      getPlantTypeRecommendations(planType),
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "CPF LIFE plans compared successfully",
		"data": gin.H{
			"comparison":     comparisons,
			"recommendation": getBestPlanRecommendation(req, comparisons),
		},
	})
}

// GetCPFLIFEEligibility handles checking CPF LIFE eligibility
func (h *CPFLIFEHandler) GetCPFLIFEEligibility(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "User not authenticated",
		})
		return
	}

	// Parse query parameters
	cpfRAAmountStr := c.Query("cpf_ra_amount")
	if cpfRAAmountStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "CPF RA amount is required",
		})
		return
	}

	cpfRAAmount, err := strconv.ParseFloat(cpfRAAmountStr, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid CPF RA amount",
		})
		return
	}

	// Create a minimal request to check eligibility
	req := services.CPFLIFEProjectionRequest{
		CurrentAge:      55, // Default age for eligibility check
		RetirementAge:   65,
		LifeExpectancy:  85,
		CPFRAAmount:     cpfRAAmount,
		PlanType:        "Standard",
		InflationRate:   0.025,
		InterestRate:    0.04,
		IncludeBequest:  false,
	}

	projection, err := h.cpfLifeService.ProjectCPFLIFE(userID.(uuid.UUID), req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "CPF LIFE eligibility checked successfully",
		"data":    projection.EligibilityCheck,
	})
}

// GetCPFLIFEPayoutSchedule handles getting detailed payout schedule
func (h *CPFLIFEHandler) GetCPFLIFEPayoutSchedule(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "User not authenticated",
		})
		return
	}

	var req services.CPFLIFEProjectionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request data",
			"details": err.Error(),
		})
		return
	}

	projection, err := h.cpfLifeService.ProjectCPFLIFE(userID.(uuid.UUID), req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "CPF LIFE payout schedule retrieved successfully",
		"data": gin.H{
			"monthly_payouts":    projection.MonthlyPayouts,
			"payout_projections": projection.PayoutProjections,
			"inflation_impact":   projection.InflationImpact,
		},
	})
}

// GetCPFLIFESensitivityAnalysis handles sensitivity analysis
func (h *CPFLIFEHandler) GetCPFLIFESensitivityAnalysis(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "User not authenticated",
		})
		return
	}

	var req services.CPFLIFEProjectionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request data",
			"details": err.Error(),
		})
		return
	}

	projection, err := h.cpfLifeService.ProjectCPFLIFE(userID.(uuid.UUID), req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "CPF LIFE sensitivity analysis completed successfully",
		"data": gin.H{
			"sensitivity_analysis": projection.SensitivityAnalysis,
			"break_even_analysis":  projection.BreakEvenAnalysis,
			"recommendations":      projection.Recommendations,
		},
	})
}

// CalculateBequestProjection handles bequest amount projections
func (h *CPFLIFEHandler) CalculateBequestProjection(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "User not authenticated",
		})
		return
	}

	var req services.CPFLIFEProjectionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request data",
			"details": err.Error(),
		})
		return
	}

	// Ensure bequest calculation is enabled
	req.IncludeBequest = true

	projection, err := h.cpfLifeService.ProjectCPFLIFE(userID.(uuid.UUID), req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "CPF LIFE bequest projection completed successfully",
		"data": gin.H{
			"bequeathable_amount": projection.BequeathableAmount,
			"plan_comparison":     extractBequestFromComparison(projection.PlanComparison),
			"recommendations":     filterBequestRecommendations(projection.Recommendations),
		},
	})
}

// GetCPFLIFEInflationImpact handles inflation impact analysis
func (h *CPFLIFEHandler) GetCPFLIFEInflationImpact(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "User not authenticated",
		})
		return
	}

	var req services.CPFLIFEProjectionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request data",
			"details": err.Error(),
		})
		return
	}

	projection, err := h.cpfLifeService.ProjectCPFLIFE(userID.(uuid.UUID), req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "CPF LIFE inflation impact analysis completed successfully",
		"data": gin.H{
			"inflation_impact":    projection.InflationImpact,
			"nominal_vs_real":     projection.InflationImpact.NominalVsReal,
			"protection_analysis": getInflationProtectionAnalysis(req.PlanType),
			"recommendations":     projection.InflationImpact.Recommendations,
		},
	})
}

// GetCPFLIFESimpleCalculator handles simple CPF LIFE calculations
func (h *CPFLIFEHandler) GetCPFLIFESimpleCalculator(c *gin.Context) {
	// Parse query parameters for simple calculation
	ageStr := c.Query("age")
	cpfRAAmountStr := c.Query("cpf_ra_amount")
	planType := c.DefaultQuery("plan_type", "Standard")

	if ageStr == "" || cpfRAAmountStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Age and CPF RA amount are required",
		})
		return
	}

	age, err := strconv.Atoi(ageStr)
	if err != nil || age < 55 || age > 90 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid age (must be between 55 and 90)",
		})
		return
	}

	cpfRAAmount, err := strconv.ParseFloat(cpfRAAmountStr, 64)
	if err != nil || cpfRAAmount <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid CPF RA amount",
		})
		return
	}

	// Simple calculation (mock - in real implementation would use actual CPF LIFE formulas)
	var monthlyPayout float64
	switch planType {
	case "Basic":
		monthlyPayout = cpfRAAmount * 0.003 // 0.3% of RA per month
	case "Escalating":
		monthlyPayout = cpfRAAmount * 0.0035 // 0.35% of RA per month initially
	default: // Standard
		monthlyPayout = cpfRAAmount * 0.004 // 0.4% of RA per month
	}

	// Adjust for age (older age = higher payout)
	ageFactor := 1 + float64(age-55)*0.01 // 1% increase per year after 55
	monthlyPayout *= ageFactor

	result := gin.H{
		"age":                age,
		"cpf_ra_amount":      cpfRAAmount,
		"plan_type":          planType,
		"monthly_payout":     monthlyPayout,
		"annual_payout":      monthlyPayout * 12,
		"payout_percentage":  (monthlyPayout * 12 / cpfRAAmount) * 100,
		"break_even_years":   int(cpfRAAmount / (monthlyPayout * 12)),
		"note":               "This is a simplified calculation. Use full projection for accurate results.",
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Simple CPF LIFE calculation completed",
		"data":    result,
	})
}

// Helper functions

func calculateTotalPayout(projections []services.PayoutProjection) float64 {
	total := 0.0
	for _, proj := range projections {
		total += proj.AnnualPayout
	}
	return total
}

func getPlantTypeRecommendations(planType string) []string {
	switch planType {
	case "Basic":
		return []string{
			"Best for those with other retirement income sources",
			"Maximizes bequest for beneficiaries",
			"Lower monthly payouts but higher preserved amount",
		}
	case "Escalating":
		return []string{
			"Provides inflation protection",
			"Higher payouts in later years",
			"Good for those concerned about longevity",
		}
	default: // Standard
		return []string{
			"Balanced approach suitable for most people",
			"Moderate payouts with reasonable bequest protection",
			"Good baseline option",
		}
	}
}

func getBestPlanRecommendation(req services.CPFLIFEProjectionRequest, comparisons map[string]interface{}) string {
	if req.IncludeBequest {
		return "Basic plan recommended for maximum bequest preservation"
	}
	if req.InflationRate > 0.025 {
		return "Escalating plan recommended for inflation protection"
	}
	return "Standard plan recommended for balanced benefits"
}

func extractBequestFromComparison(comparisons []services.PlanComparison) []gin.H {
	result := []gin.H{}
	for _, comp := range comparisons {
		result = append(result, gin.H{
			"plan_type":      comp.PlanType,
			"bequest_amount": comp.BequestAmount,
			"monthly_payout": comp.MonthlyPayout,
		})
	}
	return result
}

func filterBequestRecommendations(recommendations []string) []string {
	var filtered []string
	for _, rec := range recommendations {
		if contains(rec, "bequest") || contains(rec, "Basic") || contains(rec, "beneficiaries") {
			filtered = append(filtered, rec)
		}
	}
	return filtered
}

func getInflationProtectionAnalysis(planType string) gin.H {
	switch planType {
	case "Escalating":
		return gin.H{
			"protection_level": "High",
			"mechanism":        "Annual payout increases",
			"effectiveness":    "Excellent for long-term inflation protection",
		}
	case "Basic":
		return gin.H{
			"protection_level": "Low",
			"mechanism":        "Fixed payouts",
			"effectiveness":    "Minimal inflation protection",
		}
	default:
		return gin.H{
			"protection_level": "Medium",
			"mechanism":        "Fixed payouts with longevity insurance",
			"effectiveness":    "Some protection through guaranteed payments",
		}
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr ||
		(len(s) > len(substr) && (s[:len(substr)] == substr || s[len(s)-len(substr):] == substr)))
}