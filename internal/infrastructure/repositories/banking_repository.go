package repositories

import (
	"errors"
	"go-backend-for-mapp/internal/domain/entities"
	"sync"
	"time"
)

// BankingRepositoryImpl is a mock/in-memory implementation of BankingRepository.
// It mirrors the Flutter mock data (2 accounts, 4 transactions, transfer always succeeds).
type BankingRepositoryImpl struct {
	mu            sync.RWMutex
	accounts      map[string]*entities.Account // key: accountID
	accountsByNum map[string]*entities.Account // key: accountNumber
	transactions  map[string][]entities.Transaction // key: accountID
	userAccounts  map[string][]string          // key: userID -> accountIDs
}

func NewBankingRepositoryImpl() *BankingRepositoryImpl {
	repo := &BankingRepositoryImpl{
		accounts:      make(map[string]*entities.Account),
		accountsByNum: make(map[string]*entities.Account),
		transactions:  make(map[string][]entities.Transaction),
		userAccounts:  make(map[string][]string),
	}
	repo.seedMockData()
	return repo
}

func (r *BankingRepositoryImpl) seedMockData() {
	userID := "user_001"

	acc1 := &entities.Account{
		ID:            "acc_001",
		AccountNumber: "1234567890",
		AccountType:   entities.AccountTypeSavings,
		Balance:       55000.00,
		Currency:      "THB",
		IsLocked:      false,
		UserID:        userID,
		CreatedAt:     time.Now().AddDate(0, -1, 0),
	}
	acc2 := &entities.Account{
		ID:            "acc_002",
		AccountNumber: "0987654321",
		AccountType:   entities.AccountTypeCurrent,
		Balance:       120000.50,
		Currency:      "THB",
		IsLocked:      false,
		UserID:        userID,
		CreatedAt:     time.Now().AddDate(0, -1, 0),
	}

	r.accounts[acc1.ID] = acc1
	r.accounts[acc2.ID] = acc2
	r.accountsByNum[acc1.AccountNumber] = acc1
	r.accountsByNum[acc2.AccountNumber] = acc2
	r.userAccounts[userID] = []string{acc1.ID, acc2.ID}

	base := time.Now().AddDate(0, 0, -15)
	r.transactions[acc1.ID] = []entities.Transaction{
		{
			ID:           "tx_001",
			AccountID:    acc1.ID,
			Type:         entities.TransactionTypeDeposit,
			Amount:       10000.00,
			Currency:     "THB",
			Status:       entities.TransactionStatusCompleted,
			CreatedAt:    base.AddDate(0, 0, -15),
			Counterparty: "",
			Note:         "เงินเดือนประจำเดือน",
		},
		{
			ID:           "tx_002",
			AccountID:    acc1.ID,
			Type:         entities.TransactionTypeTransferOut,
			Amount:       5000.00,
			Currency:     "THB",
			Status:       entities.TransactionStatusCompleted,
			CreatedAt:    base.AddDate(0, 0, -14),
			Counterparty: "0987654321",
			Note:         "โอนให้พ่อแม่",
		},
		{
			ID:           "tx_003",
			AccountID:    acc1.ID,
			Type:         entities.TransactionTypeWithdrawal,
			Amount:       2000.00,
			Currency:     "THB",
			Status:       entities.TransactionStatusCompleted,
			CreatedAt:    base.AddDate(0, 0, -13),
			Counterparty: "ATM สาขาสีลม",
			Note:         "ถอนเงินสด",
		},
		{
			ID:           "tx_004",
			AccountID:    acc1.ID,
			Type:         entities.TransactionTypeDeposit,
			Amount:       3000.00,
			Currency:     "THB",
			Status:       entities.TransactionStatusCompleted,
			CreatedAt:    base.AddDate(0, 0, -12),
			Counterparty: "",
			Note:         "เติมเงินจากบัตรเครดิต",
		},
	}
}

func (r *BankingRepositoryImpl) GetAccounts(userID string) ([]entities.Account, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	ids, ok := r.userAccounts[userID]
	if !ok {
		return nil, nil // no accounts for user
	}
	accounts := make([]entities.Account, 0, len(ids))
	for _, id := range ids {
		acc, ok := r.accounts[id]
		if !ok {
			continue
		}
		accounts = append(accounts, *acc)
	}
	return accounts, nil
}

func (r *BankingRepositoryImpl) GetTransactions(accountID string) ([]entities.Transaction, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	txs, ok := r.transactions[accountID]
	if !ok {
		return nil, nil
	}
	out := make([]entities.Transaction, len(txs))
	copy(out, txs)
	return out, nil
}

func (r *BankingRepositoryImpl) Transfer(userID string, fromAccountID, toAccountNumber string, amount float64, note string) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if amount <= 0 {
		return false, errors.New("จำนวนเงินต้องมากกว่าศูนย์")
	}

	from, ok := r.accounts[fromAccountID]
	if !ok {
		return false, errors.New("ไม่พบบัญชีต้นทาง")
	}
	if from.UserID != userID {
		return false, errors.New("บัญชีต้นทางไม่เป็นของผู้ใช้นี้")
	}
	if from.IsLocked {
		return false, errors.New("บัญชีต้นทางถูกล็อกอยู่")
	}
	if from.Balance < amount {
		return false, errors.New("ยอดเงินในบัญชีไม่เพียงพอ")
	}

	to, ok := r.accountsByNum[toAccountNumber]
	if !ok {
		return false, errors.New("ไม่พบบัญชีปลายทาง")
	}

	now := time.Now()
	from.Balance -= amount
	to.Balance += amount

	r.transactions[from.ID] = append(r.transactions[from.ID], entities.Transaction{
		ID:           "tx_" + randID(),
		AccountID:    from.ID,
		Type:         entities.TransactionTypeTransferOut,
		Amount:       amount,
		Currency:     from.Currency,
		Status:       entities.TransactionStatusCompleted,
		CreatedAt:    now,
		Counterparty: toAccountNumber,
		Note:         note,
	})
	r.transactions[to.ID] = append(r.transactions[to.ID], entities.Transaction{
		ID:           "tx_" + randID(),
		AccountID:    to.ID,
		Type:         entities.TransactionTypeTransferIn,
		Amount:       amount,
		Currency:     to.Currency,
		Status:       entities.TransactionStatusCompleted,
		CreatedAt:    now,
		Counterparty: from.AccountNumber,
		Note:         note,
	})

	return true, nil
}

