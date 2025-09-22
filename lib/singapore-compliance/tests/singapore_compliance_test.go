package singaporecompliance_test

import (
	"testing"
	"time"

	"github.com/shopspring/decimal"
	singaporecompliance "singapore-compliance/src"
)

// TestPDPACompliance tests PDPA compliance checking
func TestPDPACompliance(t *testing.T) {
	compliance := singaporecompliance.NewSingaporeCompliance()

	testCases := []struct {
		name               string
		dataCollection     singaporecompliance.DataCollection
		expectedCompliant  bool
		expectedViolations int
	}{
		{
			name: "Compliant data collection",
			dataCollection: singaporecompliance.DataCollection{
				DataTypes: []singaporecompliance.DataType{
					singaporecompliance.PersonalData,
					singaporecompliance.FinancialData,
				},
				ConsentObtained:    true,
				PurposeDeclared:    true,
				RetentionPeriod:    365, // 1 year
				UserNotified:       true,
				ProcessingLawful:   true,
			},
			expectedCompliant:  true,
			expectedViolations: 0,
		},
		{
			name: "Missing consent",
			dataCollection: singaporecompliance.DataCollection{
				DataTypes: []singaporecompliance.DataType{
					singaporecompliance.PersonalData,
				},
				ConsentObtained:  false, // PDPA violation
				PurposeDeclared:  true,
				RetentionPeriod: 365,
			},
			expectedCompliant:  false,
			expectedViolations: 1,
		},
		{
			name: "Excessive retention period",
			dataCollection: singaporecompliance.DataCollection{
				DataTypes: []singaporecompliance.DataType{
					singaporecompliance.FinancialData,
				},
				ConsentObtained:  true,
				PurposeDeclared:  true,
				RetentionPeriod: 3650, // 10 years - excessive for financial data
			},
			expectedCompliant:  false,
			expectedViolations: 1,
		},
		{
			name: "Sensitive data without proper safeguards",
			dataCollection: singaporecompliance.DataCollection{
				DataTypes: []singaporecompliance.DataType{
					singaporecompliance.SensitivePersonalData,
				},
				ConsentObtained:     true,
				PurposeDeclared:     true,
				RetentionPeriod:    365,
				EncryptionRequired: false, // Should be true for sensitive data
			},
			expectedCompliant:  false,
			expectedViolations: 1,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := compliance.CheckPDPACompliance(tc.dataCollection)

			if result.IsCompliant != tc.expectedCompliant {
				t.Errorf("Expected compliant=%v, got %v", tc.expectedCompliant, result.IsCompliant)
			}

			if len(result.Violations) != tc.expectedViolations {
				t.Errorf("Expected %d violations, got %d: %v",
					tc.expectedViolations, len(result.Violations), result.Violations)
			}
		})
	}
}

// TestMASCompliance tests MAS (Monetary Authority of Singapore) compliance
func TestMASCompliance(t *testing.T) {
	compliance := singaporecompliance.NewSingaporeCompliance()

	testCases := []struct {
		name                 string
		financialService     singaporecompliance.FinancialService
		expectedCompliant    bool
		expectedRequirements int
	}{
		{
			name: "Compliant financial advisory",
			financialService: singaporecompliance.FinancialService{
				ServiceType:        singaporecompliance.FinancialAdvisory,
				LicenseRequired:    true,
				RiskDisclosure:     true,
				ClientSuitability:  true,
				RecordsRetention:   true,
				StaffQualification: true,
			},
			expectedCompliant:    true,
			expectedRequirements: 0,
		},
		{
			name: "Missing license",
			financialService: singaporecompliance.FinancialService{
				ServiceType:     singaporecompliance.FinancialAdvisory,
				LicenseRequired: false, // MAS violation
				RiskDisclosure:  true,
			},
			expectedCompliant:    false,
			expectedRequirements: 1,
		},
		{
			name: "Inadequate risk disclosure",
			financialService: singaporecompliance.FinancialService{
				ServiceType:     singaporecompliance.InvestmentAdvice,
				LicenseRequired: true,
				RiskDisclosure:  false, // MAS requirement
			},
			expectedCompliant:    false,
			expectedRequirements: 1,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := compliance.CheckMASCompliance(tc.financialService)

			if result.IsCompliant != tc.expectedCompliant {
				t.Errorf("Expected compliant=%v, got %v", tc.expectedCompliant, result.IsCompliant)
			}

			if len(result.MissingRequirements) != tc.expectedRequirements {
				t.Errorf("Expected %d missing requirements, got %d: %v",
					tc.expectedRequirements, len(result.MissingRequirements), result.MissingRequirements)
			}
		})
	}
}

