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

// CPFAccountService handles CPF account operations using the CPF calculator library
type CPFAccountService struct {
	db          *gorm.DB
	cpfCalc     *CPFCalculator
}

// NewCPFAccountService creates a new CPF account service
func NewCPFAccountService() *CPFAccountService {
	return &CPFAccountService{
		db:      database.GetDB(),
		cpfCalc: NewCPFCalculator(),
	}
}

// CPFAccountSummary represents a summary of all CPF accounts
type CPFAccountSummary struct {
	UserID           uuid.UUID                    `json:"user_id"`
	TotalBalance     decimal.Decimal              `json:"total_balance"`
	OAAccount        *models.CPFAccount           `json:"oa_account"`
	SAAccount        *models.CPFAccount           `json:"sa_account"`
	MAAccount        *models.CPFAccount           `json:"ma_account"`
	MonthlyInterest  decimal.Decimal              `json:"monthly_interest"`
	AnnualInterest   decimal.Decimal              `json:"annual_interest"`
	ContributionRates CPFContributionResponse `json:"contribution_rates"`
	ComplianceStatus CPFComplianceStatus          `json:"compliance_status"`
}

// CPFComplianceStatus represents CPF compliance information
type CPFComplianceStatus struct {
	MeetsMinimumSum       bool            `json:"meets_minimum_sum"`
	BasicRetirementSum    decimal.Decimal `json:"basic_retirement_sum"`
	FullRetirementSum     decimal.Decimal `json:"full_retirement_sum"`
	CurrentRetirementSum  decimal.Decimal `json:"current_retirement_sum"`
	RetirementSumShortfall decimal.Decimal `json:"retirement_sum_shortfall"`
	EligibleForCPFLife    bool            `json:"eligible_for_cpf_life"`
	MedisaveMinimumSum    decimal.Decimal `json:"medisave_minimum_sum"`
	MedisaveShortfall     decimal.Decimal `json:"medisave_shortfall"`
}

// ContributionRequest represents a request to add CPF contributions
type ContributionRequest struct {
	UserID           uuid.UUID       `json:"user_id" binding:"required"`
	MonthlySalary    decimal.Decimal `json:"monthly_salary" binding:"required"`
	EmployerContrib  decimal.Decimal `json:"employer_contribution"`
	EmployeeContrib  decimal.Decimal `json:"employee_contribution"`
	VoluntaryOATopUp decimal.Decimal `json:"voluntary_oa_top_up"`
	VoluntarySATopUp decimal.Decimal `json:"voluntary_sa_top_up"`
	TransactionDate  time.Time       `json:"transaction_date"`
	Reference        string          `json:"reference"`
}

// WithdrawalRequest represents a request for CPF withdrawal
type WithdrawalRequest struct {
	UserID      uuid.UUID                    `json:"user_id" binding:"required"`
	AccountType models.CPFAccountType        `json:"account_type" binding:"required"`
	Amount      decimal.Decimal              `json:"amount" binding:"required"`
	Purpose     string                       `json:"purpose" binding:"required"`
	Reference   string                       `json:"reference"`
	Reason      string                       `json:"reason"`
}

