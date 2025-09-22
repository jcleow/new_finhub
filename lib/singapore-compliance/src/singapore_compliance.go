package singaporecompliance

import (
	"errors"
	"github.com/shopspring/decimal"
	"time"
)

// SingaporeComplianceImpl implements the SingaporeCompliance interface
type SingaporeComplianceImpl struct {
	pdpaRules     PDPARules
	cpfRules      CPFComplianceRules
	auditSettings AuditSettings
}

// NewSingaporeCompliance creates a new Singapore compliance checker instance
func NewSingaporeCompliance() SingaporeCompliance {
	return &SingaporeComplianceImpl{
		pdpaRules:     initializePDPARules(),
		cpfRules:      initializeCPFRules(),
		auditSettings: initializeAuditSettings(),
	}
}

// initializePDPARules sets up PDPA compliance rules
func initializePDPARules() PDPARules {
	return PDPARules{
		DataRetentionPeriod:    time.Hour * 24 * 365 * 7, // 7 years
		ConsentRequired:        true,
		DataMinimization:       true,
		PurposeLimitation:      true,
		AccuracyRequirement:    true,
		SecuritySafeguards:     true,
		AccessRequestDeadline:  time.Hour * 24 * 30, // 30 days
		CorrectionDeadline:     time.Hour * 24 * 30, // 30 days
		BreachNotificationTime: time.Hour * 72,      // 72 hours
		RequiredConsents: []ConsentType{
			ConsentCollection,
			ConsentUse,
			ConsentDisclosure,
		},
		SensitiveDataCategories: []string{
			"financial_data",
			"identity_data",
			"employment_data",
			"health_data",
		},
	}
}

// initializeCPFRules sets up CPF compliance rules
func initializeCPFRules() CPFComplianceRules {
	return CPFComplianceRules{
		ContributionLimits: map[string]decimal.Decimal{
			"annual_wage_ceiling":    decimal.NewFromInt(72000),  // $6,000 x 12
			"annual_contribution":    decimal.NewFromInt(37740),  // Max annual CPF contribution
			"voluntary_contribution": decimal.NewFromInt(37740),  // Max voluntary contribution
		},
		WithdrawalRules: WithdrawalRules{
			MinimumAge:        55,
			RetirementAge:     65,
			BasicRetirementSum: decimal.NewFromInt(198800), // 2024 BRS
			FullRetirementSum:  decimal.NewFromInt(205800), // 2024 FRS
			EnhancedRetirementSum: decimal.NewFromInt(308700), // 2024 ERS
		},
		InterestRates: map[string]decimal.Decimal{
			"ordinary_account": decimal.NewFromFloat(0.025), // 2.5%
			"special_account":  decimal.NewFromFloat(0.04),  // 4.0%
			"medisave_account": decimal.NewFromFloat(0.04),  // 4.0%
		},
		AccountLimits: map[string]decimal.Decimal{
			"medisave_minimum_sum": decimal.NewFromInt(68500), // 2024 minimum sum
			"cpf_life_minimum":     decimal.NewFromInt(60000), // Minimum for CPF LIFE
		},
	}
}

// initializeAuditSettings sets up audit trail requirements
func initializeAuditSettings() AuditSettings {
	return AuditSettings{
		LogRetentionPeriod:  time.Hour * 24 * 365 * 7, // 7 years
		RequiredLogFields:   []string{"timestamp", "user_id", "action", "data_accessed", "ip_address"},
		EncryptionRequired:  true,
		AccessMonitoring:    true,
		ComplianceReporting: true,
		AuditFrequency:      time.Hour * 24 * 30, // Monthly audits
	}
}

// GetPDPARules returns the current PDPA compliance rules
func (s *SingaporeComplianceImpl) GetPDPARules() PDPARules {
	return s.pdpaRules
}

// GetCPFRules returns the current CPF compliance rules
func (s *SingaporeComplianceImpl) GetCPFRules() CPFComplianceRules {
	return s.cpfRules
}