// TestCPFComplianceChecks tests CPF Board regulation compliance
func TestCPFComplianceChecks(t *testing.T) {
	compliance := singaporecompliance.NewSingaporeCompliance()

	testCases := []struct {
		name              string
		cpfCalculation    singaporecompliance.CPFCalculation
		expectedCompliant bool
		expectedIssues    int
	}{
		{
			name: "Compliant CPF calculation",
			cpfCalculation: singaporecompliance.CPFCalculation{
				MonthlySalary:      decimal.NewFromInt(5000),
				EmployeeRate:       decimal.NewFromFloat(0.20),  // 20%
				EmployerRate:       decimal.NewFromFloat(0.17),  // 17%
				OAAllocation:       decimal.NewFromFloat(0.6216), // Correct allocation
				SAAllocation:       decimal.NewFromFloat(0.1622),
				MAAllocation:       decimal.NewFromFloat(0.2162),
				Age:               30,
				SalaryCeiling:     decimal.NewFromInt(6000),
				CalculationDate:   time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			},
			expectedCompliant: true,
			expectedIssues:    0,
		},
		{
			name: "Wrong contribution rates",
			cpfCalculation: singaporecompliance.CPFCalculation{
				MonthlySalary:      decimal.NewFromInt(5000),
				EmployeeRate:       decimal.NewFromFloat(0.15), // Wrong rate
				EmployerRate:       decimal.NewFromFloat(0.15), // Wrong rate
				Age:               30,
				CalculationDate:   time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			},
			expectedCompliant: false,
			expectedIssues:    2, // Both rates wrong
		},
		{
			name: "Incorrect age-based rates",
			cpfCalculation: singaporecompliance.CPFCalculation{
				MonthlySalary:      decimal.NewFromInt(4000),
				EmployeeRate:       decimal.NewFromFloat(0.20), // Wrong for age 55+
				EmployerRate:       decimal.NewFromFloat(0.17), // Wrong for age 55+
				Age:               55,
				CalculationDate:   time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			},
			expectedCompliant: false,
			expectedIssues:    1, // Age-based rate issue
		},
		{
			name: "Salary ceiling violation",
			cpfCalculation: singaporecompliance.CPFCalculation{
				MonthlySalary:      decimal.NewFromInt(8000), // Above ceiling
				EmployeeRate:       decimal.NewFromFloat(0.20),
				EmployerRate:       decimal.NewFromFloat(0.17),
				SalaryCeiling:     decimal.NewFromInt(6000),
				Age:               30,
				CalculationDate:   time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			},
			expectedCompliant: false,
			expectedIssues:    1, // Should apply ceiling
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := compliance.CheckCPFCompliance(tc.cpfCalculation)

			if result.IsCompliant != tc.expectedCompliant {
				t.Errorf("Expected compliant=%v, got %v", tc.expectedCompliant, result.IsCompliant)
			}

			if len(result.ComplianceIssues) != tc.expectedIssues {
				t.Errorf("Expected %d issues, got %d: %v",
					tc.expectedIssues, len(result.ComplianceIssues), result.ComplianceIssues)
			}
		})
	}
}

