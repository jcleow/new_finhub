package financialvalidator

import (
	"github.com/shopspring/decimal"
	"strings"
)

// FinancialValidatorImpl implements the FinancialValidator interface
type FinancialValidatorImpl struct {
	precisionTolerance decimal.Decimal
	validationRules    ValidationRuleSet
}

// NewFinancialValidator creates a new financial validator instance
func NewFinancialValidator() FinancialValidator {
	return &FinancialValidatorImpl{
		precisionTolerance: decimal.NewFromFloat(0.01), // $0.01 tolerance
		validationRules:    initializeValidationRules(),
	}
}

// initializeValidationRules sets up standard financial validation rules
func initializeValidationRules() ValidationRuleSet {
	return ValidationRuleSet{
		MaxSalary:            decimal.NewFromInt(1000000),  // $1M max salary
		MinSalary:            decimal.NewFromInt(0),        // $0 min (can be unemployed)
		MaxCPFBalance:        decimal.NewFromInt(10000000), // $10M max CPF
		MaxAge:               120,                          // 120 years max age
		MinAge:               0,                            // Newborn min age
		MaxProjectionYears:   50,                           // 50 years max projection
		MinProjectionYears:   1,                            // 1 year min projection
		MaxGrowthRate:        decimal.NewFromFloat(1.0),    // 100% max growth
		MinGrowthRate:        decimal.NewFromFloat(-0.9),   // -90% min growth (market crash)
		PrecisionPlaces:      2,                            // 2 decimal places for currency
	}
}

// GetValidationRules returns the current validation rules
func (f *FinancialValidatorImpl) GetValidationRules() ValidationRuleSet {
	return f.validationRules
}

// SetPrecisionTolerance sets the precision tolerance for financial calculations
func (f *FinancialValidatorImpl) SetPrecisionTolerance(tolerance decimal.Decimal) {
	f.precisionTolerance = tolerance
}

// ValidateCalculationAccuracy validates that calculation results meet precision requirements
func (f *FinancialValidatorImpl) ValidateCalculationAccuracy(input AccuracyValidationInput) AccuracyValidationResult {
	issues := []AccuracyIssue{}
	totalTests := len(input.TestCases)
	passedTests := 0

	for _, testCase := range input.TestCases {
		difference := testCase.Expected.Sub(testCase.Actual).Abs()
		withinTolerance := difference.LessThanOrEqual(f.precisionTolerance)

		if withinTolerance {
			passedTests++
		} else {
			relativeError := decimal.Zero
			if testCase.Expected.GreaterThan(decimal.Zero) {
				relativeError = difference.Div(testCase.Expected).Mul(decimal.NewFromInt(100))
			}

			issues = append(issues, AccuracyIssue{
				TestCase:        testCase.Description,
				Expected:        testCase.Expected,
				Actual:          testCase.Actual,
				Difference:      difference,
				RelativeError:   relativeError.Round(4),
				Severity:        f.determineSeverity(difference, testCase.Expected),
			})
		}
	}

	accuracyPercentage := decimal.Zero
	if totalTests > 0 {
		accuracyPercentage = decimal.NewFromInt(int64(passedTests)).Div(decimal.NewFromInt(int64(totalTests))).Mul(decimal.NewFromInt(100))
	}

	meetsRequirement := accuracyPercentage.GreaterThanOrEqual(input.RequiredAccuracy)

	return AccuracyValidationResult{
		MeetsRequirement:    meetsRequirement,
		AccuracyPercentage:  accuracyPercentage.Round(4),
		TotalTests:          totalTests,
		PassedTests:         passedTests,
		FailedTests:         totalTests - passedTests,
		Issues:              issues,
		PrecisionTolerance:  f.precisionTolerance,
	}
}

