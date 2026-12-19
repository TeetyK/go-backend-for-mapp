package usecase

import (
	"go-backend-for-mapp/internal/domain/entities"
	"go-backend-for-mapp/internal/domain/repositories"
)

type AuthUseCase struct {
	repo repositories.AuthRepository
}

func NewAuthUseCase(repo repositories.AuthRepository) *AuthUseCase {
	return &AuthUseCase{repo: repo}
}

func (uc *AuthUseCase) Login(email, password string) (*entities.AuthResponse, error) {
	return uc.repo.Login(email, password)
}

func (uc *AuthUseCase) Register(req entities.RegisterRequest) (*entities.AuthResponse, error) {
	return uc.repo.Register(req)
}

func (uc *AuthUseCase) Logout(token string) error {
	return uc.repo.Logout(token)
}

func (uc *AuthUseCase) IsLoggedIn(token string) bool {
	return uc.repo.IsLoggedIn(token)
}

func (uc *AuthUseCase) GetCurrentUser(token string) (*entities.User, error) {
	return uc.repo.GetCurrentUser(token)
}

type BankingUseCase struct {
	repo repositories.BankingRepository
}

func NewBankingUseCase(repo repositories.BankingRepository) *BankingUseCase {
	return &BankingUseCase{repo: repo}
}

func (uc *BankingUseCase) GetAccounts(userID string) ([]entities.Account, error) {
	return uc.repo.GetAccounts(userID)
}

func (uc *BankingUseCase) GetTransactions(accountID string) ([]entities.Transaction, error) {
	return uc.repo.GetTransactions(accountID)
}

func (uc *BankingUseCase) Transfer(userID string, fromAccountID, toAccountNumber string, amount float64, note string) (bool, error) {
	return uc.repo.Transfer(userID, fromAccountID, toAccountNumber, amount, note)
}