// CheckPDPACompliance checks PDPA compliance for data handling
func (s *SingaporeComplianceImpl) CheckPDPACompliance(input PDPAComplianceInput) PDPAComplianceResult {
	violations := []ComplianceViolation{}
	recommendations := []string{}

	// Check consent requirements
	if s.pdpaRules.ConsentRequired {
		for _, requiredConsent := range s.pdpaRules.RequiredConsents {
			if !s.hasConsent(input.UserConsents, requiredConsent) {
				violations = append(violations, ComplianceViolation{
					Rule:        "Consent Requirement",
					Description: "Missing required consent for " + string(requiredConsent),
					Severity:    "HIGH",
					Remediation: "Obtain explicit consent before processing personal data",
				})
			}
		}
	}

	// Check data retention period
	if input.DataAge.Duration() > s.pdpaRules.DataRetentionPeriod {
		violations = append(violations, ComplianceViolation{
			Rule:        "Data Retention Period",
			Description: "Data retained beyond maximum allowed period",
			Severity:    "HIGH",
			Remediation: "Implement automatic data deletion after retention period",
		})
	}

	// Check purpose limitation
	if s.pdpaRules.PurposeLimitation {
		if input.CurrentPurpose != input.ConsentedPurpose {
			violations = append(violations, ComplianceViolation{
				Rule:        "Purpose Limitation",
				Description: "Data being used for purpose different from consented purpose",
				Severity:    "HIGH",
				Remediation: "Obtain new consent for different data usage purpose",
			})
		}
	}

	// Check data minimization
	if s.pdpaRules.DataMinimization {
		if s.hasExcessiveData(input.DataFields, input.Purpose) {
			violations = append(violations, ComplianceViolation{
				Rule:        "Data Minimization",
				Description: "Collecting more data than necessary for stated purpose",
				Severity:    "MEDIUM",
				Remediation: "Review and minimize data collection to essential fields only",
			})
		}
	}

	// Check security safeguards
	if s.pdpaRules.SecuritySafeguards {
		if !input.IsEncrypted {
			violations = append(violations, ComplianceViolation{
				Rule:        "Security Safeguards",
				Description: "Personal data is not properly encrypted",
				Severity:    "HIGH",
				Remediation: "Implement AES-256 encryption for all personal data",
			})
		}

		if !input.HasAccessControls {
			violations = append(violations, ComplianceViolation{
				Rule:        "Security Safeguards",
				Description: "Insufficient access controls for personal data",
				Severity:    "HIGH",
				Remediation: "Implement role-based access controls and authentication",
			})
		}
	}

	// Generate recommendations
	if len(violations) == 0 {
		recommendations = append(recommendations, "PDPA compliance requirements are being met")
		recommendations = append(recommendations, "Continue monitoring for ongoing compliance")
	} else {
		recommendations = append(recommendations, "Address identified violations immediately")
		recommendations = append(recommendations, "Implement regular compliance audits")
		recommendations = append(recommendations, "Consider appointing a Data Protection Officer")
	}

	complianceScore := s.calculateComplianceScore(violations)
	isCompliant := len(s.getCriticalViolations(violations)) == 0

	return PDPAComplianceResult{
		IsCompliant:       isCompliant,
		ComplianceScore:   complianceScore,
		Violations:        violations,
		Recommendations:   recommendations,
		LastAssessed:      time.Now(),
		NextReviewDate:    time.Now().Add(time.Hour * 24 * 90), // 90 days
	}
}