// TestIRASComplianceChecks tests IRAS (tax authority) compliance
func TestIRASComplianceChecks(t *testing.T) {
	compliance := singaporecompliance.NewSingaporeCompliance()

	testCases := []struct {
		name              string
		taxCalculation    singaporecompliance.TaxCalculation
		expectedCompliant bool
		expectedIssues    int
	}{
		{
			name: "Compliant tax calculation",
			taxCalculation: singaporecompliance.TaxCalculation{
				AssessmentYear:     2024,
				GrossIncome:        decimal.NewFromInt(80000),
				TaxableIncome:     decimal.NewFromInt(67000),
				TaxBrackets:       singaporecompliance.Get2024TaxBrackets(),
				CPFRelief:         decimal.NewFromInt(6000),
				SRSRelief:         decimal.NewFromInt(5000),
				PersonalReliefs:   decimal.NewFromInt(8000),
				CalculatedTax:     decimal.NewFromFloat(2900),
			},
			expectedCompliant: true,
			expectedIssues:    0,
		},
		{
			name: "Excessive CPF relief",
			taxCalculation: singaporecompliance.TaxCalculation{
				AssessmentYear:     2024,
				GrossIncome:        decimal.NewFromInt(80000),
				CPFRelief:         decimal.NewFromInt(8000), // Above $7,000 limit
				CalculatedTax:     decimal.NewFromFloat(2500), // Incorrectly low
			},
			expectedCompliant: false,
			expectedIssues:    1,
		},
		{
			name: "Wrong tax brackets applied",
			taxCalculation: singaporecompliance.TaxCalculation{
				AssessmentYear:     2024,
				TaxableIncome:     decimal.NewFromInt(50000),
				TaxBrackets:       singaporecompliance.Get2023TaxBrackets(), // Wrong year
				CalculatedTax:     decimal.NewFromFloat(800), // Wrong due to old brackets
			},
			expectedCompliant: false,
			expectedIssues:    1,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := compliance.CheckIRASCompliance(tc.taxCalculation)

			if result.IsCompliant != tc.expectedCompliant {
				t.Errorf("Expected compliant=%v, got %v", tc.expectedCompliant, result.IsCompliant)
			}

			if len(result.ComplianceIssues) != tc.expectedIssues {
				t.Errorf("Expected %d issues, got %d: %v",
					tc.expectedIssues, len(result.ComplianceIssues), result.ComplianceIssues)
			}
		})
	}
}

// TestHDBComplianceChecks tests HDB regulation compliance
func TestHDBComplianceChecks(t *testing.T) {
	compliance := singaporecompliance.NewSingaporeCompliance()

	testCases := []struct {
		name              string
		hdbTransaction    singaporecompliance.HDBTransaction
		expectedCompliant bool
		expectedIssues    int
	}{
		{
			name: "Compliant HDB purchase",
			hdbTransaction: singaporecompliance.HDBTransaction{
				PropertyType:      singaporecompliance.HDB_BTO,
				PropertyPrice:     decimal.NewFromInt(450000),
				BuyerCitizenship:  singaporecompliance.SingaporeCitizen,
				IsFirstTimeBuyer: true,
				HouseholdIncome:   decimal.NewFromInt(8000),
				GrantsApplied:     []string{"CPF Housing Grant", "Family Grant"},
				MSRCompliant:      true,
				TDSRCompliant:     true,
				EIPCompliant:      true,
			},
			expectedCompliant: true,
			expectedIssues:    0,
		},
		{
			name: "Non-citizen buying HDB",
			hdbTransaction: singaporecompliance.HDBTransaction{
				PropertyType:     singaporecompliance.HDB_BTO,
				BuyerCitizenship: singaporecompliance.Foreigner, // Not allowed
			},
			expectedCompliant: false,
			expectedIssues:    1,
		},
		{
			name: "Income ceiling violation",
			hdbTransaction: singaporecompliance.HDBTransaction{
				PropertyType:     singaporecompliance.HDB_BTO,
				BuyerCitizenship: singaporecompliance.SingaporeCitizen,
				HouseholdIncome:  decimal.NewFromInt(15000), // Above income ceiling
			},
			expectedCompliant: false,
			expectedIssues:    1,
		},
		{
			name: "MSR/TDSR violation",
			hdbTransaction: singaporecompliance.HDBTransaction{
				PropertyType:     singaporecompliance.HDB_RESALE,
				BuyerCitizenship: singaporecompliance.SingaporeCitizen,
				HouseholdIncome:  decimal.NewFromInt(6000),
				MSRCompliant:     false, // Violates 30% MSR
				TDSRCompliant:    false, // Violates 60% TDSR
			},
			expectedCompliant: false,
			expectedIssues:    2,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := compliance.CheckHDBCompliance(tc.hdbTransaction)

			if result.IsCompliant != tc.expectedCompliant {
				t.Errorf("Expected compliant=%v, got %v", tc.expectedCompliant, result.IsCompliant)
			}

			if len(result.ComplianceIssues) != tc.expectedIssues {
				t.Errorf("Expected %d issues, got %d: %v",
					tc.expectedIssues, len(result.ComplianceIssues), result.ComplianceIssues)
			}
		})
	}
}