// GetCPFAccountSummary retrieves comprehensive CPF account information for a user
func (c *CPFAccountService) GetCPFAccountSummary(userID uuid.UUID) (*CPFAccountSummary, error) {
	// Get user profile for age calculation
	var user models.UserProfile
	if err := c.db.Where("id = ?", userID).First(&user).Error; err != nil {
		return nil, errors.New("user not found")
	}

	// Get all CPF accounts
	var accounts []models.CPFAccount
	if err := c.db.Where("user_id = ? AND is_active = ?", userID, true).Find(&accounts).Error; err != nil {
		return nil, errors.New("failed to retrieve CPF accounts")
	}

	if len(accounts) == 0 {
		return nil, errors.New("no CPF accounts found")
	}

	// Organize accounts by type
	var oaAccount, saAccount, maAccount *models.CPFAccount
	totalBalance := decimal.Zero

	for i := range accounts {
		account := &accounts[i]
		totalBalance = totalBalance.Add(account.CurrentBalance)

		switch account.AccountType {
		case models.OrdinaryAccount:
			oaAccount = account
		case models.SpecialAccount:
			saAccount = account
		case models.MedisaveAccount:
			maAccount = account
		}
	}

	// Calculate interest using simplified rates
	monthlyInterest := decimal.Zero
	if oaAccount != nil {
		// 2.5% annual interest for OA
		monthlyInterest = monthlyInterest.Add(oaAccount.CurrentBalance.Mul(decimal.NewFromFloat(0.025)).Div(decimal.NewFromInt(12)))
	}
	if saAccount != nil {
		// 4% annual interest for SA
		monthlyInterest = monthlyInterest.Add(saAccount.CurrentBalance.Mul(decimal.NewFromFloat(0.04)).Div(decimal.NewFromInt(12)))
	}
	if maAccount != nil {
		// 4% annual interest for MA
		monthlyInterest = monthlyInterest.Add(maAccount.CurrentBalance.Mul(decimal.NewFromFloat(0.04)).Div(decimal.NewFromInt(12)))
	}

	annualInterest := monthlyInterest.Mul(decimal.NewFromInt(12))

	// Get contribution rates based on user's age (simplified)
	age := user.GetAge()
	contributionRates := c.cpfCalc.CalculateContribution(CPFContributionRequest{
		MonthlySalary:     user.MonthlySalary.InexactFloat64(),
		Age:               age,
		EmploymentType:    "Employee",
		CitizenshipStatus: "Singapore Citizen",
	})

	// Calculate compliance status
	complianceStatus := c.calculateComplianceStatus(&user, oaAccount, saAccount, maAccount)

	return &CPFAccountSummary{
		UserID:           userID,
		TotalBalance:     totalBalance.Round(2),
		OAAccount:        oaAccount,
		SAAccount:        saAccount,
		MAAccount:        maAccount,
		MonthlyInterest:  monthlyInterest,
		AnnualInterest:   annualInterest,
		ContributionRates: contributionRates,
		ComplianceStatus: complianceStatus,
	}, nil
}

// AddContribution adds CPF contributions to user accounts
func (c *CPFAccountService) AddContribution(req ContributionRequest) error {
	// Get user for age calculation
	var user models.UserProfile
	if err := c.db.Where("id = ?", req.UserID).First(&user).Error; err != nil {
		return errors.New("user not found")
	}

	age := user.GetAge()

	// Calculate contributions using CPF calculator library
	cpfReq := CPFContributionRequest{
		MonthlySalary:     req.MonthlySalary.InexactFloat64(),
		Age:               age,
		EmploymentType:    "Employee",
		CitizenshipStatus: "Singapore Citizen",
	}
	cpfResp := c.cpfCalc.CalculateContribution(cpfReq)
	oaContrib := decimal.NewFromFloat(cpfResp.OAContribution)
	saContrib := decimal.NewFromFloat(cpfResp.SAContribution)
	maContrib := decimal.NewFromFloat(cpfResp.MAContribution)

	// Start transaction
	tx := c.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Process OA contribution
	if err := c.addContributionToAccount(tx, req.UserID, models.OrdinaryAccount,
		oaContrib.Add(req.VoluntaryOATopUp), req, "Regular monthly contribution + voluntary top-up"); err != nil {
		tx.Rollback()
		return err
	}

	// Process SA contribution
	if err := c.addContributionToAccount(tx, req.UserID, models.SpecialAccount,
		saContrib.Add(req.VoluntarySATopUp), req, "Regular monthly contribution + voluntary top-up"); err != nil {
		tx.Rollback()
		return err
	}

	// Process MA contribution
	if err := c.addContributionToAccount(tx, req.UserID, models.MedisaveAccount,
		maContrib, req, "Regular monthly contribution"); err != nil {
		tx.Rollback()
		return err
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return errors.New("failed to process contributions")
	}

	return nil
}