// ValidateFinancialData validates financial data for consistency and reasonableness
func (f *FinancialValidatorImpl) ValidateFinancialData(input FinancialDataInput) FinancialDataValidationResult {
	issues := []ValidationIssue{}
	warnings := []ValidationWarning{}

	// Validate basic constraints
	if input.Age < f.validationRules.MinAge || input.Age > f.validationRules.MaxAge {
		issues = append(issues, ValidationIssue{
			Field:       "Age",
			Value:       decimal.NewFromInt(int64(input.Age)),
			Issue:       "Age is outside acceptable range",
			Severity:    "ERROR",
		})
	}

	if input.MonthlySalary.LessThan(f.validationRules.MinSalary) || input.MonthlySalary.GreaterThan(f.validationRules.MaxSalary) {
		issues = append(issues, ValidationIssue{
			Field:       "MonthlySalary",
			Value:       input.MonthlySalary,
			Issue:       "Salary is outside reasonable range",
			Severity:    "ERROR",
		})
	}

	// Validate CPF balances
	totalCPF := input.CPFOABalance.Add(input.CPFSABalance).Add(input.CPFMABalance)
	if totalCPF.GreaterThan(f.validationRules.MaxCPFBalance) {
		issues = append(issues, ValidationIssue{
			Field:       "TotalCPF",
			Value:       totalCPF,
			Issue:       "Total CPF balance exceeds maximum realistic amount",
			Severity:    "ERROR",
		})
	}

	// Check CPF balance reasonableness against age and salary
	expectedCPFRange := f.calculateExpectedCPFRange(input.Age, input.MonthlySalary)
	if totalCPF.LessThan(expectedCPFRange.Min.Mul(decimal.NewFromFloat(0.1))) {
		warnings = append(warnings, ValidationWarning{
			Field:       "TotalCPF",
			Value:       totalCPF,
			Warning:     "CPF balance appears unusually low for age and salary",
			Suggestion:  "Verify CPF contribution history",
		})
	}

	if totalCPF.GreaterThan(expectedCPFRange.Max.Mul(decimal.NewFromFloat(2.0))) {
		warnings = append(warnings, ValidationWarning{
			Field:       "TotalCPF",
			Value:       totalCPF,
			Warning:     "CPF balance appears unusually high for age and salary",
			Suggestion:  "Check for additional contributions or inheritances",
		})
	}

	// Validate negative values
	if input.CPFOABalance.LessThan(decimal.Zero) {
		issues = append(issues, ValidationIssue{
			Field:       "CPFOABalance",
			Value:       input.CPFOABalance,
			Issue:       "CPF OA balance cannot be negative",
			Severity:    "ERROR",
		})
	}

	if input.CPFSABalance.LessThan(decimal.Zero) {
		issues = append(issues, ValidationIssue{
			Field:       "CPFSABalance",
			Value:       input.CPFSABalance,
			Issue:       "CPF SA balance cannot be negative",
			Severity:    "ERROR",
		})
	}

	if input.CPFMABalance.LessThan(decimal.Zero) {
		issues = append(issues, ValidationIssue{
			Field:       "CPFMABalance",
			Value:       input.CPFMABalance,
			Issue:       "CPF MA balance cannot be negative",
			Severity:    "ERROR",
		})
	}

	// Validate projection parameters
	if input.YearsToProject < f.validationRules.MinProjectionYears || input.YearsToProject > f.validationRules.MaxProjectionYears {
		issues = append(issues, ValidationIssue{
			Field:       "YearsToProject",
			Value:       decimal.NewFromInt(int64(input.YearsToProject)),
			Issue:       "Projection years outside acceptable range",
			Severity:    "ERROR",
		})
	}

	if input.SalaryGrowthRate.LessThan(f.validationRules.MinGrowthRate) || input.SalaryGrowthRate.GreaterThan(f.validationRules.MaxGrowthRate) {
		issues = append(issues, ValidationIssue{
			Field:       "SalaryGrowthRate",
			Value:       input.SalaryGrowthRate,
			Issue:       "Salary growth rate outside reasonable range",
			Severity:    "ERROR",
		})
	}

	// Check for unrealistic growth rate
	if input.SalaryGrowthRate.GreaterThan(decimal.NewFromFloat(0.20)) {
		warnings = append(warnings, ValidationWarning{
			Field:       "SalaryGrowthRate",
			Value:       input.SalaryGrowthRate,
			Warning:     "Salary growth rate above 20% annually is optimistic",
			Suggestion:  "Consider more conservative growth assumptions",
		})
	}

	isValid := len(issues) == 0

	return FinancialDataValidationResult{
		IsValid:              isValid,
		Issues:               issues,
		Warnings:             warnings,
		ValidationSummary:    f.generateValidationSummary(isValid, len(issues), len(warnings)),
	}
}