// TestDataResidencyCompliance tests data residency requirements
func TestDataResidencyCompliance(t *testing.T) {
	compliance := singaporecompliance.NewSingaporeCompliance()

	testCases := []struct {
		name               string
		dataStorage        singaporecompliance.DataStorage
		expectedCompliant  bool
		expectedViolations int
	}{
		{
			name: "Compliant data storage",
			dataStorage: singaporecompliance.DataStorage{
				DataLocation:       singaporecompliance.Singapore,
				BackupLocation:     singaporecompliance.Singapore,
				ProcessingLocation: singaporecompliance.Singapore,
				DataTypes: []singaporecompliance.DataType{
					singaporecompliance.PersonalData,
					singaporecompliance.FinancialData,
				},
				EncryptionAtRest:    true,
				EncryptionInTransit: true,
			},
			expectedCompliant:  true,
			expectedViolations: 0,
		},
		{
			name: "Data stored outside Singapore",
			dataStorage: singaporecompliance.DataStorage{
				DataLocation:    singaporecompliance.UnitedStates, // Not allowed
				ProcessingLocation: singaporecompliance.Singapore,
				DataTypes: []singaporecompliance.DataType{
					singaporecompliance.PersonalData,
				},
			},
			expectedCompliant:  false,
			expectedViolations: 1,
		},
		{
			name: "Processing outside Singapore without consent",
			dataStorage: singaporecompliance.DataStorage{
				DataLocation:       singaporecompliance.Singapore,
				ProcessingLocation: singaporecompliance.Australia, // Requires consent
				UserConsentForProcessing: false,
				DataTypes: []singaporecompliance.DataType{
					singaporecompliance.SensitivePersonalData,
				},
			},
			expectedCompliant:  false,
			expectedViolations: 1,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := compliance.CheckDataResidencyCompliance(tc.dataStorage)

			if result.IsCompliant != tc.expectedCompliant {
				t.Errorf("Expected compliant=%v, got %v", tc.expectedCompliant, result.IsCompliant)
			}

			if len(result.Violations) != tc.expectedViolations {
				t.Errorf("Expected %d violations, got %d: %v",
					tc.expectedViolations, len(result.Violations), result.Violations)
			}
		})
	}
}

// TestAuditTrailCompliance tests audit trail requirements
func TestAuditTrailCompliance(t *testing.T) {
	compliance := singaporecompliance.NewSingaporeCompliance()

	auditTrail := singaporecompliance.AuditTrail{
		TransactionID:   "TXN-2024-001",
		UserID:         "USER-12345",
		Action:         "CPF_CALCULATION",
		Timestamp:      time.Now(),
		InputData:      map[string]interface{}{"salary": 5000, "age": 30},
		OutputData:     map[string]interface{}{"cpf_contribution": 1850},
		IPAddress:      "192.168.1.100",
		UserAgent:      "Mozilla/5.0...",
		SessionID:      "SESSION-789",
		RetentionPeriod: 2555, // 7 years in days
	}

	result := compliance.ValidateAuditTrail(auditTrail)

	if !result.IsCompliant {
		t.Errorf("Expected compliant audit trail, got violations: %v", result.Violations)
	}

	// Test incomplete audit trail
	incompleteTrail := auditTrail
	incompleteTrail.UserID = ""           // Missing required field
	incompleteTrail.RetentionPeriod = 365 // Too short

	incompleteResult := compliance.ValidateAuditTrail(incompleteTrail)
	if incompleteResult.IsCompliant {
		t.Error("Expected non-compliant result for incomplete audit trail")
	}
}

