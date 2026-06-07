package repository

import (
	"database/sql"
	"fmt"

	"github.com/alexey/rubank/internal/models"
)

type LedgerRepository struct {
	db          *sql.DB
	accountRepo *AccountRepository
	txRepo      *TransactionRepository
}

func NewLedgerRepository(db *sql.DB, accountRepo *AccountRepository, txRepo *TransactionRepository) *LedgerRepository {
	return &LedgerRepository{db: db, accountRepo: accountRepo, txRepo: txRepo}
}

func (r *LedgerRepository) Transfer(fromID, toID string, amount float64, description string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	fromAcc, err := r.accountRepo.GetByIDForUpdate(tx, fromID)
	if err != nil {
		return err
	}
	if _, err = r.accountRepo.GetByIDForUpdate(tx, toID); err != nil {
		return err
	}

	if fromAcc.Balance < amount {
		return models.ErrLowBalance
	}

	if err = r.accountRepo.UpdateBalanceTx(tx, fromID, -amount); err != nil {
		return err
	}
	if err = r.accountRepo.UpdateBalanceTx(tx, toID, amount); err != nil {
		return err
	}

	outTx := &models.Transaction{AccountID: fromID, Type: "transfer_out", Amount: amount, Description: description}
	if err = r.txRepo.CreateTx(tx, outTx); err != nil {
		return err
	}
	inTx := &models.Transaction{AccountID: toID, Type: "transfer_in", Amount: amount, Description: description}
	if err = r.txRepo.CreateTx(tx, inTx); err != nil {
		return err
	}

	return tx.Commit()
}

func (r *LedgerRepository) Deposit(accountID string, amount float64, description string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	if _, err = r.accountRepo.GetByIDForUpdate(tx, accountID); err != nil {
		return err
	}
	if err = r.accountRepo.UpdateBalanceTx(tx, accountID, amount); err != nil {
		return err
	}
	t := &models.Transaction{AccountID: accountID, Type: "deposit", Amount: amount, Description: description}
	if err = r.txRepo.CreateTx(tx, t); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *LedgerRepository) Payment(accountID string, amount float64, description string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	acc, err := r.accountRepo.GetByIDForUpdate(tx, accountID)
	if err != nil {
		return err
	}
	if acc.Balance < amount {
		return models.ErrLowBalance
	}
	if err = r.accountRepo.UpdateBalanceTx(tx, accountID, -amount); err != nil {
		return err
	}
	t := &models.Transaction{AccountID: accountID, Type: "payment", Amount: amount, Description: description}
	if err = r.txRepo.CreateTx(tx, t); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *LedgerRepository) Withdraw(accountID string, amount float64, description string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	acc, err := r.accountRepo.GetByIDForUpdate(tx, accountID)
	if err != nil {
		return err
	}
	if acc.Balance < amount {
		return models.ErrLowBalance
	}
	if err = r.accountRepo.UpdateBalanceTx(tx, accountID, -amount); err != nil {
		return err
	}
	t := &models.Transaction{AccountID: accountID, Type: "withdraw", Amount: amount, Description: description}
	if err = r.txRepo.CreateTx(tx, t); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *LedgerRepository) ProcessCreditPayment(scheduleID string) (paid bool, userEmail string, amount float64, err error) {
	tx, err := r.db.Begin()
	if err != nil {
		return false, "", 0, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	schedule, err := r.paymentScheduleRepo().GetByIDForUpdate(tx, scheduleID)
	if err != nil {
		return false, "", 0, err
	}
	if schedule.Status != "pending" {
		return false, "", 0, nil
	}

	credit, err := r.creditRepo().GetByID(schedule.CreditID)
	if err != nil {
		return false, "", 0, err
	}

	acc, err := r.accountRepo.GetByIDForUpdate(tx, credit.AccountID)
	if err != nil {
		return false, "", 0, err
	}

	user, err := r.userRepo().GetByID(credit.UserID)
	if err != nil {
		return false, "", 0, err
	}

	paymentAmount := schedule.Amount
	if acc.Balance >= paymentAmount {
		if err = r.accountRepo.UpdateBalanceTx(tx, credit.AccountID, -paymentAmount); err != nil {
			return false, "", 0, err
		}
		t := &models.Transaction{
			AccountID:   credit.AccountID,
			Type:        "credit_payment",
			Amount:      paymentAmount,
			Description: "Credit payment",
		}
		if err = r.txRepo.CreateTx(tx, t); err != nil {
			return false, "", 0, err
		}
		if err = r.paymentScheduleRepo().MarkPaidTx(tx, scheduleID); err != nil {
			return false, "", 0, err
		}
		if err = tx.Commit(); err != nil {
			return false, "", 0, err
		}
		return true, user.Email, paymentAmount, nil
	}

	penalty := paymentAmount * 0.10
	if err = r.paymentScheduleRepo().MarkOverdueTx(tx, scheduleID, penalty); err != nil {
		return false, "", 0, err
	}
	if err = tx.Commit(); err != nil {
		return false, "", 0, err
	}
	return false, user.Email, paymentAmount, nil
}

func (r *LedgerRepository) paymentScheduleRepo() *PaymentScheduleRepository {
	return NewPaymentScheduleRepository(r.db)
}

func (r *LedgerRepository) creditRepo() *CreditRepository {
	return NewCreditRepository(r.db)
}

func (r *LedgerRepository) userRepo() *UserRepository {
	return NewUserRepository(r.db)
}
