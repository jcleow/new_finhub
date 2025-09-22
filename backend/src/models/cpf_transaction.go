package models

import (
	"errors"
	"time"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// TransactionType represents the type of CPF transaction
type TransactionType string

const (
	Contribution      TransactionType = "contribution"
	Withdrawal        TransactionType = "withdrawal"
	Interest          TransactionType = "interest"
	Transfer          TransactionType = "transfer"
	Investment        TransactionType = "investment"
	InvestmentRefund  TransactionType = "investment_refund"
	Correction        TransactionType = "correction"
)

// TransactionSource represents the source of the transaction
type TransactionSource string

const (
	EmployeeContrib  TransactionSource = "employee"
	EmployerContrib  TransactionSource = "employer"
	VoluntaryContrib TransactionSource = "voluntary"
	GovernmentTopup  TransactionSource = "government"
	InterestCredit   TransactionSource = "interest"
	System          TransactionSource = "system"
	User            TransactionSource = "user"
)

// CPFTransaction represents a transaction in a CPF account
type CPFTransaction struct {
	ID        uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// Foreign Keys
	CPFAccountID uuid.UUID `gorm:"type:uuid;not null;index" json:"cpf_account_id"`
	UserID       uuid.UUID `gorm:"type:uuid;not null;index" json:"user_id"`

	// Transaction Details
	TransactionType   TransactionType   `gorm:"type:varchar(20);not null" json:"transaction_type"`
	TransactionSource TransactionSource `gorm:"type:varchar(20);not null" json:"transaction_source"`
	Amount           decimal.Decimal   `gorm:"type:decimal(15,2);not null" json:"amount"`
	BalanceAfter     decimal.Decimal   `gorm:"type:decimal(15,2);not null" json:"balance_after"`

	// Transaction Metadata
	Description       string    `gorm:"type:text" json:"description"`
	Reference         string    `gorm:"type:varchar(100)" json:"reference,omitempty"`
	ProcessedDate     time.Time `gorm:"not null" json:"processed_date"`
	ValueDate         time.Time `gorm:"not null" json:"value_date"`

	// Additional Details
	Purpose           string          `gorm:"type:varchar(50)" json:"purpose,omitempty"` // housing, education, medical, etc.
	InterestRate      decimal.Decimal `gorm:"type:decimal(5,4)" json:"interest_rate,omitempty"`
	MonthYear         string          `gorm:"type:varchar(7);index" json:"month_year"` // YYYY-MM format for easy querying

	// Transfer-specific fields (if applicable)
	FromAccountType   CPFAccountType  `gorm:"type:varchar(2)" json:"from_account_type,omitempty"`
	ToAccountType     CPFAccountType  `gorm:"type:varchar(2)" json:"to_account_type,omitempty"`
	TransferReference string          `gorm:"type:varchar(100)" json:"transfer_reference,omitempty"`

	// Compliance and Audit
	IsReversible      bool   `gorm:"default:true" json:"is_reversible"`
	IsReversed        bool   `gorm:"default:false" json:"is_reversed"`
	ReversedBy        *uuid.UUID `gorm:"type:uuid" json:"reversed_by,omitempty"`
	ReversedAt        *time.Time `json:"reversed_at,omitempty"`
	ReversalReason    string `gorm:"type:text" json:"reversal_reason,omitempty"`

	// System Fields
	CreatedBy         uuid.UUID `gorm:"type:uuid" json:"created_by"`
	ApprovedBy        *uuid.UUID `gorm:"type:uuid" json:"approved_by,omitempty"`
	ApprovedAt        *time.Time `json:"approved_at,omitempty"`
	Status            string    `gorm:"type:varchar(20);default:'completed'" json:"status"` // pending, completed, failed, reversed

	// Relationships
	CPFAccount CPFAccount  `gorm:"foreignKey:CPFAccountID" json:"cpf_account,omitempty"`
	User       UserProfile `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

// BeforeCreate hook to set UUID and defaults if not provided
func (t *CPFTransaction) BeforeCreate(tx *gorm.DB) error {
	if t.ID == uuid.Nil {
		t.ID = uuid.New()
	}

	// Set month-year for indexing
	t.MonthYear = t.ProcessedDate.Format("2006-01")

	// Set value date to processed date if not specified
	if t.ValueDate.IsZero() {
		t.ValueDate = t.ProcessedDate
	}

	return nil
}

// IsCredit returns true if this transaction adds money to the account
func (t *CPFTransaction) IsCredit() bool {
	return t.TransactionType == Contribution ||
		   t.TransactionType == Interest ||
		   t.TransactionType == InvestmentRefund ||
		   (t.TransactionType == Transfer && t.Amount.GreaterThan(decimal.Zero))
}

// IsDebit returns true if this transaction removes money from the account
func (t *CPFTransaction) IsDebit() bool {
	return t.TransactionType == Withdrawal ||
		   t.TransactionType == Investment ||
		   (t.TransactionType == Transfer && t.Amount.LessThan(decimal.Zero))
}

// GetTransactionTypeName returns the human-readable name of the transaction type
func (t *CPFTransaction) GetTransactionTypeName() string {
	switch t.TransactionType {
	case Contribution:
		return "Contribution"
	case Withdrawal:
		return "Withdrawal"
	case Interest:
		return "Interest Credit"
	case Transfer:
		return "Transfer"
	case Investment:
		return "Investment"
	case InvestmentRefund:
		return "Investment Refund"
	case Correction:
		return "Correction"
	default:
		return "Unknown"
	}
}

// GetSourceName returns the human-readable name of the transaction source
func (t *CPFTransaction) GetSourceName() string {
	switch t.TransactionSource {
	case EmployeeContrib:
		return "Employee Contribution"
	case EmployerContrib:
		return "Employer Contribution"
	case VoluntaryContrib:
		return "Voluntary Contribution"
	case GovernmentTopup:
		return "Government Top-up"
	case InterestCredit:
		return "Interest Credit"
	case System:
		return "System"
	case User:
		return "User"
	default:
		return "Unknown"
	}
}

// GetAbsoluteAmount returns the absolute value of the transaction amount
func (t *CPFTransaction) GetAbsoluteAmount() decimal.Decimal {
	return t.Amount.Abs()
}

// IsCurrentMonth checks if the transaction is from the current month
func (t *CPFTransaction) IsCurrentMonth() bool {
	now := time.Now()
	return t.MonthYear == now.Format("2006-01")
}

// IsCurrentYear checks if the transaction is from the current year
func (t *CPFTransaction) IsCurrentYear() bool {
	now := time.Now()
	return t.ProcessedDate.Year() == now.Year()
}

// CanBeReversed checks if this transaction can be reversed
func (t *CPFTransaction) CanBeReversed() bool {
	if t.IsReversed || !t.IsReversible {
		return false
	}

	// Cannot reverse transactions older than 6 months (business rule example)
	sixMonthsAgo := time.Now().AddDate(0, -6, 0)
	if t.ProcessedDate.Before(sixMonthsAgo) {
		return false
	}

	// Cannot reverse certain types of transactions
	nonReversibleTypes := []TransactionType{Interest, Correction}
	for _, nonReversible := range nonReversibleTypes {
		if t.TransactionType == nonReversible {
			return false
		}
	}

	return t.Status == "completed"
}

// CreateReversal creates a reversal transaction
func (t *CPFTransaction) CreateReversal(reversedBy uuid.UUID, reason string) *CPFTransaction {
	if !t.CanBeReversed() {
		return nil
	}

	reversal := &CPFTransaction{
		CPFAccountID:      t.CPFAccountID,
		UserID:           t.UserID,
		TransactionType:  Correction,
		TransactionSource: System,
		Amount:           t.Amount.Neg(), // Negative of original amount
		Description:      "Reversal of transaction: " + t.Description,
		Reference:        "REV-" + t.Reference,
		ProcessedDate:    time.Now(),
		ValueDate:        time.Now(),
		Purpose:          t.Purpose,
		IsReversible:     false,
		CreatedBy:        reversedBy,
		Status:          "completed",
	}

	return reversal
}

// MarkAsReversed marks this transaction as reversed
func (t *CPFTransaction) MarkAsReversed(reversedBy uuid.UUID, reason string) {
	t.IsReversed = true
	now := time.Now()
	t.ReversedAt = &now
	t.ReversedBy = &reversedBy
	t.ReversalReason = reason
}

// GetFormattedAmount returns the amount formatted for display
func (t *CPFTransaction) GetFormattedAmount() string {
	prefix := ""
	if t.IsDebit() {
		prefix = "-"
	} else if t.IsCredit() {
		prefix = "+"
	}

	return prefix + "$" + t.GetAbsoluteAmount().StringFixed(2)
}

// GenerateReference generates a unique reference for the transaction
func (t *CPFTransaction) GenerateReference() string {
	if t.Reference != "" {
		return t.Reference
	}

	prefix := ""
	switch t.TransactionType {
	case Contribution:
		prefix = "CONT"
	case Withdrawal:
		prefix = "WITH"
	case Interest:
		prefix = "INT"
	case Transfer:
		prefix = "XFER"
	case Investment:
		prefix = "INV"
	case InvestmentRefund:
		prefix = "REFUND"
	case Correction:
		prefix = "CORR"
	}

	timestamp := t.ProcessedDate.Format("20060102150405")
	return prefix + "-" + timestamp + "-" + t.ID.String()[:8]
}

// Validate performs validation on transaction data
func (t *CPFTransaction) Validate() error {
	if t.CPFAccountID == uuid.Nil {
		return errors.New("CPF account ID is required")
	}

	if t.UserID == uuid.Nil {
		return errors.New("user ID is required")
	}

	if t.Amount.Equal(decimal.Zero) {
		return errors.New("transaction amount cannot be zero")
	}

	if t.CreatedBy == uuid.Nil {
		return errors.New("created by is required")
	}

	// Validate transaction type
	validTypes := []TransactionType{
		Contribution, Withdrawal, Interest, Transfer,
		Investment, InvestmentRefund, Correction,
	}
	validType := false
	for _, valid := range validTypes {
		if t.TransactionType == valid {
			validType = true
			break
		}
	}
	if !validType {
		return errors.New("invalid transaction type")
	}

	// Validate transaction source
	validSources := []TransactionSource{
		EmployeeContrib, EmployerContrib, VoluntaryContrib,
		GovernmentTopup, InterestCredit, System, User,
	}
	validSource := false
	for _, valid := range validSources {
		if t.TransactionSource == valid {
			validSource = true
			break
		}
	}
	if !validSource {
		return errors.New("invalid transaction source")
	}

	return nil
}