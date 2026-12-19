package entities

import "time"

type TransactionType string

const (
	TransactionTypeDeposit    TransactionType = "deposit"
	TransactionTypeWithdrawal TransactionType = "withdrawal"
	TransactionTypeTransferIn TransactionType = "transfer_in"
	TransactionTypeTransferOut TransactionType = "transfer_out"
)

type TransactionStatus string

const (
	TransactionStatusCompleted TransactionStatus = "completed"
	TransactionStatusPending   TransactionStatus = "pending"
	TransactionStatusFailed    TransactionStatus = "failed"
)

type Transaction struct {
	ID           string            `json:"id"`
	AccountID    string            `json:"account_id"`
	Type         TransactionType   `json:"type"`
	Amount       float64           `json:"amount"`
	Currency     string            `json:"currency"`
	Status       TransactionStatus `json:"status"`
	CreatedAt    time.Time         `json:"created_at"`
	Counterparty string            `json:"counterparty"`
	Note         string            `json:"note"`
}

func (t Transaction) TypeLabelTH() string {
	switch t.Type {
	case TransactionTypeDeposit:
		return "ฝากเงิน"
	case TransactionTypeWithdrawal:
		return "ถอนเงิน"
	case TransactionTypeTransferIn:
		return "โอนเข้าบัญชี"
	case TransactionTypeTransferOut:
		return "โอนเงินออก"
	default:
		return string(t.Type)
	}
}

func (t Transaction) IsIncome() bool {
	return t.Type == TransactionTypeDeposit || t.Type == TransactionTypeTransferIn
}