// ValidateBusinessRules validates business-specific financial rules
func (f *FinancialValidatorImpl) ValidateBusinessRules(input BusinessRuleInput) BusinessRuleValidationResult {
	violations := []BusinessRuleViolation{}

	// CPF Contribution Limits
	if input.CPFContribution.GreaterThan(decimal.NewFromInt(37740)) { // 2024 limit
		violations = append(violations, BusinessRuleViolation{
			Rule:        "CPF Annual Contribution Limit",
			Description: "Annual CPF contribution exceeds maximum allowed",
			Value:       input.CPFContribution,
			Limit:       decimal.NewFromInt(37740),
			Severity:    "ERROR",
		})
	}

	// CPF Salary Ceiling
	monthlySalaryCeiling := decimal.NewFromInt(6000)
	if input.MonthlySalary.GreaterThan(monthlySalaryCeiling) {
		violations = append(violations, BusinessRuleViolation{
			Rule:        "CPF Salary Ceiling",
			Description: "Monthly salary exceeds CPF contribution ceiling",
			Value:       input.MonthlySalary,
			Limit:       monthlySalaryCeiling,
			Severity:    "WARNING",
		})
	}

	// Medisave Minimum Sum
	medisaveMinSum := decimal.NewFromInt(68500) // 2024 minimum sum
	if input.Age >= 55 && input.CPFMABalance.LessThan(medisaveMinSum) {
		violations = append(violations, BusinessRuleViolation{
			Rule:        "Medisave Minimum Sum",
			Description: "CPF MA balance below required minimum sum for age 55+",
			Value:       input.CPFMABalance,
			Limit:       medisaveMinSum,
			Severity:    "WARNING",
		})
	}

	// Retirement Sum Requirements
	if input.Age >= 55 {
		basicRetirementSum := decimal.NewFromInt(198800) // 2024 BRS
		totalRetirement := input.CPFOABalance.Add(input.CPFSABalance)

		if totalRetirement.LessThan(basicRetirementSum) {
			violations = append(violations, BusinessRuleViolation{
				Rule:        "Basic Retirement Sum",
				Description: "Combined OA and SA balance below Basic Retirement Sum",
				Value:       totalRetirement,
				Limit:       basicRetirementSum,
				Severity:    "WARNING",
			})
		}
	}

	// HDB Purchase Eligibility (simplified)
	if input.Age >= 21 && input.Age <= 65 {
		combinedIncome := input.MonthlySalary.Mul(decimal.NewFromInt(2)) // Assume spouse has similar income
		hdbIncomeLimit := decimal.NewFromInt(14000)

		if combinedIncome.GreaterThan(hdbIncomeLimit) {
			violations = append(violations, BusinessRuleViolation{
				Rule:        "HDB Income Ceiling",
				Description: "Combined household income may exceed HDB eligibility limits",
				Value:       combinedIncome,
				Limit:       hdbIncomeLimit,
				Severity:    "INFO",
			})
		}
	}

	meetsRequirements := f.checkCriticalViolations(violations)

	return BusinessRuleValidationResult{
		MeetsRequirements: meetsRequirements,
		Violations:        violations,
		ComplianceScore:   f.calculateComplianceScore(violations),
		Summary:           f.generateBusinessRuleSummary(violations),
	}
}

