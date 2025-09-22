package singaporecompliance

import (
	"github.com/shopspring/decimal"
	"time"
)

// ConsentType represents different types of PDPA consent
type ConsentType string

const (
	ConsentCollection ConsentType = "collection"
	ConsentUse       ConsentType = "use"
	ConsentDisclosure ConsentType = "disclosure"
)

// ConsentRecord represents a user's consent record
type ConsentRecord struct {
	ConsentType ConsentType
	IsActive    bool
	GrantedAt   time.Time
	ExpiresAt   time.Time
}

// IsExpired checks if the consent has expired
func (c ConsentRecord) IsExpired() bool {
	return time.Now().After(c.ExpiresAt)
}

// PDPARules represents PDPA compliance rules
type PDPARules struct {
	DataRetentionPeriod    time.Duration
	ConsentRequired        bool
	DataMinimization       bool
	PurposeLimitation      bool
	AccuracyRequirement    bool
	SecuritySafeguards     bool
	AccessRequestDeadline  time.Duration
	CorrectionDeadline     time.Duration
	BreachNotificationTime time.Duration
	RequiredConsents       []ConsentType
	SensitiveDataCategories []string
}

// WithdrawalRules represents CPF withdrawal rules
type WithdrawalRules struct {
	MinimumAge            int
	RetirementAge         int
	BasicRetirementSum    decimal.Decimal
	FullRetirementSum     decimal.Decimal
	EnhancedRetirementSum decimal.Decimal
}

// CPFComplianceRules represents CPF regulatory compliance rules
type CPFComplianceRules struct {
	ContributionLimits map[string]decimal.Decimal
	WithdrawalRules    WithdrawalRules
	InterestRates      map[string]decimal.Decimal
	AccountLimits      map[string]decimal.Decimal
}

// AuditSettings represents audit trail requirements
type AuditSettings struct {
	LogRetentionPeriod  time.Duration
	RequiredLogFields   []string
	EncryptionRequired  bool
	AccessMonitoring    bool
	ComplianceReporting bool
	AuditFrequency      time.Duration
}

// PDPAComplianceInput represents input for PDPA compliance checking
type PDPAComplianceInput struct {
	UserConsents       []ConsentRecord
	DataAge            time.Time
	Purpose            string
	ConsentedPurpose   string
	CurrentPurpose     string
	DataFields         []string
	IsEncrypted        bool
	HasAccessControls  bool
}

// ComplianceViolation represents a compliance violation
type ComplianceViolation struct {
	Rule        string
	Description string
	Severity    string // HIGH, MEDIUM, LOW
	Remediation string
}

// PDPAComplianceResult represents the result of PDPA compliance checking
type PDPAComplianceResult struct {
	IsCompliant     bool
	ComplianceScore decimal.Decimal
	Violations      []ComplianceViolation
	Recommendations []string
	LastAssessed    time.Time
	NextReviewDate  time.Time
}

// CPFComplianceInput represents input for CPF compliance checking
type CPFComplianceInput struct {
	Age                   int
	MonthlySalary         decimal.Decimal
	AnnualCPFContribution decimal.Decimal
	CPFOABalance          decimal.Decimal
	CPFSABalance          decimal.Decimal
	CPFMABalance          decimal.Decimal
}

// RetirementReadiness represents retirement readiness assessment
type RetirementReadiness struct {
	ReadinessPercentage decimal.Decimal
	Status              string
	TargetAmount        decimal.Decimal
	CurrentAmount       decimal.Decimal
	Shortfall           decimal.Decimal
}

// CPFComplianceResult represents the result of CPF compliance checking
type CPFComplianceResult struct {
	IsCompliant        bool
	ComplianceScore    decimal.Decimal
	Violations         []ComplianceViolation
	Recommendations    []string
	LastAssessed       time.Time
	NextReviewDate     time.Time
	RetirementReadiness RetirementReadiness
}

// AuditTrailEntry represents an audit trail entry
type AuditTrailEntry struct {
	Timestamp    time.Time
	UserID       string
	Action       string
	DataAccessed string
	IPAddress    string
	Result       string
}

// ComplianceReportInput represents input for compliance reporting
type ComplianceReportInput struct {
	ReportPeriod    time.Duration
	Organization    string
	PDPAAssessments []PDPAComplianceResult
	CPFAssessments  []CPFComplianceResult
}

// ComplianceSummary represents summary statistics for compliance
type ComplianceSummary struct {
	TotalAssessments int
	CompliantCount   int
	ViolationCount   int
	ComplianceRate   decimal.Decimal
	CriticalIssues   int
}

// OverallComplianceStatus represents overall compliance status
type OverallComplianceStatus struct {
	ComplianceRate  decimal.Decimal
	Status          string
	Recommendations []string
	NextReviewDate  time.Time
}

// ComplianceReport represents a comprehensive compliance report
type ComplianceReport struct {
	ReportID          string
	GeneratedAt       time.Time
	ReportPeriod      time.Duration
	Organization      string
	PDPASummary       ComplianceSummary
	CPFSummary        ComplianceSummary
	OverallCompliance OverallComplianceStatus
}

// SingaporeCompliance interface defines the public API for Singapore compliance checking
type SingaporeCompliance interface {
	// GetPDPARules returns the current PDPA compliance rules
	GetPDPARules() PDPARules

	// GetCPFRules returns the current CPF compliance rules
	GetCPFRules() CPFComplianceRules

	// CheckPDPACompliance checks PDPA compliance for data handling
	CheckPDPACompliance(input PDPAComplianceInput) PDPAComplianceResult

	// CheckCPFCompliance checks CPF regulatory compliance
	CheckCPFCompliance(input CPFComplianceInput) CPFComplianceResult

	// CreateAuditTrail creates an audit trail entry
	CreateAuditTrail(entry AuditTrailEntry) error

	// GenerateComplianceReport generates a comprehensive compliance report
	GenerateComplianceReport(input ComplianceReportInput) ComplianceReport
}