// CheckCPFCompliance checks CPF regulatory compliance
func (s *SingaporeComplianceImpl) CheckCPFCompliance(input CPFComplianceInput) CPFComplianceResult {
	violations := []ComplianceViolation{}
	recommendations := []string{}

	// Check contribution limits
	annualSalary := input.MonthlySalary.Mul(decimal.NewFromInt(12))
	maxWageCeiling := s.cpfRules.ContributionLimits["annual_wage_ceiling"]

	if annualSalary.GreaterThan(maxWageCeiling) {
		// This is informational, not a violation
		recommendations = append(recommendations, "Salary exceeds CPF wage ceiling - contributions capped at ceiling amount")
	}

	if input.AnnualCPFContribution.GreaterThan(s.cpfRules.ContributionLimits["annual_contribution"]) {
		violations = append(violations, ComplianceViolation{
			Rule:        "CPF Contribution Limit",
			Description: "Annual CPF contribution exceeds maximum allowed",
			Severity:    "HIGH",
			Remediation: "Ensure contributions do not exceed annual limit",
		})
	}

	// Check withdrawal compliance for older users
	if input.Age >= s.cpfRules.WithdrawalRules.MinimumAge {
		totalRetirement := input.CPFOABalance.Add(input.CPFSABalance)

		if totalRetirement.LessThan(s.cpfRules.WithdrawalRules.BasicRetirementSum) {
			recommendations = append(recommendations, "CPF balance below Basic Retirement Sum - consider additional contributions")
		}

		// Check if CPF LIFE eligible
		if input.Age >= 55 && input.CPFSABalance.Add(input.CPFOABalance).GreaterThanOrEqual(s.cpfRules.AccountLimits["cpf_life_minimum"]) {
			recommendations = append(recommendations, "Eligible for CPF LIFE - consider enrollment for retirement income")
		}
	}

	// Check Medisave compliance
	if input.Age >= 55 {
		medisaveMinSum := s.cpfRules.AccountLimits["medisave_minimum_sum"]
		if input.CPFMABalance.LessThan(medisaveMinSum) {
			violations = append(violations, ComplianceViolation{
				Rule:        "Medisave Minimum Sum",
				Description: "Medisave account below required minimum sum",
				Severity:    "MEDIUM",
				Remediation: "Top up Medisave account to meet minimum sum requirement",
			})
		}
	}

	// Check account balance consistency
	if input.CPFOABalance.LessThan(decimal.Zero) || input.CPFSABalance.LessThan(decimal.Zero) || input.CPFMABalance.LessThan(decimal.Zero) {
		violations = append(violations, ComplianceViolation{
			Rule:        "Account Balance Integrity",
			Description: "CPF account balance cannot be negative",
			Severity:    "HIGH",
			Remediation: "Verify account balance calculations and data integrity",
		})
	}

	// Generate compliance recommendations
	if len(violations) == 0 {
		recommendations = append(recommendations, "CPF compliance requirements are being met")
	}

	complianceScore := s.calculateComplianceScore(violations)
	isCompliant := len(s.getCriticalViolations(violations)) == 0

	return CPFComplianceResult{
		IsCompliant:       isCompliant,
		ComplianceScore:   complianceScore,
		Violations:        violations,
		Recommendations:   recommendations,
		LastAssessed:      time.Now(),
		NextReviewDate:    time.Now().Add(time.Hour * 24 * 180), // 6 months
		RetirementReadiness: s.assessRetirementReadiness(input),
	}
}

// CreateAuditTrail creates an audit trail entry
func (s *SingaporeComplianceImpl) CreateAuditTrail(entry AuditTrailEntry) error {
	// Validate required fields
	for _, field := range s.auditSettings.RequiredLogFields {
		if !s.hasAuditField(entry, field) {
			return errors.New("missing required audit field: " + field)
		}
	}

	// Validate timestamp
	if entry.Timestamp.IsZero() {
		return errors.New("audit entry must have a valid timestamp")
	}

	// In a real implementation, this would save to an encrypted audit log
	// For now, we'll validate the entry structure
	return nil
}