// ProcessWithdrawal processes a CPF withdrawal request
func (c *CPFAccountService) ProcessWithdrawal(req WithdrawalRequest) error {
	// Get user for validation
	var user models.UserProfile
	if err := c.db.Where("id = ?", req.UserID).First(&user).Error; err != nil {
		return errors.New("user not found")
	}

	// Get the specific CPF account
	var account models.CPFAccount
	if err := c.db.Where("user_id = ? AND account_type = ? AND is_active = ?",
		req.UserID, req.AccountType, true).First(&account).Error; err != nil {
		return errors.New("CPF account not found")
	}

	// Validate withdrawal using account's business logic
	if err := account.ProcessWithdrawal(req.Amount, req.Purpose); err != nil {
		return fmt.Errorf("withdrawal validation failed: %w", err)
	}

	// Start transaction
	tx := c.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Create withdrawal transaction
	transaction := models.CPFTransaction{
		CPFAccountID:      account.ID,
		UserID:           req.UserID,
		TransactionType:  models.Withdrawal,
		TransactionSource: models.User,
		Amount:           req.Amount.Neg(), // Negative for withdrawal
		BalanceAfter:     account.CurrentBalance.Sub(req.Amount),
		Description:      fmt.Sprintf("Withdrawal for %s: %s", req.Purpose, req.Reason),
		Reference:        req.Reference,
		ProcessedDate:    time.Now(),
		ValueDate:        time.Now(),
		Purpose:          req.Purpose,
		CreatedBy:        req.UserID,
		Status:          "completed",
	}

	if err := tx.Create(&transaction).Error; err != nil {
		tx.Rollback()
		return errors.New("failed to create withdrawal transaction")
	}

	// Update account balance
	if err := tx.Model(&account).Updates(map[string]interface{}{
		"current_balance":     account.CurrentBalance.Sub(req.Amount),
		"total_withdrawals":   account.TotalWithdrawals.Add(req.Amount),
		"last_withdrawal_date": time.Now(),
	}).Error; err != nil {
		tx.Rollback()
		return errors.New("failed to update account balance")
	}

	// Update purpose-specific withdrawal tracking
	purposeField := c.getPurposeWithdrawalField(req.Purpose)
	if purposeField != "" {
		updates := map[string]interface{}{}
		switch purposeField {
		case "housing_withdrawals":
			updates["housing_withdrawals"] = account.HousingWithdrawals.Add(req.Amount)
		case "education_withdrawals":
			updates["education_withdrawals"] = account.EducationWithdrawals.Add(req.Amount)
		case "investment_withdrawals":
			updates["investment_withdrawals"] = account.InvestmentWithdrawals.Add(req.Amount)
		case "medical_withdrawals":
			updates["medical_withdrawals"] = account.MedicalWithdrawals.Add(req.Amount)
		}

		if err := tx.Model(&account).Updates(updates).Error; err != nil {
			tx.Rollback()
			return errors.New("failed to update purpose-specific withdrawal tracking")
		}
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return errors.New("failed to process withdrawal")
	}

	return nil
}

// AddMonthlyInterest adds monthly interest to all CPF accounts
func (c *CPFAccountService) AddMonthlyInterest(userID uuid.UUID) error {
	// Get all active CPF accounts
	var accounts []models.CPFAccount
	if err := c.db.Where("user_id = ? AND is_active = ?", userID, true).Find(&accounts).Error; err != nil {
		return errors.New("failed to retrieve CPF accounts")
	}

	// Start transaction
	tx := c.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	for _, account := range accounts {
		// Calculate interest using simplified rates
		var interestRate float64
		switch account.AccountType {
		case "OA":
			interestRate = 0.025 // 2.5% for OA
		case "SA":
			interestRate = 0.04  // 4% for SA
		case "MA":
			interestRate = 0.04  // 4% for MA
		default:
			interestRate = 0.025
		}
		monthlyInterest := account.CurrentBalance.Mul(decimal.NewFromFloat(interestRate)).Div(decimal.NewFromInt(12))

		if monthlyInterest.GreaterThan(decimal.Zero) {
			// Create interest transaction
			transaction := models.CPFTransaction{
				CPFAccountID:      account.ID,
				UserID:           userID,
				TransactionType:  models.Interest,
				TransactionSource: models.InterestCredit,
				Amount:           monthlyInterest,
				BalanceAfter:     account.CurrentBalance.Add(monthlyInterest),
				Description:      "Monthly interest credit",
				ProcessedDate:    time.Now(),
				ValueDate:        time.Now(),
				InterestRate:     account.InterestRate,
				CreatedBy:        userID, // System generated
				Status:          "completed",
			}

			if err := tx.Create(&transaction).Error; err != nil {
				tx.Rollback()
				return errors.New("failed to create interest transaction")
			}

			// Update account balance and interest tracking
			updates := map[string]interface{}{
				"current_balance":       account.CurrentBalance.Add(monthlyInterest),
				"total_interest_earned": account.TotalInterestEarned.Add(monthlyInterest),
				"ytd_interest":         account.YearToDateInterest.Add(monthlyInterest),
			}

			if err := tx.Model(&account).Where("id = ?", account.ID).Updates(updates).Error; err != nil {
				tx.Rollback()
				return errors.New("failed to update account with interest")
			}
		}
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return errors.New("failed to process monthly interest")
	}

	return nil
}