// ValidateDataIntegrity validates data integrity and consistency
func (f *FinancialValidatorImpl) ValidateDataIntegrity(input DataIntegrityInput) DataIntegrityValidationResult {
	issues := []DataIntegrityIssue{}

	// Check for data consistency
	for field, value := range input.DataFields {
		if f.containsInvalidCharacters(field, value) {
			issues = append(issues, DataIntegrityIssue{
				Field:       field,
				Issue:       "Contains invalid characters or format",
				Severity:    "ERROR",
			})
		}

		if f.exceedsPrecision(value) {
			issues = append(issues, DataIntegrityIssue{
				Field:       field,
				Issue:       "Exceeds required precision for financial data",
				Severity:    "WARNING",
			})
		}
	}

	// Check for missing required fields
	requiredFields := []string{"MonthlySalary", "Age", "CPFOABalance", "CPFSABalance", "CPFMABalance"}
	for _, field := range requiredFields {
		if _, exists := input.DataFields[field]; !exists {
			issues = append(issues, DataIntegrityIssue{
				Field:       field,
				Issue:       "Required field is missing",
				Severity:    "ERROR",
			})
		}
	}

	// Check for data correlation issues
	if len(input.DataFields) >= len(requiredFields) {
		correlationIssues := f.checkDataCorrelation(input.DataFields)
		issues = append(issues, correlationIssues...)
	}

	isIntact := f.countCriticalIssues(issues) == 0

	return DataIntegrityValidationResult{
		IsDataIntact:     isIntact,
		Issues:           issues,
		IntegrityScore:   f.calculateIntegrityScore(issues),
		Recommendations:  f.generateIntegrityRecommendations(issues),
	}
}

// Helper methods

func (f *FinancialValidatorImpl) determineSeverity(difference, expected decimal.Decimal) string {
	if expected.Equal(decimal.Zero) {
		if difference.GreaterThan(decimal.NewFromFloat(0.01)) {
			return "HIGH"
		}
		return "LOW"
	}

	relativeError := difference.Div(expected)
	if relativeError.GreaterThan(decimal.NewFromFloat(0.01)) { // 1%
		return "HIGH"
	} else if relativeError.GreaterThan(decimal.NewFromFloat(0.001)) { // 0.1%
		return "MEDIUM"
	}
	return "LOW"
}

func (f *FinancialValidatorImpl) calculateExpectedCPFRange(age int, salary decimal.Decimal) struct{ Min, Max decimal.Decimal } {
	workingYears := age - 25 // Assume started working at 25
	if workingYears <= 0 {
		return struct{ Min, Max decimal.Decimal }{decimal.Zero, decimal.Zero}
	}

	annualSalary := salary.Mul(decimal.NewFromInt(12))
	estimatedAnnualCPF := annualSalary.Mul(decimal.NewFromFloat(0.37)) // 37% total contribution

	// Rough estimate with compound interest
	estimatedTotal := estimatedAnnualCPF.Mul(decimal.NewFromInt(int64(workingYears))).Mul(decimal.NewFromFloat(1.2)) // 20% interest factor

	return struct{ Min, Max decimal.Decimal }{
		Min: estimatedTotal.Mul(decimal.NewFromFloat(0.3)), // Conservative estimate
		Max: estimatedTotal.Mul(decimal.NewFromFloat(3.0)), // Generous estimate
	}
}

func (f *FinancialValidatorImpl) generateValidationSummary(isValid bool, issueCount, warningCount int) string {
	if isValid {
		if warningCount > 0 {
			return "Data is valid with some warnings"
		}
		return "All validations passed"
	}
	return "Validation failed with errors"
}

func (f *FinancialValidatorImpl) checkCriticalViolations(violations []BusinessRuleViolation) bool {
	for _, violation := range violations {
		if violation.Severity == "ERROR" {
			return false
		}
	}
	return true
}

func (f *FinancialValidatorImpl) calculateComplianceScore(violations []BusinessRuleViolation) decimal.Decimal {
	if len(violations) == 0 {
		return decimal.NewFromInt(100)
	}

	totalDeductions := 0
	for _, violation := range violations {
		switch violation.Severity {
		case "ERROR":
			totalDeductions += 25
		case "WARNING":
			totalDeductions += 10
		case "INFO":
			totalDeductions += 5
		}
	}

	score := 100 - totalDeductions
	if score < 0 {
		score = 0
	}

	return decimal.NewFromInt(int64(score))
}

