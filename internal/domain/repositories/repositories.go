package repositories

import (
	"go-backend-for-mapp/internal/domain/entities"
)

type AuthRepository interface {
	Login(email, password string) (*entities.AuthResponse, error)
	Register(req entities.RegisterRequest) (*entities.AuthResponse, error)
	Logout(token string) error
	GetToken() (string, error) // placeholder; token comes from client header in this design
	IsLoggedIn(token string) bool
	GetCurrentUser(token string) (*entities.User, error)
}

type BankingRepository interface {
	GetAccounts(userID string) ([]entities.Account, error)
	GetTransactions(accountID string) ([]entities.Transaction, error)
	Transfer(userID string, fromAccountID, toAccountNumber string, amount float64, note string) (bool, error)
}