// GetTransactionHistory retrieves CPF transaction history for a user
func (c *CPFAccountService) GetTransactionHistory(userID uuid.UUID, accountType *models.CPFAccountType, limit, offset int) ([]models.CPFTransaction, int64, error) {
	query := c.db.Where("user_id = ?", userID)

	if accountType != nil {
		// Join with cpf_accounts to filter by account type
		query = query.Joins("JOIN cpf_accounts ON cpf_transactions.cpf_account_id = cpf_accounts.id").
			Where("cpf_accounts.account_type = ?", *accountType)
	}

	// Get total count
	var total int64
	if err := query.Model(&models.CPFTransaction{}).Count(&total).Error; err != nil {
		return nil, 0, errors.New("failed to count transactions")
	}

	// Get transactions with pagination
	var transactions []models.CPFTransaction
	if err := query.Order("processed_date DESC").
		Limit(limit).Offset(offset).
		Preload("CPFAccount").
		Find(&transactions).Error; err != nil {
		return nil, 0, errors.New("failed to retrieve transactions")
	}

	return transactions, total, nil
}

// UpdateMinimumSumCompliance updates minimum sum compliance for all accounts
func (c *CPFAccountService) UpdateMinimumSumCompliance(userID uuid.UUID) error {
	// Get user for age calculation
	var user models.UserProfile
	if err := c.db.Where("id = ?", userID).First(&user).Error; err != nil {
		return errors.New("user not found")
	}

	age := user.GetAge()

	// Get all CPF accounts
	var accounts []models.CPFAccount
	if err := c.db.Where("user_id = ? AND is_active = ?", userID, true).Find(&accounts).Error; err != nil {
		return errors.New("failed to retrieve CPF accounts")
	}

	// Update compliance for each account
	for _, account := range accounts {
		account.UpdateMinimumSumCompliance(age)
		if err := c.db.Save(&account).Error; err != nil {
			return errors.New("failed to update compliance status")
		}
	}

	return nil
}

// Helper methods