func (f *FinancialValidatorImpl) generateBusinessRuleSummary(violations []BusinessRuleViolation) string {
	if len(violations) == 0 {
		return "All business rules satisfied"
	}

	errorCount := 0
	warningCount := 0
	for _, violation := range violations {
		if violation.Severity == "ERROR" {
			errorCount++
		} else if violation.Severity == "WARNING" {
			warningCount++
		}
	}

	if errorCount > 0 {
		return "Critical business rule violations found"
	} else if warningCount > 0 {
		return "Some business rule warnings identified"
	}
	return "Minor compliance notes identified"
}

func (f *FinancialValidatorImpl) containsInvalidCharacters(field string, value decimal.Decimal) bool {
	// Convert to string and check for invalid patterns
	valueStr := value.String()

	// Check for reasonable decimal places (max 4 for rates, 2 for currency)
	parts := strings.Split(valueStr, ".")
	if len(parts) > 1 {
		decimalPlaces := len(parts[1])
		if strings.Contains(field, "Rate") && decimalPlaces > 4 {
			return true
		}
		if !strings.Contains(field, "Rate") && decimalPlaces > 2 {
			return true
		}
	}

	return false
}

func (f *FinancialValidatorImpl) exceedsPrecision(value decimal.Decimal) bool {
	// Check if the value has more precision than required for financial calculations
	valueStr := value.String()
	parts := strings.Split(valueStr, ".")
	if len(parts) > 1 {
		return len(parts[1]) > f.validationRules.PrecisionPlaces
	}
	return false
}

func (f *FinancialValidatorImpl) checkDataCorrelation(dataFields map[string]decimal.Decimal) []DataIntegrityIssue {
	issues := []DataIntegrityIssue{}

	// Check if salary and CPF balances are reasonably correlated
	if salary, hasSalary := dataFields["MonthlySalary"]; hasSalary {
		if age, hasAge := dataFields["Age"]; hasAge {
			cpfOA, hasOA := dataFields["CPFOABalance"]
			cpfSA, hasSA := dataFields["CPFSABalance"]
			cpfMA, hasMA := dataFields["CPFMABalance"]

			if hasOA && hasSA && hasMA {
				totalCPF := cpfOA.Add(cpfSA).Add(cpfMA)
				expectedRange := f.calculateExpectedCPFRange(int(age.IntPart()), salary)

				if totalCPF.GreaterThan(expectedRange.Max.Mul(decimal.NewFromFloat(5.0))) {
					issues = append(issues, DataIntegrityIssue{
						Field:    "CPF Balances",
						Issue:    "CPF balances appear extremely high relative to salary and age",
						Severity: "WARNING",
					})
				}
			}
		}
	}

	return issues
}

func (f *FinancialValidatorImpl) countCriticalIssues(issues []DataIntegrityIssue) int {
	count := 0
	for _, issue := range issues {
		if issue.Severity == "ERROR" {
			count++
		}
	}
	return count
}

func (f *FinancialValidatorImpl) calculateIntegrityScore(issues []DataIntegrityIssue) decimal.Decimal {
	if len(issues) == 0 {
		return decimal.NewFromInt(100)
	}

	deductions := 0
	for _, issue := range issues {
		switch issue.Severity {
		case "ERROR":
			deductions += 20
		case "WARNING":
			deductions += 5
		}
	}

	score := 100 - deductions
	if score < 0 {
		score = 0
	}

	return decimal.NewFromInt(int64(score))
}

func (f *FinancialValidatorImpl) generateIntegrityRecommendations(issues []DataIntegrityIssue) []string {
	recommendations := []string{}

	errorCount := 0
	warningCount := 0

	for _, issue := range issues {
		if issue.Severity == "ERROR" {
			errorCount++
		} else if issue.Severity == "WARNING" {
			warningCount++
		}
	}

	if errorCount > 0 {
		recommendations = append(recommendations, "Fix critical data errors before proceeding")
		recommendations = append(recommendations, "Verify data input sources and formats")
	}

	if warningCount > 0 {
		recommendations = append(recommendations, "Review data for consistency and accuracy")
		recommendations = append(recommendations, "Consider validation against external sources")
	}

	if len(issues) == 0 {
		recommendations = append(recommendations, "Data integrity checks passed successfully")
	}

	return recommendations
}