// GenerateComplianceReport generates a comprehensive compliance report
func (s *SingaporeComplianceImpl) GenerateComplianceReport(input ComplianceReportInput) ComplianceReport {
	report := ComplianceReport{
		ReportID:      generateReportID(),
		GeneratedAt:   time.Now(),
		ReportPeriod:  input.ReportPeriod,
		Organization:  input.Organization,
	}

	// PDPA Compliance Summary
	pdpaCompliant := 0
	pdpaTotal := len(input.PDPAAssessments)
	for _, assessment := range input.PDPAAssessments {
		if assessment.IsCompliant {
			pdpaCompliant++
		}
	}

	report.PDPASummary = ComplianceSummary{
		TotalAssessments:   pdpaTotal,
		CompliantCount:     pdpaCompliant,
		ViolationCount:     pdpaTotal - pdpaCompliant,
		ComplianceRate:     s.calculateRate(pdpaCompliant, pdpaTotal),
		CriticalIssues:     s.countCriticalIssues(input.PDPAAssessments),
	}

	// CPF Compliance Summary
	cpfCompliant := 0
	cpfTotal := len(input.CPFAssessments)
	for _, assessment := range input.CPFAssessments {
		if assessment.IsCompliant {
			cpfCompliant++
		}
	}

	report.CPFSummary = ComplianceSummary{
		TotalAssessments:   cpfTotal,
		CompliantCount:     cpfCompliant,
		ViolationCount:     cpfTotal - cpfCompliant,
		ComplianceRate:     s.calculateRate(cpfCompliant, cpfTotal),
		CriticalIssues:     s.countCriticalCPFIssues(input.CPFAssessments),
	}

	// Overall compliance
	totalAssessments := pdpaTotal + cpfTotal
	totalCompliant := pdpaCompliant + cpfCompliant

	report.OverallCompliance = OverallComplianceStatus{
		ComplianceRate:    s.calculateRate(totalCompliant, totalAssessments),
		Status:           s.determineComplianceStatus(totalCompliant, totalAssessments),
		Recommendations:  s.generateOverallRecommendations(report),
		NextReviewDate:   time.Now().Add(time.Hour * 24 * 90), // 90 days
	}

	return report
}

// Helper methods

func (s *SingaporeComplianceImpl) hasConsent(consents []ConsentRecord, requiredType ConsentType) bool {
	for _, consent := range consents {
		if consent.ConsentType == requiredType && consent.IsActive && !consent.IsExpired() {
			return true
		}
	}
	return false
}

func (s *SingaporeComplianceImpl) hasExcessiveData(dataFields []string, purpose string) bool {
	// Simplified check - in reality, this would be more sophisticated
	requiredFields := s.getRequiredFieldsForPurpose(purpose)
	return len(dataFields) > len(requiredFields)*2 // Allow some flexibility
}

func (s *SingaporeComplianceImpl) getRequiredFieldsForPurpose(purpose string) []string {
	switch purpose {
	case "cpf_calculation":
		return []string{"age", "salary", "cpf_balances"}
	case "financial_planning":
		return []string{"age", "salary", "cpf_balances", "savings", "expenses"}
	case "tax_calculation":
		return []string{"income", "age", "dependents"}
	default:
		return []string{"basic_profile"}
	}
}

func (s *SingaporeComplianceImpl) calculateComplianceScore(violations []ComplianceViolation) decimal.Decimal {
	if len(violations) == 0 {
		return decimal.NewFromInt(100)
	}

	deductions := 0
	for _, violation := range violations {
		switch violation.Severity {
		case "HIGH":
			deductions += 25
		case "MEDIUM":
			deductions += 15
		case "LOW":
			deductions += 5
		}
	}

	score := 100 - deductions
	if score < 0 {
		score = 0
	}

	return decimal.NewFromInt(int64(score))
}

func (s *SingaporeComplianceImpl) getCriticalViolations(violations []ComplianceViolation) []ComplianceViolation {
	var critical []ComplianceViolation
	for _, violation := range violations {
		if violation.Severity == "HIGH" {
			critical = append(critical, violation)
		}
	}
	return critical
}

