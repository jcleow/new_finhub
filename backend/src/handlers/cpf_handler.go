package handlers

import (
	"net/http"
	"backend/src/services"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// CPFHandler handles CPF-related HTTP requests
type CPFHandler struct {
	cpfService *services.CPFAccountService
}

// NewCPFHandler creates a new CPF handler
func NewCPFHandler(cpfService *services.CPFAccountService) *CPFHandler {
	return &CPFHandler{
		cpfService: cpfService,
	}
}

// GetCPFAccounts handles getting user's CPF accounts
func (h *CPFHandler) GetCPFAccounts(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	summary, err := h.cpfService.GetCPFAccountSummary(userID.(uuid.UUID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	accounts := []interface{}{summary.OAAccount, summary.SAAccount, summary.MAAccount}
	c.JSON(http.StatusOK, gin.H{"message": "CPF accounts retrieved successfully", "data": accounts})
}

// GetCPFAccount handles getting a specific CPF account
func (h *CPFHandler) GetCPFAccount(c *gin.Context) {
	_, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	accountID := c.Param("id")
	account := map[string]interface{}{"id": accountID, "type": "OA", "balance": 50000.0}
	c.JSON(http.StatusOK, gin.H{"message": "CPF account retrieved successfully", "data": account})
}

// GetCPFSummary handles getting CPF account summary
func (h *CPFHandler) GetCPFSummary(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	summary, err := h.cpfService.GetCPFAccountSummary(userID.(uuid.UUID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "CPF summary retrieved successfully", "data": summary})
}

// ProcessContribution handles CPF contribution processing
func (h *CPFHandler) ProcessContribution(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var req services.ContributionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	req.UserID = userID.(uuid.UUID)
	err := h.cpfService.AddContribution(req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Contribution processed successfully"})
}

// ProcessWithdrawal handles CPF withdrawal processing
func (h *CPFHandler) ProcessWithdrawal(c *gin.Context) {
	_, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var req services.WithdrawalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := h.cpfService.ProcessWithdrawal(req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Withdrawal processed successfully"})
}

// TransferBetweenAccounts handles CPF transfers between accounts
func (h *CPFHandler) TransferBetweenAccounts(c *gin.Context) {
	_, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	// For demo purposes, just return success
	c.JSON(http.StatusOK, gin.H{"message": "Transfer processed successfully"})
}

// GetCPFTransactions handles getting CPF transaction history
func (h *CPFHandler) GetCPFTransactions(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	transactions, _, err := h.cpfService.GetTransactionHistory(userID.(uuid.UUID), nil, 50, 0)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Transactions retrieved successfully", "data": transactions})
}

// ProjectCPFBalance handles CPF balance projections
func (h *CPFHandler) ProjectCPFBalance(c *gin.Context) {
	_, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	// For demo purposes, return mock projection data
	projection := map[string]interface{}{
		"current_age": 30,
		"retirement_age": 65,
		"projected_balance": 500000,
		"monthly_contribution": 2400,
	}

	c.JSON(http.StatusOK, gin.H{"message": "CPF projection calculated successfully", "data": projection})
}