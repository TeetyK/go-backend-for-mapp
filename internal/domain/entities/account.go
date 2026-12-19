package entities

import "time"

type AccountType string

const (
	AccountTypeSavings  AccountType = "savings"
	AccountTypeCurrent  AccountType = "current"
)

type Account struct {
	ID            string      `json:"id"`
	AccountNumber string      `json:"account_number"`
	AccountType   AccountType `json:"account_type"`
	Balance       float64     `json:"balance"`
	Currency      string      `json:"currency"`
	IsLocked      bool        `json:"is_locked"`
	UserID        string      `json:"user_id"`
	CreatedAt     time.Time   `json:"created_at"`
}

func (a Account) TypeLabelTH() string {
	switch a.AccountType {
	case AccountTypeSavings:
		return "บัญชีออมทรัพย์"
	case AccountTypeCurrent:
		return "บัญชีกระแสรายวัน"
	default:
		return string(a.AccountType)
	}
}
