package service

import (
	"fmt"

	"github.com/alexey/rubank/internal/models"
	"github.com/alexey/rubank/internal/repository"
	"github.com/sirupsen/logrus"
)

type AccountService struct {
	accounts  *repository.AccountRepository
	transfer  *repository.LedgerRepository
}

func NewAccountService(accounts *repository.AccountRepository, transfer *repository.LedgerRepository) *AccountService {
	return &AccountService{accounts: accounts, transfer: transfer}
}

func (s *AccountService) Create(userID string) (*models.Account, error) {
	account := &models.Account{
		UserID:   userID,
		Balance:  0,
		Currency: "RUB",
	}
	if err := s.accounts.Create(account); err != nil {
		return nil, err
	}
	logrus.WithFields(logrus.Fields{"user_id": userID, "account_id": account.ID}).Info("account created")
	return account, nil
}

func (s *AccountService) GetUserAccounts(userID string) ([]models.Account, error) {
	return s.accounts.GetByUserID(userID)
}

func (s *AccountService) GetAccount(userID, accountID string) (*models.Account, error) {
	account, err := s.accounts.GetByID(accountID)
	if err != nil {
		return nil, err
	}
	if account.UserID != userID {
		return nil, models.ErrForbidden
	}
	return account, nil
}

func (s *AccountService) TopUp(userID, accountID string, amount float64) error {
	if err := models.ValidateAmount(amount); err != nil {
		return err
	}
	account, err := s.accounts.GetByID(accountID)
	if err != nil {
		return err
	}
	if account.UserID != userID {
		return models.ErrForbidden
	}
	return s.transfer.Deposit(accountID, amount, "Deposit")
}

func (s *AccountService) Charge(userID, accountID string, amount float64) error {
	if err := models.ValidateAmount(amount); err != nil {
		return err
	}
	account, err := s.accounts.GetByID(accountID)
	if err != nil {
		return err
	}
	if account.UserID != userID {
		return models.ErrForbidden
	}
	return s.transfer.Withdraw(accountID, amount, "Withdrawal")
}

func (s *AccountService) Transfer(userID string, req *models.TransferRequest) error {
	if err := req.Validate(); err != nil {
		return err
	}

	fromAcc, err := s.accounts.GetByID(req.FromAccountID)
	if err != nil {
		return err
	}
	if fromAcc.UserID != userID {
		return fmt.Errorf("%w: cannot transfer from another user's account", models.ErrForbidden)
	}

	if _, err = s.accounts.GetByID(req.ToAccountID); err != nil {
		return err
	}

	return s.transfer.Transfer(req.FromAccountID, req.ToAccountID, req.Amount, "Transfer")
}