// TestRegulatoryUpdateCompliance tests handling of regulatory updates
func TestRegulatoryUpdateCompliance(t *testing.T) {
	compliance := singaporecompliance.NewSingaporeCompliance()

	// Test that regulations are current
	currentRegulations := compliance.GetCurrentRegulations()

	// Verify key regulations are present and current
	expectedRegulations := []string{
		"PDPA_2012",
		"MAS_GUIDELINES_2024",
		"CPF_ACT_2024",
		"INCOME_TAX_ACT_2024",
		"HDB_ACT_2024",
	}

	for _, regulation := range expectedRegulations {
		found := false
		for _, current := range currentRegulations {
			if current.Name == regulation {
				found = true
				// Check that regulation is not older than 1 year
				if time.Since(current.LastUpdated) > 365*24*time.Hour {
					t.Errorf("Regulation %s is outdated: %v", regulation, current.LastUpdated)
				}
				break
			}
		}
		if !found {
			t.Errorf("Required regulation %s not found", regulation)
		}
	}
}

// TestComplianceReporting tests compliance report generation
func TestComplianceReporting(t *testing.T) {
	compliance := singaporecompliance.NewSingaporeCompliance()

	reportRequest := singaporecompliance.ComplianceReportRequest{
		StartDate:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		EndDate:         time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
		ReportTypes:     []string{"PDPA", "MAS", "CPF", "IRAS", "HDB"},
		IncludeViolations: true,
		IncludeMetrics:    true,
	}

	report := compliance.GenerateComplianceReport(reportRequest)

	// Verify report structure
	if report.ReportID == "" {
		t.Error("Expected report ID to be generated")
	}

	if len(report.ComplianceResults) != 5 {
		t.Errorf("Expected 5 compliance results, got %d", len(report.ComplianceResults))
	}

	// Verify all requested report types are included
	for _, requestedType := range reportRequest.ReportTypes {
		found := false
		for _, result := range report.ComplianceResults {
			if result.RegulationType == requestedType {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Report type %s not found in results", requestedType)
		}
	}

	// Verify metrics are included
	if !reportRequest.IncludeMetrics || report.ComplianceMetrics == nil {
		t.Error("Expected compliance metrics to be included")
	}
}

// Benchmark tests for performance requirements
func BenchmarkCheckPDPACompliance(b *testing.B) {
	compliance := singaporecompliance.NewSingaporeCompliance()
	dataCollection := singaporecompliance.DataCollection{
		DataTypes: []singaporecompliance.DataType{
			singaporecompliance.PersonalData,
			singaporecompliance.FinancialData,
		},
		ConsentObtained:    true,
		PurposeDeclared:    true,
		RetentionPeriod:    365,
		UserNotified:       true,
		ProcessingLawful:   true,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		compliance.CheckPDPACompliance(dataCollection)
	}
}

func BenchmarkCheckCPFCompliance(b *testing.B) {
	compliance := singaporecompliance.NewSingaporeCompliance()
	cpfCalculation := singaporecompliance.CPFCalculation{
		MonthlySalary:      decimal.NewFromInt(5000),
		EmployeeRate:       decimal.NewFromFloat(0.20),
		EmployerRate:       decimal.NewFromFloat(0.17),
		Age:               30,
		SalaryCeiling:     decimal.NewFromInt(6000),
		CalculationDate:   time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		compliance.CheckCPFCompliance(cpfCalculation)
	}
}

func BenchmarkGenerateComplianceReport(b *testing.B) {
	compliance := singaporecompliance.NewSingaporeCompliance()
	reportRequest := singaporecompliance.ComplianceReportRequest{
		StartDate:         time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		EndDate:           time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
		ReportTypes:       []string{"PDPA", "MAS", "CPF"},
		IncludeViolations: true,
		IncludeMetrics:    true,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		compliance.GenerateComplianceReport(reportRequest)
	}
}