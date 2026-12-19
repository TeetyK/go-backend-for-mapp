package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go-backend-for-mapp/internal/domain/entities"
	"go-backend-for-mapp/internal/usecase"
)

type BankingHandler struct {
	uc *usecase.BankingUseCase
}

func NewBankingHandler(uc *usecase.BankingUseCase) *BankingHandler {
	return &BankingHandler{uc: uc}
}

type transferRequest struct {
	FromAccountID  string  `json:"from_account_id" binding:"required"`
	ToAccountNumber string `json:"to_account_number" binding:"required"`
	Amount         float64 `json:"amount" binding:"required,gt=0"`
	Note           string  `json:"note"`
}

// GetAccounts godoc
// @Summary Get user accounts
// @Tags banking
// @Produce json
// @Security BearerAuth
// @Success 200 {array} domain.Account
// @Failure 401 {object} map[string]string
// @Router /api/v1/accounts [get]
func (h *BankingHandler) GetAccounts(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		respondError(c, http.StatusUnauthorized, "ไม่ได้เข้าสู่ระบบ")
		return
	}

	accounts, err := h.uc.GetAccounts(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if accounts == nil {
		accounts = []entities.Account{}
	}
	c.JSON(http.StatusOK, accounts)
}

// GetTransactions godoc
// @Summary Get transactions for an account
// @Tags banking
// @Produce json
// @Security BearerAuth
// @Param account_id path string true "Account ID"
// @Success 200 {array} domain.Transaction
// @Failure 401 {object} map[string]string
// @Router /api/v1/accounts/{account_id}/transactions [get]
func (h *BankingHandler) GetTransactions(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		respondError(c, http.StatusUnauthorized, "ไม่ได้เข้าสู่ระบบ")
		return
	}

	accountID := c.Param("account_id")
	transactions, err := h.uc.GetTransactions(accountID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if transactions == nil {
		transactions = []entities.Transaction{}
	}
	c.JSON(http.StatusOK, transactions)
}

// Transfer godoc
// @Summary Transfer money
// @Tags banking
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body transferRequest true "transfer data"
// @Success 200 {object} map[string]bool
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Router /api/v1/transfers [post]
func (h *BankingHandler) Transfer(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		respondError(c, http.StatusUnauthorized, "ไม่ได้เข้าสู่ระบบ")
		return
	}

	var req transferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ok, err := h.uc.Transfer(userID, req.FromAccountID, req.ToAccountNumber, req.Amount, req.Note)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": ok})
}