func (s *SingaporeComplianceImpl) assessRetirementReadiness(input CPFComplianceInput) RetirementReadiness {
	totalCPF := input.CPFOABalance.Add(input.CPFSABalance).Add(input.CPFMABalance)
	targetRetirement := s.cpfRules.WithdrawalRules.FullRetirementSum

	readinessPercentage := decimal.Zero
	if targetRetirement.GreaterThan(decimal.Zero) {
		readinessPercentage = totalCPF.Div(targetRetirement).Mul(decimal.NewFromInt(100))
		if readinessPercentage.GreaterThan(decimal.NewFromInt(100)) {
			readinessPercentage = decimal.NewFromInt(100)
		}
	}

	status := "Poor"
	if readinessPercentage.GreaterThanOrEqual(decimal.NewFromInt(80)) {
		status = "Excellent"
	} else if readinessPercentage.GreaterThanOrEqual(decimal.NewFromInt(60)) {
		status = "Good"
	} else if readinessPercentage.GreaterThanOrEqual(decimal.NewFromInt(40)) {
		status = "Fair"
	}

	return RetirementReadiness{
		ReadinessPercentage: readinessPercentage.Round(2),
		Status:             status,
		TargetAmount:       targetRetirement,
		CurrentAmount:      totalCPF,
		Shortfall:          decimal.Max(targetRetirement.Sub(totalCPF), decimal.Zero),
	}
}

func (s *SingaporeComplianceImpl) hasAuditField(entry AuditTrailEntry, field string) bool {
	switch field {
	case "timestamp":
		return !entry.Timestamp.IsZero()
	case "user_id":
		return entry.UserID != ""
	case "action":
		return entry.Action != ""
	case "data_accessed":
		return entry.DataAccessed != ""
	case "ip_address":
		return entry.IPAddress != ""
	default:
		return false
	}
}

func (s *SingaporeComplianceImpl) calculateRate(compliant, total int) decimal.Decimal {
	if total == 0 {
		return decimal.Zero
	}
	return decimal.NewFromInt(int64(compliant)).Div(decimal.NewFromInt(int64(total))).Mul(decimal.NewFromInt(100)).Round(2)
}

func (s *SingaporeComplianceImpl) countCriticalIssues(assessments []PDPAComplianceResult) int {
	count := 0
	for _, assessment := range assessments {
		count += len(s.getCriticalViolations(assessment.Violations))
	}
	return count
}

func (s *SingaporeComplianceImpl) countCriticalCPFIssues(assessments []CPFComplianceResult) int {
	count := 0
	for _, assessment := range assessments {
		count += len(s.getCriticalViolations(assessment.Violations))
	}
	return count
}

func (s *SingaporeComplianceImpl) determineComplianceStatus(compliant, total int) string {
	if total == 0 {
		return "Unknown"
	}

	rate := float64(compliant) / float64(total)
	if rate >= 0.95 {
		return "Excellent"
	} else if rate >= 0.85 {
		return "Good"
	} else if rate >= 0.70 {
		return "Needs Improvement"
	}
	return "Non-Compliant"
}

func (s *SingaporeComplianceImpl) generateOverallRecommendations(report ComplianceReport) []string {
	recommendations := []string{}

	if report.PDPASummary.ComplianceRate.LessThan(decimal.NewFromInt(90)) {
		recommendations = append(recommendations, "Improve PDPA compliance by addressing data protection gaps")
	}

	if report.CPFSummary.ComplianceRate.LessThan(decimal.NewFromInt(90)) {
		recommendations = append(recommendations, "Review CPF calculation accuracy and regulatory compliance")
	}

	if report.PDPASummary.CriticalIssues > 0 || report.CPFSummary.CriticalIssues > 0 {
		recommendations = append(recommendations, "Address critical compliance violations immediately")
	}

	if len(recommendations) == 0 {
		recommendations = append(recommendations, "Maintain current compliance standards and continue regular monitoring")
	}

	return recommendations
}

func generateReportID() string {
	return "COMPLIANCE_REPORT_" + time.Now().Format("20060102150405")
}