func (c *CPFAccountService) addContributionToAccount(tx *gorm.DB, userID uuid.UUID, accountType models.CPFAccountType, amount decimal.Decimal, req ContributionRequest, description string) error {
	if amount.LessThanOrEqual(decimal.Zero) {
		return nil // Skip zero contributions
	}

	// Get account
	var account models.CPFAccount
	if err := tx.Where("user_id = ? AND account_type = ? AND is_active = ?",
		userID, accountType, true).First(&account).Error; err != nil {
		return fmt.Errorf("CPF account %s not found", accountType)
	}

	// Determine contribution source and breakdown
	var employeeAmount, employerAmount, voluntaryAmount decimal.Decimal
	var transactionSource models.TransactionSource

	if accountType == models.OrdinaryAccount && req.VoluntaryOATopUp.GreaterThan(decimal.Zero) ||
	   accountType == models.SpecialAccount && req.VoluntarySATopUp.GreaterThan(decimal.Zero) {

		// This includes voluntary contributions
		regularAmount := amount.Sub(req.VoluntaryOATopUp).Sub(req.VoluntarySATopUp)
		if regularAmount.GreaterThan(decimal.Zero) {
			employeeAmount = req.EmployeeContrib
			employerAmount = req.EmployerContrib
		}

		if accountType == models.OrdinaryAccount {
			voluntaryAmount = req.VoluntaryOATopUp
		} else if accountType == models.SpecialAccount {
			voluntaryAmount = req.VoluntarySATopUp
		}

		transactionSource = models.EmployeeContrib // Mixed, but we'll use this as primary
	} else {
		// Regular contribution only
		employeeAmount = req.EmployeeContrib
		employerAmount = req.EmployerContrib
		transactionSource = models.EmployeeContrib
	}

	// Create transaction
	transaction := models.CPFTransaction{
		CPFAccountID:      account.ID,
		UserID:           userID,
		TransactionType:  models.Contribution,
		TransactionSource: transactionSource,
		Amount:           amount,
		BalanceAfter:     account.CurrentBalance.Add(amount),
		Description:      description,
		Reference:        req.Reference,
		ProcessedDate:    req.TransactionDate,
		ValueDate:        req.TransactionDate,
		CreatedBy:        userID,
		Status:          "completed",
	}

	if err := tx.Create(&transaction).Error; err != nil {
		return errors.New("failed to create contribution transaction")
	}

	// Update account balance and contribution tracking
	updates := map[string]interface{}{
		"current_balance":        account.CurrentBalance.Add(amount),
		"total_contributions":    account.TotalContributions.Add(amount),
		"employee_contributions": account.EmployeeContributions.Add(employeeAmount),
		"employer_contributions": account.EmployerContributions.Add(employerAmount),
		"voluntary_contributions": account.VoluntaryContributions.Add(voluntaryAmount),
		"last_contribution_date": req.TransactionDate,
	}

	if err := tx.Model(&account).Where("id = ?", account.ID).Updates(updates).Error; err != nil {
		return errors.New("failed to update account balance")
	}

	return nil
}

func (c *CPFAccountService) calculateComplianceStatus(user *models.UserProfile, oaAccount, saAccount, maAccount *models.CPFAccount) CPFComplianceStatus {
	age := user.GetAge()

	// 2024 retirement sum amounts
	basicRetirementSum := decimal.NewFromInt(198800)
	fullRetirementSum := decimal.NewFromInt(205800)
	medisaveMinSum := decimal.NewFromInt(68500)

	// Calculate current retirement sum (OA + SA)
	currentRetirementSum := decimal.Zero
	if oaAccount != nil {
		currentRetirementSum = currentRetirementSum.Add(oaAccount.CurrentBalance)
	}
	if saAccount != nil {
		currentRetirementSum = currentRetirementSum.Add(saAccount.CurrentBalance)
	}

	// Calculate shortfalls
	retirementSumShortfall := decimal.Zero
	if age >= 55 && currentRetirementSum.LessThan(basicRetirementSum) {
		retirementSumShortfall = basicRetirementSum.Sub(currentRetirementSum)
	}

	medisaveShortfall := decimal.Zero
	if age >= 55 && maAccount != nil && maAccount.CurrentBalance.LessThan(medisaveMinSum) {
		medisaveShortfall = medisaveMinSum.Sub(maAccount.CurrentBalance)
	}

	// Check CPF LIFE eligibility
	eligibleForCPFLife := age >= 55 && currentRetirementSum.GreaterThanOrEqual(decimal.NewFromInt(60000))

	return CPFComplianceStatus{
		MeetsMinimumSum:       retirementSumShortfall.Equal(decimal.Zero) && medisaveShortfall.Equal(decimal.Zero),
		BasicRetirementSum:    basicRetirementSum,
		FullRetirementSum:     fullRetirementSum,
		CurrentRetirementSum:  currentRetirementSum,
		RetirementSumShortfall: retirementSumShortfall,
		EligibleForCPFLife:    eligibleForCPFLife,
		MedisaveMinimumSum:    medisaveMinSum,
		MedisaveShortfall:     medisaveShortfall,
	}
}

func (c *CPFAccountService) getPurposeWithdrawalField(purpose string) string {
	switch purpose {
	case "housing":
		return "housing_withdrawals"
	case "education":
		return "education_withdrawals"
	case "investment":
		return "investment_withdrawals"
	case "medical":
		return "medical_withdrawals"
	default:
		return ""
	}
}